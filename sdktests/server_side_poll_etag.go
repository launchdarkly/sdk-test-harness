package sdktests

import (
	"net/http"
	"sync"
	"time"

	"github.com/launchdarkly/sdk-test-harness/v2/framework/harness"
	h "github.com/launchdarkly/sdk-test-harness/v2/framework/helpers"
	"github.com/launchdarkly/sdk-test-harness/v2/framework/ldtest"
	o "github.com/launchdarkly/sdk-test-harness/v2/framework/opt"
	"github.com/launchdarkly/sdk-test-harness/v2/mockld"
	"github.com/launchdarkly/sdk-test-harness/v2/servicedef"

	"github.com/launchdarkly/go-sdk-common/v3/ldcontext"
	"github.com/launchdarkly/go-sdk-common/v3/ldtime"
	"github.com/launchdarkly/go-sdk-common/v3/ldvalue"
	m "github.com/launchdarkly/go-test-helpers/v2/matchers"
)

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

// doServerSidePollETagTests verifies that the FDv1 polling data source only sends an
// If-None-Match header for the ETag of the payload it currently holds. If it sends a stale
// ETag, the service can answer 304 for data the SDK does not have, and the SDK keeps serving
// the wrong flag values.
//
// Each test waits for two poll intervals, so these tests are long-running.
func doServerSidePollETagTests(t *ldtest.T) {
	t.LongRunning()

	flagKey := "flag"
	valueA, valueB := ldvalue.String("value-a"), ldvalue.String("value-b")
	defaultValue := ldvalue.String("default")
	flagA, flagB := makeFlagVersionsWithValues(flagKey, 1, 2, valueA, valueB)
	payloadA := mockld.NewServerSDKDataBuilder().Flag(flagA).Build().Serialize()
	payloadB := mockld.NewServerSDKDataBuilder().Flag(flagB).Build().Serialize()
	context := ldcontext.New("user-key")

	startClient := func(t *ldtest.T, handler http.Handler) (*SDKClient, *harness.MockEndpoint) {
		endpoint := requireContext(t).harness.NewMockEndpoint(handler, t.DebugLogger(),
			harness.MockEndpointDescription("polling service"))
		t.Defer(endpoint.Close)
		client := NewSDKClient(t, WithPollingConfig(servicedef.SDKConfigPollingParams{
			BaseURI:        endpoint.BaseURL(),
			PollIntervalMS: o.Some(ldtime.UnixMillisecondTime(serverSidePollInterval / time.Millisecond)),
		}))
		return client, endpoint
	}

	// pollTimeout is how long to wait for the next scheduled poll.
	pollTimeout := serverSidePollInterval + time.Second*10

	// requireValueEventually allows the SDK a few seconds to apply a poll response.
	requireValueEventually := func(t *ldtest.T, client *SDKClient, previous, expected ldvalue.Value, msg string) {
		h.RequireEventually(t,
			checkForUpdatedValue(t, client, flagKey, context, previous, expected, defaultValue),
			time.Second*5, time.Millisecond*50, msg)
	}

	t.Run("ETag is discarded when a 200 response has no ETag", func(t *ldtest.T) {
		// 1. 200 with ETag A and payload A.
		// 2. 200 with no ETag and payload B. The SDK must forget ETag A, because it no longer
		//    holds payload A.
		// 3. The service's data reverts to payload A with ETag A. If the SDK sent
		//    If-None-Match: A, it gets a 304 and keeps payload B.
		client, endpoint := startClient(t, newScriptedPollHandler(
			scriptedPollResponse{etag: "etag-a", body: payloadA},
			scriptedPollResponse{body: payloadB},
			scriptedPollResponse{etag: "etag-a", body: payloadA},
		))

		_ = endpoint.RequireConnection(t, time.Second*10)
		m.In(t).Assert(basicEvaluateFlag(t, client, flagKey, context, defaultValue), m.Equal(valueA))

		_ = endpoint.RequireConnection(t, pollTimeout)
		requireValueEventually(t, client, valueA, valueB, "SDK did not apply the payload from the second poll")

		// A correct SDK either sends no If-None-Match, or sends one and gets payload A because
		// it is cached under that ETag. Either way it ends up with payload A.
		_ = endpoint.RequireConnection(t, pollTimeout)
		requireValueEventually(t, client, valueB, valueA,
			"SDK kept the payload from the second poll; it probably sent the stale ETag from the first poll"+
				" and got a 304")
	})

	// rejectedPayloads are responses the SDK must reject: one that is not valid JSON, and one
	// that is valid JSON but not a valid payload. Some SDKs record the ETag after parsing the
	// JSON but before validating it, so each case can catch a different bug.
	rejectedPayloads := []struct {
		name string
		body []byte
	}{
		{"malformed JSON", payloadB[:len(payloadB)/2]},
		{"invalid payload structure", []byte(`{"flags":"not-an-object","segments":{}}`)},
	}

	t.Run("ETag of a rejected payload is not reused", func(t *ldtest.T) {
		for _, rejected := range rejectedPayloads {
			t.Run(rejected.name, func(t *ldtest.T) {
				// 1. 200 with ETag A and payload A.
				// 2. 200 with ETag B and a payload the SDK must reject, as if payload B had been
				//    corrupted in transit. The SDK must not adopt ETag B.
				// 3. The service still has payload B with ETag B. If the SDK sent
				//    If-None-Match: B, it gets a 304 and never receives payload B.
				client, endpoint := startClient(t, newScriptedPollHandler(
					scriptedPollResponse{etag: "etag-a", body: payloadA},
					scriptedPollResponse{etag: "etag-b", body: rejected.body},
					scriptedPollResponse{etag: "etag-b", body: payloadB},
				))

				_ = endpoint.RequireConnection(t, time.Second*10)
				m.In(t).Assert(basicEvaluateFlag(t, client, flagKey, context, defaultValue), m.Equal(valueA))

				_ = endpoint.RequireConnection(t, pollTimeout)

				// The SDK may retry sooner than the poll interval after a bad response.
				request := endpoint.RequireConnection(t, pollTimeout)
				m.In(t).For("If-None-Match header after rejected payload").
					Assert(request.Headers.Get("If-None-Match"), m.Not(m.Equal("etag-b")))
				requireValueEventually(t, client, valueA, valueB,
					"SDK did not get payload B after rejecting the corrupt copy; it probably sent that"+
						" copy's ETag and got a 304")
			})
		}
	})
}
