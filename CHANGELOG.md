# Changelog

## [2.12.0](https://github.com/Finch-API/finch-api-go/compare/v2.11.0...v2.12.0) (2026-12-29)


### Features

* **benefits:** allow a flat percent company match [DDR-1463] ([1f49286](https://github.com/Finch-API/finch-api-go/commit/1f49286531ce98f9c287fd34d079470fea1bb08c))
* **introspect:** return provider_version for adp wfn connections - DDR-1456 ([747e5da](https://github.com/Finch-API/finch-api-go/commit/747e5dab4f03d05d6135cb18f765ec75b64d8320))


### Documentation

* **spec:** describe assisted future-dated unenrolls as worked on their date - DDR-1460 ([b187b15](https://github.com/Finch-API/finch-api-go/commit/b187b150cae1398aef42b71d21408cbe88e0054a))


### Refactors

* **introspect:** type provider_version as an enum - DDR-1456 ([71f74e9](https://github.com/Finch-API/finch-api-go/commit/71f74e9496db9af0730718b97e94c6a15e62a479))

## [2.11.0](https://github.com/Finch-API/finch-api-go/compare/v2.10.0...v2.11.0) (2026-12-17)


### Features

* **benefits:** don't reuse an unenroll task when the stop date changes - DDR-1360 ([0552782](https://github.com/Finch-API/finch-api-go/commit/05527821adf6789f813d3fd42f400baaad379987))

## [2.10.0](https://github.com/Finch-API/finch-api-go/compare/v2.9.2...v2.10.0) (2026-12-11)


### Features

* **benefit-plan-admin:** accept coverage date, individual and plan filters on the list endpoints [DDR-1177] ([55a5bfe](https://github.com/Finch-API/finch-api-go/commit/55a5bfe52864b794a582af7879f73badc01a9bd6))
* **benefits:** report pending employer approval on Paycom deduction jobs ([d30842f](https://github.com/Finch-API/finch-api-go/commit/d30842f228ab54089ac873ea7ad118cbf5ac9fc4))
* **benefits:** return 422 when no payroll codes are mapped on benefits read [DDR-1016] ([7772434](https://github.com/Finch-API/finch-api-go/commit/77724341c07b34ee74591b75b706868ebe01946f))
* **manual_task:** expose sla_deadline on GET /jobs/manual/{job_id} [DDR-705] ([4d4fc8f](https://github.com/Finch-API/finch-api-go/commit/4d4fc8f44a839e1ec1d578138e111f6b9ef920bd))


### Bug Fixes

* **connect:** only auto-pick auth methods enabled for the application - DDR-1232 ([1d3d465](https://github.com/Finch-API/finch-api-go/commit/1d3d46534dee0d914bb368b47736d102be712557))
* **connect:** treat allow_multi_account_connections as always true ([d43b7d2](https://github.com/Finch-API/finch-api-go/commit/d43b7d262da5724b3862c097144761866178203a))


### Chores

* **codeowners:** DEVOPS-390 Transfer SDK ownership to Data Delivery ([#3](https://github.com/Finch-API/finch-api-go/issues/3)) ([10c269c](https://github.com/Finch-API/finch-api-go/commit/10c269c3b2707842bc1a099a9cf162c667a3397e))
* **codeowners:** DEVOPS-390 Transfer SDK ownership to Data Delivery ([#429](https://github.com/Finch-API/finch-api-go/issues/429)) ([0fa1512](https://github.com/Finch-API/finch-api-go/commit/0fa15124c5d8d1c75f6cffe25109a025659808ea))
* **codeowners:** transfer ownership to data delivery ([0fa1512](https://github.com/Finch-API/finch-api-go/commit/0fa15124c5d8d1c75f6cffe25109a025659808ea))
* **codeowners:** transfer ownership to data delivery ([10c269c](https://github.com/Finch-API/finch-api-go/commit/10c269c3b2707842bc1a099a9cf162c667a3397e))


### Documentation

* **ben-admin:** publish dependent coverage start_date, end_date and status [DDR-1297] ([f98a715](https://github.com/Finch-API/finch-api-go/commit/f98a7151bcc2b1243ea00d9aed6fc5896b6e9eba))
* pending employer approval on the manual job ([6248b0a](https://github.com/Finch-API/finch-api-go/commit/6248b0a7994aad1e7d17dfce6acf51ac8864641a))
* **spec:** document entity_ids on job-status, forward and sandbox endpoints [DDR-1244] ([2d9e07f](https://github.com/Finch-API/finch-api-go/commit/2d9e07fcda05e6e3753bf9b5d3a7efb683bf2995))

## [2.9.2](https://github.com/Finch-API/finch-api-go/compare/v2.9.1...v2.9.2) (2026-10-30)


### Documentation

* **spec:** fix OpenAPI lint errors flagged by Unum's Spectral review [DDR-984] ([9009620](https://github.com/Finch-API/finch-api-go/commit/90096203e89bcbd8e307c254ede06120ec147d80))

## [2.9.1](https://github.com/Finch-API/finch-api-go/compare/v2.9.0...v2.9.1) (2026-10-22)


### Documentation

* **spec:** clarify redirect_uri requirement on connect and token endpoints [DDR-1050] ([ce0023d](https://github.com/Finch-API/finch-api-go/commit/ce0023da078540e4231e4269e4ebf05ef84ba59e))
* **spec:** document missing entity_ids error for multi-entity connections [DDR-1051] ([9d84028](https://github.com/Finch-API/finch-api-go/commit/9d84028ddcc3c32f801e1fa89eccfbb56815694f))

## [2.9.0](https://github.com/Finch-API/finch-api-go/compare/v2.8.3...v2.9.0) (2026-10-13)


### Features

* **employment:** expose benefit_eligibility_class on the API surface [INT-4092] ([149af17](https://github.com/Finch-API/finch-api-go/commit/149af1763c2488ac254f796ad9aaccc959b92b3c))

## [2.8.3](https://github.com/Finch-API/finch-api-go/compare/v2.8.2...v2.8.3) (2026-10-01)


### Documentation

* **spec:** document phone number format on individual phone_numbers ([1a79d0c](https://github.com/Finch-API/finch-api-go/commit/1a79d0cce5db1d305dfa463a86632ec81aeacef0))

## [2.8.2](https://github.com/Finch-API/finch-api-go/compare/v2.8.1...v2.8.2) (2026-09-15)


### Bug Fixes

* **sdk:** restore basic authentication for providers ([385398f](https://github.com/Finch-API/finch-api-go/commit/385398fb3ca4522070906ac28c0d532ed88ad426))

## [2.8.1](https://github.com/Finch-API/finch-api-go/compare/v2.8.0...v2.8.1) (2026-08-21)


### Bug Fixes

* **stainless:** prevent codegen release deadlock - PLAT-3989 ([09f7c8b](https://github.com/Finch-API/finch-api-go/commit/09f7c8be09dac2b469d119230e008e25c80a597f))

## [2.8.0](https://github.com/Finch-API/finch-api-go/compare/v2.7.0...v2.8.0) (2026-08-20)


### Features

* accept fidelity and transamerica recordkeepers ([5ced2d9](https://github.com/Finch-API/finch-api-go/commit/5ced2d9914a46f0c9bc3e8c6b56111cab447582d))
* accept recordkeeping param and 16 ledger entry types ([677e0f6](https://github.com/Finch-API/finch-api-go/commit/677e0f69ac7f7e82e27313723de0b7bfc2048a4c))
* add stlc promote and back-sync workflows ([83a0e61](https://github.com/Finch-API/finch-api-go/commit/83a0e6156490ff074b051fae0be5d3008285a99b))
* **stainless:** migrate SDK generation from Stainless SaaS to self-hosted stlc - PLAT-3989 ([bd21a4b](https://github.com/Finch-API/finch-api-go/commit/bd21a4b12db2b944d0981365455fbd801cc31ae9))


### Bug Fixes

* restore /v2 module path in README ([de4a290](https://github.com/Finch-API/finch-api-go/commit/de4a290f8a208f6dfb75655b9786dfc70c3a4785))


### Chores

* drop stlc workflows pending re-seal as custom code ([b296490](https://github.com/Finch-API/finch-api-go/commit/b296490b9a798cde8195be859069bd9ac1a1022a))

## 2.7.0 (2026-08-07)

Full Changelog: [v2.6.0...v2.7.0](https://github.com/Finch-API/finch-api-go/compare/v2.6.0...v2.7.0)

### Features

* **api:** api update ([916c1f6](https://github.com/Finch-API/finch-api-go/commit/916c1f6ca919de7d4b435c8e7f35199dcea2dcab))

## 2.6.0 (2026-08-07)

Full Changelog: [v2.5.1...v2.6.0](https://github.com/Finch-API/finch-api-go/compare/v2.5.1...v2.6.0)

### Features

* **api:** api update ([4dea9c1](https://github.com/Finch-API/finch-api-go/commit/4dea9c1171a9d9e3a3354d1bfefc8f8437a730ca))

## 2.5.1 (2026-08-05)

Full Changelog: [v2.5.0...v2.5.1](https://github.com/Finch-API/finch-api-go/compare/v2.5.0...v2.5.1)

## 2.5.0 (2026-07-29)

Full Changelog: [v2.4.0...v2.5.0](https://github.com/Finch-API/finch-api-go/compare/v2.4.0...v2.5.0)

### Features

* **api:** api update ([d62410d](https://github.com/Finch-API/finch-api-go/commit/d62410d201053d3b18352a8d1966d763b44b4675))

## 2.4.0 (2026-07-17)

Full Changelog: [v2.3.0...v2.4.0](https://github.com/Finch-API/finch-api-go/compare/v2.3.0...v2.4.0)

### Features

* **api:** api update ([0ef5acc](https://github.com/Finch-API/finch-api-go/commit/0ef5accc3a86aba3dc20c1e8c6c3391a92f4ef05))
* **stlc:** configurable CI runner and private-production-repo support in workflow templates ([a5ed506](https://github.com/Finch-API/finch-api-go/commit/a5ed506114c319ad01a90cc3ea3702c57e957e67))

## 2.3.0 (2026-07-15)

Full Changelog: [v2.2.0...v2.3.0](https://github.com/Finch-API/finch-api-go/compare/v2.2.0...v2.3.0)

### Features

* **api:** api update ([045f63c](https://github.com/Finch-API/finch-api-go/commit/045f63c9bc0ba9b3dab9fa12f024774a46486211))

## 2.2.0 (2026-07-13)

Full Changelog: [v2.1.0...v2.2.0](https://github.com/Finch-API/finch-api-go/compare/v2.1.0...v2.2.0)

### Features

* **api:** api update ([5f4de74](https://github.com/Finch-API/finch-api-go/commit/5f4de746b8e82dcc5e84f7c54cfef7772e0f8c1e))

## 2.1.0 (2026-07-01)

Full Changelog: [v2.0.0...v2.1.0](https://github.com/Finch-API/finch-api-go/compare/v2.0.0...v2.1.0)

### Features

* **api:** api update ([3f5279e](https://github.com/Finch-API/finch-api-go/commit/3f5279ed0caa59845aca5cf689430f05241c4c6c))

## 2.0.0 (2026-06-22)

Full Changelog: [v1.38.0...v2.0.0](https://github.com/Finch-API/finch-api-go/compare/v1.38.0...v2.0.0)

### Bug Fixes

* **payroll:** pay_statement_item is now a direct subresource of hris instead of company ([c563bff](https://github.com/Finch-API/finch-api-go/commit/c563bff01e615514b40745e2d888591d1dbe0035))

## 1.38.0 (2026-06-22)

Full Changelog: [v1.37.0...v1.38.0](https://github.com/Finch-API/finch-api-go/compare/v1.37.0...v1.38.0)

### Features

* **api:** manual updates ([3e2a8b0](https://github.com/Finch-API/finch-api-go/commit/3e2a8b06273904d622812915dce70b7338009360))

## 1.37.0 (2026-06-09)

Full Changelog: [v1.36.0...v1.37.0](https://github.com/Finch-API/finch-api-go/compare/v1.36.0...v1.37.0)

### Features

* **api:** api update ([e90c969](https://github.com/Finch-API/finch-api-go/commit/e90c9690f5a3966b6e6ea060ad01edff85fac1d7))

## 1.36.0 (2026-05-15)

Full Changelog: [v1.35.0...v1.36.0](https://github.com/Finch-API/finch-api-go/compare/v1.35.0...v1.36.0)

### Features

* **api:** add enroll many ([3a2cdfa](https://github.com/Finch-API/finch-api-go/commit/3a2cdfa1acd3082c96b6ccfefea742dfaab7361e))

## 1.35.0 (2026-05-13)

Full Changelog: [v1.34.1...v1.35.0](https://github.com/Finch-API/finch-api-go/compare/v1.34.1...v1.35.0)

### Features

* **api:** add per endpoint security ([4f6a61c](https://github.com/Finch-API/finch-api-go/commit/4f6a61cb9e3290136a7c3d8564ebb4ce0b493c55))
* **api:** add register benefits method ([be108cc](https://github.com/Finch-API/finch-api-go/commit/be108cc33180f7e0b54b104de0cdf2e59a9dcb31))
* **api:** api update ([9e53333](https://github.com/Finch-API/finch-api-go/commit/9e53333d990dda00cfb819b3ac069a2254f68ea5))
* **api:** api update ([4263048](https://github.com/Finch-API/finch-api-go/commit/4263048f6d00c65b4b52b942fe3dd8b80a46f371))
* **api:** api update ([b0aa765](https://github.com/Finch-API/finch-api-go/commit/b0aa76565c99ff56b69a5acd326f96782f25602b))
* **api:** api update ([bf87e6f](https://github.com/Finch-API/finch-api-go/commit/bf87e6fb3eecb38486fcc1f43f192437d8302ef2))
* **api:** api update ([498a799](https://github.com/Finch-API/finch-api-go/commit/498a799c62561b2b03e7140a6b5545e1d8744232))
* **api:** api update ([9dc8e01](https://github.com/Finch-API/finch-api-go/commit/9dc8e015f0f6f97ba58817fba474bbaf27f3581e))
* **api:** api update ([d869d30](https://github.com/Finch-API/finch-api-go/commit/d869d30065f591dea7781b6dc3124306e26e88fe))
* **api:** api update ([0e69b17](https://github.com/Finch-API/finch-api-go/commit/0e69b1715d0da0aaba88240f51dc8950bb893015))
* **api:** api update ([6708aac](https://github.com/Finch-API/finch-api-go/commit/6708aacc01982e5141ac1ca52412987994f3aecd))
* **api:** api update ([e4f5130](https://github.com/Finch-API/finch-api-go/commit/e4f5130e25eb506c09204f69d6085e9b243cfd76))
* **api:** api update ([f5c5bbc](https://github.com/Finch-API/finch-api-go/commit/f5c5bbcf3cf0d07df31e2330159de37d36e946f2))
* **api:** api update ([6385a1f](https://github.com/Finch-API/finch-api-go/commit/6385a1ff8de901c11dd7452adc89f44542144247))
* **api:** api update ([60a3e0c](https://github.com/Finch-API/finch-api-go/commit/60a3e0c4abdcac96bb7ca1a5ce64f99367fb5a12))
* **api:** api update ([66108ba](https://github.com/Finch-API/finch-api-go/commit/66108ba1d8a47acf7663432e1d9b5744800575e6))
* **api:** change auth to npm to oidc ([e5c1a0d](https://github.com/Finch-API/finch-api-go/commit/e5c1a0d20beaccb40e034af4ac54c282cc1ef103))
* **api:** manual updates ([a7620d2](https://github.com/Finch-API/finch-api-go/commit/a7620d229ae967e7c06e853eeccf8a56881195d3))
* **api:** manual updates ([1ed52cf](https://github.com/Finch-API/finch-api-go/commit/1ed52cffc078b436f3899b736e5deb7e8cb5f703))
* **api:** update automated code reviewer selection ([03c7271](https://github.com/Finch-API/finch-api-go/commit/03c7271b89082892da533f8e9fb102ce18de39da))
* **go:** add default http client with timeout ([cf3dcb3](https://github.com/Finch-API/finch-api-go/commit/cf3dcb3d1ddf6c1136e53dd57a93f7facd23a58f))
* **internal:** support comma format in multipart form encoding ([59dc2b9](https://github.com/Finch-API/finch-api-go/commit/59dc2b9dce285eb80a691ca90e9ac97229034ff6))
* support setting headers via env ([1e3953b](https://github.com/Finch-API/finch-api-go/commit/1e3953bccd8b1cbc8f77d404779a392aba709ed9))


### Bug Fixes

* **aliases:** resolve broken types for alias methods with pagination ([5eb0ac9](https://github.com/Finch-API/finch-api-go/commit/5eb0ac9e24a960fdd768f749babe93b523a4ca1f))
* allow canceling a request while it is waiting to retry ([e6db22d](https://github.com/Finch-API/finch-api-go/commit/e6db22de47e89efee09be198a42e7c02200e364b))
* **api:** remove invalid transform config ([d5b60bf](https://github.com/Finch-API/finch-api-go/commit/d5b60bfaa7cbf1aa7c55fbe24f58ebe0474754fe))
* **client:** send correct authentication methods ([1e5ccd8](https://github.com/Finch-API/finch-api-go/commit/1e5ccd8416ee5a97e58656d59c2cf9c3980cf446))
* **docs:** add missing pointer prefix to api.md return types ([5aba5fa](https://github.com/Finch-API/finch-api-go/commit/5aba5fa426a29a3084302bc382a7d15af2eb8bea))
* **docs:** fix mcp installation instructions for remote servers ([ad830d2](https://github.com/Finch-API/finch-api-go/commit/ad830d20499fffdd11c6b197f921177b4abd65f3))
* **go:** avoid panic when http.DefaultTransport is wrapped ([7fa82db](https://github.com/Finch-API/finch-api-go/commit/7fa82dbdfe66f9394927ab9b86c612df1c171e17))
* **java:** Resolve name collisions ([0844ac5](https://github.com/Finch-API/finch-api-go/commit/0844ac58ae69b2d0c1274bac8cf7c1ee0eb8e349))
* **mcp:** correct code tool API endpoint ([78d27b1](https://github.com/Finch-API/finch-api-go/commit/78d27b1c7b5a74781897a42d948994a923957e28))
* prevent duplicate ? in query params ([e8c398d](https://github.com/Finch-API/finch-api-go/commit/e8c398dcf6b5418f188cf388fdbb16d39b71e97e))
* rename param to avoid collision ([a23c9b2](https://github.com/Finch-API/finch-api-go/commit/a23c9b2b69248225624750994cc66775535fe3f9))
* **tests:** skip broken date validation test ([2a9c325](https://github.com/Finch-API/finch-api-go/commit/2a9c325c2352c3b2cd113b412c621cf611cecd3a))
* **types:** generate shared enum types that are not referenced by other schemas ([8f1aae5](https://github.com/Finch-API/finch-api-go/commit/8f1aae5f99d7632660d3eeb0f25d86e0416212b1))


### Chores

* avoid embedding reflect.Type for dead code elimination ([e97e7d8](https://github.com/Finch-API/finch-api-go/commit/e97e7d864ba1f7532a1a6d3cf78cf17b11c383a6))
* **ci:** skip lint on metadata-only changes ([9da39dd](https://github.com/Finch-API/finch-api-go/commit/9da39ddbd53e1a4ab93d8dfb1977294882210ad0))
* **ci:** skip uploading artifacts on stainless-internal branches ([4365581](https://github.com/Finch-API/finch-api-go/commit/43655817dc1d53427fe0eb41ee6bef24f6ea8340))
* **ci:** support opting out of skipping builds on metadata-only commits ([5734b45](https://github.com/Finch-API/finch-api-go/commit/5734b45a802b756182f81689f6eac0fa19f72ea0))
* elide duplicate aliases ([fe9cc50](https://github.com/Finch-API/finch-api-go/commit/fe9cc50323a51a6caafe44cebf2628f3dd788c4a))
* **internal:** codegen related update ([28a26e6](https://github.com/Finch-API/finch-api-go/commit/28a26e60952b98adc9b0236e808671c562f892ac))
* **internal:** codegen related update ([513bd70](https://github.com/Finch-API/finch-api-go/commit/513bd70b2b8fa7d55c23e6ee3d80f025a47e96e9))
* **internal:** codegen related update ([97407f5](https://github.com/Finch-API/finch-api-go/commit/97407f552709b01565f5f627a182ac3bebbb2ed4))
* **internal:** codegen related update ([2e87c84](https://github.com/Finch-API/finch-api-go/commit/2e87c84e8db41801091a7d05df535abe45831140))
* **internal:** codegen related update ([da796cf](https://github.com/Finch-API/finch-api-go/commit/da796cf9a6f4f8bb56d92c6a13707a1eb3c8e762))
* **internal:** minor cleanup ([30717c9](https://github.com/Finch-API/finch-api-go/commit/30717c9086ae53b1cfeb4212f3197f1f2a22ee25))
* **internal:** more robust bootstrap script ([4567209](https://github.com/Finch-API/finch-api-go/commit/45672092de0a9c9277bc500e3f9a184ac3349926))
* **internal:** move custom custom `json` tags to `api` ([1969766](https://github.com/Finch-API/finch-api-go/commit/1969766dcd2efdebf079bd7500b39805036c7bb1))
* **internal:** tweak CI branches ([49d5d5f](https://github.com/Finch-API/finch-api-go/commit/49d5d5f7c566775bc52728b6e63f3ae5af8a5b99))
* **internal:** update `actions/checkout` version ([842d28f](https://github.com/Finch-API/finch-api-go/commit/842d28fa959584aef8f23bb9e7984295faf61980))
* **internal:** update gitignore ([ff360d9](https://github.com/Finch-API/finch-api-go/commit/ff360d9cc7a273133dc43807eb5eb0b7b380fc8c))
* **internal:** use explicit returns ([50598bc](https://github.com/Finch-API/finch-api-go/commit/50598bc2920ffe7720f4610df198b161e7f3d07d))
* **internal:** use explicit returns in more places ([d3df8e0](https://github.com/Finch-API/finch-api-go/commit/d3df8e00450d15b7ce72981a833409246f5c69fb))
* redact api-key headers in debug logs ([b14a3e2](https://github.com/Finch-API/finch-api-go/commit/b14a3e2098028267d2d0c0c40ac42f3a9497a709))
* remove unnecessary error check for url parsing ([1edfaa7](https://github.com/Finch-API/finch-api-go/commit/1edfaa775dfacad3af6bec607e7f8cbee34beb14))
* **tests:** bump steady to v0.19.4 ([6612aa2](https://github.com/Finch-API/finch-api-go/commit/6612aa2d1245057a8e457df53056e084aaad3f22))
* **tests:** bump steady to v0.19.5 ([7f24bb0](https://github.com/Finch-API/finch-api-go/commit/7f24bb0ff1a37cbedf05981b10d860f2f3034a15))
* **tests:** bump steady to v0.19.6 ([ccb5268](https://github.com/Finch-API/finch-api-go/commit/ccb5268248f77e85c2873cb3c5df85cf91d69098))
* **tests:** bump steady to v0.19.7 ([e14f2c7](https://github.com/Finch-API/finch-api-go/commit/e14f2c77eba0497a647d4716541e60a28707d000))
* **tests:** bump steady to v0.20.1 ([ac6482c](https://github.com/Finch-API/finch-api-go/commit/ac6482cfa68f67125bb869a3175bbbd96f2b980a))
* **tests:** bump steady to v0.20.2 ([b74a347](https://github.com/Finch-API/finch-api-go/commit/b74a347b3c26a85eb5e1e1735484af1f66f37ade))
* **tests:** bump steady to v0.22.1 ([d53b177](https://github.com/Finch-API/finch-api-go/commit/d53b1771929eaba7226b50fe268445f1043b57f0))
* update mock server docs ([55defed](https://github.com/Finch-API/finch-api-go/commit/55defede58d60e846a93fdc7623e2dea863a1e9e))


### Documentation

* prominently feature MCP server setup in root SDK readmes ([8d0c7b6](https://github.com/Finch-API/finch-api-go/commit/8d0c7b66a2c2dc08f0d93b299416c76e7fc4dd90))


### Refactors

* **tests:** switch from prism to steady ([484a07b](https://github.com/Finch-API/finch-api-go/commit/484a07bb959e9640ec3205ced8eed62f58c4a25f))

## 1.34.1 (2025-10-31)

Full Changelog: [v1.34.0...v1.34.1](https://github.com/Finch-API/finch-api-go/compare/v1.34.0...v1.34.1)

### Chores

* **ownership:** move from data to platform team ([#389](https://github.com/Finch-API/finch-api-go/issues/389)) ([49df6d9](https://github.com/Finch-API/finch-api-go/commit/49df6d94014a042f091932f76ed61ca376390ff2))

## 1.34.0 (2025-10-20)

Full Changelog: [v1.33.2...v1.34.0](https://github.com/Finch-API/finch-api-go/compare/v1.33.2...v1.34.0)

### Features

* **api:** api update ([43c3891](https://github.com/Finch-API/finch-api-go/commit/43c389178d6be88d9d1cd2638e189f953370b7f1))
* **api:** api update ([a53a029](https://github.com/Finch-API/finch-api-go/commit/a53a029fbd2e821f08685aefef91c2c0d9f3d3e1))
* **api:** api update ([2c9e789](https://github.com/Finch-API/finch-api-go/commit/2c9e789c3162de1809abbd57e6f03fa16a76b727))
* **api:** api update ([60bf088](https://github.com/Finch-API/finch-api-go/commit/60bf088b6afa8630760dd2007e66a8c43ea5de40))
* **api:** api update ([53c45a8](https://github.com/Finch-API/finch-api-go/commit/53c45a836aa01abd9737665ecfd9ddd1c5cb679f))
* **api:** api update ([354e4c3](https://github.com/Finch-API/finch-api-go/commit/354e4c3722b7210890548d2d9103e06332ba6f53))
* **api:** api update ([1aa153d](https://github.com/Finch-API/finch-api-go/commit/1aa153d00917d893699176acdfe9d3b3acacea20))
* **api:** make client id, client secret optional again ([5bfaa44](https://github.com/Finch-API/finch-api-go/commit/5bfaa44c9e604b4d44d33233b26771112ec2c69c))


### Bug Fixes

* bugfix for setting JSON keys with special characters ([4b6d358](https://github.com/Finch-API/finch-api-go/commit/4b6d3589dd0d3634b220cb81838b3e7c8c75cba8))
* use slices.Concat instead of sometimes modifying r.Options ([e8b5902](https://github.com/Finch-API/finch-api-go/commit/e8b59026ca96f113dd42f37190011353ab2a7d97))


### Chores

* bump minimum go version to 1.22 ([db25736](https://github.com/Finch-API/finch-api-go/commit/db257362e7b469706ef3ad5a56c489c8e20836b8))
* do not install brew dependencies in ./scripts/bootstrap by default ([f6b2004](https://github.com/Finch-API/finch-api-go/commit/f6b2004593e177bb7e180b2a42c9830ad50222d3))
* update more docs for 1.22 ([b3492e0](https://github.com/Finch-API/finch-api-go/commit/b3492e03c084c87546647b2e060a8e9fbaadfca6))

## 1.33.2 (2025-09-03)

Full Changelog: [v1.33.1...v1.33.2](https://github.com/Finch-API/finch-api-go/compare/v1.33.1...v1.33.2)

### Bug Fixes

* remove null from release please manifest ([2d036e4](https://github.com/Finch-API/finch-api-go/commit/2d036e4dd619327becd76bfa5d3707564dfa77a6))
* use release please annotations on more places ([d2af54b](https://github.com/Finch-API/finch-api-go/commit/d2af54b8963b85be3332e31b77d831cdd0aa05f4))

## 1.33.1 (2025-08-28)

Full Changelog: [v1.33.0...v1.33.1](https://github.com/Finch-API/finch-api-go/compare/v1.33.0...v1.33.1)

### Bug Fixes

* close body before retrying ([c45453d](https://github.com/Finch-API/finch-api-go/commit/c45453d9952b614d045be0d7eeb8dfb82f7274d2))

## 1.33.0 (2025-08-21)

Full Changelog: [v1.32.0...v1.33.0](https://github.com/Finch-API/finch-api-go/compare/v1.32.0...v1.33.0)

### Features

* **api:** api update ([9756b63](https://github.com/Finch-API/finch-api-go/commit/9756b63d8b5b30d6c2be6d99b86e0ea4cac32612))

## 1.32.0 (2025-08-20)

Full Changelog: [v1.31.0...v1.32.0](https://github.com/Finch-API/finch-api-go/compare/v1.31.0...v1.32.0)

### Features

* **api:** api update ([f28a506](https://github.com/Finch-API/finch-api-go/commit/f28a50629a9e5130dcf12b4ec33531fa1c03f77e))

## 1.31.0 (2025-08-12)

Full Changelog: [v1.30.0...v1.31.0](https://github.com/Finch-API/finch-api-go/compare/v1.30.0...v1.31.0)

### Features

* **api:** api update ([5597377](https://github.com/Finch-API/finch-api-go/commit/5597377ed9fbc83c77c1af7cb89b3e021df2d7eb))
* **api:** api update ([b5aabec](https://github.com/Finch-API/finch-api-go/commit/b5aabec8314eafa37ce8c59c4af5f7e727bea94f))


### Chores

* **internal:** update comment in script ([4bd9789](https://github.com/Finch-API/finch-api-go/commit/4bd9789cd3129a07e99d7fb7d4f8301f7cb2c2ba))
* update @stainless-api/prism-cli to v5.15.0 ([d2fc659](https://github.com/Finch-API/finch-api-go/commit/d2fc659cf7b8a772470ecb9edd20c5ad97fd9c78))

## 1.30.0 (2025-08-06)

Full Changelog: [v1.29.0...v1.30.0](https://github.com/Finch-API/finch-api-go/compare/v1.29.0...v1.30.0)

### Features

* **client:** support optional json html escaping ([841331b](https://github.com/Finch-API/finch-api-go/commit/841331bfb0a6368e32613ae4505e40080a20dd23))

## 1.29.0 (2025-07-24)

Full Changelog: [v1.28.3...v1.29.0](https://github.com/Finch-API/finch-api-go/compare/v1.28.3...v1.29.0)

### Features

* **api:** api update ([857ce2b](https://github.com/Finch-API/finch-api-go/commit/857ce2b8a33452612ded1db6a0af87be93e057de))
* **api:** api update ([80f0142](https://github.com/Finch-API/finch-api-go/commit/80f01428ce3e2c3f4c911bb4404725cde4c3443d))


### Bug Fixes

* **client:** process custom base url ahead of time ([aa2ed4d](https://github.com/Finch-API/finch-api-go/commit/aa2ed4dfd307d3cdf3f379e3fcf2ae764926ad0b))


### Chores

* **internal:** codegen related update ([7f41fc2](https://github.com/Finch-API/finch-api-go/commit/7f41fc2cc6f4f892506a767dd8a53e82264b24b6))

## 1.28.3 (2025-07-11)

Full Changelog: [v1.28.2...v1.28.3](https://github.com/Finch-API/finch-api-go/compare/v1.28.2...v1.28.3)

### Chores

* lint tests in subpackages ([ca578e8](https://github.com/Finch-API/finch-api-go/commit/ca578e898dcbecfee5999dede7310b0773624adf))

## 1.28.2 (2025-07-08)

Full Changelog: [v1.28.1...v1.28.2](https://github.com/Finch-API/finch-api-go/compare/v1.28.1...v1.28.2)

### Chores

* **internal:** fix lint script for tests ([d633c64](https://github.com/Finch-API/finch-api-go/commit/d633c64a81ad2030acd62601724fdbb52bed1cc5))
* lint tests ([e12c38d](https://github.com/Finch-API/finch-api-go/commit/e12c38d4fd4de5128b845f7c3f15939361655103))

## 1.28.1 (2025-06-27)

Full Changelog: [v1.28.0...v1.28.1](https://github.com/Finch-API/finch-api-go/compare/v1.28.0...v1.28.1)

### Bug Fixes

* don't try to deserialize as json when ResponseBodyInto is []byte ([459ebb5](https://github.com/Finch-API/finch-api-go/commit/459ebb51520a63834064f9eac79ca0b2e5216589))
* **pagination:** check if page data is empty in GetNextPage ([2076f10](https://github.com/Finch-API/finch-api-go/commit/2076f1075cfd73b8344c5b3b081bc016451a5d6f))


### Chores

* **ci:** only run for pushes and fork pull requests ([3436983](https://github.com/Finch-API/finch-api-go/commit/34369833d009f65ca912c2d245e678aa4a044382))

## 1.28.0 (2025-06-17)

Full Changelog: [v1.27.0...v1.28.0](https://github.com/Finch-API/finch-api-go/compare/v1.27.0...v1.28.0)

### Features

* **api:** api update ([bf34f3c](https://github.com/Finch-API/finch-api-go/commit/bf34f3c2560fedc906d253a3df0fb22573e54c8d))
* **api:** api update ([0936e43](https://github.com/Finch-API/finch-api-go/commit/0936e430bdc11abe028f1224ca32e6e4c8be6ded))
* **api:** api update ([250ce50](https://github.com/Finch-API/finch-api-go/commit/250ce50c4a46bd2105c45bf87dd6e8c8611ebafb))
* **api:** api update ([e7112b7](https://github.com/Finch-API/finch-api-go/commit/e7112b7ccdbd4e029b51cd157a082f0b6c6e8d1c))
* **client:** add debug log helper ([c2a4807](https://github.com/Finch-API/finch-api-go/commit/c2a4807bcee29b2c3c6f71a10d4224bfbecebb50))


### Bug Fixes

* **client:** fix PayStatementResponse body ([4f5e97a](https://github.com/Finch-API/finch-api-go/commit/4f5e97a6386dc9708c584c29ffbde7239dc45145))
* **client:** manual fix ([e450617](https://github.com/Finch-API/finch-api-go/commit/e450617055bf12bef53de59894838b1b254fad91))


### Chores

* **ci:** enable for pull requests ([0cfa820](https://github.com/Finch-API/finch-api-go/commit/0cfa8200c757a64cd41336463319ca530e412a97))
* **docs:** grammar improvements ([59a29f7](https://github.com/Finch-API/finch-api-go/commit/59a29f776f02dcd577e099cef497a68107289d87))
* improve devcontainer setup ([783782b](https://github.com/Finch-API/finch-api-go/commit/783782b884055de61c09a1991edc74b15e79d7a8))
* make go mod tidy continue on error ([eb899f7](https://github.com/Finch-API/finch-api-go/commit/eb899f7f539e5aa8aed822fe23d97beb0537b221))
* **tests:** skip endpoints with basic auth ([b784dbf](https://github.com/Finch-API/finch-api-go/commit/b784dbf6f6286183e16fa2a84ee74732665be5da))

## 1.27.0 (2025-05-16)

Full Changelog: [v1.26.0...v1.27.0](https://github.com/Finch-API/finch-api-go/compare/v1.26.0...v1.27.0)

### Features

* **api:** api update ([f077cfb](https://github.com/Finch-API/finch-api-go/commit/f077cfb87436087ad80129b00ee584917bb5e9d0))

## 1.26.0 (2025-05-16)

Full Changelog: [v1.25.0...v1.26.0](https://github.com/Finch-API/finch-api-go/compare/v1.25.0...v1.26.0)

### Features

* **api:** api update ([1b0e871](https://github.com/Finch-API/finch-api-go/commit/1b0e871c438f53233997eb3cd479d6b52e1e34d2))

## 1.25.0 (2025-05-16)

Full Changelog: [v1.24.0...v1.25.0](https://github.com/Finch-API/finch-api-go/compare/v1.24.0...v1.25.0)

### Features

* **api:** api update ([f6f3540](https://github.com/Finch-API/finch-api-go/commit/f6f35408e14c207b67828e09be51069812daff4f))
* **api:** api update ([de44168](https://github.com/Finch-API/finch-api-go/commit/de4416803674a4d3bf182537a280cbf958a35b79))
* **api:** api update ([cbc383e](https://github.com/Finch-API/finch-api-go/commit/cbc383eef341b6f0d528b78459cb657d4409d0bf))
* **client:** add support for endpoint-specific base URLs in python ([81ec03a](https://github.com/Finch-API/finch-api-go/commit/81ec03a698aac398b43f8bae29164cd769215cb6))

## 1.24.0 (2025-05-06)

Full Changelog: [v1.23.0...v1.24.0](https://github.com/Finch-API/finch-api-go/compare/v1.23.0...v1.24.0)

### Features

* **api:** api update ([e419833](https://github.com/Finch-API/finch-api-go/commit/e419833c0c7e800bf56f054d175383089ade9d2e))
* **api:** api update ([7681758](https://github.com/Finch-API/finch-api-go/commit/7681758f544dba38444047c823a229c5550b2723))
* **api:** api update ([bd727bc](https://github.com/Finch-API/finch-api-go/commit/bd727bc5d41651fa3a1bf0e852d90d09ebbbb4f2))
* **api:** api update ([80d4aac](https://github.com/Finch-API/finch-api-go/commit/80d4aac589c1db7c49d80d0ba86e580df9a7074e))
* **api:** api update ([7730e66](https://github.com/Finch-API/finch-api-go/commit/7730e66702a91b895ed9a9b8f5792127e50641ec))
* **api:** api update ([6509c0d](https://github.com/Finch-API/finch-api-go/commit/6509c0dfa332009b8596133ac536115adb77aeaa))
* **api:** api update ([a401cbc](https://github.com/Finch-API/finch-api-go/commit/a401cbc3e9e46c005842581e1bd13c84813107d3))
* **api:** api update ([79dc6cf](https://github.com/Finch-API/finch-api-go/commit/79dc6cfa32a97c018a1f321fe554605edd8b401e))
* **api:** api update ([8d0c40f](https://github.com/Finch-API/finch-api-go/commit/8d0c40f7a79f0159d256a7a88877947f373c29b6))
* **api:** api update ([e2511a3](https://github.com/Finch-API/finch-api-go/commit/e2511a3c522852db41ba549d1de8f0cb0528f601))
* **api:** api update ([a7ef72c](https://github.com/Finch-API/finch-api-go/commit/a7ef72cbd4c3ae8b3aefb49555041f4052d919f3))
* **api:** api update ([1b08c3b](https://github.com/Finch-API/finch-api-go/commit/1b08c3b5dc087f606789024766f7bd51746663c8))
* **api:** api update ([c88599a](https://github.com/Finch-API/finch-api-go/commit/c88599aacc4a4876bc56c5b2042a5a4f7fc315b0))
* **api:** api update ([ed9f5d6](https://github.com/Finch-API/finch-api-go/commit/ed9f5d69c727bbfcb285aee844be5149910fc9a4))
* **api:** api update ([3d42c35](https://github.com/Finch-API/finch-api-go/commit/3d42c3595a4364b3b562dac1a483e23feffbe548))
* **api:** api update ([dcbd4f8](https://github.com/Finch-API/finch-api-go/commit/dcbd4f82f99a8b7bdaf4ed5e2584e4c1786d6e5d))
* **api:** api update ([615e7fe](https://github.com/Finch-API/finch-api-go/commit/615e7fea2ed49e5b61bafa4007d8bf31453fddf5))


### Bug Fixes

* **client:** clean up reader resources ([d23d82f](https://github.com/Finch-API/finch-api-go/commit/d23d82fe0838695a9ed183c43ebe073e4ad12487))
* **client:** correctly update body in WithJSONSet ([001db3d](https://github.com/Finch-API/finch-api-go/commit/001db3d87dd13e810d3855074400df2e74b6e919))
* handle empty bodies in WithJSONSet ([e73e76e](https://github.com/Finch-API/finch-api-go/commit/e73e76ea1195d8914095701912c9d515254afee4))
* **pagination:** handle errors when applying options ([f56bd8f](https://github.com/Finch-API/finch-api-go/commit/f56bd8f390ce53f835fee02c7c04cbe42918f575))

## 1.23.0 (2025-04-23)

Full Changelog: [v1.22.0...v1.23.0](https://github.com/Finch-API/finch-api-go/compare/v1.22.0...v1.23.0)

### Features

* **api:** api update ([a0ca3df](https://github.com/Finch-API/finch-api-go/commit/a0ca3df6746da4af2cd5c23e2e342600e5f7bd86))


### Chores

* **ci:** only use depot for staging repos ([9c65e0e](https://github.com/Finch-API/finch-api-go/commit/9c65e0ee65692b5b1717343e6658bba94a49a40f))
* **ci:** run on more branches and use depot runners ([57b2f6d](https://github.com/Finch-API/finch-api-go/commit/57b2f6de946e1496ae1b9d0f5614ba49ac9ee5ea))

## 1.22.0 (2025-04-22)

Full Changelog: [v1.21.0...v1.22.0](https://github.com/Finch-API/finch-api-go/compare/v1.21.0...v1.22.0)

### Features

* **api:** api update ([87a175f](https://github.com/Finch-API/finch-api-go/commit/87a175f6f7973e87524e64b393db0193dba99e06))


### Chores

* **ci:** add timeout thresholds for CI jobs ([b293cf4](https://github.com/Finch-API/finch-api-go/commit/b293cf4af7c33b541cb5bf61928ddc310726bcdb))

## 1.21.0 (2025-04-21)

Full Changelog: [v1.20.0...v1.21.0](https://github.com/Finch-API/finch-api-go/compare/v1.20.0...v1.21.0)

### Features

* **api:** add new endpoints for pay statement items ([#363](https://github.com/Finch-API/finch-api-go/issues/363)) ([5b7d3e6](https://github.com/Finch-API/finch-api-go/commit/5b7d3e6ef358e45e096d875e9875d93bfa82f988))
* **api:** api update ([b37f375](https://github.com/Finch-API/finch-api-go/commit/b37f375ce35cf6f2a3633244109a08cee8118790))
* **api:** api update ([eb464d7](https://github.com/Finch-API/finch-api-go/commit/eb464d79caa53281118c8f0e0719f4a6c1e10d2c))
* **api:** api update ([#357](https://github.com/Finch-API/finch-api-go/issues/357)) ([d4b26b6](https://github.com/Finch-API/finch-api-go/commit/d4b26b6f484c6e73969c4a6eafaa66e736cc17c2))
* **api:** api update ([#359](https://github.com/Finch-API/finch-api-go/issues/359)) ([3a292c7](https://github.com/Finch-API/finch-api-go/commit/3a292c78c909ea0d88a81395ff2a15dee193a756))
* **api:** api update ([#360](https://github.com/Finch-API/finch-api-go/issues/360)) ([24b0aac](https://github.com/Finch-API/finch-api-go/commit/24b0aac97dc9b19b8a3e1daf257995d614bf6439))
* **api:** api update ([#361](https://github.com/Finch-API/finch-api-go/issues/361)) ([058dc18](https://github.com/Finch-API/finch-api-go/commit/058dc18b995a826d0eccac2711a8c20de6a67c31))
* **api:** api update ([#368](https://github.com/Finch-API/finch-api-go/issues/368)) ([bc41062](https://github.com/Finch-API/finch-api-go/commit/bc4106210aca1e866e4d9bef1193b5a65b676bd7))
* **api:** benefits mutation API endpoints (create benefit, update benefit, enroll individual, unenroll individual) now properly return async response types ([#370](https://github.com/Finch-API/finch-api-go/issues/370)) ([a86783c](https://github.com/Finch-API/finch-api-go/commit/a86783cf9a30f8205455332c87d36e206b27a997))
* **api:** manual updates ([#364](https://github.com/Finch-API/finch-api-go/issues/364)) ([d71a2e0](https://github.com/Finch-API/finch-api-go/commit/d71a2e06812d2b0bc5e700ce033629e4855ca8fa))
* **client:** add support for reading base URL from environment variable ([c85444e](https://github.com/Finch-API/finch-api-go/commit/c85444ee318175f9fb9cd9f9c1091050b490ba36))
* **client:** support custom http clients ([#366](https://github.com/Finch-API/finch-api-go/issues/366)) ([87364f6](https://github.com/Finch-API/finch-api-go/commit/87364f623dd1aa6e8282c808d3eafcb00d32da9a))


### Bug Fixes

* **client:** return error on bad custom url instead of panic ([#362](https://github.com/Finch-API/finch-api-go/issues/362)) ([2f22ab0](https://github.com/Finch-API/finch-api-go/commit/2f22ab078c06a30cbef65b8aa34481837e336636))
* **internal:** fix linting issues due to RequestOptions ([7769979](https://github.com/Finch-API/finch-api-go/commit/7769979f5624d97b4392d11faf5301151890a753))


### Chores

* **docs:** document pre-request options ([6327608](https://github.com/Finch-API/finch-api-go/commit/632760829a009a1a3ab30f01ef953ea11576f696))
* fix typo ([2c8df30](https://github.com/Finch-API/finch-api-go/commit/2c8df3053c7682408e1bf6c796fc6c4cab80c1b9))
* **internal:** codegen related update ([#365](https://github.com/Finch-API/finch-api-go/issues/365)) ([a926b87](https://github.com/Finch-API/finch-api-go/commit/a926b8775cd5f3c89a5a0bb993fdc550f5948920))
* **internal:** expand CI branch coverage ([#369](https://github.com/Finch-API/finch-api-go/issues/369)) ([05dbbb1](https://github.com/Finch-API/finch-api-go/commit/05dbbb16233c0810561a96461f87d0048430fe9a))
* **internal:** reduce CI branch coverage ([15401bb](https://github.com/Finch-API/finch-api-go/commit/15401bbd75087957a44fc851e021055c2735ec7c))
* **tests:** improve enum examples ([#367](https://github.com/Finch-API/finch-api-go/issues/367)) ([817dc5b](https://github.com/Finch-API/finch-api-go/commit/817dc5b0491b98221e5f35f9e1c327b39a790c0b))


### Documentation

* update documentation links to be more uniform ([1212f5a](https://github.com/Finch-API/finch-api-go/commit/1212f5a22382ab8ae63378ca0794444844b2676b))

## 1.20.0 (2025-03-27)

Full Changelog: [v1.19.0...v1.20.0](https://github.com/Finch-API/finch-api-go/compare/v1.19.0...v1.20.0)

### Features

* add SKIP_BREW env var to ./scripts/bootstrap ([#343](https://github.com/Finch-API/finch-api-go/issues/343)) ([04cd640](https://github.com/Finch-API/finch-api-go/commit/04cd6404cc482cc0003b78aaf2ec8faa43595cc8))
* **api:** api update ([#352](https://github.com/Finch-API/finch-api-go/issues/352)) ([db84c4b](https://github.com/Finch-API/finch-api-go/commit/db84c4b95318ed7ab754dd230dacd9e68d341ee1))
* **api:** manual updates ([#340](https://github.com/Finch-API/finch-api-go/issues/340)) ([7267e32](https://github.com/Finch-API/finch-api-go/commit/7267e327442f32ee0c99ff57613b114a2bff792c))
* **api:** support offset-style pagination ([#347](https://github.com/Finch-API/finch-api-go/issues/347)) ([78faf00](https://github.com/Finch-API/finch-api-go/commit/78faf00b8746fd487bb3e8c6607f551f54e6f717))
* **client:** accept RFC6838 JSON content types ([#344](https://github.com/Finch-API/finch-api-go/issues/344)) ([1fa201f](https://github.com/Finch-API/finch-api-go/commit/1fa201fdad687013c65c31cc8e1a7f23090d81b0))
* **client:** allow custom baseurls without trailing slash ([#342](https://github.com/Finch-API/finch-api-go/issues/342)) ([67be2da](https://github.com/Finch-API/finch-api-go/commit/67be2dae98b82854afae5d0e264a1f9e31c55e36))
* **client:** improve default client options support ([#349](https://github.com/Finch-API/finch-api-go/issues/349)) ([fcbe0f2](https://github.com/Finch-API/finch-api-go/commit/fcbe0f285fe45079405fb9f7018a414359c00cb2))


### Bug Fixes

* **test:** return early after test failure ([#354](https://github.com/Finch-API/finch-api-go/issues/354)) ([b47e701](https://github.com/Finch-API/finch-api-go/commit/b47e701e5a0a4b63197ec4026d00c65befe15714))


### Chores

* add request options to client tests ([#353](https://github.com/Finch-API/finch-api-go/issues/353)) ([b68ac0c](https://github.com/Finch-API/finch-api-go/commit/b68ac0ca7a104eb4e2f24b92375ae618ae0eaff1))
* **docs:** improve security documentation ([#351](https://github.com/Finch-API/finch-api-go/issues/351)) ([70a5f84](https://github.com/Finch-API/finch-api-go/commit/70a5f84ad8b4c7d7d6229ee85a59f9bb4b7bc104))
* fix typos ([#355](https://github.com/Finch-API/finch-api-go/issues/355)) ([95b8cd9](https://github.com/Finch-API/finch-api-go/commit/95b8cd900a3367fe9d3b781f1a2f6741668b9b58))
* **internal:** codegen related update ([#346](https://github.com/Finch-API/finch-api-go/issues/346)) ([28146b0](https://github.com/Finch-API/finch-api-go/commit/28146b0223983f27889a6b97c6d309c0f2b61742))
* **internal:** codegen related update ([#348](https://github.com/Finch-API/finch-api-go/issues/348)) ([dc28e34](https://github.com/Finch-API/finch-api-go/commit/dc28e343a51555a6aa84e7b9cd5a395a061d8ddf))
* **internal:** remove extra empty newlines ([#350](https://github.com/Finch-API/finch-api-go/issues/350)) ([cf6a090](https://github.com/Finch-API/finch-api-go/commit/cf6a0904c9b793db6609291921ed8b2f0754d0af))


### Documentation

* update URLs from stainlessapi.com to stainless.com ([#338](https://github.com/Finch-API/finch-api-go/issues/338)) ([b9a4f11](https://github.com/Finch-API/finch-api-go/commit/b9a4f1128165291a28a5b952e53d86053dfdd3ad))


### Refactors

* tidy up dependencies ([#345](https://github.com/Finch-API/finch-api-go/issues/345)) ([fe8821c](https://github.com/Finch-API/finch-api-go/commit/fe8821ce8f471774755feec593443ed5deaf920e))

## 1.19.0 (2025-02-27)

Full Changelog: [v1.18.0...v1.19.0](https://github.com/Finch-API/finch-api-go/compare/v1.18.0...v1.19.0)

### Features

* **api:** api update ([#335](https://github.com/Finch-API/finch-api-go/issues/335)) ([1550913](https://github.com/Finch-API/finch-api-go/commit/15509133f809ff177f45213410ab15d731ff7d79))

## 1.18.0 (2025-02-26)

Full Changelog: [v1.17.5...v1.18.0](https://github.com/Finch-API/finch-api-go/compare/v1.17.5...v1.18.0)

### Features

* **api:** api update ([#333](https://github.com/Finch-API/finch-api-go/issues/333)) ([b5ed404](https://github.com/Finch-API/finch-api-go/commit/b5ed404693fe09552c317fb06ccce7483d5ec400))


### Bug Fixes

* **client:** mark some request bodies as optional ([#330](https://github.com/Finch-API/finch-api-go/issues/330)) ([3d0d76c](https://github.com/Finch-API/finch-api-go/commit/3d0d76ccb5444cf96cc9476382c8e0b17d7606a9))


### Chores

* **internal:** codegen related update ([#329](https://github.com/Finch-API/finch-api-go/issues/329)) ([63ba153](https://github.com/Finch-API/finch-api-go/commit/63ba1539520512dcdc9e3af61926c13dc2bf45c2))
* **internal:** fix devcontainers setup ([#331](https://github.com/Finch-API/finch-api-go/issues/331)) ([ebb0732](https://github.com/Finch-API/finch-api-go/commit/ebb0732fcaaefaba4325714ea73c01853c66616c))


### Documentation

* document raw responses ([#310](https://github.com/Finch-API/finch-api-go/issues/310)) ([955bb17](https://github.com/Finch-API/finch-api-go/commit/955bb178507ac4fbf0be9153d40dbf530252b532))

## 1.17.5 (2025-02-11)

Full Changelog: [v1.17.4...v1.17.5](https://github.com/Finch-API/finch-api-go/compare/v1.17.4...v1.17.5)

### Chores

* **internal:** codegen related update ([#326](https://github.com/Finch-API/finch-api-go/issues/326)) ([b7dc491](https://github.com/Finch-API/finch-api-go/commit/b7dc491214d2858fc0a6c2aa0d2f4046f4381b5f))


### Documentation

* document raw responses ([#310](https://github.com/Finch-API/finch-api-go/issues/310)) ([e0190d2](https://github.com/Finch-API/finch-api-go/commit/e0190d2fa1f2a556253573e7c7a8367b48afd55f))

## 1.17.4 (2025-02-11)

Full Changelog: [v1.17.3...v1.17.4](https://github.com/Finch-API/finch-api-go/compare/v1.17.3...v1.17.4)

### Documentation

* document raw responses ([#310](https://github.com/Finch-API/finch-api-go/issues/310)) ([aae260a](https://github.com/Finch-API/finch-api-go/commit/aae260a36dd51e1cc93c27bdff50336cc4529a28))

## 1.17.3 (2025-02-11)

Full Changelog: [v1.17.2...v1.17.3](https://github.com/Finch-API/finch-api-go/compare/v1.17.2...v1.17.3)

### Documentation

* document raw responses ([#310](https://github.com/Finch-API/finch-api-go/issues/310)) ([dbfc7f8](https://github.com/Finch-API/finch-api-go/commit/dbfc7f8e44f968bd0d39e0fce3937f3f57e0e640))

## 1.17.2 (2025-02-10)

Full Changelog: [v1.17.1...v1.17.2](https://github.com/Finch-API/finch-api-go/compare/v1.17.1...v1.17.2)

### Bug Fixes

* do not call path.Base on ContentType ([#319](https://github.com/Finch-API/finch-api-go/issues/319)) ([b028ca5](https://github.com/Finch-API/finch-api-go/commit/b028ca56b9b1338646c23784a43d690e23a49782))


### Documentation

* document raw responses ([#310](https://github.com/Finch-API/finch-api-go/issues/310)) ([d420250](https://github.com/Finch-API/finch-api-go/commit/d4202503259f773dcebdf872471de2f44efbd7d1))

## 1.17.1 (2025-02-08)

Full Changelog: [v1.17.0...v1.17.1](https://github.com/Finch-API/finch-api-go/compare/v1.17.0...v1.17.1)

### Documentation

* document raw responses ([#310](https://github.com/Finch-API/finch-api-go/issues/310)) ([322f3d1](https://github.com/Finch-API/finch-api-go/commit/322f3d13a1bcb1f43ab50e6022d1439666aa77ae))

## 1.17.0 (2025-02-07)

Full Changelog: [v1.16.0...v1.17.0](https://github.com/Finch-API/finch-api-go/compare/v1.16.0...v1.17.0)

### Features

* **api:** api update ([#308](https://github.com/Finch-API/finch-api-go/issues/308)) ([57b0e79](https://github.com/Finch-API/finch-api-go/commit/57b0e79b82ea588dfa112d8ad301fdcf20b32c6e))
* **api:** api update ([#309](https://github.com/Finch-API/finch-api-go/issues/309)) ([9e5d217](https://github.com/Finch-API/finch-api-go/commit/9e5d21750cb1445d6e51c4982060d85b345c6a77))
* **client:** send `X-Stainless-Timeout` header ([#312](https://github.com/Finch-API/finch-api-go/issues/312)) ([cefec90](https://github.com/Finch-API/finch-api-go/commit/cefec90b7e09b2754fa335b2361af47aadfef315))


### Bug Fixes

* fix early cancel when RequestTimeout is provided for streaming requests ([#314](https://github.com/Finch-API/finch-api-go/issues/314)) ([27721b0](https://github.com/Finch-API/finch-api-go/commit/27721b04a9f4ebeff2685913c44ab706c2ae21a6))
* fix unicode encoding for json ([#306](https://github.com/Finch-API/finch-api-go/issues/306)) ([cbe2d18](https://github.com/Finch-API/finch-api-go/commit/cbe2d18d455249502b48a2041a7dcc243c0a1639))


### Chores

* add UnionUnmarshaler for responses that are interfaces ([#313](https://github.com/Finch-API/finch-api-go/issues/313)) ([a564abe](https://github.com/Finch-API/finch-api-go/commit/a564abedfe6fd7a643e4c222d9e72ff55bd97141))


### Documentation

* document raw responses ([#310](https://github.com/Finch-API/finch-api-go/issues/310)) ([cafcc0f](https://github.com/Finch-API/finch-api-go/commit/cafcc0f154e29d63315805c76f5a712ce36e479e))

## 1.16.0 (2025-01-29)

Full Changelog: [v1.15.0...v1.16.0](https://github.com/Finch-API/finch-api-go/compare/v1.15.0...v1.16.0)

### Features

* **api:** api update ([#302](https://github.com/Finch-API/finch-api-go/issues/302)) ([55ad3bf](https://github.com/Finch-API/finch-api-go/commit/55ad3bfe6ee03ab1ea6f0824ca5b6b7ab477b8b1))


### Chores

* refactor client tests ([#304](https://github.com/Finch-API/finch-api-go/issues/304)) ([46e3156](https://github.com/Finch-API/finch-api-go/commit/46e31561a435ee058cc2e61d3ad8355de3a6be46))

## 1.15.0 (2025-01-21)

Full Changelog: [v1.14.0...v1.15.0](https://github.com/Finch-API/finch-api-go/compare/v1.14.0...v1.15.0)

### Features

* support deprecated markers ([#300](https://github.com/Finch-API/finch-api-go/issues/300)) ([806ce25](https://github.com/Finch-API/finch-api-go/commit/806ce258f64e70e98f24ae465cf7d6356953167e))


### Bug Fixes

* fix apijson.Port for embedded structs ([#297](https://github.com/Finch-API/finch-api-go/issues/297)) ([1bfa198](https://github.com/Finch-API/finch-api-go/commit/1bfa198f18ad9e712ff25f358d118db48983efab))
* fix apijson.Port for embedded structs ([#299](https://github.com/Finch-API/finch-api-go/issues/299)) ([3b7efb3](https://github.com/Finch-API/finch-api-go/commit/3b7efb331c46db452a7fc880b471860a07f21355))

## 1.14.0 (2025-01-09)

Full Changelog: [v1.13.1...v1.14.0](https://github.com/Finch-API/finch-api-go/compare/v1.13.1...v1.14.0)

### Features

* **api:** api update ([#294](https://github.com/Finch-API/finch-api-go/issues/294)) ([364c25a](https://github.com/Finch-API/finch-api-go/commit/364c25a49f5189aa4ab8c50dd4dc7bffc8d9670a))

## 1.13.1 (2025-01-08)

Full Changelog: [v1.13.0...v1.13.1](https://github.com/Finch-API/finch-api-go/compare/v1.13.0...v1.13.1)

### Chores

* **internal:** codegen related update ([#291](https://github.com/Finch-API/finch-api-go/issues/291)) ([cbd041b](https://github.com/Finch-API/finch-api-go/commit/cbd041b478238c681ee4f2fedb3a545f0c77d4f1))

## 1.13.0 (2025-01-07)

Full Changelog: [v1.12.1...v1.13.0](https://github.com/Finch-API/finch-api-go/compare/v1.12.1...v1.13.0)

### Features

* **api:** manual updates ([#287](https://github.com/Finch-API/finch-api-go/issues/287)) ([81fa01d](https://github.com/Finch-API/finch-api-go/commit/81fa01d835f8976ef8ca9a884c0d1ac55d463472))

## 1.12.1 (2025-01-01)

Full Changelog: [v1.12.0...v1.12.1](https://github.com/Finch-API/finch-api-go/compare/v1.12.0...v1.12.1)

### Chores

* **internal:** codegen related update ([#284](https://github.com/Finch-API/finch-api-go/issues/284)) ([ac5dbb1](https://github.com/Finch-API/finch-api-go/commit/ac5dbb1730043d4098912e50e52c0f30b0b17477))

## 1.12.0 (2024-12-19)

Full Changelog: [v1.11.0...v1.12.0](https://github.com/Finch-API/finch-api-go/compare/v1.11.0...v1.12.0)

### Features

* **api:** api update ([#278](https://github.com/Finch-API/finch-api-go/issues/278)) ([cb8ab13](https://github.com/Finch-API/finch-api-go/commit/cb8ab135e2f4d10272bb70bce64cefa580b106aa))
* **api:** api update ([#280](https://github.com/Finch-API/finch-api-go/issues/280)) ([9c8963e](https://github.com/Finch-API/finch-api-go/commit/9c8963e8bf04a49c3087103d996fbb6ea1562830))
* **api:** api update ([#281](https://github.com/Finch-API/finch-api-go/issues/281)) ([0d41448](https://github.com/Finch-API/finch-api-go/commit/0d4144881d3b1396641a592a3d25a3cef44bd1d4))


### Chores

* **internal:** codegen related update ([#282](https://github.com/Finch-API/finch-api-go/issues/282)) ([39f6299](https://github.com/Finch-API/finch-api-go/commit/39f6299bd6723b156e53653a393849f26c91e77a))

## 1.11.0 (2024-12-05)

Full Changelog: [v1.10.0...v1.11.0](https://github.com/Finch-API/finch-api-go/compare/v1.10.0...v1.11.0)

### Features

* **api:** api update ([#275](https://github.com/Finch-API/finch-api-go/issues/275)) ([0a63aeb](https://github.com/Finch-API/finch-api-go/commit/0a63aebc20f83a8992243af7efb641ae55be48af))

## 1.10.0 (2024-11-27)

Full Changelog: [v1.9.0...v1.10.0](https://github.com/Finch-API/finch-api-go/compare/v1.9.0...v1.10.0)

### Features

* **api:** api update ([#272](https://github.com/Finch-API/finch-api-go/issues/272)) ([7b32b1d](https://github.com/Finch-API/finch-api-go/commit/7b32b1d5dcaafd81d0be1bd415739df52592bf61))

## 1.9.0 (2024-11-19)

Full Changelog: [v1.8.0...v1.9.0](https://github.com/Finch-API/finch-api-go/compare/v1.8.0...v1.9.0)

### Features

* **api:** api update ([#269](https://github.com/Finch-API/finch-api-go/issues/269)) ([5d6542d](https://github.com/Finch-API/finch-api-go/commit/5d6542d225fddf2c6dd0c9599e949f9812847de8))


### Chores

* rebuild project due to codegen change ([#266](https://github.com/Finch-API/finch-api-go/issues/266)) ([ab1f72e](https://github.com/Finch-API/finch-api-go/commit/ab1f72e5996ba2730ead6ee9ed52166863f0851c))
* rebuild project due to codegen change ([#268](https://github.com/Finch-API/finch-api-go/issues/268)) ([d2204c2](https://github.com/Finch-API/finch-api-go/commit/d2204c295792c78721d147609ae73c9e852472a6))
* rebuild project due to codegen change ([#270](https://github.com/Finch-API/finch-api-go/issues/270)) ([62d08d3](https://github.com/Finch-API/finch-api-go/commit/62d08d35200688d5289b1bd4b9fbf772b74408ba))

## 1.8.0 (2024-11-01)

Full Changelog: [v1.7.0...v1.8.0](https://github.com/Finch-API/finch-api-go/compare/v1.7.0...v1.8.0)

### Features

* **api:** api update ([#263](https://github.com/Finch-API/finch-api-go/issues/263)) ([f55e5ed](https://github.com/Finch-API/finch-api-go/commit/f55e5edddf62855f2cfc2a83ec113b9d94a47beb))

## 1.7.0 (2024-10-23)

Full Changelog: [v1.6.0...v1.7.0](https://github.com/Finch-API/finch-api-go/compare/v1.6.0...v1.7.0)

### Features

* **api:** api update ([#258](https://github.com/Finch-API/finch-api-go/issues/258)) ([9eaf864](https://github.com/Finch-API/finch-api-go/commit/9eaf864f13d53d43ebdb1d9101c97fc5f0a1ce8a))
* **api:** api update ([#260](https://github.com/Finch-API/finch-api-go/issues/260)) ([4c6c5e7](https://github.com/Finch-API/finch-api-go/commit/4c6c5e70264336427755b46d9cc50501d7fd1502))
* **api:** api update ([#261](https://github.com/Finch-API/finch-api-go/issues/261)) ([732d75e](https://github.com/Finch-API/finch-api-go/commit/732d75ec58a3f0e03fb716831f03b6c757e73e65))

## 1.6.0 (2024-10-03)

Full Changelog: [v1.5.0...v1.6.0](https://github.com/Finch-API/finch-api-go/compare/v1.5.0...v1.6.0)

### Features

* **api:** api update ([#255](https://github.com/Finch-API/finch-api-go/issues/255)) ([8d67459](https://github.com/Finch-API/finch-api-go/commit/8d67459f375c6e178fc4392b761dd6ae2420f453))

## 1.5.0 (2024-09-25)

Full Changelog: [v1.4.0...v1.5.0](https://github.com/Finch-API/finch-api-go/compare/v1.4.0...v1.5.0)

### Features

* **api:** Add connect sessions endpoints ([#249](https://github.com/Finch-API/finch-api-go/issues/249)) ([64fa31b](https://github.com/Finch-API/finch-api-go/commit/64fa31b22c52efdf559bb05cc381419af7738cb6))
* **api:** manual updates ([#251](https://github.com/Finch-API/finch-api-go/issues/251)) ([cf36c0d](https://github.com/Finch-API/finch-api-go/commit/cf36c0def02085cfe9be1e897910a4753ae93bbb))
* **api:** manual updates ([#252](https://github.com/Finch-API/finch-api-go/issues/252)) ([4967414](https://github.com/Finch-API/finch-api-go/commit/496741432071b93e500c70a165c7994370c62c81))
* **api:** OpenAPI spec update via Stainless API ([#248](https://github.com/Finch-API/finch-api-go/issues/248)) ([60bb890](https://github.com/Finch-API/finch-api-go/commit/60bb89034e97f272889d12c595f2cdddbb2568fb))


### Chores

* **internal:** codegen related update ([#245](https://github.com/Finch-API/finch-api-go/issues/245)) ([4a6fe60](https://github.com/Finch-API/finch-api-go/commit/4a6fe608811d7c2313064ebdcae359098a86c2fc))
* **internal:** codegen related update ([#253](https://github.com/Finch-API/finch-api-go/issues/253)) ([067c2f1](https://github.com/Finch-API/finch-api-go/commit/067c2f19ac5762b465bcf6250da3ca42c0628a0b))
* **internal:** skip failing tests ([#250](https://github.com/Finch-API/finch-api-go/issues/250)) ([b0a5b1c](https://github.com/Finch-API/finch-api-go/commit/b0a5b1c89e7b67e9ea5616fb224155d59d3e71f5))


### Documentation

* update CONTRIBUTING.md ([#247](https://github.com/Finch-API/finch-api-go/issues/247)) ([8410f3e](https://github.com/Finch-API/finch-api-go/commit/8410f3e1761a0db43da523112b6f2215ec1911db))

## 1.4.0 (2024-09-03)

Full Changelog: [v1.3.0...v1.4.0](https://github.com/Finch-API/finch-api-go/compare/v1.3.0...v1.4.0)

### Features

* **api:** OpenAPI spec update via Stainless API ([#242](https://github.com/Finch-API/finch-api-go/issues/242)) ([6d75af7](https://github.com/Finch-API/finch-api-go/commit/6d75af738fd29c73017e7d12e2906d4fd20b5232))

## 1.3.0 (2024-08-30)

Full Changelog: [v1.2.0...v1.3.0](https://github.com/Finch-API/finch-api-go/compare/v1.2.0...v1.3.0)

### Features

* **api:** OpenAPI spec update via Stainless API ([#239](https://github.com/Finch-API/finch-api-go/issues/239)) ([031be0d](https://github.com/Finch-API/finch-api-go/commit/031be0d2f37ac96f6d3129e1521af21fc9ea761a))

## 1.2.0 (2024-08-28)

Full Changelog: [v1.1.0...v1.2.0](https://github.com/Finch-API/finch-api-go/compare/v1.1.0...v1.2.0)

### Features

* chore: update reviewers for new teams ([#236](https://github.com/Finch-API/finch-api-go/issues/236)) ([b04f6aa](https://github.com/Finch-API/finch-api-go/commit/b04f6aac1ba51255764b623863a43880dcd832c6))

## 1.1.0 (2024-08-13)

Full Changelog: [v1.0.3...v1.1.0](https://github.com/Finch-API/finch-api-go/compare/v1.0.3...v1.1.0)

### Features

* **api:** update via SDK Studio ([#233](https://github.com/Finch-API/finch-api-go/issues/233)) ([0f2ef85](https://github.com/Finch-API/finch-api-go/commit/0f2ef85a73ca68d564b09be82421e52794597142))

## 1.0.3 (2024-08-12)

Full Changelog: [v1.0.2...v1.0.3](https://github.com/Finch-API/finch-api-go/compare/v1.0.2...v1.0.3)

### Chores

* **examples:** minor formatting changes ([#231](https://github.com/Finch-API/finch-api-go/issues/231)) ([392ef1c](https://github.com/Finch-API/finch-api-go/commit/392ef1ca32a02aebd0fcc7faf0bdca23ad36525f))

## 1.0.2 (2024-08-12)

Full Changelog: [v1.0.1...v1.0.2](https://github.com/Finch-API/finch-api-go/compare/v1.0.1...v1.0.2)

### Chores

* bump Go to v1.21 ([#229](https://github.com/Finch-API/finch-api-go/issues/229)) ([8d19da4](https://github.com/Finch-API/finch-api-go/commit/8d19da47d71d0bc4edd43eefb715b1a00172395b))

## 1.0.1 (2024-08-09)

Full Changelog: [v1.0.0...v1.0.1](https://github.com/Finch-API/finch-api-go/compare/v1.0.0...v1.0.1)

### Bug Fixes

* deserialization of struct unions that implement json.Unmarshaler ([#228](https://github.com/Finch-API/finch-api-go/issues/228)) ([c61052c](https://github.com/Finch-API/finch-api-go/commit/c61052cc7e9364ac6deac06b0630d9b41ef29d74))


### Chores

* **ci:** bump prism mock server version ([#226](https://github.com/Finch-API/finch-api-go/issues/226)) ([eaa95c7](https://github.com/Finch-API/finch-api-go/commit/eaa95c77b3586767391c345ebc5f14d469b12ac5))

## 1.0.0 (2024-08-01)

Full Changelog: [v0.23.0...v1.0.0](https://github.com/Finch-API/finch-api-go/compare/v0.23.0...v1.0.0)

### Bug Fixes

* handle nil pagination responses when HTTP status is 200 ([#222](https://github.com/Finch-API/finch-api-go/issues/222)) ([cf14c8d](https://github.com/Finch-API/finch-api-go/commit/cf14c8d515f1f3c09161b969c35571c22d5fb105))


### Chores

* 1.0.0 stable release ([#224](https://github.com/Finch-API/finch-api-go/issues/224)) ([e3d9c65](https://github.com/Finch-API/finch-api-go/commit/e3d9c651614075c621976f4d6e22ddb303ff4a86))
* stainless release ([#225](https://github.com/Finch-API/finch-api-go/issues/225)) ([4ac9aa4](https://github.com/Finch-API/finch-api-go/commit/4ac9aa4cd440f90408c723c01c5a8e2296db9608))

## 0.23.0 (2024-07-26)

Full Changelog: [v0.22.1...v0.23.0](https://github.com/Finch-API/finch-api-go/compare/v0.22.1...v0.23.0)

### Features

* **api:** add 'payment frequencies' and 'pay group ids' to payment model ([#220](https://github.com/Finch-API/finch-api-go/issues/220)) ([81dfe50](https://github.com/Finch-API/finch-api-go/commit/81dfe504cb83d2bbd7dde73972807aa05f41701b))

## 0.22.1 (2024-07-23)

Full Changelog: [v0.22.0...v0.22.1](https://github.com/Finch-API/finch-api-go/compare/v0.22.0...v0.22.1)

### Chores

* **ci:** remove unused release doctor ([#217](https://github.com/Finch-API/finch-api-go/issues/217)) ([0acc608](https://github.com/Finch-API/finch-api-go/commit/0acc6085bbf934810d599f0fa9d5b12fd0ca4fc2))
* **tests:** update prism version ([#219](https://github.com/Finch-API/finch-api-go/issues/219)) ([0323035](https://github.com/Finch-API/finch-api-go/commit/0323035ff6eb324f9d0e74ebe0e4b64cf7b9e1e0))

## 0.22.0 (2024-07-19)

Full Changelog: [v0.21.8...v0.22.0](https://github.com/Finch-API/finch-api-go/compare/v0.21.8...v0.22.0)

### ⚠ BREAKING CHANGES

* **api:** authentication method type is an enum, not a plain string ([#214](https://github.com/Finch-API/finch-api-go/issues/214))

### Bug Fixes

* **api:** authentication method type is an enum, not a plain string ([#214](https://github.com/Finch-API/finch-api-go/issues/214)) ([e66478c](https://github.com/Finch-API/finch-api-go/commit/e66478c7472acb01a163f899f052dec181de5b09))


### Chores

* **ci:** limit release doctor target branches ([#215](https://github.com/Finch-API/finch-api-go/issues/215)) ([bdff696](https://github.com/Finch-API/finch-api-go/commit/bdff696aba02da0a413ce4353cd98b87bbd5efe3))
* **docs:** improve docstrings ([#216](https://github.com/Finch-API/finch-api-go/issues/216)) ([1ee0485](https://github.com/Finch-API/finch-api-go/commit/1ee0485b3e38901c87272426342309dc95067095))
* **internal:** codegen related update ([#212](https://github.com/Finch-API/finch-api-go/issues/212)) ([6ff2431](https://github.com/Finch-API/finch-api-go/commit/6ff2431b17a5f2b7166058dee6d2b4a07a8f5ae9))

## 0.21.8 (2024-07-16)

Full Changelog: [v0.21.7...v0.21.8](https://github.com/Finch-API/finch-api-go/compare/v0.21.7...v0.21.8)

### Chores

* **internal:** update formatting ([#209](https://github.com/Finch-API/finch-api-go/issues/209)) ([1643432](https://github.com/Finch-API/finch-api-go/commit/164343205bd08ae4dc6cdae7cc50af514a22b3ec))
* **internal:** update formatting ([#211](https://github.com/Finch-API/finch-api-go/issues/211)) ([0b4cc92](https://github.com/Finch-API/finch-api-go/commit/0b4cc9228fd2720c810fc2ea800fb144c6643007))

## 0.21.7 (2024-07-15)

Full Changelog: [v0.21.6...v0.21.7](https://github.com/Finch-API/finch-api-go/compare/v0.21.6...v0.21.7)

### Bug Fixes

* **api:** remove unused fields ([#207](https://github.com/Finch-API/finch-api-go/issues/207)) ([1506c81](https://github.com/Finch-API/finch-api-go/commit/1506c8100af9c4e1c025b998c0d5273b04f56bb3))

## 0.21.6 (2024-07-11)

Full Changelog: [v0.21.5...v0.21.6](https://github.com/Finch-API/finch-api-go/compare/v0.21.5...v0.21.6)

### Chores

* **ci:** also run workflows for PRs targeting `next` ([#204](https://github.com/Finch-API/finch-api-go/issues/204)) ([f805b5e](https://github.com/Finch-API/finch-api-go/commit/f805b5e8c977534cb43ac84e528bd2c426388b3d))


### Documentation

* **examples:** update example values ([#206](https://github.com/Finch-API/finch-api-go/issues/206)) ([c307461](https://github.com/Finch-API/finch-api-go/commit/c307461221ab0d418388dc063e33e039d65bd1e1))

## 0.21.5 (2024-07-07)

Full Changelog: [v0.21.4...v0.21.5](https://github.com/Finch-API/finch-api-go/compare/v0.21.4...v0.21.5)

### Bug Fixes

* **internal:** fix MarshalJSON logic for interface elemnets ([#202](https://github.com/Finch-API/finch-api-go/issues/202)) ([1ec9f9d](https://github.com/Finch-API/finch-api-go/commit/1ec9f9dd99c5c7185916d243fbd3da918198dfd4))

## 0.21.4 (2024-07-04)

Full Changelog: [v0.21.3...v0.21.4](https://github.com/Finch-API/finch-api-go/compare/v0.21.3...v0.21.4)

### Chores

* **internal:** improve deserialization of embedded structs ([#200](https://github.com/Finch-API/finch-api-go/issues/200)) ([86e5a63](https://github.com/Finch-API/finch-api-go/commit/86e5a638588a40c42c95ee11988f49d2d046855f))

## 0.21.3 (2024-07-02)

Full Changelog: [v0.21.2...v0.21.3](https://github.com/Finch-API/finch-api-go/compare/v0.21.2...v0.21.3)

### Bug Fixes

* use slice instead of appending to r.Options ([#199](https://github.com/Finch-API/finch-api-go/issues/199)) ([57474b7](https://github.com/Finch-API/finch-api-go/commit/57474b70cb33d0140ccc89e64daf0f11f17038df))


### Chores

* sync openapi spec ([#197](https://github.com/Finch-API/finch-api-go/issues/197)) ([f5e5b4d](https://github.com/Finch-API/finch-api-go/commit/f5e5b4dc73ba31ef422dda8c8333516230f459c1))

## 0.21.2 (2024-06-28)

Full Changelog: [v0.21.1...v0.21.2](https://github.com/Finch-API/finch-api-go/compare/v0.21.1...v0.21.2)

### Chores

* gitignore test server logs ([#195](https://github.com/Finch-API/finch-api-go/issues/195)) ([845ee15](https://github.com/Finch-API/finch-api-go/commit/845ee15108e21fb48ca405404ad67f3fc9af86d3))

## 0.21.1 (2024-06-21)

Full Changelog: [v0.21.0...v0.21.1](https://github.com/Finch-API/finch-api-go/compare/v0.21.0...v0.21.1)

### Bug Fixes

* fix ExtraFields serialization / deserialization ([#193](https://github.com/Finch-API/finch-api-go/issues/193)) ([f6c540f](https://github.com/Finch-API/finch-api-go/commit/f6c540fad0f0a44b5ce6281038c35157b5fbfa8f))

## 0.21.0 (2024-06-07)

Full Changelog: [v0.20.1...v0.21.0](https://github.com/Finch-API/finch-api-go/compare/v0.20.1...v0.21.0)

### Features

* **api:** updates ([#191](https://github.com/Finch-API/finch-api-go/issues/191)) ([c3c38df](https://github.com/Finch-API/finch-api-go/commit/c3c38df08c5e00eb0d5d31b0fd3b74c0bedbff31))


### Bug Fixes

* fix port function for interface{} types ([#190](https://github.com/Finch-API/finch-api-go/issues/190)) ([88bd8b3](https://github.com/Finch-API/finch-api-go/commit/88bd8b389081de92add470c7fa969a3c8a676bd1))
* **internal:** fix the way that unions are deserialized in nested arrays ([#188](https://github.com/Finch-API/finch-api-go/issues/188)) ([66df98b](https://github.com/Finch-API/finch-api-go/commit/66df98b992c0716ccd458bf690e73bbcf009d7df))
* rename pay groups endpoint ([#192](https://github.com/Finch-API/finch-api-go/issues/192)) ([b7f911b](https://github.com/Finch-API/finch-api-go/commit/b7f911b06a0b24c2e6e632a05db89dc4493595e0))

## 0.20.1 (2024-05-28)

Full Changelog: [v0.20.0...v0.20.1](https://github.com/Finch-API/finch-api-go/compare/v0.20.0...v0.20.1)

### Chores

* **internal:** fix format script ([#186](https://github.com/Finch-API/finch-api-go/issues/186)) ([9dfbaf1](https://github.com/Finch-API/finch-api-go/commit/9dfbaf1b0a8ac60b6491f447b09b3edeb26e9899))

## 0.20.0 (2024-05-27)

Full Changelog: [v0.19.3...v0.20.0](https://github.com/Finch-API/finch-api-go/compare/v0.19.3...v0.20.0)

### Features

* better validation of path params ([#184](https://github.com/Finch-API/finch-api-go/issues/184)) ([3a0aa0e](https://github.com/Finch-API/finch-api-go/commit/3a0aa0e1349f79bc9272f35d557812d1d6a9fdcf))

## 0.19.3 (2024-05-23)

Full Changelog: [v0.19.2...v0.19.3](https://github.com/Finch-API/finch-api-go/compare/v0.19.2...v0.19.3)

### Chores

* **tests:** example client_id ([#182](https://github.com/Finch-API/finch-api-go/issues/182)) ([76e8855](https://github.com/Finch-API/finch-api-go/commit/76e8855242b49f57b964066e1752b48a7ed0eb7e))

## 0.19.2 (2024-05-17)

Full Changelog: [v0.19.1...v0.19.2](https://github.com/Finch-API/finch-api-go/compare/v0.19.1...v0.19.2)

### Chores

* **internal:** resolve spec formatting issue ([#181](https://github.com/Finch-API/finch-api-go/issues/181)) ([fe9770c](https://github.com/Finch-API/finch-api-go/commit/fe9770c1c1af1197d595100995f0d91bc416b4ac))
* **tests:** update some example values ([#179](https://github.com/Finch-API/finch-api-go/issues/179)) ([f1c7c5e](https://github.com/Finch-API/finch-api-go/commit/f1c7c5ef0118266d9f76e56a03cbe44c7582029c))

## 0.19.1 (2024-05-15)

Full Changelog: [v0.19.0...v0.19.1](https://github.com/Finch-API/finch-api-go/compare/v0.19.0...v0.19.1)

### Chores

* **internal:** support parsing other json content types ([#177](https://github.com/Finch-API/finch-api-go/issues/177)) ([a192156](https://github.com/Finch-API/finch-api-go/commit/a192156c1e2752b1512c2526db311d87f2a01659))

## 0.19.0 (2024-05-15)

Full Changelog: [v0.18.5...v0.19.0](https://github.com/Finch-API/finch-api-go/compare/v0.18.5...v0.19.0)

### Features

* propagate resource description field from stainless config to SDK docs ([#168](https://github.com/Finch-API/finch-api-go/issues/168)) ([bd5200b](https://github.com/Finch-API/finch-api-go/commit/bd5200bb3d54853ca97a6cf587cf6be839e08b61))


### Bug Fixes

* **api:** correct authentication methods type ([#173](https://github.com/Finch-API/finch-api-go/issues/173)) ([a21cfba](https://github.com/Finch-API/finch-api-go/commit/a21cfba96a4a9b78c72fbbbe38a7dc09dd3e65e6))
* fix reading the error body more than once ([#176](https://github.com/Finch-API/finch-api-go/issues/176)) ([e144ce8](https://github.com/Finch-API/finch-api-go/commit/e144ce809239cfdc4b219f2c56d3d0d0f12e7f20))


### Chores

* **docs:** add SECURITY.md ([#170](https://github.com/Finch-API/finch-api-go/issues/170)) ([8fe5bcb](https://github.com/Finch-API/finch-api-go/commit/8fe5bcbaa36df84be10e693a65aa7a79ed075c86))
* **internal:** add slightly better logging to scripts ([#175](https://github.com/Finch-API/finch-api-go/issues/175)) ([62478b8](https://github.com/Finch-API/finch-api-go/commit/62478b849ccb1b7a506c1582876f8dc67d7e06ef))
* **internal:** minor updates ([#172](https://github.com/Finch-API/finch-api-go/issues/172)) ([8e015d7](https://github.com/Finch-API/finch-api-go/commit/8e015d72b9416a3da962834427a2ed6e87ce7a82))
* **tests:** update client ID example value ([#174](https://github.com/Finch-API/finch-api-go/issues/174)) ([5c7b044](https://github.com/Finch-API/finch-api-go/commit/5c7b04462b916362bfb8189afaf421e7ed1d6d9c))

## 0.18.5 (2024-05-01)

Full Changelog: [v0.18.4...v0.18.5](https://github.com/Finch-API/finch-api-go/compare/v0.18.4...v0.18.5)

### Chores

* **internal:** fix bootstrap script ([#165](https://github.com/Finch-API/finch-api-go/issues/165)) ([2132c0b](https://github.com/Finch-API/finch-api-go/commit/2132c0b38d792916f3c84b7fd84162c3a6845eb7))

## 0.18.4 (2024-05-01)

Full Changelog: [v0.18.3...v0.18.4](https://github.com/Finch-API/finch-api-go/compare/v0.18.3...v0.18.4)

### Bug Fixes

* **test:** fix test github actions job ([#163](https://github.com/Finch-API/finch-api-go/issues/163)) ([29a071b](https://github.com/Finch-API/finch-api-go/commit/29a071b9f4e9dafbb7dcb8cec2cccd58fe9b8bcb))

## 0.18.3 (2024-04-30)

Full Changelog: [v0.18.2...v0.18.3](https://github.com/Finch-API/finch-api-go/compare/v0.18.2...v0.18.3)

### Chores

* **internal:** add scripts/test, scripts/mock and add ci job ([#161](https://github.com/Finch-API/finch-api-go/issues/161)) ([889fc86](https://github.com/Finch-API/finch-api-go/commit/889fc86a7d01eeb675be253d46bee2ab08b70fe2))

## 0.18.2 (2024-04-30)

Full Changelog: [v0.18.1...v0.18.2](https://github.com/Finch-API/finch-api-go/compare/v0.18.1...v0.18.2)

### Chores

* **internal:** add link to openapi spec ([#159](https://github.com/Finch-API/finch-api-go/issues/159)) ([974edac](https://github.com/Finch-API/finch-api-go/commit/974edacb68517fedf92813da1db02a463004474e))

## 0.18.1 (2024-04-26)

Full Changelog: [v0.18.0...v0.18.1](https://github.com/Finch-API/finch-api-go/compare/v0.18.0...v0.18.1)

### Bug Fixes

* make shared package public ([#158](https://github.com/Finch-API/finch-api-go/issues/158)) ([865ad75](https://github.com/Finch-API/finch-api-go/commit/865ad75e002cb6b0762284cfb9d39ffc6586b456))


### Chores

* **internal:** fix Port function for number and boolean enums ([#156](https://github.com/Finch-API/finch-api-go/issues/156)) ([fa91abc](https://github.com/Finch-API/finch-api-go/commit/fa91abcea7f5f86cbc7904408cf84d9f1f8e7128))
* **internal:** use actions/checkout@v4 for codeflow ([#154](https://github.com/Finch-API/finch-api-go/issues/154)) ([f454a5f](https://github.com/Finch-API/finch-api-go/commit/f454a5f142b42a262586223d85b9548a48239737))


### Documentation

* clarify behavior around employee_size ([#157](https://github.com/Finch-API/finch-api-go/issues/157)) ([fada270](https://github.com/Finch-API/finch-api-go/commit/fada270a7bd1ccbff6e8d78031bbeb57191fb865))

## 0.18.0 (2024-04-12)

Full Changelog: [v0.17.0...v0.18.0](https://github.com/Finch-API/finch-api-go/compare/v0.17.0...v0.18.0)

### Features

* **api:** updates ([#149](https://github.com/Finch-API/finch-api-go/issues/149)) ([9a16b33](https://github.com/Finch-API/finch-api-go/commit/9a16b3318028c537dc14e9588b6531de8f1508c5))
* **option:** add option to provide a raw request body ([#152](https://github.com/Finch-API/finch-api-go/issues/152)) ([f89654f](https://github.com/Finch-API/finch-api-go/commit/f89654fda20ddf470972806413ec3d7e2c407428))


### Chores

* **internal:** formatting ([#151](https://github.com/Finch-API/finch-api-go/issues/151)) ([9270f80](https://github.com/Finch-API/finch-api-go/commit/9270f80668099e2c4f663d13fc72e76c3a663610))

## 0.17.0 (2024-04-10)

Full Changelog: [v0.16.1...v0.17.0](https://github.com/Finch-API/finch-api-go/compare/v0.16.1...v0.17.0)

### Features

* **api:** updates ([#147](https://github.com/Finch-API/finch-api-go/issues/147)) ([6abcbc3](https://github.com/Finch-API/finch-api-go/commit/6abcbc3fd3fd5a8a1afe797cf4449d7187892fd0))


### Bug Fixes

* remove param.F wrapper from SandboxDirectoryNewParamsBody ([#148](https://github.com/Finch-API/finch-api-go/issues/148)) ([effba6e](https://github.com/Finch-API/finch-api-go/commit/effba6e2bb4201cbf37e6cb818d1a99207fac681))


### Chores

* **api:** improve descriptions ([#144](https://github.com/Finch-API/finch-api-go/issues/144)) ([3e9910d](https://github.com/Finch-API/finch-api-go/commit/3e9910d13c7ce4e329e45f5390d5f42f10539ba7))
* **internal:** implement Port function in apijson ([#146](https://github.com/Finch-API/finch-api-go/issues/146)) ([004dc21](https://github.com/Finch-API/finch-api-go/commit/004dc21b4fde460ad8dd7f9a6353bf976e8c605d))
* **webhooks:** fix type name ([0838adf](https://github.com/Finch-API/finch-api-go/commit/0838adf0754fc0db4654e5f9359568416b31fc5c))

## 0.16.1 (2024-04-01)

Full Changelog: [v0.16.0...v0.16.1](https://github.com/Finch-API/finch-api-go/compare/v0.16.0...v0.16.1)

### Chores

* **internal:** use a time zone less likely to conflict with the local one ([#142](https://github.com/Finch-API/finch-api-go/issues/142)) ([db30d1c](https://github.com/Finch-API/finch-api-go/commit/db30d1ccbafb8d2d7c8176d9d675f90aea3743e8))

## 0.16.0 (2024-03-29)

Full Changelog: [v0.15.0...v0.16.0](https://github.com/Finch-API/finch-api-go/compare/v0.15.0...v0.16.0)

### Features

* add IsKnown method to enums ([#135](https://github.com/Finch-API/finch-api-go/issues/135)) ([a12efdc](https://github.com/Finch-API/finch-api-go/commit/a12efdce5d7ac1c4486cccfee5c2b83ed99fa279))
* **client:** implement raw requests methods on client ([#139](https://github.com/Finch-API/finch-api-go/issues/139)) ([0469fdc](https://github.com/Finch-API/finch-api-go/commit/0469fdcad5e8323a6d61419f5190624160f29318))


### Chores

* **internal:** move pagination types to pagination package ([#140](https://github.com/Finch-API/finch-api-go/issues/140)) ([b4172a5](https://github.com/Finch-API/finch-api-go/commit/b4172a582939c4b111bbc947b8fd228fa6763ef6))
* **internal:** update generated pragma comment ([#134](https://github.com/Finch-API/finch-api-go/issues/134)) ([5acbf83](https://github.com/Finch-API/finch-api-go/commit/5acbf8307554cc006f6a6cd6c6bdf9c2de039eae))
* revert temporary commit ([4acd051](https://github.com/Finch-API/finch-api-go/commit/4acd051a9bbc90843d33bc7f99c5035670f6573a))
* temporary commit ([46f8947](https://github.com/Finch-API/finch-api-go/commit/46f8947f7277ba5c50e91a87c485078ed32235e3))


### Documentation

* fix typo in CONTRIBUTING.md ([#132](https://github.com/Finch-API/finch-api-go/issues/132)) ([dd445c7](https://github.com/Finch-API/finch-api-go/commit/dd445c72799beab386d9e5e5055381ea0bcfa184))
* fix typo in docstring for Null() ([#138](https://github.com/Finch-API/finch-api-go/issues/138)) ([da24dc4](https://github.com/Finch-API/finch-api-go/commit/da24dc425772a4ba905931de5bc231d8e90665fa))
* **readme:** consistent use of sentence case in headings ([#136](https://github.com/Finch-API/finch-api-go/issues/136)) ([2c2438f](https://github.com/Finch-API/finch-api-go/commit/2c2438ffd87570117e560da4dd4410c5c1cccc5b))
* **readme:** document file uploads ([#137](https://github.com/Finch-API/finch-api-go/issues/137)) ([4fea46d](https://github.com/Finch-API/finch-api-go/commit/4fea46dd3dd728c5ef594a3af2faeea248d3cbbf))

## 0.15.0 (2024-03-13)

Full Changelog: [v0.14.3...v0.15.0](https://github.com/Finch-API/finch-api-go/compare/v0.14.3...v0.15.0)

### Features

* set user-agent header by default when making requests ([#130](https://github.com/Finch-API/finch-api-go/issues/130)) ([bb66a49](https://github.com/Finch-API/finch-api-go/commit/bb66a49c0b01296111d749bc71a19aa4505bd4e0))

## 0.14.3 (2024-03-12)

Full Changelog: [v0.14.2...v0.14.3](https://github.com/Finch-API/finch-api-go/compare/v0.14.2...v0.14.3)

### Bug Fixes

* **client:** don't include ? in path unless necessary ([#129](https://github.com/Finch-API/finch-api-go/issues/129)) ([2096a3e](https://github.com/Finch-API/finch-api-go/commit/2096a3e2dedb875524b81203e7f7291eeb1cf672))
* fix String() behavior of param.Field ([#127](https://github.com/Finch-API/finch-api-go/issues/127)) ([1b81f9f](https://github.com/Finch-API/finch-api-go/commit/1b81f9f0b3010c738d02a926a2596fe5e0c1263b))

## 0.14.2 (2024-03-07)

Full Changelog: [v0.14.1...v0.14.2](https://github.com/Finch-API/finch-api-go/compare/v0.14.1...v0.14.2)

### Documentation

* **contributing:** add a CONTRIBUTING.md ([#125](https://github.com/Finch-API/finch-api-go/issues/125)) ([5e99acd](https://github.com/Finch-API/finch-api-go/commit/5e99acd0e78c9a70e93043654850132ae5764206))

## 0.14.1 (2024-03-07)

Full Changelog: [v0.14.0...v0.14.1](https://github.com/Finch-API/finch-api-go/compare/v0.14.0...v0.14.1)

### Chores

* **internal:** improve union deserialization logic ([#123](https://github.com/Finch-API/finch-api-go/issues/123)) ([c810956](https://github.com/Finch-API/finch-api-go/commit/c8109566b573efa31ff88cabe30a3adf872bbe71))

## 0.14.0 (2024-03-06)

Full Changelog: [v0.13.3...v0.14.0](https://github.com/Finch-API/finch-api-go/compare/v0.13.3...v0.14.0)

### Features

* implement public RawJSON of response structs ([#121](https://github.com/Finch-API/finch-api-go/issues/121)) ([d1161a4](https://github.com/Finch-API/finch-api-go/commit/d1161a4d59a1aca535eb7a5e903ce1b4d339aa02))


### Bug Fixes

* fix union deserialization for multiple objects ([#122](https://github.com/Finch-API/finch-api-go/issues/122)) ([b72853d](https://github.com/Finch-API/finch-api-go/commit/b72853d933486f5a5adf54bc566e9480360af5ff))


### Documentation

* deprecate old access token getter ([#119](https://github.com/Finch-API/finch-api-go/issues/119)) ([0818f5b](https://github.com/Finch-API/finch-api-go/commit/0818f5b24ffa4c03a33ae29cc62fda4e984a7774))

## 0.13.3 (2024-03-05)

Full Changelog: [v0.13.2...v0.13.3](https://github.com/Finch-API/finch-api-go/compare/v0.13.2...v0.13.3)

### Chores

* remove internal-only field ([#117](https://github.com/Finch-API/finch-api-go/issues/117)) ([d45a652](https://github.com/Finch-API/finch-api-go/commit/d45a652cb44781d2f02553e1e8d88350284d213e))

## 0.13.2 (2024-03-04)

Full Changelog: [v0.13.1...v0.13.2](https://github.com/Finch-API/finch-api-go/compare/v0.13.1...v0.13.2)

### Documentation

* update some doc strings ([#115](https://github.com/Finch-API/finch-api-go/issues/115)) ([23fc3e4](https://github.com/Finch-API/finch-api-go/commit/23fc3e490b3da3600d6d19d1d6ae268ec5d240aa))

## 0.13.1 (2024-03-04)

Full Changelog: [v0.13.0...v0.13.1](https://github.com/Finch-API/finch-api-go/compare/v0.13.0...v0.13.1)

### Chores

* update some doc strings ([#113](https://github.com/Finch-API/finch-api-go/issues/113)) ([4894bbe](https://github.com/Finch-API/finch-api-go/commit/4894bbef822bee7fd2be6627c4a044c4071342ba))

## 0.13.0 (2024-02-29)

Full Changelog: [v0.12.0...v0.13.0](https://github.com/Finch-API/finch-api-go/compare/v0.12.0...v0.13.0)

### Features

* **api:** make redirect_uri optional ([#111](https://github.com/Finch-API/finch-api-go/issues/111)) ([b2c907d](https://github.com/Finch-API/finch-api-go/commit/b2c907db4151cdac43f62025064f3fa5bfbf57da))


### Chores

* **internal:** update deps ([#109](https://github.com/Finch-API/finch-api-go/issues/109)) ([0836cd7](https://github.com/Finch-API/finch-api-go/commit/0836cd7b2f614e489b97c7c065aad70cca0e5090))


### Documentation

* **readme:** improve wording ([#112](https://github.com/Finch-API/finch-api-go/issues/112)) ([b8c363c](https://github.com/Finch-API/finch-api-go/commit/b8c363cb39889aca9268c1f4936e78971f0672a9))

## 0.12.0 (2024-02-20)

Full Changelog: [v0.11.1...v0.12.0](https://github.com/Finch-API/finch-api-go/compare/v0.11.1...v0.12.0)

### Features

* **api:** create new sandbox job ([#107](https://github.com/Finch-API/finch-api-go/issues/107)) ([0850d5a](https://github.com/Finch-API/finch-api-go/commit/0850d5a15e6967bcf0015e929f0e461becea3dd3))

## 0.11.1 (2024-02-15)

Full Changelog: [v0.11.0...v0.11.1](https://github.com/Finch-API/finch-api-go/compare/v0.11.0...v0.11.1)

### Chores

* **internal:** refactor release environment script ([#104](https://github.com/Finch-API/finch-api-go/issues/104)) ([4b9567a](https://github.com/Finch-API/finch-api-go/commit/4b9567a8565c54214ae2261033c8daaee610772f))

## 0.11.0 (2024-02-09)

Full Changelog: [v0.10.5...v0.11.0](https://github.com/Finch-API/finch-api-go/compare/v0.10.5...v0.11.0)

### Features

* **api:** create access token reads client opts if not provided ([#98](https://github.com/Finch-API/finch-api-go/issues/98)) ([2b02a6c](https://github.com/Finch-API/finch-api-go/commit/2b02a6ce9b2bd84ea3389ce2951a33c3fcb81abc))


### Chores

* **interal:** make link to api.md relative ([#100](https://github.com/Finch-API/finch-api-go/issues/100)) ([041fa16](https://github.com/Finch-API/finch-api-go/commit/041fa16178cb196e158361afc6a13849ecf19352))
* **internal:** adjust formatting ([#102](https://github.com/Finch-API/finch-api-go/issues/102)) ([6a39496](https://github.com/Finch-API/finch-api-go/commit/6a39496840312848a81061776724ac03f6e9fbba))
* **internal:** bump timeout threshold in tests ([#103](https://github.com/Finch-API/finch-api-go/issues/103)) ([9839c83](https://github.com/Finch-API/finch-api-go/commit/9839c834fe830b6e8df1d74b7d7b1e8387e51bdc))
* **internal:** minor pagination restructuring ([#101](https://github.com/Finch-API/finch-api-go/issues/101)) ([dba623c](https://github.com/Finch-API/finch-api-go/commit/dba623c6c9c936aa31516ab0664581b40e1639e9))

## 0.10.5 (2024-01-30)

Full Changelog: [v0.10.4...v0.10.5](https://github.com/Finch-API/finch-api-go/compare/v0.10.4...v0.10.5)

### Chores

* **internal:** support pre-release versioning ([#96](https://github.com/Finch-API/finch-api-go/issues/96)) ([5d95e24](https://github.com/Finch-API/finch-api-go/commit/5d95e24c9b4fb1749c76b86fe89000c6eca559d6))

## 0.10.4 (2024-01-29)

Full Changelog: [v0.10.3...v0.10.4](https://github.com/Finch-API/finch-api-go/compare/v0.10.3...v0.10.4)

### Chores

* **internal:** parse date-time strings more leniently ([#94](https://github.com/Finch-API/finch-api-go/issues/94)) ([8f4dafc](https://github.com/Finch-API/finch-api-go/commit/8f4dafc03d1cfe122aa17bef8684fd5d6b5a9d26))

## 0.10.3 (2024-01-29)

Full Changelog: [v0.10.2...v0.10.3](https://github.com/Finch-API/finch-api-go/compare/v0.10.2...v0.10.3)

### Bug Fixes

* **api:** update `employer_size` parameter to `employee_size` ([#92](https://github.com/Finch-API/finch-api-go/issues/92)) ([eb47c23](https://github.com/Finch-API/finch-api-go/commit/eb47c23a8e191df096dd042134487816de718bae))

## 0.10.2 (2024-01-29)

Full Changelog: [v0.10.1...v0.10.2](https://github.com/Finch-Api/finch-api-go/compare/v0.10.1...v0.10.2)

### Bug Fixes

* **api:** fix authentication_type enum ([#90](https://github.com/Finch-Api/finch-api-go/issues/90)) ([6e1fe9f](https://github.com/Finch-Api/finch-api-go/commit/6e1fe9f57f521caa6bc1ee50fd3d22029780c667))

## 0.10.1 (2024-01-26)

Full Changelog: [v0.10.0...v0.10.1](https://github.com/Finch-API/finch-api-go/compare/v0.10.0...v0.10.1)

### ⚠ BREAKING CHANGES

* fix oauth casing ([#88](https://github.com/Finch-API/finch-api-go/issues/88))

### Features

* **api:** add employer_contributions field ([#87](https://github.com/Finch-API/finch-api-go/issues/87)) ([cdc1578](https://github.com/Finch-API/finch-api-go/commit/cdc1578ced2aaa364fe2aa697ffa0ce53957799a))


### Bug Fixes

* **test:** avoid test failures when SKIP_MOCK_TESTS is not set ([#85](https://github.com/Finch-API/finch-api-go/issues/85)) ([f84fbe8](https://github.com/Finch-API/finch-api-go/commit/f84fbe85d4250a1613dcf1e3f017fcbd1f23bbb4))
* use content-type application/json for request to POST /auth/token ([#89](https://github.com/Finch-API/finch-api-go/issues/89)) ([d38b7f3](https://github.com/Finch-API/finch-api-go/commit/d38b7f3f02cdd64822ae5d8e9b3b50da3f0fbf03))


### Chores

* **ci:** rely on Stainless GitHub App for releases ([#86](https://github.com/Finch-API/finch-api-go/issues/86)) ([dbdd306](https://github.com/Finch-API/finch-api-go/commit/dbdd30614d8e4b9712d25635113bf5981677288e))
* **internal:** speculative retry-after-ms support ([#83](https://github.com/Finch-API/finch-api-go/issues/83)) ([8ace10b](https://github.com/Finch-API/finch-api-go/commit/8ace10b006dcc51463276aa8db205b216322c643))


### Refactors

* fix oauth casing ([#88](https://github.com/Finch-API/finch-api-go/issues/88)) ([02f4485](https://github.com/Finch-API/finch-api-go/commit/02f44851d8fe2ceedc6cc9393d5cc6aebae35517))

## 0.10.0 (2024-01-12)

Full Changelog: [v0.9.0...v0.10.0](https://github.com/Finch-API/finch-api-go/compare/v0.9.0...v0.10.0)

### Features

* **webhooks:** add Unwrap method ([#80](https://github.com/Finch-API/finch-api-go/issues/80)) ([d21ede6](https://github.com/Finch-API/finch-api-go/commit/d21ede66329ce72c6fa7331030a85bbe35604503))


### Documentation

* **readme:** improve api reference ([#82](https://github.com/Finch-API/finch-api-go/issues/82)) ([ddfcab7](https://github.com/Finch-API/finch-api-go/commit/ddfcab7a06e1c13148e44fd2147c44f6134cdbe0))

## 0.9.0 (2024-01-11)

Full Changelog: [v0.8.0...v0.9.0](https://github.com/Finch-API/finch-api-go/compare/v0.8.0...v0.9.0)

### Features

* **client:** hook up sandbox auth ([#79](https://github.com/Finch-API/finch-api-go/issues/79)) ([45aa9b5](https://github.com/Finch-API/finch-api-go/commit/45aa9b56a7adaea7c1233c518e3a514e75bb7b7f))
* remove redundant endpoint, add sandbox client options (not yet used) ([#78](https://github.com/Finch-API/finch-api-go/issues/78)) ([0257f91](https://github.com/Finch-API/finch-api-go/commit/0257f91a93ffc58944ad4d6ee9ec686bddbb92f9))


### Chores

* **internal:** rename unreleased connection status type ([#76](https://github.com/Finch-API/finch-api-go/issues/76)) ([feee2c9](https://github.com/Finch-API/finch-api-go/commit/feee2c9c69be7e1f541ff4b84ab9a6a96f16bac6))

## 0.8.0 (2024-01-09)

Full Changelog: [v0.7.1...v0.8.0](https://github.com/Finch-API/finch-api-go/compare/v0.7.1...v0.8.0)

### Features

* **api:** add method to create access token ([#72](https://github.com/Finch-API/finch-api-go/issues/72)) ([85b3dcd](https://github.com/Finch-API/finch-api-go/commit/85b3dcd71b0394a4a218054dad22f94690f10df2))
* **api:** add sandbox APIs ([#74](https://github.com/Finch-API/finch-api-go/issues/74)) ([3b861cf](https://github.com/Finch-API/finch-api-go/commit/3b861cf1bc2cf46128788ed6668b82def2b28cb8))


### Chores

* add .keep files for examples and custom code directories ([#73](https://github.com/Finch-API/finch-api-go/issues/73)) ([58e49c4](https://github.com/Finch-API/finch-api-go/commit/58e49c440527ee5b9ae41d34ca71d3987bad1bde))
* **internal:** bump license ([#69](https://github.com/Finch-API/finch-api-go/issues/69)) ([8a16565](https://github.com/Finch-API/finch-api-go/commit/8a165656fe271b949a9b92befef7a935ee58adc9))
* **test:** update examples ([#75](https://github.com/Finch-API/finch-api-go/issues/75)) ([905b7d3](https://github.com/Finch-API/finch-api-go/commit/905b7d3c860cb2a0b24916a5947c58f5c5787284))


### Refactors

* remove excess whitespace ([#71](https://github.com/Finch-API/finch-api-go/issues/71)) ([1c52791](https://github.com/Finch-API/finch-api-go/commit/1c52791b3dfbcf12cfee73db7b06053601f9ba0f))

## 0.7.1 (2023-12-19)

Full Changelog: [v0.7.0...v0.7.1](https://github.com/Finch-API/finch-api-go/compare/v0.7.0...v0.7.1)

### Documentation

* **options:** fix link to readme ([#66](https://github.com/Finch-API/finch-api-go/issues/66)) ([6a72906](https://github.com/Finch-API/finch-api-go/commit/6a729066438dde47f7f6c7f0c0e32bc4d6c912f9))
* replace &lt;br&gt; tags with newlines ([#68](https://github.com/Finch-API/finch-api-go/issues/68)) ([ac7713b](https://github.com/Finch-API/finch-api-go/commit/ac7713bde69a1b84c2dcc8922f4dc7b7b00d9906))

## 0.7.0 (2023-12-17)

Full Changelog: [v0.6.0...v0.7.0](https://github.com/Finch-API/finch-api-go/compare/v0.6.0...v0.7.0)

### Features

* add GetAuthURL and GetAccessToken helpers ([#63](https://github.com/Finch-API/finch-api-go/issues/63)) ([c68b690](https://github.com/Finch-API/finch-api-go/commit/c68b6908ff6743be1ba25db78f82265d68f7400f))
* **api:** add `/jobs` endpoints ([#59](https://github.com/Finch-API/finch-api-go/issues/59)) ([9396454](https://github.com/Finch-API/finch-api-go/commit/9396454105e37487cb8d853c1c1351d1cd453d6c))
* **api:** add `client_type` and `connection_type` to introspection ([#60](https://github.com/Finch-API/finch-api-go/issues/60)) ([a812d5c](https://github.com/Finch-API/finch-api-go/commit/a812d5c4a5d222950380dbe3638581e65737fff8))
* **api:** add `lp` tax payer type enum value ([#62](https://github.com/Finch-API/finch-api-go/issues/62)) ([2c2291b](https://github.com/Finch-API/finch-api-go/commit/2c2291b11c5ddaa908e715699e68f62b5a37c471))


### Chores

* **ci:** run release workflow once per day ([#65](https://github.com/Finch-API/finch-api-go/issues/65)) ([425bca8](https://github.com/Finch-API/finch-api-go/commit/425bca89ec446c2b5ec32620c3075b822e1c8a29))

## 0.6.0 (2023-11-21)

Full Changelog: [v0.5.0...v0.6.0](https://github.com/Finch-API/finch-api-go/compare/v0.5.0...v0.6.0)

### Features

* **api:** updates ([#56](https://github.com/Finch-API/finch-api-go/issues/56)) ([1ca1c45](https://github.com/Finch-API/finch-api-go/commit/1ca1c45bee3150532d0128ed85c3965d041c215c))

## 0.5.0 (2023-11-17)

Full Changelog: [v0.4.0...v0.5.0](https://github.com/Finch-API/finch-api-go/compare/v0.4.0...v0.5.0)

### Features

* **api:** updates ([#53](https://github.com/Finch-API/finch-api-go/issues/53)) ([674fc9e](https://github.com/Finch-API/finch-api-go/commit/674fc9e3b583adeae9ebb064450c0352377c27c8))


### Bug Fixes

* make options.WithHeader utils case-insensitive ([#51](https://github.com/Finch-API/finch-api-go/issues/51)) ([afe25dd](https://github.com/Finch-API/finch-api-go/commit/afe25dd3305cf611c3f33d92b53ba2dcf6e25d64))


### Chores

* **internal:** update stats file ([#55](https://github.com/Finch-API/finch-api-go/issues/55)) ([83d4172](https://github.com/Finch-API/finch-api-go/commit/83d4172c58f8a4b6fc994b9af903283234125a27))


### Refactors

* do not include `JSON` fields when serialising back to json ([#54](https://github.com/Finch-API/finch-api-go/issues/54)) ([fabb56a](https://github.com/Finch-API/finch-api-go/commit/fabb56a7cfc98b9f45a89ff396cbbefb3fd0d3b4))

## 0.4.0 (2023-11-05)

Full Changelog: [v0.3.0...v0.4.0](https://github.com/Finch-API/finch-api-go/compare/v0.3.0...v0.4.0)

### Features

* **client:** allow binary returns ([#48](https://github.com/Finch-API/finch-api-go/issues/48)) ([6eb6aa0](https://github.com/Finch-API/finch-api-go/commit/6eb6aa090193fdfde038df055397dba5fe6b1108))


### Documentation

* **readme:** improve example snippets ([#50](https://github.com/Finch-API/finch-api-go/issues/50)) ([f4a7114](https://github.com/Finch-API/finch-api-go/commit/f4a7114b04f13d50fa27340eb740215decc8233c))

## 0.3.0 (2023-10-31)

Full Changelog: [v0.2.2...v0.3.0](https://github.com/Finch-API/finch-api-go/compare/v0.2.2...v0.3.0)

### Features

* **github:** include a devcontainer setup ([#46](https://github.com/Finch-API/finch-api-go/issues/46)) ([ea59cb7](https://github.com/Finch-API/finch-api-go/commit/ea59cb7ecb453d85da5328c9d9dc4f6690eeb353))

## 0.2.2 (2023-10-27)

Full Changelog: [v0.2.1...v0.2.2](https://github.com/Finch-API/finch-api-go/compare/v0.2.1...v0.2.2)

### Chores

* **internal:** update gitignore ([#44](https://github.com/Finch-API/finch-api-go/issues/44)) ([946f6dd](https://github.com/Finch-API/finch-api-go/commit/946f6dddfca8108bdcc4c0d4a9c82f41b7ffa2ae))

## 0.2.1 (2023-10-24)

Full Changelog: [v0.2.0...v0.2.1](https://github.com/Finch-API/finch-api-go/compare/v0.2.0...v0.2.1)

## 0.2.0 (2023-10-24)

Full Changelog: [v0.1.0...v0.2.0](https://github.com/Finch-API/finch-api-go/compare/v0.1.0...v0.2.0)

### Features

* **client:** adjust retry behavior ([#40](https://github.com/Finch-API/finch-api-go/issues/40)) ([a2b73b7](https://github.com/Finch-API/finch-api-go/commit/a2b73b75383178d72bff7efa04bfc8e9c98143b4))

## 0.1.0 (2023-10-17)

Full Changelog: [v0.0.8...v0.1.0](https://github.com/Finch-API/finch-api-go/compare/v0.0.8...v0.1.0)

### Features

* make webhook headers case insensitive ([#38](https://github.com/Finch-API/finch-api-go/issues/38)) ([fb58c4e](https://github.com/Finch-API/finch-api-go/commit/fb58c4e203d49a3e0a0f25dbf1ab6b84ef654ae8))


### Documentation

* **api.md:** improve formatting of webhook helpers ([#36](https://github.com/Finch-API/finch-api-go/issues/36)) ([d1dd461](https://github.com/Finch-API/finch-api-go/commit/d1dd461e561d24f55671d2b5404672c3790b7350))
* organisation -&gt; organization (UK to US English) ([#39](https://github.com/Finch-API/finch-api-go/issues/39)) ([bbcc80c](https://github.com/Finch-API/finch-api-go/commit/bbcc80ca9510d749967c2b74d8606b61104fa211))

## 0.0.8 (2023-10-12)

Full Changelog: [v0.0.7...v0.0.8](https://github.com/Finch-API/finch-api-go/compare/v0.0.7...v0.0.8)

### Chores

* **internal:** rearrange client arguments ([#33](https://github.com/Finch-API/finch-api-go/issues/33)) ([81460c8](https://github.com/Finch-API/finch-api-go/commit/81460c8360093c145986476bcd9dfb3e38a98d9e))

## 0.0.7 (2023-10-11)

Full Changelog: [v0.0.6...v0.0.7](https://github.com/Finch-API/finch-api-go/compare/v0.0.6...v0.0.7)

### Bug Fixes

* correct benfits to benefits ([#31](https://github.com/Finch-API/finch-api-go/issues/31)) ([9d357a8](https://github.com/Finch-API/finch-api-go/commit/9d357a8560149d857698c8add0591cd1004ee9c4))

## 0.0.6 (2023-10-11)

Full Changelog: [v0.0.5...v0.0.6](https://github.com/Finch-API/finch-api-go/compare/v0.0.5...v0.0.6)

## 0.0.5 (2023-10-03)

Full Changelog: [v0.0.4...v0.0.5](https://github.com/Finch-API/finch-api-go/compare/v0.0.4...v0.0.5)

### Features

* **api:** add `/forward` endpoint and other updates ([#25](https://github.com/Finch-API/finch-api-go/issues/25)) ([f16872d](https://github.com/Finch-API/finch-api-go/commit/f16872dc5025c7c6d88673f65a1b5a14a3fa3e65))


### Bug Fixes

* prevent index out of range bug during auto-pagination ([#23](https://github.com/Finch-API/finch-api-go/issues/23)) ([24b06e2](https://github.com/Finch-API/finch-api-go/commit/24b06e23bcfcaf13d5bdeae175348b71bdd0176d))


### Chores

* **docs:** adjust some docstrings ([#26](https://github.com/Finch-API/finch-api-go/issues/26)) ([0dd63e2](https://github.com/Finch-API/finch-api-go/commit/0dd63e219897c5dce9fd26d2aa7380979c9aeb4c))
* **docs:** adjust some docstrings ([#28](https://github.com/Finch-API/finch-api-go/issues/28)) ([23fa6ec](https://github.com/Finch-API/finch-api-go/commit/23fa6ecd1e5633600590d0cea21c8f08eb1fa1f0))
* **tests:** update test examples ([#27](https://github.com/Finch-API/finch-api-go/issues/27)) ([13f64a3](https://github.com/Finch-API/finch-api-go/commit/13f64a3dd1124e7c54f7def4e96df55b41c8c26a))

## 0.0.4 (2023-09-26)

Full Changelog: [v0.0.3...v0.0.4](https://github.com/Finch-API/finch-api-go/compare/v0.0.3...v0.0.4)

### Features

* **ci:** add reviewers ([#15](https://github.com/Finch-API/finch-api-go/issues/15)) ([92f2916](https://github.com/Finch-API/finch-api-go/commit/92f2916b6be96031166746330d98063607709878))
* improve retry behavior on context deadline ([#18](https://github.com/Finch-API/finch-api-go/issues/18)) ([c1c477e](https://github.com/Finch-API/finch-api-go/commit/c1c477ed80d2578565b40eda8618701826518740))

## 0.0.4 (2023-09-25)

Full Changelog: [v0.0.3...v0.0.4](https://github.com/Finch-API/finch-api-go/compare/v0.0.3...v0.0.4)

### Features

* **ci:** add reviewers ([#15](https://github.com/Finch-API/finch-api-go/issues/15)) ([83dc2d2](https://github.com/Finch-API/finch-api-go/commit/83dc2d2969ba5199211e8087055bdb8b79e63ebd))
* improve retry behavior on context deadline ([#18](https://github.com/Finch-API/finch-api-go/issues/18)) ([6170dbc](https://github.com/Finch-API/finch-api-go/commit/6170dbce545d451301ca84d0fb49c56ea925c2bf))

## 0.0.3 (2023-09-22)

Full Changelog: [v0.0.2...v0.0.3](https://github.com/Finch-API/finch-api-go/compare/v0.0.2...v0.0.3)

### Features

* retry on 408 Request Timeout ([#7](https://github.com/Finch-API/finch-api-go/issues/7)) ([6075488](https://github.com/Finch-API/finch-api-go/commit/6075488158fc1ea2db4bf1d280a3479ad916bd79))


### Bug Fixes

* **core:** improve retry behavior and related docs ([#9](https://github.com/Finch-API/finch-api-go/issues/9)) ([7107ce5](https://github.com/Finch-API/finch-api-go/commit/7107ce5b8411fa3b44c1de961ddaab4b8f17cf24))


### Chores

* **api:** remove deprecated & unused ATS API ([#12](https://github.com/Finch-API/finch-api-go/issues/12)) ([213405d](https://github.com/Finch-API/finch-api-go/commit/213405d52af5efd4593568a245ba27432e820033))


### Documentation

* **api.md:** rename Top Level to client name ([#14](https://github.com/Finch-API/finch-api-go/issues/14)) ([3030c73](https://github.com/Finch-API/finch-api-go/commit/3030c7354f856084304a175ac637c99e0517b0f7))
* **README:** fix variable names in some examples ([#13](https://github.com/Finch-API/finch-api-go/issues/13)) ([4b23c28](https://github.com/Finch-API/finch-api-go/commit/4b23c2831725bbe854d88fb2e399dd16fa88a8b0))

## 0.0.2 (2023-09-14)

Full Changelog: [v0.0.1...v0.0.2](https://github.com/Finch-API/finch-api-go/compare/v0.0.1...v0.0.2)

### Features

* **init:** initial commit ([9f33baa](https://github.com/Finch-API/finch-api-go/commit/9f33baa96aa2259baea5cd2a5fe00c5b57d17bb2))


### Bug Fixes

* **core:** add null check to prevent segfault when canceling context ([#4](https://github.com/Finch-API/finch-api-go/issues/4)) ([39c282f](https://github.com/Finch-API/finch-api-go/commit/39c282fc067c85eb13f4aeef8a5623385bc466e4))


### Chores

* **internal:** improve reliability of cancel delay test ([#5](https://github.com/Finch-API/finch-api-go/issues/5)) ([381707d](https://github.com/Finch-API/finch-api-go/commit/381707dbc242db4653506bc4769c5193246d2645))
