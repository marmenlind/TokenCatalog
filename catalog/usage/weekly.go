package usage

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type WeeklyReport struct {
	From, Until time.Time
	Traffic     Traffic
	Local       Summary
}

func (r WeeklyReport) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "TokenCatalog weekly usage\n%s to %s (UTC)\n\nCloudflare traffic · %s\n", r.From.UTC().Format("2006-01-02 15:04"), r.Until.UTC().Format("2006-01-02 15:04"), r.Traffic.Host)
	t := r.Traffic
	fmt.Fprintf(&b, "Visits: %d\nHTML views: %d\nRequests: %d\nData delivered: %s (%d bytes)\nRequests served from cache: %d (%.1f%%)\nHTTP errors: %d\n", t.Visits, t.HTMLViews, t.Requests, displayBytes(t.Bytes), t.Bytes, t.Cached, ratio(t.Cached, t.Requests), t.Errors)
	if t.Sampled {
		b.WriteString("Cloudflare returned sampled estimates.\n")
	}
	b.WriteString("HTML views count successful HTML GET responses. Traffic includes cached responses and excludes Cloudflare subrequests.\n")
	if t.Delivery.Tokens > 0 {
		fmt.Fprintf(&b, "\nEstimated tokens shared: %d\nToken-page responses: %d · Downloads: %d · API responses: %d\nEstimated from successful requests and current published response sizes in tokens. Query variants and publication changes can affect the estimate.\n", t.Delivery.Tokens, t.Delivery.Pages, t.Delivery.Downloads, t.Delivery.API)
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
