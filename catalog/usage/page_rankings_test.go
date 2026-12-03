package usage

import (
	"reflect"
	"testing"
)

func TestPageRankingsConsolidateSectionsAndSubjectsBeforeRanking(t *testing.T) {
	sections, subjects := PageRankings(map[string]int64{
		"/md3/": 20, "/md3/components": 3, "/md3/components/buttons": 8,
		"/md3/components/buttons/changes": 7, "/md3/components/buttons/sets/button/color/filled": 5,
		"/md3/components/app-bars/changes": 6, "/md3/styles/color/changes": 9,
		"/md3/styles/typography/type-scale": 4, "/md3/styles/typography/type-scale/sets/all": 2,
		"/md3/changes": 11, "/md3/for-agents": 12, "/md3/tools": 2, "/tools/motion-lab/": 13,
	})
	if !reflect.DeepEqual(sections, map[string]int64{"Overview": 20, "Components": 29, "Styles": 15, "Changes": 11, "For agents": 12, "Tools": 15}) {
		t.Fatal(sections)
	}
	if !reflect.DeepEqual(subjects, map[string]int64{"Buttons": 20, "App bars": 6, "Colors": 9, "Type scale": 6}) {
		t.Fatal(subjects)
	}
	if first := ranked(subjects, 1); len(first) != 1 || first[0] != "Buttons" {
		t.Fatal("subject subroutes were ranked separately", first)
	}
}

func TestResourceRankingsIncludeAgentAliasesAndKeepDataCategories(t *testing.T) {
	requests := map[string]int64{
		"/md3/api/v1/subjects": 3, "/md3/api/v1/releases": 4, "/api/v1/changes": 5,
		"/md3/api/v1/components/buttons": 6, "/md3/downloads/component/buttons.json": 7,
		"/md3/downloads/tokens.json": 8, "/sitemap.xml": 9, "/md3/robots.txt": 10,
		"/md3/components/buttons": 11,
	}
	agentRoutes := []string{
		"for-agents", "agents.txt", "agents.json", "llms.txt", "llms-full.txt", "openapi.json", "auth.md",
		"skills/material-tokens/SKILL.md", ".well-known/api-catalog", ".well-known/ai-catalog.json",
		".well-known/agent-skills/index.json", ".well-known/mcp/server-card.json", "mcp/server-card",
	}
	for _, prefix := range []string{"/", "/md3/"} {
		for _, route := range agentRoutes {
			requests[prefix+route] = 1
		}
	}
	sections, subjects := PageRankings(requests)
	want := map[string]int64{"For agents": int64(2 * len(agentRoutes)), "API": 18, "Downloads": 15, "Discovery": 19, "Components": 11}
	if !reflect.DeepEqual(sections, want) || !reflect.DeepEqual(subjects, map[string]int64{"Buttons": 24}) {
		t.Fatalf("resources misclassified or counted twice: sections=%v subjects=%v", sections, subjects)
	}
	for _, path := range []string{"/md3/static/openapi.json", "/tools/motion-lab/assets/index.js"} {
		if section, _ := dataResource(resourceParts(path)); section != "" {
			t.Fatalf("asset classified as document/data: %s %s", path, section)
		}
	}
}
