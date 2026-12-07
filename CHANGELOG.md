# Changelog

## 0.1.0 (2026-12-07)


### Features

* **audit,manifest:** support reusable CI workflows, brownfield frontend/go.mod storage, and docs/assets skip ([ff5405d](https://github.com/opus-domini/faber/commit/ff5405d94a059c6458b188b304be14256d584724))
* **init,audit:** improve allowlist, duplicate TestDocsSidebar, and depguard checks ([f594602](https://github.com/opus-domini/faber/commit/f594602187054cadf305ff4aafe0ceb2f6989110))
* initial public release of faber ([3dd4340](https://github.com/opus-domini/faber/commit/3dd43400daeec87dd7a454b28cdc64677394b4de))
* **omarchy:** unify scaffold layout to embedded internal/omarchy/plugin/ ([d5aeb0f](https://github.com/opus-domini/faber/commit/d5aeb0fe29b290c1560d50c6860c6321e7307f0f))
* **release:** add GoReleaser v2 and Release Please release pipeline ([298d122](https://github.com/opus-domini/faber/commit/298d122524c3e69b123de5c8bfa4722b16780cf1))


### Bug Fixes

* **ci:** install golangci-lint v2 via go install instead of invalid --version flag ([4e2a12e](https://github.com/opus-domini/faber/commit/4e2a12e0df057d729a5e32c1a8efbcb3e11d57da))
* **harness:** confine TestDocsSidebar to docs root via os.OpenRoot ([39bc514](https://github.com/opus-domini/faber/commit/39bc51418001e817cefb7ae85d0e56057b526333))


### Refactors

* **manifest:** drop go_version from manifest and audit go.mod/mise.toml parity ([56dfad0](https://github.com/opus-domini/faber/commit/56dfad096f9d3104cf6afcbeb624be54b1fa27c6))
