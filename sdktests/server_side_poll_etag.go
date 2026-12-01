package sdktests

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"time"

	"github.com/launchdarkly/sdk-test-harness/v3/framework/harness"
	h "github.com/launchdarkly/sdk-test-harness/v3/framework/helpers"
	"github.com/launchdarkly/sdk-test-harness/v3/framework/ldtest"
	o "github.com/launchdarkly/sdk-test-harness/v3/framework/opt"
	"github.com/launchdarkly/sdk-test-harness/v3/mockld"
	"github.com/launchdarkly/sdk-test-harness/v3/servicedef"

	"github.com/launchdarkly/go-sdk-common/v3/ldcontext"
	"github.com/launchdarkly/go-sdk-common/v3/ldtime"
	"github.com/launchdarkly/go-sdk-common/v3/ldvalue"
	"github.com/launchdarkly/go-server-sdk-evaluation/v3/ldmodel"
	"github.com/launchdarkly/go-test-helpers/v2/httphelpers"
	"github.com/launchdarkly/go-test-helpers/v2/jsonhelpers"

	"github.com/stretchr/testify/require"
)

// The poll interval for the ETag tests. Server-side SDKs do not allow a shorter one.
const serverSidePollInterval = time.Second * 30

// scriptedPollResponse is one response from a scriptedPollHandler.
type scriptedPollResponse struct {
	// etag is sent in the ETag header. If it is empty, the response has no ETag header.
	etag string
	// body is the response body for a 200 response.
	body []byte
}

// scriptedPollHandler serves its responses in order, one per request, and repeats the last one
// once the script runs out. A request whose If-None-Match header equals the current response's
// ETag gets a 304 with no body, as the LaunchDarkly polling service does.
//
// The mock endpoint reports a request before its handler runs, so a test cannot safely change a
// PollingService's data in between polls. Deciding each response from the request count avoids
// that race.
type scriptedPollHandler struct {
	responses []scriptedPollResponse
	count     int
	lock      sync.Mutex
}

func newScriptedPollHandler(responses ...scriptedPollResponse) *scriptedPollHandler {
	return &scriptedPollHandler{responses: responses}
}

func (s *scriptedPollHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.lock.Lock()
	resp := s.responses[min(s.count, len(s.responses)-1)]
	s.count++
	s.lock.Unlock()

	if resp.etag != "" && r.Header.Get("If-None-Match") == resp.etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if resp.etag != "" {
		w.Header().Set("ETag", resp.etag)
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(resp.body)
}

// fdv2PollingBody returns the body of an FDv2 polling response that transfers the given flag in
// full, as the mock polling service would send it.
func fdv2PollingBody(t *ldtest.T, flag ldmodel.FeatureFlag, state string) []byte {
	data := mockld.FDv2SDKDataFromServerSDKData(mockld.NewServerSDKDataBuilder().Flag(flag).Build(),
		"xfer-full", "payload-missing", state)
	service := mockld.NewPollingService(data, mockld.ServerSideSDK, t.DebugLogger())
	recorder := httptest.NewRecorder()
	service.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, mockld.PollingPathServerSide, nil))
	require.Equal(t, http.StatusOK, recorder.Code)
	return recorder.Body.Bytes()
}

// fdv1PollingBody returns the body of an FDv1 server-side polling response containing the given
// flag. ServerSDKData.Serialize does not produce the FDv1 format in this version of the harness.
func fdv1PollingBody(flag ldmodel.FeatureFlag) []byte {
	return jsonhelpers.ToJSON(map[string]any{
		"flags":    map[string]ldmodel.FeatureFlag{flag.Key: flag},
		"segments": map[string]any{},
	})
}

// etagTestPayloads are the response bodies for one data source's ETag tests.
type etagTestPayloads struct {
	payloadA, payloadB []byte
}

// etagTestClientStarter starts an SDK client whose polling data source is served by handler,
// and returns the endpoint for that data source.
type etagTestClientStarter func(t *ldtest.T, handler http.Handler) (*SDKClient, *harness.MockEndpoint)

const etagTestFlagKey = "flag"

var (
	etagTestValueA, etagTestValueB = ldvalue.String("value-a"), ldvalue.String("value-b") //nolint:gochecknoglobals
	etagTestDefaultValue           = ldvalue.String("default")                            //nolint:gochecknoglobals
)

// doServerSidePollETagTests verifies that a polling data source only sends an If-None-Match
// header for the ETag of the payload it currently holds. If it sends a stale ETag, the service
// can answer 304 for data the SDK does not have, and the SDK keeps serving the wrong flag values.
//
// The test waits for two poll intervals, so it is long-running.
func doServerSidePollETagTests(t *ldtest.T) {
	t.LongRunning()

	flagA, flagB := makeFlagVersionsWithValues(etagTestFlagKey, 1, 2, etagTestValueA, etagTestValueB)
	pollInterval := o.Some(ldtime.UnixMillisecondTime(serverSidePollInterval / time.Millisecond))

	t.Run("fdv2 polling", func(t *ldtest.T) {
		payloads := etagTestPayloads{
			payloadA: fdv2PollingBody(t, flagA, "state-a"),
			payloadB: fdv2PollingBody(t, flagB, "state-b"),
		}
		start := func(t *ldtest.T, handler http.Handler) (*SDKClient, *harness.MockEndpoint) {
			endpoint := requireContext(t).harness.NewMockEndpoint(handler, t.DebugLogger(),
				harness.MockEndpointDescription("FDv2 polling service"))
			t.Defer(endpoint.Close)
			client := NewSDKClient(t,
				WithServiceEndpoints(servicedef.SDKConfigServiceEndpointsParams{Polling: endpoint.BaseURL()}),
				WithPollingSynchronizer(servicedef.SDKConfigPollingParams{
					BaseURI:        endpoint.BaseURL(),
					PollIntervalMS: pollInterval,
				}))
			return client, endpoint
		}
		runPollETagTests(t, payloads, start)
	})

	t.Run("fdv1 fallback", func(t *ldtest.T) {
		t.RequireCapability(servicedef.CapabilityFDv1Fallback)

		payloads := etagTestPayloads{
			payloadA: fdv1PollingBody(flagA),
			payloadB: fdv1PollingBody(flagB),
		}
		start := func(t *ldtest.T, handler http.Handler) (*SDKClient, *harness.MockEndpoint) {
			// The FDv2 polling service sends the fallback directive, so the SDK switches to its
			// FDv1 Fallback Synchronizer and polls the scripted endpoint from then on.
			fdv2Endpoint := requireContext(t).harness.NewMockEndpoint(
				httphelpers.HandlerWithResponse(403, http.Header{"X-LD-FD-Fallback": []string{"true"}}, nil),
				t.DebugLogger(), harness.MockEndpointDescription("FDv2 polling service (403 + directive)"))
			t.Defer(fdv2Endpoint.Close)
			fdv1Endpoint := requireContext(t).harness.NewMockEndpoint(handler, t.DebugLogger(),
				harness.MockEndpointDescription("FDv1 polling service"))
			t.Defer(fdv1Endpoint.Close)
			client := NewSDKClient(t,
				WithWaitToStart(10*time.Second, false),
				// Some SDKs resolve the FDv1 fallback URL from ServiceEndpoints.Polling rather
				// than DataSystem.FDv1Fallback.
				WithServiceEndpoints(servicedef.SDKConfigServiceEndpointsParams{Polling: fdv1Endpoint.BaseURL()}),
				WithPollingSynchronizer(servicedef.SDKConfigPollingParams{
					BaseURI:        fdv2Endpoint.BaseURL(),
					PollIntervalMS: pollInterval,
				}),
				WithFDv1Fallback(servicedef.SDKConfigPollingParams{
					BaseURI:        fdv1Endpoint.BaseURL(),
					PollIntervalMS: pollInterval,
				}))
			return client, fdv1Endpoint
		}
		runPollETagTests(t, payloads, start)
	})
}

func runPollETagTests(t *ldtest.T, payloads etagTestPayloads, start etagTestClientStarter) {
	context := ldcontext.New("user-key")

	// pollTimeout is how long to wait for the next scheduled poll.
	pollTimeout := serverSidePollInterval + time.Second*10

	// requireValueEventually allows the SDK a few seconds to apply a poll response.
	requireValueEventually := func(t *ldtest.T, client *SDKClient, previous, expected ldvalue.Value, msg string) {
		h.RequireEventually(t,
			checkForUpdatedValue(t, client, etagTestFlagKey, context, previous, expected, etagTestDefaultValue),
			time.Second*5, time.Millisecond*50, msg)
	}

	t.Run("ETag is discarded when a 200 response has no ETag", func(t *ldtest.T) {
		// 1. 200 with ETag A and payload A.
		// 2. 200 with no ETag and payload B. The SDK must forget ETag A, because it no longer
		//    holds payload A.
		// 3. The service's data reverts to payload A with ETag A. If the SDK sent
		//    If-None-Match: A, it gets a 304 and keeps payload B.
		client, endpoint := start(t, newScriptedPollHandler(
			scriptedPollResponse{etag: "etag-a", body: payloads.payloadA},
			scriptedPollResponse{body: payloads.payloadB},
			scriptedPollResponse{etag: "etag-a", body: payloads.payloadA},
		))

		_ = endpoint.RequireConnection(t, time.Second*10)
		requireValueEventually(t, client, etagTestDefaultValue, etagTestValueA,
			"SDK did not apply the payload from the first poll")

		_ = endpoint.RequireConnection(t, pollTimeout)
		requireValueEventually(t, client, etagTestValueA, etagTestValueB,
			"SDK did not apply the payload from the second poll")

		// A correct SDK either sends no If-None-Match, or sends one and gets payload A because
		// it is cached under that ETag. Either way it ends up with payload A.
		_ = endpoint.RequireConnection(t, pollTimeout)
		requireValueEventually(t, client, etagTestValueB, etagTestValueA,
			"SDK kept the payload from the second poll; it probably sent the stale ETag from the first poll"+
				" and got a 304")
	})
}
