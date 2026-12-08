package leviathan

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func TestHostHistoryUsesAuthorizedIPAndAPIKey(t *testing.T) {
	server := handlerTransport(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/host/203.0.113.8/history" {
			t.Errorf("path = %q, want exact host history path", r.URL.Path)
		}
		if got := r.Header.Get("x-api-key"); got != "test-key" {
			t.Errorf("x-api-key = %q, want configured key", got)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Quota-Remaining", "99")
		w.Header().Set("X-Quota-Limit", "100")
		w.Header().Set("X-Quota-Tier", "free")
		_, _ = w.Write([]byte(`{"ip":"203.0.113.8","history":[{"last_seen":"2026-12-02T09:30:18Z"}]}`))
	}))

	client, err := newClient("test-key", "https://api.example.test", server)
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.HostHistory(context.Background(), net.ParseIP("203.0.113.8"))
	if err != nil {
		t.Fatalf("HostHistory() error = %v", err)
	}
	if result.QuotaRemaining != "99" || result.QuotaLimit != "100" || result.QuotaTier != "free" {
		t.Fatalf("quota headers = %+v", result)
	}
	if len(result.Data) == 0 {
		t.Fatal("HostHistory() returned empty data")
	}
}

func TestHostDossierUsesIndexedHostEndpoint(t *testing.T) {
	server := handlerTransport(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/host/8.8.8.8" {
			t.Errorf("path = %q, want dossier endpoint", r.URL.Path)
		}
		if got := r.Header.Get("x-api-key"); got != "test-key" {
			t.Errorf("x-api-key = %q, want configured key", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ip":"8.8.8.8","asn":"ASN15169","ports":[53,443]}`))
	}))

	client, err := newClient("test-key", "https://api.example.test", server)
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.HostDossier(context.Background(), net.ParseIP("8.8.8.8"))
	if err != nil {
		t.Fatalf("HostDossier() error = %v", err)
	}
	if len(result.Data) == 0 {
		t.Fatal("HostDossier() returned empty data")
	}
}

func TestHostHistoryRejectsPrivateIPWithoutRequest(t *testing.T) {
	var requests atomic.Int32
	server := handlerTransport(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
	}))

	client, err := newClient("test-key", "https://api.example.test", server)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.HostHistory(context.Background(), net.ParseIP("10.0.0.1")); err == nil {
		t.Fatal("expected a private IP to be rejected")
	}
	if requests.Load() != 0 {
		t.Fatal("private IP lookup must not reach the API")
	}
}

func TestHostHistoryReportsAPIErrors(t *testing.T) {
	server := handlerTransport(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"detail":"invalid key"}`, http.StatusUnauthorized)
	}))

	client, err := newClient("test-key", "https://api.example.test", server)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.HostHistory(context.Background(), net.ParseIP("203.0.113.8")); err == nil {
		t.Fatal("expected unauthorized response to return an error")
	}
}

func TestPublicDemoRequestOmitsAPIKey(t *testing.T) {
	server := handlerTransport(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, present := r.Header[http.CanonicalHeaderKey("x-api-key")]; present {
			t.Error("public-tier request included an API key header")
		}
		w.Header().Set("X-Quota-Tier", "public")
		_, _ = w.Write([]byte(`{"host":{"ports":[443]}}`))
	}))

	client, err := newClient("", "https://api.example.test", server)
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.HostDossier(t.Context(), net.ParseIP("203.0.113.9"))
	if err != nil || response.QuotaTier != "public" {
		t.Fatalf("public dossier lookup failed: tier=%q, err=%v", response.QuotaTier, err)
	}
}

type handlerTransport http.HandlerFunc

func (handler handlerTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	recorder := httptest.NewRecorder()
	http.HandlerFunc(handler).ServeHTTP(recorder, request)
	return recorder.Result(), nil
}

func TestCatalogSearchEncodesQueryAndPage(t *testing.T) {
	const query = `org:"Example Org" port:443`
	client, err := newClient("lev_test", "https://api.example.test", handlerTransport(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search/query" || r.URL.Query().Get("q") != query || r.URL.Query().Get("page") != "2" {
			t.Errorf("unexpected request: %s", r.URL)
		}
		w.Header().Set("Retry-After", "15")
		w.Header().Set("X-Quota-Remaining", "12")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"detail":"Burst cap reached"}`))
	}))
	if err != nil {
		t.Fatal(err)
	}
	var search Operation
	for _, op := range Operations() {
		if op.Name == "search" {
			search = op
			break
		}
	}
	response, err := client.Execute(t.Context(), search, query, 2, nil)
	if err == nil || !strings.Contains(err.Error(), "Retry-After: 15") || response.QuotaRemaining != "12" {
		t.Fatalf("response=%+v, error=%v", response, err)
	}
}

func TestTechnologyRoutesDomainAndIPv6(t *testing.T) {
	var paths []string
	client, err := newClient("", "https://api.example.test", handlerTransport(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		_, _ = w.Write([]byte(`{"services":[]}`))
	}))
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{"EXAMPLE.ORG.", "2001:4860:4860::8888"} {
		if _, err := client.Execute(t.Context(), Operation{Input: DomainOrIP}, input, 1, nil); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(paths, []string{"/dns/domain/example.org", "/host/2001:4860:4860::8888"}) {
		t.Fatalf("requests: %v", paths)
	}
}

func TestResponseValidationAndSecretRedaction(t *testing.T) {
	const key = "lev_synthetic_secret"
	for _, tc := range []struct {
		name, body, want string
		status           int
	}{
		{"unauthorized", `{"detail":"rejected lev_synthetic_secret"}`, "[redacted]", http.StatusUnauthorized},
		{"invalid JSON", `not-json`, "invalid JSON", http.StatusOK},
		{"redirect", `{"detail":"redirect"}`, "HTTP 302", http.StatusFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, err := newClient(key, "https://api.example.test", handlerTransport(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.Get(t.Context(), "/health", nil)
			if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), key) {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestQuotaHeadersDoNotExposeAPIKey(t *testing.T) {
	const key = "lev_fixture_secret"
	client, err := newClient(key, "https://api.example.test", handlerTransport(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", key)
		w.Header().Set("X-Quota-Tier", key)
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"detail":"retry"}`))
	}))
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Get(t.Context(), "/health", nil)
	if err == nil {
		t.Fatal("expected rate-limit error")
	}
	if strings.Contains(err.Error(), key) || strings.Contains(response.RetryAfter, key) || strings.Contains(response.QuotaTier, key) {
		t.Fatal("quota headers exposed the configured API key")
	}
}
