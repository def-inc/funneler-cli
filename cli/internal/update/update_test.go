package update

import (
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func TestIsNewer(t *testing.T) {
	tests := []struct {
		current, latest string
		want            bool
	}{
		{"v0.1.0", "v0.2.0", true}, {"0.2.0", "v0.2.0", false},
		{"v0.2.0", "v0.1.0", false}, {"dev", "v0.2.0", false},
		{"v0.2.0-rc.1", "v0.2.0", true},
	}
	for _, tt := range tests {
		if got := IsNewer(tt.current, tt.latest); got != tt.want {
			t.Errorf("IsNewer(%q, %q) = %v, want %v", tt.current, tt.latest, got, tt.want)
		}
	}
}

func TestChecksumFor(t *testing.T) {
	got, err := checksumFor([]byte("abc  funnel-linux-amd64\ndef  funnel-darwin-arm64\n"), "funnel-linux-amd64")
	if err != nil || got != "abc" {
		t.Fatalf("checksumFor() = %q, %v", got, err)
	}
}

func TestCheckUsesCacheWithinInterval(t *testing.T) {
	requests := 0

	cacheDir := t.TempDir()
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	client := &Client{
		Repository: "ignored", Now: func() time.Time { return now },
		CacheDir: func() (string, error) { return cacheDir, nil },
	}
	// latestRelease uses the GitHub URL, so return a synthetic response.
	client.HTTPClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		requests++
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"tag_name":"funnel-cli-v0.2.0"}`)), Header: make(http.Header), Request: req}, nil
	})}

	if _, err := client.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
	if requests != 1 {
		t.Fatalf("release requests = %d, want 1", requests)
	}
	if _, err := os.Stat(cacheDir + "/funnel/" + cacheFileName); err != nil {
		t.Fatalf("cache file was not written: %v", err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
