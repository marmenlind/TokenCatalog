package usage

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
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
	Token, Zone, Host   string
	TokenCounts         map[string]int64
	AssetsDir           string
	Client              *http.Client
	History             *Store
	CustomExportAverage float64
}
type TrafficDay struct {
	Date                     string
	Requests, Visits, Views  int64
	HTMLViews, MarkdownViews int64
	Bytes, Cached, Errors    int64
	Sampled                  bool
	Delivery                 TokenDelivery
}
type TokenDelivery struct{ Tokens, Pages, Downloads, API int64 }
type Traffic struct {
	Host                                           string
	Requests, Visits, Views, Bytes, Cached, Errors int64
	HTMLViews, MarkdownViews                       int64
	Sampled                                        bool
	Days                                           []TrafficDay
	Pages                                          map[string]int64
	Delivery                                       TokenDelivery
	Previous                                       *Traffic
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

func edgeQuery(compare bool) string {
	params := `$zone: string, $traffic: ZoneHttpRequestsAdaptiveGroupsFilter_InputObject, $pages: ZoneHttpRequestsAdaptiveGroupsFilter_InputObject, $content: ZoneHttpRequestsAdaptiveGroupsFilter_InputObject`
	previous := ""
	if compare {
		params += `, $previousTraffic: ZoneHttpRequestsAdaptiveGroupsFilter_InputObject, $previousContent: ZoneHttpRequestsAdaptiveGroupsFilter_InputObject`
		previous = `previousTraffic: httpRequestsAdaptiveGroups(limit:10000, filter:$previousTraffic) {
   count avg { sampleInterval } sum { visits edgeResponseBytes }
   dimensions { date cacheStatus edgeResponseStatus edgeResponseContentTypeName clientRequestHTTPMethodName }
  }
  previousContent: httpRequestsAdaptiveGroups(limit:10000, filter:$previousContent) { count dimensions { date clientRequestPath } }`
	}
	return `query Usage(` + params + `) { viewer { zones(filter: {zoneTag: $zone}) {
  traffic: httpRequestsAdaptiveGroups(limit:10000, filter:$traffic) {
   count avg { sampleInterval } sum { visits edgeResponseBytes }
   dimensions { date cacheStatus edgeResponseStatus edgeResponseContentTypeName clientRequestHTTPMethodName }
  }
  pages: httpRequestsAdaptiveGroups(limit:10000, filter:$pages) { count dimensions { clientRequestPath edgeResponseContentTypeName } }
  content: httpRequestsAdaptiveGroups(limit:10000, filter:$content) { count dimensions { date clientRequestPath } }
  ` + previous + ` } } }`
}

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
	filter := func(start, end time.Time) map[string]any {
		return map[string]any{"datetime_geq": start.UTC().Format(time.RFC3339), "datetime_lt": end.UTC().Format(time.RFC3339), "clientRequestHTTPHost": c.Host, "requestSource": "eyeball"}
	}
	pages := filter(from, until)
	pages["edgeResponseStatus_geq"] = 200
	pages["edgeResponseStatus_lt"] = 300
	pages["clientRequestHTTPMethodName"] = "GET"
	content := filter(from, until)
	content["edgeResponseStatus"] = 200
	content["clientRequestHTTPMethodName"] = "GET"

	var data struct {
		Viewer struct {
			Zones []struct{ Traffic, Pages, Content, PreviousTraffic, PreviousContent []edgeRow }
		}
	}
	previousFrom := from.Add(-until.Sub(from))
	compare := time.Since(previousFrom) <= time.Duration(limits.NotOlderThan)*time.Second
	variables := map[string]any{"zone": c.Zone, "traffic": filter(from, until), "pages": pages, "content": content}
	if compare {
		variables["previousTraffic"] = filter(previousFrom, from)
		priorContent := filter(previousFrom, from)
		priorContent["edgeResponseStatus"] = 200
		priorContent["clientRequestHTTPMethodName"] = "GET"
		variables["previousContent"] = priorContent
	}
	if err := c.query(ctx, edgeQuery(compare), variables, &data); err != nil {
		return result, err
	}
	if len(data.Viewer.Zones) != 1 {
		return result, errors.New("Cloudflare analytics returned incomplete traffic data")
	}
	zone := data.Viewer.Zones[0]
	if zone.Pages == nil {
		return result, errors.New("Cloudflare analytics returned incomplete page data")
	}
	result, err := c.aggregate(zone.Traffic, zone.Pages, zone.Content, from, until)
	if err != nil {
		return result, err
	}
	if compare {
		prior, err := c.aggregate(zone.PreviousTraffic, nil, zone.PreviousContent, previousFrom, from)
		if err != nil {
			return result, fmt.Errorf("previous period: %w", err)
		}
		result.Previous = &prior
	}
	if c.History != nil {
		if err := c.History.SaveCloudflare(c.Zone, result, from, until); err != nil {
			return result, fmt.Errorf("retain Cloudflare traffic: %w", err)
		}
		if result.Previous != nil {
			if err := c.History.SaveCloudflare(c.Zone, *result.Previous, previousFrom, from); err != nil {
				return result, err
			}
		} else {
			result.Previous, err = c.History.CloudflarePeriod(c.Zone, c.Host, previousFrom, from)
			if err != nil {
				return result, err
			}
		}
	}
	return result, nil
}

func (t *Traffic) addDay(day TrafficDay) {
	t.Days = append(t.Days, day)
	t.Requests += day.Requests
	t.Visits += day.Visits
	t.Views += day.Views
	t.HTMLViews += day.HTMLViews
	t.MarkdownViews += day.MarkdownViews
	t.Bytes += day.Bytes
	t.Cached += day.Cached
	t.Errors += day.Errors
	t.Sampled = t.Sampled || day.Sampled
	t.Delivery.Tokens += day.Delivery.Tokens
	t.Delivery.Pages += day.Delivery.Pages
	t.Delivery.Downloads += day.Delivery.Downloads
	t.Delivery.API += day.Delivery.API
}

func (c Cloudflare) aggregate(traffic, pages, content []edgeRow, from, until time.Time) (Traffic, error) {
	result := Traffic{Host: c.Host, Pages: map[string]int64{}}
	if traffic == nil || content == nil {
		return result, errors.New("Cloudflare analytics returned incomplete traffic data")
	}
	if len(traffic) == 10000 || len(pages) == 10000 || len(content) == 10000 {
		return result, errors.New("Cloudflare analytics reached its row limit; no truncated report was generated")
	}

	days := map[string]*TrafficDay{}
	for date := from.UTC().Truncate(24 * time.Hour); date.Before(until); date = date.AddDate(0, 0, 1) {
		key := date.Format("2006-01-02")
		days[key] = &TrafficDay{Date: key}
	}
	for _, row := range traffic {
		if row.Count < 0 || row.Sum.Visits < 0 || row.Sum.EdgeResponseBytes < 0 {
			return result, errors.New("Cloudflare analytics returned invalid totals")
		}
		if _, err := time.Parse("2006-01-02", row.Dimensions.Date); err != nil {
			return result, errors.New("Cloudflare analytics returned an invalid date")
		}
		day := days[row.Dimensions.Date]
		if day == nil {
			return result, errors.New("Cloudflare analytics returned a date outside the requested period")
		}
		day.Requests += row.Count
		day.Visits += row.Sum.Visits
		day.Bytes += row.Sum.EdgeResponseBytes
		if (row.Dimensions.EdgeResponseContentTypeName == "html" || row.Dimensions.EdgeResponseContentTypeName == "md") && row.Dimensions.ClientRequestHTTPMethodName == "GET" && row.Dimensions.EdgeResponseStatus >= 200 && row.Dimensions.EdgeResponseStatus < 300 {
			day.Views += row.Count
			if row.Dimensions.EdgeResponseContentTypeName == "html" {
				day.HTMLViews += row.Count
			} else {
				day.MarkdownViews += row.Count
			}
		}
		if row.Dimensions.EdgeResponseStatus >= 400 {
			day.Errors += row.Count
		}
		switch row.Dimensions.CacheStatus {
		case "hit", "stale", "updating", "revalidated":
			day.Cached += row.Count
		}
		if row.Avg.SampleInterval > 1 {
			day.Sampled = true
		}
	}
	for _, row := range pages {
		section, _ := dataResource(resourceParts(row.Dimensions.ClientRequestPath))
		format := row.Dimensions.EdgeResponseContentTypeName
		if format == "html" || format == "md" || section != "" {
			result.Pages[row.Dimensions.ClientRequestPath] += row.Count
		}
	}
	for _, row := range content {
		day := days[row.Dimensions.Date]
		if day == nil || row.Count < 0 {
			return result, errors.New("Cloudflare analytics returned invalid daily content data")
		}
		path := row.Dimensions.ClientRequestPath
		count := c.TokenCounts[path]
		if strings.HasSuffix(path, "/downloads/export") {
			day.Delivery.Tokens += int64(math.Round(c.CustomExportAverage * float64(row.Count)))
			day.Delivery.Downloads += row.Count
			continue
		}
		if exportPath.MatchString(path) {
			n, err := c.exportTokens(path)
			if err == nil {
				count = int64(n)
			}
		}
		if count <= 0 {
			continue
		}
		day.Delivery.Tokens += count * row.Count
		switch {
		case strings.Contains(path, "/downloads/"):
			day.Delivery.Downloads += row.Count
		case strings.Contains(path, "/api/"):
			day.Delivery.API += row.Count
		default:
			day.Delivery.Pages += row.Count
		}
	}

	for _, day := range days {
		result.addDay(*day)
	}
	sort.Slice(result.Days, func(i, j int) bool { return result.Days[i].Date < result.Days[j].Date })
	return result, nil
}

var exportPath = regexp.MustCompile(`^(/[a-zA-Z0-9_-]+)?/downloads/dtcg/[a-zA-Z0-9_-]+/(tokens\.tokens\.json|tokens\.css)$`)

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
