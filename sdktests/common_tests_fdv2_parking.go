package sdktests

import (
	"fmt"
	"net/http"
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

	"github.com/launchdarkly/go-test-helpers/v2/httphelpers"

	"github.com/stretchr/testify/require"
)

// A first park lasts 2.5 to 5 minutes, a second 5 to 10, and a third 10 to 20, +/- parkMargin.
const (
	parkMargin        = 10 * time.Second
	firstParkMinimum  = 2*time.Minute + 30*time.Second - parkMargin
	firstParkMaximum  = 5*time.Minute + parkMargin
	secondParkMinimum = 5*time.Minute - parkMargin
	secondParkMaximum = 10*time.Minute + parkMargin
	thirdParkMinimum  = 10*time.Minute - parkMargin
	thirdParkMaximum  = 20*time.Minute + parkMargin
)

// After a park, the SDK waits 0.5 to 1 second, so allow 50 ms early and 4 seconds late.
const (
	failoverDelayMinimum = 500*time.Millisecond - 50*time.Millisecond
	failoverDelayMaximum = 1*time.Second + 4*time.Second
)

const (
	// promptRequestTimeout is how long a test waits for a request that the SDK must make at once.
	promptRequestTimeout = 10 * time.Second

	// quietWindow is how long a test waits to make sure that the SDK makes no request.
	quietWindow = 3 * time.Second

	// fallbackConditionTimeout is a generous limit, because each SDK has its own fallback condition.
	fallbackConditionTimeout = 3 * time.Minute

	// recoveryConditionMinimum is the earliest that a 5-minute recovery condition can be met, less a margin.
	recoveryConditionMinimum = 5*time.Minute - 10*time.Second

	// recoveryConditionTimeout allows for a 5-minute recovery condition checked every 10 seconds.
	recoveryConditionTimeout = 5*time.Minute + 15*time.Second

	// healthyStreamDuration is longer than the 60 seconds of healthy streaming that reset a park.
	healthyStreamDuration = 75 * time.Second
)

// unexpectedStatuses returns HTTP statuses that RETRY classifies as unexpected failures.
func unexpectedStatuses() []int {
	return []int{401, 403, 405}
}

// skipIfSynchronizersPark skips a test of the old behavior, in which a 401 retires a synchronizer.
func skipIfSynchronizersPark(t *ldtest.T) {
	if t.Capabilities().Has(servicedef.CapabilityRetryConformanceFDv2) {
		t.SkipWithReason("SDK reports " + servicedef.CapabilityRetryConformanceFDv2 +
			", so it parks a synchronizer after an unexpected failure")
	}
}

// RunSynchronizerParkingTests checks that after an unexpected failure, such as a 401, the SDK stops
// using the synchronizer for a bounded time and then tries it again.
func (c CommonStreamingTests) RunSynchronizerParkingTests(t *ldtest.T) {
	t.RequireCapability(servicedef.CapabilityRetryConformanceFDv2)

	t.Run("fails over at once on an unexpected failure", c.ImmediateFailover)
	t.Run("does not retry a parked synchronizer at the normal rate", c.NoRetryWhileParked)
	t.Run("Retry-After does not shorten a park", c.ShortRetryAfter)
	t.Run("does not park after a normal failure", c.NormalFailure)
	if c.isClientSide {
		t.Run("identify clears park state", c.IdentifyClearsPark)
	}
	t.Run("fallback directive with an unexpected failure starts no other FDv2 synchronizer", c.DirectiveOn401)

	t.Run("retries a parked synchronizer when its park ends", c.RetryWhenParkEnds)
	t.Run("makes a second park in a row longer", c.LongerSecondPark)
	t.Run("makes repeated poll parks longer", c.LongerPollParks)
	t.Run("resets the park length after a healthy stream", c.HealthyStreamResetsPark)
	t.Run("does not reset the park length after a short stream", c.ShortStreamKeepsPark)
	t.Run("resets the park length after two successful polls", c.TwoPollsResetPark)
	t.Run("returns to a parked synchronizer after its park and the recovery condition", c.RecoveryAfterPark)
	t.Run("starts the synchronizer after the parked one", c.NextAfterPark)
	t.Run("parks the FDv1 fallback synchronizer during directed fallback", c.FDv1FallbackPark)
	t.Run("wraps around to the first synchronizer on a fallback condition", c.FallbackWrapsAround)
}

// ImmediateFailover checks that the SDK moves to the next synchronizer at once.
func (c CommonStreamingTests) ImmediateFailover(t *ldtest.T) {
	// requireFailover checks that the second synchronizer starts within the failover delay.
	requireFailover := func(
		t *ldtest.T, client *SDKClient, secondEndpoint *harness.MockEndpoint, failed harness.IncomingRequestInfo,
	) {
		_ = requireRequestBetween(t, secondEndpoint, failed.Time, failoverDelayMinimum, failoverDelayMaximum)
		requireFlagValue(t, client, c.flagEvaluationContext, finalValue)
	}

	t.Run("streaming initial connect", func(t *ldtest.T) {
		if c.isClientSide {
			t.RequireCapability(servicedef.CapabilityClientEventSourceHTTPErrors)
		}
		for _, status := range unexpectedStatuses() {
			t.Run(fmt.Sprintf("error %d", status), func(t *ldtest.T) {
				firstEndpoint := c.newStreamEndpoint(t, "first streaming service", httphelpers.HandlerWithStatus(status))
				secondEndpoint := c.newStreamEndpoint(t, "second streaming service", c.newStream(t, 2, finalValue))
				client := c.newParkingClient(t,
					WithStreamingSynchronizer(baseStreamConfig(firstEndpoint)),
					WithStreamingSynchronizer(baseStreamConfig(secondEndpoint)))

				failed := requireStreamConnection(t, firstEndpoint, promptRequestTimeout)
				requireFailover(t, client, secondEndpoint, failed)
			})
		}
	})

	t.Run("streaming reconnect", func(t *ldtest.T) {
		if c.isClientSide {
			t.RequireCapability(servicedef.CapabilityClientEventSourceHTTPErrors)
		}
		for _, status := range unexpectedStatuses() {
			t.Run(fmt.Sprintf("error %d", status), func(t *ldtest.T) {
				handler := httphelpers.SequentialHandler(
					c.newStream(t, 1, initialValue),       // 1st: valid data
					httphelpers.HandlerWithStatus(status), // 2nd: unexpected error on reconnect
				)
				firstEndpoint := c.newStreamEndpoint(t, "first streaming service", handler)
				secondEndpoint := c.newStreamEndpoint(t, "second streaming service", c.newStream(t, 2, finalValue))
				client := c.newParkingClient(t,
					WithStreamingSynchronizer(baseStreamConfig(firstEndpoint)),
					WithStreamingSynchronizer(baseStreamConfig(secondEndpoint)))

				request1 := requireStreamConnection(t, firstEndpoint, promptRequestTimeout)
				requireFlagValue(t, client, c.flagEvaluationContext, initialValue)
				request1.Cancel()

				failed := requireStreamConnection(t, firstEndpoint, promptRequestTimeout)
				requireFailover(t, client, secondEndpoint, failed)
			})
		}
	})

	t.Run("polling initial poll", func(t *ldtest.T) {
		for _, status := range unexpectedStatuses() {
			t.Run(fmt.Sprintf("error %d", status), func(t *ldtest.T) {
				firstEndpoint := newSynchronizerEndpoint(t, "first polling service", httphelpers.HandlerWithStatus(status))
				secondEndpoint := c.newStreamEndpoint(t, "second streaming service", c.newStream(t, 2, finalValue))
				client := c.newParkingClient(t,
					WithPollingSynchronizer(servicedef.SDKConfigPollingParams{BaseURI: firstEndpoint.BaseURL()}),
					WithStreamingSynchronizer(baseStreamConfig(secondEndpoint)))

				failed := firstEndpoint.RequireConnection(t, promptRequestTimeout)
				requireFailover(t, client, secondEndpoint, failed)
			})
		}
	})
}

// NoRetryWhileParked checks that after an unexpected failure, the SDK waits longer than normal to
// retry a stream. There is no polling case, because a poll normally waits its poll interval: at
// least 30 seconds, which is too long here, and 5 minutes on mobile, which no first park exceeds.
func (c CommonStreamingTests) NoRetryWhileParked(t *ldtest.T) {
	if c.isClientSide {
		t.RequireCapability(servicedef.CapabilityClientEventSourceHTTPErrors)
	}

	t.Run("streaming initial connect", func(t *ldtest.T) {
		for _, status := range unexpectedStatuses() {
			t.Run(fmt.Sprintf("error %d", status), func(t *ldtest.T) {
				endpoint := c.newStreamEndpoint(t, "streaming service", httphelpers.HandlerWithStatus(status))
				_ = c.newParkingClient(t, WithStreamingSynchronizer(baseStreamConfig(endpoint)))

				_ = requireStreamConnection(t, endpoint, promptRequestTimeout)
				// The stream's initial retry delay is 1 ms, so a normal retry would come within milliseconds.
				endpoint.RequireNoMoreConnections(t, quietWindow)
			})
		}
	})

	t.Run("streaming reconnect", func(t *ldtest.T) {
		for _, status := range unexpectedStatuses() {
			t.Run(fmt.Sprintf("error %d", status), func(t *ldtest.T) {
				handler := httphelpers.SequentialHandler(
					c.newStream(t, 1, initialValue),       // 1st: valid data
					httphelpers.HandlerWithStatus(status), // 2nd: unexpected error on reconnect
				)
				endpoint := c.newStreamEndpoint(t, "streaming service", handler)
				client := c.newParkingClient(t, WithStreamingSynchronizer(baseStreamConfig(endpoint)))

				request1 := requireStreamConnection(t, endpoint, promptRequestTimeout)
				requireFlagValue(t, client, c.flagEvaluationContext, initialValue)
				request1.Cancel()

				_ = requireStreamConnection(t, endpoint, promptRequestTimeout)
				// The stream's initial retry delay is 1 ms, so a normal retry would come within milliseconds.
				endpoint.RequireNoMoreConnections(t, quietWindow)
			})
		}
	})
}

// ShortRetryAfter checks that a Retry-After shorter than the park does not make the SDK retry sooner.
func (c CommonStreamingTests) ShortRetryAfter(t *ldtest.T) {
	if c.isClientSide {
		t.RequireCapability(servicedef.CapabilityClientEventSourceHTTPErrors)
	}

	handler := httphelpers.HandlerWithResponse(401, http.Header{"Retry-After": []string{"1"}}, nil)
	endpoint := c.newStreamEndpoint(t, "streaming service", handler)
	_ = c.newParkingClient(t, WithStreamingSynchronizer(baseStreamConfig(endpoint)))

	_ = requireStreamConnection(t, endpoint, promptRequestTimeout)
	// The server asks for a retry after 1 second, but a park lasts at least 2.5 minutes.
	endpoint.RequireNoMoreConnections(t, quietWindow)
}

// NormalFailure checks that a 503 makes the SDK retry the same synchronizer instead of parking it.
func (c CommonStreamingTests) NormalFailure(t *ldtest.T) {
	handler := httphelpers.SequentialHandler(
		httphelpers.HandlerWithStatus(503), // 1st: normal error
		c.newStream(t, 1, initialValue),    // 2nd: valid data
	)
	firstEndpoint := c.newStreamEndpoint(t, "first streaming service", handler)
	secondEndpoint := c.newStreamEndpoint(t, "second streaming service", c.newStream(t, 2, finalValue))
	client := c.newParkingClient(t,
		WithStreamingSynchronizer(baseStreamConfig(firstEndpoint)),
		WithStreamingSynchronizer(baseStreamConfig(secondEndpoint)))

	_ = requireStreamConnection(t, firstEndpoint, promptRequestTimeout)
	_ = requireStreamConnection(t, firstEndpoint, promptRequestTimeout)
	requireFlagValue(t, client, c.flagEvaluationContext, initialValue)
	secondEndpoint.RequireNoMoreConnections(t, quietWindow)
}

// IdentifyClearsPark checks that identify makes a client-side SDK retry a parked stream at once.
func (c CommonStreamingTests) IdentifyClearsPark(t *ldtest.T) {
	t.RequireCapability(servicedef.CapabilityClientEventSourceHTTPErrors)

	handler := httphelpers.SequentialHandler(
		httphelpers.HandlerWithStatus(401), // 1st: unexpected error
		c.newStream(t, 1, initialValue),    // 2nd: valid data after identify
	)
	endpoint := c.newStreamEndpoint(t, "streaming service", handler)
	client := c.newParkingClient(t, WithStreamingSynchronizer(baseStreamConfig(endpoint)))

	_ = requireStreamConnection(t, endpoint, promptRequestTimeout)
	client.SendIdentifyEvent(t, c.contextFactory.NextUniqueContext())
	_ = requireStreamConnection(t, endpoint, promptRequestTimeout)
}

// DirectiveOn401 checks that a directive on a 401 starts the FDv1 fallback, not the next synchronizer.
func (c CommonStreamingTests) DirectiveOn401(t *ldtest.T) {
	t.RequireCapability(servicedef.CapabilityFDv1Fallback)
	if c.isClientSide {
		t.RequireCapability(servicedef.CapabilityClientEventSourceHTTPErrors)
	}

	firstEndpoint := c.newStreamEndpoint(t, "first streaming service",
		httphelpers.HandlerWithResponse(401, http.Header{"X-LD-FD-Fallback": []string{"true"}}, nil))
	secondEndpoint := c.newStreamEndpoint(t, "second streaming service", c.newStream(t, 2, finalValue))
	fdv1Endpoint := newSynchronizerEndpoint(t, "FDv1 polling service",
		httphelpers.HandlerWithResponse(200, http.Header{"Content-Type": []string{"application/json"}},
			fdv1FallbackBody(t, c, updatedValue)))
	_ = c.newParkingClient(t,
		WithServiceEndpoints(servicedef.SDKConfigServiceEndpointsParams{
			Streaming: firstEndpoint.BaseURL(),
			Polling:   fdv1Endpoint.BaseURL(),
		}),
		WithStreamingSynchronizer(baseStreamConfig(firstEndpoint)),
		WithStreamingSynchronizer(baseStreamConfig(secondEndpoint)),
		WithFDv1Fallback(servicedef.SDKConfigPollingParams{BaseURI: fdv1Endpoint.BaseURL()}))

	_ = requireStreamConnection(t, firstEndpoint, promptRequestTimeout)
	request := fdv1Endpoint.RequireConnection(t, promptRequestTimeout)
	require.True(t, fdv1FallbackPollPathMatches(c.sdkKind, request.URL.Path),
		"the FDv1 fallback endpoint got a request for %s, which is not an FDv1 poll", request.URL.Path)
	secondEndpoint.RequireNoMoreConnections(t, quietWindow)
}

// RetryWhenParkEnds checks that the SDK retries a parked synchronizer when its park ends, and not before.
func (c CommonStreamingTests) RetryWhenParkEnds(t *ldtest.T) {
	t.LongRunning()

	t.Run("streaming initial connect", func(t *ldtest.T) {
		if c.isClientSide {
			t.RequireCapability(servicedef.CapabilityClientEventSourceHTTPErrors)
		}
		handler := httphelpers.SequentialHandler(
			httphelpers.HandlerWithStatus(401), // 1st: unexpected error
			c.newStream(t, 1, initialValue),    // 2nd: valid data after the park
		)
		endpoint := c.newStreamEndpoint(t, "streaming service", handler)
		client := c.newParkingClient(t, WithStreamingSynchronizer(baseStreamConfig(endpoint)))

		failed := requireStreamConnection(t, endpoint, promptRequestTimeout)
		_ = requireRequestBetween(t, endpoint, failed.Time, firstParkMinimum, firstParkMaximum)
		requireFlagValue(t, client, c.flagEvaluationContext, initialValue)
	})

	t.Run("streaming reconnect", func(t *ldtest.T) {
		if c.isClientSide {
			t.RequireCapability(servicedef.CapabilityClientEventSourceHTTPErrors)
		}
		handler := httphelpers.SequentialHandler(
			c.newStream(t, 1, initialValue),    // 1st: valid data
			httphelpers.HandlerWithStatus(401), // 2nd: unexpected error on reconnect
			c.newStream(t, 2, updatedValue),    // 3rd: valid data after the park
		)
		endpoint := c.newStreamEndpoint(t, "streaming service", handler)
		client := c.newParkingClient(t, WithStreamingSynchronizer(baseStreamConfig(endpoint)))

		request1 := requireStreamConnection(t, endpoint, promptRequestTimeout)
		requireFlagValue(t, client, c.flagEvaluationContext, initialValue)
		request1.Cancel()

		failed := requireStreamConnection(t, endpoint, promptRequestTimeout)
		_ = requireRequestBetween(t, endpoint, failed.Time, firstParkMinimum, firstParkMaximum)
		requireFlagValue(t, client, c.flagEvaluationContext, updatedValue)
	})

	t.Run("polling initial poll", func(t *ldtest.T) {
		handler := httphelpers.SequentialHandler(
			httphelpers.HandlerWithStatus(401), // 1st: unexpected error
			c.newPoll(t, 1, initialValue),      // 2nd: valid data after the park
		)
		endpoint := newSynchronizerEndpoint(t, "polling service", handler)
		client := c.newParkingClient(t,
			WithPollingSynchronizer(servicedef.SDKConfigPollingParams{BaseURI: endpoint.BaseURL()}))

		failed := endpoint.RequireConnection(t, promptRequestTimeout)
		// A mobile SDK polls at most every 5 minutes, so on mobile a normal retry also falls in this window.
		_ = requireRequestBetween(t, endpoint, failed.Time, firstParkMinimum, firstParkMaximum)
		requireFlagValue(t, client, c.flagEvaluationContext, initialValue)
	})
}

// LongerSecondPark checks that a second unexpected failure in a row makes the park longer.
func (c CommonStreamingTests) LongerSecondPark(t *ldtest.T) {
	t.LongRunning()
	if c.isClientSide {
		t.RequireCapability(servicedef.CapabilityClientEventSourceHTTPErrors)
	}

	handler := httphelpers.SequentialHandler(
		httphelpers.HandlerWithStatus(401), // 1st: unexpected error
		httphelpers.HandlerWithStatus(401), // 2nd: unexpected error after the first park
		c.newStream(t, 1, initialValue),    // 3rd: valid data after the second park
	)
	endpoint := c.newStreamEndpoint(t, "streaming service", handler)
	_ = c.newParkingClient(t, WithStreamingSynchronizer(baseStreamConfig(endpoint)))

	failed1 := requireStreamConnection(t, endpoint, promptRequestTimeout)
	failed2 := requireRequestBetween(t, endpoint, failed1.Time, firstParkMinimum, firstParkMaximum)
	_ = requireRequestBetween(t, endpoint, failed2.Time, secondParkMinimum, secondParkMaximum)
}

// LongerPollParks checks that repeated unexpected failures of a poll make each park longer.
func (c CommonStreamingTests) LongerPollParks(t *ldtest.T) {
	t.LongRunning()
	interval := NewCommonPollingTests(t, "synchronizerParking").pollIntervals(t).Min
	if interval < firstParkMinimum {
		t.SkipWithReason("this SDK retries a failed poll before any park can end, " +
			"so a first park already shows the difference")
	}

	unauthorized := httphelpers.HandlerWithStatus(401)
	handler := httphelpers.SequentialHandler(
		unauthorized,                  // 1st: unexpected error
		unauthorized,                  // 2nd: unexpected error after the first park
		unauthorized,                  // 3rd: unexpected error after the second park
		c.newPoll(t, 1, initialValue), // 4th: valid data after the third park
	)
	endpoint := newSynchronizerEndpoint(t, "polling service", handler)
	intervalMS := uint64(interval.Milliseconds()) //nolint:gosec
	_ = c.newParkingClient(t, WithPollingSynchronizer(servicedef.SDKConfigPollingParams{
		BaseURI:        endpoint.BaseURL(),
		PollIntervalMS: o.Some(ldtime.UnixMillisecondTime(intervalMS)),
	}))

	failed1 := endpoint.RequireConnection(t, promptRequestTimeout)
	failed2 := requireRequestBetween(t, endpoint, failed1.Time, firstParkMinimum, firstParkMaximum)
	failed3 := requireRequestBetween(t, endpoint, failed2.Time, secondParkMinimum, secondParkMaximum)
	// A normal retry would come at the 5-minute poll interval, long before the third park can end.
	_ = requireRequestBetween(t, endpoint, failed3.Time, thirdParkMinimum, thirdParkMaximum)
}

// HealthyStreamResetsPark checks that 60 seconds of healthy streaming reset the park length.
// An SDK that does not reset passes only when its second park ends before 5:10, about 3% of the time.
func (c CommonStreamingTests) HealthyStreamResetsPark(t *ldtest.T) {
	t.LongRunning()
	if c.isClientSide {
		t.RequireCapability(servicedef.CapabilityClientEventSourceHTTPErrors)
	}

	handler := httphelpers.SequentialHandler(
		httphelpers.HandlerWithStatus(401), // 1st: unexpected error
		c.newStream(t, 1, initialValue),    // 2nd: healthy stream after the park
		httphelpers.HandlerWithStatus(401), // 3rd: unexpected error on reconnect
		c.newStream(t, 2, updatedValue),    // 4th: valid data after the next park
	)
	endpoint := c.newStreamEndpoint(t, "streaming service", handler)
	client := c.newParkingClient(t, WithStreamingSynchronizer(baseStreamConfig(endpoint)))

	failed1 := requireStreamConnection(t, endpoint, promptRequestTimeout)
	healthy := requireRequestBetween(t, endpoint, failed1.Time, firstParkMinimum, firstParkMaximum)
	requireFlagValue(t, client, c.flagEvaluationContext, initialValue)
	endpoint.RequireNoMoreConnections(t, healthyStreamDuration)
	healthy.Cancel()

	failed2 := requireStreamConnection(t, endpoint, promptRequestTimeout)
	_ = requireRequestBetween(t, endpoint, failed2.Time, firstParkMinimum, firstParkMaximum)
}

// ShortStreamKeepsPark checks that a stream that closes before 60 seconds does not reset the park length.
func (c CommonStreamingTests) ShortStreamKeepsPark(t *ldtest.T) {
	t.LongRunning()
	if c.isClientSide {
		t.RequireCapability(servicedef.CapabilityClientEventSourceHTTPErrors)
	}

	handler := httphelpers.SequentialHandler(
		httphelpers.HandlerWithStatus(401), // 1st: unexpected error
		c.newStream(t, 1, initialValue),    // 2nd: short stream after the park
		httphelpers.HandlerWithStatus(401), // 3rd: unexpected error on reconnect
		c.newStream(t, 2, updatedValue),    // 4th: valid data after the next park
	)
	endpoint := c.newStreamEndpoint(t, "streaming service", handler)
	client := c.newParkingClient(t, WithStreamingSynchronizer(baseStreamConfig(endpoint)))

	failed1 := requireStreamConnection(t, endpoint, promptRequestTimeout)
	short := requireRequestBetween(t, endpoint, failed1.Time, firstParkMinimum, firstParkMaximum)
	requireFlagValue(t, client, c.flagEvaluationContext, initialValue)
	short.Cancel()

	failed2 := requireStreamConnection(t, endpoint, promptRequestTimeout)
	_ = requireRequestBetween(t, endpoint, failed2.Time, secondParkMinimum, secondParkMaximum)
}

// TwoPollsResetPark checks that two successful polls reset the park length.
func (c CommonStreamingTests) TwoPollsResetPark(t *ldtest.T) {
	t.LongRunning()

	// Client-side SDKs clamp the poll interval to a minimum, so the test asks for the minimum.
	interval := NewCommonPollingTests(t, "synchronizerParking").pollIntervals(t).Min
	poll := c.newPoll(t, 1, initialValue)
	handler := httphelpers.SequentialHandler(
		httphelpers.HandlerWithStatus(401), // 1st: unexpected error
		poll,                               // 2nd: first successful poll, after the park
		poll,                               // 3rd: second successful poll, which resets the park length
		httphelpers.HandlerWithStatus(401), // 4th: unexpected error
		poll,                               // 5th: valid data after the next park
	)
	endpoint := newSynchronizerEndpoint(t, "polling service", handler)
	intervalMS := uint64(interval.Milliseconds()) //nolint:gosec
	_ = c.newParkingClient(t, WithPollingSynchronizer(servicedef.SDKConfigPollingParams{
		BaseURI:        endpoint.BaseURL(),
		PollIntervalMS: o.Some(ldtime.UnixMillisecondTime(intervalMS)),
	}))

	// A mobile SDK polls at most every 5 minutes, so on mobile a normal retry also falls in these windows.
	failed1 := endpoint.RequireConnection(t, promptRequestTimeout)
	_ = requireRequestBetween(t, endpoint, failed1.Time, firstParkMinimum, firstParkMaximum)
	_ = endpoint.RequireConnection(t, interval+promptRequestTimeout)
	failed2 := endpoint.RequireConnection(t, interval+promptRequestTimeout)
	_ = requireRequestBetween(t, endpoint, failed2.Time, firstParkMinimum, firstParkMaximum)
}

// RecoveryAfterPark checks that the SDK returns to a parked synchronizer only after its park ends
// and the active synchronizer meets its recovery condition.
func (c CommonStreamingTests) RecoveryAfterPark(t *ldtest.T) {
	t.LongRunning()
	if c.isClientSide {
		t.RequireCapability(servicedef.CapabilityClientEventSourceHTTPErrors)
	}

	firstHandler := httphelpers.SequentialHandler(
		httphelpers.HandlerWithStatus(401), // 1st: unexpected error
		c.newStream(t, 2, updatedValue),    // 2nd: valid data after the recovery
	)
	firstEndpoint := c.newStreamEndpoint(t, "first streaming service", firstHandler)
	secondHandler := httphelpers.SequentialHandler(
		httphelpers.HandlerWithStatus(503), // 1st: normal error, which starts the fallback condition
		silentStreamHandler(),              // 2nd: an open stream with no data, so the SDK does not retry
	)
	secondEndpoint := c.newStreamEndpoint(t, "second streaming service", secondHandler)
	thirdStream := c.newStream(t, 1, initialValue)
	thirdEndpoint := c.newStreamEndpoint(t, "third streaming service", thirdStream)
	client := c.newParkingClient(t,
		WithStreamingSynchronizer(baseStreamConfig(firstEndpoint)),
		WithStreamingSynchronizer(baseStreamConfig(secondEndpoint)),
		WithStreamingSynchronizer(baseStreamConfig(thirdEndpoint)))

	_ = requireStreamConnection(t, firstEndpoint, promptRequestTimeout)
	_ = requireStreamConnection(t, secondEndpoint, promptRequestTimeout)
	_ = requireStreamConnection(t, secondEndpoint, promptRequestTimeout)
	thirdRequest := requireStreamConnection(t, thirdEndpoint, fallbackConditionTimeout)
	requireFlagValue(t, client, c.flagEvaluationContext, initialValue)
	keepStreamAlive(t, thirdStream)

	// The SDK returns to the first synchronizer when the third one meets its recovery condition.
	_ = requireRequestBetween(t, firstEndpoint, thirdRequest.Time, recoveryConditionMinimum, recoveryConditionTimeout)
	requireFlagValue(t, client, c.flagEvaluationContext, updatedValue)
	secondEndpoint.RequireNoMoreConnections(t, quietWindow)
}

// NextAfterPark checks that after a park, the SDK starts the synchronizer after the parked one.
func (c CommonStreamingTests) NextAfterPark(t *ldtest.T) {
	t.LongRunning()
	if c.isClientSide {
		t.RequireCapability(servicedef.CapabilityClientEventSourceHTTPErrors)
	}

	firstHandler := httphelpers.SequentialHandler(
		httphelpers.HandlerWithStatus(503), // 1st: normal error, which starts the fallback condition
		silentStreamHandler(),              // 2nd: an open stream with no data, so the SDK does not retry
	)
	firstEndpoint := c.newStreamEndpoint(t, "first streaming service", firstHandler)
	secondEndpoint := c.newStreamEndpoint(t, "second streaming service", httphelpers.HandlerWithStatus(401))
	thirdEndpoint := c.newStreamEndpoint(t, "third streaming service", c.newStream(t, 1, initialValue))
	client := c.newParkingClient(t,
		WithStreamingSynchronizer(baseStreamConfig(firstEndpoint)),
		WithStreamingSynchronizer(baseStreamConfig(secondEndpoint)),
		WithStreamingSynchronizer(baseStreamConfig(thirdEndpoint)))

	_ = requireStreamConnection(t, firstEndpoint, promptRequestTimeout)
	_ = requireStreamConnection(t, firstEndpoint, promptRequestTimeout)
	// The first synchronizer stays interrupted until it trips its fallback condition, so the second one starts.
	failed := requireStreamConnection(t, secondEndpoint, fallbackConditionTimeout)
	_ = requireRequestBetween(t, thirdEndpoint, failed.Time, failoverDelayMinimum, failoverDelayMaximum)
	requireFlagValue(t, client, c.flagEvaluationContext, initialValue)
	firstEndpoint.RequireNoMoreConnections(t, quietWindow)
}

// FDv1FallbackPark checks that the SDK parks a failed FDv1 fallback and retries it when the park ends.
func (c CommonStreamingTests) FDv1FallbackPark(t *ldtest.T) {
	t.LongRunning()
	t.RequireCapability(servicedef.CapabilityFDv1Fallback)
	if c.isClientSide {
		t.RequireCapability(servicedef.CapabilityClientEventSourceHTTPErrors)
	}

	streamEndpoint := c.newStreamEndpoint(t, "streaming service",
		httphelpers.HandlerWithResponse(500, http.Header{"X-LD-FD-Fallback": []string{"true"}}, nil))
	fdv1Data := httphelpers.HandlerWithResponse(200, http.Header{"Content-Type": []string{"application/json"}},
		fdv1FallbackBody(t, c, updatedValue))
	fdv1Handler := httphelpers.SequentialHandler(
		httphelpers.HandlerWithStatus(401), // 1st: unexpected error
		fdv1Data,                           // 2nd: valid data after the park
	)
	fdv1Endpoint := newSynchronizerEndpoint(t, "FDv1 polling service", fdv1Handler)
	_ = c.newParkingClient(t,
		WithServiceEndpoints(servicedef.SDKConfigServiceEndpointsParams{
			Streaming: streamEndpoint.BaseURL(),
			Polling:   fdv1Endpoint.BaseURL(),
		}),
		WithStreamingSynchronizer(baseStreamConfig(streamEndpoint)),
		WithFDv1Fallback(servicedef.SDKConfigPollingParams{BaseURI: fdv1Endpoint.BaseURL()}))

	_ = requireStreamConnection(t, streamEndpoint, promptRequestTimeout)
	failed := fdv1Endpoint.RequireConnection(t, promptRequestTimeout)
	require.True(t, fdv1FallbackPollPathMatches(c.sdkKind, failed.URL.Path),
		"the FDv1 fallback endpoint got a request for %s, which is not an FDv1 poll", failed.URL.Path)
	// A mobile SDK polls at most every 5 minutes, so on mobile a normal retry also falls in this window.
	_ = requireRequestBetween(t, fdv1Endpoint, failed.Time, firstParkMinimum, firstParkMaximum)
}

// FallbackWrapsAround checks that a fallback condition on the last synchronizer moves back to the first.
func (c CommonStreamingTests) FallbackWrapsAround(t *ldtest.T) {
	t.LongRunning()

	firstHandler := httphelpers.SequentialHandler(
		httphelpers.HandlerWithStatus(503), // 1st: normal error, which starts the fallback condition
		silentStreamHandler(),              // 2nd: an open stream with no data, so the SDK does not retry
		c.newStream(t, 1, initialValue),    // 3rd: valid data after the wrap-around
	)
	firstEndpoint := c.newStreamEndpoint(t, "first streaming service", firstHandler)
	secondHandler := httphelpers.SequentialHandler(
		httphelpers.HandlerWithStatus(503), // 1st: normal error, which starts the fallback condition
		silentStreamHandler(),              // 2nd: an open stream with no data, so the SDK does not retry
	)
	secondEndpoint := c.newStreamEndpoint(t, "second streaming service", secondHandler)
	client := c.newParkingClient(t,
		WithStreamingSynchronizer(baseStreamConfig(firstEndpoint)),
		WithStreamingSynchronizer(baseStreamConfig(secondEndpoint)))

	_ = requireStreamConnection(t, firstEndpoint, promptRequestTimeout)
	_ = requireStreamConnection(t, firstEndpoint, promptRequestTimeout)
	_ = requireStreamConnection(t, secondEndpoint, fallbackConditionTimeout)
	_ = requireStreamConnection(t, secondEndpoint, promptRequestTimeout)
	_ = requireStreamConnection(t, firstEndpoint, fallbackConditionTimeout)
	requireFlagValue(t, client, c.flagEvaluationContext, initialValue)
}

// newParkingClient creates a client that does not wait to initialize, since a park can delay that.
func (c CommonStreamingTests) newParkingClient(t *ldtest.T, configurers ...SDKConfigurer) *SDKClient {
	return c.newFDv2SDKClient(t, append([]SDKConfigurer{WithWaitToStart(time.Millisecond, true)}, configurers...)...)
}

// requireRequestBetween waits for the next request, which must come minWait to maxWait after from.
func requireRequestBetween(
	t *ldtest.T,
	endpoint *harness.MockEndpoint,
	from time.Time,
	minWait, maxWait time.Duration,
) harness.IncomingRequestInfo {
	t.Helper()
	request := requireStreamConnection(t, endpoint, time.Until(from.Add(maxWait)))
	if wait := request.Time.Sub(from); wait < minWait {
		t.Errorf("the request came after %s, but the minimum wait is %s", wait, minWait)
		t.FailNow()
	}
	return request
}

// requireFlagValue waits until the client evaluates the flag to the value.
func requireFlagValue(t *ldtest.T, client *SDKClient, context ldcontext.Context, value ldvalue.Value) {
	h.RequireEventually(t, func() bool {
		return basicEvaluateFlag(t, client, "flag-key", context, defaultValue).Equal(value)
	}, time.Second*5, time.Millisecond*50, "timed out waiting for the flag to have the value %s", value)
}

// newStream returns a streaming service whose data sets the flag to the value.
func (c CommonStreamingTests) newStream(t *ldtest.T, version int, value ldvalue.Value) *mockld.StreamingService {
	return mockld.NewStreamingService(c.makeSDKDataWithFlag(version, value), c.sdkKind, t.DebugLogger())
}

// newPoll returns a polling service whose data sets the flag to the value.
func (c CommonStreamingTests) newPoll(t *ldtest.T, version int, value ldvalue.Value) *mockld.PollingService {
	return mockld.NewPollingService(c.makeSDKDataWithFlag(version, value), c.sdkKind, t.DebugLogger())
}

// newStreamEndpoint creates a mock endpoint for a streaming synchronizer.
func (c CommonStreamingTests) newStreamEndpoint(
	t *ldtest.T,
	description string,
	handler http.Handler,
) *harness.MockEndpoint {
	// The Roku SDK sends a handshake before each stream request, so answer it outside the handler.
	if c.sdkKind == mockld.RokuSDK {
		handler = mockld.NewRokuStreamHandler(handler)
	}
	return newSynchronizerEndpoint(t, description, handler)
}

// newSynchronizerEndpoint creates a mock endpoint that closes when the test ends.
func newSynchronizerEndpoint(t *ldtest.T, description string, handler http.Handler) *harness.MockEndpoint {
	endpoint := requireContext(t).harness.NewMockEndpoint(handler, t.DebugLogger(),
		harness.MockEndpointDescription(description))
	t.Defer(endpoint.Close)
	return endpoint
}
