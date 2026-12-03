package usage

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type edgeTransport struct {
	client *http.Client
	server string
}

func (t edgeTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	copy := r.Clone(r.Context())
	target, _ := http.NewRequest(r.Method, t.server+r.URL.Path, r.Body)
	copy.URL = target.URL
	return t.client.Do(copy)
}

const allowedSettings = `{"data":{"viewer":{"zones":[{"settings":{"httpRequestsAdaptiveGroups":{"enabled":true,"maxDuration":2592000,"notOlderThan":2678400}}}]}}}`

func TestCloudflareTrafficAndBoundedTokenEstimate(t *testing.T) {
	assets := t.TempDir()
	os.MkdirAll(filepath.Join(assets, "dtcg", "light-default"), 0700)
	os.WriteFile(filepath.Join(assets, "dtcg", "light-default", "tokens.tokens.json"), []byte(`{"$description":"ignored","group":{"color":{"$value":{"colorSpace":"srgb","components":[1,0,0]}},"alias":{"$value":"{group.color}"},"$root":{"$value":3}}}`), 0600)
	var queries int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		queries++
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Error("missing analytics authentication")
		}
		var input struct {
			Query     string
			Variables map[string]any
		}
		json.NewDecoder(r.Body).Decode(&input)
		if strings.Contains(input.Query, "settings") {
			fmt.Fprint(w, allowedSettings)
			return
		}
		f := input.Variables["traffic"].(map[string]any)
		if f["clientRequestHTTPHost"] != "tokencatalog.dev" || f["requestSource"] != "eyeball" {
			t.Errorf("wrong traffic scope: %v", f)
		}
		content := input.Variables["content"].(map[string]any)
		if content["edgeResponseStatus"] != float64(200) || content["clientRequestHTTPMethodName"] != "GET" {
			t.Error("non-content responses included")
		}

		pageFilter := input.Variables["pages"].(map[string]any)
		if _, filtered := pageFilter["edgeResponseContentTypeName_in"]; filtered {
			t.Fatal("resource rankings limited by response format")
		}
		if pageFilter["clientRequestHTTPMethodName"] != "GET" || pageFilter["edgeResponseStatus_geq"] != float64(200) || pageFilter["edgeResponseStatus_lt"] != float64(300) {
			t.Fatal("failed/non-GET requests included in rankings", pageFilter)
		}
		previous := input.Variables["previousTraffic"].(map[string]any)
		if previous["datetime_lt"] != f["datetime_geq"] || previous["datetime_geq"] == f["datetime_geq"] || !strings.Contains(input.Query, "previousContent:") {
			t.Errorf("previous period is not adjacent in the same query: %v", input.Variables)
		}
		currentDate := f["datetime_geq"].(string)[:10]
		previousDate := previous["datetime_geq"].(string)[:10]
		fmt.Fprint(w, `{"data":{"viewer":{"zones":[{"previousTraffic":[{"count":6,"sum":{"visits":2},"dimensions":{"date":"`+previousDate+`"}}],"previousContent":[{"count":2,"dimensions":{"date":"`+previousDate+`","clientRequestPath":"/md3/components/buttons"}}],"traffic":[{"count":3,"sum":{"visits":1,"edgeResponseBytes":30},"dimensions":{"date":"`+currentDate+`","edgeResponseStatus":200,"edgeResponseContentTypeName":"md","clientRequestHTTPMethodName":"GET"}},{"count":10,"avg":{"sampleInterval":2},"sum":{"visits":4,"edgeResponseBytes":100},"dimensions":{"date":"`+currentDate+`","cacheStatus":"hit","edgeResponseStatus":200,"edgeResponseContentTypeName":"html","clientRequestHTTPMethodName":"GET"}},{"count":2,"sum":{"edgeResponseBytes":20},"dimensions":{"date":"`+currentDate+`","cacheStatus":"dynamic","edgeResponseStatus":500}}],"pages":[{"count":7,"dimensions":{"edgeResponseContentTypeName":"html","clientRequestPath":"/md3/"}},{"count":1,"dimensions":{"edgeResponseContentTypeName":"txt","clientRequestPath":"/md3/llms-full.txt"}},{"count":1,"dimensions":{"edgeResponseContentTypeName":"json","clientRequestPath":"/md3/openapi.json"}},{"count":1,"dimensions":{"edgeResponseContentTypeName":"linkset","clientRequestPath":"/.well-known/api-catalog"}},{"count":1,"dimensions":{"edgeResponseContentTypeName":"json","clientRequestPath":"/md3/api/v1/subjects"}},{"count":1,"dimensions":{"edgeResponseContentTypeName":"css","clientRequestPath":"/md3/static/site.css"}},{"count":1,"dimensions":{"edgeResponseContentTypeName":"js","clientRequestPath":"/tools/motion-lab/assets/index.js"}}],"content":[{"count":4,"dimensions":{"date":"`+currentDate+`","clientRequestPath":"/md3/downloads/export"}},{"count":4,"dimensions":{"date":"`+currentDate+`","clientRequestPath":"/md3/components/buttons"}},{"count":3,"dimensions":{"date":"`+currentDate+`","clientRequestPath":"/md3/api/v1/components/buttons"}},{"count":5,"dimensions":{"date":"`+currentDate+`","clientRequestPath":"/md3/downloads/dtcg/light-default/tokens.tokens.json"}},{"count":2,"dimensions":{"date":"`+currentDate+`","clientRequestPath":"/md3/downloads/dtcg/removed/tokens.tokens.json"}}]}]}}}`)
	}))
	defer server.Close()
	client := &http.Client{Transport: edgeTransport{server.Client(), server.URL}}
	now := time.Now().UTC()
	result, err := (Cloudflare{Token: "secret", Zone: strings.Repeat("a", 32), Host: "tokencatalog.dev", AssetsDir: assets, CustomExportAverage: 2.5, TokenCounts: map[string]int64{"/md3/components/buttons": 2, "/md3/api/v1/components/buttons": 6}, Client: client}).Fetch(context.Background(), now.Add(-24*time.Hour), now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if result.Requests != 15 || result.Visits != 5 || result.Views != 13 || result.HTMLViews != 10 || result.MarkdownViews != 3 || result.Bytes != 150 || result.Cached != 10 || result.Errors != 2 || !result.Sampled || result.Delivery.Tokens != 51 || result.Delivery.Downloads != 9 || result.Delivery.Pages != 4 || result.Delivery.API != 3 || result.Previous == nil || result.Previous.Requests != 6 || result.Previous.Delivery.Tokens != 4 || queries != 2 {
		t.Fatalf("wrong aggregation: %+v (%d queries)", result, queries)
	}
	if len(result.Pages) != 5 || result.Pages["/md3/"] != 7 {
		t.Fatalf("resource ranking collection lost documents or included assets: %v", result.Pages)
	}
	sections, _ := PageRankings(result.Pages)
	if sections["For agents"] != 3 || sections["API"] != 1 {
		t.Fatal("agent/API resources missing from rankings", sections)
	}
	report := WeeklyReport{From: now.Add(-24 * time.Hour), Until: now, Traffic: result, Local: Summary{Started: now.Format(time.RFC3339), Requests: 900, MCP: map[string]int64{"tools/call / get_tokens / successful": 3}}}
	if strings.Contains(report.Text(), "900") || !strings.Contains(report.Text(), "Cloudflare traffic") || !strings.Contains(report.Text(), "Local MCP activity") || !strings.Contains(report.Text(), "3  tools/call / get_tokens / successful") {
		t.Fatal("origin and edge counts mixed")
	}
}
func TestCloudflareRejectsErrorsAndUnavailableHistory(t *testing.T) {
	for _, scenario := range []string{"graphql", "http", "missing-zone", "expired-history", "truncated"} {
		t.Run(scenario, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var input struct{ Query string }
				json.NewDecoder(r.Body).Decode(&input)
				if scenario == "http" {
					w.WriteHeader(403)
					return
				}
				if scenario == "graphql" {
					fmt.Fprint(w, `{"data":null,"errors":[{"message":"access denied"}]}`)
					return
				}
				if scenario == "missing-zone" {
					fmt.Fprint(w, `{"data":{"viewer":{"zones":[]}}}`)
					return
				}
				if strings.Contains(input.Query, "settings") {
					fmt.Fprint(w, allowedSettings)
					return
				}
				rows := make([]edgeRow, 10000)
				json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"viewer": map[string]any{"zones": []any{map[string]any{"traffic": rows}}}}})
			}))
			defer server.Close()
			from := time.Now().Add(-24 * time.Hour)
			if scenario == "expired-history" {
				from = time.Now().Add(-40 * 24 * time.Hour)
			}
			_, err := (Cloudflare{Token: "secret", Zone: strings.Repeat("a", 32), Host: "tokencatalog.dev", Client: &http.Client{Transport: edgeTransport{server.Client(), server.URL}}}).Fetch(context.Background(), from, time.Now())
			if err == nil {
				t.Fatal("invalid/incomplete analytics accepted")
			}
		})
	}
}
