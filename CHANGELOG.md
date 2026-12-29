# Changelog

## [0.2.73](https://github.com/basetenlabs/sandbox/compare/v0.2.72...v0.2.73) (2026-12-29)


### Bug Fixes

* **drive:** lower the blfs read cache from 128 MB to 32 MB ([#474](https://github.com/basetenlabs/sandbox/issues/474)) ([21f119b](https://github.com/basetenlabs/sandbox/commit/21f119be963abb81e5464426dd02fb7ea4a65ba7))
* **drive:** lower the blfs read cache from 128 MB to 32 MB ([#474](https://github.com/basetenlabs/sandbox/issues/474)) ([474b910](https://github.com/basetenlabs/sandbox/commit/474b9109dc24e8f8d604da49f9d7489bda6e8d73))
* **drive:** lower the blfs read cache from 128 MB to 32 MB ([#474](https://github.com/basetenlabs/sandbox/issues/474)) ([a1fa1bd](https://github.com/basetenlabs/sandbox/commit/a1fa1bdaaf2d78c8b96392c9b6a305aeaf085a8c))
* **isolation:** drop the validation port's rules once an upgrade's validation ends ([#490](https://github.com/basetenlabs/sandbox/issues/490)) ([b20a5cc](https://github.com/basetenlabs/sandbox/commit/b20a5cc7cef616c9a7c2a7ae459e17716234688b))
* **isolation:** keep the live API's rules while an upgrade validates the new binary ([#473](https://github.com/basetenlabs/sandbox/issues/473)) ([24afb37](https://github.com/basetenlabs/sandbox/commit/24afb3790fba807715e953464399b05c4d142876))
* **isolation:** refuse upgrades to releases without per-port isolation ([#494](https://github.com/basetenlabs/sandbox/issues/494)) ([f0f235f](https://github.com/basetenlabs/sandbox/commit/f0f235fe3e96586a716b5a6c259ce13981891ce1))
* **sandbox-api:** keep proxy state out of /tmp and verify it before trusting it ([#472](https://github.com/basetenlabs/sandbox/issues/472)) ([6330531](https://github.com/basetenlabs/sandbox/commit/63305318b4c23a98fac53b7ea4f0da87fc53846c))
* **sandbox-api:** pin the WireGuard peer route before the first handshake ([#482](https://github.com/basetenlabs/sandbox/issues/482)) ([bea6415](https://github.com/basetenlabs/sandbox/commit/bea64151980b60bfc25cbfff0d131599c8049048))
* **sandbox-api:** pin the WireGuard peer route before the first handshake ([#482](https://github.com/basetenlabs/sandbox/issues/482)) ([8278e1c](https://github.com/basetenlabs/sandbox/commit/8278e1cb24e894feec4b5280207d29bf13bb8cd8))
* **sandbox-api:** renew the WireGuard session before the first packet after a standby ([#479](https://github.com/basetenlabs/sandbox/issues/479)) ([a5d1eec](https://github.com/basetenlabs/sandbox/commit/a5d1eece479ad6e93e22f0cc9837e40014f88de4))
* **sandbox-api:** renew the WireGuard session before the first packet after a standby ([#479](https://github.com/basetenlabs/sandbox/issues/479)) ([15af5dd](https://github.com/basetenlabs/sandbox/commit/15af5dd1393ac5c89fe0bfac749bacef6883087a))
* **sandbox-api:** retry the first WireGuard handshake every second ([#488](https://github.com/basetenlabs/sandbox/issues/488)) ([788da86](https://github.com/basetenlabs/sandbox/commit/788da86c0b093c95870bc383c7b3d36647a4d1dc))

## [0.2.72](https://github.com/basetenlabs/sandbox/compare/v0.2.71...v0.2.72) (2026-12-21)


### Features

* **hub:** ship GNU coreutils and openssl in the node image ([03bc4bc](https://github.com/basetenlabs/sandbox/commit/03bc4bc68fe56e4ee8a592b69788d33994583d84))
* **hub:** ship GNU coreutils in the node image ([4e29670](https://github.com/basetenlabs/sandbox/commit/4e29670a5ff93c4ed0a5dcaf163d81d0b91877cd))
* **hub:** ship the openssl CLI in the node image ([944aa13](https://github.com/basetenlabs/sandbox/commit/944aa133a3ce6b90234dc00ea6932d0c393e4800))
* **process:** read any range of a process' output from GET /process/{id}/logs/raw ([#462](https://github.com/basetenlabs/sandbox/issues/462)) ([ff4e6d6](https://github.com/basetenlabs/sandbox/commit/ff4e6d6d4ea47274a0bae60c6d25521bb9ab0b7f))


### Bug Fixes

* **deps:** bump semver to 7.8.6 (GHSA-rfgr-cjwv-66j6) ([#458](https://github.com/basetenlabs/sandbox/issues/458)) ([25c2259](https://github.com/basetenlabs/sandbox/commit/25c2259ac5ce8efb478accc519bc0a9bc35472fd))
* **sandbox-api:** keep the proxy variables on the local proxy across environment reloads ([#452](https://github.com/basetenlabs/sandbox/issues/452)) ([b41417d](https://github.com/basetenlabs/sandbox/commit/b41417d95a248a791d2e9cd2c2195e5bc102564d))
* **sandbox-api:** reap orphaned processes as PID 1 ([#372](https://github.com/basetenlabs/sandbox/issues/372)) ([d40fa49](https://github.com/basetenlabs/sandbox/commit/d40fa4921888097ac5416ee15fa434a8bc2d20d9))

## [0.2.71](https://github.com/basetenlabs/sandbox/compare/v0.2.70...v0.2.71) (2026-12-15)


### Bug Fixes

* **drive:** name drive buckets after the Blaxel workspace ID ([4c2c2f4](https://github.com/basetenlabs/sandbox/commit/4c2c2f4139d26043d272f5c2c0bf0841c19ec6af))
* **drive:** name drive buckets after the Blaxel workspace ID ([c957dfc](https://github.com/basetenlabs/sandbox/commit/c957dfc462cdaac722f02ef1d4caa754169e518b))

## [0.2.70](https://github.com/basetenlabs/sandbox/compare/v0.2.69...v0.2.70) (2026-12-10)


### Features

* **filesystem:** add copy endpoint with opt-in noOverwrite ([#364](https://github.com/basetenlabs/sandbox/issues/364)) ([f677197](https://github.com/basetenlabs/sandbox/commit/f677197ae3d934bdb158b4b2e5dc82f10550f8e5))
* **filesystem:** read a whole tree with contents in one request (PM-519) ([#361](https://github.com/basetenlabs/sandbox/issues/361)) ([ef19323](https://github.com/basetenlabs/sandbox/commit/ef1932341161cef728a9b61b9addaf9e32d94ef2))
* **process:** signed webhook when a process exits (ENG-6234) ([#395](https://github.com/basetenlabs/sandbox/issues/395)) ([051edc4](https://github.com/basetenlabs/sandbox/commit/051edc411636afaeb2c6b245e7d4c1f55fa6acbe))
* **process:** wait endpoint so clients stop polling process status (ENG-6233) ([#394](https://github.com/basetenlabs/sandbox/issues/394)) ([fb2650f](https://github.com/basetenlabs/sandbox/commit/fb2650ff7f697b955236dc251cf729f650d8cee3))
* **release:** cut releases with release-please ([2689df5](https://github.com/basetenlabs/sandbox/commit/2689df590efeebbff223bcf129ba5014c23e95b6))
* **release:** cut releases with release-please ([a851076](https://github.com/basetenlabs/sandbox/commit/a851076b39f802e3ffcd00b8c74902874e367042))
* **sandbox-api:** default standby file path, and POST /standby?force=true (ENG-6011) ([#398](https://github.com/basetenlabs/sandbox/issues/398)) ([62c7a4d](https://github.com/basetenlabs/sandbox/commit/62c7a4dcd26da56e0272adffa1ba73205b8f1401))
* **sandbox-api:** POST /standby puts the sandbox in standby from inside ([#386](https://github.com/basetenlabs/sandbox/issues/386)) ([54bdeeb](https://github.com/basetenlabs/sandbox/commit/54bdeebb5f188d8075391ce255898d2a600bb64e))
* **terminal:** serve terminal sessions over HTTP streaming (SSE + POST input) ([#365](https://github.com/basetenlabs/sandbox/issues/365)) ([442ca07](https://github.com/basetenlabs/sandbox/commit/442ca076e0b974fdbd321b0c464ae40a0a6bb47c))


### Bug Fixes

* address PR review - run terminal integration tests, keep Linux-only tests off macOS ([96a4b98](https://github.com/basetenlabs/sandbox/commit/96a4b9827c0200f83bd5c25ad59a23e2d45b9fc4))
* **base-image:** ship GNU coreutils so date +%N gives nanoseconds ([#401](https://github.com/basetenlabs/sandbox/issues/401)) ([44f7104](https://github.com/basetenlabs/sandbox/commit/44f71047dce43dbb335bac554bc4e1c8b7cb84dd))
* **chromium:** make external CDP work, read BL_URL instead of rebuilding the URL (ENG-5763) ([#370](https://github.com/basetenlabs/sandbox/issues/370)) ([1fb49c2](https://github.com/basetenlabs/sandbox/commit/1fb49c2dafea023cd306c2b082f4bb2375505f94))
* **ci:** anchor the commit title pattern once ([a399886](https://github.com/basetenlabs/sandbox/commit/a3998869e0cde55b0b7e0cf7bd8c9672e00f9370))
* **codegen:** return a clear error now that Relace and Morph dropped reranking (ENG-6311, ENG-6312) ([#399](https://github.com/basetenlabs/sandbox/issues/399)) ([e949883](https://github.com/basetenlabs/sandbox/commit/e94988327e10085c5ca67b128918eabb8d8fcbe8))
* **deps:** bump fzf to 0.74.5 and ws to 8.23.1 ([#413](https://github.com/basetenlabs/sandbox/issues/413)) ([f86af15](https://github.com/basetenlabs/sandbox/commit/f86af15f73ad34d76052e85149a93ffe5a409f66))
* **deps:** bump next to 16.4.6 in onboarder-nextjs app-template ([#430](https://github.com/basetenlabs/sandbox/issues/430)) ([6a1fe0c](https://github.com/basetenlabs/sandbox/commit/6a1fe0cdb2780a712aeb4b822a6629677f493455))
* **deps:** bump tornado to 6.6.1 (GHSA-5cjw-f85j-cv6r) ([#403](https://github.com/basetenlabs/sandbox/issues/403)) ([5c9688a](https://github.com/basetenlabs/sandbox/commit/5c9688acb7e588d5923eea80e464f046d8a319d3))
* **deps:** patch next (critical), body-parser, fast-uri, nltk, tornado ([#385](https://github.com/basetenlabs/sandbox/issues/385)) ([9529811](https://github.com/basetenlabs/sandbox/commit/95298113e5eb564202356ed944914a1079c07220))
* **deps:** Pillow 13, aiohttp 3.14.4, js-yaml override (Dependabot) ([#377](https://github.com/basetenlabs/sandbox/issues/377)) ([a0ba442](https://github.com/basetenlabs/sandbox/commit/a0ba442b64791f5282066af64115eccb6ba606f5))
* **drive:** 404 on unmount of an unmounted path, 507 + cache cleanup when a mount runs out of disk ([#373](https://github.com/basetenlabs/sandbox/issues/373)) ([75bc911](https://github.com/basetenlabs/sandbox/commit/75bc91167133e025fbdec153df366c50a280b596))
* move the default scale-to-zero control file to /bl ([00fe03a](https://github.com/basetenlabs/sandbox/commit/00fe03ae8b3200ab40131f94a855b180528606e4))
* move the default scale-to-zero control file to /bl ([fa0e15b](https://github.com/basetenlabs/sandbox/commit/fa0e15b9f2804695d41316d4d473b09ca3bda71d))
* **networking:** set up WireGuard routes per address family ([#302](https://github.com/basetenlabs/sandbox/issues/302)) ([61b2768](https://github.com/basetenlabs/sandbox/commit/61b27682c6f1d96249b2b5ece40d145bb1b13485))
* **process:** create a missing working directory like docker run -w ([#405](https://github.com/basetenlabs/sandbox/issues/405)) ([b1d15de](https://github.com/basetenlabs/sandbox/commit/b1d15de917a3ff34d58e8f22bdc76c2acb70962d))
* **process:** free finished processes' output from sandbox-api memory ([#414](https://github.com/basetenlabs/sandbox/issues/414)) ([25e3555](https://github.com/basetenlabs/sandbox/commit/25e35556fdd564f199f6de57c5e245977e59fa62))
* **process:** sign exit webhooks with Baseten's header format ([1c31615](https://github.com/basetenlabs/sandbox/commit/1c316150c7ee632f97e8ecac4bc24b978c8cc119))
* **process:** stop finished processes from shrinking a running process's log cap ([#393](https://github.com/basetenlabs/sandbox/issues/393)) ([a6a0b89](https://github.com/basetenlabs/sandbox/commit/a6a0b896da177d5aa2166fd5ef9f2a7541196621))
* **process:** wake the log tailer on exit instead of sleeping 50ms ([#397](https://github.com/basetenlabs/sandbox/issues/397)) ([a717e49](https://github.com/basetenlabs/sandbox/commit/a717e49172921d513cd75d2804c4395a0efc9970))
* **release:** publish releases only with their binaries, require conventional titles ([c64bc1f](https://github.com/basetenlabs/sandbox/commit/c64bc1f8dae2ef4c1c67f07acfdf2686bc19da55))
* **sandbox-api:** exit webhook loss, startup command SIGTERM, tree byte limit, state temp file (ENG-6293) ([#396](https://github.com/basetenlabs/sandbox/issues/396)) ([15c0f59](https://github.com/basetenlabs/sandbox/commit/15c0f59cac0c1657052eb6ede0cffdd1deaee201))
* **sandbox-api:** keep UTF-8 characters whole on /terminal/ws ([#423](https://github.com/basetenlabs/sandbox/issues/423)) ([12236f6](https://github.com/basetenlabs/sandbox/commit/12236f6c997e84ab4f560c748dd2d33a9819fb1f))
* **sandbox-api:** no Sentry traces for /standby and /resume (ENG-35101) ([#443](https://github.com/basetenlabs/sandbox/issues/443)) ([99e2ff9](https://github.com/basetenlabs/sandbox/commit/99e2ff999d2d195d5e510bfe80034da036c6271e))
* **security:** restrict sandbox binary upgrade source ([#382](https://github.com/basetenlabs/sandbox/issues/382)) ([a4d5959](https://github.com/basetenlabs/sandbox/commit/a4d595939cef313854067943affc0af4ebe0d432))
* **terminal:** apply backpressure instead of dropping output for slow clients ([#389](https://github.com/basetenlabs/sandbox/issues/389)) ([fa2f448](https://github.com/basetenlabs/sandbox/commit/fa2f448ace6c4da47bb015e0f245ecd63a339f1f))
* **terminal:** give the web terminal xterm's TERM and a UTF-8 locale ([#406](https://github.com/basetenlabs/sandbox/issues/406)) ([703ea93](https://github.com/basetenlabs/sandbox/commit/703ea93165eb72a92ffa8cb144e4b2ed50dcb2f4))
* **watch:** skip ignored folders and send the response as soon as the watch is attached ([#378](https://github.com/basetenlabs/sandbox/issues/378)) ([cc7f7a6](https://github.com/basetenlabs/sandbox/commit/cc7f7a60c0f9afdea5ead9e1aaf48dc65f173889))
