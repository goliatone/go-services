# Changelog

# [0.15.3](https://github.com/goliatone/go-services/compare/v0.15.2...v0.15.3) - (2026-12-22)

## Fixes

- Stop retrying a refresh when the active credential is missing or the OAuth endpoint rejects the grant. Preserve retries for temporary provider errors, including HTTP 408, 429 and 5xx responses.
- Preserve the original OAuth error code and HTTP status even when the provider supplies a description. Keep cancelled or failed database reads distinct from a missing credential.

## Compatibility

Existing service interfaces, public error formats and dependency versions are unchanged. No database migration is required. Callers can use `errors.Is` with `core.ErrActiveCredentialNotFound` and `core.ErrOAuthInvalidGrant`, or `errors.As` with `*core.OAuthTokenError`. Custom error mappers should preserve the original cause.

# [0.15.2](https://github.com/goliatone/go-services/compare/v0.15.1...v0.15.2) - (2026-11-15)

## Fixes

- Clear the Linear issue continuation cursor when the final page is reached, so the next scan starts at the newest issues.
- Preserve opaque cursors for unfinished pages and cover repeated scans with a focused synthetic regression.

## Upgrade notes

- Consumers must discard previously stored terminal cursors. CTX handles ambiguous legacy checkpoints by restarting the scan once through its existing mirror deduplication.

# [0.15.1](https://github.com/goliatone/go-services/compare/v0.15.0...v0.15.1) - (2026-11-15)

## Fixes

- Use the GraphQL ID type for the Linear issue-filter team variable so ordinary issue imports pass schema validation.
- Cover the filter type, selected team, page limit and opaque cursor with a focused synthetic regression. Direct team lookups and mutation contracts are unchanged.

# [0.15.0](https://github.com/goliatone/go-services/compare/v0.14.0...v0.15.0) - (2026-11-15)

## Features

- Add optional `TrackerIssuePatchProvider` v1 for explicit single-field updates to ordinary Linear issues: title, full description, or native state.
- Add scoped read-only inspection, optimistic revision/value/schema checks, terminal auto-close safeguards, and one-dispatch mutation/read-back.
- Distinguish acknowledged confirmation, desired-state observation, pre-dispatch conflict, failed delivery, and unknown outcomes. Keep strict updates refused and managed publication unchanged.

## Limits

- Updates are non-atomic and may trigger native workflow behavior. Unknown outcomes require read-only recovery; execution metadata does not provide provider-side deduplication.
- Custom HTTP clients must not retry mutations or follow mutation redirects. Consumer activation remains explicit.

# [0.14.0](https://github.com/goliatone/go-services/compare/v0.13.0...v0.14.0) - (2026-11-15)

## <!-- 13 -->📦 Bumps

- Bump version: v0.14.0 ([8177adb](https://github.com/goliatone/go-services/commit/8177adb7ab93596cd904b6c7586aa15ce8c03dde))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Udpate deps ([7aa579f](https://github.com/goliatone/go-services/commit/7aa579fa033861e58e6983331344a05d98b0755d))  - (goliatone)

# [0.13.0](https://github.com/goliatone/go-services/compare/v0.12.2...v0.13.0) - (2026-11-15)

## <!-- 0 -->🚀 Features

- Add reviewed GitHub delivery evidence API and release v0.13.0 ([31fc29a](https://github.com/goliatone/go-services/commit/31fc29abbe064973866966b44da4d4fdd98888a2))  - (goliatone)

# [0.12.2](https://github.com/goliatone/go-services/compare/v0.12.1...v0.12.2) - (2026-11-15)

## <!-- 1 -->🐛 Bug Fixes

- Harden Project Status writes and release v0.12.2 ([4366862](https://github.com/goliatone/go-services/commit/4366862b1673542b7bf094d16d7f5d6112e9df4f))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.12.1 ([ac50cfb](https://github.com/goliatone/go-services/commit/ac50cfb724f9e6c73f0344121cd9539dd302cdb7))  - (goliatone)

# [0.12.1](https://github.com/goliatone/go-services/compare/v0.12.0...v0.12.1) - (2026-11-15)

## <!-- 13 -->📦 Bumps

- Bump version: v0.12.1 ([c56fe22](https://github.com/goliatone/go-services/commit/c56fe22e81a7967ed4fb5a8f1afeac25f1dc8f41))  - (goliatone)

## <!-- 16 -->➕ Add

- Providers setup ([95af401](https://github.com/goliatone/go-services/commit/95af401df38eee2ec895d9bc80998424d7112743))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.12.0 ([37ca62f](https://github.com/goliatone/go-services/commit/37ca62fbebc6c22c0c35bfaf9c74af2e2430294e))  - (goliatone)

# [0.12.0](https://github.com/goliatone/go-services/compare/v0.11.4...v0.12.0) - (2026-11-14)

## <!-- 13 -->📦 Bumps

- Bump version: v0.12.0 ([7238506](https://github.com/goliatone/go-services/commit/7238506875daaf5409ec074e631297db55ca7e6d))  - (goliatone)

## <!-- 16 -->➕ Add

- Linear publication tracker ([5a14bd2](https://github.com/goliatone/go-services/commit/5a14bd2a94eae07d31cebd091534fedd55308ca2))  - (goliatone)
- Publication tracker ([8801032](https://github.com/goliatone/go-services/commit/88010324d7a3c2bb68a119bb653b0d31e3d3bf16))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.11.4 ([08df1dc](https://github.com/goliatone/go-services/commit/08df1dc1deb576089a7aa82433d59e47569e864f))  - (goliatone)

# [0.11.4](https://github.com/goliatone/go-services/compare/v0.11.3...v0.11.4) - (2026-10-28)

## <!-- 13 -->📦 Bumps

- Bump version: v0.11.4 ([4ba0bfc](https://github.com/goliatone/go-services/commit/4ba0bfce91709f655ac828744a86322b9e43d264))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.11.3 ([35202f5](https://github.com/goliatone/go-services/commit/35202f51736a9facb89ced1b457297e47bbf2b99))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([883526c](https://github.com/goliatone/go-services/commit/883526c16f1a4b67ca097cbfe13285c1d01b5ba5))  - (goliatone)

# [0.11.3](https://github.com/goliatone/go-services/compare/v0.11.2...v0.11.3) - (2026-10-12)

## <!-- 1 -->🐛 Bug Fixes

- Slack provider ([2da87db](https://github.com/goliatone/go-services/commit/2da87dbee8c6db47ec43fc4a7b224fc4efb7de9f))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.11.3 ([7fc6a3e](https://github.com/goliatone/go-services/commit/7fc6a3e7898d768218fee2f86e920714ec212f85))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.11.2 ([eca3dd1](https://github.com/goliatone/go-services/commit/eca3dd11d1f92863ff7c5c2f4b7d4275992996c3))  - (goliatone)

# [0.11.2](https://github.com/goliatone/go-services/compare/v0.11.1...v0.11.2) - (2026-10-12)

## <!-- 1 -->🐛 Bug Fixes

- Auth handling for providers ([f83b5e8](https://github.com/goliatone/go-services/commit/f83b5e8dab7fd38647fdfb35065e48d8a42f5d0d))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.11.2 ([d1016d0](https://github.com/goliatone/go-services/commit/d1016d0e29e1eecf52dc784808cb5c863c57a6b8))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.11.1 ([2e948a8](https://github.com/goliatone/go-services/commit/2e948a8771f6f124f0335fcf1331d07cc74c41fc))  - (goliatone)

# [0.11.1](https://github.com/goliatone/go-services/compare/v0.11.0...v0.11.1) - (2026-10-12)

## <!-- 13 -->📦 Bumps

- Bump version: v0.11.1 ([354354f](https://github.com/goliatone/go-services/commit/354354f2a3d3f21fc6b70f10c03203d517bcb7f7))  - (goliatone)

## <!-- 16 -->➕ Add

- Slack provider ([d4cea79](https://github.com/goliatone/go-services/commit/d4cea79d10d4694574ee510ce2acf065aa883f43))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.11.0 ([963cd54](https://github.com/goliatone/go-services/commit/963cd54820a8ff0dc069a29908a3b06da0d4c179))  - (goliatone)

# [0.11.0](https://github.com/goliatone/go-services/compare/v0.10.3...v0.11.0) - (2026-10-11)

## <!-- 13 -->📦 Bumps

- Bump version: v0.11.0 ([932c8d3](https://github.com/goliatone/go-services/commit/932c8d348de05df6840075aff747bebb7b06124d))  - (goliatone)

## <!-- 16 -->➕ Add

- Jira imports and links ([53cef93](https://github.com/goliatone/go-services/commit/53cef932c46c21fe8c2815f3655570547ea6f023))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.10.3 ([1dac783](https://github.com/goliatone/go-services/commit/1dac7833696846b16a6cfaa5ffd617862dd97dab))  - (goliatone)

# [0.10.3](https://github.com/goliatone/go-services/compare/v0.10.2...v0.10.3) - (2026-10-11)

## <!-- 13 -->📦 Bumps

- Bump version: v0.10.3 ([5ed9c6b](https://github.com/goliatone/go-services/commit/5ed9c6bec74700dae2c6dd339821aaefc1cff265))  - (goliatone)

## <!-- 16 -->➕ Add

- Linear provider discussions ([52879f1](https://github.com/goliatone/go-services/commit/52879f13492a5af34afa479a8c8cfc923d7bc088))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.10.2 ([2e26190](https://github.com/goliatone/go-services/commit/2e26190347efd91bf65cc814b129aaac9baa6247))  - (goliatone)

# [0.10.2](https://github.com/goliatone/go-services/compare/v0.10.1...v0.10.2) - (2026-10-11)

## <!-- 1 -->🐛 Bug Fixes

- Discussion tracking ([c453fff](https://github.com/goliatone/go-services/commit/c453fff5720f1c585e094321772a36b0ffa5541c))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.10.2 ([689c8bf](https://github.com/goliatone/go-services/commit/689c8bf91a9967ae5e24b2ca5850af887dd0904d))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.10.1 ([b129976](https://github.com/goliatone/go-services/commit/b12997694eeb198d60f46c3ce09324de121acef6))  - (goliatone)

# [0.10.1](https://github.com/goliatone/go-services/compare/v0.10.0...v0.10.1) - (2026-10-11)

## <!-- 13 -->📦 Bumps

- Bump version: v0.10.1 ([2e10f74](https://github.com/goliatone/go-services/commit/2e10f748835429335002f7d3d8e9d2442f293dc9))  - (goliatone)

## <!-- 16 -->➕ Add

- Conditinal writing ([f831320](https://github.com/goliatone/go-services/commit/f8313208aeeeb786e9986599443b8d396a8a6de8))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.10.0 ([cf74d80](https://github.com/goliatone/go-services/commit/cf74d806edf0301089f51c6dc7a1531a591735d4))  - (goliatone)

# [0.10.0](https://github.com/goliatone/go-services/compare/v0.9.1...v0.10.0) - (2026-10-11)

## <!-- 13 -->📦 Bumps

- Bump version: v0.10.0 ([035b8ef](https://github.com/goliatone/go-services/commit/035b8efb8a16ad501f3846b21c28d47f59175f9a))  - (goliatone)

## <!-- 16 -->➕ Add

- Linear provider and tracker contracts ([8bcbbb7](https://github.com/goliatone/go-services/commit/8bcbbb76db635b7f94a4b0aba6c2e88ddee9a0ad))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.9.1 ([f5b2a86](https://github.com/goliatone/go-services/commit/f5b2a86d42b0b135cc240f32cd63eb1377de7b73))  - (goliatone)

# [0.9.1](https://github.com/goliatone/go-services/compare/v0.9.0...v0.9.1) - (2026-09-20)

## <!-- 1 -->🐛 Bug Fixes

- Code quality ([b18c4db](https://github.com/goliatone/go-services/commit/b18c4db9b24db47c562abf51dae3fa60520803a0))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.9.1 ([968ada4](https://github.com/goliatone/go-services/commit/968ada4a778883905d9911a42a76684f0e6e460a))  - (goliatone)

## <!-- 16 -->➕ Add

- Personal and org projects discovery ([650b627](https://github.com/goliatone/go-services/commit/650b627f166cc0d663f04d3e084d2cd81c78fa67))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.9.0 ([89c60a6](https://github.com/goliatone/go-services/commit/89c60a645f7e7d6b155840ad4153c1b7aaa10372))  - (goliatone)

# [0.9.0](https://github.com/goliatone/go-services/compare/v0.8.0...v0.9.0) - (2026-09-18)

## <!-- 13 -->📦 Bumps

- Bump version: v0.9.0 ([7fb9892](https://github.com/goliatone/go-services/commit/7fb98928b496756ecd0369b929ff603e920b893d))  - (goliatone)

## <!-- 16 -->➕ Add

- Search support ([7eb3818](https://github.com/goliatone/go-services/commit/7eb3818c12a88b2e10512da6a4adca453577d681))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.8.0 ([7c647b7](https://github.com/goliatone/go-services/commit/7c647b7984a78b852d16db7f662df5e7eeb34bd5))  - (goliatone)

# [0.8.0](https://github.com/goliatone/go-services/compare/v0.7.3...v0.8.0) - (2026-09-12)

## <!-- 1 -->🐛 Bug Fixes

- Code quality ([2cf051f](https://github.com/goliatone/go-services/commit/2cf051f5aa85b9e52c459497e89e21568ec35a82))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.8.0 ([599d1bc](https://github.com/goliatone/go-services/commit/599d1bca3982b954c815d250fd6eb76165cc2801))  - (goliatone)

## <!-- 16 -->➕ Add

- Github tracker and mutations ([12d1710](https://github.com/goliatone/go-services/commit/12d17109cbefe3834809a2a4280bd29d218c67e3))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.7.3 ([71625e8](https://github.com/goliatone/go-services/commit/71625e8f283a046a843912ddf27892d8c468ae53))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([92dfe6f](https://github.com/goliatone/go-services/commit/92dfe6f21c88f76625d1b52ded012daa431b268a))  - (goliatone)

# [0.7.3](https://github.com/goliatone/go-services/compare/v0.7.2...v0.7.3) - (2026-08-22)

## <!-- 13 -->📦 Bumps

- Bump version: v0.7.3 ([12a6d59](https://github.com/goliatone/go-services/commit/12a6d59046e61373a670e436f050af0a32faf690))  - (goliatone)

## <!-- 16 -->➕ Add

- Jira, github, linear providers ([8c5729d](https://github.com/goliatone/go-services/commit/8c5729d01fc314f8b9eda8aaaf46477549853ee1))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.7.2 ([fa2baa6](https://github.com/goliatone/go-services/commit/fa2baa6afc5d606f516ebc928aec20e8daef5a7b))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Fix linting ([02946a6](https://github.com/goliatone/go-services/commit/02946a6e046b9fa2f337cf55713ef07ce872794a))  - (goliatone)

# [0.7.2](https://github.com/goliatone/go-services/compare/v0.7.1...v0.7.2) - (2026-05-12)

## <!-- 13 -->📦 Bumps

- Bump version: v0.7.2 ([c740aa8](https://github.com/goliatone/go-services/commit/c740aa81e2d206480db8c21d14d26de42b239e53))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.7.1 ([11386ad](https://github.com/goliatone/go-services/commit/11386adb414ce0f43dede82c0b77dddd13b636a2))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([6e8c186](https://github.com/goliatone/go-services/commit/6e8c18697bfa1b68fdeacb2debe90fe3b4fe136f))  - (goliatone)

# [0.7.1](https://github.com/goliatone/go-services/compare/v0.7.0...v0.7.1) - (2026-05-12)

## <!-- 13 -->📦 Bumps

- Bump version: v0.7.1 ([b6cdc42](https://github.com/goliatone/go-services/commit/b6cdc42848d92f9898c1e6c4f5e11d728cd60adc))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.7.0 ([d6a49b4](https://github.com/goliatone/go-services/commit/d6a49b4b6617b4b3b113d3be7d79e27ef6084561))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([20320d2](https://github.com/goliatone/go-services/commit/20320d288b84ccd0ae4be5ac5efb13ce40f15104))  - (goliatone)

# [0.7.0](https://github.com/goliatone/go-services/compare/v0.6.1...v0.7.0) - (2026-05-12)

## <!-- 13 -->📦 Bumps

- Bump version: v0.7.0 ([4152493](https://github.com/goliatone/go-services/commit/4152493e4cfa830c26d801317b5c3e36d7cf38b2))  - (goliatone)

## <!-- 16 -->➕ Add

- Migration source descriptor ([4d90a24](https://github.com/goliatone/go-services/commit/4d90a24f26ef293ec147721b42aea6b81a48cb3e))  - (goliatone)
- Migration schema composition ([da02c4d](https://github.com/goliatone/go-services/commit/da02c4dc6ad4fced362f0d40f1626e32e1d3e710))  - (goliatone)
- Linter setup ([90c9973](https://github.com/goliatone/go-services/commit/90c9973ac0eb201e173e8eb34e968d1d0e4d5ee9))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update readme ([717806c](https://github.com/goliatone/go-services/commit/717806c64496eff961a5b5c879f5c66405cd3420))  - (goliatone)
- Update tasks ([62772a3](https://github.com/goliatone/go-services/commit/62772a3115c26f0074a5018c2fca25e53d5918d8))  - (goliatone)
- Update deps ([1741662](https://github.com/goliatone/go-services/commit/17416628014fec3e0176f8d1252cb04e9f9c1729))  - (goliatone)
- Code quality ([01e7568](https://github.com/goliatone/go-services/commit/01e7568a603b06c32b7c002571cebdff7a0dc1f2))  - (goliatone)
- Update tests ([d45408c](https://github.com/goliatone/go-services/commit/d45408c202fe13f336385cf03d188d549bd844e2))  - (goliatone)

# [0.6.1](https://github.com/goliatone/go-services/compare/v0.6.0...v0.6.1) - (2026-05-08)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.6.0 ([e876505](https://github.com/goliatone/go-services/commit/e876505b30122fe6147b599bae41cc3a6275940b))  - (goliatone)

## <!-- 30 -->📝 Other

- Exchange google service account assertions ([c71a464](https://github.com/goliatone/go-services/commit/c71a46417ef3aee188287142de243da48305d1c6))  - (goliatone)

# [0.6.0](https://github.com/goliatone/go-services/compare/v0.5.0...v0.6.0) - (2026-03-11)

## <!-- 13 -->📦 Bumps

- Bump version: v0.6.0 ([60bf4c5](https://github.com/goliatone/go-services/commit/60bf4c5abb48326cfd05967589f009c697752387))  - (goliatone)

## <!-- 16 -->➕ Add

- Job contract reflect latest go-job ([52393fb](https://github.com/goliatone/go-services/commit/52393fbb358a6335153f044a197f77bc79e6cae4))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.5.0 ([eeade85](https://github.com/goliatone/go-services/commit/eeade850336c47f667d6cadd458c4ad2e67a6c1f))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([9c7e0d5](https://github.com/goliatone/go-services/commit/9c7e0d5cf640184d604aafc4bb489e3edca63949))  - (goliatone)
- Update readme ([ca6d2aa](https://github.com/goliatone/go-services/commit/ca6d2aa639e3dde2354737650704544296f7cc49))  - (goliatone)
- Update deps ([8457300](https://github.com/goliatone/go-services/commit/84573007a59125eca52157850abc2cf3dc4210be))  - (goliatone)

# [0.5.0](https://github.com/goliatone/go-services/compare/v0.4.0...v0.5.0) - (2026-03-04)

## <!-- 13 -->📦 Bumps

- Bump version: v0.5.0 ([62f9807](https://github.com/goliatone/go-services/commit/62f98071c9ca086a8b3b8bc85c4704b42671940d))  - (goliatone)

## <!-- 16 -->➕ Add

- Update validation and source labels ([a831318](https://github.com/goliatone/go-services/commit/a831318f2dd03cda5bb7447fce8915033638790e))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.4.0 ([d782aa9](https://github.com/goliatone/go-services/commit/d782aa954a9828a43de6d68c165edd4c2200f403))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([ef68a60](https://github.com/goliatone/go-services/commit/ef68a600d259f8bce3ea3c264d84335c97d08250))  - (goliatone)
- Update deps ([0ca02c4](https://github.com/goliatone/go-services/commit/0ca02c411b836c16423c6791884fa3dba48706c8))  - (goliatone)
- Update tests ([9e42a1d](https://github.com/goliatone/go-services/commit/9e42a1ddbf35ccf32945f78257b2f67afad25cdd))  - (goliatone)

# [0.4.0](https://github.com/goliatone/go-services/compare/v0.3.0...v0.4.0) - (2026-02-21)

## <!-- 13 -->📦 Bumps

- Bump version: v0.4.0 ([0ef7d2e](https://github.com/goliatone/go-services/commit/0ef7d2e552de3142b71d28201776ba122f3ec45b))  - (goliatone)

## <!-- 16 -->➕ Add

- New errors to handle rich mapping ([439fee1](https://github.com/goliatone/go-services/commit/439fee14078a8405bf9447db3093c88bc75025e6))  - (goliatone)
- Rich errors mapping ([fc2af6d](https://github.com/goliatone/go-services/commit/fc2af6dec1d7c7be0fa425e385393bef47533569))  - (goliatone)
- Rich errors to shopify prov ([a4418cf](https://github.com/goliatone/go-services/commit/a4418cfd61606563a8ce7a407b8b8f4dba9d7d3b))  - (goliatone)
- Rich errors to rate limit ([fe7a98d](https://github.com/goliatone/go-services/commit/fe7a98d62fb2536ed5943c201e866d1249cddae2))  - (goliatone)
- Support embedded only shopify provider ([734f21b](https://github.com/goliatone/go-services/commit/734f21b16cbfff438267e3e1a23fc9eae5ee02b7))  - (goliatone)
- Shopify errors ([d2ff2ff](https://github.com/goliatone/go-services/commit/d2ff2ffdf604efdc960ec9dd71929a1e2238ad70))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.3.0 ([2555fa0](https://github.com/goliatone/go-services/commit/2555fa0f0d6b4cd48d7b259bc3d6445ee360c0ef))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update readme ([49c89f5](https://github.com/goliatone/go-services/commit/49c89f58aea43493ff742287bd39165f346d222a))  - (goliatone)
- Udpate tests ([0f165eb](https://github.com/goliatone/go-services/commit/0f165ebd7a1bd3802c550cf5d28eec08c6e3da4e))  - (goliatone)
- Update test ([a95dce8](https://github.com/goliatone/go-services/commit/a95dce80fc4a8cb834ceca6dd1ee07b7c3636016))  - (goliatone)

# [0.3.0](https://github.com/goliatone/go-services/compare/v0.2.0...v0.3.0) - (2026-02-20)

## <!-- 13 -->📦 Bumps

- Bump version: v0.3.0 ([1c58309](https://github.com/goliatone/go-services/commit/1c583092d3c2d4c92e9bcb9c23f67bcc4672a4b4))  - (goliatone)

## <!-- 16 -->➕ Add

- Replay ledger ([04eb98e](https://github.com/goliatone/go-services/commit/04eb98ea4060767210fc18c1b7f6e5ca1dc0f43a))  - (goliatone)
- Embedded auth service in shopify ([318fd1a](https://github.com/goliatone/go-services/commit/318fd1a071924595de34baec6bd505c9315d0abb))  - (goliatone)
- Authenticate embedded ([7bcb2f8](https://github.com/goliatone/go-services/commit/7bcb2f803b5aecda8d3a65c3da1c847fba1244f8))  - (goliatone)
- Errors for new service ([c40473f](https://github.com/goliatone/go-services/commit/c40473f22daf5dff848c737007ecae2e9172804b))  - (goliatone)
- Embedded auth implementation ([58d6314](https://github.com/goliatone/go-services/commit/58d6314f8120c1288381c0d8b18b5a0267a0422c))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.2.0 ([9a9b5ac](https://github.com/goliatone/go-services/commit/9a9b5acf27067eead6b7af1b23259532b92e25ce))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update readme ([5551d55](https://github.com/goliatone/go-services/commit/5551d550ecb460ec655b07c23e7d290fef988773))  - (goliatone)
- Update docs ([5281736](https://github.com/goliatone/go-services/commit/5281736becc057cbf2532a39ad885dbbddbae1b4))  - (goliatone)
- Update test ([16330e2](https://github.com/goliatone/go-services/commit/16330e26937435cf00fcf9af9e187dc613ca1b9f))  - (goliatone)

# [0.2.0](https://github.com/goliatone/go-services/compare/v0.1.0...v0.2.0) - (2026-02-19)

## <!-- 1 -->🐛 Bug Fixes

- Remove reflection ([865de34](https://github.com/goliatone/go-services/commit/865de3413b4dd280f86d337c373dfdf65cd682fc))  - (goliatone)
- Trim space and trim status ([4dcf6a3](https://github.com/goliatone/go-services/commit/4dcf6a3affad57543c28861a644784963813bad6))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.2.0 ([5ac0887](https://github.com/goliatone/go-services/commit/5ac088799215bb83160a7b932cf6b3a5534ec774))  - (goliatone)

## <!-- 16 -->➕ Add

- Sync job query ([1af9bf7](https://github.com/goliatone/go-services/commit/1af9bf794dae5c30ad0730ef886f73fa70a8a47c))  - (goliatone)
- Expose sync job in facade ([eef4b93](https://github.com/goliatone/go-services/commit/eef4b93ca70858d7fd8322c6299dd925307f0760))  - (goliatone)
- Sync job store ([79a7b1c](https://github.com/goliatone/go-services/commit/79a7b1cfa86abb48bec7052405795bf132e7cae6))  - (goliatone)
- Sync job errors ([982c7b0](https://github.com/goliatone/go-services/commit/982c7b03a0748238a9a01e727b8e3d0f7a1a3727))  - (goliatone)
- Command create sync job ([339d30b](https://github.com/goliatone/go-services/commit/339d30b34bbcebb70e6974152021ab984619b8fa))  - (goliatone)
- Service sync jobs ([f1e052a](https://github.com/goliatone/go-services/commit/f1e052ab212b52e2207ce23801a1ebf0049496a1))  - (goliatone)
- Service sync job ([a40e5b9](https://github.com/goliatone/go-services/commit/a40e5b95c6b857880f3b93b577cca532d1d50cbf))  - (goliatone)
- Udpate provider handlers ([ca6adf4](https://github.com/goliatone/go-services/commit/ca6adf4f29fbfadb602b8a5e2077b15089253c1c))  - (goliatone)
- Use type instead of string for status ([541ba01](https://github.com/goliatone/go-services/commit/541ba01087d8255eec575b143d37915e6992eaaa))  - (goliatone)
- Normalized auth strategy ([23443b8](https://github.com/goliatone/go-services/commit/23443b85b74e79f6f17ae2dc737ab5c618a78210))  - (goliatone)
- New auth interface ([35d2dc2](https://github.com/goliatone/go-services/commit/35d2dc2b9d16856b94e401215e73a67fc9a79f04))  - (goliatone)
- Identify binding reconciler ([410d9da](https://github.com/goliatone/go-services/commit/410d9dacede7ce4f276868904278495bbf112926))  - (goliatone)
- Redaction handler ([e7dc9d3](https://github.com/goliatone/go-services/commit/e7dc9d358fbc0c2b2899da66a2803ef9ab2f7a90))  - (goliatone)
- Sync data structure ([7a8af7a](https://github.com/goliatone/go-services/commit/7a8af7a4d6b0140ea3540070fba9f02b3b39c8c2))  - (goliatone)
- Formdata integration ([1f6517b](https://github.com/goliatone/go-services/commit/1f6517b84f6b09d1ad9310c974d92377cfcebd03))  - (goliatone)
- Mapping compiler and transforms ([faad65f](https://github.com/goliatone/go-services/commit/faad65f495f46020a30b171241d11aefb91b3463))  - (goliatone)
- Store SQL management ([895fbd4](https://github.com/goliatone/go-services/commit/895fbd4c6dba4d26874b3ed0cb64b33f3ba4ab0f))  - (goliatone)
- Migrations for form data foundation ([c72cda9](https://github.com/goliatone/go-services/commit/c72cda9bdd8631be2416c3c54b5d804d1b94a92e))  - (goliatone)
- Capability operation runtime ([8a55702](https://github.com/goliatone/go-services/commit/8a557027437191de0f5374ac6766eeb3ceed93d4))  - (goliatone)
- Integrations with saleforce and workday ([6a84b71](https://github.com/goliatone/go-services/commit/6a84b71c2a5a208d271392b53136ac268e342405))  - (goliatone)
- Transport protocol adapters ([154e0e5](https://github.com/goliatone/go-services/commit/154e0e5d26c87eb103e3346c4260b60600046f60))  - (goliatone)
- Protocol support in registry adapter ([afc73c3](https://github.com/goliatone/go-services/commit/afc73c3d24771b3cc3f75f11a3ae00cabf3fc6f1))  - (goliatone)
- Support capabilities ([fe53ec3](https://github.com/goliatone/go-services/commit/fe53ec3992c16076b42a8c875f5c4a95c7f7229c))  - (goliatone)
- Kms and secret vaults ([f398963](https://github.com/goliatone/go-services/commit/f398963282dc5eb866c1d60eedb27bccc121d1ec))  - (goliatone)
- Provider factories ([023e4b3](https://github.com/goliatone/go-services/commit/023e4b3641db0923b70bbc79ab6ad575d1b74a3c))  - (goliatone)
- Security envelope and rotation ([3849872](https://github.com/goliatone/go-services/commit/3849872368f2d51f750c2c6e87179c556fb95014))  - (goliatone)
- Aws sigv4 ([5060cfa](https://github.com/goliatone/go-services/commit/5060cfa6fd09f54ffa4d5027f340e8aa1a8abcd6))  - (goliatone)
- Webhooks support ([04b8977](https://github.com/goliatone/go-services/commit/04b897734114d654b4de306921992ba7f44a0178))  - (goliatone)
- Sigv4 ([6189256](https://github.com/goliatone/go-services/commit/61892565c1f598e53647e035b6dbee08e7189377))  - (goliatone)
- Provider google ([2915ffc](https://github.com/goliatone/go-services/commit/2915ffc7d7d3a42453a025ef44641c08e37862a0))  - (goliatone)
- Pinterest provider ([99126a4](https://github.com/goliatone/go-services/commit/99126a4e040f67c5a1d9e9378b0c1d6ce2cd1fd3))  - (goliatone)
- Shopify provider ([25b0c31](https://github.com/goliatone/go-services/commit/25b0c31afd53b7828665c4fffc4e2c0755c1e0a8))  - (goliatone)
- Meta provider ([49645ac](https://github.com/goliatone/go-services/commit/49645acd6f94d6cd5d61c445fab580fa12e0559b))  - (goliatone)
- Amazon provider ([fa7b53d](https://github.com/goliatone/go-services/commit/fa7b53df0ecb119165b7600bbe53c0cd52e287aa))  - (goliatone)
- Find by scope and external account ([2f3a96c](https://github.com/goliatone/go-services/commit/2f3a96c2a8590047225bf7d0b0b246561b018e3c))  - (goliatone)
- Callback URL resolver ([94ae728](https://github.com/goliatone/go-services/commit/94ae7284661f723f437d994bfb0a83ca44bef9bf))  - (goliatone)
- Support multiple accounts per user ([60ed441](https://github.com/goliatone/go-services/commit/60ed441c48a1e48ae67e6d1b184154fc05ea36fa))  - (goliatone)
- Profile resolver ([25aea65](https://github.com/goliatone/go-services/commit/25aea657adbd22517c225c51ea7f8dd1e56ecfac))  - (goliatone)
- Resolve id from token ([58f83c4](https://github.com/goliatone/go-services/commit/58f83c4f6ea0811a239998f879bb39e3eac41eb8))  - (goliatone)
- Common google provider utils ([d921c77](https://github.com/goliatone/go-services/commit/d921c77a5351bdd299e56e4944089f76853c43a0))  - (goliatone)
- Identity helper ([ad9dac1](https://github.com/goliatone/go-services/commit/ad9dac11fe5ce8aa084753b8039387efe5b2fe0c))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Handler mutation service definition ([22add5c](https://github.com/goliatone/go-services/commit/22add5cd0c7461406c81c5ebffd5803414f5a04f))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.1.0 ([6e9bf84](https://github.com/goliatone/go-services/commit/6e9bf84f057eead56ccfe3c4efd474822050cfc8))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update test ([ede1704](https://github.com/goliatone/go-services/commit/ede1704a6283c62cde004d7cd2888b97e3c992c9))  - (goliatone)
- Update docs ([2b806f0](https://github.com/goliatone/go-services/commit/2b806f0b10b38a35522374f227fa992b971f88fe))  - (goliatone)
- Update changelog ([058f10f](https://github.com/goliatone/go-services/commit/058f10f7f20d1b1e2b0b191ed27b36428e37efdf))  - (goliatone)

# [0.1.0](https://github.com/goliatone/go-services/tree/v0.1.0) - (2026-02-18)

## <!-- 1 -->🐛 Bug Fixes

- Oauth callback state is no longer burned on validation mismatch ([1d8c489](https://github.com/goliatone/go-services/commit/1d8c489401d837abff0ae9e41d57ddea65645bd4))  - (goliatone)
- Idenpotency key generation inlcude canonical query params ([31ae666](https://github.com/goliatone/go-services/commit/31ae666bf42b9180a4646cffdfccdce51bd875b1))  - (goliatone)
- Oauth state store bound and proactively cleaned ([cbc5d88](https://github.com/goliatone/go-services/commit/cbc5d8846f28cdf12e89f30a0fe5f8d31ed794cc))  - (goliatone)
- Service account jwt refresh support metadata provided signing key ([e113e4a](https://github.com/goliatone/go-services/commit/e113e4a2620ca40c7e7997e95c8417f2d5016f1b))  - (goliatone)
- Propagate claim delivery fail persistence errors ([2ba8a29](https://github.com/goliatone/go-services/commit/2ba8a29f2c272fa9dda3ac83c007ba6f511b8c06))  - (goliatone)
- Enforce lifecycle status in write paths ([0ff9fd1](https://github.com/goliatone/go-services/commit/0ff9fd162d81b6c710d5c789f6b0f08f3f4d1584))  - (goliatone)
- Harden oauth state generation ([8bbdaa5](https://github.com/goliatone/go-services/commit/8bbdaa560a997121c2dfee04b97c2d8f527cccd5))  - (goliatone)
- Harden redirect stricness override ([c5cf61d](https://github.com/goliatone/go-services/commit/c5cf61d30080d601e492d77c19d679fec2ea6291))  - (goliatone)
- Include require callback redirect ([39aa073](https://github.com/goliatone/go-services/commit/39aa073d704423499491769f33fd2edbd37e39b1))  - (goliatone)
- Proper token rotation ([dd27ded](https://github.com/goliatone/go-services/commit/dd27ded5bd48bc31c2fd17422409819b3966f187))  - (goliatone)
- Include signer in payload check ([ecddc15](https://github.com/goliatone/go-services/commit/ecddc15f2702695e4df77d8ee720a4255bd62526))  - (goliatone)
- Incldue callback redirect in config layer ([37230c1](https://github.com/goliatone/go-services/commit/37230c12c9d687945534a17e98eac04d6dd4d1ad))  - (goliatone)
- Return errors in dispatch ([598bb0a](https://github.com/goliatone/go-services/commit/598bb0ae7a96fa2f984cb499ddb9c8b330b998f0))  - (goliatone)
- Fix add rest body size limits ([f3b7ce6](https://github.com/goliatone/go-services/commit/f3b7ce635c9f1724ad1add8d1d1aa66917f38f72))  - (goliatone)
- Add default timeout to rest client ([df1a8d3](https://github.com/goliatone/go-services/commit/df1a8d3287b3c29e1f6bbaeeadc91d4077c3445b))  - (goliatone)
- Address reflection call in facade ([4c60ae2](https://github.com/goliatone/go-services/commit/4c60ae2daabc046580eb151d6eb6f8afb3275325))  - (goliatone)
- Go-command adapter ([327055a](https://github.com/goliatone/go-services/commit/327055a13abbb6f3d763d6be79f56bef82b277be))  - (goliatone)
- Token signing ([7dec7d9](https://github.com/goliatone/go-services/commit/7dec7d9ec3dab474b6a8da6dd7d97cbe3466f1fe))  - (goliatone)
- Dispatcher use explicit TTL ([89fce90](https://github.com/goliatone/go-services/commit/89fce90ca3cf90756cd6415a97f3f81a2995a625))  - (goliatone)
- Jwt signing ([1a16b40](https://github.com/goliatone/go-services/commit/1a16b40b7a4672c518e3e42b2dae29c034a0ff89))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.1.0 ([3bb2053](https://github.com/goliatone/go-services/commit/3bb20531552a8adee515d83228eb159ae7a8aa31))  - (goliatone)

## <!-- 16 -->➕ Add

- Credential freshness ([e1940cb](https://github.com/goliatone/go-services/commit/e1940cb861c2d2b16c0d1f193f404bc1622239f0))  - (goliatone)
- Cached rate limit state store ([a23f5d3](https://github.com/goliatone/go-services/commit/a23f5d321cb2d8567724014b7fdbc5e8b34242b3))  - (goliatone)
- Cache support for rate limit store ([d56fcd7](https://github.com/goliatone/go-services/commit/d56fcd75670c3d637f0b38624c2d91fc26b0242c))  - (goliatone)
- Rate limit state cached store ([049f0f1](https://github.com/goliatone/go-services/commit/049f0f138c37e0415328bd3493cedc9bd9fc2da1))  - (goliatone)
- Migrations for rate limit ([95ec0c1](https://github.com/goliatone/go-services/commit/95ec0c10c63eef5520d87bbbfe80e91c2e256aaa))  - (goliatone)
- Implement client creds token exchange ([99cfe98](https://github.com/goliatone/go-services/commit/99cfe98c7c0f7f36913ec515e99919b74167c2bc))  - (goliatone)
- Models for installations and rate limiting ([74aaadb](https://github.com/goliatone/go-services/commit/74aaadbb23049d7ba01afa138aec03f61988ba14))  - (goliatone)
- Default noop factory imp ([a4aa840](https://github.com/goliatone/go-services/commit/a4aa84083db2fa48a270b10792b18653308b9003))  - (goliatone)
- Secret provider support for v2 ([2cd8727](https://github.com/goliatone/go-services/commit/2cd8727d26ffde77acac5ac688accb42d1dd6231))  - (goliatone)
- New query handlers ([12bb4ff](https://github.com/goliatone/go-services/commit/12bb4ffdbd3182e43fea6274232e5db1a5365ad8))  - (goliatone)
- Manage installations ([cea9120](https://github.com/goliatone/go-services/commit/cea912023b942ecad93a3f7971d15affbf7db794))  - (goliatone)
- Transport resolvers and ratelimit policy ([694b623](https://github.com/goliatone/go-services/commit/694b623bdecc9216a62ca7c533960a768d487a75))  - (goliatone)
- Transport resolvers ([2f63938](https://github.com/goliatone/go-services/commit/2f63938fa71b197cb904e505bbffd21707e676ff))  - (goliatone)
- New errors ([1506d69](https://github.com/goliatone/go-services/commit/1506d69dacd1628092d682f8c0f353c885a65b70))  - (goliatone)
- Provider structs ([b4c0070](https://github.com/goliatone/go-services/commit/b4c0070e3354a8288e5d07cf1bdde7bf2e5290b2))  - (goliatone)
- New commands ([b7b1eec](https://github.com/goliatone/go-services/commit/b7b1eecc6daf76445fee80e39a79ed4f39522c55))  - (goliatone)
- Service installations ([f1da1fa](https://github.com/goliatone/go-services/commit/f1da1fad22472f161d87dea2042cd37b006c2c5c))  - (goliatone)
- Provider operation runtime ([fa58228](https://github.com/goliatone/go-services/commit/fa58228da9896c5333c793d0d0bacd68ad4175dd))  - (goliatone)
- Devkit providers ([d237110](https://github.com/goliatone/go-services/commit/d237110cb42b79ba5248e55f21f73d3d95aa530e))  - (goliatone)
- Store installation store ([9e1bdcb](https://github.com/goliatone/go-services/commit/9e1bdcb573e31a84a933532f9b24eefb261bbbcc))  - (goliatone)
- Rate limit state store ([85c862b](https://github.com/goliatone/go-services/commit/85c862bab09890eca9ff8a77de3a7fa5109ac0b4))  - (goliatone)
- Noop adapter transport ([b7dadcd](https://github.com/goliatone/go-services/commit/b7dadcda6d61703d9a6257348d327e0682459625))  - (goliatone)
- Extension hooks ([0e2ad9f](https://github.com/goliatone/go-services/commit/0e2ad9fc02b23bc94a35ca7add85ce40444d531f))  - (goliatone)
- Max response body bytes ([886d9c2](https://github.com/goliatone/go-services/commit/886d9c262d26f94faceb9232cfd85e20f14035c2))  - (goliatone)
- Resolve external account ID ([b72f1ce](https://github.com/goliatone/go-services/commit/b72f1ce24ee1a938206be0349ee8516bb9b8b7ca))  - (goliatone)
- Query compile checks ([05e2758](https://github.com/goliatone/go-services/commit/05e27580432423d71eebbd5fe9aa4e07ecc9d427))  - (goliatone)
- Command compile checks ([2b327ea](https://github.com/goliatone/go-services/commit/2b327ea5a65fd3a359af56880442d9a6584d24b7))  - (goliatone)
- Facade to expose comamnds and services ([aa5a408](https://github.com/goliatone/go-services/commit/aa5a4085183ce8ba54ec254e897978b561789663))  - (goliatone)
- Command implementation ([d60df2f](https://github.com/goliatone/go-services/commit/d60df2f607f8a64823fe0fe305a130cfad6e6769))  - (goliatone)
- Query implementation ([4861d54](https://github.com/goliatone/go-services/commit/4861d548aed31ca89955cbb99c4afe651c8c39d8))  - (goliatone)
- Auth to handle different service authentications ([79a5f29](https://github.com/goliatone/go-services/commit/79a5f2901179eed28acd1a3c306372bdda7a6247))  - (goliatone)
- Migrations for service credentail and grants ([7d6e80b](https://github.com/goliatone/go-services/commit/7d6e80ba220180e9144b62e69a4e187b59235c10))  - (goliatone)
- Provider baseline, production hardening ([35810e7](https://github.com/goliatone/go-services/commit/35810e76397d8276ad02687c3fc1990fbb83ad4c))  - (goliatone)
- Runtime interoperability, lifecyle projecttion ([dadbc32](https://github.com/goliatone/go-services/commit/dadbc32ca85033c8b26b11f642204089245da680))  - (goliatone)
- Subscriptions, webhooks, sync and inbound surface ([9486b49](https://github.com/goliatone/go-services/commit/9486b49a5eb165ec2ab5d804f05f7e851e247522))  - (goliatone)
- Oauth2, grants, and capability enforcement ([460c874](https://github.com/goliatone/go-services/commit/460c87423da53258ae558eab015e6db183662e5b))  - (goliatone)
- Core initial iteration ([3bfe320](https://github.com/goliatone/go-services/commit/3bfe32028fcd44659c60084112ff0ea7cae02474))  - (goliatone)
- Migrations ([267caf6](https://github.com/goliatone/go-services/commit/267caf6ced9a31b48e3f6def8410cc51dc6d7a53))  - (goliatone)
- Sql store ([7f0f806](https://github.com/goliatone/go-services/commit/7f0f8061e06ce93e4de22ad8bac9833a8ae17b45))  - (goliatone)
- Security secret provider ([88e4a7f](https://github.com/goliatone/go-services/commit/88e4a7f9be5c2fd167d1137496aca1c736e51d8a))  - (goliatone)
- Initial package structure ([10d8612](https://github.com/goliatone/go-services/commit/10d8612b9596c8ae2ce19ba7a8f31137132046a1))  - (goliatone)
- Installations package ([47a9486](https://github.com/goliatone/go-services/commit/47a948632a1e363eb54c51aca885961a67d57c97))  - (goliatone)
- Inbound package ([13847ec](https://github.com/goliatone/go-services/commit/13847ec1b1661b8e09c63a8106cc1c176fb54577))  - (goliatone)
- Auth package ([32c9728](https://github.com/goliatone/go-services/commit/32c9728e5cb6005c5387cdf65b58a5351604190e))  - (goliatone)
- Core services ([5535bf0](https://github.com/goliatone/go-services/commit/5535bf0c11d8c8bbffc5263e4220037f96f8904f))  - (goliatone)
- Adapters ([cd9af97](https://github.com/goliatone/go-services/commit/cd9af976990d7a2edaabb7f56d0c0485c52b7e26))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Rate limit store to be Repository compliant ([81e607c](https://github.com/goliatone/go-services/commit/81e607c584207baf680198f70b5f3bc026b5b195))  - (goliatone)
- Harden structural apis to handle auth ([067a290](https://github.com/goliatone/go-services/commit/067a290eeb2b522487d60d5911d40e842288dfa3))  - (goliatone)

## <!-- 30 -->📝 Other

- New commands ([0c9f085](https://github.com/goliatone/go-services/commit/0c9f08520ecf58461d72bfb2456e412e83b27869))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Udpate tests ([a4f17db](https://github.com/goliatone/go-services/commit/a4f17db1397d56451606c8d2c0dec31a27f48ac3))  - (goliatone)
- Update deps ([0fbcf13](https://github.com/goliatone/go-services/commit/0fbcf1386bf0efd5c4880fa00f34a2b0d9bca6d6))  - (goliatone)
- Update test ([ecb494a](https://github.com/goliatone/go-services/commit/ecb494a0a3c4783d30320e93725c02a76ccec16f))  - (goliatone)
- Update docs ([4a6a3b2](https://github.com/goliatone/go-services/commit/4a6a3b258a73d56b14344d2208c8fcfaccd5bdc5))  - (goliatone)
- Update tasks ([f392e29](https://github.com/goliatone/go-services/commit/f392e29375aff5028b765ee2e14edf40ce20d34a))  - (goliatone)
- Initial commit ([654b36d](https://github.com/goliatone/go-services/commit/654b36d1f22be1ea4b973f9e2f55b0b63e77faa9))  - (goliatone)


