package usage

import (
	"fmt"
	"html"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/marmenlind/TokenCatalog/forge/material"
	"github.com/marmenlind/TokenCatalog/forge/site"
)

// SVG is a self-contained, script-free graphic using the shipped brand theme and mark.
func (r WeeklyReport) SVG() string { return r.SVGTheme("auto") }

// SVGTheme fixes the palette for GitHub picture sources; auto follows the viewer.
func (r WeeklyReport) SVGTheme(appearance string) string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 434" role="img" aria-labelledby="title desc"><title id="title">TokenCatalog usage</title><desc id="desc">Completed-day traffic, estimated tokens shared, section and subject rankings, and separate MCP activity.</desc><style>`)
	theme := func(mode string) {
		c := material.Colors(mode, "default")
		fmt.Fprintf(&b, `:root{--surface:%s;--ink:%s;--muted:%s;--panel:%s;--track:%s;--primary:%s;--primary-container:%s;--tertiary:%s;--tertiary-container:%s;--outline:%s;}`, c["md.sys.color.surface"], c["md.sys.color.on-surface"], c["md.sys.color.on-surface-variant"], c["md.sys.color.surface-container-low"], c["md.sys.color.surface-container-highest"], c["md.sys.color.primary"], c["md.sys.color.primary-container"], c["md.sys.color.tertiary"], c["md.sys.color.tertiary-container"], c["md.sys.color.outline-variant"])
	}
	if appearance == "dark" {
		theme("dark")
	} else {
		theme("light")
	}
	if appearance == "auto" {
		b.WriteString(`@media(prefers-color-scheme:dark){`)
		theme("dark")
		b.WriteString(`}`)
	}
	b.WriteString(`text{font-family:Roboto,system-ui,-apple-system,Segoe UI,sans-serif;fill:var(--ink)}.muted{fill:var(--muted)}.metric{font-size:30px;font-weight:600;letter-spacing:-.7px;font-variant-numeric:tabular-nums}.submetric{font-size:14px;font-weight:600;font-variant-numeric:tabular-nums}.brand{font-size:18px;font-weight:600}.title{font-size:16px;font-weight:600}.label{font-size:12px}.small{font-size:10px}.panel{fill:var(--panel)}.request{fill:var(--primary)}.grid{stroke:var(--outline);stroke-width:1}.growth{fill:var(--tertiary-container)}.growth-text{fill:var(--tertiary)}.neutral{fill:var(--track)}.rank-bar{fill:var(--primary)}.tool-bar{fill:var(--tertiary)}.average{stroke:var(--primary);stroke-dasharray:4 4;opacity:.65}</style><rect width="880" height="434" rx="22" fill="var(--surface)"/>`)
	text := func(x, y int, css, value string) {
		fmt.Fprintf(&b, `<text x="%d" y="%d" class="%s">%s</text>`, x, y, css, html.EscapeString(value))
	}
	endText := func(x, y int, css, value string) {
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="end" class="%s">%s</text>`, x, y, css, html.EscapeString(value))
	}
	panel := func(x, y, w, h int) {
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="18" class="panel"/>`, x, y, w, h)
	}
	logo, _ := site.Files.ReadFile("logo.svg")
	b.WriteString(strings.Replace(string(logo), `width="40" height="40"`, `x="18" y="12" width="30" height="30"`, 1))
	text(56, 34, "brand", "TokenCatalog")
	updated := r.GeneratedAt
	if updated.IsZero() {
		updated = r.Until
	}
	endText(860, 33, "label muted", r.periodLabel()+": "+r.From.UTC().Format("2 Jan")+" – "+r.Until.Add(-time.Nanosecond).UTC().Format("2 Jan 2006")+" | Updated "+updated.UTC().Format("2 Jan 2006"))
	t := r.Traffic
	prior := Traffic{}
	if t.Previous != nil {
		prior = *t.Previous
	}
	calls, tools := successfulTools(r.Local)
	previousCalls := int64(0)
	if r.PreviousLocal != nil {
		previousCalls, _ = successfulTools(*r.PreviousLocal)
	}
	tokenValue := "—"
	tokens, priorTokens, compareTokens := r.tokenTotals()
	if tokens > 0 {
		tokenValue = "≈ " + compact(tokens)
	}
	mcpValue := "—"
	if r.Local.Started != "" {
		mcpValue = displayCount(calls)
	}
	metrics := []struct {
		label, value      string
		current, previous int64
		compare           bool
	}{
		{"Site visits", displayCount(t.Visits), t.Visits, prior.Visits, t.Previous != nil},
		{"Page views", displayCount(t.Views), t.Views, prior.Views, t.Previous != nil},
		{"Estimated tokens shared", tokenValue, tokens, priorTokens, compareTokens},
		{"MCP tool calls", mcpValue, calls, previousCalls, r.PreviousLocal != nil && r.Local.Started != ""},
	}
	for i, item := range metrics {
		x := 20 + i*213
		panel(x, 62, 201, 102)
		text(x+14, 84, "label muted", item.label)
		text(x+14, 118, "metric", item.value)
		if item.compare {
			label, growth := changeLabel(item.current, item.previous)
			color, ink := "neutral", "muted"
			if growth {
				color, ink = "growth", "growth-text"
			}
			width := 16 + len([]rune(label))*6
			badgeX, badgeY := x+14, 130
			if i <= 1 {
				badgeX, badgeY = x+187-width, 71
			}
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="18" rx="9" class="%s"/>`, badgeX, badgeY, width, color)
			text(badgeX+8, badgeY+13, "small "+ink, label)
		}
		if i == 0 {
			text(x+14, 149, "small muted", "Direct and referred arrivals")
		}
		if i == 1 && t.Views > 0 && t.HTMLViews+t.MarkdownViews == t.Views {
			for _, format := range []struct {
				offset int
				label  string
				count  int64
			}{
				{57, "HTML", t.HTMLViews}, {144, "Markdown", t.MarkdownViews},
			} {
				fmt.Fprintf(&b, `<text x="%d" y="139" text-anchor="middle" class="submetric">%s</text>`, x+format.offset, displayCount(format.count))
				fmt.Fprintf(&b, `<text x="%d" y="153" text-anchor="middle" class="small muted">%s</text>`, x+format.offset, format.label)
			}
		}
	}
	panel(20, 178, 260, 236)
	text(34, 201, "title", "Daily HTTP requests")
	text(34, 221, "small muted", "Pages, API, downloads and assets")
	maxValue, total := int64(0), int64(0)
	for _, day := range t.Days {
		if day.Requests > maxValue {
			maxValue = day.Requests
		}
		total += day.Requests
	}
	average := 0.0
	if len(t.Days) > 0 {
		average = float64(total) / float64(len(t.Days))
	}
	text(34, 241, "small muted", displayCount(t.Requests)+" total")
	endText(266, 241, "small muted", "Avg "+displayCount(int64(math.Round(average)))+"/day")
	fmt.Fprintf(&b, `<path d="M34 257 H266 M34 317 H266 M34 377 H266" class="grid" fill="none"/>`)
	if len(t.Days) == 0 {
		text(34, 304, "label muted", "No traffic recorded.")
	}
	for i, day := range t.Days {
		step := 232.0 / float64(len(t.Days))
		x := 34 + step*(float64(i)+.15)
		height := 0.0
		if maxValue > 0 {
			height = 120 * float64(day.Requests) / float64(maxValue)
		}
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="4" class="request"/>`, x, 377-height, step*.7, height)
		if len(t.Days) <= 7 {
			text(int(x), int(371-height), "small muted", displayCount(day.Requests))
		}
		if len(t.Days) <= 7 {
			text(int(x), 397, "small muted", day.Date[8:])
		} else if i == 0 || i == len(t.Days)-1 {
			date, _ := time.Parse("2006-01-02", day.Date)
			if i == 0 {
				text(34, 397, "small muted", date.Format("2 Jan"))
			} else {
				endText(266, 397, "small muted", date.Format("2 Jan"))
			}
		}
	}
	if maxValue > 0 {
		y := 377 - 120*average/float64(maxValue)
		fmt.Fprintf(&b, `<path d="M34 %.1f H266" class="average" fill="none"/>`, y)
	}
	panel(292, 178, 348, 236)
	text(306, 201, "title", "Popular resources")
	sections, subjects := PageRankings(t.Pages)
	for i, column := range []struct {
		label  string
		counts map[string]int64
	}{{"Sections", sections}, {"Subjects", subjects}} {
		x := 306 + i*166
		text(x, 224, "small muted", column.label)
		keys := ranked(column.counts, 7)
		if len(keys) == 0 {
			text(x, 250, "small muted", "No views recorded.")
		}
		for j, key := range keys {
			label, count := fitRanking(key, column.counts[key], 154)
			y := 247 + 23*j
			fmt.Fprintf(&b, `<g><title>%s</title>`, html.EscapeString(key+": "+displayCount(column.counts[key])))
			text(x, y, "label", label)
			endText(x+154, y, "label", count)
			b.WriteString(`</g>`)
			width := 0.0
			if column.counts[keys[0]] > 0 {
				width = 154 * float64(column.counts[key]) / float64(column.counts[keys[0]])
			}
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="154" height="4" rx="2" fill="var(--track)"/><rect x="%d" y="%d" width="%.1f" height="4" rx="2" class="rank-bar"/>`, x, y+5, x, y+5, width)
		}
	}
	panel(652, 178, 208, 236)
	text(666, 201, "title", "MCP activity")
	text(666, 221, "small muted", "Successful tool calls")
	if r.Local.Started == "" {
		text(666, 260, "label muted", "MCP data unavailable.")
	} else {
		names := ranked(tools, 3)
		if len(names) == 0 {
			text(666, 260, "label muted", "No tool calls recorded.")
		}
		for i, name := range names {
			y := 251 + i*56
			label, count := fitRanking(displaySlug(name), tools[name], 180)
			fmt.Fprintf(&b, `<g><title>%s</title>`, html.EscapeString(displaySlug(name)+": "+displayCount(tools[name])))
			text(666, y, "label", label)
			endText(846, y, "label", count)
			b.WriteString(`</g>`)
			width := 0.0
			if calls > 0 {
				width = 180 * float64(tools[name]) / float64(calls)
			}
			fmt.Fprintf(&b, `<rect x="666" y="%d" width="180" height="5" rx="2.5" fill="var(--track)"/><rect x="666" y="%d" width="%.1f" height="5" rx="2.5" class="tool-bar"/>`, y+12, y+12, width)
		}
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func compact(n int64) string {
	if n >= 1e6 {
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	}
	if n >= 1e3 {
		return fmt.Sprintf("%.1fk", float64(n)/1e3)
	}
	return displayCount(n)
}
func displayCount(value int64) string {
	text := strconv.FormatInt(value, 10)
	for i := len(text) - 3; i > 0; i -= 3 {
		text = text[:i] + "," + text[i:]
	}
	return text
}
