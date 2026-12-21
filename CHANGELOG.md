## [4.26.13](https://github.com/dargstack/dargstack/compare/v4.26.12...v4.26.13) (2026-12-21)

### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.62.0 ([#191](https://github.com/dargstack/dargstack/issues/191)) ([a949686](https://github.com/dargstack/dargstack/commit/a9496860200818888869ed78c7721282b8de611e))

## [4.26.12](https://github.com/dargstack/dargstack/compare/v4.26.11...v4.26.12) (2026-12-19)

### Bug Fixes

* **deploy:** stop hanging on stuck swarm jobs ([#190](https://github.com/dargstack/dargstack/issues/190)) ([d9a88a4](https://github.com/dargstack/dargstack/commit/d9a88a4bb662412d619156b82dce4e96c077b70d))

## [4.26.11](https://github.com/dargstack/dargstack/compare/v4.26.10...v4.26.11) (2026-12-16)

### Bug Fixes

* **docker:** resolve dockerfile lint findings ([#189](https://github.com/dargstack/dargstack/issues/189)) ([b8d4823](https://github.com/dargstack/dargstack/commit/b8d4823e5e681ddc1f314cd8967d36e6f5970314))

## [4.26.10](https://github.com/dargstack/dargstack/compare/v4.26.9...v4.26.10) (2026-12-14)

### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.61.0 ([#188](https://github.com/dargstack/dargstack/issues/188)) ([fa9f2f8](https://github.com/dargstack/dargstack/commit/fa9f2f83c073fb51dd0598df5b272eabb76f8ac8))

## [4.26.9](https://github.com/dargstack/dargstack/compare/v4.26.8...v4.26.9) (2026-12-10)

### Bug Fixes

* **config:** rotate configs declared only in the other environment ([#187](https://github.com/dargstack/dargstack/issues/187)) ([1bba14c](https://github.com/dargstack/dargstack/commit/1bba14c166936bd8307408f82040ab07422795b5))

## [4.26.8](https://github.com/dargstack/dargstack/compare/v4.26.7...v4.26.8) (2026-12-10)

### Bug Fixes

* **config:** reuse existing derived config without warning ([#186](https://github.com/dargstack/dargstack/issues/186)) ([81121c3](https://github.com/dargstack/dargstack/commit/81121c3f13a3987c24ba2091628eb10c0a45e13e))

## [4.26.7](https://github.com/dargstack/dargstack/compare/v4.26.6...v4.26.7) (2026-12-08)

### Bug Fixes

* **prune:** report freed image space ([#185](https://github.com/dargstack/dargstack/issues/185)) ([95e62e2](https://github.com/dargstack/dargstack/commit/95e62e24652bd4ad6fc0b3abe79cc0b859b60963))

## [4.26.6](https://github.com/dargstack/dargstack/compare/v4.26.5...v4.26.6) (2026-12-07)

### Bug Fixes

* **deps:** update all non-major dependencies ([135749e](https://github.com/dargstack/dargstack/commit/135749e241e3d3b5e23e7a8015740307022b8608))

## [4.26.5](https://github.com/dargstack/dargstack/compare/v4.26.4...v4.26.5) (2026-12-07)

### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.60.0 ([#183](https://github.com/dargstack/dargstack/issues/183)) ([5d80f33](https://github.com/dargstack/dargstack/commit/5d80f33514790a56bc29311b8a2b5420317bc94a))

## [4.26.4](https://github.com/dargstack/dargstack/compare/v4.26.3...v4.26.4) (2026-11-30)

### Bug Fixes

* **deps:** update all non-major dependencies ([ec4b610](https://github.com/dargstack/dargstack/commit/ec4b610fdb91c4d0a430de90349c99871e44afba))

## [4.26.3](https://github.com/dargstack/dargstack/compare/v4.26.2...v4.26.3) (2026-11-25)

### Bug Fixes

* **deploy:** stop waiting for retries of failed job tasks ([#180](https://github.com/dargstack/dargstack/issues/180)) ([b6b4adb](https://github.com/dargstack/dargstack/commit/b6b4adb89902da534c626577286485475125b4d7))

## [4.26.2](https://github.com/dargstack/dargstack/compare/v4.26.1...v4.26.2) (2026-11-25)

### Performance Improvements

* **deploy:** create pull jobs in parallel without resolving digests ([#179](https://github.com/dargstack/dargstack/issues/179)) ([e80bf1c](https://github.com/dargstack/dargstack/commit/e80bf1c651adecd40dd350cf67fcda57184b0624))

## [4.26.1](https://github.com/dargstack/dargstack/compare/v4.26.0...v4.26.1) (2026-11-25)

### Bug Fixes

* **prune:** keep the stack's images on every node ([#178](https://github.com/dargstack/dargstack/issues/178)) ([0a4b35b](https://github.com/dargstack/dargstack/commit/0a4b35b7686a120b5ad7fc01b7c589d051e39243))

## [4.26.0](https://github.com/dargstack/dargstack/compare/v4.25.2...v4.26.0) (2026-11-25)

### Features

* **prune:** clean up every swarm node ([#177](https://github.com/dargstack/dargstack/issues/177)) ([088e2a9](https://github.com/dargstack/dargstack/commit/088e2a97f12a1ae78a4963c26b3a0f0fc385ffa5))

## [4.25.2](https://github.com/dargstack/dargstack/compare/v4.25.1...v4.25.2) (2026-11-25)

### Performance Improvements

* **deploy:** probe the registry only on dry runs ([#176](https://github.com/dargstack/dargstack/issues/176)) ([2c6809e](https://github.com/dargstack/dargstack/commit/2c6809e0b6319731dc9ec62be35fa7251c75c1d7))

## [4.25.1](https://github.com/dargstack/dargstack/compare/v4.25.0...v4.25.1) (2026-11-25)

### Bug Fixes

* **docker:** probe digest-pinned images by digest only ([#174](https://github.com/dargstack/dargstack/issues/174)) ([2f0c92f](https://github.com/dargstack/dargstack/commit/2f0c92f9f1067f5ec71a70cdf057e6913f65a000))

## [4.25.0](https://github.com/dargstack/dargstack/compare/v4.24.0...v4.25.0) (2026-11-25)

### Features

* **deploy:** pull images on every eligible swarm node before deploying ([#175](https://github.com/dargstack/dargstack/issues/175)) ([94979d5](https://github.com/dargstack/dargstack/commit/94979d5656e7ef6d16ba22bc8e3352917651d430))

## [4.24.0](https://github.com/dargstack/dargstack/compare/v4.23.0...v4.24.0) (2026-11-22)

### Features

* **cli:** add prune command ([#173](https://github.com/dargstack/dargstack/issues/173)) ([32ca156](https://github.com/dargstack/dargstack/commit/32ca1563807685b02e1409c135bbb654dad65ff2))

## [4.23.0](https://github.com/dargstack/dargstack/compare/v4.22.4...v4.23.0) (2026-11-12)

### Features

* **deploy:** hint at --offline on dirty production stack ([#171](https://github.com/dargstack/dargstack/issues/171)) ([044c165](https://github.com/dargstack/dargstack/commit/044c16569f21e83a306a8112d6147bc3ca147a38))

## [4.22.4](https://github.com/dargstack/dargstack/compare/v4.22.3...v4.22.4) (2026-11-05)

### Bug Fixes

* **compose:** parse yaml 1.2 so unquoted yes, no, on and off stay strings ([#168](https://github.com/dargstack/dargstack/issues/168)) ([68004bc](https://github.com/dargstack/dargstack/commit/68004bc4fe4e86547e7a56d1e035058712400d97))

## [4.22.3](https://github.com/dargstack/dargstack/compare/v4.22.2...v4.22.3) (2026-11-05)

### Bug Fixes

* **deps:** migrate go.yaml.in/yaml from v3 to v4 ([#167](https://github.com/dargstack/dargstack/issues/167)) ([5d1bda4](https://github.com/dargstack/dargstack/commit/5d1bda4319accf877ccb6153e7c4de8d3e573af1))

## [4.22.2](https://github.com/dargstack/dargstack/compare/v4.22.1...v4.22.2) (2026-11-01)

### Bug Fixes

* **tls:** announce the mkcert CA installation ([#165](https://github.com/dargstack/dargstack/issues/165)) ([f7ad27c](https://github.com/dargstack/dargstack/commit/f7ad27cae4e76e4ad99282eb71aabd48d8d7acff))

## [4.22.1](https://github.com/dargstack/dargstack/compare/v4.22.0...v4.22.1) (2026-10-28)

### Bug Fixes

* **initialize:** make production hello overlay deployable ([#163](https://github.com/dargstack/dargstack/issues/163)) ([ef59c15](https://github.com/dargstack/dargstack/commit/ef59c15d13c167bbe40d79db671d0286900fbeab))

## [4.22.0](https://github.com/dargstack/dargstack/compare/v4.21.3...v4.22.0) (2026-10-28)

### Features

* **initialize:** serve hello over https through traefik ([#162](https://github.com/dargstack/dargstack/issues/162)) ([5d06105](https://github.com/dargstack/dargstack/commit/5d061053ccc262d32bd05de510694983c507efcd))

## [4.21.3](https://github.com/dargstack/dargstack/compare/v4.21.2...v4.21.3) (2026-10-28)

### Bug Fixes

* **docker:** connect the sdk client to the cli context's endpoint ([#161](https://github.com/dargstack/dargstack/issues/161)) ([39d0823](https://github.com/dargstack/dargstack/commit/39d0823e91a8c47264219d17bfe61a57163f88b9))
* **initialize:** name hello runtime stage development ([#160](https://github.com/dargstack/dargstack/issues/160)) ([5e1322e](https://github.com/dargstack/dargstack/commit/5e1322e9b365b06977c535b1bcea9816d96d728f))

## [4.21.2](https://github.com/dargstack/dargstack/compare/v4.21.1...v4.21.2) (2026-10-28)

### Bug Fixes

* rename shared config definitions and fail on undefined service references ([#159](https://github.com/dargstack/dargstack/issues/159)) ([8071292](https://github.com/dargstack/dargstack/commit/80712923c7220467d5cd93f2f2c244e374d1432c))

## [4.21.1](https://github.com/dargstack/dargstack/compare/v4.21.0...v4.21.1) (2026-10-28)

### Bug Fixes

* **compose:** rename config references following a long-form list item ([#157](https://github.com/dargstack/dargstack/issues/157)) ([25a9597](https://github.com/dargstack/dargstack/commit/25a959715fa03a46eff22dc829b4f7ead4da1196))

## [4.21.0](https://github.com/dargstack/dargstack/compare/v4.20.2...v4.21.0) (2026-10-28)

### Features

* **configs:** content hash suffix convention for file based configs ([#155](https://github.com/dargstack/dargstack/issues/155)) ([6b554bb](https://github.com/dargstack/dargstack/commit/6b554bbd3a10f6ab31707f996c7a7762257aab84))

## [4.20.2](https://github.com/dargstack/dargstack/compare/v4.20.1...v4.20.2) (2026-10-28)

### Bug Fixes

* **skill:** correct file locations and add missing agent-skill coverage ([#154](https://github.com/dargstack/dargstack/issues/154)) ([4510d5e](https://github.com/dargstack/dargstack/commit/4510d5ec0eeea61b0c2a07402fa9b4da7df22e47))

## [4.20.1](https://github.com/dargstack/dargstack/compare/v4.20.0...v4.20.1) (2026-10-24)

### Bug Fixes

* **compose:** keep paths of plain file-based configs ([#149](https://github.com/dargstack/dargstack/issues/149)) ([5882fb6](https://github.com/dargstack/dargstack/commit/5882fb6ff45c99db7f4bc3233466a3e100acf608))
* **deploy:** accept missing files of secrets a dry run would generate ([#150](https://github.com/dargstack/dargstack/issues/150)) ([f213bc7](https://github.com/dargstack/dargstack/commit/f213bc795d91df8561b76d55a889ca52679efc1e))
* **deploy:** skip spinners without an interactive terminal ([#151](https://github.com/dargstack/dargstack/issues/151)) ([e049368](https://github.com/dargstack/dargstack/commit/e0493682ab1a8eb7fa1dbf8e4cb8ecd51b1e92c7))

## [4.20.0](https://github.com/dargstack/dargstack/compare/v4.19.0...v4.20.0) (2026-10-22)

### Features

* **compose:** resolve relative env_file paths ([#143](https://github.com/dargstack/dargstack/issues/143)) ([c35af52](https://github.com/dargstack/dargstack/commit/c35af52018d18430c47a1057d5e80ae57f9a8d2d))

## [4.19.0](https://github.com/dargstack/dargstack/compare/v4.18.0...v4.19.0) (2026-09-07)

### Features

* **update:** ask what to do when a new version is available ([#140](https://github.com/dargstack/dargstack/issues/140)) ([151b6d1](https://github.com/dargstack/dargstack/commit/151b6d14b7f47ffc07276d5b42c3599be6d0fc98))

## [4.18.0](https://github.com/dargstack/dargstack/compare/v4.17.0...v4.18.0) (2026-09-04)

### Features

* **update:** request sudo when self-update needs a root-owned directory ([#139](https://github.com/dargstack/dargstack/issues/139)) ([fdf6b7c](https://github.com/dargstack/dargstack/commit/fdf6b7cb651874ee8e55b042937884d22c108a0f))

## [4.17.0](https://github.com/dargstack/dargstack/compare/v4.16.0...v4.17.0) (2026-09-03)

### Features

* **secret:** add basic_auth secret type ([#138](https://github.com/dargstack/dargstack/issues/138)) ([7944890](https://github.com/dargstack/dargstack/commit/7944890275bc1f4d4d4884a14d2e3a640d23f62c))

## [4.16.0](https://github.com/dargstack/dargstack/compare/v4.15.0...v4.16.0) (2026-09-03)

### Features

* **deploy:** run real checks under deploy --dry-run ([#137](https://github.com/dargstack/dargstack/issues/137)) ([bb6dc58](https://github.com/dargstack/dargstack/commit/bb6dc58c68543255456dc50ce0272d8b9dcfddec))

## [4.15.0](https://github.com/dargstack/dargstack/compare/v4.14.1...v4.15.0) (2026-09-03)

### Features

* **deploy:** validate compose output via docker compose config ([#134](https://github.com/dargstack/dargstack/issues/134)) ([a608d52](https://github.com/dargstack/dargstack/commit/a608d52d80ab91873af6a2aa7784b9288792728e))

### Bug Fixes

* **docker:** skip registry manifest check for images already present locally ([#135](https://github.com/dargstack/dargstack/issues/135)) ([beb0a32](https://github.com/dargstack/dargstack/commit/beb0a3211658d248324cfd762a2b80fe00f0d7a2))

## [4.14.1](https://github.com/dargstack/dargstack/compare/v4.14.0...v4.14.1) (2026-08-24)

### Bug Fixes

* **deploy:** use semver precedence when resolving latest git tag ([#133](https://github.com/dargstack/dargstack/issues/133)) ([38b0fc7](https://github.com/dargstack/dargstack/commit/38b0fc7f4e01f4f0958470b9255cc3adb0215ddb))

## [4.14.0](https://github.com/dargstack/dargstack/compare/v4.13.6...v4.14.0) (2026-08-24)

### Features

* **cli:** fall back to DARGSTACK_ENVIRONMENT when --environment is unset ([#132](https://github.com/dargstack/dargstack/issues/132)) ([8f9d6eb](https://github.com/dargstack/dargstack/commit/8f9d6ebdcc23bbbe91456572380408492cb93579))

## [4.13.6](https://github.com/dargstack/dargstack/compare/v4.13.5...v4.13.6) (2026-08-23)

### Bug Fixes

* **deploy:** wait for targeted service removal before redeploying ([#130](https://github.com/dargstack/dargstack/issues/130)) ([c1e0a76](https://github.com/dargstack/dargstack/commit/c1e0a7600cd7eb30cf232a358e44b6b00f0cf722))

## [4.13.5](https://github.com/dargstack/dargstack/compare/v4.13.4...v4.13.5) (2026-08-23)

### Bug Fixes

* **deploy:** scope volume cleanup to the active profile ([#129](https://github.com/dargstack/dargstack/issues/129)) ([09bed9d](https://github.com/dargstack/dargstack/commit/09bed9d120a7cac62877d5690b3cd680d124562a))

## [4.13.4](https://github.com/dargstack/dargstack/compare/v4.13.3...v4.13.4) (2026-08-19)

### Bug Fixes

* **logger:** gate colored output on TTY detection via lipgloss.Fprintln ([#125](https://github.com/dargstack/dargstack/issues/125)) ([5c47b91](https://github.com/dargstack/dargstack/commit/5c47b917a766720505a6559bce7fae8a99a96b5b))
* **resource:** strip dev-only marker from generated documentation ([#126](https://github.com/dargstack/dargstack/issues/126)) ([9700553](https://github.com/dargstack/dargstack/commit/9700553f5a3205c199ed8a4e15f461996c4f4a20))

## [4.13.3](https://github.com/dargstack/dargstack/compare/v4.13.2...v4.13.3) (2026-08-19)

### Bug Fixes

* **git:** resolve siblings relative to the main worktree checkout ([#124](https://github.com/dargstack/dargstack/issues/124)) ([117d89f](https://github.com/dargstack/dargstack/commit/117d89f3e0ca906e044b283e9ebd43bb8ee9731f))

## [4.13.2](https://github.com/dargstack/dargstack/compare/v4.13.1...v4.13.2) (2026-08-19)

### Bug Fixes

* **deploy:** list missing env vars and fix pluralization ([#123](https://github.com/dargstack/dargstack/issues/123)) ([370fa67](https://github.com/dargstack/dargstack/commit/370fa6703d0542fa866ad6cd54b1735a64826d72))

## [4.13.1](https://github.com/dargstack/dargstack/compare/v4.13.0...v4.13.1) (2026-08-19)

### Bug Fixes

* **compose:** drop dangling x-dargstack.configs entries when filtering services ([#122](https://github.com/dargstack/dargstack/issues/122)) ([2e1f940](https://github.com/dargstack/dargstack/commit/2e1f940448633af50d6424735c00ac15995925bf))

## [4.13.0](https://github.com/dargstack/dargstack/compare/v4.12.3...v4.13.0) (2026-08-14)

## [4.12.3](https://github.com/dargstack/dargstack/compare/v4.12.2...v4.12.3) (2026-08-12)

## [4.12.2](https://github.com/dargstack/dargstack/compare/v4.12.1...v4.12.2) (2026-08-12)

## [4.12.1](https://github.com/dargstack/dargstack/compare/v4.12.0...v4.12.1) (2026-08-07)

## [4.12.0](https://github.com/dargstack/dargstack/compare/v4.11.0...v4.12.0) (2026-07-29)

## [4.11.0](https://github.com/dargstack/dargstack/compare/v4.10.0...v4.11.0) (2026-07-29)

## [4.10.0](https://github.com/dargstack/dargstack/compare/v4.9.4...v4.10.0) (2026-07-27)

## [4.9.4](https://github.com/dargstack/dargstack/compare/v4.9.3...v4.9.4) (2026-07-27)

## [4.9.3](https://github.com/dargstack/dargstack/compare/v4.9.2...v4.9.3) (2026-07-27)

## [4.9.2](https://github.com/dargstack/dargstack/compare/v4.9.1...v4.9.2) (2026-07-27)

## [4.9.1](https://github.com/dargstack/dargstack/compare/v4.9.0...v4.9.1) (2026-07-27)

## [4.9.0](https://github.com/dargstack/dargstack/compare/v4.8.0...v4.9.0) (2026-07-23)

## [4.8.0](https://github.com/dargstack/dargstack/compare/v4.7.4...v4.8.0) (2026-07-23)

## [4.7.4](https://github.com/dargstack/dargstack/compare/v4.7.3...v4.7.4) (2026-07-23)

## [4.7.3](https://github.com/dargstack/dargstack/compare/v4.7.2...v4.7.3) (2026-07-22)

## [4.7.2](https://github.com/dargstack/dargstack/compare/v4.7.1...v4.7.2) (2026-07-22)

## [4.7.1](https://github.com/dargstack/dargstack/compare/v4.7.0...v4.7.1) (2026-07-20)

## [4.7.0](https://github.com/dargstack/dargstack/compare/v4.6.0...v4.7.0) (2026-07-16)

## [4.6.0](https://github.com/dargstack/dargstack/compare/v4.5.1...v4.6.0) (2026-07-16)

## [4.5.1](https://github.com/dargstack/dargstack/compare/v4.5.0...v4.5.1) (2026-07-14)

## [4.5.0](https://github.com/dargstack/dargstack/compare/v4.4.0...v4.5.0) (2026-07-14)

## [4.4.0](https://github.com/dargstack/dargstack/compare/v4.3.0...v4.4.0) (2026-07-14)

## [4.3.0](https://github.com/dargstack/dargstack/compare/v4.2.0...v4.3.0) (2026-07-14)

## [4.2.0](https://github.com/dargstack/dargstack/compare/v4.1.1...v4.2.0) (2026-07-14)

## [4.1.1](https://github.com/dargstack/dargstack/compare/v4.1.0...v4.1.1) (2026-07-14)

## [4.1.0](https://github.com/dargstack/dargstack/compare/v4.0.1...v4.1.0) (2026-07-14)

## [4.0.1](https://github.com/dargstack/dargstack/compare/v4.0.0...v4.0.1) (2026-07-13)

## [4.0.0](https://github.com/dargstack/dargstack/compare/v3.0.0...v4.0.0) (2026-07-13)

## [4.0.0-beta.16](https://github.com/dargstack/dargstack/compare/v4.0.0-beta.15...v4.0.0-beta.16) (2026-07-12)

## [4.0.0-beta.15](https://github.com/dargstack/dargstack/compare/v4.0.0-beta.14...v4.0.0-beta.15) (2026-07-12)

## [4.0.0-beta.14](https://github.com/dargstack/dargstack/compare/v4.0.0-beta.13...v4.0.0-beta.14) (2026-07-12)

## [4.0.0-beta.13](https://github.com/dargstack/dargstack/compare/v4.0.0-beta.12...v4.0.0-beta.13) (2026-07-12)

## [4.0.0-beta.12](https://github.com/dargstack/dargstack/compare/v4.0.0-beta.11...v4.0.0-beta.12) (2026-07-11)

## [4.0.0-beta.11](https://github.com/dargstack/dargstack/compare/v4.0.0-beta.10...v4.0.0-beta.11) (2026-07-10)

## [4.0.0-beta.10](https://github.com/dargstack/dargstack/compare/v4.0.0-beta.9...v4.0.0-beta.10) (2026-07-10)

## [4.0.0-beta.9](https://github.com/dargstack/dargstack/compare/v4.0.0-beta.8...v4.0.0-beta.9) (2026-04-04)

### Features

* **deploy:** check image access before deployment ([ae71d18](https://github.com/dargstack/dargstack/commit/ae71d18d545ee2ad7ffff2607f39e3d7f7d313e2))
* **deploy:** drop pre-pulling in favor of validation ([2d2fe6e](https://github.com/dargstack/dargstack/commit/2d2fe6e46f89175b6ce90650197745ab6b21b363))
* **validate:** beautify output ([b86d226](https://github.com/dargstack/dargstack/commit/b86d226cb00bbe8d1e2877c107e1928f519240e1))

### Bug Fixes

* **validate:** apply development only comments ([f814942](https://github.com/dargstack/dargstack/commit/f814942b98a11c8899927a106f0db9a08fc61fc1))
* **validate:** only check for any update configuration to be set ([508bba9](https://github.com/dargstack/dargstack/commit/508bba96e9d8eb1a3e646a6838fd6f9bf398478b))

## [4.0.0-beta.8](https://github.com/dargstack/dargstack/compare/v4.0.0-beta.7...v4.0.0-beta.8) (2026-03-16)

### ⚠ BREAKING CHANGES

* **cli:** add secret command

### Features

* **cli:** add secret command ([9884c35](https://github.com/dargstack/dargstack/commit/9884c35b76777a6ae01600c4f0a58329504a449c))
* **secret:** add key types and sizes ([ed2e74b](https://github.com/dargstack/dargstack/commit/ed2e74b4ff50eaaa979ca55544c1ff222898bcbc))

## [4.0.0-beta.7](https://github.com/dargstack/dargstack/compare/v4.0.0-beta.6...v4.0.0-beta.7) (2026-03-13)

### ⚠ BREAKING CHANGES

* **certify:** restructure configuration category

### Features

* **certify:** restructure configuration category ([1e6a88d](https://github.com/dargstack/dargstack/commit/1e6a88dcf4928415c7f8645bbe89f88c89e7d8a2))
* **cli:** add parameter shorthands ([d6a7295](https://github.com/dargstack/dargstack/commit/d6a72955a50dae5f02f01c6dd07e5a3168165966))
* **deploy:** allow to deploy all services in any case ([4925771](https://github.com/dargstack/dargstack/commit/4925771cd9128d09d4990505e309e2b03617495e))
* **deploy:** point out more set options ([5c0d4d4](https://github.com/dargstack/dargstack/commit/5c0d4d42196bebd487e0a5f35447afcb71d8d3b1))
* **initialize:** lock development domain ([fb1f4c6](https://github.com/dargstack/dargstack/commit/fb1f4c67b430ef374524a411ab954dd80fede258))
* rename secrets and volume examples ([5e53fc2](https://github.com/dargstack/dargstack/commit/5e53fc2f5b1429162af0faba330fc43bc3a2e16a))

### Bug Fixes

* **certify:** use development domain ([d0e5cdd](https://github.com/dargstack/dargstack/commit/d0e5cddc024ddfab939de44b53be287d865da439))
* **deploy:** override any selection on all ([5f29728](https://github.com/dargstack/dargstack/commit/5f29728b47ffd472ada1fdcf354f39fdb43ed26e))

## [4.0.0-beta.6](https://github.com/dargstack/dargstack/compare/v4.0.0-beta.5...v4.0.0-beta.6) (2026-03-13)

### Features

* **deploy:** add parameter shorthand for production ([afb76e2](https://github.com/dargstack/dargstack/commit/afb76e20676d434cb942848cacade221c998fe94))
* **deploy:** add redeploy ([ae60167](https://github.com/dargstack/dargstack/commit/ae6016702906f6534d1387c99df3b111b46a92e7))
* **deploy:** list removed volumes ([68016ab](https://github.com/dargstack/dargstack/commit/68016abe45de4c4d3f7f7b539ca862c782958bc2))
* **exec:** explain sudo prompt ([ae92290](https://github.com/dargstack/dargstack/commit/ae922901021e03aa61b8bca7b666e2ea143c80b2))
* **initialize:** include example service ([9f8cefe](https://github.com/dargstack/dargstack/commit/9f8cefe8a33b2344109cf0414992700ad207c2f1))

### Bug Fixes

* **deploy:** correct environment variable loading ([07468d5](https://github.com/dargstack/dargstack/commit/07468d57f6ec965d4dfc2ec45b6bdeb07ce4b98d))
* **exec:** preserve environment variables for sudo ([83c8d8b](https://github.com/dargstack/dargstack/commit/83c8d8bf5cddd27fa1acd1d86f1ae0d910d0944a))
* **exec:** refresh sudo ([ed657e0](https://github.com/dargstack/dargstack/commit/ed657e0e1ae1685081dba2693407b8339391f40b))
* **stack:** wait for full removal ([7319ad0](https://github.com/dargstack/dargstack/commit/7319ad02e99e5ce8ccc760d96aa72add930066cf))

## [4.0.0-beta.5](https://github.com/dargstack/dargstack/compare/v4.0.0-beta.4...v4.0.0-beta.5) (2026-03-11)

### Bug Fixes

* **version:** fall back to build info ([86c05a0](https://github.com/dargstack/dargstack/commit/86c05a06e3af1af0d63953899fb97730a9fb93cd))

## [4.0.0-beta.4](https://github.com/dargstack/dargstack/compare/v4.0.0-beta.3...v4.0.0-beta.4) (2026-03-11)

### Bug Fixes

* **go:** add v4 path suffix ([60c23a9](https://github.com/dargstack/dargstack/commit/60c23a9d61313ab881f29fe3b073921353e79ae1))

## [4.0.0-beta.3](https://github.com/dargstack/dargstack/compare/v4.0.0-beta.2...v4.0.0-beta.3) (2026-03-11)

### Bug Fixes

* **ci:** drop deprecated goreleaser properties ([7af5ee4](https://github.com/dargstack/dargstack/commit/7af5ee475646a5e8717d7f96d6545fac8d17bfa2))

## [4.0.0-beta.2](https://github.com/dargstack/dargstack/compare/v4.0.0-beta.1...v4.0.0-beta.2) (2026-03-11)

### Bug Fixes

* **release:** use semantic release over tag workflow ([41dfaa8](https://github.com/dargstack/dargstack/commit/41dfaa84f674a4e68fc74dc24238fdbad8661230))

## [4.0.0-beta.1](https://github.com/dargstack/dargstack/compare/v3.0.0...v4.0.0-beta.1) (2026-03-11)

### ⚠ BREAKING CHANGES

* drop v3

### Features

* add audit log for deployment tracking ([31a6ed8](https://github.com/dargstack/dargstack/commit/31a6ed8f85bdf1c6d1250b4f13e598634f98426a))
* add build, certify, inspect, update, and document commands ([62f58bb](https://github.com/dargstack/dargstack/commit/62f58bb050b53d60e2016b7d9b35e05c6b60bab2))
* add CLI root command with shared flags and helpers ([edaf55b](https://github.com/dargstack/dargstack/commit/edaf55b8d4d35b6c008c48fc9493fdee73ae7b3e))
* add compose file merging with spruce and path resolution ([f50f456](https://github.com/dargstack/dargstack/commit/f50f4564ca948f900ad32a9148c1ae040d3c5622))
* add compose profile and service filtering ([c04a441](https://github.com/dargstack/dargstack/commit/c04a4417a81792d43d2c8fc3438359940248f875))
* add config and stack directory detection ([200a7d3](https://github.com/dargstack/dargstack/commit/200a7d32987f33904fd9a98ba074cae3a61e0d99))
* add deploy command with secret setup, profiles, and dry-run support ([9f910bf](https://github.com/dargstack/dargstack/commit/9f910bf791dae83bfc3e3f3ec4dfe9830c5c2862))
* add docgen tool and auto-generated CLI reference docs ([69cc61e](https://github.com/dargstack/dargstack/commit/69cc61e46c7c09f1216492667e099a056c926f6b))
* add docker client, executor, swarm, and stack management ([1ae2894](https://github.com/dargstack/dargstack/commit/1ae28942abc7b993e4d45f9cbaf10cfd91c3760f))
* add init command to scaffold a new dargstack project ([758e3f5](https://github.com/dargstack/dargstack/commit/758e3f5898cdc39f8f5d3bcc0c9e70afaa6df13f))
* add interactive terminal prompt helpers ([e070672](https://github.com/dargstack/dargstack/commit/e0706724e3533dfbe95ce631ac27eaf332123ac3))
* add remove command with targeted service and volume removal ([2998296](https://github.com/dargstack/dargstack/commit/29982963316cd92fef391672de6cc4955b11b395))
* add resource validation and documentation generation ([0c4f8c2](https://github.com/dargstack/dargstack/commit/0c4f8c2707057af81d295d5834ef2d9820599a9c))
* add secret templating, generation, and topological resolution ([a486dd8](https://github.com/dargstack/dargstack/commit/a486dd880fcb0b8fff5eb1d2965a3d9ca74bd08c))
* add self-update mechanism via GitHub releases ([c2f5617](https://github.com/dargstack/dargstack/commit/c2f5617fe87d236bc8c0049ca7af3b4002403f1c))
* add TLS certificate retrieval and management ([1d57a1d](https://github.com/dargstack/dargstack/commit/1d57a1d56a8a4213757ee25b36df7067854b6c2d))
* add validate command for compose config verification ([962ad43](https://github.com/dargstack/dargstack/commit/962ad43a110ed9b75f947fe560b7bd13829e0a7d))
* drop v3 ([373106a](https://github.com/dargstack/dargstack/commit/373106aa21f70fe9e06123a9be1f6170f1717cea))

### Bug Fixes

* implement feedback ([d120968](https://github.com/dargstack/dargstack/commit/d12096880ffdb917524f756bbc51957ac5dacbfa))

## [3.0.0](https://github.com/dargstack/dargstack/compare/2.5.1...3.0.0) (2025-12-07)

### ⚠ BREAKING CHANGES

* **deploy:** switch domain to `app.localhost` for development
* **git:** switch from master to main

### Features

* **deploy:** switch domain to `app.localhost` for development ([91440cb](https://github.com/dargstack/dargstack/commit/91440cbb198b938c1aa9906c88a40199e4d77f13))
* **git:** switch from master to main ([9d10c10](https://github.com/dargstack/dargstack/commit/9d10c10f9c12f6f4619c270327fae56f3ce4f724))

## [2.5.1](https://github.com/dargstack/dargstack/compare/2.5.0...2.5.1) (2025-03-19)


### Bug Fixes

* **configuration:** include in sparse checkout ([1899ac5](https://github.com/dargstack/dargstack/commit/1899ac5c5cb9889ed665069e3b98580338ade75c))

# [2.5.0](https://github.com/dargstack/dargstack/compare/2.4.1...2.5.0) (2025-03-18)


### Features

* add configuration support ([ac43b10](https://github.com/dargstack/dargstack/commit/ac43b10ce477d0948fe57c64a005b7162c61a2c7))

## [2.4.1](https://github.com/dargstack/dargstack/compare/2.4.0...2.4.1) (2025-03-18)


### Bug Fixes

* improve unset third party secret clarity ([27e9e2e](https://github.com/dargstack/dargstack/commit/27e9e2e0c79c907d3b6fd10324add713e26ebaf5))

# [2.4.0](https://github.com/dargstack/dargstack/compare/2.3.0...2.4.0) (2025-03-18)


### Features

* warn for unset third party secrets ([09dc452](https://github.com/dargstack/dargstack/commit/09dc45290615ccc409bfc5ddcecb8220682852fe))

# [2.3.0](https://github.com/dargstack/dargstack/compare/2.2.3...2.3.0) (2025-03-11)


### Features

* allow deploy only from stack directory ([c84690a](https://github.com/dargstack/dargstack/commit/c84690af17c027a7ec4d1361fe59a569a8c324a0))
* change name casing ([13dc886](https://github.com/dargstack/dargstack/commit/13dc886010d7106343d746b66926655ccf7117f7))

## [2.2.3](https://github.com/dargstack/dargstack/compare/2.2.2...2.2.3) (2025-02-05)


### Bug Fixes

* allow space in environment file variables ([bfea172](https://github.com/dargstack/dargstack/commit/bfea1728fee14944fab2ee68418d35609ee6519d))

## [2.2.2](https://github.com/dargstack/dargstack/compare/2.2.1...2.2.2) (2024-09-15)


### Bug Fixes

* **options:** correct advertise address typo ([db396b1](https://github.com/dargstack/dargstack/commit/db396b19c866c160615190f475141f10207fba69))

## [2.2.1](https://github.com/dargstack/dargstack/compare/2.2.0...2.2.1) (2023-03-27)


### Bug Fixes

* use ghcr.io registry ([f94a8b2](https://github.com/dargstack/dargstack/commit/f94a8b26644367258b09f4ae6ce974781dc6522c))

# [2.2.0](https://github.com/dargstack/dargstack/compare/2.1.0...2.2.0) (2023-03-27)


### Features

* migrate to new organization name ([dc52ae9](https://github.com/dargstack/dargstack/commit/dc52ae91cd2ea835bf06b10594a27494acc9863e))

# [2.1.0](https://github.com/dargmuesli/dargstack/compare/2.0.3...2.1.0) (2023-01-24)


### Features

* add license ([4bbe914](https://github.com/dargmuesli/dargstack/commit/4bbe914ae83cae2f97bf2509a459c303c362908b))

## [2.0.3](https://github.com/dargmuesli/dargstack/compare/2.0.2...2.0.3) (2023-01-03)


### Bug Fixes

* **package:** use prepare ([58c8ced](https://github.com/dargmuesli/dargstack/commit/58c8cedddfe251e79a97b79fded02718cf9d50f6))


### Reverts

* Revert "fix(deps): add pinst" ([77af3b8](https://github.com/dargmuesli/dargstack/commit/77af3b82e3b2c26c8fa316767a71c63695508c3f))

## [2.0.2](https://github.com/dargmuesli/dargstack/compare/2.0.1...2.0.2) (2023-01-03)


### Bug Fixes

* **deps:** add pinst ([cf1bb3d](https://github.com/dargmuesli/dargstack/commit/cf1bb3da83fdb5c1bb7d4294579ece2792879a4d))

## [2.0.1](https://github.com/dargmuesli/dargstack/compare/2.0.0...2.0.1) (2022-12-27)


### Bug Fixes

* **package:** migrate to module ([359fcea](https://github.com/dargmuesli/dargstack/commit/359fceaae976727380f0da1a8248c21e3dd8b6bb))

# [2.0.0](https://github.com/dargmuesli/dargstack/compare/1.3.0...2.0.0) (2022-11-08)


### Bug Fixes

* **ci:** add npm token ([23773f4](https://github.com/dargmuesli/dargstack/commit/23773f4c183c33438d27c3b338493f887a2b27cb))


* feat!: use localhost for development ([690a5f8](https://github.com/dargmuesli/dargstack/commit/690a5f811866ff332f221b11099e2faebad16cdf))


### BREAKING CHANGES

* Using a custom stack domain requires a parameter now!
It is not required anymore to setup a local dns server.

# [2.0.0-alpha.1](https://github.com/dargmuesli/dargstack/compare/1.3.0...2.0.0-alpha.1) (2022-10-27)


* feat!: use localhost for development ([690a5f8](https://github.com/dargmuesli/dargstack/commit/690a5f811866ff332f221b11099e2faebad16cdf))


### BREAKING CHANGES

* Using a custom stack domain requires a parameter now!
It is not required anymore to setup a local dns server.

# [1.3.0](https://github.com/dargmuesli/dargstack/compare/1.2.3...1.3.0) (2022-10-27)


### Bug Fixes

* correct getopt path ([bddc8fb](https://github.com/dargmuesli/dargstack/commit/bddc8fb67fa9519d639387b26299e46e98cec4f4))


### Features

* merge macos fixes into source script and docs ([63ad5fd](https://github.com/dargmuesli/dargstack/commit/63ad5fd49116d8a74ad9d862c664977b1dc99dd4))

## [1.2.3](https://github.com/dargmuesli/dargstack/compare/1.2.2...1.2.3) (2022-09-10)


### Bug Fixes

* preserve STACK_DOMAIN ([1a578df](https://github.com/dargmuesli/dargstack/commit/1a578df471b714de66814e65063b298da7fdd2e1))

## [1.2.2](https://github.com/dargmuesli/dargstack/compare/1.2.1...1.2.2) (2022-09-10)


### Bug Fixes

* **self-update:** trap function ([af2735e](https://github.com/dargmuesli/dargstack/commit/af2735eab3216c68fdc0e620d193c048ee144479))

## [1.2.1](https://github.com/dargmuesli/dargstack/compare/1.2.0...1.2.1) (2022-09-10)


### Bug Fixes

* **self-update:** improve logic ([0a0594d](https://github.com/dargmuesli/dargstack/commit/0a0594d39995a598c9134a9de25a84d5378a1a55))

# [1.2.0](https://github.com/dargmuesli/dargstack/compare/1.1.3...1.2.0) (2022-09-10)


### Features

* make function variables local ([81c5669](https://github.com/dargmuesli/dargstack/commit/81c5669a304311b1b6e8a5fbc0ea5c8d1c4ad078))

## [1.1.3](https://github.com/dargmuesli/dargstack/compare/1.1.2...1.1.3) (2022-09-07)


### Bug Fixes

* **dargstack:** remove leftovers ([d02869c](https://github.com/dargmuesli/dargstack/commit/d02869c8b7dade2ace074fbdf7d9d9560b14b634))

## [1.1.2](https://github.com/dargmuesli/dargstack/compare/1.1.1...1.1.2) (2022-09-07)


### Bug Fixes

* ensure swarm for development too ([31e7309](https://github.com/dargmuesli/dargstack/commit/31e7309a7b93a35687f14cf971843dbf9ba70ed0))

## [1.1.1](https://github.com/dargmuesli/dargstack/compare/1.1.0...1.1.1) (2022-09-07)


### Bug Fixes

* preserve environment variables for development ([807900b](https://github.com/dargmuesli/dargstack/commit/807900b61fa2763925af3d51125818ce4de93eb2))

# [1.1.0](https://github.com/dargmuesli/dargstack/compare/1.0.0...1.1.0) (2022-09-07)


### Features

* preserve environment variables for users outside docker group ([e55e83f](https://github.com/dargmuesli/dargstack/commit/e55e83f0662399d4a6154a01babce2619168a203))

## [0.8.1](https://github.com/dargmuesli/dargstack/compare/0.8.0...0.8.1) (2021-11-16)


### Bug Fixes

* **template:** allow check of templates with values ([038c058](https://github.com/dargmuesli/dargstack/commit/038c05835f7c4c47addb9aed2a22cba85bbbcdd1))

# [0.8.0](https://github.com/dargmuesli/dargstack/compare/0.7.2...0.8.0) (2021-10-27)


### Bug Fixes

* minor tweaks ([db9ff9b](https://github.com/dargmuesli/dargstack/commit/db9ff9baa6381dc6ab787bca5b5943ae9a32edcb))
* shellcheck ([3ebdf9d](https://github.com/dargmuesli/dargstack/commit/3ebdf9d460760381b19f40caf2eb68a0e071fa0a))


### Features

* warn for unset development secrets ([b721237](https://github.com/dargmuesli/dargstack/commit/b721237e74c5e2b820c96f6b583b207d8c89d343))

## [0.7.2](https://github.com/dargmuesli/dargstack/compare/0.7.1...0.7.2) (2021-02-25)


### Bug Fixes

* correct removal name ([3c8a1e3](https://github.com/dargmuesli/dargstack/commit/3c8a1e39aeee082a6cb772c2f745e595b7cf158d))

## [0.7.1](https://github.com/dargmuesli/dargstack/compare/0.7.0...0.7.1) (2021-01-20)


### Bug Fixes

* naming ([268d7e6](https://github.com/dargmuesli/dargstack/commit/268d7e628c5e1614e15f19da6810944312fb45ba))

# [0.7.0](https://github.com/dargmuesli/dargstack/compare/0.6.0...0.7.0) (2021-01-17)


### Features

* remove dangling images only if stack is running ([98095b2](https://github.com/dargmuesli/dargstack/commit/98095b2c919f0c3405b5c48e7cfd76dd62df58f1)), closes [#6](https://github.com/dargmuesli/dargstack/issues/6)

# [0.6.0](https://github.com/dargmuesli/dargstack/compare/0.5.3...0.6.0) (2021-01-17)


### Features

* wait for docker rm & add redeploy command ([92f5a19](https://github.com/dargmuesli/dargstack/commit/92f5a190a55d48ac237065d822fca3207cf50b54)), closes [#8](https://github.com/dargmuesli/dargstack/issues/8)

## [0.5.3](https://github.com/dargmuesli/dargstack/compare/0.5.2...0.5.3) (2020-12-09)


### Bug Fixes

* correct environment variable check order ([2860cec](https://github.com/dargmuesli/dargstack/commit/2860cec5f70f2103147b9e9ad812bba4d66385c8))

## [0.5.2](https://github.com/dargmuesli/dargstack/compare/0.5.1...0.5.2) (2020-12-09)


### Bug Fixes

* derive environment variables ([1797bbc](https://github.com/dargmuesli/dargstack/commit/1797bbca50564fe1d59bb42bc36c537a9b7f16a6))
* remove incorrect exclamation mark ([04bfd2f](https://github.com/dargmuesli/dargstack/commit/04bfd2fe260da6b344229aa75cb2313c7b0eaaa7))

## [0.5.1](https://github.com/dargmuesli/dargstack/compare/0.5.0...0.5.1) (2020-11-10)


### Bug Fixes

* correct docker command ([cbadb8f](https://github.com/dargmuesli/dargstack/commit/cbadb8f190b6986a1eba6bed2733f4ec603790a5))

# [0.5.0](https://github.com/dargmuesli/dargstack/compare/0.4.0...0.5.0) (2020-11-06)


### Features

* remove stopped containers ([7352a2a](https://github.com/dargmuesli/dargstack/commit/7352a2a1373d533ec59fffca84bfbd78a5bd790e))

# [0.4.0](https://github.com/dargmuesli/dargstack/compare/0.3.1...0.4.0) (2020-11-06)


### Features

* ask to prune images ([f0c8c5c](https://github.com/dargmuesli/dargstack/commit/f0c8c5cf5a9f9c5bb802f52b08f1047a03c321af))

## [0.3.1](https://github.com/dargmuesli/dargstack/compare/0.3.0...0.3.1) (2020-11-03)


### Bug Fixes

* **deploy:** preserve environment variables only when file exists ([79e937c](https://github.com/dargmuesli/dargstack/commit/79e937c447c7023e8db8ffe0248fc945e2543b19))

# [0.3.0](https://github.com/dargmuesli/dargstack/compare/0.2.1...0.3.0) (2020-10-12)


### Features

* add validation ([c082724](https://github.com/dargmuesli/dargstack/commit/c082724cb30f216b60f66b3209e32f7b56a655dd))

## [0.2.1](https://github.com/dargmuesli/dargstack/compare/0.2.0...0.2.1) (2020-10-04)


### Bug Fixes

* disable shellcheck word splitting warning ([e49c584](https://github.com/dargmuesli/dargstack/commit/e49c5840a40df664bcf20f23b7ff0df75454af88))

# [0.2.0](https://github.com/dargmuesli/dargstack/compare/0.1.0...0.2.0) (2020-09-28)


### Features

* adapt source directory ([67382db](https://github.com/dargmuesli/dargstack/commit/67382dbc4195db64436ebde853f8ad09b81ca3d0))
