package sdktests

import (
	"time"

	"github.com/launchdarkly/go-sdk-common/v3/ldcontext"
	"github.com/launchdarkly/go-sdk-common/v3/ldreason"
	"github.com/launchdarkly/go-sdk-common/v3/ldtime"
	"github.com/launchdarkly/go-sdk-common/v3/ldvalue"
	"github.com/launchdarkly/go-server-sdk-evaluation/v3/ldbuilders"
	"github.com/launchdarkly/go-server-sdk-evaluation/v3/ldmodel"
	m "github.com/launchdarkly/go-test-helpers/v2/matchers"

	"github.com/launchdarkly/sdk-test-harness/v2/framework/harness"
	h "github.com/launchdarkly/sdk-test-harness/v2/framework/helpers"
	"github.com/launchdarkly/sdk-test-harness/v2/framework/ldtest"
	o "github.com/launchdarkly/sdk-test-harness/v2/framework/opt"
	"github.com/launchdarkly/sdk-test-harness/v2/mockld"
	"github.com/launchdarkly/sdk-test-harness/v2/servicedef"
)

const (
	fullTransferContextKey  = "user-key"
	fullTransferSegmentFlag = "segment-flag"
	fullTransferSegmentKey  = "segment"
)

var (
	fullTransferMatched    = ldvalue.String("matched")       //nolint:gochecknoglobals
	fullTransferNotMatched = ldvalue.String("not-matched")   //nolint:gochecknoglobals
	fullTransferValue1     = ldvalue.String("value-1")       //nolint:gochecknoglobals
	fullTransferValue2     = ldvalue.String("value-2")       //nolint:gochecknoglobals
	fullTransferDefault    = ldvalue.String("default-value") //nolint:gochecknoglobals
)

// fullTransferStarter starts an SDK client whose data source delivers first as the full data set,
// and returns the client, a function that makes the data source deliver second as the full data
// set, and how long the SDK may take to receive the second one. The SDK has received first before
// the function is called.
type fullTransferStarter func(t *ldtest.T, first, second mockld.ServerSDKData) (*SDKClient, func(), time.Duration)

// doServerSideFullTransferTests checks that a full data set (a stream "put" event or a polling
// response) replaces everything the SDK holds, including the kinds the data set has no items for.
// An SDK that applies a full data set kind by kind, skipping a kind with no items, keeps the old
// items of that kind: a flag goes on matching a segment that no longer exists, or a deleted flag
// goes on serving its last value.
func doServerSideFullTransferTests(t *ldtest.T, start fullTransferStarter) {
	context := ldcontext.New(fullTransferContextKey)

	t.Run("flag no longer matches a segment the data set omits", func(t *ldtest.T) {
		flag := makeFlagToCheckSegmentMatch(fullTransferSegmentFlag, fullTransferSegmentKey,
			fullTransferNotMatched, fullTransferMatched)
		segment := ldbuilders.NewSegmentBuilder(fullTransferSegmentKey).Version(1).
			Included(fullTransferContextKey).Build()

		first := mockld.NewServerSDKDataBuilder().Flag(flag).Segment(segment).Build()
		// The second data set still has the flag but no segments at all, so the segments kind
		// must end up empty.
		second := mockld.NewServerSDKDataBuilder().Flag(flag).Build()

		client, sendSecond, wait := start(t, first, second)
		pollUntilFlagValueUpdated(t, client, fullTransferSegmentFlag, context,
			fullTransferDefault, fullTransferMatched, fullTransferDefault)

		sendSecond()
		h.RequireEventually(t,
			checkForUpdatedValue(t, client, fullTransferSegmentFlag, context,
				fullTransferMatched, fullTransferNotMatched, fullTransferDefault),
			wait, time.Millisecond*50, "flag still matched the segment the data set omitted")
	})

	t.Run("flags evaluate to the default after a data set with no items", func(t *ldtest.T) {
		first := mockld.NewServerSDKDataBuilder().Flag(
			makeServerSideFlagWithValue("flag-key", fullTransferValue1),
			makeServerSideFlagWithValue("other-flag-key", fullTransferValue2),
		).Build()
		second := mockld.NewServerSDKDataBuilder().Build()

		client, sendSecond, wait := start(t, first, second)
		pollUntilFlagValueUpdated(t, client, "flag-key", context,
			fullTransferDefault, fullTransferValue1, fullTransferDefault)
		pollUntilFlagValueUpdated(t, client, "other-flag-key", context,
			fullTransferDefault, fullTransferValue2, fullTransferDefault)

		sendSecond()
		h.RequireEventually(t,
			checkForUpdatedValue(t, client, "flag-key", context,
				fullTransferValue1, fullTransferDefault, fullTransferDefault),
			wait, time.Millisecond*50, "flag-key was not removed by the empty data set")
		pollUntilFlagValueUpdated(t, client, "other-flag-key", context,
			fullTransferValue2, fullTransferDefault, fullTransferDefault)

		// A default value alone could also come from an evaluation error, so check that the SDK
		// no longer has the flag.
		result := client.EvaluateFlag(t, servicedef.EvaluateFlagParams{
			FlagKey:      "flag-key",
			Context:      o.Some(context),
			ValueType:    servicedef.ValueTypeAny,
			DefaultValue: fullTransferDefault,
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

// streamingFullTransfer sends both data sets as "put" events on one open stream. The second one is
// sent on the connection the SDK already has, as the service does when it tells the SDK to reload.
func streamingFullTransfer(t *ldtest.T, first, second mockld.ServerSDKData) (*SDKClient, func(), time.Duration) {
	dataSource := NewSDKDataSource(t, first, DataSourceOptionStreaming())
	client := NewSDKClient(t, dataSource)
	streaming := dataSource.StreamingService()

	return client, func() {
		streaming.SetInitialData(second)
		streaming.RefreshAll()
	}, time.Second
}

// pollingFullTransfer serves the first data set until the SDK has it, then the second one on the
// next poll. SDKs do not let the poll interval go below 30 seconds, so these tests are long-running.
func pollingFullTransfer(t *ldtest.T, first, second mockld.ServerSDKData) (*SDKClient, func(), time.Duration) {
	dataSource := NewSDKDataSourceWithoutEndpoint(t, first, DataSourceOptionPolling())
	endpoint := requireContext(t).harness.NewMockEndpoint(dataSource.PollingService(), t.DebugLogger(),
		harness.MockEndpointDescription("polling service"))
	t.Defer(endpoint.Close)

	client := NewSDKClient(t, WithPollingConfig(servicedef.SDKConfigPollingParams{
		BaseURI:        endpoint.BaseURL(),
		PollIntervalMS: o.Some(ldtime.UnixMillisecondTime(serverSidePollInterval / time.Millisecond)),
	}))

	return client, func() {
		dataSource.PollingService().SetData(second)
	}, serverSidePollInterval + time.Second*10
}
