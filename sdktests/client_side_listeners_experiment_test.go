package sdktests

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/launchdarkly/sdk-test-harness/v3/mockld"

	"github.com/stretchr/testify/assert"
)

func TestExperimentExposureFlagAfterKeepsValueAndVariation(t *testing.T) {
	before := experimentExposureFlagBefore()
	after := experimentExposureFlagAfter()

	assert.Equal(t, before.Value, after.Value)
	assert.Equal(t, before.Variation, after.Variation)
}

func TestExperimentExposureFlagAfterChangesExperimentFields(t *testing.T) {
	before := experimentExposureFlagBefore()
	after := experimentExposureFlagAfter()

	assert.False(t, before.TrackEvents)
	assert.False(t, before.TrackReason)
	assert.False(t, before.Reason.Value().IsInExperiment())

	assert.True(t, after.TrackEvents)
	assert.True(t, after.TrackReason)
	assert.True(t, after.Reason.Value().IsInExperiment())
	assert.Greater(t, after.Version, before.Version)
	assert.Greater(t, after.FlagVersion.Value(), before.FlagVersion.Value())
}

func TestExperimentExposureFlagForNewContextKeepsVersions(t *testing.T) {
	before := experimentExposureFlagBefore()
	forNewContext := experimentExposureFlagForNewContext()

	assert.Equal(t, before.Value, forNewContext.Value)
	assert.Equal(t, before.Variation, forNewContext.Variation)
	assert.Equal(t, before.Version, forNewContext.Version)
	assert.Equal(t, before.FlagVersion, forNewContext.FlagVersion)

	assert.True(t, forNewContext.TrackEvents)
	assert.True(t, forNewContext.TrackReason)
	assert.True(t, forNewContext.Reason.Value().IsInExperiment())
}

func TestExperimentExposureDataHasOnlyTheFlag(t *testing.T) {
	flag := experimentExposureFlagAfter()

	assert.Equal(t, mockld.ClientSDKData{experimentExposureFlagKey: flag}, experimentExposureData(flag))
}

func experimentExposureBodyHandler(body string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(body))
	})
}

func newExperimentExposureUpdateGateForTest() *experimentExposureUpdateGate {
	return newExperimentExposureUpdateGate(
		experimentExposureBodyHandler("before"),
		experimentExposureBodyHandler("update"),
		"test polling service",
	)
}

func TestExperimentExposureUpdateGateServesBeforeRelease(t *testing.T) {
	gate := newExperimentExposureUpdateGateForTest()
	recorder := httptest.NewRecorder()

	gate.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/poll", nil))

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, "before", recorder.Body.String())
	select {
	case <-gate.served:
		t.Fatal("served closed for a pre-release response")
	default:
	}
}

func TestExperimentExposureUpdateGateServesUpdateAfterRelease(t *testing.T) {
	gate := newExperimentExposureUpdateGateForTest()
	close(gate.release)
	recorder := httptest.NewRecorder()

	gate.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/poll", nil))

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, "update", recorder.Body.String())
	select {
	case <-gate.served:
	default:
		t.Fatal("served is open after an update response")
	}
}

func TestExperimentExposureUpdateGateServesConcurrentUpdatesOnce(t *testing.T) {
	gate := newExperimentExposureUpdateGateForTest()
	close(gate.release)
	responses := make(chan *httptest.ResponseRecorder, 2)

	for range 2 {
		go func() {
			recorder := httptest.NewRecorder()
			gate.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/poll", nil))
			responses <- recorder
		}()
	}

	for range 2 {
		recorder := <-responses
		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.Equal(t, "update", recorder.Body.String())
	}
}

// experimentExposureGateTestContext is a helpers.TestContext for the gate unit tests, which
// cannot construct an ldtest.T. Errorf records the message, which the timeout test checks. FailNow
// panics because a real FailNow calls runtime.Goexit, which recover cannot intercept.
type experimentExposureGateTestContext struct {
	failures chan string
}

func (c *experimentExposureGateTestContext) Errorf(format string, args ...interface{}) {
	c.failures <- fmt.Sprintf(format, args...)
}

func (c *experimentExposureGateTestContext) FailNow() {
	panic("experiment exposure gate failure")
}

func (c *experimentExposureGateTestContext) Helper() {}

func TestExperimentExposureUpdateGateDeliverWaitsForUpdateResponse(t *testing.T) {
	updateStarted := make(chan struct{})
	finishUpdate := make(chan struct{})
	gate := newExperimentExposureUpdateGate(
		experimentExposureBodyHandler("before"),
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			close(updateStarted)
			<-finishUpdate
			_, _ = w.Write([]byte("update"))
		}),
		"test polling service",
	)
	context := &experimentExposureGateTestContext{failures: make(chan string, 1)}
	requestDone := make(chan struct{})
	deliverDone := make(chan struct{})

	go func() {
		<-gate.release
		gate.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/poll", nil))
		close(requestDone)
	}()
	go func() {
		gate.deliver(context, time.Second)
		close(deliverDone)
	}()

	<-updateStarted
	returnedEarly := false
	select {
	case <-deliverDone:
		returnedEarly = true
	case <-time.After(100 * time.Millisecond):
	}
	close(finishUpdate)
	<-deliverDone
	<-requestDone

	assert.False(t, returnedEarly, "deliver returned before the update response completed")
	select {
	case failure := <-context.failures:
		t.Fatalf("deliver failed: %s", failure)
	default:
	}
}

func TestExperimentExposureUpdateGateDeliverTimesOut(t *testing.T) {
	gate := newExperimentExposureUpdateGateForTest()
	context := &experimentExposureGateTestContext{failures: make(chan string, 1)}

	assert.PanicsWithValue(t, "experiment exposure gate failure", func() {
		gate.deliver(context, time.Millisecond)
	})

	select {
	case message := <-context.failures:
		assert.Contains(t, message, `"test polling service"`)
		assert.Contains(t, message, "next poll request")
	default:
		t.Fatal("deliver did not report its timeout")
	}
}

func TestExperimentExposureFDv1FallbackSkipThreshold(t *testing.T) {
	assert.False(t, experimentExposureShouldSkipFDv1Fallback(30*time.Second))
	assert.True(t, experimentExposureShouldSkipFDv1Fallback(5*time.Minute))
}
