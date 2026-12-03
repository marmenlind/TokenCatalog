package usage

import (
	"net/url"
	"strings"
	"unicode"
)

// Aggregate recognized resource requests before ranking. Table and change subroutes
// belong to their subject, rather than becoming separate popular destinations.
func PageRankings(pages map[string]int64) (sections, subjects map[string]int64) {
	sections, subjects = map[string]int64{}, map[string]int64{}
	labels := map[string]string{"components": "Components", "styles": "Styles", "changes": "Changes", "for-agents": "For agents", "tools": "Tools", "download": "Downloads", "downloads": "Downloads"}
	for path, count := range pages {
		parts := resourceParts(path)
		if section, subject := dataResource(parts); section != "" {
			sections[section] += count
			if subject != "" {
				subjects[subject] += count
			}
			continue
		}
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
		if subject := subjectLabel(parts[index+1:]); subject != "" {
			subjects[subject] += count
		}
	}
	return sections, subjects
}

func resourceParts(path string) []string {
	decoded, err := url.PathUnescape(path)
	if err != nil {
		decoded = path
	}
	return strings.Split(strings.Trim(decoded, "/"), "/")
}

// Match the service's document and data routes independently of its base path.
// These routes are ranked even when Cloudflare reports plain text, JSON or XML.
func dataResource(parts []string) (section, subject string) {
	for i, part := range parts {
		tail := parts[i:]
		switch strings.Join(tail, "/") {
		case "for-agents", "agents.txt", "agents.json", "llms.txt", "llms-full.txt", "openapi.json", "auth.md",
			"skills/material-tokens/SKILL.md", ".well-known/api-catalog", ".well-known/ai-catalog.json",
			".well-known/agent-skills/index.json", ".well-known/mcp/server-card.json", "mcp/server-card":
			return "For agents", ""
		case "sitemap.xml", "robots.txt":
			return "Discovery", ""
		}
		if part == "api" && len(tail) >= 2 && tail[1] == "v1" {
			if len(tail) > 3 && tail[2] == "components" {
				subject = subjectLabel(tail[3:])
			}
			return "API", subject
		}
		if part == "download" || part == "downloads" {
			if len(tail) > 2 && (tail[1] == "component" || tail[1] == "style") && strings.HasSuffix(tail[len(tail)-1], ".json") {
				subject = subjectLabel(tail[2:])
			}
			return "Downloads", subject
		}
		switch part {
		case "components", "styles", "changes", "tools", "for-agents", "static", "assets", "fonts", "themes", "illustrations":
			return "", ""
		}
	}
	return "", ""
}

func subjectLabel(parts []string) string {
	for i, part := range parts {
		if part == "changes" || part == "sets" {
			parts = parts[:i]
			break
		}
	}
	if len(parts) == 0 {
		return ""
	}
	name := displaySlug(strings.TrimSuffix(parts[len(parts)-1], ".json"))
	if name == "Color" {
		return "Colors"
	}
	return name
}
func displaySlug(slug string) string {
	text := strings.Join(strings.Fields(strings.NewReplacer("-", " ", "_", " ").Replace(slug)), " ")
	chars := []rune(text)
	if len(chars) > 0 {
		chars[0] = unicode.ToUpper(chars[0])
	}
	return string(chars)
}
