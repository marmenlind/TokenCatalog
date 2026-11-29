package presentation_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	webview "github.com/marmenlind/TokenCatalog/catalog/web/internal/presentation"
	webrender "github.com/marmenlind/TokenCatalog/catalog/web/internal/render"
)

func TestAppbarSearchCompositionUsesScopedSearch(t *testing.T) {
	a := webview.ComponentCase{Family: "appbar", Variant: "small", Control: "search", State: "interactive"}
	b := a
	b.Variant = "centered"
	child := a.AppbarSearch()
	if child.Family != "search" || child.Variant != "adaptive" || child.Control != "contained" || child.ID() == b.AppbarSearch().ID() || child.ID() == a.ID() {
		t.Fatal("nested search lost its configuration or instance scope")
	}
	var out bytes.Buffer
	if err := webrender.SpecimenAppbar(a).Render(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	for _, want := range []string{`data-search-open`, `aria-controls="` + child.ID() + `-view"`, `class="md-search-input"`, `data-search-result="Buttons"`} {
		if !strings.Contains(s, want) {
			t.Errorf("missing composed search markup %s", want)
		}
	}
	a.Control = "title"
	out.Reset()
	if err := webrender.SpecimenAppbar(a).Render(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), `class="md-search-input"`) {
		t.Fatal("ordinary app bar rendered unrelated search content")
	}
}
