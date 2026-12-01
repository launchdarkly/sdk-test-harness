package sdktests

import (
	"net/http"
	"strings"
	"time"

	"github.com/launchdarkly/sdk-test-harness/v3/framework/harness"
	h "github.com/launchdarkly/sdk-test-harness/v3/framework/helpers"
	"github.com/launchdarkly/sdk-test-harness/v3/framework/ldtest"
	o "github.com/launchdarkly/sdk-test-harness/v3/framework/opt"
	"github.com/launchdarkly/sdk-test-harness/v3/mockld"
	"github.com/launchdarkly/sdk-test-harness/v3/servicedef"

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

// pingTestInitialState is the selector state of the payload that the SDK receives before the first
// ping in each test.
const pingTestInitialState = "ping-state-1"

// doClientSideStreamPingTests verifies that the SDK handles a "ping" event on its FDv2 stream. The
// Relay Proxy sends "ping" instead of payload events on client-side streams. The SDK must make an
// FDv2 poll request and apply the payload that it receives.
func doClientSideStreamPingTests(t *ldtest.T) {
	t.RequireCapability(servicedef.CapabilityPingStream)

	c := NewCommonStreamingTests(t, "doClientSideStreamPingTests")
	keptFlagKey, removedFlagKey := "kept-flag", "removed-flag"
	valueBefore, valueAfter := ldvalue.String("value-before"), ldvalue.String("value-after")
	removedValue := ldvalue.String("removed-flag-value")
	finalValue := ldvalue.String("final-value")

	t.Run("ping causes a poll and the payload is applied", func(t *ldtest.T) {
		f := c.setupPingTest(t, false, c.makeClientSideFlag(keptFlagKey, 1, valueBefore))

		f.polling.pollingService.SetData(c.fdv2ClientData("xfer-full", "payload-missing", "ping-state-2",
			c.makeClientSideFlag(keptFlagKey, 2, valueAfter)))
		f.stream.streaming.PushPing()

		f.requirePingPoll(t)
		f.requireFlagValue(t, keptFlagKey, valueBefore, valueAfter)
		f.requireStreamStillOpen(t)
	})

	t.Run("poll after ping sends the current selector as basis", func(t *ldtest.T) {
		f := c.setupPingTest(t, false, c.makeClientSideFlag(keptFlagKey, 1, valueBefore))

		f.stream.streaming.PushPing()

		request := f.requirePingPoll(t)
		m.In(t).For("basis query parameter").
			Assert(request.URL.Query().Get("basis"), m.Equal(pingTestInitialState))
	})

	t.Run("full transfer after ping replaces all data", func(t *ldtest.T) {
		f := c.setupPingTest(t, false,
			c.makeClientSideFlag(keptFlagKey, 1, valueBefore),
			c.makeClientSideFlag(removedFlagKey, 1, removedValue))
		m.In(t).Assert(basicEvaluateFlag(t, f.client, removedFlagKey, f.context, defaultValue),
			m.Equal(removedValue))

		f.polling.pollingService.SetData(c.fdv2ClientData("xfer-full", "cant-catchup", "ping-state-2",
			c.makeClientSideFlag(keptFlagKey, 2, valueAfter)))
		f.stream.streaming.PushPing()

		f.requireFlagValue(t, keptFlagKey, valueBefore, valueAfter)

		result := evaluateFlagDetail(t, f.client, removedFlagKey, f.context, defaultValue)
		m.In(t).For("flag absent from the full transfer").Assert(result, m.AllOf(
			EvalResponseValue().Should(m.Equal(defaultValue)),
			EvalResponseReason().Should(EqualReason(ldreason.NewEvalReasonError(ldreason.EvalErrorFlagNotFound))),
		))
		allFlags := f.client.EvaluateAllFlags(t,
			servicedef.EvaluateAllFlagsParams{Context: o.Some(f.context)})
		assert.NotContains(t, allFlags.State, removedFlagKey)
	})

	t.Run("changes after ping are applied to the current data", func(t *ldtest.T) {
		otherFlagKey := "other-flag"
		otherValue := ldvalue.String("other-value")
		f := c.setupPingTest(t, false,
			c.makeClientSideFlag(keptFlagKey, 1, valueBefore),
			c.makeClientSideFlag(otherFlagKey, 1, otherValue))

		f.polling.pollingService.SetData(c.fdv2ClientData("xfer-changes", "stale", "ping-state-2",
			c.makeClientSideFlag(keptFlagKey, 2, valueAfter)))
		f.stream.streaming.PushPing()

		f.requireFlagValue(t, keptFlagKey, valueBefore, valueAfter)

		// A flag that the changes do not include keeps its value.
		m.In(t).For("flag absent from the changes").Assert(
			basicEvaluateFlag(t, f.client, otherFlagKey, f.context, defaultValue), m.Equal(otherValue))
	})

	t.Run("stream events after ping are applied", func(t *ldtest.T) {
		// The SDK must handle FDv2 payload events and ping events on the same stream.
		f := c.setupPingTest(t, false, c.makeClientSideFlag(keptFlagKey, 1, valueBefore))

		f.polling.pollingService.SetData(c.fdv2ClientData("xfer-full", "payload-missing", "ping-state-2",
			c.makeClientSideFlag(keptFlagKey, 2, valueAfter)))
		f.stream.streaming.PushPing()
		f.requireFlagValue(t, keptFlagKey, valueBefore, valueAfter)
		f.requireStreamStillOpen(t)

		f.stream.streaming.PushServerIntent("xfer-changes", "stale")
		f.stream.streaming.PushUpdate("flag", keptFlagKey, 3, c.makeFlagData(keptFlagKey, 3, finalValue))
		f.stream.streaming.PushPayloadTransferred("ping-state-3", 3)
		pollUntilFlagValueUpdated(t, f.client, keptFlagKey, f.context, valueAfter, finalValue, defaultValue)
		f.requireStreamStillOpen(t)
	})

	t.Run("each ping causes a new poll", func(t *ldtest.T) {
		f := c.setupPingTest(t, false, c.makeClientSideFlag(keptFlagKey, 1, valueBefore))

		f.polling.pollingService.SetData(c.fdv2ClientData("xfer-full", "payload-missing", "ping-state-2",
			c.makeClientSideFlag(keptFlagKey, 2, valueAfter)))
		f.stream.streaming.PushPing()
		f.requirePingPoll(t)
		f.requireFlagValue(t, keptFlagKey, valueBefore, valueAfter)

		f.polling.pollingService.SetData(c.fdv2ClientData("xfer-full", "payload-missing", "ping-state-3",
			c.makeClientSideFlag(keptFlagKey, 3, finalValue)))
		f.stream.streaming.PushPing()
		request := f.requirePingPoll(t)
		m.In(t).For("basis query parameter of the second poll").
			Assert(request.URL.Query().Get("basis"), m.Equal("ping-state-2"))
		f.requireFlagValue(t, keptFlagKey, valueAfter, finalValue)
	})

	t.Run("stream that sends only pings", func(t *ldtest.T) {
		// The Relay Proxy stream sends no payload events. It sends a ping when the SDK connects, and
		// another ping each time that it has new data.
		f := c.setupPingTest(t, true, c.makeClientSideFlag(keptFlagKey, 1, valueBefore))

		f.polling.pollingService.SetData(c.fdv2ClientData("xfer-full", "payload-missing", "ping-state-2",
			c.makeClientSideFlag(keptFlagKey, 2, valueAfter)))
		f.stream.streaming.PushPing()

		f.requirePingPoll(t)
		f.requireFlagValue(t, keptFlagKey, valueBefore, valueAfter)
		f.requireStreamStillOpen(t)
	})
}

// pingTestFixture holds the components of one ping test.
type pingTestFixture struct {
	context       ldcontext.Context
	client        *SDKClient
	polling       *DataInitializer
	stream        *DataSynchronizer
	streamRequest harness.IncomingRequestInfo
}

// setupPingTest creates a data system with a polling initializer and a streaming synchronizer.
// The initializer starts with a full transfer of the given flags, with the selector state
// pingTestInitialState. The stream sends the same full transfer, unless pingOnly is true.
// If the SDK has the service-endpoints capability, the test also sets the polling base URI in the
// service endpoints, because some SDKs use only that URI for the poll that a ping causes.
//
// If pingOnly is true, the stream sends no payload events. It sends a ping when the SDK connects,
// as the Relay Proxy does. The test then requires the poll that this ping causes.
//
// Each test uses a new context, so that flags that an SDK cached in an earlier test are not used.
// The function starts an SDK client and waits until the client has the value of the first flag.
// Then it discards all poll requests that the SDK made before that point. Thus each poll request
// that the test sees after a ping is caused by that ping.
func (c CommonStreamingTests) setupPingTest(
	t *ldtest.T,
	pingOnly bool,
	flags ...mockld.ClientSDKFlagWithKey,
) pingTestFixture {
	initialData := c.fdv2ClientData("xfer-full", "payload-missing", pingTestInitialState, flags...)
	dataSystem := NewSDKDataSystemCustom(t, initialData,
		DataSystemOptionPollingInitializer(initialData), DataSystemOptionStreaming())
	dataSystem.CreateEndpoints()
	f := pingTestFixture{
		context: c.contextFactory.NextUniqueContext(),
		polling: &dataSystem.Initializers[0],
		stream:  &dataSystem.Synchronizers[0],
	}

	if pingOnly {
		f.stream.streaming.OmitInitialData()
		// The service queues this event and sends it when the SDK connects.
		f.stream.streaming.PushPing()
	}

	configurers := []SDKConfigurer{WithClientSideInitialContext(f.context), dataSystem}
	if t.Capabilities().Has(servicedef.CapabilityServiceEndpoints) {
		configurers = append(configurers, WithServiceEndpoints(servicedef.SDKConfigServiceEndpointsParams{
			Streaming: f.stream.Endpoint().BaseURL(),
			Polling:   f.polling.Endpoint().BaseURL(),
		}))
	}
	f.client = c.newFDv2SDKClient(t, configurers...)
	f.streamRequest = requireStreamConnection(t, f.stream.Endpoint(), time.Second*5)

	h.RequireEventually(t, func() bool {
		return basicEvaluateFlag(t, f.client, flags[0].Key, f.context, defaultValue).
			Equal(flags[0].Value)
	}, time.Second*5, time.Millisecond*50, "SDK did not receive the initial data")

	if pingOnly {
		// The initializer polls first, with no basis. The ping that the stream sent on connect then
		// causes a poll with the selector from the initializer as basis.
		f.requirePollWithBasis(t, pingTestInitialState)
	}

	// Pings that the test sends after this point are not lost. Before the SDK connects, the
	// streaming service queues the events. After that, the subscription exists.
	discardRequests(t, f.polling.Endpoint())
	return f
}

// requirePingPoll waits for the poll that a ping causes, and checks that the SDK used the FDv2
// polling endpoint.
func (f pingTestFixture) requirePingPoll(t *ldtest.T) harness.IncomingRequestInfo {
	request := f.polling.Endpoint().RequireConnection(t, pingPollTimeout)
	m.In(t).For("path of the poll after a ping").
		Assert(request.URL.Path, m.StringHasPrefix(mockld.PollingPathFDv2ClientPost))
	requirePollContext(t, request, f.context)
	return request
}

// requirePollWithBasis waits for a poll request that has a basis, and checks that it is the poll
// that a ping causes, with the given basis. It ignores poll requests that have no basis, because the
// initializer can make more than one of them. If no poll request has a basis, the failure message
// gives the number of poll requests that had none.
func (f pingTestFixture) requirePollWithBasis(t *ldtest.T, basis string) {
	deadline := time.Now().Add(pingPollTimeout)
	pollsWithoutBasis := 0
	for {
		request, err := f.polling.Endpoint().AwaitConnection(time.Until(deadline))
		if err != nil {
			require.Failf(t, "no poll request with a basis after a ping",
				"received %d poll requests with no basis", pollsWithoutBasis)
		}
		if request.URL.Query().Get("basis") == "" {
			pollsWithoutBasis++
			continue
		}
		m.In(t).For("path of the poll after a ping").
			Assert(request.URL.Path, m.StringHasPrefix(mockld.PollingPathFDv2ClientPost))
		requirePollContext(t, request, f.context)
		m.In(t).For("basis query parameter of the poll after a ping").
			Assert(request.URL.Query().Get("basis"), m.Equal(basis))
		return
	}
}

// requirePollContext checks that a poll request is for the given context. A GET request has the
// context in the last part of the path. A REPORT or POST request has the context in the body.
func requirePollContext(t *ldtest.T, request harness.IncomingRequestInfo, context ldcontext.Context) {
	if request.Method != http.MethodGet {
		m.In(t).For("context in the body of the poll after a ping").
			Assert(request.Body, m.AllOf(m.Not(m.BeNil()), JSONMatchesContext(context)))
		return
	}
	encodedContext := request.URL.Path[strings.LastIndex(request.URL.Path, "/")+1:]
	m.In(t).For("context in the path of the poll after a ping").
		Assert(encodedContext, Base64DecodedData().Should(JSONMatchesContext(context)))
}

// requireFlagValue waits until the SDK has applied the poll result that a ping caused.
func (f pingTestFixture) requireFlagValue(
	t *ldtest.T,
	flagKey string,
	previousValue, updatedValue ldvalue.Value,
) {
	h.RequireEventually(
		t,
		checkForUpdatedValue(t, f.client, flagKey, f.context, previousValue, updatedValue, defaultValue),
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
