package leviathan

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"

	"strings"
	"time"

	"github.com/LeviathanXCDN/leviathan-x-toolkit/pkg/credentials"
)

const (
	defaultBaseURL   = "https://api.leviathanx.org"
	maxResponseBytes = 2 << 20
	requestTimeout   = 12 * time.Second
)

type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

type Response struct {
	Data           json.RawMessage
	QuotaRemaining string
	QuotaLimit     string
	QuotaTier      string
	RetryAfter     string
}

// HostResponse is kept for callers of the original host API.
type HostResponse = Response

func NewFromEnv() (*Client, error) {
	key, _ := credentials.Get(credentials.Leviathan)
	return New(key)
}

func New(key string) (*Client, error) {
	return newClient(key, defaultBaseURL, nil)
}

func newClient(apiKey, baseURL string, transport http.RoundTripper) (*Client, error) {
	apiKey = strings.TrimSpace(apiKey)
	base, err := url.Parse(baseURL)
	if err != nil || (base.Scheme != "https" && base.Scheme != "http") || base.Hostname() == "" {
		return nil, fmt.Errorf("invalid Leviathan API base URL")
	}
	if transport == nil {
		transport = http.DefaultTransport
	}
	return &Client{
		apiKey:  apiKey,
		baseURL: strings.TrimRight(base.String(), "/"),
		httpClient: &http.Client{
			Transport: transport,
			Timeout:   requestTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

func (c *Client) HostDossier(ctx context.Context, ip net.IP) (HostResponse, error) {
	return c.hostData(ctx, ip, "", "host dossier")
}

func (c *Client) HostHistory(ctx context.Context, ip net.IP) (HostResponse, error) {
	return c.hostData(ctx, ip, "/history", "host history")
}

func (c *Client) hostData(ctx context.Context, ip net.IP, suffix, resource string) (HostResponse, error) {
	if !isPublicIP(ip) {
		return HostResponse{}, fmt.Errorf("%s lookup requires a public IP address", resource)
	}
	return c.Get(ctx, "/host/"+url.PathEscape(ip.String())+suffix, nil)
}

// Get sends a request to a path on the configured Leviathan X origin.
func (c *Client) Get(ctx context.Context, path string, params url.Values) (Response, error) {
	if !strings.HasPrefix(path, "/") || strings.ContainsAny(path, "?#") {
		return Response{}, fmt.Errorf("invalid Leviathan X API path")
	}
	endpoint := c.baseURL + path
	if len(params) > 0 {
		endpoint += "?" + params.Encode()
	}
	return c.request(ctx, http.MethodGet, endpoint, nil)
}

type APIError struct {
	Status int
	Detail string
	Quota  Response
}

func (e *APIError) Error() string {
	message := fmt.Sprintf("Leviathan X HTTP %d", e.Status)
	if e.Detail != "" {
		message += ": " + e.Detail
	}
	switch {
	case e.Status == http.StatusUnauthorized:
		message += " (check LEVIATHAN_API_KEY or the saved key)"
	case e.Status == http.StatusTooManyRequests && e.Quota.RetryAfter != "":
		message += " (Retry-After: " + e.Quota.RetryAfter + ")"
	case e.Status == http.StatusTooManyRequests && e.Quota.QuotaRemaining == "0":
		message += " (daily quota resets at 00:00 UTC)"
	}
	return message
}

func (c *Client) request(ctx context.Context, method, endpoint string, input io.Reader) (Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, input)
	if err != nil {
		return Response{}, fmt.Errorf("create Leviathan X request: %w", err)
	}
	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	if c.apiKey != "" {
		req.Header.Set("x-api-key", c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return HostResponse{}, fmt.Errorf("request Leviathan X: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return HostResponse{}, fmt.Errorf("read Leviathan X response: %w", err)
	}
	if len(body) > maxResponseBytes {
		return HostResponse{}, fmt.Errorf("Leviathan X response exceeds %d bytes", maxResponseBytes)
	}
	response := Response{
		QuotaRemaining: redactKey(resp.Header.Get("X-Quota-Remaining"), c.apiKey),
		QuotaLimit:     redactKey(resp.Header.Get("X-Quota-Limit"), c.apiKey),
		QuotaTier:      redactKey(resp.Header.Get("X-Quota-Tier"), c.apiKey),
		RetryAfter:     redactKey(resp.Header.Get("Retry-After"), c.apiKey),
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		var failure struct {
			Detail string `json:"detail"`
		}
		_ = json.Unmarshal(body, &failure)
		return response, &APIError{Status: resp.StatusCode, Detail: redactKey(failure.Detail, c.apiKey), Quota: response}
	}
	if !json.Valid(body) {
		return response, fmt.Errorf("Leviathan X returned invalid JSON")
	}
	response.Data = body
	return response, nil
}

func redactKey(value, key string) string {
	if key == "" {
		return value
	}
	return strings.ReplaceAll(value, key, "[redacted]")
}

func isPublicIP(ip net.IP) bool {
	return ip != nil &&
		ip.IsGlobalUnicast() &&
		!ip.IsPrivate() &&
		!ip.IsLoopback() &&
		!ip.IsLinkLocalUnicast() &&
		!ip.IsLinkLocalMulticast() &&
		!ip.IsUnspecified()
}
