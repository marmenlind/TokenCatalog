package usage

import (
	"net/url"
	"strings"
	"unicode"
)

// Aggregate complete page traffic before ranking. Table and change subroutes
// belong to their subject, rather than becoming separate popular destinations.
func PageRankings(pages map[string]int64) (sections, subjects map[string]int64) {
	sections, subjects = map[string]int64{}, map[string]int64{}
	labels := map[string]string{"components": "Components", "styles": "Styles", "changes": "Changes", "for-agents": "For agents", "tools": "Tools", "download": "Downloads", "downloads": "Downloads"}
	for path, count := range pages {
		decoded, err := url.PathUnescape(path)
		if err != nil {
			decoded = path
		}
		parts := strings.Split(strings.Trim(decoded, "/"), "/")
		section, index := "", -1
		for i, part := range parts {
			if name, ok := labels[part]; ok {
				section, index = name, i
				break
			}
		}
		if index < 0 {
			if len(parts) <= 1 {
				section = "Overview"
			} else {
				section = "Other"
			}
			sections[section] += count
			continue
		}
		sections[section] += count
		if parts[index] != "components" && parts[index] != "styles" {
			continue
		}
		tail := parts[index+1:]
		for i, part := range tail {
			if part == "changes" || part == "sets" {
				tail = tail[:i]
				break
			}
		}
		if len(tail) == 0 {
			continue
		}
		name := displaySlug(tail[len(tail)-1])
		if name == "Color" {
			name = "Colors"
		}
		subjects[name] += count
	}
	return sections, subjects
}
func displaySlug(slug string) string {
	text := strings.Join(strings.Fields(strings.NewReplacer("-", " ", "_", " ").Replace(slug)), " ")
	chars := []rune(text)
	if len(chars) > 0 {
		chars[0] = unicode.ToUpper(chars[0])
	}
	return string(chars)
}
