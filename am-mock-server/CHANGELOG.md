# Changelog

## [1.9.0](https://github.com/gravitee-io/gravitee-automation-sdk/compare/am-mock-server/v1.8.0...am-mock-server/v1.9.0) (2026-12-18)


### Features

* **am-mock-server:** listen on 127.0.0.1 by default, add --host (GKO-3530) ([a6003de](https://github.com/gravitee-io/gravitee-automation-sdk/commit/a6003dedc784debdb92086d245b2b8eb9d14e903))

## [1.8.0](https://github.com/gravitee-io/gravitee-automation-sdk/compare/am-mock-server/v1.7.1...am-mock-server/v1.8.0) (2026-11-26)


### Features

* **am-sdk:** generate from AM master 4.15.0 ([265ee38](https://github.com/gravitee-io/gravitee-automation-sdk/commit/265ee382cd55ceaa34dd3b5665349eaa0aa44eac))


### Bug Fixes

* **deps:** bump am-sdk to v2.6.2 ([f0e4c7a](https://github.com/gravitee-io/gravitee-automation-sdk/commit/f0e4c7af764a5ba96a71d8eee22acd3f0ac65060))
* **deps:** bump am-sdk to v2.7.0 ([42a7eb2](https://github.com/gravitee-io/gravitee-automation-sdk/commit/42a7eb23f559d246461f3193be2d791cb2ce889b))
* **deps:** bump common to v1.4.1, apim-sdk to v0.2.2 ([e42fa0e](https://github.com/gravitee-io/gravitee-automation-sdk/commit/e42fa0e6238560b3f11644b0e8673c3873cde849))

## [1.7.1](https://github.com/gravitee-io/gravitee-automation-sdk/compare/am-mock-server/v1.7.0...am-mock-server/v1.7.1) (2026-11-13)


### Bug Fixes

* **deps:** bump am-sdk to v2.6.1 ([ed9241b](https://github.com/gravitee-io/gravitee-automation-sdk/commit/ed9241b586a888779da5872b14d52d98fc52c36e))
* **deps:** bump common to v1.4.0 ([c0512c7](https://github.com/gravitee-io/gravitee-automation-sdk/commit/c0512c79ffd6ae08aeb7fa0d57c16f42cde94925))

## [1.7.0](https://github.com/gravitee-io/gravitee-automation-sdk/compare/am-mock-server/v1.6.0...am-mock-server/v1.7.0) (2026-11-10)


### Features

* **am-mock-server:** inject faults at runtime ([3fa0539](https://github.com/gravitee-io/gravitee-automation-sdk/commit/3fa05397f912dc3edc90aa3271931c2b9a640acb))


### Bug Fixes

* **am-mock-server:** refuse a fault that can never match ([5b9f8f6](https://github.com/gravitee-io/gravitee-automation-sdk/commit/5b9f8f601ad183eaf3c174afbf14fff51ceeb081))

## [1.6.0](https://github.com/gravitee-io/gravitee-automation-sdk/compare/am-mock-server/v1.5.2...am-mock-server/v1.6.0) (2026-11-10)


### Features

* **apim-sdk:** share mergeoverlay, mergespec and the typedef template in common ([2ccef3a](https://github.com/gravitee-io/gravitee-automation-sdk/commit/2ccef3a466e59c977b317d630ae8ae3499082fa0))
* **apim-sdk:** sync APIM OAS with the masked dictionary reads ([e158897](https://github.com/gravitee-io/gravitee-automation-sdk/commit/e158897915757d5d6cac51d51c4ab63694fa7e69))


### Bug Fixes

* **deps:** bump am-sdk to v2.6.0 ([ba84c02](https://github.com/gravitee-io/gravitee-automation-sdk/commit/ba84c028c368781223bf447b3b06a23f2f9285c7))
* **deps:** bump common to v1.3.0 ([623ed04](https://github.com/gravitee-io/gravitee-automation-sdk/commit/623ed0430585da3385631888ecc39e48a9f3fc0b))

## [1.5.2](https://github.com/gravitee-io/gravitee-automation-sdk/compare/am-mock-server/v1.5.1...am-mock-server/v1.5.2) (2026-11-09)


### Bug Fixes

* **deps:** bump am-sdk to v2.5.1 ([65684a7](https://github.com/gravitee-io/gravitee-automation-sdk/commit/65684a7ee410fdcae84dc7b74605118dfd9c9bad))

## [1.5.1](https://github.com/gravitee-io/gravitee-automation-sdk/compare/am-mock-server/v1.5.0...am-mock-server/v1.5.1) (2026-11-05)


### Bug Fixes

* **am-mock-server:** validate requests against the spec before dry-run ([fd7e4fa](https://github.com/gravitee-io/gravitee-automation-sdk/commit/fd7e4faaba0029b2621f0a27db3484bb433ae02d))

## [1.5.0](https://github.com/gravitee-io/gravitee-automation-sdk/compare/am-mock-server/v1.4.1...am-mock-server/v1.5.0) (2026-11-03)


### Features

* **am-mock-server:** serve application client secrets ([ffa450e](https://github.com/gravitee-io/gravitee-automation-sdk/commit/ffa450e1700660877331df00aec04f06a600cf31))


### Bug Fixes

* **deps:** bump am-sdk to v2.5.0 ([59c0ac9](https://github.com/gravitee-io/gravitee-automation-sdk/commit/59c0ac925b7f777c241682b448632ca2c2f83821))

## [1.4.1](https://github.com/gravitee-io/gravitee-automation-sdk/compare/am-mock-server/v1.4.0...am-mock-server/v1.4.1) (2026-11-02)


### Bug Fixes

* **am-mock-server:** echo the whole dry-run payload ([8bec8ef](https://github.com/gravitee-io/gravitee-automation-sdk/commit/8bec8efa10221dd0a6f3ad4b5991825ce6182f16))
* **am-sdk:** fill OpenAPI defaults inside list items in WithDefaults ([a62a130](https://github.com/gravitee-io/gravitee-automation-sdk/commit/a62a13031870a8c3a40bd35eeb776d8c12617c50))
* **deps:** bump am-sdk to v2.4.1 ([277f0bc](https://github.com/gravitee-io/gravitee-automation-sdk/commit/277f0bc9805eaed37d04282899948456b7cc9245))

## [1.4.0](https://github.com/gravitee-io/gravitee-automation-sdk/compare/am-mock-server/v1.3.3...am-mock-server/v1.4.0) (2026-10-30)


### Features

* **am-mock-server:** serve domain-scoped applications ([1060511](https://github.com/gravitee-io/gravitee-automation-sdk/commit/10605117d12bdcf85a8ad705ac38342a11e3ee10))
* **am-sdk:** generate Application client and models ([b8ef312](https://github.com/gravitee-io/gravitee-automation-sdk/commit/b8ef3125f1e999e747ee57fd25b0146b28910533))


### Bug Fixes

* **deps:** bump am-sdk to v2.4.0 ([5ac2371](https://github.com/gravitee-io/gravitee-automation-sdk/commit/5ac23710297916ac389f79e4dd5c84ae9e7d011c))
* prefix new enums, leave computed PKCE flags unset, reject AM 400 cases in the mock ([8ae74d5](https://github.com/gravitee-io/gravitee-automation-sdk/commit/8ae74d52e2ca36673e9d745942d4f82159e68fe9))

## [1.3.3](https://github.com/gravitee-io/gravitee-automation-sdk/compare/am-mock-server/v1.3.2...am-mock-server/v1.3.3) (2026-10-08)


### Bug Fixes

* 'set' drift tag and no drift tags in server gen ([e054134](https://github.com/gravitee-io/gravitee-automation-sdk/commit/e054134fd8ecb1c4da995e046a75734a3d3ee7d7))
* **deps:** bump am-sdk to v2.3.2 ([a6ea623](https://github.com/gravitee-io/gravitee-automation-sdk/commit/a6ea623a3e834d4f940f966d5a628edd32e79590))

## [1.3.2](https://github.com/gravitee-io/gravitee-automation-sdk/compare/am-mock-server/v1.3.1...am-mock-server/v1.3.2) (2026-10-05)


### Bug Fixes

* add ':masked' to unstructed drift tag + OAS regen ([52ec51b](https://github.com/gravitee-io/gravitee-automation-sdk/commit/52ec51ba279bfb2b31395502661c8e8130ffe3b5))
* **deps:** bump am-sdk to v2.3.1 ([8439ae7](https://github.com/gravitee-io/gravitee-automation-sdk/commit/8439ae75c17a33c2cab665fbffb8ffb9415ebc8b))

## [1.3.1](https://github.com/gravitee-io/gravitee-automation-sdk/compare/am-mock-server/v1.3.0...am-mock-server/v1.3.1) (2026-09-29)


### Bug Fixes

* **am-mock-server:** name release archives am-mock-server ([d1208eb](https://github.com/gravitee-io/gravitee-automation-sdk/commit/d1208eb7c0d5b729971c97e71f93b6daae87e783))

## [1.3.0](https://github.com/gravitee-io/gravitee-automation-sdk/compare/am-mock-server/v1.2.1...am-mock-server/v1.3.0) (2026-09-29)


### Features

* move modules to github.com/gravitee-io/gravitee-automation-sdk ([c542010](https://github.com/gravitee-io/gravitee-automation-sdk/commit/c5420109ea40bbae76b948c9d8fce9f01033604f))

## [1.2.1](https://github.com/gravitee-io/gravitee-automation-sdk/compare/am-mock-server/v1.2.0...am-mock-server/v1.2.1) (2026-09-29)


### Bug Fixes

* **deps:** bump am-sdk to v2.2.1 ([3dbde5e](https://github.com/gravitee-io/gravitee-automation-sdk/commit/3dbde5e3a320fa8ec5a629f9c4092e4f23bab354))
* sync oas (docs only) ([b38b5e3](https://github.com/gravitee-io/gravitee-automation-sdk/commit/b38b5e387a15e6613dd2df6b5f8fcb9a4b89b2d7))

## [1.2.0](https://github.com/gravitee-io-labs/gravitee-automation-tools/compare/am-mock-server/v1.1.3...am-mock-server/v1.2.0) (2026-09-28)


### Features

* **am-sdk:** type plugin configurations as unstructured objects ([ddb1d11](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/ddb1d11bc37dd349353c295a7897580d3986e39f))


### Bug Fixes

* **deps:** bump am-sdk to v2.1.0 ([a7680dc](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/a7680dcae1e6175441a337e68e2848a6cce66fd4))
* **deps:** bump am-sdk to v2.2.0 ([3393c88](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/3393c88e73e350efe1c2a60b1ab7bd3a40d1c9b9))
* **deps:** bump common to v1.1.0 ([f60bd10](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/f60bd100c7570bad6e9d64889612f5c77afab4b3))

## [1.1.3](https://github.com/gravitee-io-labs/gravitee-automation-tools/compare/am-mock-server/v1.1.2...am-mock-server/v1.1.3) (2026-09-24)


### Bug Fixes

* return the request payload when not rejecting ([77c3af3](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/77c3af30485cbab96a85253dea54dd8d8c480cb0))

## [1.1.2](https://github.com/gravitee-io-labs/gravitee-automation-tools/compare/am-mock-server/v1.1.1...am-mock-server/v1.1.2) (2026-09-24)


### Bug Fixes

* **am-mock-server:** dryRun PUT returns 200 with empty body when not rejecting ([f1c3360](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/f1c3360e6ac407b9f33ebe2c8d261a191bc34445))
* **deps:** bump am-sdk to v2.0.2 ([c069da6](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/c069da6a6c139acc6caeab51dede1e4928b9e4df))
* regen following OAS changes ([81fd8a3](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/81fd8a32eaec6bcaa4c2a36119f55b5ddfe189e0))

## [1.1.1](https://github.com/gravitee-io-labs/gravitee-automation-tools/compare/am-mock-server/v1.1.0...am-mock-server/v1.1.1) (2026-09-24)


### Bug Fixes

* defaultAllowedAlgorithms wrong tag ([16d198d](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/16d198df9525d9f4e1fe954e8e245c810d55878e))
* **deps:** bump am-sdk to v2.0.1 ([b5aca6d](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/b5aca6d5cbc26ac864e78ae4bb9f379811385ed8))
* regen following OAS changes ([07b0cf4](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/07b0cf4e5a7d9ab7e89a7b95e8dd3b3f0f75fe09))

## [1.1.0](https://github.com/gravitee-io-labs/gravitee-automation-tools/compare/am-mock-server/v1.0.2...am-mock-server/v1.1.0) (2026-09-24)


### Features

* **am-mock-server:** fill OpenAPI defaults and server-managed fields on upsert ([117e036](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/117e036402af235d3217a27482653694b29e62c8))
* **am-mock-server:** reject requests that do not match the OpenAPI spec ([8ef82bd](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/8ef82bd8c5e108611a71a00a66befe2415814b52))


### Bug Fixes

* add IdJagSettings and KeyRetrievalSettings ([ffc00fa](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/ffc00fa6241e38ab637bbc58768f4fcf9083a344))

## [1.0.2](https://github.com/gravitee-io-labs/gravitee-automation-tools/compare/am-mock-server/v1.0.1...am-mock-server/v1.0.2) (2026-09-22)


### Bug Fixes

* **deps:** bump am-sdk to v1.0.2 ([56df1cc](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/56df1cc85f0a7becefa01ccc3d003ac856805a62))
* **deps:** bump am-sdk to v1.0.1 ([155f2ff](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/155f2ff035ed4ded263a76d445fea55705dffa6f))

## [1.0.1](https://github.com/gravitee-io-labs/gravitee-automation-tools/compare/am-mock-server/v1.0.0...am-mock-server/v1.0.1) (2026-09-21)


### Bug Fixes

* sync OAS (dryrun) ([0a4230a](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/0a4230a67108630b84d1dd02be8369c33433cf98))

## 1.0.0 (2026-09-11)


### Features

* add auth middleware and registry ([34f0fc5](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/34f0fc5c1cfadee92dadf8b40ad62f8dee641d79))
* add Data Plane SDK client and mock after OAS sync ([6e11349](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/6e11349ed5e9e6b8a2cd47602772ee54d774c4db))
* add multi-tenant support to mock server ([ac3a37a](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/ac3a37ad534c3e90febca8b1853788502ad0284d))
* add README, Apache 2.0 license, and multi-tenancy test ([efd41cf](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/efd41cf3b35b6b0b3ec6b3cd4e9363a5290d0235))
* add sample mock-server auth YAML with AM permissions ([32fe845](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/32fe84583031f047a393b27e32434b70bd3ca0c7))
* extract AM mock server module and shared store ([ff4b252](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/ff4b2520f9cd3e8ab995b9cc280a762311a79772))
* reject mock PUT dry-run behind --dry-run-reject ([daa5bb6](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/daa5bb6fa16f2cd6f519ee13a188f621291e3c3e))
* scope mock nested resources to their domain ([7d043f7](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/7d043f7757762c9d397444a714cd895ced00023e))


### Bug Fixes

* address code review findings ([2c9a7af](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/2c9a7afed1dbdaafd27316fcf3170adb561b3a18))
* composite Child identity, store TOCTOU, domain parent check ([39bc99f](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/39bc99f61fe11794a5952285ba329c5b73f18909))
* **deps:** bump am-sdk to v1.0.0 ([754fe72](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/754fe72f9d41692b01f81520bc3d4748c0857752))
* **deps:** bump common to v1.0.0 ([f61d720](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/f61d7202a701362d379a110759c73a0173a4adbf))
* **deps:** bump am to v1.0.1 ([4119269](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/41192691a549ca6de5a2fb0b7630ff152e60cb76))
* **deps:** bump am and common to v1.0.0 ([bf4a596](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/bf4a596ce3350b51d03394bfe8b45761d2b49b52))
* linting ([4db14d1](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/4db14d1252c92a2ddacfb52c1894cb8bf8636dc9))
* make in-memory store safe for concurrent use ([4dd38cf](https://github.com/gravitee-io-labs/gravitee-automation-tools/commit/4dd38cff5c503e27fae4a30b563b995f1ff9ae28))

## Changelog
