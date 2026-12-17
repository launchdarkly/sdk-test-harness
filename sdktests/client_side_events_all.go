package sdktests

import (
	"github.com/launchdarkly/go-sdk-common/v3/ldcontext"
	m "github.com/launchdarkly/go-test-helpers/v2/matchers"
	h "github.com/launchdarkly/sdk-test-harness/v2/framework/helpers"
	"github.com/launchdarkly/sdk-test-harness/v2/framework/ldtest"
	"github.com/launchdarkly/sdk-test-harness/v2/mockld"
	"github.com/launchdarkly/sdk-test-harness/v2/servicedef"
)

func doClientSideEventTests(t *ldtest.T) {
	t.Run("requests", doClientSideEventRequestTests)
	t.Run("gzip", doClientSideGzipEventRequestTests)
	t.Run("summary events", doClientSideSummaryEventTests)
	t.Run("feature events", doClientSideFeatureEventTests)
	t.Run("wrong type evaluation events", doClientSideWrongTypeEventTests)
	t.Run("null value evaluation events", doClientSideNullValueEventTests)
	t.Run("debug events", doClientSideDebugEventTests)
	t.Run("experimentation", doClientSideExperimentationEventTests)
	t.Run("identify events", doClientSideIdentifyEventTests)
	t.Run("custom events", doClientSideCustomEventTests)
	t.Run("context properties", doClientSideEventContextTests)
	t.Run("event capacity", doClientSideEventBufferTests)
	t.Run("disabling", doClientSideEventDisableTests)
	t.Run("delivery retry", doClientSideEventRetryTests)
	t.Run("delivery cooldown", doClientSideEventCooldownTests)
	t.Run("automatic flushing", doClientSideEventAutomaticFlushTests)

	t.Run("prerequisite events emit in order", func(t *ldtest.T) {
		t.RequireCapability(servicedef.CapabilityClientPrereqEvents)
		doClientSideInOrderPrereqEventTests(t)
	})
	t.Run("prerequisite events handle cycles", func(t *ldtest.T) {
		t.RequireCapability(servicedef.CapabilityClientPrereqEvents)
		t.RequireCapability(servicedef.CapabilityClientPrereqCycleDetection)
		doClientSidePrereqCycleTests(t)
	})
}

func doClientSideEventRequestTests(t *ldtest.T) {
	sdkKind := requireContext(t).sdkKind
	envIDOrMobileKey := "my-credential"

	eventTests := NewCommonEventTests(t, "doClientSideEventRequestTests",
		WithCredential(envIDOrMobileKey))

	eventTests.RequestMethodAndHeaders(t, envIDOrMobileKey, m.AllOf(
		Header("X-LaunchDarkly-Event-Schema").Should(m.Equal(currentEventSchema)),
		Header("X-LaunchDarkly-Payload-Id").Should(m.Not(m.Equal(""))),
		Header("Content-Type").Should(m.StringContains("application/json")),
	))

	if t.Capabilities().Has(servicedef.CapabilityHTTPProxy) {
		eventTests.HTTPProxy(t)
	}

	requestPathMatcher := h.IfElse(
		sdkKind == mockld.JSClientSDK,
		m.Equal("/events/bulk/"+envIDOrMobileKey),
		m.AnyOf(
			// for mobile, there are several supported paths
			m.Equal("/mobile"),
			m.Equal("/mobile/events"),
			m.Equal("/mobile/events/bulk"),
		),
	)
	eventTests.RequestUserAgent(t)

	eventTests.RequestURLPath(t, requestPathMatcher)

	eventTests.UniquePayloadIDs(t)
}

func doClientSideIdentifyEventTests(t *ldtest.T) {
	NewCommonEventTests(t, "doClientSideIdentifyEventTests").
		IdentifyEvents(t)
}

func doClientSideCustomEventTests(t *ldtest.T) {
	NewCommonEventTests(t, "doClientSideCustomEventTests").
		CustomEvents(t)
}

func doClientSideEventContextTests(t *ldtest.T) {
	NewCommonEventTests(t, "doClientSideEventContextTests").
		EventContexts(t)
}

func doClientSideEventBufferTests(t *ldtest.T) {
	NewCommonEventTests(t, "doClientSideEventBufferTests").
		BufferBehavior(t)
}

func doClientSideEventDisableTests(t *ldtest.T) {
	NewCommonEventTests(t, "doClientSideEventDisableTests").
		DisablingEvents(t)
}

func doClientSideEventCooldownTests(t *ldtest.T) {
	NewCommonEventTests(t, "doClientSideEventCooldownTests").
		EventDeliveryCooldown(t)
}

func doClientSideGzipEventRequestTests(t *ldtest.T) {
	if !t.Capabilities().Has(servicedef.CapabilityEventGzip) {
		return
	}

	dataBuilder := mockld.NewClientSDKDataBuilder()
	dataSource := NewSDKDataSource(t, dataBuilder.Build())
	context := ldcontext.New("user")

	for _, enableGzip := range []bool{true, false} {
		if !enableGzip && !t.Capabilities().Has(servicedef.CapabilityOptionalEventGzip) {
			continue
		}

		desc := "enabled"
		if !enableGzip {
			desc = "disabled"
		}

		t.Run(desc, func(t *ldtest.T) {
			events := NewSDKEventSinkWithGzip(t, enableGzip)
			client := NewSDKClient(t,
				WithClientSideInitialContext(context),
				dataSource, events)

			client.FlushEvents(t)
			payload := events.ExpectAnalyticsEvents(t, defaultEventTimeout)

			m.In(t).Assert(payload, m.ItemsInAnyOrder(
				IsIdentifyEventForContext(context),
			))
		})
	}
}

func doClientSideEventRetryTests(t *ldtest.T) {
	NewCommonEventTests(t, "doClientSideEventRetryTests").
		EventRetry(t)
}

func doClientSideEventAutomaticFlushTests(t *ldtest.T) {
	NewCommonEventTests(t, "doClientSideEventAutomaticFlushTests").
		AutomaticFlush(t)
}
