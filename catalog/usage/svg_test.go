package usage

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"
	"time"
)

func TestSVGCountsAndEscaping(t *testing.T) {
	summary := Summary{Started: "2026-10-01T00:00:00Z", From: time.Date(2026, 10, 6, 0, 0, 0, 0, time.UTC), Until: time.Date(2026, 10, 13, 0, 0, 0, 0, time.UTC), Requests: 1234, Prefetches: 20, Lost: 2, Kinds: map[string]int64{"navigation": 1000, "download": 234}, Subjects: map[string]int64{`/md3/components/<script>`: 1}, MCP: map[string]int64{"tools/call / get_tokens / successful": 3, "tools/call / get_tokens / failed": 2, "tools/list / successful": 10}}
	report := WeeklyReport{From: summary.From, Until: summary.Until, Local: summary, Traffic: Traffic{Host: "tokencatalog.dev", Requests: 9876, Visits: 1234, Pages: summary.Subjects, Delivery: TokenDelivery{Tokens: 40000, Downloads: 2, Pages: 80}}}
	document := report.SVG()
	decoder := xml.NewDecoder(strings.NewReader(document))
	var texts []string
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if start, ok := token.(xml.StartElement); ok {
			if start.Name.Local == "script" {
				t.Fatal("injected SVG script")
			}
			if start.Name.Local == "text" {
				var value string
				if err := decoder.DecodeElement(&value, &start); err != nil {
					t.Fatal(err)
				}
				texts = append(texts, value)
			}
		}
	}
	joined := strings.Join(texts, "\n")
	if !strings.Contains(joined, "1,234") || !strings.Contains(joined, "9,876") || strings.Contains(joined, "Server requests") || strings.Contains(joined, "HTTP errors") || strings.Contains(joined, "From cache") || strings.Contains(joined, "Excludes") || !strings.Contains(joined, "MCP tool calls\n3") {
		t.Fatal(joined)
	}
	if !strings.Contains(document, "&lt;script&gt;") {
		t.Fatal("subject text was not escaped")
	}
	if !strings.Contains((WeeklyReport{}).SVG(), "No traffic recorded") {
		t.Fatal("empty report is misleading")
	}
}
