package sdktests

import (
	"net/http"
	"strings"
	"time"

	"github.com/launchdarkly/sdk-test-harness/v2/framework/harness"
	h "github.com/launchdarkly/sdk-test-harness/v2/framework/helpers"
	"github.com/launchdarkly/sdk-test-harness/v2/framework/ldtest"
	o "github.com/launchdarkly/sdk-test-harness/v2/framework/opt"
	"github.com/launchdarkly/sdk-test-harness/v2/mockld"
	"github.com/launchdarkly/sdk-test-harness/v2/servicedef"

	"github.com/launchdarkly/go-sdk-common/v3/ldcontext"
	"github.com/launchdarkly/go-sdk-common/v3/ldreason"
	"github.com/launchdarkly/go-sdk-common/v3/ldvalue"
	m "github.com/launchdarkly/go-test-helpers/v2/matchers"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pingPollTimeout is how long a test waits for the SDK to poll and apply the result after a ping.
// It is longer than the time that pollUntilFlagValueUpdated allows, because the SDK must make a
// separate HTTP request before the value can change.
const pingPollTimeout = time.Second * 5

// doClientSideStreamPingTests verifies that the SDK handles a "ping" event on its stream. The Relay
// Proxy sends "ping" instead of flag data on client-side streams. The SDK must poll for its flag data
// and use the result in place of all its current data.
func doClientSideStreamPingTests(t *ldtest.T) {
	t.RequireCapability(servicedef.CapabilityPingStream)

	c := NewCommonStreamingTests(t, "doClientSideStreamPingTests")
	flagKey := "flag"
	valueBefore, valueAfter := ldvalue.String("value-before"), ldvalue.String("value-after")
	finalValue := ldvalue.String("final-value")
	defaultValue := ldvalue.String("default")

	t.Run("ping causes a poll and the result is applied", func(t *ldtest.T) {
		f := c.setupPingTest(t, false, c.makeSDKDataWithFlag(flagKey, 1, valueBefore), flagKey, defaultValue)

		f.polling.PollingService().SetData(c.makeSDKDataWithFlag(flagKey, 2, valueAfter))
		f.stream.StreamingService().PushPing()

		f.requirePingPoll(t)
		f.requireFlagValue(t, flagKey, valueBefore, valueAfter)
		f.requireStreamStillOpen(t)
	})

	t.Run("poll result after ping replaces all data", func(t *ldtest.T) {
		keptFlagKey, removedFlagKey := "kept-flag", "removed-flag"
		removedValue := ldvalue.String("removed-flag-value")
		dataBefore := mockld.NewClientSDKDataBuilder().
			Flag(keptFlagKey, c.makeClientSideFlag(keptFlagKey, 1, valueBefore).ClientSDKFlag).
			Flag(removedFlagKey, c.makeClientSideFlag(removedFlagKey, 1, removedValue).ClientSDKFlag).
			Build()
		dataAfter := mockld.NewClientSDKDataBuilder().
			Flag(keptFlagKey, c.makeClientSideFlag(keptFlagKey, 2, valueAfter).ClientSDKFlag).
			Build()

		f := c.setupPingTest(t, false, dataBefore, keptFlagKey, defaultValue)
		m.In(t).Assert(basicEvaluateFlag(t, f.client, removedFlagKey, f.context, defaultValue), m.Equal(removedValue))

		f.polling.PollingService().SetData(dataAfter)
		f.stream.StreamingService().PushPing()

		f.requireFlagValue(t, keptFlagKey, valueBefore, valueAfter)

		result := evaluateFlagDetail(t, f.client, removedFlagKey, f.context, defaultValue)
		m.In(t).For("flag absent from the poll result").Assert(result, m.AllOf(
			EvalResponseValue().Should(m.Equal(defaultValue)),
			EvalResponseReason().Should(EqualReason(ldreason.NewEvalReasonError(ldreason.EvalErrorFlagNotFound))),
		))
		allFlags := f.client.EvaluateAllFlags(t, servicedef.EvaluateAllFlagsParams{Context: o.Some(f.context)})
		assert.NotContains(t, allFlags.State, removedFlagKey)
	})

	t.Run("each ping causes a new poll", func(t *ldtest.T) {
		f := c.setupPingTest(t, false, c.makeSDKDataWithFlag(flagKey, 1, valueBefore), flagKey, defaultValue)

		f.polling.PollingService().SetData(c.makeSDKDataWithFlag(flagKey, 2, valueAfter))
		f.stream.StreamingService().PushPing()
		f.requirePingPoll(t)
		f.requireFlagValue(t, flagKey, valueBefore, valueAfter)

		f.polling.PollingService().SetData(c.makeSDKDataWithFlag(flagKey, 3, finalValue))
		f.stream.StreamingService().PushPing()
		f.requirePingPoll(t)
		f.requireFlagValue(t, flagKey, valueAfter, finalValue)
	})

	t.Run("stream that sends only pings", func(t *ldtest.T) {
		// The Relay Proxy stream sends no flag data. It sends a ping when the SDK connects, and another
		// ping each time that it has new data. An SDK that gets its initial data from the stream gets
		// it only from the poll that the first ping causes. An SDK that polls before it connects the
		// stream can make the poll for the first ping late. Thus the test sends two more pings, and
		// requires the result of each one.
		f := c.setupPingTest(t, true, c.makeSDKDataWithFlag(flagKey, 1, valueBefore), flagKey, defaultValue)

		f.polling.PollingService().SetData(c.makeSDKDataWithFlag(flagKey, 2, valueAfter))
		f.stream.StreamingService().PushPing()
		f.requireFlagValue(t, flagKey, valueBefore, valueAfter)

		discardRequests(t, f.polling.Endpoint())
		f.polling.PollingService().SetData(c.makeSDKDataWithFlag(flagKey, 3, finalValue))
		f.stream.StreamingService().PushPing()
		f.requirePingPoll(t)
		f.requireFlagValue(t, flagKey, valueAfter, finalValue)
		f.requireStreamStillOpen(t)
	})
}

// pingTestFixture holds the components of one ping test.
type pingTestFixture struct {
	client        *SDKClient
	stream        *SDKDataSource
	polling       *SDKDataSource
	streamRequest harness.IncomingRequestInfo
	sdkKind       mockld.SDKKind
	context       ldcontext.Context
	defaultValue  ldvalue.Value
}

// setupPingTest creates a streaming data source and a polling data source that both start with the
// same data. If pingOnly is true, the stream sends no flag data. It sends a ping when the SDK
// connects, as the Relay Proxy does. Each test uses a new context. Thus flags that an SDK cached in
// an earlier test are not used, and the test can check the context of each poll request.
//
// The function starts an SDK client and waits until the client has the initial value of flagKey.
// Then it discards all poll requests that the SDK made before that point. Thus each poll request
// that the test sees after a ping is caused by that ping.
func (c CommonStreamingTests) setupPingTest(
	t *ldtest.T,
	pingOnly bool,
	initialData mockld.SDKData,
	flagKey string,
	defaultValue ldvalue.Value,
) pingTestFixture {
	f := pingTestFixture{
		stream:       NewSDKDataSource(t, initialData, DataSourceOptionStreaming()),
		polling:      NewSDKDataSource(t, initialData, DataSourceOptionPolling()),
		sdkKind:      c.sdkKind,
		context:      c.contextFactory.NextUniqueContext(),
		defaultValue: defaultValue,
	}
	if pingOnly {
		f.stream.StreamingService().OmitInitialData()
		// The service queues this event and sends it when the SDK connects.
		f.stream.StreamingService().PushPing()
	}

	f.client = NewSDKClient(t, c.baseSDKConfigurationPlus(WithClientSideInitialContext(f.context), f.polling, f.stream)...)
	f.streamRequest = requireStreamConnection(t, f.stream.Endpoint(), time.Second*5)

	h.RequireEventually(t, func() bool {
		return !basicEvaluateFlag(t, f.client, flagKey, f.context, defaultValue).Equal(defaultValue)
	}, pingPollTimeout, time.Millisecond*50, "SDK did not receive the initial data")

	// Pings that the test sends after this point are not lost. Before the SDK connects, the
	// streaming service queues the events. After that, the subscription exists.
	discardRequests(t, f.polling.Endpoint())
	return f
}

// requirePingPoll waits for the poll that a ping causes, and checks that the SDK used the FDv1
// polling endpoint for its kind.
func (f pingTestFixture) requirePingPoll(t *ldtest.T) {
	request := f.polling.Endpoint().RequireConnection(t, pingPollTimeout)
	pathPrefix := h.IfElse(f.sdkKind == mockld.JSClientSDK, "/sdk/evalx/", "/msdk/evalx/")
	m.In(t).For("path of the poll after a ping").Assert(request.URL.Path, m.StringHasPrefix(pathPrefix))

	// A GET request has the context in the last part of the path. A REPORT request has the context
	// in the body.
	if request.Method != http.MethodGet {
		m.In(t).For("context in the body of the poll after a ping").
			Assert(request.Body, m.AllOf(m.Not(m.BeNil()), JSONMatchesContext(f.context)))
		return
	}
	encodedContext := request.URL.Path[strings.LastIndex(request.URL.Path, "/")+1:]
	m.In(t).For("context in the path of the poll after a ping").
		Assert(encodedContext, Base64DecodedData().Should(JSONMatchesContext(f.context)))
}

// requireFlagValue waits until the SDK has applied the poll result that a ping caused.
func (f pingTestFixture) requireFlagValue(t *ldtest.T, flagKey string, previousValue, updatedValue ldvalue.Value) {
	h.RequireEventually(
		t,
		checkForUpdatedValue(t, f.client, flagKey, f.context, previousValue, updatedValue, f.defaultValue),
		pingPollTimeout, time.Millisecond*50, "SDK did not apply the poll result after a ping")
}

// requireStreamStillOpen checks that the SDK did not close or replace its stream. A ping is not a
// reason to reconnect.
func (f pingTestFixture) requireStreamStillOpen(t *ldtest.T) {
	f.stream.Endpoint().RequireNoMoreConnections(t, time.Millisecond*100)
	assert.NoError(t, f.streamRequest.Context.Err(), "SDK closed the stream after a ping")
}

// discardRequests removes from the queue of the endpoint all the requests that it has received.
// It fails the test if the requests do not stop.
func discardRequests(t *ldtest.T, endpoint *harness.MockEndpoint) {
	deadline := time.Now().Add(time.Second * 2)
	for {
		if _, err := endpoint.AwaitConnection(time.Millisecond * 100); err != nil {
			return
		}
		if time.Now().After(deadline) {
			require.Fail(t, "SDK continued to send poll requests when there was no ping")
		}
	}
}
