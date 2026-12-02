# Toolkit developer guide

This guide describes the toolkit source at the time of this change. For server capabilities and pricing, see the [API documentation](https://leviathanx.org/docs); server behavior can change independently of this client.

## Contents

- [Installation and quickstart](#installation-and-quickstart)
- [Architecture](#architecture)
- [Command reference](#command-reference)
- [Interactive workspace](#interactive-workspace)
- [Authentication and quotas](#authentication-and-quotas)
- [MCP integration](#mcp-integration)
- [Troubleshooting](#troubleshooting)
- [Security model](#security-model)
- [Contributing](#contributing)
- [Release checklist](#release-checklist)

## Installation and quickstart

Prebuilt platform archives are available on [GitHub Releases](https://github.com/LeviathanXCDN/leviathan-x-toolkit/releases); check whether a release is marked prerelease and compare the archive’s SHA-256 against its entry in `SHA256SUMS` before extracting. For a source build, Go 1.27 or newer is required by `go.mod`. From a checkout, run `go build -o levx .`, then `./levx` in a terminal. `./levx --help` lists commands and `./levx <command> --help` shows their arguments. On Windows use `levx.exe`. Without a terminal on stdin and stdout, the root command prints help instead of opening the workspace.

Use operations only on systems you are authorized to assess. Some API operations perform live checks and some consume credits. For an unfiltered overview, `./levx summary --json` requests a JSON response. This makes a network request to the service; the examples do not provide an offline mode.

## Architecture

Cobra supplies the CLI. The Bubble Tea workspace and CLI share the operation catalog in `pkg/leviathan/catalog.go`; `pkg/leviathan/client.go` makes HTTP requests and validates JSON. `pkg/credentials` handles environment, session and OS credential store access. The service performs API-side work: the toolkit does not contain its backend or an MCP server. The default API origin is compiled into the client; there is no documented command-line base URL override.

## Command reference

The [command reference](commands.md) lists the catalog; `levx --help` is generated from that catalog and is the authoritative list for the installed build. Commands accept `--json` for the response body. Scoped commands require `--authorized`; the flag is a user assertion, not an authorization check. `search` and `recent` accept `--page`; `cves` accepts `--limit`, `--kev-only` and `--sort`. Use each command's help for exact input syntax. The independent `mcp-config` command prints a JSON configuration with a key placeholder; `version` prints build information.

## Interactive workspace

The startup animation plays unless `LEVX_NO_ANIMATION` or the legacy `FENRIR_NO_ANIMATION` is set to a nonempty value. Enter skips the intro; Escape returns to the browser (Escape in the browser quits). Use left/right or h/l to change groups, up/down or j/k to select tools, and Enter to open one. For scoped inputs, the screen says that Enter runs the lookup within your authorized scope. Ctrl+K opens masked key entry. Escape cancels pending work; results support scrolling and, where offered, left/right paging. Q quits from the browser. Small terminals need at least 34 columns by 12 rows for the workspace view.

## Authentication and quotas

`LEVIATHAN_API_KEY` takes precedence over a session key, followed by the OS credential store and legacy credential-store name. Ctrl+K verifies a `lev_` key through `/key/status` before saving it; if the store is unavailable, it is retained only for that process. Environment variables and client configuration files may be visible to other processes or users depending on the OS: protect them and never commit keys. Some endpoints work without a key. The client attaches a configured key as `x-api-key`; it displays quota response headers when present. Credit hints in the interface are client-side guidance, not a guarantee of current server pricing. Consult the API documentation for current limits and reset rules.

## MCP integration

`levx mcp-config` emits a configuration for `https://api.leviathanx.org/mcp` with `YOUR_LEV_KEY`; it does not start or test an MCP server. See [LeviathanXMCP](https://github.com/LeviathanXCDN/LeviathanXMCP) and the public API documentation for integration status. Protocol and client interoperability require independent verification against an approved test deployment.

## Troubleshooting

- A private IP or malformed input is rejected locally. Check command help and the input format.
- A 401 reports that the environment or stored key should be checked; a 429 may include `Retry-After` or quota reset guidance.
- The client enforces a 12-second timeout, does not follow redirects, limits responses to 2 MiB and rejects invalid JSON. A successful build does not establish server availability.
- If key storage fails, the verified key is session-only; an environment key still takes precedence.
- If the interactive screen is too small, resize the terminal. If launched without a terminal, the root command shows help.

## Security model

The client validates input and requests confirmation via `--authorized` for scoped CLI operations; these controls do not prove ownership. It rejects redirects, limits response size and removes the configured key from API error detail. The TUI masks key entry. Successful raw `--json` output is the API response and is not generally redacted: inspect it before sharing. Queries and output can contain sensitive information. Protect terminal recordings, logs, config files, and credentials; do not use production data in fixtures. TLS and credential-store guarantees depend on the host environment.

## Contributing

Read [CONTRIBUTING.md](../CONTRIBUTING.md) and [SECURITY.md](../SECURITY.md). Keep the CLI, TUI and operation catalog consistent; use synthetic fixtures and mocked transports. Run `go test ./... -count=1`, `go vet ./...` and `go build ./...`. CI also cross-builds eight OS/architecture combinations. Do not assume those checks have run locally merely because CI defines them.

## Release checklist

- Record the commit, toolchain, test commands, results and known gaps.
- Run tests, vet and build, and inspect CI and cross-build results.
- Verify documentation, credential handling and media against the actual build with synthetic data.
- Run `pwsh -File build.ps1 -Version <tag>` in an appropriate environment; inspect all eight archives and verify `SHA256SUMS` against them.
- Review the release workflow before tagging: a `v*` tag triggers publication. Obtain owner review before merging or publishing.
