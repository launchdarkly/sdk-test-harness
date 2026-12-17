package sdktests

import (
	"github.com/launchdarkly/sdk-test-harness/v3/data"
	h "github.com/launchdarkly/sdk-test-harness/v3/framework/helpers"
	"github.com/launchdarkly/sdk-test-harness/v3/framework/ldtest"
	o "github.com/launchdarkly/sdk-test-harness/v3/framework/opt"
	"github.com/launchdarkly/sdk-test-harness/v3/mockld"
	"github.com/launchdarkly/sdk-test-harness/v3/servicedef"

	"github.com/launchdarkly/go-sdk-common/v3/ldreason"
	"github.com/launchdarkly/go-sdk-common/v3/ldvalue"
	m "github.com/launchdarkly/go-test-helpers/v2/matchers"

	"github.com/stretchr/testify/require"
)

// doClientSideNullValueEventTests verifies the events for an evaluation of a flag that has no
// value. The data source payload has a null value and no variation. This happens when a flag is
// off and its off variation is not set. The application receives the caller's default value, so
// the feature event and the summary counter must describe that result: the default value, no
// variation, and the reason from the payload.
func doClientSideNullValueEventTests(t *ldtest.T) {
	const flagVersion = 5
	const flagKey = "null-value-flag"
	expectedReason := ldreason.NewEvalReasonOff()
	context := data.NewContextFactory("doClientSideNullValueEventTests").NextUniqueContext()

	dataBuilder := mockld.NewClientSDKDataBuilder()
	dataBuilder.Flag(flagKey, mockld.ClientSDKFlag{
		Value:       ldvalue.Null(),
		Reason:      o.Some(expectedReason),
		Version:     50,
		FlagVersion: o.Some(flagVersion),
		TrackEvents: true,
	})

	dataSystem := NewSDKDataSystem(t, dataBuilder.Build())
	events := NewSDKEventSinkWithGzip(t, t.Capabilities().Has(servicedef.CapabilityEventGzip))
	client := NewSDKClient(t,
		WithClientSideInitialContext(context),
		dataSystem, events)

	client.FlushEvents(t)
	_ = events.ExpectAnalyticsEvents(t, defaultEventTimeout) // discard initial identify event

	perContextSummaries := t.Capabilities().Has(servicedef.CapabilityClientPerContextSummaries)

	for _, withReason := range []bool{false, true} {
		t.Run(h.IfElse(withReason, "with reasons", "without reasons"), func(t *ldtest.T) {
			for _, defaultValue := range []ldvalue.Value{
				ldvalue.Bool(true), ldvalue.Int(3), ldvalue.String("default"),
			} {
				t.Run("default is "+defaultValue.Type().String(), func(t *ldtest.T) {
					// The typed methods substitute the default value through their wrong-type
					// error path, so they do not exercise this behavior. The untyped method
					// substitutes the default value because the flag has no value.
					resp := client.EvaluateFlag(t, servicedef.EvaluateFlagParams{
						FlagKey:      flagKey,
						ValueType:    servicedef.ValueTypeAny,
						DefaultValue: defaultValue,
						Detail:       withReason,
					})

					// The returned value is covered by the evaluation tests. If it is wrong here,
					// the event checks are moot.
					if !m.In(t).Assert(resp.Value, m.JSONEqual(defaultValue)) {
						require.Fail(t, "evaluation did not return the default value")
					}

					client.FlushEvents(t)
					payload := events.ExpectAnalyticsEvents(t, defaultEventTimeout)

					flagSummary := m.KV(flagKey, m.MapOf(
						m.KV("default", m.JSONEqual(defaultValue)),
						m.KV("counters", m.Items(
							defaultValueFlagCounter(defaultValue, flagVersion, 1),
						)),
						m.KV("contextKinds", anyContextKindsList()),
					))

					m.In(t).Assert(payload, m.ItemsInAnyOrder(
						IsValidFeatureEventWithConditions(
							t, false, context,
							m.JSONProperty("key").Should(m.Equal(flagKey)),
							m.JSONProperty("version").Should(m.Equal(flagVersion)),
							m.JSONProperty("value").Should(m.JSONEqual(defaultValue)),
							JSONPropertyNullOrAbsent("variation"),
							maybeReason(withReason, expectedReason),
							m.JSONProperty("default").Should(m.JSONEqual(defaultValue)),
							JSONPropertyNullOrAbsent("prereqOf"),
						),
						h.IfElse(perContextSummaries,
							IsValidSummaryEventWithContextAndFlags(context, flagSummary),
							IsValidSummaryEventWithFlags(false, flagSummary)),
					))
				})
			}
		})
	}
}
