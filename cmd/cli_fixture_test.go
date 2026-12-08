package cmd

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/LeviathanXCDN/leviathan-x-toolkit/pkg/leviathan"
)

type fixtureTransport func(*http.Request) (*http.Response, error)

func (f fixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCLIJSONWithSyntheticTransport(t *testing.T) {
	t.Setenv("LEVIATHAN_API_KEY", "lev_fixture")
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	http.DefaultTransport = fixtureTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/stats/summary" || r.Header.Get("x-api-key") != "lev_fixture" {
			t.Errorf("unexpected synthetic request")
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"count":42}`)), Request: r}, nil
	})
	var op leviathan.Operation
	for _, candidate := range leviathan.Operations() {
		if candidate.Name == "summary" {
			op = candidate
			break
		}
	}
	command := apiCommand(op)
	var output bytes.Buffer
	command.SetOut(&output)
	command.SetArgs([]string{"--json"})
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	if output.String() != "{\"count\":42}\n" {
		t.Fatalf("unexpected JSON output: %q", output.String())
	}
}
