package sdktests

import (
	"time"

	"github.com/launchdarkly/sdk-test-harness/v3/framework/harness"
	h "github.com/launchdarkly/sdk-test-harness/v3/framework/helpers"
	"github.com/launchdarkly/sdk-test-harness/v3/framework/ldtest"
	o "github.com/launchdarkly/sdk-test-harness/v3/framework/opt"
	"github.com/launchdarkly/sdk-test-harness/v3/mockld"
	"github.com/launchdarkly/sdk-test-harness/v3/servicedef"

	"github.com/launchdarkly/go-sdk-common/v3/ldcontext"
	"github.com/launchdarkly/go-sdk-common/v3/ldvalue"
	"github.com/launchdarkly/go-server-sdk-evaluation/v3/ldbuilders"
	"github.com/launchdarkly/go-test-helpers/v2/httphelpers"
	"github.com/launchdarkly/go-test-helpers/v2/jsonhelpers"
	m "github.com/launchdarkly/go-test-helpers/v2/matchers"
)

// doServerSidePostforkTests verifies what an SDK does when it re-initializes in a child process
// after a fork. For the postfork command, the test service forks a child process and runs the
// operation there. The client in the parent process keeps running.
func doServerSidePostforkTests(t *ldtest.T) {
	t.RequireCapability(servicedef.CapabilityPostfork)

	t.Run("FDv2 keeps the inherited data and resumes from its selector", doServerSidePostforkFDv2ReuseTest)
}

// doServerSidePostforkFDv2ReuseTest checks that postfork keeps the flag data and the selector
// that the client had before the command. The parent stream changes the data and the selector
// after the initializer, so the test can tell the latest selector from the initializer selector.
// The client must evaluate with the latest data at once, must not run its initializers again,
// and must send the latest selector state as the basis of its next stream request. It must then
// apply the changes that the resumed stream sends.
func doServerSidePostforkFDv2ReuseTest(t *ldtest.T) {
	const (
		flagKey            = "flag-key"
		parentState        = "parent-state"
		updatedParentState = "parent-state-2"
		childState         = "child-state"
	)
	initialValue := ldvalue.String("initial value")
	inheritedValue := ldvalue.String("inherited value")
	changedValue := ldvalue.String("changed value")
	fallbackValue := ldvalue.String("default value")
	context := ldcontext.New("user-key")

	makeFlag := func(version int, value ldvalue.Value) []byte {
		return jsonhelpers.ToJSON(ldbuilders.NewFlagBuilder(flagKey).Version(version).
			On(false).OffVariation(0).Variations(value, ldvalue.String("other")).Build())
	}

	// The polling initializer gives the client a full payload with a selector.
	initialData := mockld.FDv2SDKDataFromServerSDKData(
		mockld.NewServerSDKDataBuilder().RawFlag(flagKey, makeFlag(1, initialValue)).Build(),
		"xfer-full", "payload-missing", parentState,
	)
	initDataSystem := NewSDKDataSystemCustom(t, initialData, DataSystemOptionPollingInitializer(initialData))
	initDataSystem.CreateEndpoints()
	initEndpoint := initDataSystem.Initializers[0].Endpoint()

	// The first stream connection tells the client that its data is up to date. Then the test pushes
	// a change to it, which gives the client a new selector. The second stream
	// connection, which the client makes after postfork, sends nothing until the test pushes a change.
	upToDate := mockld.FDv2SDKDataFromServerSDKData(
		mockld.NewServerSDKDataBuilder().Build(), "none", "up-to-date", parentState)
	parentStream := mockld.NewStreamingService(upToDate, mockld.ServerSideSDK, t.DebugLogger())
	childStream := mockld.NewStreamingService(upToDate, mockld.ServerSideSDK, t.DebugLogger())
	childStream.OmitInitialData()
	streamEndpoint := requireContext(t).harness.NewMockEndpoint(
		httphelpers.SequentialHandler(parentStream, childStream), t.DebugLogger(),
		harness.MockEndpointDescription("streaming service"))
	t.Defer(streamEndpoint.Close)

	client := NewSDKClient(t, initDataSystem, WithStreamingSynchronizer(servicedef.SDKConfigStreamingParams{
		BaseURI:             streamEndpoint.BaseURL(),
		InitialRetryDelayMS: o.Some(reconnectStateTestDelay),
	}))

	initEndpoint.RequireConnection(t, time.Second*5)
	parentRequest := streamEndpoint.RequireConnection(t, time.Second*5)
	m.In(t).For("basis before postfork").
		Assert(parentRequest.URL.Query().Get("basis"), m.Equal(parentState))
	m.In(t).Require(basicEvaluateFlag(t, client, flagKey, context, fallbackValue), m.JSONEqual(initialValue))

	parentStream.PushServerIntent("xfer-changes", "stale")
	parentStream.PushUpdate("flag", flagKey, 2, makeFlag(2, inheritedValue))
	parentStream.PushPayloadTransferred(updatedParentState, 2)

	h.RequireEventually(t, func() bool {
		value := basicEvaluateFlag(t, client, flagKey, context, fallbackValue)
		pass, _ := m.JSONEqual(inheritedValue).Test(value)
		return pass
	}, time.Second*5, time.Millisecond*20, "the client did not apply the change from the parent stream")

	client.Postfork(t)

	// The second stream has sent nothing, so the value can only come from the inherited data.
	m.In(t).For("value right after postfork").
		Assert(basicEvaluateFlag(t, client, flagKey, context, fallbackValue), m.JSONEqual(inheritedValue))

	childRequest := streamEndpoint.RequireConnection(t, time.Second*5)
	m.In(t).For("basis after postfork").
		Assert(childRequest.URL.Query().Get("basis"), m.Equal(updatedParentState))

	initEndpoint.RequireNoMoreConnections(t, time.Millisecond*500)

	m.In(t).For("value before the resumed stream sends a change").
		Assert(basicEvaluateFlag(t, client, flagKey, context, fallbackValue), m.JSONEqual(inheritedValue))

	childStream.PushServerIntent("xfer-changes", "stale")
	childStream.PushUpdate("flag", flagKey, 3, makeFlag(3, changedValue))
	childStream.PushPayloadTransferred(childState, 3)

	h.RequireEventually(t, func() bool {
		value := basicEvaluateFlag(t, client, flagKey, context, fallbackValue)
		pass, _ := m.JSONEqual(changedValue).Test(value)
		return pass
	}, time.Second*5, time.Millisecond*20, "the client did not apply the change from the resumed stream")
}
