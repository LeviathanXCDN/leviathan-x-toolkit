# Community copy drafts

These are review drafts, not published posts. Adapt them to each community's rules and disclose affiliation. Do not present them as an independent review or claim that live MCP compatibility has been verified. Pause X.

## GitHub release notes draft

The Leviathan X Toolkit provides a Go terminal workspace and CLI for exploring the Leviathan X API. Use the workspace to navigate the operation catalog or request JSON from individual commands. Some endpoints are available without a key; scoped lookups require authorization, and some service operations perform live checks or consume credits.

Start with the [README](../README.md) and [developer guide](guide.md). Prebuilt archives, including prereleases, are on [GitHub Releases](https://github.com/LeviathanXCDN/leviathan-x-toolkit/releases); compare their SHA-256 hashes against the release checksum file. The [offline demo](../assets/toolkit-demo.gif) shows startup, navigation, and input validation, not a live lookup.

The remote MCP configuration is provided by `levx mcp-config`. Endpoint deployment, protocol negotiation, and client interoperability have not been independently verified in an approved test environment. See the [MCP integration status](https://github.com/LeviathanXCDN/LeviathanXMCP) for the evidence and remaining work.

## Developer community draft

**Title:** Leviathan X Toolkit: a terminal client for infrastructure exposure data

Leviathan X Toolkit is a Go CLI and terminal workspace for the Leviathan X API. It supports individual JSON commands, interactive navigation, and a configuration generator for the documented remote MCP endpoint. The project includes an offline terminal demo and source-based setup and security guidance.

Repository: https://github.com/LeviathanXCDN/leviathan-x-toolkit

For systems you are authorized to assess, the API combines indexed observations with some live diagnostics. The command catalog flags scoped operations, and the public API documentation describes current credits and limits. The demo does not show a live response; MCP interoperability still needs independent testing. Feedback on onboarding and reproducibility is welcome.
