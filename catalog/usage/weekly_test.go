package usage

import (
	"testing"
	"time"
)

func TestCompletedPeriodAndComparisons(t *testing.T) {
	// Just after midnight in Stockholm is still the previous UTC date.
	now := time.Date(2026, 12, 3, 0, 30, 0, 0, time.FixedZone("CET", 3600))
	from, until := CompletedPeriod(now, 7)
	if from.Format(time.RFC3339) != "2026-11-25T00:00:00Z" || until.Format(time.RFC3339) != "2026-12-02T00:00:00Z" || until.Sub(from) != 7*24*time.Hour {
		t.Fatalf("partial or incorrect UTC period: %s to %s", from, until)
	}
	monthFrom, monthUntil := CompletedPeriod(now, 30)
	if monthFrom.Format(time.RFC3339) != "2026-11-02T00:00:00Z" || monthUntil != until || monthUntil.Sub(monthFrom) != 30*24*time.Hour {
		t.Fatalf("incorrect rolling month: %s to %s", monthFrom, monthUntil)
	}
	for _, test := range []struct {
		current, previous int64
		label             string
		growth            bool
	}{{125, 100, "+25%", true}, {75, 100, "-25%", false}, {0, 0, "0%", false}, {3, 0, "New", true}, {0, 3, "-100%", false}} {
		label, growth := changeLabel(test.current, test.previous)
		if label != test.label || growth != test.growth {
			t.Fatalf("comparison %d/%d: %s %v", test.current, test.previous, label, growth)
		}
	}
	baseline := from.Add(-7 * 24 * time.Hour)
	current := Summary{Started: baseline.Format(time.RFC3339)}
	if !MCPComparisonAvailable(current, Summary{}, baseline) {
		t.Fatal("complete recording rejected")
	}
	current.Started = from.Format(time.RFC3339)
	if MCPComparisonAvailable(current, Summary{}, baseline) {
		t.Fatal("partial previous week used as baseline")
	}
	current.Started = baseline.Format(time.RFC3339)
	if MCPComparisonAvailable(current, Summary{Lost: 1}, baseline) {
		t.Fatal("lost records used as baseline")
	}
}

func TestDeliveryWindowAndCombinedEstimate(t *testing.T) {
	dir := t.TempDir()
	store, err := Open(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	from, until := CompletedPeriod(time.Now(), 30)
	for _, event := range []Event{
		{Time: from.Add(time.Hour), Event: "token_delivery", Route: "mcp", Tokens: 30},
		{Time: from.Add(-time.Hour), Event: "token_delivery", Route: "mcp", Tokens: 1000},
		{Time: until.Add(time.Hour), Event: "token_delivery", Route: "mcp", Tokens: 2000},
		{Time: from.Add(time.Hour), Event: "token_delivery", Route: "custom_export", Tokens: 12},
		{Time: from.Add(time.Hour), Event: "token_delivery", Route: "custom_export", Tokens: 0},
	} {
		store.Record(event)
	}
	store.Close()
	store, err = Open(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	local, err := store.Report(from, until)
	if err != nil {
		t.Fatal(err)
	}
	if local.MCPDelivered != 30 || local.ExportResponses != 2 || local.ExportAverage() != 6 || len(local.MCP) != 0 || local.Requests != 0 {
		t.Fatalf("delivery contaminated calls/traffic or period: %+v", local)
	}
	report := WeeklyReport{From: from, Until: until, Local: local, Traffic: Traffic{Delivery: TokenDelivery{Tokens: 100}}}
	current, _, compare := report.tokenTotals()
	if current != 130 || compare {
		t.Fatalf("combined estimate double-counted exports or used incomplete baseline: %d %v", current, compare)
	}
}
