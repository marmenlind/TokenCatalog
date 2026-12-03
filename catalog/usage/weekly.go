package usage

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type WeeklyReport struct {
	From, Until   time.Time
	Traffic       Traffic
	Local         Summary
	PreviousLocal *Summary
	GeneratedAt   time.Time
}

func (r WeeklyReport) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "TokenCatalog %s\n%s to %s (UTC)\n\nCloudflare traffic · %s\n", strings.ToLower(r.periodLabel()), r.From.UTC().Format("2006-01-02 15:04"), r.Until.UTC().Format("2006-01-02 15:04"), r.Traffic.Host)
	t := r.Traffic
	fmt.Fprintf(&b, "Visits: %d\nPage views: %d\nRequests: %d\nData delivered: %s (%d bytes)\nRequests served from cache: %d (%.1f%%)\nHTTP errors: %d\n", t.Visits, t.Views, t.Requests, displayBytes(t.Bytes), t.Bytes, t.Cached, ratio(t.Cached, t.Requests), t.Errors)
	if t.HTMLViews+t.MarkdownViews == t.Views {
		fmt.Fprintf(&b, "Page views by format:\n  HTML: %d\n  Markdown: %d\n", t.HTMLViews, t.MarkdownViews)
	}
	if t.Sampled {
		b.WriteString("Cloudflare returned sampled estimates.\n")
	}
	b.WriteString("Page views count successful HTML and Markdown GET responses. Traffic includes cached responses and excludes Cloudflare subrequests.\n")
	tokens, _, _ := r.tokenTotals()
	if tokens > 0 {
		fmt.Fprintf(&b, "\nEstimated tokens shared: %d\nCloudflare estimate: %d · MCP tokens delivered: %d\nToken-page responses: %d · Downloads: %d · API responses: %d\nEstimated from successful requests and published response sizes; custom exports use observed average token counts. Query variants and publication changes can affect the estimate.\n", tokens, t.Delivery.Tokens, r.Local.MCPDelivered, t.Delivery.Pages, t.Delivery.Downloads, t.Delivery.API)
	} else {
		b.WriteString("\nToken estimate unavailable.\n")
	}

	sections, subjects := PageRankings(t.Pages)
	for _, group := range []struct {
		label  string
		counts map[string]int64
	}{{"Popular sections", sections}, {"Popular subjects", subjects}} {
		fmt.Fprintf(&b, "\n%s\n", group.label)
		for _, key := range ranked(group.counts, 12) {
			fmt.Fprintf(&b, "%d  %s\n", group.counts[key], key)
		}
	}

	b.WriteString("\nLocal MCP activity\n")
	if r.Local.Started == "" {
		b.WriteString("Local MCP data unavailable.\n")
	} else {
		fmt.Fprintf(&b, "Tracking started: %s\n", r.Local.Started)
		for _, key := range ranked(r.Local.MCP, 30) {
			fmt.Fprintf(&b, "%d  %s\n", r.Local.MCP[key], key)
		}
		if len(r.Local.MCP) == 0 {
			b.WriteString("No MCP calls recorded.\n")
		}
		if r.Local.Lost > 0 {
			fmt.Fprintf(&b, "Incomplete local recording: %d usage records lost.\n", r.Local.Lost)
		}
	}
	return b.String()
}

func (r WeeklyReport) tokenTotals() (current, previous int64, compare bool) {
	current = r.Traffic.Delivery.Tokens + r.Local.MCPDelivered
	if r.Traffic.Previous == nil || r.PreviousLocal == nil {
		return current, 0, false
	}
	previous = r.Traffic.Previous.Delivery.Tokens + r.PreviousLocal.MCPDelivered
	started, err := time.Parse(time.RFC3339, r.Local.DeliveryStarted)
	compare = err == nil && !started.After(r.From.Add(-r.Until.Sub(r.From))) && r.Local.Lost == 0 && r.PreviousLocal.Lost == 0 && current > 0 && previous > 0
	return
}
func ranked(counts map[string]int64, limit int) []string {
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if counts[keys[i]] == counts[keys[j]] {
			return keys[i] < keys[j]
		}
		return counts[keys[i]] > counts[keys[j]]
	})
	if len(keys) > limit {
		keys = keys[:limit]
	}
	return keys
}
func ratio(n, d int64) float64 {
	if d == 0 {
		return 0
	}
	return 100 * float64(n) / float64(d)
}
func displayBytes(n int64) string {
	if n >= 1e9 {
		return fmt.Sprintf("%.2f GB", float64(n)/1e9)
	}
	if n >= 1e6 {
		return fmt.Sprintf("%.1f MB", float64(n)/1e6)
	}
	if n >= 1e3 {
		return fmt.Sprintf("%.1f kB", float64(n)/1e3)
	}
	return fmt.Sprintf("%d B", n)
}

// CompletedPeriod uses UTC to match Cloudflare's daily buckets.
func CompletedPeriod(now time.Time, days int) (time.Time, time.Time) {
	until := now.UTC().Truncate(24 * time.Hour)
	return until.AddDate(0, 0, -days), until
}
func successfulTools(local Summary) (int64, map[string]int64) {
	var calls int64
	tools := map[string]int64{}
	for key, n := range local.MCP {
		if strings.HasPrefix(key, "tools/call / ") && strings.HasSuffix(key, " / successful") {
			calls += n
			tools[strings.TrimSuffix(strings.TrimPrefix(key, "tools/call / "), " / successful")] += n
		}
	}
	return calls, tools
}
func MCPComparisonAvailable(current, previous Summary, from time.Time) bool {
	started, err := time.Parse(time.RFC3339, current.Started)
	return err == nil && !started.After(from) && current.Lost == 0 && previous.Lost == 0
}
func changeLabel(current, previous int64) (string, bool) {
	if previous == 0 {
		if current > 0 {
			return "New", true
		}
		return "0%", false
	}
	delta := 100 * (float64(current) - float64(previous)) / float64(previous)
	label := strings.TrimSuffix(fmt.Sprintf("%.1f", delta), ".0")
	if label == "0" || label == "-0" {
		return "0%", false
	}
	if delta > 0 {
		label = "+" + label
	}
	return label + "%", delta > 0
}

func (r WeeklyReport) periodLabel() string {
	days := int(r.Until.Sub(r.From) / (24 * time.Hour))
	switch days {
	case 30:
		return "Monthly usage"
	case 7:
		return "Weekly usage"
	default:
		return fmt.Sprintf("Usage · %d days", days)
	}
}
