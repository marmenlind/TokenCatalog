package usage

import (
	"fmt"
	"html"
	"strconv"
	"strings"

	"github.com/marmenlind/TokenCatalog/forge/material"
	"github.com/marmenlind/TokenCatalog/forge/site"
)

// SVG is a self-contained, script-free graphic using the shipped brand theme and mark.
func (r WeeklyReport) SVG() string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1200 780" role="img" aria-labelledby="title desc"><title id="title">TokenCatalog weekly traffic and MCP activity</title><desc id="desc">Cloudflare traffic, estimated token deliveries from full DTCG exports, and separate local MCP activity.</desc><style>`)
	theme := func(mode string) {
		c := material.Colors(mode, "default")
		fmt.Fprintf(&b, `:root{--surface:%s;--ink:%s;--muted:%s;--panel:%s;--track:%s;--primary:%s;--primary-container:%s;--tertiary:%s;--tertiary-container:%s;--outline:%s;}`, c["md.sys.color.surface"], c["md.sys.color.on-surface"], c["md.sys.color.on-surface-variant"], c["md.sys.color.surface-container-low"], c["md.sys.color.surface-container-highest"], c["md.sys.color.primary"], c["md.sys.color.primary-container"], c["md.sys.color.tertiary"], c["md.sys.color.tertiary-container"], c["md.sys.color.outline-variant"])
	}
	theme("light")
	b.WriteString(`@media(prefers-color-scheme:dark){`)
	theme("dark")
	b.WriteString(`}text{font-family:Roboto,system-ui,-apple-system,Segoe UI,sans-serif;fill:var(--ink)}.muted{fill:var(--muted)}.metric{font-size:38px;font-weight:600;letter-spacing:-1px;font-variant-numeric:tabular-nums}.label{font-size:14px}.title{font-size:20px;font-weight:600}.panel{fill:var(--panel)}.request{fill:var(--primary-container)}.cached{fill:var(--tertiary)}.grid{stroke:var(--outline);stroke-width:1}.small{font-size:12px}.mono{font-family:ui-monospace,Consolas,monospace;font-size:13px}</style><rect width="1200" height="780" rx="28" fill="var(--surface)"/>`)
	text := func(x, y int, css, value string) {
		fmt.Fprintf(&b, `<text x="%d" y="%d" class="%s">%s</text>`, x, y, css, html.EscapeString(value))
	}
	panel := func(x, y, w, h int) {
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="24" class="panel"/>`, x, y, w, h)
	}
	logo, _ := site.Files.ReadFile("logo.svg")
	mark := strings.Replace(string(logo), `width="40" height="40"`, `x="30" y="30" width="44" height="44"`, 1)
	b.WriteString(mark)
	text(88, 58, "title", "TokenCatalog")
	text(32, 112, "metric", "Weekly traffic")
	text(792, 51, "label muted", r.Traffic.Host)
	text(792, 76, "label muted", r.From.UTC().Format("2 Jan 2006")+" – "+r.Until.UTC().Format("2 Jan 2006"))
	if r.Traffic.Sampled {
		text(792, 100, "small muted", "Cloudflare · sampled estimates")
	}
	t := r.Traffic
	for i, item := range []struct{ label, value string }{{"Visits", displayCount(t.Visits)}, {"HTML views", displayCount(t.HTMLViews)}, {"Requests", displayCount(t.Requests)}, {"Data delivered", displayBytes(t.Bytes)}} {
		x := 32 + i*288
		panel(x, 140, 272, 108)
		text(x+20, 169, "label muted", item.label)
		text(x+20, 221, "metric", item.value)
	}
	panel(32, 272, 736, 228)
	text(56, 306, "title", "Requests by day")
	fmt.Fprintf(&b, `<circle cx="511" cy="300" r="5" fill="var(--primary-container)"/><circle cx="613" cy="300" r="5" class="cached"/>`)
	text(524, 305, "small muted", "All requests")
	text(626, 305, "small muted", "From cache")
	maxValue := int64(0)
	for _, day := range t.Days {
		if day.Requests > maxValue {
			maxValue = day.Requests
		}
	}
	fmt.Fprintf(&b, `<path d="M56 344 H744 M56 400 H744 M56 456 H744" class="grid" fill="none"/>`)
	if len(t.Days) == 0 {
		text(56, 392, "label muted", "No traffic recorded.")
	}
	for i, day := range t.Days {
		step := 688.0 / float64(len(t.Days))
		x := 56 + step*(float64(i)+0.15)
		h, ch := 0.0, 0.0
		if maxValue > 0 {
			h = 112 * float64(day.Requests) / float64(maxValue)
			ch = 112 * float64(day.Cached) / float64(maxValue)
		}
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="6" class="request"/><rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="6" class="cached"/>`, x, 456-h, step*0.7, h, x, 456-ch, step*0.7, ch)
		if len(t.Days) <= 10 {
			text(int(x), int(448-h), "small muted", displayCount(day.Requests))
		}
		if len(t.Days) <= 10 || i == 0 || i == len(t.Days)-1 {
			text(int(x), 479, "small muted", day.Date[5:])
		}
	}
	panel(792, 272, 376, 228)
	text(816, 306, "title", "Token rows served")
	if t.Delivery.Downloads > 0 {
		text(816, 364, "metric", "≈ "+compact(t.Delivery.Tokens))
		text(816, 402, "label muted", fmt.Sprintf("%s full DTCG downloads counted", displayCount(t.Delivery.Downloads)))
		text(816, 430, "small muted", "Estimated using current export token counts.")
		text(816, 451, "small muted", "Excludes filtered exports, API and MCP.")
		if t.Delivery.Downloads < t.Delivery.EligibleDownloads {
			text(816, 477, "small muted", fmt.Sprintf("Coverage: %d of %d eligible downloads", t.Delivery.Downloads, t.Delivery.EligibleDownloads))
		}
	} else {
		text(816, 364, "metric", "—")
		text(816, 402, "label muted", "No full DTCG downloads counted.")
		text(816, 430, "small muted", "Only known exports enter this estimate.")
	}
	panel(32, 524, 560, 204)
	text(56, 558, "title", "Popular pages")
	keys := ranked(t.Pages, 3)
	if len(keys) == 0 {
		text(56, 601, "label muted", "No successful page requests recorded.")
	}
	for i, key := range keys {
		label := key
		if len([]rune(label)) > 46 {
			label = string([]rune(label)[:43]) + "…"
		}
		text(56, 596+40*i, "mono", label)
		fmt.Fprintf(&b, `<text x="568" y="%d" text-anchor="end" class="label">%s</text>`, 596+40*i, html.EscapeString(displayCount(t.Pages[key])))
	}
	panel(608, 524, 560, 204)
	text(632, 558, "title", "Local MCP activity")
	text(632, 581, "small muted", "Recorded by the catalog server")
	calls, failed := int64(0), int64(0)
	tools := map[string]int64{}
	for key, count := range r.Local.MCP {
		if strings.HasPrefix(key, "tools/call / ") {
			if strings.HasSuffix(key, " / successful") {
				calls += count
				tools[strings.TrimSuffix(strings.TrimPrefix(key, "tools/call / "), " / successful")] += count
			} else {
				failed += count
			}
		}
	}
	if r.Local.Started == "" {
		text(632, 628, "label muted", "Local MCP data unavailable.")
	} else {
		text(632, 625, "metric", displayCount(calls))
		text(632, 650, "label muted", "successful tool calls")
		text(632, 688, "small muted", fmt.Sprintf("%s failed tool calls", displayCount(failed)))
		if names := ranked(tools, 2); len(names) > 0 {
			for i, name := range names {
				if len([]rune(name)) > 26 {
					name = string([]rune(name)[:23]) + "…"
				}
				text(888, 625+i*34, "mono", name)
			}
		}
	}
	text(32, 759, "small muted", fmt.Sprintf("Cloudflare · %.1f%% served from cache · %s HTTP errors", ratio(t.Cached, t.Requests), displayCount(t.Errors)))
	if r.Local.Lost > 0 {
		text(608, 759, "small muted", fmt.Sprintf("Local recording incomplete · %d lost records", r.Local.Lost))
	} else {
		text(792, 759, "small muted", r.Traffic.Host)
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
