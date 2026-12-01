package servicedef

import (
	"github.com/launchdarkly/sdk-test-harness/v2/serviceinfo"
)

const (
	CapabilityClientSide         = "client-side"
	CapabilityServerSide         = "server-side"
	CapabilityStronglyTyped      = "strongly-typed"
	CapabilityMobile             = "mobile"
	CapabilityPHP                = "php"
	CapabilityRoku               = "roku"
	CapabilitySingleton          = "singleton"
	CapabilityClientIndependence = "client-independence"

	CapabilityAllFlagsWithReasons                = "all-flags-with-reasons"
	CapabilityAllFlagsClientSideOnly             = "all-flags-client-side-only"
	CapabilityAllFlagsDetailsOnlyForTrackedFlags = "all-flags-details-only-for-tracked-flags"

	CapabilityBigSegments                 = "big-segments"
	CapabilityContextType                 = "context-type"
	CapabilityContextComparison           = "context-comparison"
	CapabilitySecureModeHash              = "secure-mode-hash"
	CapabilityServerSidePolling           = "server-side-polling"
	CapabilityServiceEndpoints            = "service-endpoints"
	CapabilityTags                        = "tags"
	CapabilityUserType                    = "user-type"
	CapabilityFiltering                   = "filtering"
	CapabilityFilteringStrict             = "filtering-strict"
	CapabilityAutoEnvAttributes           = "auto-env-attributes"
	CapabilityMigrations                  = "migrations"
	CapabilityEventSampling               = "event-sampling"
	CapabilityEventGzip                   = "event-gzip"
	CapabilityOptionalEventGzip           = "optional-event-gzip"
	CapabilityEventDeliveryCooldown       = "event-delivery-cooldown"
	CapabilityETagCaching                 = "etag-caching"
	CapabilityInlineContext               = "inline-context"
	CapabilityInlineContextAll            = "inline-context-all"
	CapabilityInstanceID                  = "instance-id"
	CapabilityAnonymousRedaction          = "anonymous-redaction"
	CapabilityPollingGzip                 = "polling-gzip"
	CapabilityEvaluationHooks             = "evaluation-hooks"
	CapabilityTrackHooks                  = "track-hooks"
	CapabilityHookEnvironmentID           = "hook-environment-id"
	CapabilityClientPrereqEvents          = "client-prereq-events"
	CapabilityClientPrereqCycleDetection  = "client-prereq-cycle-detection"
	CapabilityPersistentDataStoreRedis    = "persistent-data-store-redis"
	CapabilityPersistentDataStoreConsul   = "persistent-data-store-consul"
	CapabilityPersistentDataStoreDynamoDB = "persistent-data-store-dynamodb"
	CapabilityClientPerContextSummaries   = "client-per-context-summaries"

	// CapabilityTLSVerifyPeer means the SDK is capable of establishing a TLS session and verifying
	// its peer. This is generally a standard capability of all SDKs.
	// However, the additional tests this enables may cause the suite to run slower than normal and may cause
	// unexpected behavior. Therefore, it should be manually tested first.
	CapabilityTLSVerifyPeer = "tls:verify-peer"

	// CapabilityTLSSkipVerifyPeer means the SDK is capable of establishing a TLS session but can be configured to
	// skip the peer verification step. This allows the SDK to establish a connection with the test harness using
	// a self-signed certificate without a CA. Not all SDKs have this capability.
	CapabilityTLSSkipVerifyPeer = "tls:skip-verify-peer"

	// CapabilityTLSCustomCA means the SDK is capable of establishing a TLS session and configuring peer verification
	// to use a custom CA certificate. The path to this CA cert is provided to the SDK. The SDK should then configure this
	// path as the only CA cert in its trust store (rather than adding it to an existing trust store.)
	CapabilityTLSCustomCA = "tls:custom-ca"

	// CapabilityClientEventSourceHTTPErrors indicates a client-side SDK's EventSource
	// implementation can detect HTTP error status codes (e.g. 401) and response headers.
	// Browser-native EventSource does not expose this information, so browser SDKs
	// typically lack this capability. Only checked for client-side SDKs; server-side
	// SDKs do not need to declare it.
	CapabilityClientEventSourceHTTPErrors = "client-event-source-http-errors"

	// CapabilityPingStream indicates that a client-side SDK handles a "ping" event on its FDv1
	// stream. The Relay Proxy sends this event when the SDK connects and each time it has new data.
	// The SDK must then poll the FDv1 polling endpoint and replace its flag data with the result.
	CapabilityPingStream = "ping-stream"

	CapabilityOmitAnonymousContexts = "omit-anonymous-contexts"

	// CapabilityWrapper indicates that the SDK supports setting wrapper name and version and including them in request
	// headers.
	CapabilityWrapper = "wrapper"

	// CapabilityHTTPProxy indicates that the SDK supports setting an HTTP proxy, through which the SDK will
	// make all requests.
	CapabilityHTTPProxy = "http-proxy"

	// CapabilityRetryConformanceFDv1Streaming indicates that the SDK's FDv1 streaming data source
	// conforms to the RETRY specification: no HTTP response and no transport-level failure causes
	// the data source to permanently cease operation. In particular, `401` / `403` / other `4xx`
	// statuses and TLS/certificate validation failures now trigger an extended-regime backoff
	// instead of a permanent stop.
	//
	// The capability gates the "retry-conformance" subtests, which are also marked long-running
	// and only run when `-enable-long-running-tests` is set. Legacy "do not retry after unexpected
	// HTTP error" subtests are only run when this capability is absent.
	CapabilityRetryConformanceFDv1Streaming = "retry-conformance-fdv1-streaming"

	// CapabilityRetryConformanceFDv1Polling indicates that the SDK's FDv1 polling data source
	// conforms to the RETRY specification: no HTTP response and no transport-level failure causes
	// the data source to permanently cease operation. `401` / `403` / other `4xx` statuses and
	// TLS/certificate validation failures trigger an extended-regime backoff floored at the
	// customer-configured `PollInterval`.
	//
	// The capability gates the "retry-conformance" subtests, which are also marked long-running
	// and only run when `-enable-long-running-tests` is set. Legacy "do not retry after unexpected
	// HTTP error" subtests are only run when this capability is absent.
	CapabilityRetryConformanceFDv1Polling = "retry-conformance-fdv1-polling"
)

type StatusRep struct {
	serviceinfo.TestServiceInfo
	ClientVersion string `json:"clientVersion"`
}

type CreateInstanceParams struct {
	Configuration SDKConfigParams `json:"configuration"`
	Tag           string          `json:"tag"`
}
