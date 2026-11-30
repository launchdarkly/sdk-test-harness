package sdktests

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/launchdarkly/go-test-helpers/v2/httphelpers"
	"github.com/launchdarkly/go-test-helpers/v2/jsonhelpers"
	m "github.com/launchdarkly/go-test-helpers/v2/matchers"
	"github.com/launchdarkly/sdk-test-harness/v3/data"
	"github.com/launchdarkly/sdk-test-harness/v3/framework/harness"
	"github.com/launchdarkly/sdk-test-harness/v3/framework/helpers"
	"github.com/launchdarkly/sdk-test-harness/v3/framework/ldtest"
	o "github.com/launchdarkly/sdk-test-harness/v3/framework/opt"
	"github.com/launchdarkly/sdk-test-harness/v3/mockld"
	"github.com/launchdarkly/sdk-test-harness/v3/servicedef"

	"github.com/launchdarkly/go-sdk-common/v3/ldcontext"
	"github.com/launchdarkly/go-sdk-common/v3/ldreason"
	"github.com/launchdarkly/go-sdk-common/v3/ldtime"
	"github.com/launchdarkly/go-sdk-common/v3/ldvalue"
)

// experimentExposureFlagKey is the key of the only flag in the data of these tests.
const experimentExposureFlagKey = "experiment-flag"

// experimentExposureUpdateVersion is the payload-transferred version of a stream update. The
// initial payload has version 1.
const experimentExposureUpdateVersion = 2

// experimentExposureFlagBefore is the flag before it joins an experiment. The flag does not
// track events, so an evaluation of it gives no feature event.
func experimentExposureFlagBefore() mockld.ClientSDKFlag {
	return mockld.ClientSDKFlag{
		Value:       ldvalue.String("control"),
		Variation:   o.Some(0),
		Reason:      o.Some(ldreason.NewEvalReasonFallthrough()),
		Version:     10,
		FlagVersion: o.Some(1),
	}
}

// experimentExposureFlagAfter is the flag after it joins an experiment. The value and the
// variation do not change. The reason, the versions, and the event tracking fields change.
func experimentExposureFlagAfter() mockld.ClientSDKFlag {
	flag := experimentExposureFlagBefore()
	flag.Reason = o.Some(ldreason.NewEvalReasonFallthroughExperiment(true))
	flag.Version = 11
	flag.FlagVersion = o.Some(2)
	flag.TrackEvents = true
	flag.TrackReason = true
	return flag
}

// experimentExposureFlagForNewContext is the flag for a second context that is in the
// experiment. The flag configuration does not change, so the versions are the same as for the
// first context. The reason and the event tracking fields are different.
func experimentExposureFlagForNewContext() mockld.ClientSDKFlag {
	flag := experimentExposureFlagBefore()
	flag.Reason = o.Some(ldreason.NewEvalReasonFallthroughExperiment(true))
	flag.TrackEvents = true
	flag.TrackReason = true
	return flag
}

// experimentExposureData is the client-side data set that contains only the given flag.
func experimentExposureData(flag mockld.ClientSDKFlag) mockld.ClientSDKData {
	return mockld.NewClientSDKDataBuilder().Flag(experimentExposureFlagKey, flag).Build()
}

// experimentExposureSource is a set of mock services that serve the flag before it joins the
// experiment, and that can deliver one update of the flag to the SDK.
type experimentExposureSource struct {
	// configurers point the SDK client to the mock services.
	configurers []SDKConfigurer
	// deliver sends the update. It returns when the update is on its way to the SDK.
	deliver func(t *ldtest.T)
}

// experimentExposurePath is one way for a flag update to get to the SDK.
type experimentExposurePath struct {
	name string
	// capability is a capability the path needs beyond the suite's, or empty.
	capability string
	// longRunning is true if the path can wait for a full poll interval.
	longRunning bool
	// skipFDv1FallbackAbovePollInterval is true if the suite skips this path on SDKs that poll
	// slower than the browser minimum.
	skipFDv1FallbackAbovePollInterval bool
	// partial is true if the path delivers the update in an FDv2 partial payload. The SDK can
	// notify for an object in a partial payload without a comparison to the stored data.
	partial bool
	// newSource creates the mock services that deliver the given flag as their update.
	newSource func(t *ldtest.T, updated mockld.ClientSDKFlag) experimentExposureSource
}

func experimentExposurePaths() []experimentExposurePath {
	return []experimentExposurePath{
		{name: "FDv2 stream partial payload", partial: true, newSource: newExperimentExposureStreamSource(false)},
		{name: "FDv2 stream full payload", newSource: newExperimentExposureStreamSource(true)},
		{name: "FDv2 polling synchronizer", longRunning: true, newSource: newExperimentExposureFDv2PollSource},
		{
			name:                              "FDv1 fallback synchronizer",
			capability:                        servicedef.CapabilityFDv1Fallback,
			longRunning:                       true,
			skipFDv1FallbackAbovePollInterval: true,
			newSource:                         newExperimentExposureFDv1PollSource,
		},
	}
}

// doClientSideExperimentExposureTests checks that a client-side SDK notifies its general flag
// change listener when a flag joins an experiment without changing the flag value. Wrappers
// re-evaluate a flag only after a notification, so a missing notification loses the exposure
// events of the users that stay on the same variation.
func doClientSideExperimentExposureTests(t *ldtest.T) {
	t.RequireCapability(servicedef.CapabilityFlagChangeListeners)
	t.RequireCapability(servicedef.CapabilityExperimentExposureChange)

	for _, path := range experimentExposurePaths() {
		t.Run(path.name, func(t *ldtest.T) {
			if path.capability != "" {
				t.RequireCapability(path.capability)
			}
			if path.skipFDv1FallbackAbovePollInterval {
				minInterval := NewCommonPollingTests(t, "experimentExposure").pollIntervals(t).Min
				if experimentExposureShouldSkipFDv1Fallback(minInterval) {
					t.SkipWithReason(fmt.Sprintf(
						"minimum poll interval %v exceeds %v for the FDv1 fallback path; the FDv2 polling path still runs",
						minInterval, experimentExposureKeepBothPollPathsAtOrBelow))
				}
			}
			if path.longRunning {
				t.LongRunning()
			}
			t.Run("notifies when flag joins experiment", func(t *ldtest.T) {
				experimentExposureJoinsExperiment(t, path)
			})
			// An identical update in a partial payload can notify or not notify. Both results are
			// correct, so the test runs only for the other paths.
			if !path.partial {
				t.Run("does not notify for identical update", func(t *ldtest.T) {
					experimentExposureIdenticalUpdate(t, path)
				})
			}
		})
	}

	t.Run("identify with new context", func(t *ldtest.T) {
		t.Run("notifies when new context is in experiment", experimentExposureIdentifyJoinsExperiment)
		t.Run("does not notify for identical data", experimentExposureIdentifyIdenticalData)
	})
}

// experimentExposureFixture is an SDK client that has the flag before it joins the experiment,
// with a general flag change listener and an event sink.
type experimentExposureFixture struct {
	client    *SDKClient
	context   ldcontext.Context
	eventSink *SDKEventSink
	callback  *ListenerCallback
	source    experimentExposureSource
}

func newExperimentExposureFixture(
	t *ldtest.T,
	path experimentExposurePath,
	updated mockld.ClientSDKFlag,
) *experimentExposureFixture {
	source := path.newSource(t, updated)
	f := newExperimentExposureClient(t, source.configurers...)
	f.source = source
	return f
}

// newExperimentExposureClient creates the SDK client with an event sink and a general flag
// change listener. The source configurers point the client to the mock data services.
func newExperimentExposureClient(t *ldtest.T, sourceConfigurers ...SDKConfigurer) *experimentExposureFixture {
	context := data.NewContextFactory("experiment-exposure").NextUniqueContext()
	eventSink := NewSDKEventSinkWithGzip(t, t.Capabilities().Has(servicedef.CapabilityEventGzip))

	// The long flush interval keeps all events in one payload until the test flushes them.
	configurers := make([]SDKConfigurer, 0, 3+len(sourceConfigurers))
	configurers = append(configurers,
		WithClientSideInitialContext(context),
		WithEventsConfig(baseEventsConfig()),
		eventSink,
	)
	configurers = append(configurers, sourceConfigurers...)
	client := NewSDKClient(t, configurers...)

	return &experimentExposureFixture{
		client:    client,
		context:   context,
		eventSink: eventSink,
		callback:  registerFlagChangeListener(t, client),
	}
}

func experimentExposureJoinsExperiment(t *ldtest.T, path experimentExposurePath) {
	updated := experimentExposureFlagAfter()
	defaultValue := ldvalue.String("default")
	f := newExperimentExposureFixture(t, path, updated)

	f.source.deliver(t)
	f.callback.ExpectFlagChangeNotification(t, experimentExposureFlagKey)

	// Before the update, the flag does not track events. Thus the only feature event comes from
	// this evaluation, and it must have the reason and the flag version of the update.
	expectClientSideExperimentFeatureEvent(t, f.client, f.eventSink, f.context,
		experimentExposureFlagKey, updated, defaultValue)
}

// experimentExposureIdenticalUpdate is the control test. The update keeps the versions of the
// flag on purpose, because a new version is a real change that the general listener must report.
// Thus the test checks that the SDK does not notify for data that it already has.
func experimentExposureIdenticalUpdate(t *ldtest.T, path experimentExposurePath) {
	f := newExperimentExposureFixture(t, path, experimentExposureFlagBefore())

	f.source.deliver(t)
	f.callback.ExpectNoNotification(t, experimentExposureFlagKey)
}

// experimentExposureIdentify starts a client for one context, then identifies a second context.
// The data for the second context contains the given flag. It returns the fixture and the second
// context.
func experimentExposureIdentify(
	t *ldtest.T,
	flagForNewContext mockld.ClientSDKFlag,
) (*experimentExposureFixture, ldcontext.Context) {
	dataSystem := NewSDKDataSystem(t, experimentExposureData(experimentExposureFlagBefore()))
	f := newExperimentExposureClient(t, dataSystem)

	// The test flushes the identify event of the first context now. Thus the payload after the
	// second identify has only the events of the second context.
	f.client.FlushEvents(t)
	payload := f.eventSink.ExpectAnalyticsEvents(t, time.Second)
	m.In(t).Assert(payload, m.ItemsInAnyOrder(IsIdentifyEventForContext(f.context)))

	newContext := data.NewContextFactory("experiment-exposure-new").NextUniqueContext()
	dataSystem.SetData(experimentExposureData(flagForNewContext))
	f.client.SendIdentifyEvent(t, newContext)
	return f, newContext
}

// experimentExposureIdentifyJoinsExperiment checks the data set for a new context. The flag has
// the same versions, value, and variation as for the first context, but the new context is in
// the experiment. The SDK cannot find this change from the versions alone.
func experimentExposureIdentifyJoinsExperiment(t *ldtest.T) {
	forNewContext := experimentExposureFlagForNewContext()
	defaultValue := ldvalue.String("default")
	f, newContext := experimentExposureIdentify(t, forNewContext)

	f.callback.ExpectFlagChangeNotification(t, experimentExposureFlagKey)

	expectClientSideExperimentFeatureEvent(t, f.client, f.eventSink, newContext,
		experimentExposureFlagKey, forNewContext, defaultValue)
}

// experimentExposureIdentifyIdenticalData is the control test for an identify. The data for
// the new context is identical to the stored data.
func experimentExposureIdentifyIdenticalData(t *ldtest.T) {
	f, _ := experimentExposureIdentify(t, experimentExposureFlagBefore())

	f.callback.ExpectNoNotification(t, experimentExposureFlagKey)
}

// newExperimentExposureStreamSource returns a function that creates a source that pushes the
// update on the FDv2 stream. If full is true, the update is a full payload (xfer-full) that
// replaces all data. If full is false, the update is a partial payload that changes one flag.
func newExperimentExposureStreamSource(
	full bool,
) func(t *ldtest.T, updated mockld.ClientSDKFlag) experimentExposureSource {
	return func(t *ldtest.T, updated mockld.ClientSDKFlag) experimentExposureSource {
		dataSystem := NewSDKDataSystem(t, experimentExposureData(experimentExposureFlagBefore()))
		synchronizer := dataSystem.Synchronizers[0]
		// The put-object event has the key, so the object has the same fields as in the
		// initial payload. An extra field makes an identical update look like a change.
		flagJSON := jsonhelpers.ToJSON(updated)

		return experimentExposureSource{
			configurers: []SDKConfigurer{dataSystem},
			deliver: func(t *ldtest.T) {
				// A missing stream connection fails here with a clear message, and not later
				// as a missing notification.
				requireStreamConnection(t, synchronizer.Endpoint(), time.Second*5)
				if full {
					synchronizer.streaming.PushServerIntent("xfer-full", "stale")
				}
				synchronizer.streaming.PushUpdate("flag", experimentExposureFlagKey, updated.Version, flagJSON)
				synchronizer.streaming.PushPayloadTransferred("updated", experimentExposureUpdateVersion)
			},
		}
	}
}

// experimentExposureUpdateGate holds the update back until deliver releases it. The test calls
// deliver after it registers the flag change listener, so the update cannot reach the SDK before
// the listener exists. Every response that carries the update is written after the release, even
// when requests overlap.
type experimentExposureUpdateGate struct {
	before      http.Handler
	update      http.Handler
	description string
	release     chan struct{}
	served      chan struct{}
	servedOnce  sync.Once
}

func newExperimentExposureUpdateGate(
	before http.Handler,
	update http.Handler,
	description string,
) *experimentExposureUpdateGate {
	return &experimentExposureUpdateGate{
		before:      before,
		update:      update,
		description: description,
		release:     make(chan struct{}),
		served:      make(chan struct{}),
	}
}

func (g *experimentExposureUpdateGate) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	select {
	case <-g.release:
		g.update.ServeHTTP(w, r)
		g.servedOnce.Do(func() { close(g.served) })
	default:
		g.before.ServeHTTP(w, r)
	}
}

// deliver releases the update and waits for the first response that carries it.
func (g *experimentExposureUpdateGate) deliver(t helpers.TestContext, timeout time.Duration) {
	t.Helper()
	close(g.release)
	helpers.RequireValueWithMessage(t, g.served, timeout,
		"timed out waiting for the next poll request to %q after update release", g.description)
}

// experimentExposureKeepBothPollPathsAtOrBelow is the browser minimum poll interval; see
// pollIntervals. Each polling path can cost one full interval, so the suite keeps both paths only
// at or below the browser minimum. Revisit the skip if a slower SDK that declares fdv1-fallback
// adopts this suite.
const experimentExposureKeepBothPollPathsAtOrBelow = 30 * time.Second

// experimentExposureShouldSkipFDv1Fallback reports whether the minimum interval exceeds the
// browser minimum.
func experimentExposureShouldSkipFDv1Fallback(minInterval time.Duration) bool {
	return minInterval > experimentExposureKeepBothPollPathsAtOrBelow
}

// experimentExposurePollWait is the longest time to wait for the next poll request when the
// SDK polls at the given interval.
func experimentExposurePollWait(interval time.Duration) time.Duration {
	return interval + pollIntervalEpsilon + 5*time.Second
}

// newExperimentExposureFDv2PollSource creates a source that serves the update from the FDv2
// polling synchronizer. Client-side SDKs clamp the poll interval to a minimum, so the source asks
// for the minimum interval.
func newExperimentExposureFDv2PollSource(t *ldtest.T, updated mockld.ClientSDKFlag) experimentExposureSource {
	interval := NewCommonPollingTests(t, "experimentExposure").pollIntervals(t).Min
	before := experimentExposureData(experimentExposureFlagBefore())
	dataSystem := NewSDKDataSystemCustom(t, before,
		DataSystemOptionConnectionMode("polling",
			DataSystemOptionPollingInitializer(before),
			DataSystemOptionPolling(),
			DataSystemOptionPollInterval(interval),
		),
		DataSystemOptionInitialConnectionMode("polling"),
	)

	// Do not call CreateEndpoints here. It would overwrite the gate endpoint below. The
	// initializer endpoint is created lazily at client creation instead. That path sends no
	// X-LD-EnvID header, which is safe because this data system sets no environment ID.

	// Synchronizers shares its backing array with the "polling" connection mode, so
	// buildServiceDefComponents picks up the gate endpoint below and still sends the poll
	// interval.
	synchronizer := &dataSystem.Synchronizers[0]
	if synchronizer.polling == nil {
		t.Errorf("experiment exposure FDv2 source requires a polling synchronizer")
		t.FailNow()
	}
	update := mockld.FDv2SDKDataFromClientSDKData(experimentExposureData(updated), "xfer-full", "stale", "updated")
	description := "FDv2 polling synchronizer"
	gate := newExperimentExposureUpdateGate(
		synchronizer.polling,
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			synchronizer.polling.SetData(update)
			synchronizer.polling.ServeHTTP(w, r)
		}),
		description,
	)
	synchronizer.endpoint = newExperimentExposureEndpoint(t, gate, description)

	return experimentExposureSource{
		configurers: []SDKConfigurer{dataSystem},
		deliver: func(t *ldtest.T) {
			gate.deliver(t, experimentExposurePollWait(interval))
		},
	}
}

// newExperimentExposureEndpoint creates a mock endpoint that closes when the test scope exits.
func newExperimentExposureEndpoint(t *ldtest.T, handler http.Handler, description string) *harness.MockEndpoint {
	endpoint := requireContext(t).harness.NewMockEndpoint(handler, t.DebugLogger(),
		harness.MockEndpointDescription(description))
	t.Defer(endpoint.Close)
	return endpoint
}

// newExperimentExposureFDv1PollSource serves the update from the FDv1 fallback synchronizer. The
// initializer sends the FDv1 fallback directive, so the SDK polls the FDv1 endpoint instead of
// starting the FDv2 synchronizer.
func newExperimentExposureFDv1PollSource(t *ldtest.T, updated mockld.ClientSDKFlag) experimentExposureSource {
	interval := NewCommonPollingTests(t, "experimentExposure").pollIntervals(t).Min
	before := experimentExposureData(experimentExposureFlagBefore())

	initService := mockld.NewPollingService(
		before.ConvertToFDv2SDKClientData(t, "initial"), requireContext(t).sdkKind, t.DebugLogger())
	initEndpoint := newExperimentExposureEndpoint(t,
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-LD-FD-Fallback", "true")
			initService.ServeHTTP(w, r)
		}),
		"polling initializer with FDv1 fallback directive")

	// The directive stops the FDv2 data sources, so the SDK does not use this endpoint.
	streamEndpoint := newExperimentExposureEndpoint(t, httphelpers.HandlerWithStatus(http.StatusInternalServerError),
		"streaming synchronizer (not used)")

	jsonHeader := http.Header{"Content-Type": []string{"application/json"}}
	description := "FDv1 fallback polling service"
	gate := newExperimentExposureUpdateGate(
		httphelpers.HandlerWithResponse(http.StatusOK, jsonHeader, before.Serialize()),
		httphelpers.HandlerWithResponse(http.StatusOK, jsonHeader, experimentExposureData(updated).Serialize()),
		description,
	)
	fdv1Endpoint := newExperimentExposureEndpoint(t, gate, description)

	intervalMS := uint64(interval.Milliseconds()) //nolint:gosec // poll intervals are positive

	return experimentExposureSource{
		configurers: []SDKConfigurer{
			WithDataInitializer(servicedef.DataInitializer{
				Polling: o.Some(servicedef.SDKConfigPollingParams{BaseURI: initEndpoint.BaseURL()}),
			}),
			WithStreamingSynchronizer(servicedef.SDKConfigStreamingParams{BaseURI: streamEndpoint.BaseURL()}),
			WithFDv1Fallback(servicedef.SDKConfigPollingParams{
				BaseURI:        fdv1Endpoint.BaseURL(),
				PollIntervalMS: o.Some(ldtime.UnixMillisecondTime(intervalMS)),
			}),
			WithServiceEndpoints(servicedef.SDKConfigServiceEndpointsParams{
				Streaming: streamEndpoint.BaseURL(),
				Polling:   fdv1Endpoint.BaseURL(),
			}),
		},
		deliver: func(t *ldtest.T) {
			gate.deliver(t, experimentExposurePollWait(interval))
		},
	}
}
