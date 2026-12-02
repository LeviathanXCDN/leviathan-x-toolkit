# Verification record

Baseline toolkit commit: `bb41525` (2 December 2026). Go 1.27.4 on Linux amd64. The initial attempt to run `go` failed because `/usr/bin/go` was a different program; the official Go 1.27.4 archive was then downloaded and its SHA-256 matched the official release metadata.

With that compiler, `go test ./... -count=1`, `go vet ./...`, and `go build ./...` passed. The tests use fake keyring backends, synthetic HTTP transports, and TUI model events. The added CLI fixture checks the JSON output and synthetic authentication header; the response fixture checks 401 key redaction, invalid JSON, and a 302 error. The built CLI's `mcp-config` output contained a placeholder; `host 127.0.0.1 --authorized` rejected the private IP and `search example` rejected the missing authorization flag. These rejections occurred locally and made no API requests.

The 7.5-second terminal demo is a capture of the built program running in a pseudo-terminal with an empty temporary home and no key. Terminal output was rendered into frames and encoded using FFmpeg; it preserves the startup animation and shows group navigation and the empty-query validation error. It does not demonstrate successful API data, pagination, or key verification. No production API request is made by this sequence. The display has been rendered with a single foreground color, so it is not a color-accurate terminal recording.

```
eeb5226c24f46473403cd97e27e333b721158f04796f7a4a7ca941432885bf4f  assets/toolkit-demo.gif
22d9014888692e5672591dbc378471444d66cd511251f08fc4e1f74d2aef8f8f  assets/toolkit-demo.mp4
```

The local build's SHA-256 was `8b61efd8f4956f18fa6ca9a17e613ce6002b7a4ab84a503643a7bcdbd7cc654b`. This is a local, non-release binary checksum, not a checksum for a release archive. At that point, release archives, cross-platform builds, real credential-store integration, live API behavior, and MCP initialization had not been verified locally. Consult CI and the release checklist before publishing.

On 2 December 2026, the published `v1.0.0` prerelease tag resolved to baseline commit `bb41525`. All eight downloaded platform ZIP archives matched their entries in the published `SHA256SUMS` using `sha256sum -c`; the additional `levx-all-v1.0.0` asset was not checked. These checks establish consistency with the same-release checksum file, not independent authenticity. CI on commit `4cc4702` passed the test job and the eight configured cross-builds. No prerelease executable was run as part of this archive check.
