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
