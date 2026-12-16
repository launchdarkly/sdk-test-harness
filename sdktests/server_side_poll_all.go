package sdktests

import (
	"github.com/launchdarkly/sdk-test-harness/v3/framework/ldtest"
	"github.com/launchdarkly/sdk-test-harness/v3/mockld"
	"github.com/launchdarkly/sdk-test-harness/v3/servicedef"

	m "github.com/launchdarkly/go-test-helpers/v2/matchers"
)

func doServerSidePollTests(t *ldtest.T) {
	t.RequireCapability(servicedef.CapabilityServerSidePolling)

	t.Run("requests", doServerSidePollRequestTests)
	t.Run("payload", doServerSidePollPayloadTests)
	t.Run("fdv2 basis", doServerSidePollFDv2BasisTests)
	t.Run("fdv2 full transfer replaces every data kind", func(t *ldtest.T) {
		doServerSideFDv2FullTransferTests(t, pollingFullTransfer)
	})
	t.Run("interval", func(t *ldtest.T) {
		doPollIntervalTests(t, WithCredential("my-sdk-key"))
	})
	t.Run("etag", doServerSidePollETagTests)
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
}
