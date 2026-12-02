package sdktests

import (
	"time"

	"github.com/launchdarkly/sdk-test-harness/v3/framework/ldtest"
	"github.com/launchdarkly/sdk-test-harness/v3/servicedef"
)

// A first park lasts 2.5 to 5 minutes and a second park 5 to 10 minutes, +/- parkMargin.
const (
	parkMargin        = 10 * time.Second
	firstParkMinimum  = 2*time.Minute + 30*time.Second - parkMargin
	firstParkMaximum  = 5*time.Minute + parkMargin
	secondParkMinimum = 5*time.Minute - parkMargin
	secondParkMaximum = 10*time.Minute + parkMargin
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
