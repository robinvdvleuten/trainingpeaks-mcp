# Changelog

## [0.4.0](https://github.com/robinvdvleuten/trainingpeaks-mcp/compare/v0.3.0...v0.4.0) (2026-12-29)


### Features

* **mcp:** add CRUD write tools for workouts, zones, events, and gear ([9ab163c](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/9ab163cd29103292be283923a306b6a488b25a30))

## [0.3.0](https://github.com/robinvdvleuten/trainingpeaks-mcp/compare/v0.2.0...v0.3.0) (2026-12-28)


### ⚠ BREAKING CHANGES

* switch to cookie-first auth, /mcp transport, and hardened OAuth
* **mcp:** consolidate tools with optional athleteId and cached zone methods

### Features

* **api:** add 401 retry, response caching, and HAR contract tests ([ec87534](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/ec87534618b3f152668ebbb673496415f0a5ebb4))
* **api:** return more stats per lap in workout detail data ([ee1f85b](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/ee1f85b3720fdafe561e0048d574c2401dba8f45))
* **mcp:** consolidate tools with optional athleteId and cached zone methods ([ab45672](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/ab45672a8a5153284e92b6cd2b7a98b0b6e17d20))
* **mcp:** let get_all_peaks limit the records per type ([279c0c7](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/279c0c7973291255e0cc6b4e716a5f508bc5a367))
* switch to cookie-first auth, /mcp transport, and hardened OAuth ([4bc0b5e](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/4bc0b5ea1d5cd42ccbd4e916e69672c6106f0640))


### Bug Fixes

* **api:** return NP, IF and TSS in workout detail data ([bfca7be](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/bfca7be48ae2752fd0f17f8975f40276287d0889))
* **mcp:** accept a workout without a private note ([846a4c5](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/846a4c57e2286570b500bfa8368177f36a03b337))
* **mcp:** list zone methods when TrainingPeaks fails on one ([4300c1c](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/4300c1c87f4a3a7857c30594cde40cc6ecbb4009))
* **session:** keep the renewed TrainingPeaks session cookie ([217ec84](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/217ec841bd657aa1003cb110b49e804e828dfe3f))
* use unique temp files for atomic writes ([8ef0cbc](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/8ef0cbce27fbc5484790eceff7598b9273ef6bac))


### Performance Improvements

* **api:** fetch all peaks in parallel ([f4ae1a3](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/f4ae1a3a437b2bce7b3e2c8ddafdd297ebb6a559))
* **api:** fetch analysis charts and laps in parallel ([ddd057e](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/ddd057e39d5a06b366e65da9912b75b7024a19ac))
* **cli:** warm up TrainingPeaks token in background for stdio ([3cd4887](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/3cd4887668afee07f7449cf9018a193492ae43e3))

## [0.2.0](https://github.com/robinvdvleuten/trainingpeaks-mcp/compare/v0.1.0...v0.2.0) (2026-12-24)


### Features

* **mcp:** add get_training_plans and get_training_plan ([c73d99b](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/c73d99b46f13ab321fdeaa47d827720f3b100f33))


### Bug Fixes

* **mcp:** total weekly durations in hours ([e6163da](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/e6163dae0e1dac043fc0d2051031bc580e52381e))

## 0.1.0 (2026-12-21)


### Features

* add a Cursor skill to analyze a workout ([a4f2ddb](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/a4f2ddbbb7f907178a19cfd57668ab7ef20886a2))
* add a stdio transport to the MCP server ([8686d74](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/8686d741c77474fac917b3d7a6e37db075844495))
* add a TypeScript MCP server for TrainingPeaks ([238cc14](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/238cc14df9d1e7674e70b0a5e70bdda0c9789a92))
* **api:** expose peak curves, geo bounds and time series in detail data ([655d657](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/655d6576dc8b4b6f70814a15ae4647dcd6670c03))
* **api:** include structured workout targets ([b1add25](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/b1add25aeb8eea5ce9e4c4165eb581f536c70016))
* **api:** log requests ([c945482](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/c9454827947bf09842c1367e99fa79efef5803c5))
* **api:** move workout analysis to the v2 endpoints and add read tools ([390d3c8](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/390d3c8c0fdf60be388da17fb5b907a62017cf82))
* **cli:** accept host and port as flags ([2b17563](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/2b175635bf00993c914a79aea1e1bd36ff826cf0))
* **cli:** accept the app URL as a flag ([d392dbd](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/d392dbd6056185b95ba579533fc8155f63a0dabc))
* **cli:** make the log level configurable ([42faa70](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/42faa70f15e9cfb87f341bd951bb33f90276fe06))
* **cli:** make the session file configurable ([9335493](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/9335493f4d49a9e0763f4867c6833b6cca946a4e))
* **cli:** replace the stdio transport with streamable HTTP ([4c9c775](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/4c9c7758e0a897392b3c98241e8864563670b054))
* **cli:** serve over stdio or HTTP ([265da4c](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/265da4c6426302918c59284193fb95460fe947b3))
* **mcp:** add an MCP stdio server in Go ([c06455d](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/c06455dbcdf00478fb5bc3588727bd17db1c068d))
* **mcp:** add more tools ([aa1c102](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/aa1c102d749edc40347c18d09071e90dc779ccc5))
* **mcp:** add read-only enrichments from the reference repo ([bbd06d6](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/bbd06d694ec6a8f577b5aaa5e9bc751d7a4a1164))
* **mcp:** add strength library tools and make tool names consistent ([db11a7a](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/db11a7a2c72d47ca8947525894cab9a11c63613c))
* **mcp:** add the get_weekly_summary tool ([6b5ac00](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/6b5ac0069b5e47d79a3ea2630f43df361d88f0c6))
* **mcp:** add the get_workout_analysis tool ([886f392](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/886f39201fe3b9ea3076b502883741e8fa278243))
* **mcp:** add write tools and a --read-only switch ([e2b4152](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/e2b4152e4047c534f3b0fa128f56f031504c2b57))
* **mcp:** annotate each tool with its hints ([48f7050](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/48f7050e5f7d999080a990a0e20b3b69d8601a43))
* **mcp:** expose strength workouts ([49a92cb](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/49a92cba364045eae5f465d750f3823b3e8f52ac))
* **mcp:** expose time series data in workout analysis ([7902baa](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/7902baacd6e1784d5c5bb1e963321c86ab833d95))
* **mcp:** list the athletes a coach can see in get_profile ([26763db](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/26763db47320737b389172ca8e63ceae9a882a27))
* **mcp:** log tool calls ([a97e76f](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/a97e76fe5e82424a6374c185e39363edda34e679))
* **oauth:** extend the refresh token lifetime ([262bb8e](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/262bb8e6f71669d6cc4843a45216d9178c7769f8))
* **oauth:** persist OAuth sessions across restarts ([11e71e5](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/11e71e5dbcbb3a2b9547f8cf8d9443e528f716a8))
* **oauth:** read the private key from an environment variable ([7559e31](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/7559e31f440f0e1ba4edf73c620b52b1be39a059))
* **oauth:** replace static auth with OAuth 2.0 and PKCE for ChatGPT ([3dfb85e](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/3dfb85e149e91a25f8c06eb31d4111f06934501f))
* **oauth:** support refresh tokens ([5a700ec](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/5a700ec182f038be11757769b126fb3c33c31320))
* run locally by default, require owner approval in OAuth and fetch exercises live ([f87e87d](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/f87e87d4818f334e9bbbdb6d954fdf1bfb9a2ac7))
* **server:** add a health check ([2ec8ad3](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/2ec8ad37ef831cf58467376c5ad8b61e15dafcf2))
* **server:** add a public metadata endpoint and keep the session across restarts ([5042369](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/504236977563a0eb6a31bf5d0f57c5784ec483b1))
* **server:** add an /mcp endpoint that takes TrainingPeaks credentials ([ddeac60](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/ddeac6038b1ad947786d7cdff5b62ddecc5285b3))
* **server:** allow browser-based inspectors to call the MCP server ([97ab308](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/97ab30850a557dfd7f09c165e7dc77be109be265))
* **server:** log more of the OAuth flow ([6e9f8d7](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/6e9f8d76cf687f203b580503a3d3567976816c2c))
* **server:** log requests and responses ([4405115](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/4405115c6b8590bea51dfb8b82471eb9303d281f))
* **server:** replace streamable HTTP with an SSE handler ([e951410](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/e951410043e7829c7f9c7a8997ea4e7a691717f7))
* **server:** replace the legacy SSE endpoint with streamable HTTP ([645e379](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/645e3790cbfa7acd40feadf29351ef945d3cf60a))
* **server:** require a bearer token on the MCP endpoint ([ec74be3](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/ec74be338d800586850bca88fec8fa0a4ca4491c))
* **server:** run the MCP handler in stateless mode ([8883ec8](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/8883ec813754b0ae2e6ece1b8df0d1ed958d260b))
* **session:** capture tokens from the web app's own API requests ([1cf0acf](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/1cf0acf962e8d928a1d3db7740f62993f8bc6a83))
* **session:** log the login flow ([ce99f48](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/ce99f48ebb8b7cdf66702be261c7c986e46e5f05))
* **session:** refresh tokens with the session cookie before a browser login ([543deda](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/543deda2a85dd70eb9069003f17cccb5e2efb590)), closes [#2](https://github.com/robinvdvleuten/trainingpeaks-mcp/issues/2)


### Bug Fixes

* **api:** bound response body reads ([79ac642](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/79ac64285ce6870f7754be5573950beba355cd38)), closes [#13](https://github.com/robinvdvleuten/trainingpeaks-mcp/issues/13)
* **api:** decode equipment type and distance from the right JSON keys ([7dad454](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/7dad454a2be3aaaa73524385ea483813cc6b64e7))
* **api:** decode more numeric fields that can hold decimals as floats ([a43f2ac](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/a43f2acdfbbdf9cf0d4433b71fb87c036399967b))
* **api:** decode numeric measurement fields as floats ([2b0ce23](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/2b0ce23f00dd4709ee765515ac79bd6404b4463c))
* **api:** decode the syncedTo property ([096ceea](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/096ceea9c9b7de6fc21792857c4ed62670fc318e))
* **api:** keep lap data in get_workout_detail_data ([0a14fd3](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/0a14fd3bc411b702fbef2d06a93be6c9aabcd58b))
* **api:** reject non-positive item IDs in GetLibraryItem ([b946394](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/b94639484086c83016f2f68ccc1c4b07f87285d0)), closes [#10](https://github.com/robinvdvleuten/trainingpeaks-mcp/issues/10)
* **api:** return friendly errors when workout analysis answers 404 or 401 ([c67b22e](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/c67b22ec424cdab766d9bddbe517f63295778cd2))
* **api:** stop event goals from failing to marshal ([06fc639](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/06fc6390e6038f93b98175bfff4ed0b1f271f3d7))
* **api:** use the right peaks endpoint and equipment JSON keys ([b051929](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/b051929a6d3f80fa51bf4dd833d3366ffeed1065))
* **api:** validate athleteId before calling TrainingPeaks ([0239522](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/02395228b92fcce74cca4b923d5beea7a9617e67))
* **api:** validate dates before building request paths ([32a5cd3](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/32a5cd3d64a0db98eb77ac8c08a835231a864790)), closes [#4](https://github.com/robinvdvleuten/trainingpeaks-mcp/issues/4)
* **cli:** make stdio the real default ([f754d83](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/f754d8309a43cfcd713623e118104eb66075e834))
* correct data fidelity bugs and untangle the codebase ([2c40e2a](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/2c40e2a35f4e73cef2d0bb4b40fa75895efe219e))
* **deps:** upgrade Go and vulnerable dependencies and add security workflows ([1da3ec3](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/1da3ec3a70a1436d66ce08d6270d1048b9cd3cb5))
* **docker:** add CA certificates to the image ([a93b826](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/a93b8266ce84959a555e44c9315785f55e57dae0))
* harden logins and the /mcp endpoint ([e9d5ff6](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/e9d5ff655631098b55981aff75485982223d6fe0))
* **mcp:** set the server capabilities explicitly ([4f1bced](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/4f1bceda77567f86507068bc4d456662f009fa4a))
* **mcp:** stop claude.ai and Claude Desktop from rejecting the tool list ([995cf43](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/995cf4318096aae9710b6cef0be07de937ec740b))
* **mcp:** type the input fields of the workout analysis time series ([7bba53e](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/7bba53e51df67a4aeca6ff791ac1936d8867c45f)), closes [#7](https://github.com/robinvdvleuten/trainingpeaks-mcp/issues/7)
* **oauth:** allow the Claude redirect URI ([9afb911](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/9afb911221a8e56976fde291296eb10728b7089d))
* **oauth:** correct the redirect URL of the ChatGPT connector ([361ba14](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/361ba1402ef15a80457cc959a8de33d6b61b6091))
* **oauth:** index grant sessions and prune expired ones ([abd8587](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/abd8587d5ab3c255673de60a7ebac85b723138cc)), closes [#6](https://github.com/robinvdvleuten/trainingpeaks-mcp/issues/6)
* **server:** drop CORS credentials on the SSE endpoint ([4c2defc](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/4c2defcbc8284a7be13274769f6c0b80782e593d)), closes [#3](https://github.com/robinvdvleuten/trainingpeaks-mcp/issues/3)
* **server:** log errors with their response bodies ([910959c](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/910959cc0306e8a5c694a01cead80f20de50a95b))
* **server:** update the ChatGPT OAuth flow ([281e98a](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/281e98a6516bee5da824bf6c182e6ef3ccb84086))
* **session:** connect to a running Chrome inside the container ([7209bdb](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/7209bdba465b7e2f94f35e57b22698487cdfcd23))
* **session:** get past the consent banner during login ([9ca7a22](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/9ca7a22dfde876abc0455148a59ce6557fce5bb6))
* **session:** keep the Chrome sandbox on for local logins ([a96bbb1](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/a96bbb148b8b92e98af813b6dd6b73c766c302fe)), closes [#5](https://github.com/robinvdvleuten/trainingpeaks-mcp/issues/5)
* **session:** read expires_in from the token response ([240cf6c](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/240cf6c1587f83b6c384bf8c75de48a6aa345de3))
* **session:** wait for elements instead of sleeping during login ([89a9aca](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/89a9aca39605f1158b138b70b374c382851ef5ef)), closes [#12](https://github.com/robinvdvleuten/trainingpeaks-mcp/issues/12)
* stop logging token values ([ea88346](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/ea88346de42334a690edffa3a9c678a78764208f))


### Performance Improvements

* **mcp:** fetch the weekly summary inputs concurrently ([61d9bcd](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/61d9bcd103372425edc51e6024b1c0f81e08ed2d)), closes [#9](https://github.com/robinvdvleuten/trainingpeaks-mcp/issues/9)
* **session:** launch Chrome only when a login needs it ([7623697](https://github.com/robinvdvleuten/trainingpeaks-mcp/commit/76236970efc9b135d6dcc0d24f3c0c1aba3c8780))
