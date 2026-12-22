package servicedef

import (
	"github.com/launchdarkly/sdk-test-harness/v3/serviceinfo"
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

	CapabilityBigSegments = "big-segments"

	// CapabilityBootstrap indicates a client-side SDK can be configured with pre-fetched flag
	// data ("bootstrap" data) that it applies to its flag store at start time, before making
	// any network requests, and that alone satisfies the SDK's initialization condition.
	CapabilityBootstrap = "bootstrap"

	CapabilityContextType                 = "context-type"
	CapabilityContextComparison           = "context-comparison"
	CapabilitySecureModeHash              = "secure-mode-hash"
	CapabilityServerSidePolling           = "server-side-polling"
	CapabilityServiceEndpoints            = "service-endpoints"
	CapabilityTags                        = "tags"
	CapabilityUserType                    = "user-type"
	CapabilityAutoEnvAttributes           = "auto-env-attributes"
	CapabilityMigrations                  = "migrations"
	CapabilityEventSampling               = "event-sampling"
	CapabilityEventGzip                   = "event-gzip"
	CapabilityOptionalEventGzip           = "optional-event-gzip"
	CapabilityDiagnosticEvents            = "diagnostic-events"
	CapabilityETagCaching                 = "etag-caching"
	CapabilityInlineContext               = "inline-context"
	CapabilityInlineContextAll            = "inline-context-all"
	CapabilityInstanceID                  = "instance-id"
	CapabilityAnonymousRedaction          = "anonymous-redaction"
	CapabilityPollingGzip                 = "polling-gzip"
	CapabilityEvaluationHooks             = "evaluation-hooks"
	CapabilityFlagChangeListeners         = "flag-change-listeners"
	CapabilityFlagValueChangeListeners    = "flag-value-change-listeners"
	CapabilityTrackHooks                  = "track-hooks"
	CapabilityHookEnvironmentID           = "hook-environment-id"
	CapabilityClientPrereqEvents          = "client-prereq-events"
	CapabilityClientPrereqCycleDetection  = "client-prereq-cycle-detection"
	CapabilityPersistentDataStoreRedis    = "persistent-data-store-redis"
	CapabilityPersistentDataStoreConsul   = "persistent-data-store-consul"
	CapabilityPersistentDataStoreDynamoDB = "persistent-data-store-dynamodb"
	CapabilityPersistentDataStoreRecovery = "persistent-data-store-recovery"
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

	// CapabilityClientUseReport indicates that a client-side SDK can be configured to issue
	// streaming and polling flag requests using the REPORT HTTP method instead of GET.
	// SDKs that lack this capability will only have their GET request variants exercised,
	// and tests that hardcode REPORT will be skipped. Only checked for client-side SDKs;
	// server-side SDKs do not need to declare it.
	CapabilityClientUseReport = "client-use-report"

	// CapabilityClientUsePost indicates that a client-side SDK can be configured to issue
	// streaming and polling flag requests using the POST HTTP method instead of GET, with the
	// evaluation context in the request body. This is the FDv2 counterpart of
	// CapabilityClientUseReport. SDKs that lack this capability will not have their POST request
	// variants exercised. Only checked for client-side SDKs; server-side SDKs do not need to
	// declare it.
	CapabilityClientUsePost = "client-use-post"

	// CapabilityPingStream indicates that a client-side SDK handles a "ping" event on its FDv2
	// stream. The Relay Proxy sends this event when the SDK connects and each time it has new data.
	// The SDK must then make an FDv2 poll request and apply the payload that it receives.
	CapabilityPingStream = "ping-stream"

	CapabilityOmitAnonymousContexts = "omit-anonymous-contexts"

	// CapabilityWrapper indicates that the SDK supports setting wrapper name and version and including them in request
	// headers.
	CapabilityWrapper = "wrapper"

	// CapabilityHTTPProxy indicates that the SDK supports setting an HTTP proxy, through which the SDK will
	// make all requests.
	CapabilityHTTPProxy = "http-proxy"

	// CapabilityFDv1Fallback indicates that the SDK honors the server-directed FDv1 Fallback Directive
	// described in section 1.6 of the Data System spec. When an FDv2 endpoint returns an
	// `X-LD-FD-Fallback: true` response header, an SDK with this capability halts its configured FDv2
	// data sources and switches to its FDv1 Fallback Synchronizer for the remainder of its lifetime.
	//
	// This capability gates the "FDv1 fallback directive" subtests so that SDKs which do not yet
	// implement the behavior can opt out, and so the tests can be decommissioned by dropping the
	// capability from all SDK test services once it is ubiquitous.
	CapabilityFDv1Fallback = "fdv1-fallback"

	// CapabilityRetryConformanceFDv2 indicates that the SDK's FDv2 data system parks a synchronizer
	// after an unexpected failure, such as a 401, and tries it again later, as the RETRY
	// specification requires. It gates the "synchronizer parking" tests.
	CapabilityRetryConformanceFDv2 = "retry-conformance-fdv2"

	// CapabilityFlagOverrides means the SDK supports reading flag and segment overrides from local
	// JSON/YAML files that are overlaid on LaunchDarkly data per-key at evaluation time.
	CapabilityFlagOverrides = "flag-overrides"

	// CapabilityFileDataSource means the SDK can use its file data source as an initializer or
	// synchronizer of the data system. The harness writes the data files on a filesystem shared
	// with the test service.
	CapabilityFileDataSource = "file-data-source"

	// CapabilityPostfork means the test service supports the postfork command. The command makes
	// the SDK client re-initialize itself as it does in a child process after a fork. With the FDv2
	// data system, the client in the child keeps the flag data and the selector that the parent
	// had, and its synchronizers resume from that selector. When the parent has no data with a
	// selector, the child starts fresh.
	CapabilityPostfork = "postfork"

	// CapabilityTestDataSource means the SDK can use its test data source as a synchronizer of the
	// data system, and update its flags with the updateTestData command.
	CapabilityTestDataSource = "test-data-source"

	// CapabilityDataSourcePersistOptIn means the file and test data sources can be configured to
	// request that the data system writes their data to a persistent store, which they do not do
	// by default.
	CapabilityDataSourcePersistOptIn = "data-source-persist-opt-in"

	// CapabilityExperimentExposureChange means that a client-side SDK notifies its general flag
	// change listeners when a flag joins an experiment and the value and the variation of the flag
	// do not change. The update also changes the reason, the versions, and the event tracking fields
	// of the flag. After the notification, an evaluation of the flag gives a full feature event with
	// the new reason. The tests for this capability also need CapabilityFlagChangeListeners.
	CapabilityExperimentExposureChange = "experiment-exposure-change"
)

type StatusRep struct {
	serviceinfo.TestServiceInfo
	ClientVersion string `json:"clientVersion"`
}

type CreateInstanceParams struct {
	Configuration SDKConfigParams `json:"configuration"`
	Tag           string          `json:"tag"`
}
