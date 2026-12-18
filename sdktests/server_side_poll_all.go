package sdktests

import (
	"github.com/launchdarkly/sdk-test-harness/v2/framework/ldtest"
	"github.com/launchdarkly/sdk-test-harness/v2/mockld"
	"github.com/launchdarkly/sdk-test-harness/v2/servicedef"

	m "github.com/launchdarkly/go-test-helpers/v2/matchers"
)

func doServerSidePollTests(t *ldtest.T) {
	t.RequireCapability(servicedef.CapabilityServerSidePolling)

	t.Run("requests", doServerSidePollRequestTests)
	t.Run("payload", doServerSidePollPayloadTests)
	t.Run("retry behavior", doServerSidePollRetryTests)
	t.Run("repeated polls", doServerSideRepeatedPollTests)
	t.Run("etag", doServerSidePollETagTests)
	t.Run("full data set replaces every data kind", func(t *ldtest.T) {
		// Each test waits for a second poll, which comes no sooner than 30 seconds.
		t.LongRunning()
		doServerSideFullTransferTests(t, pollingFullTransfer)
	})
}

func doServerSidePollRequestTests(t *ldtest.T) {
	sdkKey := "my-sdk-key"

	pollTests := NewCommonPollingTests(t, "doServerSidePollRequestTests",
		WithConfig(servicedef.SDKConfigParams{
			Credential: sdkKey,
		}))

	pollTests.RequestMethodAndHeaders(t, sdkKey)
	pollTests.RequestUserAgent(t)

	if t.Capabilities().Has(servicedef.CapabilityHTTPProxy) {
		pollTests.RequestViaHTTPProxy(t)
	}

	pollTests.RequestURLPath(t, func(flagRequestMethod) m.Matcher {
		return m.Equal(mockld.PollingPathServerSide)
	})
}

func doServerSidePollPayloadTests(t *ldtest.T) {
	sdkKey := "my-sdk-key"

	pollTests := NewCommonPollingTests(t, "doServerSidePollPayloadTests",
		WithConfig(servicedef.SDKConfigParams{
			Credential: sdkKey,
		}))

	pollTests.LargePayloads(t)
	pollTests.NonASCIIValues(t)
}
