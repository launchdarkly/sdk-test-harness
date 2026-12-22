package sdktests

import (
	"net/http"
	"time"

	"github.com/launchdarkly/sdk-test-harness/v3/framework/harness"
	"github.com/launchdarkly/sdk-test-harness/v3/framework/helpers"
	"github.com/launchdarkly/sdk-test-harness/v3/framework/ldtest"
	o "github.com/launchdarkly/sdk-test-harness/v3/framework/opt"
	"github.com/launchdarkly/sdk-test-harness/v3/mockld"
	"github.com/launchdarkly/sdk-test-harness/v3/servicedef"

	"github.com/launchdarkly/go-sdk-common/v3/ldcontext"
	"github.com/launchdarkly/go-sdk-common/v3/ldtime"
	"github.com/launchdarkly/go-sdk-common/v3/ldvalue"
	"github.com/launchdarkly/go-server-sdk-evaluation/v3/ldbuilders"
	"github.com/launchdarkly/go-test-helpers/v2/httphelpers"
	"github.com/launchdarkly/go-test-helpers/v2/jsonhelpers"
	m "github.com/launchdarkly/go-test-helpers/v2/matchers"

	"github.com/stretchr/testify/require"
)

const (
	postforkFlagKey       = "flag-key"
	postforkInitState     = "init-state"
	postforkReinitState   = "reinit-state"
	postforkChildState    = "child-state"
	postforkFallback      = "default value"
	postforkInitial       = "initial value"
	postforkReinitialized = "re-initialized value"
	postforkChanged       = "changed value"
)

// doServerSidePostforkTests verifies what an SDK does when it re-initializes in a child process
// after a fork. For the postfork command, the test service forks a child process and runs the
// operation there. The client in the parent process keeps running.
//
// Each test forks at a different point in the start-up of the parent client.
func doServerSidePostforkTests(t *ldtest.T) {
	t.RequireCapability(servicedef.CapabilityPostfork)

	t.Run("fork before the initializer gives data", doServerSidePostforkBeforeInitTest)
	t.Run("fork after the initializer and before the synchronizer gives data", doServerSidePostforkAfterInitTest)
	t.Run("fork during a synchronizer transfer", doServerSidePostforkDuringSyncTest)
	t.Run("fork after the synchronizer gives data", doServerSidePostforkAfterSyncTest)
}

// doServerSidePostforkBeforeInitTest forks while the first initializer request has no response.
// The parent has no data, so the child must start fresh and run its initializers again.
func doServerSidePostforkBeforeInitTest(t *ldtest.T) {
	// The first request is the parent's. It gets no response until the test releases it.
	release := make(chan struct{})
	holdRequest := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	})
	initEndpoint := newPostforkInitializerEndpoint(t, holdRequest)

	childStream := newPostforkStream(t, true)
	streamEndpoint := newPostforkStreamEndpoint(t, childStream)

	client := newPostforkClient(t, initEndpoint, streamEndpoint,
		helpers.ConfigOptionFunc[servicedef.SDKConfigParams](func(c *servicedef.SDKConfigParams) error {
			c.StartWaitTimeMS = o.Some(ldtime.UnixMillisecondTime(1))
			c.InitCanFail = true
			return nil
		}))
	// Cleanups run in reverse order, so the parent request ends before the client closes.
	t.Defer(func() { close(release) })

	parentRequest := initEndpoint.RequireConnection(t, time.Second*5)
	m.In(t).For("value before postfork").
		Require(postforkEvaluate(t, client), m.JSONEqual(ldvalue.String(postforkFallback)))

	client.Postfork(t)

	initEndpoint.RequireConnection(t, time.Second*5)
	childRequest := streamEndpoint.RequireConnection(t, time.Second*5)
	// The parent request has no response, so an SDK read timeout closes it at some time. Check it
	// as soon as the child connects. The steps from the parent request to the end of the check
	// for more initializer requests take about one second, less than the read timeout of an SDK.
	requireParentConnected(t, parentRequest, "the parent initializer request")
	m.In(t).For("basis after postfork").
		Assert(childRequest.URL.Query().Get("basis"), m.Equal(postforkInitState))
	requirePostforkValue(t, client, ldvalue.String(postforkInitial), "the child did not apply the initializer data")

	initEndpoint.RequireNoMoreConnections(t, time.Millisecond*500)

	childStream.PushServerIntent("xfer-changes", "stale")
	childStream.PushUpdate("flag", postforkFlagKey, 2, makePostforkFlag(2, ldvalue.String(postforkChanged)))
	childStream.PushPayloadTransferred(postforkChildState, 2)
	requirePostforkValue(t, client, ldvalue.String(postforkChanged), "the child did not apply the change from its stream")
	streamEndpoint.RequireNoMoreConnections(t, time.Millisecond*100)
}

// doServerSidePostforkAfterInitTest forks after the initializer gives data and before the stream
// sends anything. A web server that forks right after the client starts does this. The child must
// keep the initializer data and resume from the initializer selector.
func doServerSidePostforkAfterInitTest(t *ldtest.T) {
	initEndpoint := newPostforkInitializerEndpoint(t)

	parentStream := newPostforkStream(t, false)
	childStream := newPostforkStream(t, false)
	streamEndpoint := newPostforkStreamEndpoint(t, parentStream, childStream)

	client := newPostforkClient(t, initEndpoint, streamEndpoint)

	initEndpoint.RequireConnection(t, time.Second*5)
	parentRequest := streamEndpoint.RequireConnection(t, time.Second*5)
	m.In(t).Require(postforkEvaluate(t, client), m.JSONEqual(ldvalue.String(postforkInitial)))

	client.Postfork(t)

	requirePostforkResume(t, client, initEndpoint, streamEndpoint, parentRequest, childStream,
		ldvalue.String(postforkInitial), postforkInitState)
}

// doServerSidePostforkDuringSyncTest forks while the parent stream is in the middle of a transfer.
// The parent must not apply a transfer before the payload-transferred event. So the child must keep
// the data and the selector from before the transfer, and must not apply the partial change.
func doServerSidePostforkDuringSyncTest(t *ldtest.T) {
	initEndpoint := newPostforkInitializerEndpoint(t)

	parentStream := newPostforkStream(t, false)
	childStream := newPostforkStream(t, false)
	streamEndpoint := newPostforkStreamEndpoint(t, parentStream, childStream)

	client := newPostforkClient(t, initEndpoint, streamEndpoint)

	initEndpoint.RequireConnection(t, time.Second*5)
	parentRequest := streamEndpoint.RequireConnection(t, time.Second*5)
	m.In(t).Require(postforkEvaluate(t, client), m.JSONEqual(ldvalue.String(postforkInitial)))

	parentStream.PushServerIntent("xfer-changes", "stale")
	parentStream.PushUpdate("flag", postforkFlagKey, 2, makePostforkFlag(2, ldvalue.String("partial value")))

	// The SDK gives no signal when it reads an event that it holds for a transfer. This wait lets
	// the parent read the events before the fork.
	time.Sleep(time.Millisecond * 200)
	m.In(t).For("value before postfork").
		Require(postforkEvaluate(t, client), m.JSONEqual(ldvalue.String(postforkInitial)))

	client.Postfork(t)

	requirePostforkResume(t, client, initEndpoint, streamEndpoint, parentRequest, childStream,
		ldvalue.String(postforkInitial), postforkInitState)
}

// doServerSidePostforkAfterSyncTest forks after the stream changes the data and the selector. The
// test can then tell the latest selector from the initializer selector. The child must keep the
// latest data and resume from the latest selector.
func doServerSidePostforkAfterSyncTest(t *ldtest.T) {
	const updatedParentState = "parent-state-2"
	inheritedValue := ldvalue.String("inherited value")

	initEndpoint := newPostforkInitializerEndpoint(t)

	parentStream := newPostforkStream(t, true)
	childStream := newPostforkStream(t, false)
	streamEndpoint := newPostforkStreamEndpoint(t, parentStream, childStream)

	client := newPostforkClient(t, initEndpoint, streamEndpoint)

	initEndpoint.RequireConnection(t, time.Second*5)
	parentRequest := streamEndpoint.RequireConnection(t, time.Second*5)
	m.In(t).For("basis before postfork").
		Assert(parentRequest.URL.Query().Get("basis"), m.Equal(postforkInitState))
	m.In(t).Require(postforkEvaluate(t, client), m.JSONEqual(ldvalue.String(postforkInitial)))

	parentStream.PushServerIntent("xfer-changes", "stale")
	parentStream.PushUpdate("flag", postforkFlagKey, 2, makePostforkFlag(2, inheritedValue))
	parentStream.PushPayloadTransferred(updatedParentState, 2)
	requirePostforkValue(t, client, inheritedValue, "the client did not apply the change from the parent stream")

	client.Postfork(t)

	requirePostforkResume(t, client, initEndpoint, streamEndpoint, parentRequest, childStream,
		inheritedValue, updatedParentState)
}

// requirePostforkResume checks a child that keeps the inherited data. The client must evaluate
// with the inherited data at once, must not run its initializers again, and must send the
// inherited selector as the basis of its next stream request. It must then apply the changes
// that the resumed stream sends. The parent must keep its stream connection.
func requirePostforkResume(
	t *ldtest.T,
	client *SDKClient,
	initEndpoint, streamEndpoint *harness.MockEndpoint,
	parentRequest harness.IncomingRequestInfo,
	childStream *mockld.StreamingService,
	inheritedValue ldvalue.Value,
	inheritedState string,
) {
	// The child stream has sent nothing, so the value can only come from the inherited data.
	m.In(t).For("value right after postfork").
		Assert(postforkEvaluate(t, client), m.JSONEqual(inheritedValue))

	childRequest := streamEndpoint.RequireConnection(t, time.Second*5)
	m.In(t).For("basis after postfork").
		Assert(childRequest.URL.Query().Get("basis"), m.Equal(inheritedState))

	initEndpoint.RequireNoMoreConnections(t, time.Millisecond*500)
	requireParentConnected(t, parentRequest, "the parent stream")

	m.In(t).For("value before the resumed stream sends a change").
		Assert(postforkEvaluate(t, client), m.JSONEqual(inheritedValue))

	childStream.PushServerIntent("xfer-changes", "stale")
	childStream.PushUpdate("flag", postforkFlagKey, 3, makePostforkFlag(3, ldvalue.String(postforkChanged)))
	childStream.PushPayloadTransferred(postforkChildState, 3)
	requirePostforkValue(t, client, ldvalue.String(postforkChanged),
		"the client did not apply the change from the resumed stream")

	// A child that started fresh gets the re-initialized data from the initializer, so it fails
	// the value checks. These checks catch a child that runs its initializers late.
	initEndpoint.RequireNoMoreConnections(t, time.Millisecond*100)
	streamEndpoint.RequireNoMoreConnections(t, time.Millisecond*100)
	requireParentConnected(t, parentRequest, "the parent stream")
}

// requireParentConnected checks that the parent process still has a request open. A fork must
// not close the connections of the parent.
func requireParentConnected(t *ldtest.T, parentRequest harness.IncomingRequestInfo, description string) {
	require.NoError(t, parentRequest.Context.Err(), "%s closed after postfork", description)
}

func makePostforkFlag(version int, value ldvalue.Value) []byte {
	return jsonhelpers.ToJSON(ldbuilders.NewFlagBuilder(postforkFlagKey).Version(version).
		On(false).OffVariation(0).Variations(value, ldvalue.String("other")).Build())
}

// newPostforkInitializerEndpoint makes a polling initializer endpoint. The handlers in
// firstHandlers answer the first requests. The next request gets a full payload with the
// initializer selector. Each later request gets a full payload with different data and a
// different selector, so a test can tell when a child runs its initializers again.
func newPostforkInitializerEndpoint(t *ldtest.T, firstHandlers ...http.Handler) *harness.MockEndpoint {
	handlers := append([]http.Handler{}, firstHandlers...)
	handlers = append(handlers,
		newPostforkPollingService(t, 1, postforkInitial, postforkInitState),
		newPostforkPollingService(t, 4, postforkReinitialized, postforkReinitState))
	endpoint := requireContext(t).harness.NewMockEndpoint(
		httphelpers.SequentialHandler(handlers[0], handlers[1:]...), t.DebugLogger(),
		harness.MockEndpointDescription("polling initializer"))
	t.Defer(endpoint.Close)
	return endpoint
}

func newPostforkPollingService(t *ldtest.T, version int, value, state string) http.Handler {
	data := mockld.FDv2SDKDataFromServerSDKData(
		mockld.NewServerSDKDataBuilder().
			RawFlag(postforkFlagKey, makePostforkFlag(version, ldvalue.String(value))).Build(),
		"xfer-full", "payload-missing", state,
	)
	return mockld.NewPollingService(data, mockld.ServerSideSDK, t.DebugLogger())
}

// newPostforkStream makes a streaming service. If upToDate is true, a new connection first tells
// the client that its data is up to date. Otherwise the connection sends nothing until the test
// pushes an event.
func newPostforkStream(t *ldtest.T, upToDate bool) *mockld.StreamingService {
	data := mockld.FDv2SDKDataFromServerSDKData(
		mockld.NewServerSDKDataBuilder().Build(), "none", "up-to-date", postforkInitState)
	stream := mockld.NewStreamingService(data, mockld.ServerSideSDK, t.DebugLogger())
	if !upToDate {
		stream.OmitInitialData()
	}
	return stream
}

// newPostforkStreamEndpoint makes a stream endpoint that gives each connection the next stream.
// A connection after the last stream gets an error, so that an unexpected reconnect cannot take
// the stream of another process.
func newPostforkStreamEndpoint(t *ldtest.T, first *mockld.StreamingService,
	rest ...*mockld.StreamingService) *harness.MockEndpoint {
	others := make([]http.Handler, 0, len(rest)+1)
	for _, s := range rest {
		others = append(others, s)
	}
	others = append(others, httphelpers.HandlerWithStatus(http.StatusServiceUnavailable))
	endpoint := requireContext(t).harness.NewMockEndpoint(
		httphelpers.SequentialHandler(first, others...), t.DebugLogger(),
		harness.MockEndpointDescription("streaming service"))
	t.Defer(endpoint.Close)
	return endpoint
}

func newPostforkClient(t *ldtest.T, initEndpoint, streamEndpoint *harness.MockEndpoint,
	configurers ...SDKConfigurer) *SDKClient {
	return NewSDKClient(t, append([]SDKConfigurer{
		WithDataInitializer(servicedef.DataInitializer{Polling: o.Some(servicedef.SDKConfigPollingParams{
			BaseURI: initEndpoint.BaseURL(),
		})}),
		WithStreamingSynchronizer(servicedef.SDKConfigStreamingParams{
			BaseURI:             streamEndpoint.BaseURL(),
			InitialRetryDelayMS: o.Some(reconnectStateTestDelay),
		}),
	}, configurers...)...)
}

func postforkEvaluate(t *ldtest.T, client *SDKClient) ldvalue.Value {
	return basicEvaluateFlag(t, client, postforkFlagKey, ldcontext.New("user-key"), ldvalue.String(postforkFallback))
}

func requirePostforkValue(t *ldtest.T, client *SDKClient, value ldvalue.Value, message string) {
	helpers.RequireEventually(t, func() bool {
		pass, _ := m.JSONEqual(value).Test(postforkEvaluate(t, client))
		return pass
	}, time.Second*5, time.Millisecond*20, message)
}
