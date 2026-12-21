# Change log

All notable changes to the project will be documented in this file. This project adheres to [Semantic Versioning](http://semver.org).

## [3.2.0-alpha.24](https://github.com/launchdarkly/sdk-test-harness/compare/v3.2.0-alpha.23...v3.2.0-alpha.24) (2026-12-21)


### Features

* Test that a stream reconnect drops a basis a selectorless payload cleared ([#741](https://github.com/launchdarkly/sdk-test-harness/issues/741)) ([50ca254](https://github.com/launchdarkly/sdk-test-harness/commit/50ca25425769b2cfdc91d08cd2ba01d42d70f843))
* Test that an FDv2 full transfer clears data kinds it has no items for ([#739](https://github.com/launchdarkly/sdk-test-harness/issues/739)) ([9455615](https://github.com/launchdarkly/sdk-test-harness/commit/945561512026565aaf206fe46e16d5d75ca424a6))
* Test that an initializer's FDv1 directive is ignored without FDv2 synchronizers ([#744](https://github.com/launchdarkly/sdk-test-harness/issues/744)) ([b5a9d69](https://github.com/launchdarkly/sdk-test-harness/commit/b5a9d691d882ddeb68733ab0371ccd6f9877092f))
* Test that events for a flag with no value report the default value ([#743](https://github.com/launchdarkly/sdk-test-harness/issues/743)) ([c034451](https://github.com/launchdarkly/sdk-test-harness/commit/c0344519b1849cdadcf1e9bb7d68585fe7f4ee57))
* Test zero-weight rollouts and segment rules on a context kind the context does not have ([#728](https://github.com/launchdarkly/sdk-test-harness/issues/728)) ([f560d43](https://github.com/launchdarkly/sdk-test-harness/commit/f560d43777ce62f48d4efd4378a4e33755de4868))

## [3.2.0-alpha.23](https://github.com/launchdarkly/sdk-test-harness/compare/v3.2.0-alpha.22...v3.2.0-alpha.23) (2026-12-14)


### Features

* Test that the in operator matches an integer and a float with the same value ([#724](https://github.com/launchdarkly/sdk-test-harness/issues/724)) ([c51a361](https://github.com/launchdarkly/sdk-test-harness/commit/c51a36129b3da8d452dd64811b603bb1dc0e3f70))


### Bug Fixes

* Extract the Windows harness archive without unzip ([#734](https://github.com/launchdarkly/sdk-test-harness/issues/734)) ([813c581](https://github.com/launchdarkly/sdk-test-harness/commit/813c581e4dfe1670559b08bf9c1b8fca63476bb6))

## [3.2.0-alpha.22](https://github.com/launchdarkly/sdk-test-harness/compare/v3.2.0-alpha.21...v3.2.0-alpha.22) (2026-12-04)


### Features

* Add contract tests for client-side FDv2 ping streams ([#708](https://github.com/launchdarkly/sdk-test-harness/issues/708)) ([515d916](https://github.com/launchdarkly/sdk-test-harness/commit/515d916597f29677ab4098a4c57d1b49aa38dc42))
* Add contract tests for parking FDv2 synchronizers after unexpected failures ([#721](https://github.com/launchdarkly/sdk-test-harness/issues/721)) ([06c8b33](https://github.com/launchdarkly/sdk-test-harness/commit/06c8b332d40fc171745a2ce00a14a09e57955928))
* Test date-time values with up to 9 fractional digits in before and after clauses ([#720](https://github.com/launchdarkly/sdk-test-harness/issues/720)) ([d4bd971](https://github.com/launchdarkly/sdk-test-harness/commit/d4bd971552304123eaf01d100d1bad8a827edbb9))
* Test that polling discards a stale ETag ([#704](https://github.com/launchdarkly/sdk-test-harness/issues/704)) ([2ab7fe3](https://github.com/launchdarkly/sdk-test-harness/commit/2ab7fe3614ab23b3108f90b15b3ccece17185881))

## [3.2.0-alpha.21](https://github.com/launchdarkly/sdk-test-harness/compare/v3.2.0-alpha.20...v3.2.0-alpha.21) (2026-11-25)


### Features

* Add client-side experiment exposure change listener tests ([#602](https://github.com/launchdarkly/sdk-test-harness/issues/602)) ([934db6f](https://github.com/launchdarkly/sdk-test-harness/commit/934db6fc965dddbd83855351dd13faa0db5cbcbb))
* Add context conversion tests for non-string private attribute entries ([#698](https://github.com/launchdarkly/sdk-test-harness/issues/698)) ([17eb5af](https://github.com/launchdarkly/sdk-test-harness/commit/17eb5af286ba16c7c182b5adcd3c11245707f358))
* Test that old-style user privateAttributeNames are literal attribute names ([#702](https://github.com/launchdarkly/sdk-test-harness/issues/702)) ([e5a06b3](https://github.com/launchdarkly/sdk-test-harness/commit/e5a06b33729082c0578336e9195f4783e552d6a5))
* Verify client-side SDKs send the full context in flag requests after identify ([#696](https://github.com/launchdarkly/sdk-test-harness/issues/696)) ([97227c9](https://github.com/launchdarkly/sdk-test-harness/commit/97227c963fc0c9cce21d2a1c628a98e246212def))
* Verify client-side SDKs send unredacted contexts for flag requests ([c92b6b9](https://github.com/launchdarkly/sdk-test-harness/commit/c92b6b91cc42d94948e89c0d7d4a012387e6652a))

## [3.2.0-alpha.20](https://github.com/launchdarkly/sdk-test-harness/compare/v3.2.0-alpha.19...v3.2.0-alpha.20) (2026-11-20)


### Features

* Add contract tests for FDv2 payloads without a selector ([#600](https://github.com/launchdarkly/sdk-test-harness/issues/600)) ([b2b8614](https://github.com/launchdarkly/sdk-test-harness/commit/b2b861468825f2d2799dbf0da54a30b3ec39312a))
* Add event tests for typed evaluations that get the wrong type ([#652](https://github.com/launchdarkly/sdk-test-harness/issues/652)) ([2ec8960](https://github.com/launchdarkly/sdk-test-harness/commit/2ec8960c510c1ef7c3ab8c596333a8f2b3b9fff0))
* Add tests that stored flags keep their client-side availability ([#657](https://github.com/launchdarkly/sdk-test-harness/issues/657)) ([fda67a3](https://github.com/launchdarkly/sdk-test-harness/commit/fda67a3443cf3e61bc9dc5d6471981ff0f2b39ab))
* Check that a segment tombstone in a persistent store is not read as a live segment ([#675](https://github.com/launchdarkly/sdk-test-harness/issues/675)) ([d68175d](https://github.com/launchdarkly/sdk-test-harness/commit/d68175ddc59b0cca7e3e96111615163a610756b9))
* Check that SDK requests identify the SDK in a user agent header ([#662](https://github.com/launchdarkly/sdk-test-harness/issues/662)) ([211ae23](https://github.com/launchdarkly/sdk-test-harness/commit/211ae23918e23c480ba5b0c503b9c7794a121fd4))
* Check that SDKs flush events automatically at the flush interval ([#670](https://github.com/launchdarkly/sdk-test-harness/issues/670)) ([0424cab](https://github.com/launchdarkly/sdk-test-harness/commit/0424cabef964c039333cb988284ed90f617b6f55))
* Check that SDKs send diagnostic events to the diagnostic endpoint ([#671](https://github.com/launchdarkly/sdk-test-harness/issues/671)) ([bf93799](https://github.com/launchdarkly/sdk-test-harness/commit/bf93799df059d1a289f3ce4839696028d040d9ff))
* Check that summary events count a wrong-type default separately from the flag value ([#666](https://github.com/launchdarkly/sdk-test-harness/issues/666)) ([bef706b](https://github.com/launchdarkly/sdk-test-harness/commit/bef706be5b708c319ac622866fa72aaf59c6c87b))
* Check the events for a prerequisite that is off ([#665](https://github.com/launchdarkly/sdk-test-harness/issues/665)) ([f1db1c9](https://github.com/launchdarkly/sdk-test-harness/commit/f1db1c9b0333d3bbfeac794bdb7ecbefda84303e))
* Check the start and end dates of summary events ([#660](https://github.com/launchdarkly/sdk-test-harness/issues/660)) ([29397b8](https://github.com/launchdarkly/sdk-test-harness/commit/29397b8e9cc34cd6fbc51e9eb672cef26d5efb88))


### Bug Fixes

* Allow for a different SDK clock in the summary start and end dates test ([#673](https://github.com/launchdarkly/sdk-test-harness/issues/673)) ([cbcc0da](https://github.com/launchdarkly/sdk-test-harness/commit/cbcc0da4dbc2ce15b54f9e5b2308a4017c164d61))

## [3.2.0-alpha.19](https://github.com/launchdarkly/sdk-test-harness/compare/v3.2.0-alpha.18...v3.2.0-alpha.19) (2026-11-16)


### Bug Fixes

* Check forbidden tag values against the tags header ([#649](https://github.com/launchdarkly/sdk-test-harness/issues/649)) ([9e0da62](https://github.com/launchdarkly/sdk-test-harness/commit/9e0da6252a210c934540f986c83dd4ac6c4b65c3))

## [3.2.0-alpha.18](https://github.com/launchdarkly/sdk-test-harness/compare/v3.2.0-alpha.17...v3.2.0-alpha.18) (2026-11-16)


### Features

* Add evaluation tests that send flag JSON exactly as written ([#642](https://github.com/launchdarkly/sdk-test-harness/issues/642)) ([02262ea](https://github.com/launchdarkly/sdk-test-harness/commit/02262eac8474a3728a8e957bf07631b0a0fea8ec))
* Add server-side event tests for tracking rules, experiments and index events ([#643](https://github.com/launchdarkly/sdk-test-harness/issues/643)) ([8270594](https://github.com/launchdarkly/sdk-test-harness/commit/82705949383cb0d8b5c113ae048676169d7554fd))
* Add tests that a listener is not notified after it is unregistered ([#641](https://github.com/launchdarkly/sdk-test-harness/issues/641)) ([552d6f1](https://github.com/launchdarkly/sdk-test-harness/commit/552d6f111a843b2e28ba3d2f1ae70d3464f7d616))
* Test that an override file with a deleted entry fails the reload ([#599](https://github.com/launchdarkly/sdk-test-harness/issues/599)) ([d3c185a](https://github.com/launchdarkly/sdk-test-harness/commit/d3c185a2b54c8cfff1e49d5184c330af6cfccef0))


### Bug Fixes

* Check the order of client-side prerequisite feature events ([#634](https://github.com/launchdarkly/sdk-test-harness/issues/634)) ([9676858](https://github.com/launchdarkly/sdk-test-harness/commit/9676858464f8e3ba1c218ec7c846e4ba0870017b))
* Decode characters outside the Basic Multilingual Plane in test service responses ([#631](https://github.com/launchdarkly/sdk-test-harness/issues/631)) ([960fb18](https://github.com/launchdarkly/sdk-test-harness/commit/960fb18a1fae54614f79786ed28f394304f316a9))
* Give the events-disabled tests an events URI so that they detect sent events ([#639](https://github.com/launchdarkly/sdk-test-harness/issues/639)) ([af47688](https://github.com/launchdarkly/sdk-test-harness/commit/af47688568085d2259655c1171452d0dd1d857da))
* Infer typed defaults from v3 server-side flag data ([#640](https://github.com/launchdarkly/sdk-test-harness/issues/640)) ([fbe1fdd](https://github.com/launchdarkly/sdk-test-harness/commit/fbe1fdde611f8dd160025597526e1b71c3452cc4))
* Make the sampling, identify and PHP header event tests check what they are named for ([#633](https://github.com/launchdarkly/sdk-test-harness/issues/633)) ([a6bc5c1](https://github.com/launchdarkly/sdk-test-harness/commit/a6bc5c17d8436bc5f0dd1b8d2bfbd414d8af9fa7))
* Make the wrapper and tags header-absence checks detect a sent header ([#632](https://github.com/launchdarkly/sdk-test-harness/issues/632)) ([61d1024](https://github.com/launchdarkly/sdk-test-harness/commit/61d102434132496af1cb12c52e3981a8070a2b1c))
* Name localhost in the subjectAltName of the harness TLS certificate ([#630](https://github.com/launchdarkly/sdk-test-harness/issues/630)) ([b0c3778](https://github.com/launchdarkly/sdk-test-harness/commit/b0c377837e8ac53bc42afcdb593fc82324155c6b))
* Request the detail in the beforeEvaluation hook tests with detail ([#635](https://github.com/launchdarkly/sdk-test-harness/issues/635)) ([c551622](https://github.com/launchdarkly/sdk-test-harness/commit/c5516220634abf109f380df9d38cbcd4b8ff368d))
* Run the all-flags error reason test only on SDKs that support reasons ([#636](https://github.com/launchdarkly/sdk-test-harness/issues/636)) ([7ed439e](https://github.com/launchdarkly/sdk-test-harness/commit/7ed439e183b7d8c952879077815aae5c47a46d32))
* Send only the intended flags in the large payload polling test ([#637](https://github.com/launchdarkly/sdk-test-harness/issues/637)) ([0102985](https://github.com/launchdarkly/sdk-test-harness/commit/0102985a752af62aa33c6b52ccc14c37d84a5df1))
* Send the initial retry delay with the default streaming synchronizer ([#638](https://github.com/launchdarkly/sdk-test-harness/issues/638)) ([afd82c3](https://github.com/launchdarkly/sdk-test-harness/commit/afd82c32b57b62846c24bcc2aa916a773843e898))

## [3.2.0-alpha.17](https://github.com/launchdarkly/sdk-test-harness/compare/v3.2.0-alpha.16...v3.2.0-alpha.17) (2026-11-06)


### Features

* Add evaluation tests for exact key matching ([#580](https://github.com/launchdarkly/sdk-test-harness/issues/580)) ([294fc9c](https://github.com/launchdarkly/sdk-test-harness/commit/294fc9c99e92a4411490a011357f8bed080bde5b))
* Add evaluation tests for keys that name built-in object members ([#586](https://github.com/launchdarkly/sdk-test-harness/issues/586)) ([5ded137](https://github.com/launchdarkly/sdk-test-harness/commit/5ded137444ed6b5bb6107c1a987112e8054975e8))
* Add evaluation tests for the matches operator ([#549](https://github.com/launchdarkly/sdk-test-harness/issues/549)) ([449cc3c](https://github.com/launchdarkly/sdk-test-harness/commit/449cc3cf54c84848affcad8192a5336eb17a00c8))
* Add evaluation tests that equality does not coerce strings and numbers ([#581](https://github.com/launchdarkly/sdk-test-harness/issues/581)) ([6a85a49](https://github.com/launchdarkly/sdk-test-harness/commit/6a85a49e92130baf31df63bf4ffafb728348311c))
* Add persistence tests for the file and test data sources ([#537](https://github.com/launchdarkly/sdk-test-harness/issues/537)) ([bac24a7](https://github.com/launchdarkly/sdk-test-harness/commit/bac24a74e3be304df1ee37cd1d12eb8f78fe6193))


### Bug Fixes

* Detect an FDv1 fallback in the test for a directive without a configured fallback ([#559](https://github.com/launchdarkly/sdk-test-harness/issues/559)) ([90294ca](https://github.com/launchdarkly/sdk-test-harness/commit/90294ca528395c0b91d7176acbe6ba901584df06))
* Let the client fail to initialize in the invalid TLS certificate tests ([#558](https://github.com/launchdarkly/sdk-test-harness/issues/558)) ([98de463](https://github.com/launchdarkly/sdk-test-harness/commit/98de46331861ff104f62c7aa15a76c218ac7b906))
* Make persistence tests assert the versioning they name ([#583](https://github.com/launchdarkly/sdk-test-harness/issues/583)) ([a8c73d9](https://github.com/launchdarkly/sdk-test-harness/commit/a8c73d999d638c5cd7bb8ca5131327b4e254b40e))
* Make the stream URL path and proxy tests use the base URI under test (V2/V3 consolidation) ([#565](https://github.com/launchdarkly/sdk-test-harness/issues/565)) ([8341d88](https://github.com/launchdarkly/sdk-test-harness/commit/8341d88f0c27ce76d347bf680b8a6c569e350724))
* Run the client-side streaming retry tests against Roku through its handshake ([#575](https://github.com/launchdarkly/sdk-test-harness/issues/575)) ([70e961e](https://github.com/launchdarkly/sdk-test-harness/commit/70e961e1f58a1cdada345225556fc201d46263eb))
* Send a start wait of 30 seconds, not 30 billion milliseconds, in the recoverable FDv2 fallback test ([#589](https://github.com/launchdarkly/sdk-test-harness/issues/589)) ([c35ba8c](https://github.com/launchdarkly/sdk-test-harness/commit/c35ba8ca504566f5bddd39d1c57b9aa7b653ee6a))
* Send distinct wire shapes for big segment membership cases ([#579](https://github.com/launchdarkly/sdk-test-harness/issues/579)) ([5b0d79d](https://github.com/launchdarkly/sdk-test-harness/commit/5b0d79deea31eff02d00f5bb8a06d40858fd65fd))
* Show why the test suite cannot run when the SDK type is unknown ([#564](https://github.com/launchdarkly/sdk-test-harness/issues/564)) ([f35a835](https://github.com/launchdarkly/sdk-test-harness/commit/f35a835c0d9b34a0c86fcdb377ab9bfbcde3f088))
* Stop the mock polling service from hanging after it reports unavailable data ([#563](https://github.com/launchdarkly/sdk-test-harness/issues/563)) ([1338d95](https://github.com/launchdarkly/sdk-test-harness/commit/1338d9534243ac298e7a16c4cfc92879000a3d49))

## [3.2.0-alpha.16](https://github.com/launchdarkly/sdk-test-harness/compare/v3.2.0-alpha.15...v3.2.0-alpha.16) (2026-11-03)


### Features

* Add evaluation tests for a segment referenced more than once ([#553](https://github.com/launchdarkly/sdk-test-harness/issues/553)) ([96e64a8](https://github.com/launchdarkly/sdk-test-harness/commit/96e64a8ac0d1f127e40c4824b779d7889282a836))
* Add evaluation tests for clause values of the wrong type ([#550](https://github.com/launchdarkly/sdk-test-harness/issues/550)) ([e5abd40](https://github.com/launchdarkly/sdk-test-harness/commit/e5abd40ac22546daf105dca70027c121552f65b2))
* Add evaluation tests for falsy and look-alike variation values ([#554](https://github.com/launchdarkly/sdk-test-harness/issues/554)) ([57692bd](https://github.com/launchdarkly/sdk-test-harness/commit/57692bd83803ebd7a821594bc87861e96492edc1))
* Add evaluation tests for numbers in exponent notation ([#551](https://github.com/launchdarkly/sdk-test-harness/issues/551)) ([e5788fe](https://github.com/launchdarkly/sdk-test-harness/commit/e5788fede05c0d706930da71aca488852170119b))
* Add evaluation tests for old user built-in attributes ([#555](https://github.com/launchdarkly/sdk-test-harness/issues/555)) ([411a4df](https://github.com/launchdarkly/sdk-test-harness/commit/411a4df258927b4191e2695a04823a1b0dd269d8))
* Add evaluation tests for rollout bucket boundaries and seeded rollouts ([#552](https://github.com/launchdarkly/sdk-test-harness/issues/552)) ([c17486a](https://github.com/launchdarkly/sdk-test-harness/commit/c17486ac516290b25cbb5cd82d2a5092a25d9703))
* Add flag override tests for a client whose store holds flags without the init key ([#539](https://github.com/launchdarkly/sdk-test-harness/issues/539)) ([3c1ba64](https://github.com/launchdarkly/sdk-test-harness/commit/3c1ba64a3329bc424aa27d46163eabe031860e81))


### Bug Fixes

* Make evaluation data files test what they claim ([#556](https://github.com/launchdarkly/sdk-test-harness/issues/556)) ([e3b844d](https://github.com/launchdarkly/sdk-test-harness/commit/e3b844d5cac80915d5e3843f27459cb95b0d665b))

## [3.2.0-alpha.15](https://github.com/launchdarkly/sdk-test-harness/compare/v3.2.0-alpha.14...v3.2.0-alpha.15) (2026-10-23)


### Features

* Add change notification tests for flag overrides ([#515](https://github.com/launchdarkly/sdk-test-harness/issues/515)) ([7f2ed95](https://github.com/launchdarkly/sdk-test-harness/commit/7f2ed95619a79185388e2602d601b60264bdfbaf))
* add contract tests for malformed flag and segment definitions ([#503](https://github.com/launchdarkly/sdk-test-harness/issues/503)) ([0d49bb9](https://github.com/launchdarkly/sdk-test-harness/commit/0d49bb9a16907e8c22bb162e4f8083962875eae8))
* Add flag change listener tests for dependent flags ([#514](https://github.com/launchdarkly/sdk-test-harness/issues/514)) ([15f3bb0](https://github.com/launchdarkly/sdk-test-harness/commit/15f3bb05ddadbcfc1f13aa4ec5b259d755cf198b))

## [3.2.0-alpha.14](https://github.com/launchdarkly/sdk-test-harness/compare/v3.2.0-alpha.13...v3.2.0-alpha.14) (2026-10-20)


### Features

* Add event context tests for private attributes with private nested properties ([#499](https://github.com/launchdarkly/sdk-test-harness/issues/499)) ([70ea398](https://github.com/launchdarkly/sdk-test-harness/commit/70ea398cd4b2d655607b29f6012e6c53d26cd164))

## [3.2.0-alpha.13](https://github.com/launchdarkly/sdk-test-harness/compare/v3.2.0-alpha.12...v3.2.0-alpha.13) (2026-10-15)


### Features

* add contract tests for file-based flag overrides ([#374](https://github.com/launchdarkly/sdk-test-harness/issues/374)) ([9fb28cb](https://github.com/launchdarkly/sdk-test-harness/commit/9fb28cb57749ecde0ad527c83b88d728fcaff352))

## [3.2.0-alpha.12](https://github.com/launchdarkly/sdk-test-harness/compare/v3.2.0-alpha.11...v3.2.0-alpha.12) (2026-10-13)


### Features

* adding contract tests for persistent store recovery write back ([#464](https://github.com/launchdarkly/sdk-test-harness/issues/464)) ([d7d0fec](https://github.com/launchdarkly/sdk-test-harness/commit/d7d0feca997b9127933559b079899e3977573edf))

## [3.2.0-alpha.11](https://github.com/launchdarkly/sdk-test-harness/compare/v3.2.0-alpha.10...v3.2.0-alpha.11) (2026-10-08)


### Features

* adding client side bootstrap tests ([#462](https://github.com/launchdarkly/sdk-test-harness/issues/462)) ([9c1810d](https://github.com/launchdarkly/sdk-test-harness/commit/9c1810d59a2a16dfae8310f7f0655efcd8e57cdc))
* Port client-side prerequisite cycle detection tests to v3 ([#473](https://github.com/launchdarkly/sdk-test-harness/issues/473)) ([7e65a58](https://github.com/launchdarkly/sdk-test-harness/commit/7e65a58b106cebfc7558fd03623637adcaa1e496))
* port client-side streaming retry contract tests to v3 ([#475](https://github.com/launchdarkly/sdk-test-harness/issues/475)) ([f968442](https://github.com/launchdarkly/sdk-test-harness/commit/f968442f9283af7aa7f9fb2bfdc2172e27617d1c))


### Bug Fixes

* Verify all-items reads for empty and single-item collections ([#466](https://github.com/launchdarkly/sdk-test-harness/issues/466)) ([489a780](https://github.com/launchdarkly/sdk-test-harness/commit/489a780798f528bc39697dab8d8d1cc461a6e2bb))
* Verify SDKs read all three persistent-store tombstone shapes ([#484](https://github.com/launchdarkly/sdk-test-harness/issues/484)) ([a9a0696](https://github.com/launchdarkly/sdk-test-harness/commit/a9a0696f22ad27987f296ccddfc0797ab5713828))

## [3.2.0-alpha.10](https://github.com/launchdarkly/sdk-test-harness/compare/v3.2.0-alpha.9...v3.2.0-alpha.10) (2026-09-08)


### Features

* Add client-use-post capability and POST request variants ([#445](https://github.com/launchdarkly/sdk-test-harness/issues/445)) ([377a9ac](https://github.com/launchdarkly/sdk-test-harness/commit/377a9acc00b97392f453d2df35d811c58c6bd5fd))


### Bug Fixes

* Authenticate release asset downloads with GITHUB_TOKEN ([#418](https://github.com/launchdarkly/sdk-test-harness/issues/418)) ([b0f6e5e](https://github.com/launchdarkly/sdk-test-harness/commit/b0f6e5e07c228c175704624c56f39422371fb45a))
* Correct module path to v3 ([#435](https://github.com/launchdarkly/sdk-test-harness/issues/435)) ([8f3ce46](https://github.com/launchdarkly/sdk-test-harness/commit/8f3ce46dba0079c44d17fc4444bb3e98ced319a5))

## [3.2.0-alpha.9](https://github.com/launchdarkly/sdk-test-harness/compare/v3.2.0-alpha.8...v3.2.0-alpha.9) (2026-08-19)


### Features

* Remove FDv2 payload-filter test scenarios ([#431](https://github.com/launchdarkly/sdk-test-harness/issues/431)) ([628fd54](https://github.com/launchdarkly/sdk-test-harness/commit/628fd540bca597b44ed27a2b8148c291d3693470))

## [3.2.0-alpha.8](https://github.com/launchdarkly/sdk-test-harness/compare/v3.2.0-alpha.7...v3.2.0-alpha.8) (2026-08-19)


### Features

* Verify per-context private attributes are not applied to other contexts ([#429](https://github.com/launchdarkly/sdk-test-harness/issues/429)) ([0a35294](https://github.com/launchdarkly/sdk-test-harness/commit/0a35294aa920b9bdd35943a94b1e6073fcfb79a6))

## [3.2.0-alpha.7](https://github.com/launchdarkly/sdk-test-harness/compare/v3.2.0-alpha.6...v3.2.0-alpha.7) (2026-08-14)


### Features

* Assert the FDv2 polling request sends the basis query parameter ([#420](https://github.com/launchdarkly/sdk-test-harness/issues/420)) ([18aa931](https://github.com/launchdarkly/sdk-test-harness/commit/18aa931e7b8d402ba269d8158c1875fb80ed67d4))


### Bug Fixes

* Retry the test harness download and surface curl errors ([#413](https://github.com/launchdarkly/sdk-test-harness/issues/413)) ([a11c518](https://github.com/launchdarkly/sdk-test-harness/commit/a11c51843916f729ce40b3e8632fe91bba469a32))

## [3.2.0-alpha.6](https://github.com/launchdarkly/sdk-test-harness/compare/v3.1.1-alpha.6...v3.2.0-alpha.6) (2026-08-12)


### Features

* Add contract test for streaming connection close on client shutdown ([#403](https://github.com/launchdarkly/sdk-test-harness/issues/403)) ([0f91b2a](https://github.com/launchdarkly/sdk-test-harness/commit/0f91b2a4d27970bc4b603f21c6a8d7925c2aa7c6))
* Add contract tests for client-side secure mode hash (h query param) ([#376](https://github.com/launchdarkly/sdk-test-harness/issues/376)) ([3e3012c](https://github.com/launchdarkly/sdk-test-harness/commit/3e3012caf59352c8f800d76b4d184fb41635c986))
* Add hook-environment-id capability and test ([#412](https://github.com/launchdarkly/sdk-test-harness/issues/412)) ([922989a](https://github.com/launchdarkly/sdk-test-harness/commit/922989a6808e5d30ec08da66d952f788013af95a))
* Add migration op event context redaction tests ([#385](https://github.com/launchdarkly/sdk-test-harness/issues/385)) ([34d68e9](https://github.com/launchdarkly/sdk-test-harness/commit/34d68e9a15d1450b98317b91bc8d7119bd1f7f5b))
* add tests for handling redacting attributes prefixed with `/` correctly ([#381](https://github.com/launchdarkly/sdk-test-harness/issues/381)) ([ff6929d](https://github.com/launchdarkly/sdk-test-harness/commit/ff6929d9d51b6f87b168a25e32473cad7f2075b4))
* Verify the in operator keeps booleans and numbers distinct ([fac2879](https://github.com/launchdarkly/sdk-test-harness/commit/fac287936f2f8f8d566318fa55dd1b88a87b9028))


### Bug Fixes

* Correct privateAttributes JSON tag in context comparison params ([#392](https://github.com/launchdarkly/sdk-test-harness/issues/392)) ([d9d2c01](https://github.com/launchdarkly/sdk-test-harness/commit/d9d2c01293721f3d5d88da03cbd1e5c818ee9c61))
* Fix capability guarding custom event redaction ([#387](https://github.com/launchdarkly/sdk-test-harness/issues/387)) ([4d3419b](https://github.com/launchdarkly/sdk-test-harness/commit/4d3419b3aa6303c0d107e856fd82be4e7868a80d))
* Only expect custom-event anonymous redaction for server SDKs ([#389](https://github.com/launchdarkly/sdk-test-harness/issues/389)) ([032ae14](https://github.com/launchdarkly/sdk-test-harness/commit/032ae1443dee122febeaa0cbe817d435587fac8b))
* prevent client side wrapper test datasystem from colliding with primary connection mode ([#394](https://github.com/launchdarkly/sdk-test-harness/issues/394)) ([fb40bc6](https://github.com/launchdarkly/sdk-test-harness/commit/fb40bc62168889e1acb4cbf0857e5a8255865cd6))

## [3.1.1-alpha.6](https://github.com/launchdarkly/sdk-test-harness/compare/v3.1.0-alpha.6...v3.1.1-alpha.6) (2026-06-05)


### Bug Fixes

* Do not record intermediate poll misses in FDv2 validatePayloadReceived ([721db52](https://github.com/launchdarkly/sdk-test-harness/commit/721db5218b9aab892dbae1bb23395c0e98ae0cf4))

## [3.1.0-alpha.6](https://github.com/launchdarkly/sdk-test-harness/compare/v3.0.0-alpha.6...v3.1.0-alpha.6) (2026-06-03)


### Features

* Assert hook execution order for evaluation and track stages ([#343](https://github.com/launchdarkly/sdk-test-harness/issues/343)) ([dee6b74](https://github.com/launchdarkly/sdk-test-harness/commit/dee6b74392693c2fee4d78e4c36b15d4c97f7b3e))
* updates so FDv2 tests can run against client side sdks ([#325](https://github.com/launchdarkly/sdk-test-harness/issues/325)) ([b12862a](https://github.com/launchdarkly/sdk-test-harness/commit/b12862a9c5c27726cc6861edc42db3801ce64f04))

## [2.35.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.34.0...v2.35.0) (2026-04-22)


### Features

* Include hook coverage for PHP tests ([#331](https://github.com/launchdarkly/sdk-test-harness/issues/331)) ([78e9a56](https://github.com/launchdarkly/sdk-test-harness/commit/78e9a56583ca1e3b5e71a95d3780a8365126baaa))


### Bug Fixes

* js client sdk header tests can match auth headers ([#316](https://github.com/launchdarkly/sdk-test-harness/issues/316)) ([01f2610](https://github.com/launchdarkly/sdk-test-harness/commit/01f26104ea3742ca5d994f6a52f597b64470ccc4))

## [2.34.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.33.0...v2.34.0) (2026-02-23)


### Features

* Expand `http-proxy` capability to test server-side ([#318](https://github.com/launchdarkly/sdk-test-harness/issues/318)) ([2b75c1d](https://github.com/launchdarkly/sdk-test-harness/commit/2b75c1dca0620e05b28ec4586faf1036e2a32d72))

## [2.33.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.32.1...v2.33.0) (2025-10-31)


### Features

* Add test count summary to display total and skipped tests ([#307](https://github.com/launchdarkly/sdk-test-harness/issues/307)) ([7662be6](https://github.com/launchdarkly/sdk-test-harness/commit/7662be6e1ccf7102f1478a8a912dfcad740246f1))

## [2.32.1](https://github.com/launchdarkly/sdk-test-harness/compare/v2.32.0...v2.32.1) (2025-10-17)


### Bug Fixes

* Only use h.RequireNever, not require.Never. ([#305](https://github.com/launchdarkly/sdk-test-harness/issues/305)) ([8b95fa5](https://github.com/launchdarkly/sdk-test-harness/commit/8b95fa5d446417d6cb2c159a7ecf628a68645832))

## [2.32.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.31.0...v2.32.0) (2025-04-25)


### Features

* Add `track-hooks` capability ([#299](https://github.com/launchdarkly/sdk-test-harness/issues/299)) ([dfd6ed6](https://github.com/launchdarkly/sdk-test-harness/commit/dfd6ed6f7bf197692660025262ef18d3fbdfccf0))

## [2.31.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.30.2...v2.31.0) (2025-04-22)


### Features

* Add support for client-side per-context summary events. ([#294](https://github.com/launchdarkly/sdk-test-harness/issues/294)) ([0a225b3](https://github.com/launchdarkly/sdk-test-harness/commit/0a225b36c7082a87aeab04a5d207fc555df1c14a))

## [2.30.2](https://github.com/launchdarkly/sdk-test-harness/compare/v2.30.1...v2.30.2) (2025-04-15)


### Bug Fixes

* Adjust application tag tests to consider auto env capability ([#292](https://github.com/launchdarkly/sdk-test-harness/issues/292)) ([faab725](https://github.com/launchdarkly/sdk-test-harness/commit/faab725f00d393ece15572f74bc66c3205d48af0))

## [2.30.1](https://github.com/launchdarkly/sdk-test-harness/compare/v2.30.0...v2.30.1) (2025-03-21)


### Bug Fixes

* Fix generation of `tags` capability tests ([#290](https://github.com/launchdarkly/sdk-test-harness/issues/290)) ([9046560](https://github.com/launchdarkly/sdk-test-harness/commit/90465605267fff8b6d5e24187e62236db759d59c))

## [2.30.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.29.3...v2.30.0) (2025-03-20)


### Features

* Add `instance-id` capability to ensure headers are set ([#287](https://github.com/launchdarkly/sdk-test-harness/issues/287)) ([a889661](https://github.com/launchdarkly/sdk-test-harness/commit/a889661caae870f22365947474500f6912edc1b4))

## [2.29.3](https://github.com/launchdarkly/sdk-test-harness/compare/v2.29.2...v2.29.3) (2025-03-18)


### Bug Fixes

* Add missing capability guard to custom event test ([#285](https://github.com/launchdarkly/sdk-test-harness/issues/285)) ([8464e9f](https://github.com/launchdarkly/sdk-test-harness/commit/8464e9ffd0f93920a13cc8181967097277d12491))

## [2.29.2](https://github.com/launchdarkly/sdk-test-harness/compare/v2.29.1...v2.29.2) (2025-03-18)


### Bug Fixes

* Add missing capability guard to custom event test ([#283](https://github.com/launchdarkly/sdk-test-harness/issues/283)) ([8fcb395](https://github.com/launchdarkly/sdk-test-harness/commit/8fcb395efec927ab6fd5972b57e3ac00110f75cf))

## [2.29.1](https://github.com/launchdarkly/sdk-test-harness/compare/v2.29.0...v2.29.1) (2025-03-13)


### Bug Fixes

* Replace custom event redaction test with appropriate capability ([#281](https://github.com/launchdarkly/sdk-test-harness/issues/281)) ([ce976cd](https://github.com/launchdarkly/sdk-test-harness/commit/ce976cda29a40ca0708a919f325e275c59b75441))

## [2.29.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.28.0...v2.29.0) (2025-03-13)


### Features

* Inline context for custom and migration op events ([#278](https://github.com/launchdarkly/sdk-test-harness/issues/278)) ([c5d13d1](https://github.com/launchdarkly/sdk-test-harness/commit/c5d13d1633cac4ea26cdd06d1306330ca7461d5c))

## [2.28.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.27.0...v2.28.0) (2025-01-15)


### Features

* Expand big segment support to PHP ([#276](https://github.com/launchdarkly/sdk-test-harness/issues/276)) ([0f4591a](https://github.com/launchdarkly/sdk-test-harness/commit/0f4591abc22dac807fd6de9f96c0fb959bb14614))

## [2.27.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.26.0...v2.27.0) (2024-11-19)


### Features

* add http proxy test for client-side events ([#265](https://github.com/launchdarkly/sdk-test-harness/issues/265)) ([dfec55f](https://github.com/launchdarkly/sdk-test-harness/commit/dfec55fda44142fd16f5755fcc098e78fad15a1c))
* add http proxy test for client-side polling ([#264](https://github.com/launchdarkly/sdk-test-harness/issues/264)) ([1ef3bc2](https://github.com/launchdarkly/sdk-test-harness/commit/1ef3bc261d1de20cf9a2e13789a4865a12d4c2f3))

## [2.26.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.25.1...v2.26.0) (2024-11-18)


### Features

* add streaming mode http proxy test ([#258](https://github.com/launchdarkly/sdk-test-harness/issues/258)) ([b4e149e](https://github.com/launchdarkly/sdk-test-harness/commit/b4e149e1b5beca3c2bdb9b996678277c540bde23))

## [2.25.1](https://github.com/launchdarkly/sdk-test-harness/compare/v2.25.0...v2.25.1) (2024-11-06)


### Bug Fixes

* Allow for more flexible flag key in tombstone ([#256](https://github.com/launchdarkly/sdk-test-harness/issues/256)) ([2a0e8e7](https://github.com/launchdarkly/sdk-test-harness/commit/2a0e8e7293696b0c5934209cc8072897b6a8156e))

## [2.25.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.24.2...v2.25.0) (2024-10-31)


### Features

* Introduce persistent store testing  support ([#254](https://github.com/launchdarkly/sdk-test-harness/issues/254)) ([cd03f57](https://github.com/launchdarkly/sdk-test-harness/commit/cd03f57382f6e1a16d1aa289aeaf5e614557d63d))

## [2.24.2](https://github.com/launchdarkly/sdk-test-harness/compare/v2.24.1...v2.24.2) (2024-10-29)


### Bug Fixes

* don't send 'null' when no prereqs present ([#251](https://github.com/launchdarkly/sdk-test-harness/issues/251)) ([6480865](https://github.com/launchdarkly/sdk-test-harness/commit/6480865eb7f7c51d3e57c243e10dc4392036ca3c))
* summary events should allow null default value in counter ([#253](https://github.com/launchdarkly/sdk-test-harness/issues/253)) ([9b4d98f](https://github.com/launchdarkly/sdk-test-harness/commit/9b4d98ffd06aece34a8def9ddb2ba574946e053a))

## [2.24.1](https://github.com/launchdarkly/sdk-test-harness/compare/v2.24.0...v2.24.1) (2024-10-15)


### Bug Fixes

* Make value optional for unknown feature. ([#245](https://github.com/launchdarkly/sdk-test-harness/issues/245)) ([e656904](https://github.com/launchdarkly/sdk-test-harness/commit/e656904ebdf4534b1772181cbf2db3f33f1e9126))

## [2.24.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.23.0...v2.24.0) (2024-10-15)


### Features

* Add `client-prereq-events` capability ([#242](https://github.com/launchdarkly/sdk-test-harness/issues/242)) ([3172672](https://github.com/launchdarkly/sdk-test-harness/commit/317267255c61f4ebe5b5fc3e8bb02bdbc00e6cb6))

## [2.23.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.22.0...v2.23.0) (2024-10-08)


### Features

* Test that client-side SDKs send correct version in events. ([#240](https://github.com/launchdarkly/sdk-test-harness/issues/240)) ([0b4df84](https://github.com/launchdarkly/sdk-test-harness/commit/0b4df847992c29a22d6c4bf9a3f3c41f4f2c5276))

## [2.22.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.21.0...v2.22.0) (2024-09-23)


### Features

* Expose headers to allow access to 'date' header. ([#234](https://github.com/launchdarkly/sdk-test-harness/issues/234)) ([64c8b41](https://github.com/launchdarkly/sdk-test-harness/commit/64c8b41a44bca81fa9a668b2c1ae52d12c616940))

## [2.21.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.20.0...v2.21.0) (2024-09-13)


### Features

* Add CORS support. ([#232](https://github.com/launchdarkly/sdk-test-harness/issues/232)) ([29364a8](https://github.com/launchdarkly/sdk-test-harness/commit/29364a828da9deb38b45874895338a6693ab3fe0))

## [2.20.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.19.0...v2.20.0) (2024-09-05)


### Features

* Add tests which evaluate complex JSON variations. ([#230](https://github.com/launchdarkly/sdk-test-harness/issues/230)) ([ec7e2b7](https://github.com/launchdarkly/sdk-test-harness/commit/ec7e2b7fdc5afc4074110b47b62846a9f9ef13b8))

## [2.19.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.18.1...v2.19.0) (2024-08-30)


### Features

* Add filtering-strict capability ([#227](https://github.com/launchdarkly/sdk-test-harness/issues/227)) ([ef81430](https://github.com/launchdarkly/sdk-test-harness/commit/ef81430b9ab13dc084d4770d6b82f24b8d12f63c))

## [2.18.1](https://github.com/launchdarkly/sdk-test-harness/compare/v2.18.0...v2.18.1) (2024-08-02)


### Bug Fixes

* Fix gzip compression tests for mobile and client SDKs ([#225](https://github.com/launchdarkly/sdk-test-harness/issues/225)) ([fb6b73f](https://github.com/launchdarkly/sdk-test-harness/commit/fb6b73fc374c277a04eecd08aa619a1a5ea502a2))

## [2.18.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.17.0...v2.18.0) (2024-07-31)


### Features

* Add support for wrapper name and version tests. ([#223](https://github.com/launchdarkly/sdk-test-harness/issues/223)) ([b6c3878](https://github.com/launchdarkly/sdk-test-harness/commit/b6c38787a2e5ff94a3297b41d9252576bb4688cc))

## [2.17.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.16.1...v2.17.0) (2024-07-24)


### Features

* Add `optional-event-gzip` capability ([#221](https://github.com/launchdarkly/sdk-test-harness/issues/221)) ([2a78109](https://github.com/launchdarkly/sdk-test-harness/commit/2a781096f2f95cc620f24f3a7528225802d9723f))

## [2.16.1](https://github.com/launchdarkly/sdk-test-harness/compare/v2.16.0...v2.16.1) (2024-06-26)


### Bug Fixes

* Make identify tests more lenient. ([#219](https://github.com/launchdarkly/sdk-test-harness/issues/219)) ([f236016](https://github.com/launchdarkly/sdk-test-harness/commit/f23601636ad42f7788a2d01ac0210e7f88207e7a))

## [2.16.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.15.0...v2.16.0) (2024-06-26)


### Features

* Add tests for omit anonymous contexts. ([#217](https://github.com/launchdarkly/sdk-test-harness/issues/217)) ([1b9c6f6](https://github.com/launchdarkly/sdk-test-harness/commit/1b9c6f626487552f373589e97510cd3e46e1de6c))

## [2.15.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.14.0...v2.15.0) (2024-05-30)


### Features

* add custom CA capability ([#215](https://github.com/launchdarkly/sdk-test-harness/issues/215)) ([7e25226](https://github.com/launchdarkly/sdk-test-harness/commit/7e2522657ea585a122e0a55aa7670582e4182655))

## [2.14.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.13.0...v2.14.0) (2024-05-15)


### Features

* Add support for gzipped event payloads ([#213](https://github.com/launchdarkly/sdk-test-harness/issues/213)) ([91de9cb](https://github.com/launchdarkly/sdk-test-harness/commit/91de9cb4410790b6444aaa4e5b3ddce1f3e94da7))

## [2.13.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.12.0...v2.13.0) (2024-05-10)


### Features

* support testing TLS options with two new capabilities ([#208](https://github.com/launchdarkly/sdk-test-harness/issues/208)) ([6a90eb0](https://github.com/launchdarkly/sdk-test-harness/commit/6a90eb0a95f066fcf5d450ad11a45b325e5e306d))

## [2.12.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.11.0...v2.12.0) (2024-04-29)


### Features

* Expand hook tests to include client side SDKs ([#205](https://github.com/launchdarkly/sdk-test-harness/issues/205)) ([00412a0](https://github.com/launchdarkly/sdk-test-harness/commit/00412a0e60cf7b56e106e1f0074ebd54ad57569e))

## [2.11.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.10.0...v2.11.0) (2024-04-24)


### Features

* allow passing Github Token to downloader script ([#206](https://github.com/launchdarkly/sdk-test-harness/issues/206)) ([22b2ba6](https://github.com/launchdarkly/sdk-test-harness/commit/22b2ba604d88d7be77fd6fe215f42f78531dece0))

## [2.10.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.9.0...v2.10.0) (2024-04-03)


### Features

* test hook error handling ([#202](https://github.com/launchdarkly/sdk-test-harness/issues/202)) ([256ae92](https://github.com/launchdarkly/sdk-test-harness/commit/256ae92376cb877627fc99f0ac423e81262f0414))

## [2.9.0](https://github.com/launchdarkly/sdk-test-harness/compare/v2.8.3...v2.9.0) (2024-03-22)


### Features

* Add hooks contract tests. ([#200](https://github.com/launchdarkly/sdk-test-harness/issues/200)) ([53331bb](https://github.com/launchdarkly/sdk-test-harness/commit/53331bb4d437265bf6e4b897ebb6114b0611e5d6))

## [2.8.3](https://github.com/launchdarkly/sdk-test-harness/compare/v2.8.2...v2.8.3) (2024-02-22)


### Bug Fixes

* remove bootstrap-sha from release-please-config.json ([#196](https://github.com/launchdarkly/sdk-test-harness/issues/196)) ([7bc0a38](https://github.com/launchdarkly/sdk-test-harness/commit/7bc0a382446adc1181a7b9ddf6f8a8d3ce9f31ce))

## [2.8.2](https://github.com/launchdarkly/sdk-test-harness/compare/v2.8.1...v2.8.2) (2024-02-21)


### Bug Fixes

* **deps:** upgrade to Go to 1.22, upgrade golanglintci to 1.56 ([4159378](https://github.com/launchdarkly/sdk-test-harness/commit/41593789eaa2c29e8046bda2c82813565938cdb3))

## [2.8.1] - 2024-02-07
### Fixed:
- Closed the gzip writer which flushes the gzip footer. Previously the footer would have been missing.

## [2.8.0] - 2024-01-30
### Added:
- Add test to verify SDK polling behavior with `Accept-Encoding: gzip`.

## [2.7.0] - 2024-01-29
### Added:
- Added optional capability `client-independence` for SDKs that support multiple client instances being used at the same time.

## [2.6.0] - 2024-01-22
### Added:
- Added optional capability for sending inlined contexts in feature events.
- Added optional capability for redacting anonymous contexts in feature events.
- Added support for PHP sending event schema v4 formats.

## [2.5.0] - 2024-01-18
### Added:
- Added the ability to specify the timeout for the status query during startup.

## [2.4.1] - 2024-01-18
### Fixed:
- Fixes issue in custom events test in which server payloads were sent to client SDKs.

## [2.4.0] - 2023-12-29
### Added:
- Added testing and supporting capability for re-using e-tag headers across re-starts.

## [2.3.0] - 2023-12-20
### Added:
- Add test verifying PHP's behavior with summary exclusion.
- Add PHP support for migration tests.
- Add context-comparison capability for testing context equality.

## [2.2.1] - 2023-10-17
### Changed:
- Auto Environment Attributes tests to handle ld_device being absent in certain SDKs.

## [2.2.0] - 2023-10-13
### Added:
- Added new capabilities and tests associated with the upcoming technology migration support use case.

### Fixed:
- Added a missing user type capability guard to existing context conversion tests.

## [2.1.2] - 2023-08-30
### Fixed:
- Relaxing content-type for server events. Java will include a charset. This is not required for application/json (because it is UTF-8 by its own standard), but it isn't explicitly forbidden.

## [2.1.1] - 2023-08-24
### Added:
- Downloader support for windows.

### Fixed:
- Relaxing context type test, now contains application/json
- Updated tags tests to account for fallback when id is invalid

## [2.1] - 2023-08-15
### Added:
- Add polling test with large payload size.
- Add contract tests for auto-populated environment attributes.
- Verify event payloads contain the correct content-type header.
- Add test which matches a user context in a multi-context.
- Add test which validates negating segment match operations.

## [2.0.0] - 2023-04-13
## Changed:
- This release of the SDK Contract Tests marks the beginning of support for the generally available [Contexts](https://docs.launchdarkly.com/guides/flags/intro-contexts) feature.

## [1.14.0] - 2023-04-07
### Added:
- Added a test to ensure targets take precedence over rules in the evaluation algorithm.
- Added support for Roku SDK alternative endpoints.
- Expanded coverage for existing segment tests.

## [1.13.0] - 2023-01-31
### Added:
- Server-side tests for environment filtering feature, under capability "filtering".

## [1.12.1] - 2022-11-28
### Fixed:
- Fixed a bug that caused a nil pointer panic when testing summary events in a non-mobile client-side SDK.

## [1.12.0] - 2022-11-15
### Added:
- Client-side SDK tests for `feature`, `debug`, and `summary` events.

## [1.11.0] - 2022-10-05
### Added:
- Analytics event tests for the PHP SDK.

## [1.10.1] - 2022-10-04
### Fixed:
- The test coverage for valid vs. invalid date and semver values was inadequate. Parameterized evaluation tests now include more test cases and are more clearly organized by name, to distinguish between different kinds of logic errors. This may cause some existing SDKs that are not fully compliant with the evaluation spec to show new test failures.

## [1.10.0] - 2022-10-04
### Added:
- The test harness can now run evaluation tests against the LaunchDarkly PHP SDK, a special case of LaunchDarkly server-side SDKs.

## [1.9.0] - 2022-08-26
### Added:
- New optional server-side test for secure mode hash.

### Fixed:
- Made stream retry tests less timing-sensitive.

## [1.8.1] - 2022-08-23
### Changed:
- Speeded up some client-side tests by using `custom` events instead of `identify` (in cases where the type of event doesn't really matter).

## [1.8.0] - 2022-07-26
### Added:
- Test for allFlagsState method not generating events in server-side SDKs.

## [1.7.2] - 2022-06-22
### Changed:
- Client-side tests now automatically set a default initial user if the test logic did not specifically do so, since client-side SDKs cannot work without an initial user.

## [1.7.1] - 2022-06-15
### Fixed:
- Fixed overly timing-sensitive tests in `streaming/validation`.

## [1.7.0] - 2022-05-04
### Added:
- Client-side SDK tests for streaming updates, polling, and experimentation evaluations.

### Fixed:
- Suppressed misleading panic stacktrace output related to `httphelpers.BrokenConnectionHandler`.
- SDKs are allowed to include an `api_key` scheme identifier in `Authorization` headers.

## [1.6.2] - 2022-04-29
### Fixed:
- Fixed client-side SDK test expectations for "wrong type" errors.

## [1.6.1] - 2022-04-29
### Changed:
- Tests for application tag behavior now include a non-critical test of the 64-character length limit.

### Fixed:
- Expectations about the `Authorization` header now allow the optional `api_key` scheme identifier that some SDKs include.

## [1.6.0] - 2022-04-25
### Added:
- The test harness now supports testing client-side LaunchDarkly SDKs as well as server-side ones. The client-side test suite includes evaluation and event behavior, but is still missing test cases for some areas such as summary events, experimentation evaluations, and streaming updates.

### Fixed:
- Fixed a race condition in the test "`events/requests/new payload ID for each post`".

## [1.5.0] - 2022-04-14
### Added:
- Each release now includes binaries for the `arm64` architecture (these were added manually to the 1.4.0 release, but they will now be added automatically).
- Added a test for disabling events.
- Added opt-in "service endpoints" capability for SDKs that support this mechanism.

### Changed:
- The tool is now built with Go 1.18.

## [1.4.0] - 2022-04-12
### Added:
- Tests for basic HTTP behavior of analytics event posts (request path, headers, etc.).

## [1.3.0] - 2022-03-08
### Added:
- Tests for new SDK application metadata properties, enabled by the "tags" capability.

### Changed:
- Improved test coverage for private attributes in events.

## [1.2.0] - 2022-02-09
### Added:
- Command line options `-record-failures` and `-skip-from`.

## [1.1.6] - 2022-02-08
### Fixed:
- Analytics event tests no longer care about the order in which events appear in a payload; the order isn't of any significance to LaunchDarkly.

## [1.1.5] - 2022-02-04
### Fixed:
- Fixed a bug that could cause the program to crash with a panic when certain tests failed.

## [1.1.4] - 2022-02-03
### Fixed:
- Stacktraces now appear consistently for all failures. Previously they only appeared sometimes in console output (in a somewhat different format) and never appeared in JUnit output.
- Debug logging for a subtest now includes log output from components that were created in a parent test.
- In `evaluate` requests to the test service, `valueType` is always set.
- Duplicate event posts are ignored by default if they have the same `X-LaunchDarkly-Payload-Id` header value.

## [1.1.3] - 2022-02-01
### Fixed:
- Fixed excessive usage of sockets/file handles due to not always using Keep-Alive for HTTP requests.

## [1.1.2] - 2022-01-28
### Fixed:
- Many event-related tests have been rewritten for better separation of concerns, so that if the SDK behaves wrongly in a particular area such as the computation of user properties, the error will be more clearly visible in tests for that area and will not break other tests. Failure messages should now be clearer in general as well, due to changes in how the assertions are done.
- Fixed a bug that prevented the tool from running on Windows.

## [1.1.1] - 2022-01-27
### Fixed:
- The "all flags" tests now include test cases for experimentation behavior. There is a known issue in some of the SDKs where the "all flags" data has incorrect properties in these cases, so if contract test jobs start to fail on the `evaluation/all flags/experimentation` test when using this version, it is likely an actual SDK bug.

## [1.1.0] - 2022-01-27
### Added:
- For SDKs that support Big Segments, there are now tests for the non-database-specific parts of the Big Segments functionality, which are run if the test service includes "big-segments" in its capability list.
- New tests for the standard behavior of `feature` and `debug` events in analytics data.
- New `NonCritical` option allows for tests that can flag SDK inconsistencies without making the test run fail.

### Fixed:
- Fixed some incorrect expectations in `AllFlagsState` tests regarding the `version` property.
- Fixed spurious failures in some SDKs due to overly specific JSON expectations.
- The `downloader/run.sh` script now works correctly if `$PARAMS` contains strings in single quotes.

## [1.0.0] - 2022-01-24
First stable release of `sdk-test-harness`. See readme/docs for a detailed description of the functionality in this release.

Releases after this point will adhere to semantic versioning as follows:

* Patch release: fixing the behavior of existing tests in such a way that any new CI failures would reflect an actual SDK problem.
* Minor version release: adding a new test that either relies on existing test service capabilities, or will not be run unless the test service reports some new capability, in such a way that any new CI failures would reflect an actual SDK problem.
* Major version release: backward-incompatible changes that require test services to be modified before they will pass with this version.

## [1.0.0] - 2022-01-24
First stable release of `sdk-test-harness`. See readme/docs for a detailed description of the functionality in this release.

Releases after this point will adhere to semantic versioning as follows:

* Patch release: fixing the behavior of existing tests in such a way that any new CI failures would reflect an actual SDK problem.
* Minor version release: adding a new test that either relies on existing test service capabilities, or will not be run unless the test service reports some new capability, in such a way that any new CI failures would reflect an actual SDK problem.
* Major version release: backward-incompatible changes that require test services to be modified before they will pass with this version.
