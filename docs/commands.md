# CLI command reference

This table is derived from the toolkit operation catalog. Use `levx <command> --help` for exact syntax and flags in your installed version. All listed API commands support `--json`; an API request may consume credits or perform a live check. Use scoped operations only on authorized assets.

| Command | Input | Scope | Paging | Description |
| --- | --- | --- | --- | --- |
| `summary` | none | No | No | Global index totals and sync time |
| `quota` | none | No | No | Current tier, remaining credits, and page cap |
| `recent` | none | No | Yes | Indexed asset feed, 24 hosts per page |
| `health` | none | No | No | Leviathan X availability |
| `search` | query | Yes | Yes | Indexed services for authorized infrastructure, 24 hosts per page |
| `technology` | domain or public IP | Yes | No | Indexed products and versions for a public IP or domain |
| `host` | public IP | Yes | No | Indexed products, services, and CVE references |
| `history` | public IP | Yes | No | Indexed service snapshots and observation timeline |
| `ai` | optional query | When filtered | No | Indexed AI infrastructure overview or runtime filter |
| `cve` | CVE ID | No | No | Published CVE record, CVSS, EPSS, and CISA KEV |
| `cves` | optional query | No | No | Recent CVEs with an optional keyword |
| `kev` | none | No | No | Default CISA KEV feed ordered by EPSS |
| `advisories` | none | No | No | Recent vendor advisories and security bulletins |
| `dns` | domain | Yes | No | Resolve A and AAAA records and view indexed observations |
| `dns-full` | domain | Yes | No | DNS records, SPF, DMARC, and DNSSEC |
| `reverse-ip` | public IP | Yes | No | Observed hostnames and live PTR |
| `rdns` | public IP | Yes | No | PTR lookup in the shared IP credit window |
| `rdap-ip` | public IP | Yes | No | Live RIR allocation and ownership |
| `rdap-domain` | domain | Yes | No | Live registry dates, nameservers, and DNSSEC |
| `certs` | domain | Yes | No | Indexed issuance and subdomain history |
| `tls` | host[:port] | Yes | No | Live handshake, certificate chain, and expiry |
| `http` | HTTP(S) URL | Yes | No | Live HTTP response headers and redirects |
| `typosquat` | domain | Yes | No | Live DNS audit for your domain |
| `wayback` | domain | Yes | No | Archived URLs for your domain |
| `cloud-buckets` | brand keyword | Yes | No | Live storage checks for your authorized brand keyword |
| `blacklist` | public IP | Yes | No | Passive DNSBL reputation and rDNS |
| `ip-asn` | public IP | Yes | No | Passive prefix, ASN, organization, and country |
| `cidr` | CIDR | No | No | Address range, netmask, and host count |
| `pwned-check` | five hex characters | No | No | k-anonymous lookup using five SHA-1 hex characters |

Scoped CLI commands accept `--authorized`; it is an assertion by the user, not proof of permission. For `ai`, a nonempty filter requires it. `cves` additionally accepts `--limit`, `--kev-only`, and `--sort`. `mcp-config` outputs a remote configuration with a key placeholder; `version`, `help`, and shell `completion` are local commands.

See the [developer guide](guide.md) and the [API documentation](https://leviathanx.org/docs) for authentication, quotas, endpoint behavior, and current service limits.
