package main

import (
	"encoding/json"
	"encoding/xml"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/marmenlind/TokenCatalog/catalog/usage"
)

type usageTransport func(*http.Request) (*http.Response, error)

func (f usageTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestUsageCommandValidationAndWeeklyDeduplication(t *testing.T) {
	t.Setenv("TOKENS_CLOUDFLARE_API_TOKEN", "test-secret")
	t.Setenv("TOKENS_CLOUDFLARE_ZONE_ID", strings.Repeat("a", 32))
	t.Setenv("TOKENS_CLOUDFLARE_HOST", "tokencatalog.dev")
	sawMonth := false
	client := &http.Client{Transport: usageTransport(func(r *http.Request) (*http.Response, error) {
		body, _ := io.ReadAll(r.Body)
		payload := `{"data":{"viewer":{"zones":[{"traffic":[],"pages":[],"content":[],"previousTraffic":[],"previousContent":[]}]}}}`
		if !strings.Contains(string(body), "settings") {
			var input struct{ Variables map[string]any }
			if err := json.Unmarshal(body, &input); err != nil {
				t.Fatal(err)
			}
			filter := input.Variables["traffic"].(map[string]any)
			from, _ := time.Parse(time.RFC3339, filter["datetime_geq"].(string))
			until, _ := time.Parse(time.RFC3339, filter["datetime_lt"].(string))
			if until.Hour() != 0 || until.Minute() != 0 {
				t.Fatal("partial day included")
			}
			if until.Sub(from) == 30*24*time.Hour {
				sawMonth = true
				if strings.Contains(string(body), "previousTraffic:") {
					t.Fatal("queried preceding month outside retention")
				}
			}
		}
		if strings.Contains(string(body), "settings") {
			payload = `{"data":{"viewer":{"zones":[{"settings":{"httpRequestsAdaptiveGroups":{"enabled":true,"maxDuration":2592000,"notOlderThan":2678400}}}]}}}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(payload)), Header: http.Header{}}, nil
	})}
	run := func(args []string) error { return runUsageWithClient(args, client) }
	for _, args := range [][]string{{"--since", "0d"}, {"--since", "91d"}, {"--since", "7h"}, {"unexpected"}, {"--svg", "--send"}, {"--svg", "--weekly"}, {"--svg", "--svg-dir", "unused"}, {"--svg-dir", "unused", "--send"}} {
		if err := run(args); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
	if err := run([]string{"--usage-dir", t.TempDir()}); err == nil {
		t.Fatal("missing database silently created")
	}
	dir := t.TempDir()
	store, err := usage.Open(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveDigest(time.Now().UTC().Truncate(time.Hour)); err != nil {
		t.Fatal(err)
	}
	store.Close()
	if err := run([]string{"--usage-dir", dir, "--weekly"}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"--usage-dir", dir, "--since", "7d"}); err != nil {
		t.Fatal(err)
	}
	graphics := t.TempDir()
	if err := run([]string{"--usage-dir", dir, "--svg-dir", graphics}); err != nil {
		t.Fatal(err)
	}
	for _, theme := range []string{"light", "dark"} {
		data, err := os.ReadFile(filepath.Join(graphics, "usage-"+theme+".svg"))
		if err != nil {
			t.Fatal(err)
		}
		var root struct{ XMLName xml.Name }
		if err := xml.Unmarshal(data, &root); err != nil || root.XMLName.Local != "svg" || strings.Contains(string(data), "@media") {
			t.Fatalf("invalid explicit theme %s: %v", theme, err)
		}
	}
	if !sawMonth {
		t.Fatal("default report did not request 30 completed days")
	}
	for _, key := range []string{"HOST", "PORT", "USERNAME", "PASSWORD", "FROM", "TO"} {
		t.Setenv("TOKENS_SMTP_"+key, "")
	}
	if err := run([]string{"--usage-dir", dir, "--send"}); err == nil || !strings.Contains(err.Error(), "SMTP") {
		t.Fatalf("missing SMTP not detected: %v", err)
	}
}

func TestUsageCloudflareFailureDoesNotAdvanceWeeklyCheckpoint(t *testing.T) {
	dir := t.TempDir()
	store, err := usage.Open(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	store.Close()
	for _, key := range []string{"API_TOKEN", "ZONE_ID", "HOST"} {
		t.Setenv("TOKENS_CLOUDFLARE_"+key, "")
	}
	if err := runUsage([]string{"--usage-dir", dir, "--weekly"}); err == nil || !strings.Contains(err.Error(), "TOKENS_CLOUDFLARE") {
		t.Fatal(err)
	}
	store, err = usage.Open(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err = store.LastDigest(); err == nil {
		t.Fatal("failed traffic collection advanced the digest checkpoint")
	}
	release, err := store.ClaimDigest()
	if err != nil {
		t.Fatal("failed collection left a lease", err)
	}
	release()
}
