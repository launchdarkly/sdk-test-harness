# SDK test service specification

## General guidelines

* Request and response bodies, if required for a particular endpoint, are always in JSON.
* For any optional property in a request or response, `"propertyName": null` should be treated the same as if `propertyName` were entirely omitted.
* If the test service is unable to decode a JSON request body, either because it's not valid JSON or because a property value is of the wrong type, it should return a 400 error.
* For any request where the body is irrelevant, the test service should not care whether there is a body and, if there is, should not attempt to decode it as any specific content type. Similarly, for callback endpoints, if no body data is specified for a `POST` request it does not matter what the test service puts in the callback request body.
* To simplify test service implementation, the test harness does not distinguish between different 2xx statuses, so for instance 201 and 202 are equally valid regardless of which one would be most appropriate in HTTP semantics.
* If an endpoint returns a 400 or 500 error status, it may put a plain text message in the response body which will be shown in the test harness log.

## Service endpoints

### Status resource: `GET /`

This resource should return a 200 status to indicate that the service has started. Optionally, it can also return a JSON object in the response body, with the following properties:

* `name`: Identifies the SDK being tested by the service, such as `"go-server-sdk"`.
* `clientVersion`: The version string of the SDK.
* `capabilities`: An array of strings describing optional features that this SDK supports (see below).

The test harness will use the `capabilities` information to decide whether to run optional parts of the test suite that relate to those capabilities.

#### SDK type capabilities: `"server-side"`, `"client-side"`, `"mobile"`, `"php"`, `"roku"`

These capabilities tell the test harness which type of SDK is under test: server-side, mobile client-side, or JavaScript-based client-side. The server-side suite is much more detailed because client-side SDKs do not have their own evaluation logic. Mobile and JavaScript-based client-side SDKs receive mostly the same tests, but each uses different simulated LaunchDarkly services.

* If `"server-side"` is present, this is a server-side SDK. If `"php"` is also present, it is the PHP SDK which is a special case of server-side SDKs.
* Otherwise, if `"client-side"`, `"mobile"`, and `"roku"` are all present, this is a Roku client-side SDK, a special case of mobile SDKs.
* Otherwise, if `"client-side"` and `"mobile"` are present, this is a mobile client-side SDK.
* Otherwise, if `"client-side"` is present without `"mobile"`, this is a JavaScript-based client-side SDK.
* If none of the above are true, no tests can be run.

#### Capability `"singleton"`

This means that the SDK only allows a single client instance to be active at any time.

#### Capability `"strongly-typed"`

This means that the SDK has separate ___Variation/___VariationDetail APIs for evaluating flags of specific variation types, such as boolean or string. If it is not present, then the SDK has only a single Variation or VariationDetail method which can be used for a flag variation of any type.

#### Capability `"all-flags-with-reasons"`

This means that the SDK's method for evaluating all flags at once has an option for including evaluation reasons. This is only applicable to server-side SDKs.

#### Capability `"all-flags-client-side-only"`

This means that the SDK's method for evaluating all flags at once has an option for filtering the result to only include flags that are enabled for client-side use. This is only applicable to server-side SDKs.

#### Capability `"all-flags-details-only-for-tracked-flags"`

This means that the SDK's method for evaluating all flags at once has an option for filtering the result to only include evaluation reason data if the SDK will need it for events (due to event tracking or debugging or an experiment). This is only applicable to server-side SDKs.

#### Capability `"anonymous-redaction"`

This means that the SDK will redact all attributes from an anonymous context when encoding it as part of a feature event. Other events will not be affected.

#### Capability `"auto-env-attributes"`

For client-side SDKs only. This means the SDK can automatically append environment attributes (device type, OS version, application metadata) to evaluation contexts. The test harness may set `includeEnvironmentAttributes` in the client-side configuration to enable or disable this in individual tests.

#### Capability `"big-segments"`

This means that the SDK supports Big Segments and can be configured with a custom Big Segment store. This is only applicable to server-side SDKs.

For tests that involve Big Segments, the test harness will provide parameters in the `bigSegments` property of the configuration object, including a `callbackUri` that points to one of the test harness's callback services (see [Callback endpoints](#callback-endpoints)). The test service should configure the SDK with its own implementation of a Big Segment store, where every method of the store delegates to a corresponding endpoint in the callback service.

#### Capability `"bootstrap"`

For client-side SDKs only. This means the SDK can be configured with pre-fetched flag data ("bootstrap" data) which it applies to its flag store at start time, before making any network requests. See the `bootstrap` property of the `clientSide` configuration object for the JSON shape and detailed behavior. When this capability is present, the test harness may set `bootstrap` in the client-side configuration. Bootstrap data comes from the calling application, not from a data source or persistent store.

#### Capability `"client-prereq-events"`

This means that the SDK supports client-side prerequisite events.

In short, this means that a client SDK emits prerequisite evaluation events along side the main evaluation event. This requires an updated understanding of the flag evaluation model.

For server side SDKs, this means `allFlagData` will reflect that updated flag evaluation model.

#### Capability `"client-prereq-cycle-detection"`

This means that the client-side SDK safely handles cyclic prerequisite graphs when emitting prerequisite evaluation events. It only applies to SDKs that also declare `"client-prereq-events"`.

The SDK must not recurse without bound when a prerequisite cycle is reachable from the evaluated flag. It skips the cyclic edge, continues with the remaining prerequisites, and returns the flag's cached value and reason unchanged. Cycle detection uses the current evaluation path, so a prerequisite reachable through several non-cyclic paths is processed on each path.

#### Capability `"context-type"`

This means that the SDK has its own type for evaluation contexts (as opposed to just representing them as a JSON-equivalent generic data structure) and convert that type to and from JSON.

#### Capability `"context-comparison"`

This means that the SDK has the ability to construct and compare two contexts for equality.

#### Capability `"diagnostic-events"`

This means that the SDK supports diagnostic events, and that the test service obeys the `enableDiagnostics` property of the events configuration.

When this capability is set, the harness runs the `events/diagnostic events` tests. These tests set `enableDiagnostics` to true. They require the SDK to send a `diagnostic-init` event to the diagnostic events path (`/diagnostic` for server-side SDKs, `/mobile/events/diagnostic` for mobile SDKs, `/events/diagnostic/{environment ID}` for JavaScript-based client-side SDKs) soon after the client starts. They also require the SDK to send no diagnostic event to the analytics events path up to shortly after the first analytics payload. The tests do not wait for the periodic `diagnostic` event. An SDK that sends only `diagnostic-combined` events, and never `diagnostic-init`, must not declare this capability.

#### Capability `"etag-caching"`

This means that the SDK supports caching of the e-tag header between client restarts. Typical SDKs track the polling e-tag header and send it between subsequent requests. SDKs supporting this capability are able to persist that e-tag header for use even between complete client restarts.

#### Capability `"evaluate-batch"`

This means that the test service supports the `evaluateBatch` command, which evaluates many flags in one request and reports the time taken by each evaluation. The test harness uses this command for performance measurement only; it does not run the command unless the capability is present.

#### Capability `"event-gzip"`

This means that the SDK supports gzip compression of event payloads.

#### Capability `"optional-event-gzip"`

This means that the SDK supports disabling gzip compression. This capability expects the SDK to also support `"event-gzip"`.

When this capability is set a subset of tests will set the "enableGzip" of the events configuration to false.

#### Capability `"client-event-source-http-errors"`

For client-side SDKs only. This means the SDK's EventSource implementation can detect HTTP error status codes (e.g. 401, 403) and response headers from failed streaming connections. This is required for tests that verify synchronizer fallback behavior on non-recoverable HTTP errors, and for FDv1 fallback detection via the `X-LD-FD-Fallback` response header.

Browser-native `EventSource` does not expose HTTP status codes or response headers, so browser-based SDKs typically lack this capability. Client-side SDKs using custom or polyfilled EventSource implementations that provide this information should include it. Server-side SDKs do not need to declare this capability.

#### Capability `"client-use-report"`

For client-side SDKs only. This means the SDK can be configured to issue streaming and polling flag requests using the HTTP `REPORT` method (which carries the evaluation context in the request body) instead of `GET`. SDKs lacking this capability will only have their `GET` request variants exercised, and tests that hardcode `REPORT` will be skipped. Server-side SDKs do not need to declare this capability.

#### Capability `"client-use-post"`

For client-side SDKs only. This means the SDK can be configured to issue streaming and polling flag requests using the HTTP `POST` method (which carries the evaluation context in the request body) instead of `GET`. This is the FDv2 counterpart of `"client-use-report"`: the test harness sets `usePost` in the `clientSide` configuration and expects the request to use the FDv2 `POST` paths. SDKs lacking this capability will not have their `POST` request variants exercised. Tests that need the evaluation context in the request body use `REPORT` when the SDK declares `"client-use-report"`, otherwise `POST` when it declares this capability, and are skipped when it declares neither. The test harness never sets `useReport` and `usePost` in the same configuration, so a test service does not need to define which one takes precedence. Server-side SDKs do not need to declare this capability.

#### Capability `"client-independence"`

For client-side SDKs only. This means the SDK can run multiple client instances at the same time, with each instance maintaining independent flag data and evaluation state. Tests cover same-environment consistency, cross-environment isolation, and non-interference between instances (identify calls, close operations).

#### Capability `"event-sampling"`

This means that the SDK supports event sampling; the SDK can limit the number of certain events based on payloads received from upstream services.

#### Capability `"inline-context"`

v4 of the event schema originally required a `contextKeys` property on all feature events. This event format was later broadened to accept either `contextKeys` or `contexts`. It is preferred that SDKs send over the `contexts` value. Opting into this capability will ensure the appropriate property is set.

#### Capability `"inline-context-all"`

v4 of the event schema originally required a `contextKeys` property on several different types of events. This event format was later broadened to accept either `contextKeys` or `contexts`. It is preferred that SDKs send over the `contexts` value. Opting into this capability will ensure the `context` property is used for all events.

This capability is a superset of `"inline-context"`, as it was introduced afterwards.

#### Capability `"instance-id"`

Supports sending the `X-LaunchDarkly-Instance-Id` header in HTTP requests.

#### Capability `"migrations"`

This means that the SDK supports technology migrations, a feature which allows customers to migrate between data sources using well-defined migration stages.

#### Capability `"persistent-data-store-{integration}"`

This means the SDK is capable of interacting with external persistent data stores. Each capability defines the specific persistence technology the SDK is capable of supporting. The full list of supported integrations is as follows:

- `consul`
- `dynamodb`
- `redis`

The persistence store tests are unique in that they rely on external services to be available prior to running the test harness. Because of this, the test harness will not run these tests by default, even if the capabilities exist, without also provided the `-enable-persistence-tests` flag.

These services can be easily provided through the use of docker. Example commands are shown below for your convenience.

```shell
docker run -p 8000:8000 amazon/dynamodb-local
docker run -p 8500:8500 hashicorp/consul
docker run -p 6379:6379 redis
```

#### Capability `"persistent-data-store-recovery"`

This means the SDK detects persistent data store outages and recovers from them: while the store is unreachable the SDK continues to serve evaluations from its in-memory data, it monitors the store for availability, and when the store is reachable again it writes its entire in-memory state back to the store (so that data deleted during the outage does not reappear), unless the data it holds last came from a data source that does not request persistence. If the write back fails, the SDK returns to monitoring and tries again.

The test service must configure its store client so that a failed write surfaces as an error well within one second. The tests hold an outage open for about one second before they let the store recover; a client whose internal retry or queueing outlasts that window can hide the outage completely, and these tests will then misreport the SDK's behavior (a false pass or a false failure). Known client settings:

- `aws-sdk-go-v2` (DynamoDB, Go): set `MaxAttempts` to 1 (or disable the retryer). The default retryer makes 3 attempts with several seconds of backoff, which is far too long.
- `boto3` (DynamoDB, Python): set `retries` / `max_attempts` to 0 in the client config.
- `@aws-sdk/client-dynamodb` (DynamoDB, Node): set `maxAttempts` to 1.
- `ioredis` (Redis, Node): set `enableOfflineQueue: false` and `maxRetriesPerRequest` to 1 or less.
- `go-redis` (Redis, Go): the defaults surface failures quickly and are fine.
- Consul clients generally do not retry; the defaults are fine.

For clients not listed here, the rule is the same: no offline queue, and no internal retry budget longer than one second.

These tests put a TCP proxy between the SDK and the store to simulate the outage. The proxy listens on an ephemeral port on the test harness's loopback interface, and the store DSN sent to the test service points at that port. The test service must therefore share the harness's loopback interface. The other persistence tests already require this, because the store addresses are hard-coded to `localhost`.

Tests gated on this capability also require one of the `persistent-data-store-{integration}` capabilities and the `-enable-persistence-tests` flag.

#### Capability `"ping-stream"`

This means that a client-side SDK handles a `ping` event on its FDv2 streaming connection. The Relay Proxy sends `ping` on its client-side FDv2 stream (`/sdk/stream/eval`) instead of FDv2 payload events, because it cannot evaluate flags for the stream. It sends one `ping` when the SDK connects, and another each time it has new data. When the SDK receives `ping`, it must make an FDv2 poll request (`/sdk/poll/eval`) for its current context, with its current selector (if it has one) as the `basis` query parameter, and apply the payload that it receives. The stream stays open.

The poll goes to the SDK's polling base URI. In these tests, the test harness gives that URI in two places: as the `baseUri` of a polling initializer, and, if the test service has the capability `"service-endpoints"`, as `serviceEndpoints.polling`. The test service must configure the SDK so that the poll after a `ping` uses this URI. Note that if the test service gives the streaming synchronizer its own service endpoints, those endpoints must include the polling URI too.

#### Capability `"polling-gzip"`

This means the SDK is requesting gzip compression support on polling payloads. The SDK is expected to set the `Accept-Encoding` header to `gzip` in addition to enabling this capability.

#### Capability `"secure-mode-hash"`

This means that the SDK has a function/method for computing a secure mode hash from a context.

#### Capability `"server-side-polling"`

For a server-side SDK, this means that the SDK can be configured to use polling mode instead of streaming mode.

All server-side SDKs do support polling mode, but since it was not included in the original test service specification, it is an opt-in capability to indicate that the test service understands the polling configuration options in `dataSystem`.

#### Capability `"service-endpoints"`

This means that the SDK supports setting the base URIs for the streaming, polling, and events services separately from whether those services are enabled.

Certain tests are only possible to do if the SDK's configuration API works in this way. For instance, to test whether events can be disabled, the test harness has to be able to create a mock endpoint that _would_ receive events if they were sent, and then configure the SDK to know the base URI of that endpoint, while also telling the SDK not to send events. Such tests will use the `serviceEndpoints` part of the configuration object. They will be skipped if the capability is not present.

Note that even if this capability is present, the test harness may still choose to use the other method of setting base URIs per service (that is, specifying a `baseUri` property within `events`, or within a `dataSystem` initializer or synchronizer) since that is guaranteed to work for all test service implementations.

#### Capability `"tags"`

This means that the SDK supports the "tags" configuration option and will send the `X-LaunchDarkly-Tags` header in HTTP requests if tags are defined.

For tests that involve tags, the test harness will set the `tags` property of the configuration object.

#### Capability `"user-type"`

This means that the SDK has a type corresponding to the old-style user model, and supports directly passing such user data to SDK methods as an alternative to context data. If this capability is present, the test harness may send a `user` property with old-style user JSON for test commands that would normally take a `context` property. If this capability is absent, `user` will never be set.

#### Capability `"evaluation-hooks"`

This means that the SDK has support for hooks and has the ability to register evaluation hooks.

For a test service to support hooks testing it must support a `test-hook`. The configuration will specify registering one or more `test-hooks`.

A test hook must:
  - Implement the SDK hook interface.
  - Whenever an evaluation stage is called POST information about that call to the `callbackUrl` of the hook.
  - The POST should not take place if the hook was configured to return/throw an error for that stage (`errors` object in the configuration).
    - The payload is an object with the following properties:
      * `evaluationSeriesContext` (object, optional): If an evaluation stage was executed, then this should be the associated context.
        * `flagKey` (string, required): The key of the flag being evaluated.
        * `context` (object, required): The evaluation context associated with the evaluation.
        * `defaultValue` (any): The default value for the evaluation.
        * `method` (string, required): The name of the evaluation emthod that was called.
      * `evaluationSeriesData` (object, optional): The EvaluationSeriesData passed to the stage during execution.
      * `evaluationDetail` (object, optional): The details of the evaluation if executing an `afterEvaluation` stage.
        * `value` (any): The JSON value of the result.
        * `variationIndex` (int or null): The variation index of the result.
        * `reason` (object): The evaluation reason of the result.
      * `stage` (string, optional): If executing a stage, for example `beforeEvaluation`, this should be the stage.
  - Return data from the stages as specified via the `data` configuration. For instance the return value from the `beforeEvaluation` hook should be `data['beforeEvaluation']` merged with the input data for the stage.

#### Capability `"hook-environment-id"`

This means that the SDK propagates the environment ID reported by LaunchDarkly, in the `X-LD-EnvID` response
header of streaming or polling responses, into the hook series contexts.

If this capability is set, the test harness will send an `X-LD-EnvID` header in its streaming and polling
responses, and the test hook must include the environment ID of the `EvaluationSeriesContext` as the
`environmentId` property of the `evaluationSeriesContext` payload object (and of the `trackSeriesContext`
payload object if the `track-hooks` capability is also supported).

The environment ID is only asserted on the `afterEvaluation` stage, since SDKs which fetch flag data during
evaluation rather than during initialization cannot know it before the evaluation has happened.

#### Capability `"flag-change-listeners"`

This means that the SDK has support for general flag change listeners, listeners that are notified when any flag's configuration changes. When a flag changes, the SDK test service should POST notification data to the callback URI provided during listener registration.

This capability applies to server-side and client-side SDKs.

For details on the commands and callback payloads, see the `registerFlagChangeListener` and `unregisterListener` commands.

#### Capability `"flag-value-change-listeners"`

This means that the SDK has a native API for flag *value* change listeners, listeners that are notified when a specific flag's evaluated value changes for a given context. Not all SDKs provide this API; for example, the Node.js server SDK only supports general flag change listeners.

For details on the commands and callback payloads, see the `registerFlagValueChangeListener` and `unregisterListener` commands.

#### Capability `"experiment-exposure-change"`

This means that a client-side SDK notifies its general flag change listeners when a flag joins an experiment and the flag's `value` and `variation` do not change. The update also changes the `reason`, `trackEvents`, `trackReason`, `version`, and `flagVersion` properties of the flag. After the notification, an evaluation of the flag must produce a full feature event with the new `reason` and the new flag version.

The tests deliver the change through an FDv2 stream partial payload, an FDv2 stream full payload, the FDv2 polling synchronizer, and the FDv1 fallback synchronizer. For each path except the FDv2 stream partial payload, a second test sends an identical update and checks that the listener gets no notification. The partial payload path has no such test, because the SDK can notify for an object in a partial payload without a comparison to the stored data. A notification and no notification are both correct for that path. The polling tests run only with `-enable-long-running-tests`, and the FDv1 fallback tests also need the `"fdv1-fallback"` capability.

The tests also identify a new context. The data for the new context has the same `version` and `flagVersion` as the stored data, but the new context is in the experiment. The SDK must notify the listener even though the versions are the same. A second test identifies a new context with identical data and checks that the listener gets no notification.

The tests also need the `"flag-change-listeners"` capability. They do not apply to server-side SDKs.

This capability is temporary. The draft flag change listeners spec makes this behavior part of the general flag change listener contract. When that spec is accepted, the tests will require only `"flag-change-listeners"`, and this capability will be removed.

#### Capability `"flag-overrides"`

This means the SDK supports flag and segment overrides read from local files, as defined in the OVERRIDE specification. Overrides take precedence over LaunchDarkly data at evaluation time on a per-key basis, are served even before the client has received data from LaunchDarkly, and change on a running client when the files change. An evaluation affected by an override, directly or through a prerequisite or segment, carries `overrideAffected: true` in its evaluation reason, produces no individual feature or debug event, and is counted in a summary counter that carries `overrideAffected: true`.

If specified, the SDK will send an `overrides` object in the SDK configuration. The test harness writes override documents to files on a filesystem shared with the test service, in the same way as the TLS custom CA file. See the `overrides` property of the SDK configuration for the object's properties.

#### Capability `"file-data-source"`

This means the SDK can use its file data source as an initializer or synchronizer of the data system. If specified, the test harness may send a `file` object in an entry of `dataSystem.initializers` or `dataSystem.synchronizers`. The test harness writes the data files on a filesystem shared with the test service, in the same way as override files (see the `flag-overrides` capability). Each file is a JSON document in the file data source format, and its name ends in `.json`. The harness changes a file by rewriting it in place, which is not atomic, so the data source must tolerate reading a file while it is being written: it must not serve a partly written file, and it must end up with the complete content. As a synchronizer, the data source must reload the files within ten seconds of a change, by watching them or by checking them at an interval. A reload replaces all of the data source's data with the files' contents; the harness gives each flag in a changed file a higher version.

The file data source does not request persistence: with a persistent store in read-write mode, the SDK serves the file data from memory and does not write it to the store, including after a store outage. The persistence tests verify this; see the `data-source-persist-opt-in` capability for the option to request it. The tests that use this capability are part of the persistence suite, so they also need one of the `persistent-data-store-{integration}` capabilities and the `-enable-persistence-tests` flag; the store recovery test also needs `persistent-data-store-recovery`.

#### Capability `"postfork"`

This means the SDK can re-initialize a client in a child process after a fork, and the test service supports the `postfork` command. Some server-side SDKs provide this operation for web servers that fork worker processes from a parent process (for example, `postfork` in the Ruby and Python SDKs). The test service should fork a real child process for the command, so that only SDKs that support fork have this capability.

With the FDv2 data system, when the parent has data with a selector, the client in the child must keep the flag data and the selector that the parent had at the time of the fork. It must evaluate with this data at once, it must not run its initializers again, and its synchronizers must send the selector state as the basis of their next request. Changes from a transfer that the parent had not finished (no `payload-transferred` event yet) are not part of the data, and the child must not apply them. When the parent has no data with a selector, the client in the child must start fresh: it must run its initializers and apply their data.

An SDK may also start fresh in other cases where the inherited data could be incomplete or old, for example when the parent was changing its data at the time of the fork, a write to a persistent store failed, the parent client was closed, or LaunchDarkly told the parent to use FDv1. The tests do not cover these cases.

#### Capability `"test-data-source"`

This means the SDK can use its test data source (the data source that SDKs provide for application tests, with an API for setting flag values programmatically) as a synchronizer of the data system. If specified, the test harness may send a `testData` object in one entry of `dataSystem.synchronizers`, and the `updateTestData` command.

The test service creates a test data source for an SDK client that is configured with a `testData` object. For each entry of `flags`, it configures the flag to serve the entry's value to every context, with the test data source's option for that (named `valueForAll` or similar in the SDKs). The `updateTestData` command changes one flag the same way, which the SDK applies as an update.

The test data source does not request persistence by default: with a persistent store in read-write mode, the SDK serves the test data, including later updates, from memory and does not write it to the store. The persistence tests verify this. An SDK whose test data source is persisted by default must not declare this capability. Like the `file-data-source` tests, these tests are part of the persistence suite.

#### Capability `"data-source-persist-opt-in"`

This means the file data source and the test data source can be configured to request persistence, so that with a persistent store in read-write mode the SDK writes their data, including reloads and updates, to the store. If specified, the test harness may set `persist` to `true` in a `file` or `testData` object. The tests for each data source also require the `"file-data-source"` or `"test-data-source"` capability. One of these tests checks that a read-only store is not written even when persistence is requested.

#### Capability `"track-hooks"`

This means that the SDK has support for hooks and has the ability to register track hooks.

For a test service to support hooks testing it must support a `test-hook`. The configuration will specify registering one or more `test-hooks`.

A test hook must:
  - Implement the SDK hook interface.
  - Whenever an evaluation stage is called POST information about that call to the `callbackUrl` of the hook.
  - The POST should not take place if the hook was configured to return/throw an error for that stage (`errors` object in the configuration).
    - The payload is an object with the following properties:
      * `trackSeriesContext` (object, optional): If a track stage was executed, then this should be the associated context.
        * `key` (string, required): The key for the event being tracked.
        * `context` (object, required): The context associated with the track operation.
        * `data` (any): The data associated with the track operation.
        * `metricValue` (number, optional): The metric value associated with the track operation.
      * `stage` (string, optional): If executing a stage, for example `afterTrack`, this should be the stage.

#### Capability `"tls:verify-peer"`

This means the SDK is capable of verifying its TLS peer, which is generally a standard capability of all SDKs that talk
to production LaunchDarkly. If specified, the test harness will run additional tests that check to see if the SDK will
reject a connection with an invalid certificate.

The tests may appear to hang momentarily and the suite may run slower.

#### Capability `"tls:skip-verify-peer"`

This means the SDK is capable of configuring its TLS stack to skip peer verification. This may be useful to customers
that are using the SDK internally, talking to a proxy, etc. 

If specified, the SDK will send a `tls` object containing a `skipVerifyPeer` property. The property will be set to
true to indicate that verification should be skipped. This should allow the SDK to connect to the test harness 
over HTTPS even though the test harness's certificate is self-signed. 

#### Capability `"tls:custom-ca"`

This means the SDK is capable of configuring its trust store to use a specific CA file. This can be useful for
customers who have their own, internal certificate authority, and want to establish authenticity of their servers when
using the SDK.

If specified, the SDK will send a `tls` object containing a `customCAFile` property. The property will be set to a
a file path containing one or more PEM-encoded x509 certificates. The SDK should configure its TLS stack to use
this file when verifying the peer's certificate chain. 

### Capability `"omit-anonymous-contexts"`

This means the SDK supports filtering anonymous contexts out of index and identify events.

When this capability is set a subset of tests will set the "omitAnonymousContexts" of the events configuration to true.

### Capability `"wrapper"`

This means the SDK supports setting the wrapper name and version and includes the `x-launchdarkly-wrapper` header.

When this capability is set a `wrapper` configuration will be included with a subset of tests.


### Capability `"http-proxy"`

This indicates the SDK is capable of configuring an HTTP proxy for its network requests. 

All requests should be sent to the proxy. This is generally implemented in an SDK via standard networking
library capabilities, such as setting an environment variable (like `http_proxy`) or a configuration option.

### Capability `"client-per-context-summaries"`

This indicates that a client-side SDK will emit a summary event per identified context which has evaluated flags.

### Capability `"fdv1-fallback"`

This means the SDK supports the server-directed FDv1 fallback behavior.

This capability gates the FDv1 fallback subtests. SDKs that have not yet implemented this behavior omit the capability to skip those tests.

### Capability `"retry-conformance-fdv2"`

This means that the SDK's FDv2 data system follows the RETRY specification when it orchestrates synchronizers. When a synchronizer reports an unexpected failure, such as a `401`, the data system parks it for a bounded time and starts the next synchronizer. When the park ends, the data system tries the parked synchronizer again. No HTTP response and no transport-level failure stops the data system for good.

This capability gates the "synchronizer parking" subtests. Some of them use the SDK's production timing, in which a first park lasts 2.5 to 5 minutes. Those subtests are long-running, so they run only when `-enable-long-running-tests` is set.

Subtests of the earlier behavior, in which the SDK stops using a synchronizer for good after an unexpected failure, run only when this capability is absent.

### Stop test service: `DELETE /`

The test harness sends this request at the end of a test run if you have specified `--stop-service-at-end` on the [command line](./running.md). The test service should simply quit. This is a convenience so CI scripts can simply start the test service in the background and assume it will be stopped for them.

### Create SDK client: `POST /`

A `POST` request indicates that the test harness wants to start an instance of the SDK client. The request body is a JSON object with the following properties. Any property that is omitted should be considered the same as null (or `false` for a boolean).

* `tag` (string, required): A string describing the current test, if desired for logging.
* `configuration` (object, required): SDK configuration. Properties are:
  * `credential` (string, required): The SDK key for server-side SDKs, mobile key for mobile SDKs, or environment ID for JS-based SDKs.
  * `startWaitTimeMs` (number, optional): The initialization timeout in milliseconds. If omitted or zero, the default is 5000 (5 seconds).
  * `initCanFail` (boolean, optional): If true, the test service should _not_ return an error for client initialization failing in a way that still makes the client instance available (for instance, due to a timeout or a 401 error). See discussion of error handling below.
  * `serviceEndpoints` (object, optional): See notes on the `"service-endpoints"` capability. If this object is present, the test service should use it to set the corresponding service URIs in the SDK.
    * `streaming`, `polling`, `events` (string, optional): Each of these, if set, is the base URI for the corresponding service.
  * `events` (object, optional): Enables events and provides events configuration, or disables events if it is omitted or null. Properties are:
    * `baseUri` (string, optional): The base URI for the events service. For contract testing, this will be the URI of a simulated event-recorder endpoint that the test harness provides.  If it is null or an empty string, the SDK should default to the value from `serviceEndpoints.events` if any, or if that is not set either, connect to the real LaunchDarkly events service.
    * `capacity` (number, optional): If specified and greater than zero, the event buffer capacity should be set to this value.
    * `enableDiagnostics` (boolean, optional): If true, diagnostic events should be enabled. Otherwise they should be disabled. The test harness will only set this to true if the test service has the capability `"diagnostic-events"`.
    * `allAttributesPrivate` (boolean, optional): Corresponds to the SDK configuration property of the same name.
    * `globalPrivateAttributes` (array, optional): Corresponds to the `privateAttributes` property in the SDK configuration (rather than in an individual context).
    * `flushIntervalMs` (number, optional): The event flush interval in milliseconds. If omitted or zero, use the SDK's default value.
    * `enableGzip` (bool, optional): If true, the SDK should enable gzip compression of event payloads. If false or omitted, the SDK should not enable gzip compression.
    * `omitAnonymousContexts` (boolean, optional): If true, the SDK should filter anonymous contexts out of index and identify events. The test harness will only set this option if the test service has the capability `"omit-anonymous-contexts"`.
  * `bigSegments` (object, optional): Enables and configures Big Segments. Properties are:
    * `callbackUri` (string, required): The base URI for the big segments store callback fixture. See [Callback fixtures](#callback-fixtures).
    * `userCacheSize`, `userCacheTimeMs`, `statusPollIntervalMs`, `staleAfterMs`: These correspond to the standard optional configuration parameters for every SDK that supports Big Segments.
  * `tags` (object, optional): If specified, this has options for metadata/tags (that is, values that are translated into an `X-LaunchDarkly-Tags` header):
    * `applicationId` (string, optional): If present and non-null, the SDK should set the "application ID" property to this string.
    * `applicationVersion` (string, optional): If present and non-null, the SDK should set the "application version" property to this string.
  * `clientSide` (object): This is omitted for server-side SDKs, and required for client-side SDKs. Properties are:
    * `initialContext` (object, optional): The context properties to initialize the SDK with (unless `initialUser` is specified instead). The test service for a client-side SDK can assume that the test harness will _always_ set this: if the test logic does not explicitly provide a value, the test harness will add a default one.
    * `initialUser` (object, optional): Can be specified instead of `initialContext` to use an old-style user JSON representation.
    * `evaluationReasons`, `useReport` (boolean, optional): These correspond to the SDK configuration properties of the same names. The test harness will only set `useReport` if the test service has the capability `"client-use-report"`.
    * `usePost` (boolean, optional): If true, the SDK should send streaming and polling flag requests with the `POST` method and the evaluation context in the request body. This field is only used by test services that declare the `"client-use-post"` capability. The test harness never sets this together with `useReport`.
    * `includeEnvironmentAttributes` (boolean, optional): Enables or disables automatic addition of environment attributes to evaluation contexts. The test harness will only set this option if the test service has the capability `"auto-env-attributes"`.
    * `hash` (string, optional): If present, a secure mode hash value that the SDK should use when connecting to the streaming and polling services. When set, the SDK must include this value as the `h` query parameter on streaming and polling requests. This field is only used by test services that declare the `"secure-mode-hash"` capability.
    * `bootstrap` (object, optional): If present, pre-fetched flag data that the SDK should apply to its flag store at start time, before making any network requests, and which should satisfy the SDK's initialization condition without waiting for a network response. This field is only used by test services that declare the `"bootstrap"` capability. Once the SDK receives its first flag data from its streaming or polling data source, that data replaces the bootstrap data. This is the JSON shape produced by serializing a server-side SDK's `allFlagsState` result: every key that does not begin with `$` is a flag key whose value is that flag's variation value, plus two reserved keys:
      * `$flagsState` (object, optional): An object mapping each flag key to its metadata: `variation`, `version`, `trackEvents`, `trackReason`, `debugEventsUntilDate`, `reason`. Any of these metadata fields may be absent. `$flagsState` itself may be absent entirely, in which case the SDK should still ingest the flag values.
      * `$valid` (boolean, optional): If absent, treat it as `true`. If `false`, the SDK should still ingest and serve whatever data is present, and must not throw an error. The SDK may treat such a payload as insufficient to satisfy its initialization condition; the test harness accepts either outcome as long as the client starts and evaluates the ingested data.
  * `hooks` (object, optional): If specified this has the configuration for hooks.
    * `hooks` (array, required): Contains configuration of one or more hooks, each item is an object with the following parameters.
      * `name` (string, required): A name to associate with the hook.
      * `callbackUri` (string, required): A callback URL that the hook should post data to.
      * `data` (object, optional): Contains data which should return from different execution stages.
        * `beforeEvaluation` (object, optional): A map of `string` to `ldvalue` items. This should be returned from the `beforeEvaluation` stage of the test hook.
        * `afterEvaluation` (object, optional): A map of `string` to `ldvalue` items. This should be returned from the `afterEvaluation` stage of the test hook.
      * `errors` (object, optional): Specifies that an error should be returned/exception thrown from a stage. If present, this behavior should take place instead of returning any data specified in the `data` object.
       The error message itself is not tested by the framework at this time, as it is not a specified behavior.
        * `beforeEvaluation` (string, optional): The error/exception message that should be generated in the `beforeEvaluation` stage of the test hook. 
        * `afterEvaluation` (string, optional): The error/exception message that should be generated in the `afterEvaluation` stage of the test hook. 
  * `persistentDataStore` (object, optional): If present, contains the configuration for driving a persistent data store instance.
    * `store` (object, required): Contains the configuration for the persistent data store.
        * `type` (string, required): The type of the persistent data store. This will be one of the following values: `consul`, `dynamodb`, `redis`.
        * `prefix` (string, optional): If present, this prefix should be used as the prefix for all persistent store keys. If it is not set, the SDK should use its configured default.
        * `dsn` (string, required): The DSN used to connect to the persistent store.
    * `cache` (object, required): Configuration describing the behavior of the persistent store cache.
        * `mode` (string, required): The mode of the cache. This will be one of the following values: `off`, `ttl`, or `infinite`.
        * `ttl` (number, optional): If the cache mode is `ttl`, this value will be the time-to-live for cache entries in seconds.
  * `tls` (object, optional): If specified, contains configuration for establishing TLS connections.
    * `skipVerifyPeer` (bool, optional): If true, the SDK's TLS configuration should be set skip verification of the peer. If false or omitted, the SDK should perform peer verification.
    * `customCAFile` (string, optional): If set, contains a file path pointing to a custom CA file that should be 
      used by the SDK to verify the peer's certificate chain. The file will contain one or more PEM-encoded x509 
      certificates. The root of the certificate chain presented to the SDK during the TLS handshake must be signed by 
      one of these CA certificates.
  * `wrapper` (object, optional): If specified contains wrapper configuration.
    * `name`: The name of the wrapper.
    * `version`: The version of the wrapper.
  * `proxy` (object, optional): If specified contains proxy configuration.
    * `httpProxy` (string, optional): An HTTP proxy, of the form `http://host:port`.
  * `dataSystem` (object, optional): Data system configuration. For **server-side** SDKs, this may contain `initializers` and `synchronizers` describing polling/streaming data sources; the test harness sets base URIs there so the SDK connects to simulated endpoints. For **client-side FDv2**, the test harness sends a data system with `useDefaultDataSystem` or `connectionModeConfig.initialConnectionMode` (see below), and sets endpoint base URIs via the top-level `serviceEndpoints` property instead. Properties are:
    * `useDefaultDataSystem` (boolean, optional): When `true`, signals that the SDK should use the FDv2 data system with its default connection mode.
    * `store` (object, optional): Persistent data store configuration.
      * `persistentDataStore` (object, optional): See the `persistentDataStore` property definition elsewhere in this spec.
    * `storeMode` (number, optional): `0` for read-only, `1` for read-write. Controls whether data from initializers/synchronizers is written to the store. In read-write mode, only the data of a source that requests persistence is written.
    * `initializers` (array, optional): A list of data initializers, in the order the SDK should try them. Each initializer has:
      * `polling` (object, optional): Polling configuration for the initializer. See [Polling configuration object](#polling-configuration-object).
      * `file` (object, optional): Configuration for the SDK's file data source. See [File data configuration object](#file-data-configuration-object). The test harness will only set this if the test service has the capability `"file-data-source"`.
    * `synchronizers` (array, optional): A list of data synchronizers. The first entry is the primary synchronizer and the second, if present, is the fallback synchronizer used for the heuristic failover described in the Data System spec. Each synchronizer has:
      * `streaming` (object, optional): Streaming configuration. See [Streaming configuration object](#streaming-configuration-object).
      * `polling` (object, optional): Polling configuration. See [Polling configuration object](#polling-configuration-object).
      * `file` (object, optional): Configuration for the SDK's file data source, which reloads the files when they change. See [File data configuration object](#file-data-configuration-object). The test harness will only set this if the test service has the capability `"file-data-source"`.
      * `testData` (object, optional): Configuration for the SDK's test data source. See [Test data configuration object](#test-data-configuration-object). The test harness will only set this if the test service has the capability `"test-data-source"`, and in at most one entry.
    * `fdv1Fallback` (object, optional): Polling configuration for the SDK's FDv1 Fallback Synchronizer. See [Polling configuration object](#polling-configuration-object). This is *not* one of the `synchronizers` above: it is engaged only in response to a server-directed FDv1 fallback directive (an `X-LD-FD-Fallback: true` response header), and once engaged it becomes the SDK's sole data source for the remainder of the client's lifetime. Streaming is not a valid transport for FDv1 fallback. The test harness will only set this if the test service has the capability `"fdv1-fallback"`.
    * `connectionModeConfig` (object, optional): Connection mode configuration. Properties are:
      * `initialConnectionMode` (string, optional): The connection mode the SDK should start in (e.g. `"streaming"`, `"polling"`, `"offline"`, `"background"`, `"one-shot"`). For client-side FDv2, the test harness sends exactly one of `useDefaultDataSystem` (at the `dataSystem` level) or `initialConnectionMode`; it cannot send both but must send one.
      * `customConnectionModes` (object, optional): A map of custom connection mode names to their definitions. Each definition has:
        * `initializers` (array, optional): Same shape as `dataSystem.initializers`.
        * `synchronizers` (array, optional): Same shape as `dataSystem.synchronizers`.

The response to a valid request is any HTTP `2xx` status, with a `Location` header whose value is the URL of the test service resource representing this SDK client instance (that is, the one that would be used for "Close client" or "Send command" as described below).

If any parameters are invalid, return HTTP `400`.

If client initialization fails, the desired behavior depends on how it failed and whether `initCanFail` was set:

* If `initCanFail` was set to true, then the test service should tolerate any kind of initialization failure where the client instance is still available. For instance, if initialization times out, or stops immediately due to getting a 401 error from LaunchDarkly, all of our SDKs still allow the application to continue using the client instance even though it may not have valid flag data; that might be an expected condition in a test, in which case `initCanFail` will be true.
* If `initCanFail` was not set to true, then errors of that kind should be treated as unexpected failures and return an HTTP `500` error, preferably with some descriptive text in the response body that can be logged by the test harness.
* Any kind of error that does _not_ make the client instance available should always cause a `500`. For instance, in languages that support exceptions, if an exception is thrown from the constructor then there is no client instance.
  * `overrides` (object, optional): If specified, enables the SDK's file-based flag overrides (see the `flag-overrides` capability).
    * `filePaths` (array of strings, required): Absolute paths of the override files, in precedence order. Each file is a JSON or YAML document in the file data source format, with optional `flags`, `flagValues`, and `segments` properties. A configured file that does not exist contributes no overrides. A file that exists but cannot be parsed fails that reload, and the SDK keeps the last good overrides.
    * `duplicateKeysHandling` (string, optional): What to do when the same key appears in more than one file. `fail` (the default) rejects the reload; `ignore` keeps the entry from the first file that defines the key.
    * `changeDetection` (string, optional): How the SDK detects file changes: `polling` or `watching`. If omitted, the SDK uses its default.
    * `pollIntervalMs` (number, optional): The interval between file examinations in polling mode, in milliseconds. The SDK may raise it to its minimum.

#### Streaming configuration object

Wherever the configuration above calls for a streaming configuration object, it has these properties:

* `baseUri` (string, optional): The base URI for the streaming service. For contract testing, this will be the URI of a simulated streaming endpoint that the test harness provides. If it is null or an empty string, the SDK should default to the value from `serviceEndpoints.streaming` if any, or if that is not set either, connect to the real LaunchDarkly streaming service.
* `initialRetryDelayMs` (number, optional): The initial stream retry delay in milliseconds. If omitted, use the SDK's default value.

#### Polling configuration object

Wherever the configuration above calls for a polling configuration object, it has these properties:

* `baseUri` (string, optional): The base URI for the polling service. For contract testing, this will be the URI of a simulated polling endpoint that the test harness provides. If it is null or an empty string, the SDK should default to the value from `serviceEndpoints.polling` if any, or if that is not set either, connect to the real LaunchDarkly polling service.
* `pollIntervalMs` (number, optional): The polling interval in milliseconds. If omitted, use the SDK's default value. For mobile SDKs that are configured with both streaming and polling enabled, this should be interpreted as the _background_ polling interval.

#### File data configuration object

Wherever the configuration above calls for a file data configuration object, it has these properties:

* `filePaths` (array of strings, required): Absolute paths of the data files, at least one. Each file is a JSON document in the file data source format.
* `persist` (boolean, optional): If true, the data source requests that the data system writes its data to a persistent store. If omitted, the SDK's default applies, which is not to persist. The test harness will only set this if the test service has the capability `"data-source-persist-opt-in"`.

#### Test data configuration object

Wherever the configuration above calls for a test data configuration object, it has these properties:

* `flags` (object, optional): A map from flag key to a JSON value. Each flag serves its value to every context.
* `persist` (boolean, optional): If true, the data source requests that the data system writes its data, including later updates, to a persistent store. If omitted, the SDK's default applies, which is not to persist. The test harness will only set this if the test service has the capability `"data-source-persist-opt-in"`.

### Send command: `POST <URL of SDK client instance>`

A `POST` request to the resource that was returned by "Create SDK client" means the test harness wants to do something with an existing SDK client instance.

The request body is a JSON object. It always has a string property `command` which identifies the command. For each command that takes parameters, there is an optional property with the same name as that command, containing its parameters, which will be present only for that command. This simplifies the implementation of the test service by not requiring a separate endpoint for each command.

Whenever there is a `context` property, the JSON object for the context follows the standard schema used by all LaunchDarkly SDKs.

#### Evaluate flag

If `command` is `"evaluate"`, the test service should perform a single feature flag evaluation. The SDK methods for this normally have names ending in `Variation` or `VariationDetail`.

The `evaluate` property in the request body will be a JSON object with these properties:

* `flagKey` (string): The flag key.
* `context` (object, optional): The context properties.
  * For client-side SDKs, this is always omitted.
  * For server-side SDKs, this is required unless `user` is provided instead.
* `user` (object, optional): Can be sent instead of `context` to use an old-style user JSON representation.
* `valueType` (string): For strongly-typed SDKs, this can be `"bool"`, `"int"`, `"double"`, `"string"`, or `"any"`, indicating which typed `Variation` or `VariationDetail` method to use (`any` is called "JSON" in most SDKs). For weakly-typed SDKs, it can be ignored.
* `defaultValue` (any): A JSON value whose type corresponds to `valueType`. This should be used as the application default/fallback parameter for the `Variation` or `VariationDetail` method.
* `detail` (boolean): If true, use `VariationDetail`. If false or omitted, use `Variation`.

The response should be a JSON object with the following properties:

* `value` (any): The JSON value of the result.
* `variationIndex` (int or null): The variation index of the result, if any-- only if `VariationDetail` was called.
* `reason` (object or null): The evaluation reason of the result, if any-- only if `VariationDetail` was called-- in the standard schema for evaluation reasons used by all LaunchDarkly SDKs.

#### Evaluate all flags

If `command` is `"evaluateAll"`, the test service should call the SDK method that evaluates all flags at once, which is normally called `AllFlags` or `AllFlagsState`.

The `evaluateAll` property in the request body will be a JSON object with these properties:

* `context` (object, optional): The context properties.
  * For client-side SDKs, this is always omitted.
  * For server-side SDKs, this is required unless `user` is provided instead.
* `user` (object, optional): Can be sent instead of `context` to use an old-style user JSON representation.
* `withReasons` (boolean, optional): If true, enables the SDK option for including evaluation reasons in the result. The test harness will only set this option if the test service has the capability `"all-flags-with-reasons"`.
* `clientSideOnly` (boolean, optional): If true, enables the SDK option for filtering the result to only include flags that are enabled for client-side use. The test harness will only set this option if the test service has the capability `"all-flags-client-side-only"`.
* `detailsOnlyForTrackedFlags` (boolean, optional): If true, enables the SDK option for filtering the result to only include evaluation reason data if the SDK will need it for events (due to event tracking or debugging or an experiment). The test harness will only set this option if the test service has the capability `"all-flags-details-only-for-tracked-flags"`.

The response should be a JSON object with a single property, `state`. The value of `state` is the JSON representation that the SDK provides for the result of the `AllFlagsState` call into JSON, in the format that is expected by the JS browser SDK: a JSON object where there is a key-value pair for each flag key and flag value, plus a `$flagsState` key containing additional metadata. Example:

```json
{
  "state": {
    "flagkey1": "value1",
    "flagkey2": "value2",
    "$flagsState": {
      "flagKey1": { "variation": 0, "version": 100 },
      "flagKey2": { "variation": 1, "version": 200 }
    },
    "$valid": true
  }
}
```

#### Evaluate a batch of flags

If `command` is `"evaluateBatch"`, the test service should perform many feature flag evaluations in one call and report how long each evaluation took. The test harness only sends this command if the test service has the capability `"evaluate-batch"`. The purpose is performance measurement: because the evaluations run inside the test service process, the measurements do not include the HTTP round trips between the test harness and the test service.

The `evaluateBatch` property in the request body will be a JSON object with these properties:

* `evaluations` (array): The evaluations to perform, in order. The array will never be empty. Each element is a JSON object with these properties, which have the same meaning as in the `evaluate` command:
  * `flagKey` (string): The flag key.
  * `valueType` (string): One of `"bool"`, `"int"`, `"double"`, `"string"`, or `"any"`, indicating which typed `Variation` method to use. For weakly-typed SDKs, it can be ignored. Any other value is an error.
  * `defaultValue` (any): A JSON value whose type corresponds to `valueType`, used as the application default/fallback parameter.
* `context` (object, optional): The context to use for every evaluation in the batch.
  * For client-side SDKs, this is always omitted.
  * For server-side SDKs, this is required.
* `iterations` (number): The number of passes to perform. This will always be at least 1. Each pass evaluates every element of `evaluations` once, in array order, using `Variation` (not `VariationDetail`). If an element's flag does not exist, the SDK returns the default value and the evaluation is still timed and reported.

The test service must follow these rules so that measurements are comparable across SDKs:

* Decode the request, construct the context, and convert each `defaultValue` to the SDK's native type before starting any timing. Do not repeat this work inside the passes.
* Measure each individual evaluation with a monotonic clock. The measured interval must contain only the SDK's evaluation call.
* Perform the evaluations sequentially on a single thread. Do not add delays between them.
* Build the response only after the final pass has completed.

The response should be a JSON object with the following properties:

* `results` (array): One element for each element of `evaluations`, in the same order. Each element is a JSON object with these properties:
  * `value` (any): The JSON value of the result from the final pass.
  * `totalNs` (number): The sum of the measured durations of this evaluation across all passes, as an integer number of nanoseconds.
  * `minNs` (number): The smallest single measured duration of this evaluation across all passes, in nanoseconds.
  * `maxNs` (number): The largest single measured duration of this evaluation across all passes, in nanoseconds.
* `durationNs` (number): The wall-clock time for the whole batch, as an integer number of nanoseconds, measured from immediately before the first evaluation of the first pass until immediately after the last evaluation of the final pass. This includes the per-evaluation timing overhead, so it will be greater than or equal to the sum of all `totalNs` values.

Example request:

```json
{
  "command": "evaluateBatch",
  "evaluateBatch": {
    "evaluations": [
      { "flagKey": "flag-a", "valueType": "bool", "defaultValue": false },
      { "flagKey": "flag-b", "valueType": "string", "defaultValue": "none" }
    ],
    "context": { "kind": "user", "key": "user-key" },
    "iterations": 1000
  }
}
```

Example response:

```json
{
  "results": [
    { "value": true, "totalNs": 1240000, "minNs": 910, "maxNs": 41200 },
    { "value": "variant-b", "totalNs": 2875000, "minNs": 2310, "maxNs": 88400 }
  ],
  "durationNs": 4300000
}
```

#### Send identify event

If `command` is `"identifyEvent"`, the test service should call the SDK's `Identify` method.

The `identifyEvent` property in the request body will be a JSON object with these properties:

* `context` (object, optional): The context properties. This is always required unless `user` is provided instead.
* `user` (object, optional): Can be sent instead of `context` to use an old-style user JSON representation.

The response should be an empty 2xx response.

#### Send custom event

If `command` is `"customEvent"`, the test service should tell the SDK to send a custom event. The methods for this normally have names starting with `Track`.

The `customEvent` property in the request body will be a JSON object with these properties:

* `eventKey` (string): The event key.
* `context` (object, optional): The context properties.
  * For client-side SDKs, this is always omitted.
  * For server-side SDKs, this is required unless `user` is provided instead.
* `user` (object, optional): Can be sent instead of `context` to use an old-style user JSON representation.
* `data` (any): If present, a JSON value for the `data` parameter.
* `omitNullData` (boolean or null): See below.
* `metricValue` (number or null): If present, a metric value.

Some SDKs have multiple variants or overloads of `Track`: one that takes both `data` and `metricValue` parameters, one with only `data`, one with neither, etc. To ensure full test coverage, the test service for such an SDK should interpret the parameters as follows:

* A `Track` variant with only `eventKey` and `context` should be called if `data` and `metricValue` are both null _and_ `omitNullData` is true.
* Otherwise, a variant with only `eventKey`, `context`, and `data` should be called if `metricValue` is null.
* Otherwise, call the variant that takes `eventKey`, `context`, `data`, and `metricValue`.

The response should be an empty 2xx response.

#### Flush events

If `command` is `"flushEvents"`, the test service should tell the SDK to initiate an event flush.

The request body, if any, is irrelevant.

The response should be an empty 2xx response.

#### Compute a secure mode hash

If `command` is `"secureModeHash"`, the test service should ask the SDK to compute a secure mode hash for a context.

The test harness will only send this command if the test service has the `"secure-mode-hash"` capability.

The `secureModeHash` property in the request body will be a JSON object with these properties:

* `context` (object, optional): The context properties. This is required unless `user` is provided instead.
* `user` (object, optional): Can be sent instead of `context` to use an old-style user JSON representation.

The response should be a JSON object with a single property, `result`, which is the computed hash as a string.

#### Build a context

If `command` is `"contextBuild"`, the test service should use the SDK's context builder to construct a context and then return a JSON representation of it.

The test harness will only send this command if the test service has the `"context-type"` capability.

The `contextBuild` property in the request body will be a JSON object with these properties:

* `single` (object, optional): If present, this is a JSON object with properties for a single-kind context. The test service should pass these values to the corresponding builder methods if they are present.
  * `kind` (string, optional): Even though a context always has a kind, this is optional because the builder should use `"user"` as a default.
  * `key` (string, required)
  * `name` (string, optional)
  * `anonymous` (boolean, optional)
  * `private` (array of strings, optional): These strings should be treated as attribute references, i.e. they may be slash-delimited paths.
  * `custom` (object, optional): If present, these are name-value pairs for custom attributes.
* `multi` (array, optional): If present, this is an array of objects in the same format as shown for `single` above, for a multi-kind context. Only one of `single` or `multi` will be present.

The response should be a JSON object with these properties:

* `output` (string, optional): If successful, this is the JSON representation of the context as a string.
* `error` (string, optional): If present, this is an error message indicating that the SDK said the context was invalid or could not serialize it.

If the SDK returns an error for this operation, the test service should _not_ return a `4xx` response, but just return the error message in the `error` property. This is because some tests have intentionally invalid values of `input`, but the test service command itself is still valid. That is also why `input` is passed as a serialized string, rather than just being the JSON value itself, since it may be intentionally malformed. The test service should only return an HTTP error code if the request did not use the format described above.

#### Convert a context

If `command` is `"contextConvert"`, the test service should use the SDK's JSON conversions for the context type to parse a context from JSON and then return a JSON representation of the result. This verifies that parsing works correctly _and_ that the SDK does any necessary transformations, such as converting an old-style user to a context, or dropping properties that have null values.

The test harness will only send this command if the test service has the `"context-type"` capability.

The `contextConvert` property in the request body will be a JSON object with these properties:

* `input` (string, required): A string that should be treated as JSON.

The response body and response status are the same as for the `contextBuild` command.

#### Comparison contexts for equality

If `command` is `"contextComparison"`, the test service should construct two separate contexts using the definitions provided in the payload. These contexts should then be compared for equality.

The test harness will only send this command if the test service has the `"context-comparison"` capability.

The `contextComparison` property in the request body will be a JSON object with these properties:

* `context1` (object): One of two contexts which should be constructed and compared. Contains a single field, `single` or `multi`.
  * `single` (object, optional): If present, this is a JSON object with properties for a single-kind context. The test service should pass these values to the corresponding builder methods if they are present.
    * `kind` (string, required): Defines the context's kind property.
    * `key` (string, required): Defines the context's key property.
    * `attributes` (array, optional): If present, this contains an array of context attribute definitions. If the SDK has a builder for a context, these should be applied in the order sent. Each attribute definition contains a name and value field.
    * `privateAttributes` (array, optional): if present, this contains an array of private attribute definitions. Each attribute has a `literal` field to designate how the `value` property should be interpreted. If `literal` is true, the value is an attribute name, rather than an attribute reference. For example, `{"value" : "/foo/bar", "literal" : "true"}` means the attribute named `/foo/bar` rather than a nested object named `bar` under the `foo` object.
  * `multi` (array, optional): If present, this is an array of objects in the same format as shown for `single` above, for a multi-kind context. Only one of `single` or `multi` will be present.
* `context2` (object): The second of two contexts which should be constructed and compared. Structure is identical to `context1`.

The response should be a JSON object with these properties:

* `equals` (boolean): True if the contexts are equal; false otherwise.

#### Get big segment store status

If `command` is `"getBigSegmentStoreStatus"`, the test service should tell the SDK to report on the status of the configured big segment store.

The test harness will only send this command if the test service has the `"big-segments"` capability.

The request body, if any, is irrelevant.

The response should be a JSON object with two boolean properties, `available` and `stale`, corresponding to the standard properties of this status object in all SDKs that support Big Segments.

#### Migration variation

If `command` is `"migrationVariation"`, the test service should tell the SDK to report the current migration stage.

The `migrationVariation` property in the request body will be a JSON object with these properties:

* `key` (string, required) The migration flag key
* `context` (object, required) The context used to determine the migration
* `defaultStage` (string, required) The default migration stage to use as a fallback value

The response is a JSON payload with a single property `result` which contains the stage appropriate for that migration and context.

#### Migration operation

If `command` is `"migrationOperation"`, the test service should instrument the SDK's migration kit and execute either a read or write option.

The `migrationOperation` property in the request body will be a JSON object with these properties:

* `key` (string, required) The migration flag key
* `context` (object, required) The context used to determine the migration
* `defaultStage` (string, required) The default migration stage to use as a fallback value
* `readExecutionOrder` (string, required) Can be "serial", "concurrent", or "random".
* `operation` (string, required) Can be "read" or "write".
* `oldEndpoint` (string, required) The endpoint to post and read from for the old migration origin.
* `newEndpoint` (string, required) The endpoint to post and read from for the old migration origin.
* `payload` (string, optional) An optional payload to provide to the operation method.
* `trackLatency` (bool, required) A flag to determine if the migrator should track latency.
* `trackErrors` (bool, required) A flag to determine if the migrator should track errors.
* `trackConsistency` (bool, required) A flag to determine if the migrator should enable read comparisons. The results will always be simple strings to make for easy comparisons across languages.

The response is a JSON payload with a single property `result`.

* If the operation fails, `result` should contain an error description.
* If the migration operation was a `read`, the `result` field should contain the result of the read method.
* If the operation was a `write`, the `result` field should contain the result of the authoritative write.

#### Register a flag change listener

If `command` is `"registerFlagChangeListener"`, the test service should register a general flag change listener with the SDK — a listener that is notified whenever any flag's configuration changes, whether or not the flag's evaluated value changed.

The test harness will only send this command if the test service has the `"flag-change-listeners"` capability.

The `registerFlagChangeListener` property in the request body will be a JSON object with these properties:

* `listenerId` (string, required): An identifier that the test service should associate with this listener, so that it can later be removed by the `unregisterListener` command. The test service should echo it back in every notification for this listener.
* `callbackUri` (string, required): The URI that the test service should POST a notification to whenever the listener fires. See [Listener notifications](#listener-notifications).

The response should be an empty 2xx response.

#### Register a flag value change listener

If `command` is `"registerFlagValueChangeListener"`, the test service should register a flag *value* change listener with the SDK — a listener that is notified when the evaluated value of one specific flag changes for one specific context.

The test harness will only send this command if the test service has the `"flag-value-change-listeners"` capability. Not all SDKs provide this API; an SDK that only has general flag change listeners should declare `"flag-change-listeners"` and omit this capability.

The `registerFlagValueChangeListener` property in the request body will be a JSON object with these properties:

* `listenerId` (string, required): An identifier that the test service should associate with this listener, so that it can later be removed by the `unregisterListener` command. The test service should echo it back in every notification for this listener.
* `flagKey` (string, required): The key of the flag to watch.
* `context` (object, required): The evaluation context to evaluate the flag for.
* `defaultValue` (any): A JSON value to use as the application default/fallback for the evaluations that the listener performs.
* `callbackUri` (string, required): The URI that the test service should POST a notification to whenever the listener fires. See [Listener notifications](#listener-notifications).

The response should be an empty 2xx response.

#### Unregister a listener

If `command` is `"unregisterListener"`, the test service should remove a listener that was previously registered by `registerFlagChangeListener` or `registerFlagValueChangeListener`, using whatever the SDK's equivalent of an unregister/close operation is. After this command completes, the test service must not POST any further notifications for that listener.

The `unregisterListener` property in the request body will be a JSON object with these properties:

* `listenerId` (string, required): The identifier that was passed when the listener was registered.

The response should be an empty 2xx response.

#### Update test data

If `command` is `"updateTestData"`, the test service should change a flag of the test data source it created for this SDK client, so that the flag serves the given value to every context. The test harness only sends this command if the test service has the capability `"test-data-source"`, to an SDK client that was configured with a `testData` object.

The `updateTestData` property in the request body will be a JSON object with these properties:

* `flagKey` (string, required): The key of the flag to change. The flag may or may not already exist in the test data source.
* `value` (any, required): The value that the flag serves.

The response should be an empty 2xx response.

#### Postfork

If `command` is `"postfork"`, the test service should call the SDK operation that re-initializes the client in a child process after a fork. The test harness only sends this command if the test service has the capability `"postfork"`. The request body has no other properties.

The test service should fork a child process, run the operation on the copy of the client in the child, and send every later command for this client to the child. The client in the parent process keeps running, as it does in the parent process of a web server, and the tests check that it keeps its connections. When the test harness deletes the client, the test service should close the client in both processes. The response should be an empty 2xx response after the operation returns in the child. If the operation fails, the response should be an error.

The child must not use the copies of the parent's connections:

* It should not serve HTTP. It should get commands from the parent over a private channel, such as a pair of pipes, and send the response of each command back the same way.
* It should close the copies of the parent's sockets and of the channels to other children. A copy of a server socket can keep a connection of the test harness open after the parent closes it. A copy of the channel to another child can stop that child from seeing that its channel closed.
* It should exit when its channel to the parent closes, so that it does not outlive the parent.

The test service should also limit the time that it waits for a response from the child, so that a child that hangs makes the test fail instead of stopping the test run.

#### Listener notifications

When a registered listener fires, the test service should POST a JSON object to the `callbackUri` that was provided when the listener was registered, with these properties:

* `listenerId` (string, required): The identifier that was passed when the listener was registered.
* `flagKey` (string, required): The key of the flag that changed.
* `oldValue` (any, optional): The previous evaluated value of the flag. Only present for notifications from a flag *value* change listener (`registerFlagValueChangeListener`).
* `newValue` (any, optional): The new evaluated value of the flag. Only present for notifications from a flag *value* change listener (`registerFlagValueChangeListener`).

For a general flag change listener (`registerFlagChangeListener`), only `listenerId` and `flagKey` are sent; `oldValue` and `newValue` should be omitted, since that listener reports configuration changes rather than value changes and the SDK does not evaluate the flag on its behalf.

### Close client: `DELETE <URL of SDK client instance>`

The test harness sends this request when it is finished using a specific client instance. The test service should use the appropriate SDK operation to shut down the client (normally this is called `Close` or `Dispose`).

The response should be an empty 2xx response if successful, or 500 if the close operation returned an error (for SDKs where that is possible).

## Callback endpoints

As part of the contract tests, the test harness may need to simulate services that are external to the SDK. This allows it to control all of the data that the SDK sees.

The test harness will tell the service where to find these simulated services by passing `baseUri` or `callbackUri` parameters in the service configuration. All of these URIs will point to some endpoint created by the test harness, which is only valid during the lifetime of the specific tests(s) where it is used. They will all have the same hostname and port, the same one that is controlled by the `-port` command-line parameter; the test harness does not listen on multiple ports (so it is safe to expose just one port if it is deployed in Docker), with one exception: the persistent store recovery tests start a TCP proxy on an extra ephemeral loopback port (see the `persistent-data-store-recovery` capability).

### Streaming service

Most of the tests involve injecting some simulated LaunchDarkly environment data into the SDK. The test harness does this with a callback service that mimics the behavior of the LaunchDarkly streaming endpoints.

### Big segments service

SDKs that support Big Segments normally allow the application to configure them with one of several database integrations, using a generic "Big Segment store" interface. The test harness cannot test the integrations for specific databases such as Redis, but it can test whether the SDK sends the expected queries to the database and handles the results correctly. It does this by setting `bigSegments.callbackUri` in the test service configuration to point to a callback service.

The service supports the following requests. For simplicity and to ensure that HTTP clients will not do any caching, they all use the `POST` method.

#### Get metadata: `POST /getMetadata`

The test service should send this request when the SDK calls the method for getting store metadata. The request body, if any, is ignored. The response is a JSON object with these properties:

* `lastUpToDate` (number, required): The epoch millisecond time that the simulated store was last updated.

#### Get context membership: `POST /getMembership`

The test service should send this request when the SDK calls the method for getting a context's Big Segment membership.

The request body is a JSON object with these properties:

* `contextHash` (string, required): A hash of the context key. There is a standard algorithm for computing this; the test harness will check the hash to ensure that the SDK follows the specification.

The response body is a JSON object with these properties:

* `values` (object, optional): A set of properties where each property key is a segment reference string (in the standard format used by SDK Big Segment data), and each value is either `true`, `false`, or `null`.

The test service's Big Segment store implementation should return a corresponding membership state to the SDK. When the SDK queries the membership for any given segment reference string, it gets either `true`, `false`, or "no value" (any key that does not exist in the object should be considered "no value", same as if it had a null value).

On platforms where the membership object is nullable, so that the query method could return null/nil instead of a membership object with no values, the test service should return null/nil if `values` is omitted or null. This lets the test harness verify that the SDK treats these two scenarios as equivalent and does not throw any kind of null reference error.
