package usage

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Cloudflare reads aggregate edge traffic. Token estimates use local published exports.
type Cloudflare struct {
	Token, Zone, Host string
	AssetsDir         string
	Client            *http.Client
}
type TrafficDay struct {
	Date                                string
	Requests, Visits, HTMLViews, Cached int64
}
type TokenDelivery struct{ Tokens, Downloads, EligibleDownloads int64 }
type Traffic struct {
	Host                                               string
	Requests, Visits, HTMLViews, Bytes, Cached, Errors int64
	Sampled                                            bool
	Days                                               []TrafficDay
	Pages                                              map[string]int64
	Delivery                                           TokenDelivery
}

type edgeRow struct {
	Count int64 `json:"count"`
	Avg   struct {
		SampleInterval float64 `json:"sampleInterval"`
	} `json:"avg"`
	Sum        struct{ Visits, EdgeResponseBytes int64 } `json:"sum"`
	Dimensions struct {
		Date, CacheStatus, EdgeResponseContentTypeName, ClientRequestHTTPMethodName, ClientRequestPath string
		EdgeResponseStatus                                                                             int
	} `json:"dimensions"`
}

const edgeQuery = `query Usage($zone: string, $traffic: ZoneHttpRequestsAdaptiveGroupsFilter_InputObject, $pages: ZoneHttpRequestsAdaptiveGroupsFilter_InputObject, $downloads: ZoneHttpRequestsAdaptiveGroupsFilter_InputObject) {
 viewer { zones(filter: {zoneTag: $zone}) {
  traffic: httpRequestsAdaptiveGroups(limit: 10000, filter: $traffic) {
   count avg { sampleInterval } sum { visits edgeResponseBytes }
   dimensions { date cacheStatus edgeResponseStatus edgeResponseContentTypeName clientRequestHTTPMethodName }
  }
  pages: httpRequestsAdaptiveGroups(limit: 12, orderBy: [count_DESC], filter: $pages) { count dimensions { clientRequestPath } }
  downloads: httpRequestsAdaptiveGroups(limit: 1000, filter: $downloads) { count dimensions { clientRequestPath } }
 } }
}`

func (c Cloudflare) query(ctx context.Context, query string, variables any, result any) error {
	body, err := json.Marshal(map[string]any{"query": query, "variables": variables})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.cloudflare.com/client/v4/graphql", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	client := *c.Client
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return errors.New("unexpected Cloudflare API redirect") }
	response, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("Cloudflare analytics: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("Cloudflare analytics returned HTTP %d", response.StatusCode)
	}
	var envelope struct {
		Data   json.RawMessage
		Errors []struct{ Message string }
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 16<<20)).Decode(&envelope); err != nil {
		return fmt.Errorf("Cloudflare analytics response: %w", err)
	}
	if len(envelope.Errors) > 0 {
		return fmt.Errorf("Cloudflare analytics: %s", envelope.Errors[0].Message)
	}
	if len(envelope.Data) == 0 || string(envelope.Data) == "null" {
		return errors.New("Cloudflare analytics returned no data")
	}
	return json.Unmarshal(envelope.Data, result)
}

func (c Cloudflare) Fetch(ctx context.Context, from, until time.Time) (Traffic, error) {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	result := Traffic{Host: c.Host, Pages: map[string]int64{}}
	if c.Token == "" || c.Zone == "" || c.Host == "" {
		return result, errors.New("Cloudflare traffic requires TOKENS_CLOUDFLARE_API_TOKEN, TOKENS_CLOUDFLARE_ZONE_ID and TOKENS_CLOUDFLARE_HOST")
	}
	if !regexp.MustCompile(`^[a-fA-F0-9]{32}$`).MatchString(c.Zone) || !regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9.-]*[a-zA-Z0-9]$`).MatchString(c.Host) {
		return result, errors.New("invalid Cloudflare zone ID or hostname")
	}
	if c.Client == nil {
		c.Client = &http.Client{Timeout: 45 * time.Second}
	}
	if !from.Before(until) {
		return result, errors.New("traffic report requires a nonempty time range")
	}
	var settings struct {
		Viewer struct {
			Zones []struct {
				Settings struct {
					HTTP struct {
						Enabled                   bool
						MaxDuration, NotOlderThan int64
					} `json:"httpRequestsAdaptiveGroups"`
				}
			}
		}
	}
	if err := c.query(ctx, `query($zone: string) {viewer {zones(filter: {zoneTag: $zone}) {settings {httpRequestsAdaptiveGroups {enabled maxDuration notOlderThan}}}}}`, map[string]any{"zone": c.Zone}, &settings); err != nil {
		return result, err
	}
	if len(settings.Viewer.Zones) != 1 || !settings.Viewer.Zones[0].Settings.HTTP.Enabled {
		return result, errors.New("Cloudflare HTTP analytics is unavailable for this zone")
	}
	limits := settings.Viewer.Zones[0].Settings.HTTP
	if until.Sub(from) > time.Duration(limits.MaxDuration)*time.Second || time.Since(from) > time.Duration(limits.NotOlderThan)*time.Second {
		return result, errors.New("requested period exceeds Cloudflare analytics retention or query window; no partial report was generated")
	}
	filter := func() map[string]any {
		return map[string]any{"datetime_geq": from.UTC().Format(time.RFC3339), "datetime_lt": until.UTC().Format(time.RFC3339), "clientRequestHTTPHost": c.Host, "requestSource": "eyeball"}
	}
	pages := filter()
	pages["edgeResponseContentTypeName"] = "html"
	pages["edgeResponseStatus_geq"] = 200
	pages["edgeResponseStatus_lt"] = 300
	pages["clientRequestHTTPMethodName"] = "GET"
	// Canonical DTCG files ignore query parameters; Free analytics does not expose clientRequestQuery.
	downloads := filter()
	downloads["clientRequestPath_like"] = "%/downloads/dtcg/%/tokens.tokens.json"
	downloads["edgeResponseStatus"] = 200
	downloads["clientRequestHTTPMethodName"] = "GET"
	var data struct {
		Viewer struct {
			Zones []struct{ Traffic, Pages, Downloads []edgeRow }
		}
	}
	if err := c.query(ctx, edgeQuery, map[string]any{"zone": c.Zone, "traffic": filter(), "pages": pages, "downloads": downloads}, &data); err != nil {
		return result, err
	}
	if len(data.Viewer.Zones) != 1 || data.Viewer.Zones[0].Traffic == nil {
		return result, errors.New("Cloudflare analytics returned incomplete traffic data")
	}
	zone := data.Viewer.Zones[0]
	if len(zone.Traffic) == 10000 || len(zone.Downloads) == 1000 {
		return result, errors.New("Cloudflare analytics reached its row limit; no truncated report was generated")
	}
	days := map[string]*TrafficDay{}
	for _, row := range zone.Traffic {
		if row.Count < 0 || row.Sum.Visits < 0 || row.Sum.EdgeResponseBytes < 0 {
			return result, errors.New("Cloudflare analytics returned invalid totals")
		}
		if _, err := time.Parse("2006-01-02", row.Dimensions.Date); err != nil {
			return result, errors.New("Cloudflare analytics returned an invalid date")
		}
		day := days[row.Dimensions.Date]
		if day == nil {
			day = &TrafficDay{Date: row.Dimensions.Date}
			days[day.Date] = day
		}
		result.Requests += row.Count
		result.Visits += row.Sum.Visits
		result.Bytes += row.Sum.EdgeResponseBytes
		day.Requests += row.Count
		day.Visits += row.Sum.Visits
		if row.Dimensions.EdgeResponseContentTypeName == "html" && row.Dimensions.ClientRequestHTTPMethodName == "GET" && row.Dimensions.EdgeResponseStatus >= 200 && row.Dimensions.EdgeResponseStatus < 300 {
			result.HTMLViews += row.Count
			day.HTMLViews += row.Count
		}
		if row.Dimensions.EdgeResponseStatus >= 400 {
			result.Errors += row.Count
		}
		switch row.Dimensions.CacheStatus {
		case "hit", "stale", "updating", "revalidated":
			result.Cached += row.Count
			day.Cached += row.Count
		}
		if row.Avg.SampleInterval > 1 {
			result.Sampled = true
		}
	}
	for date := from.UTC().Truncate(24 * time.Hour); date.Before(until); date = date.AddDate(0, 0, 1) {
		key := date.Format("2006-01-02")
		if days[key] == nil {
			days[key] = &TrafficDay{Date: key}
		}
	}
	for _, day := range days {
		result.Days = append(result.Days, *day)
	}
	sort.Slice(result.Days, func(i, j int) bool { return result.Days[i].Date < result.Days[j].Date })
	for _, row := range zone.Pages {
		result.Pages[row.Dimensions.ClientRequestPath] += row.Count
	}
	for _, row := range zone.Downloads {
		result.Delivery.EligibleDownloads += row.Count
		count, err := c.exportTokens(row.Dimensions.ClientRequestPath)
		if err != nil {
			continue
		} // Historical exports can disappear; coverage is reported explicitly.
		result.Delivery.Downloads += row.Count
		result.Delivery.Tokens += int64(count) * row.Count
	}
	return result, nil
}

var exportPath = regexp.MustCompile(`^(/[a-zA-Z0-9_-]+)?/downloads/dtcg/[a-zA-Z0-9_-]+/tokens\.tokens\.json$`)

func (c Cloudflare) exportTokens(path string) (int, error) {
	if c.AssetsDir == "" || !exportPath.MatchString(path) {
		return 0, errors.New("canonical DTCG export unavailable")
	}
	parts := strings.Split(path, "/")
	variant := parts[len(parts)-2]
	file, err := os.Open(filepath.Join(c.AssetsDir, "dtcg", variant, "tokens.tokens.json"))
	if err != nil {
		return 0, err
	}
	defer file.Close()
	var root map[string]any
	if err := json.NewDecoder(io.LimitReader(file, 16<<20)).Decode(&root); err != nil {
		return 0, err
	}
	count := countExportTokens(root)
	if count == 0 {
		return 0, errors.New("export contains no tokens")
	}
	return count, nil
}

// A composite $value is one token; group metadata is never counted.
func countExportTokens(node map[string]any) int {
	count := 0
	if _, ok := node["$value"]; ok {
		count++
	}
	for key, value := range node {
		if !strings.HasPrefix(key, "$") || key == "$root" {
			if child, ok := value.(map[string]any); ok {
				count += countExportTokens(child)
			}
		}
	}
	return count
}
