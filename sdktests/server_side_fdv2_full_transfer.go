package sdktests

import (
	"net/http"
	"time"

	"github.com/launchdarkly/go-sdk-common/v3/ldcontext"
	"github.com/launchdarkly/go-sdk-common/v3/ldreason"
	"github.com/launchdarkly/go-sdk-common/v3/ldvalue"
	"github.com/launchdarkly/go-server-sdk-evaluation/v3/ldbuilders"
	"github.com/launchdarkly/go-server-sdk-evaluation/v3/ldmodel"
	m "github.com/launchdarkly/go-test-helpers/v2/matchers"

	"github.com/launchdarkly/sdk-test-harness/v3/framework/harness"
	"github.com/launchdarkly/sdk-test-harness/v3/framework/ldtest"
	o "github.com/launchdarkly/sdk-test-harness/v3/framework/opt"
	"github.com/launchdarkly/sdk-test-harness/v3/mockld"
	"github.com/launchdarkly/sdk-test-harness/v3/servicedef"
)

const (
	fullTransferContextKey  = "user-key"
	fullTransferSegmentFlag = "segment-flag"
	fullTransferSegmentKey  = "segment"
)

var (
	fullTransferMatched    = ldvalue.String("matched")     //nolint:gochecknoglobals
	fullTransferNotMatched = ldvalue.String("not-matched") //nolint:gochecknoglobals
)

// fullTransferStarter starts an SDK client whose data source delivers first as a full transfer,
// and returns the client with a function that makes the data source deliver second as another
// full transfer. The SDK has received first before the function is called.
type fullTransferStarter func(t *ldtest.T, first, second mockld.FDv2SDKData) (*SDKClient, func())

// doServerSideFDv2FullTransferTests checks that a full transfer (xfer-full) replaces the SDK's whole
// data set, including the kinds the payload has no items for. An SDK that applies a full transfer
// kind by kind, only for the kinds present in the payload, keeps the old items of an omitted kind:
// a flag goes on matching a segment that no longer exists, or a deleted flag goes on serving its
// last value.
func doServerSideFDv2FullTransferTests(t *ldtest.T, start fullTransferStarter) {
	context := ldcontext.New(fullTransferContextKey)

	t.Run("flag no longer matches a segment the transfer omits", func(t *ldtest.T) {
		flag := makeFlagToCheckSegmentMatch(fullTransferSegmentFlag, fullTransferSegmentKey,
			fullTransferNotMatched, fullTransferMatched)
		segment := ldbuilders.NewSegmentBuilder(fullTransferSegmentKey).Version(1).
			Included(fullTransferContextKey).Build()

		first := mockld.FDv2SDKDataFromServerSDKData(
			mockld.NewServerSDKDataBuilder().Flag(flag).Segment(segment).Build(),
			"xfer-full", "payload-missing", "first")
		// The second transfer still has the flag but no segments at all, so the segments kind
		// must end up empty.
		second := mockld.FDv2SDKDataFromServerSDKData(
			mockld.NewServerSDKDataBuilder().Flag(flag).Build(),
			"xfer-full", "cant-catchup", "second")

		client, sendSecond := start(t, first, second)
		pollUntilFlagValueUpdated(t, client, fullTransferSegmentFlag, context,
			defaultValue, fullTransferMatched, defaultValue)

		sendSecond()
		pollUntilFlagValueUpdated(t, client, fullTransferSegmentFlag, context,
			fullTransferMatched, fullTransferNotMatched, defaultValue)
	})

	t.Run("flags evaluate to the default after a transfer with no items", func(t *ldtest.T) {
		first := mockld.FDv2SDKDataFromServerSDKData(
			mockld.NewServerSDKDataBuilder().Flag(
				makeServerSideFlagWithValue("flag-key", initialValue),
				makeServerSideFlagWithValue("other-flag-key", updatedValue),
			).Build(),
			"xfer-full", "payload-missing", "first")
		second := mockld.FDv2SDKDataFromServerSDKData(
			mockld.NewServerSDKDataBuilder().Build(), "xfer-full", "cant-catchup", "second")

		client, sendSecond := start(t, first, second)
		pollUntilFlagValueUpdated(t, client, "flag-key", context, defaultValue, initialValue, defaultValue)
		pollUntilFlagValueUpdated(t, client, "other-flag-key", context, defaultValue, updatedValue, defaultValue)

		sendSecond()
		pollUntilFlagValueUpdated(t, client, "flag-key", context, initialValue, defaultValue, defaultValue)
		pollUntilFlagValueUpdated(t, client, "other-flag-key", context, updatedValue, defaultValue, defaultValue)

		// A default value alone could also come from an evaluation error, so check that the SDK
		// no longer has the flag.
		result := client.EvaluateFlag(t, servicedef.EvaluateFlagParams{
			FlagKey:      "flag-key",
			Context:      o.Some(context),
			ValueType:    servicedef.ValueTypeAny,
			DefaultValue: defaultValue,
			Detail:       true,
		})
		m.In(t).Assert(result.Reason.Value().GetErrorKind(), m.Equal(ldreason.EvalErrorFlagNotFound))
	})
}

func makeServerSideFlagWithValue(key string, value ldvalue.Value) ldmodel.FeatureFlag {
	return ldbuilders.NewFlagBuilder(key).Version(1).
		On(false).OffVariation(0).Variations(value, ldvalue.String("other")).
		Build()
}

// streamingFullTransfer sends both transfers on one open stream. The second one is sent on the
// connection the SDK already has, as the service does when it decides the SDK must reload.
func streamingFullTransfer(t *ldtest.T, first, second mockld.FDv2SDKData) (*SDKClient, func()) {
	dataSystem := NewSDKDataSystemCustom(t, first, DataSystemOptionStreaming())
	dataSystem.CreateEndpoints()
	client := NewSDKClient(t, dataSystem)
	streaming := dataSystem.Synchronizers[0].streaming

	return client, func() {
		streaming.SetInitialData(second)
		streaming.RefreshAll()
	}
}

// pollingFullTransfer sends the first transfer from a polling initializer and the second from a
// polling synchronizer. The synchronizer's first request is held until the test asks for the
// second transfer. Without the hold, the SDK could apply both transfers before the test sees the
// first. Without the initializer, the test would wait a whole poll interval, which SDKs do not let
// go below 30 seconds.
func pollingFullTransfer(t *ldtest.T, first, second mockld.FDv2SDKData) (*SDKClient, func()) {
	dataSystem := NewSDKDataSystemCustom(t, second,
		DataSystemOptionPollingInitializer(first), DataSystemOptionPolling())

	release := make(chan struct{})
	released := false
	releaseOnce := func() {
		if !released {
			released = true
			close(release)
		}
	}
	// Release a request that is still held when the test ends, so the endpoint can close.
	t.Defer(releaseOnce)

	polling := dataSystem.Synchronizers[0].polling
	endpoint := requireContext(t).harness.NewMockEndpoint(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-release:
				polling.ServeHTTP(w, r)
			case <-r.Context().Done():
			}
		}),
		t.DebugLogger(),
		harness.MockEndpointDescription("held polling synchronizer"))
	t.Defer(endpoint.Close)
	dataSystem.Synchronizers[0].endpoint = endpoint

	// The SDK may hold back from reporting itself started until its synchronizer has answered, so
	// do not wait for it here. The test waits for the first transfer's values instead.
	client := NewSDKClient(t, dataSystem, WithWaitToStart(time.Millisecond, true))

	return client, releaseOnce
}
