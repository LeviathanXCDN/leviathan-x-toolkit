# Leviathan X Toolkit

![Terminal demo: startup, navigation, and input validation](assets/toolkit-demo.gif)

[Watch the MP4](assets/toolkit-demo.mp4). This offline demonstration shows the startup animation, workspace navigation, and empty-query validation; it does not show an API result.

A terminal toolkit for checking what the internet can see about infrastructure you manage. Look up a host, see which services Leviathan X observed and when, then check the DNS or TLS details without opening another tab.

Open the interactive workspace to browse, or run a single command and pipe the JSON into a script. Both use the same Leviathan X API and the same key.

## Get started

Download a platform archive from [GitHub Releases](https://github.com/LeviathanXCDN/leviathan-x-toolkit/releases). The current `v1.0.0` release is marked as a **prerelease**. Compare the archive’s SHA-256 hash with the corresponding entry in `SHA256SUMS` before extracting it. The checksums are published alongside the archives and are not a separate signature.

Alternatively, build from this checkout with Go 1.27 or later:

```sh
go build -o levx .
./levx
```

You can also start it with `go run .`. If you're working from a source export with an empty `.git` directory, use `go run -buildvcs=false .`.

Use **←/→** to switch groups, **↑/↓** to pick a tool, and **Enter** to open it. Press **Ctrl+K** to add a key. **Esc** goes back or cancels a request. On a results screen, **Page Up/Down** scrolls and **←/→** fetches another page when one is available.

The Leviathan X splash plays on startup. Press **Enter** or **Esc** to skip it, or set `LEVX_NO_ANIMATION=1` to turn it off.

## Try it without a key

```sh
./levx summary       # Check index totals and last sync
./levx recent        # Browse the newest indexed assets
./levx kev           # Read the CISA KEV feed
./levx advisories    # Browse recent vendor bulletins
```

These calls use zero credits at their default settings. For your own quota, set `LEVIATHAN_API_KEY` or paste your `lev_…` key in the workspace with **Ctrl+K**. The app verifies the key and saves it to your OS credential store when available. Otherwise the key lasts for the session. The environment variable takes precedence over a saved key.

## Check an asset you manage

Replace the sample domain and organization with your own.

```sh
./levx technology example.com --authorized
./levx dns-full example.com --authorized
./levx tls example.com --authorized
./levx search 'org:"Your Organization" port:443' --authorized
```

`technology` shows the products, versions, ports, and timestamps Leviathan X has on record. If an observation looks stale, run `host` and `history` with the public IP to see the dossier and timeline. A shared IP or CDN can carry observations for several sites. Treat version-correlated CVEs as leads to verify on the asset. DNS, TLS, HTTP inspection, and some other diagnostics perform live checks through the API.

| If you want to… | Use |
| --- | --- |
| Review an indexed host and its observation history | `host <ip>`, `history <ip>` |
| Check a CVE's CVSS, EPSS, or CISA KEV status | `cve <CVE-ID>` |
| Look up network ownership or domain registration | `rdap-ip <ip>`, `rdap-domain <domain>` |
| Review redirects, security headers, or certificate transparency | `http <url>`, `certs <domain>` |
| Check your tier, page cap, and remaining credits | `quota` |

Supply `--authorized` for scoped commands. Search is billed per page. Host, history, RDAP IP, and reverse DNS share one credit for the same IP within 60 seconds. The terminal shows returned quota headers, and daily credits reset at 00:00 UTC.

## Use it in scripts

Add `--json` for the API response body. Run `./levx --help` for the full command list or `./levx mcp-config` for the remote MCP settings to use in a compatible client. The generated config uses a key placeholder.

```sh
./levx summary --json
./levx quota --json
```

[Leviathan X API documentation](https://leviathanx.org/docs)

## Build and test

```sh
go test ./...
```

To build release archives, run `pwsh -File build.ps1 -Version v1.0.0`. Archives and SHA-256 checksums go into `dist/v1.0.0`.

For the architecture, command and workspace reference, authentication, security, contribution and release guidance, see the [developer guide](docs/guide.md).
