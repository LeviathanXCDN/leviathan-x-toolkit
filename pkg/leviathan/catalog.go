package leviathan

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

type Input string

const (
	NoInput       Input = ""
	Query         Input = "query"
	OptionalQuery Input = "optional query"
	IP            Input = "public IP"
	Domain        Input = "domain"
	DomainOrIP    Input = "domain or public IP"
	Host          Input = "host[:port]"
	URL           Input = "HTTP(S) URL"
	CVE           Input = "CVE ID"
	CIDR          Input = "CIDR"
	Prefix        Input = "five hex characters"
	Keyword       Input = "brand keyword"
)

type Operation struct {
	Name        string
	Label       string
	Description string
	Path        string
	Group       string
	Input       Input
	QueryParam  string
	Scoped      bool
	Paged       bool
}

var domainLookup = Operation{
	Name: "dns", Label: "Domain and indexed hosts", Description: "Resolve A and AAAA records and view indexed observations",
	Path: "/dns/domain/", Group: "DNS & registration", Input: Domain, Scoped: true,
}

var operations = []Operation{
	{Name: "summary", Label: "Index summary", Description: "Global index totals and sync time", Path: "/stats/summary", Group: "Overview"},
	{Name: "quota", Label: "Key and quota", Description: "Current tier, remaining credits, and page cap", Path: "/key/status", Group: "Overview"},
	{Name: "recent", Label: "Recent assets", Description: "Indexed asset feed, 24 hosts per page", Path: "/assets/recent", Group: "Overview", Paged: true},
	{Name: "health", Label: "API health", Description: "Leviathan X availability", Path: "/health", Group: "Overview"},
	{Name: "search", Label: "Exposure search", Description: "Indexed services for authorized infrastructure, 24 hosts per page", Path: "/search/query", Group: "Exposure", Input: Query, QueryParam: "q", Scoped: true, Paged: true},
	{Name: "technology", Label: "Technology evidence", Description: "Indexed products and versions for a public IP or domain", Group: "Exposure", Input: DomainOrIP, Scoped: true},
	{Name: "host", Label: "Host dossier", Description: "Indexed products, services, and CVE references", Path: "/host/", Group: "Exposure", Input: IP, Scoped: true},
	{Name: "history", Label: "Host history", Description: "Indexed service snapshots and observation timeline", Path: "/host/{input}/history", Group: "Exposure", Input: IP, Scoped: true},
	{Name: "ai", Label: "Autonomous AI feed", Description: "Indexed AI infrastructure overview or runtime filter", Path: "/c2/live", Group: "Exposure", Input: OptionalQuery, QueryParam: "q", Scoped: true},
	{Name: "cve", Label: "CVE details", Description: "Published CVE record, CVSS, EPSS, and CISA KEV", Path: "/cve/", Group: "Vulnerabilities", Input: CVE},
	{Name: "cves", Label: "Recent CVEs", Description: "Recent CVEs with an optional keyword", Path: "/cves/recent", Group: "Vulnerabilities", Input: OptionalQuery, QueryParam: "q"},
	{Name: "kev", Label: "Known exploited vulnerabilities", Description: "Default CISA KEV feed ordered by EPSS", Path: "/cves/recent", Group: "Vulnerabilities"},
	{Name: "advisories", Label: "Recent advisories", Description: "Recent vendor advisories and security bulletins", Path: "/advisories/recent", Group: "Vulnerabilities"},
	domainLookup,
	{Name: "dns-full", Label: "DNS record audit", Description: "DNS records, SPF, DMARC, and DNSSEC", Path: "/osint/dns-full/", Group: "DNS & registration", Input: Domain, Scoped: true},
	{Name: "reverse-ip", Label: "Reverse IP", Description: "Observed hostnames and live PTR", Path: "/reverse-ip/", Group: "DNS & registration", Input: IP, Scoped: true},
	{Name: "rdns", Label: "Reverse DNS", Description: "PTR lookup in the shared IP credit window", Path: "/rdns/", Group: "DNS & registration", Input: IP, Scoped: true},
	{Name: "rdap-ip", Label: "IP registration", Description: "Live RIR allocation and ownership", Path: "/rdap/", Group: "DNS & registration", Input: IP, Scoped: true},
	{Name: "rdap-domain", Label: "Domain registration", Description: "Live registry dates, nameservers, and DNSSEC", Path: "/rdap/domain/", Group: "DNS & registration", Input: Domain, Scoped: true},
	{Name: "certs", Label: "Certificate transparency", Description: "Indexed issuance and subdomain history", Path: "/osint/certs/", Group: "Site diagnostics", Input: Domain, Scoped: true},
	{Name: "tls", Label: "TLS inspection", Description: "Live handshake, certificate chain, and expiry", Path: "/osint/tls/", Group: "Site diagnostics", Input: Host, Scoped: true},
	{Name: "http", Label: "HTTP security headers", Description: "Live HTTP response headers and redirects", Path: "/osint/http-inspect", Group: "Site diagnostics", Input: URL, QueryParam: "url", Scoped: true},
	{Name: "typosquat", Label: "Lookalike domains", Description: "Live DNS audit for your domain", Path: "/osint/typosquat/", Group: "Site diagnostics", Input: Domain, Scoped: true},
	{Name: "wayback", Label: "Archive history", Description: "Archived URLs for your domain", Path: "/osint/wayback/", Group: "Site diagnostics", Input: Domain, Scoped: true},
	{Name: "cloud-buckets", Label: "Brand storage exposure", Description: "Live storage checks for your authorized brand keyword", Path: "/osint/cloud-buckets/", Group: "Site diagnostics", Input: Keyword, Scoped: true},
	{Name: "blacklist", Label: "IP reputation", Description: "Passive DNSBL reputation and rDNS", Path: "/osint/blacklist/", Group: "Utilities", Input: IP, Scoped: true},
	{Name: "ip-asn", Label: "IP and ASN", Description: "Passive prefix, ASN, organization, and country", Path: "/osint/ip-asn/", Group: "Utilities", Input: IP, Scoped: true},
	{Name: "cidr", Label: "CIDR calculator", Description: "Address range, netmask, and host count", Path: "/osint/cidr", Group: "Utilities", Input: CIDR, QueryParam: "cidr"},
	{Name: "pwned-check", Label: "Password hash prefix", Description: "k-anonymous lookup using five SHA-1 hex characters", Path: "/osint/pwned-check", Group: "Utilities", Input: Prefix, QueryParam: "prefix"},
}

func Operations() []Operation {
	return append([]Operation(nil), operations...)
}

func (op Operation) RequiresScope(input string) bool {
	return op.Scoped && (op.Input != OptionalQuery || strings.TrimSpace(input) != "")
}

// CreditHint describes the default REST request shown by the terminal.
func (op Operation) CreditHint(input string, page int) string {
	switch op.Name {
	case "health", "summary", "quota", "kev", "advisories", "cidr", "pwned-check":
		return "0 credits"
	case "host", "history", "rdap-ip", "rdns":
		return "1 shared credit per IP within 60s"
	case "technology":
		if net.ParseIP(strings.TrimSpace(input)) != nil {
			return "1 shared credit per IP within 60s"
		}
	case "ai", "cves":
		if strings.TrimSpace(input) == "" {
			return "0 credits unfiltered · 1 credit filtered"
		}
	case "recent":
		if page <= 1 {
			return "Page 1 free · 1 credit per additional page"
		}
	case "search":
		return "1 credit per page"
	}
	return "1 credit"
}

var (
	cvePattern    = regexp.MustCompile(`^CVE-[0-9]{4}-[0-9]{4,}$`)
	prefixPattern = regexp.MustCompile(`^[0-9A-F]{5}$`)
	labelPattern  = regexp.MustCompile(`^[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)
)

func (op Operation) Normalize(input string) (string, error) {
	value := strings.TrimSpace(input)
	switch op.Input {
	case NoInput:
		if value != "" {
			return "", fmt.Errorf("this operation takes no input")
		}
	case OptionalQuery:
	case Query:
		if value == "" {
			return "", fmt.Errorf("enter a search query")
		}
	case IP:
		ip := net.ParseIP(value)
		if !isPublicIP(ip) {
			return "", fmt.Errorf("enter a public IPv4 or IPv6 address")
		}
		value = ip.String()
	case DomainOrIP, Domain:
		if op.Input == DomainOrIP {
			if ip := net.ParseIP(value); ip != nil {
				if !isPublicIP(ip) {
					return "", fmt.Errorf("enter a public IPv4 or IPv6 address")
				}
				return ip.String(), nil
			}
		}
		value = strings.ToLower(strings.TrimSuffix(value, "."))
		if !validDomain(value) {
			return "", fmt.Errorf("enter a public domain name")
		}
	case Host:
		if !isPublicIP(net.ParseIP(value)) {
			parsed, err := url.Parse("https://" + value)
			if err != nil || parsed.User != nil || parsed.Path != "" || strings.ContainsAny(value, "?#") || !validHost(parsed) {
				return "", fmt.Errorf("enter a public domain or IP, optionally with a port")
			}
		}
	case URL:
		parsed, err := url.Parse(value)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.User != nil || !validHost(parsed) {
			return "", fmt.Errorf("enter a public HTTP(S) URL")
		}
		parsed.Fragment = ""
		value = parsed.String()
	case CVE:
		value = strings.ToUpper(value)
		if !cvePattern.MatchString(value) {
			return "", fmt.Errorf("enter a CVE identifier such as CVE-2024-3400")
		}
	case CIDR:
		if _, _, err := net.ParseCIDR(value); err != nil {
			return "", fmt.Errorf("enter an IPv4 or IPv6 CIDR")
		}
	case Prefix:
		value = strings.ToUpper(value)
		if !prefixPattern.MatchString(value) {
			return "", fmt.Errorf("enter exactly five hexadecimal characters from a SHA-1 hash")
		}
	case Keyword:
		if !labelPattern.MatchString(value) {
			return "", fmt.Errorf("enter a brand keyword using letters, digits, or hyphens")
		}
	}
	return value, nil
}

func validHost(u *url.URL) bool {
	if port := u.Port(); port != "" {
		number, err := strconv.Atoi(port)
		if err != nil || number < 1 || number > 65535 {
			return false
		}
	}
	name := u.Hostname()
	return isPublicIP(net.ParseIP(name)) || validDomain(strings.TrimSuffix(name, "."))
}

func validDomain(name string) bool {
	labels := strings.Split(name, ".")
	if len(name) > 253 || len(labels) < 2 {
		return false
	}
	tld := labels[len(labels)-1]
	if strings.EqualFold(tld, "localhost") || strings.EqualFold(tld, "local") || strings.IndexFunc(tld, func(r rune) bool {
		return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
	}) < 0 {
		return false
	}
	for _, label := range labels {
		if !labelPattern.MatchString(label) {
			return false
		}
	}
	return true
}

func (c *Client) Execute(ctx context.Context, op Operation, input string, page int, options url.Values) (Response, error) {
	input, err := op.Normalize(input)
	if err != nil {
		return Response{}, err
	}
	if op.Input == DomainOrIP {
		if ip := net.ParseIP(input); ip != nil {
			return c.HostDossier(ctx, ip)
		}
		op = domainLookup
	}
	path := op.Path
	params := make(url.Values)
	for key, values := range options {
		params[key] = values
	}
	switch {
	case op.QueryParam != "":
		if input != "" {
			params.Set(op.QueryParam, input)
		}
	case op.Input != NoInput:
		escaped := url.PathEscape(input)
		if strings.Contains(path, "{input}") {
			path = strings.Replace(path, "{input}", escaped, 1)
		} else {
			path += escaped
		}
	}
	if op.Paged {
		if page < 1 {
			return Response{}, fmt.Errorf("page must be at least 1")
		}
		params.Set("page", strconv.Itoa(page))
	}
	if op.Name == "kev" {
		params.Set("kev_only", "true")
		params.Set("sort", "epss")
		params.Set("limit", "25")
	}
	return c.Get(ctx, path, params)
}

const MCPURL = defaultBaseURL + "/mcp"
