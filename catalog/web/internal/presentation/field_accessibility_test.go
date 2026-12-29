package presentation_test

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"testing"

	webview "github.com/marmenlind/TokenCatalog/catalog/web/internal/presentation"
	webrender "github.com/marmenlind/TokenCatalog/catalog/web/internal/render"
)

func TestFieldAffixesAndErrorsAreDescribed(t *testing.T) {
	c := webview.ComponentCase{Family: "field", Variant: "outlined", Shape: "affixes", Invalid: true}
	var out bytes.Buffer
	if err := webrender.SpecimenField(c).Render(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`aria-describedby="` + c.ID() + `-prefix ` + c.ID() + `-suffix ` + c.ID() + `-help"`, `id="` + c.ID() + `-prefix"`, `id="` + c.ID() + `-suffix"`, `US dollars`, `per kilogram`, `role="alert"`, `Enter a valid value.`, `Price per kilogram`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %s", want)
		}
	}
	c.Invalid = false
	c.Shape = "plain"
	if c.FieldInput()["aria-describedby"] != c.ID()+"-help" {
		t.Fatal("Plain field must describe only supporting text")
	}
}

func TestConnectedFieldsNeverEmitDanglingDescribedByIDs(t *testing.T) {
	reDesc := regexp.MustCompile(`aria-describedby="([^"]+)"`)
	reID := regexp.MustCompile(`\bid="([^"]+)"`)
	for _, shape := range []string{"plain", "affixes"} {
		for _, invalid := range []bool{false, true} {
			c := webview.ComponentCase{Family: "field", Variant: "filled", FieldLayout: "connected", Shape: shape, Invalid: invalid}
			var out bytes.Buffer
			if err := webrender.SpecimenField(c).Render(context.Background(), &out); err != nil {
				t.Fatal(err)
			}
			html := out.String()
			ids := map[string]bool{}
			for _, m := range reID.FindAllStringSubmatch(html, -1) {
				ids[m[1]] = true
			}
			for _, m := range reDesc.FindAllStringSubmatch(html, -1) {
				for _, ref := range strings.Fields(m[1]) {
					if !ids[ref] {
						t.Fatalf("connected field (shape=%s invalid=%v) has dangling aria-describedby=%q in %s", shape, invalid, ref, html)
					}
				}
			}
			if shape == "plain" && !invalid && strings.Contains(html, `aria-describedby=`) {
				t.Fatalf("valid plain connected fields must omit aria-describedby: %s", html)
			}
		}
	}
}

func TestFieldIconsSpecimenUsesInteractiveIconButtonAndTooltip(t *testing.T) {
	c := webview.ComponentCase{Family: "field", Variant: "filled", FieldStyle: "expressive", Shape: "icons", State: "interactive"}
	var out bytes.Buffer
	if err := webrender.SpecimenField(c).Render(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{`tokens-field-specimen`, `md-tooltip-demo`, `md-icon-button md-standard-icon-button`, `aria-label="Field information"`, `role="tooltip"`, `Additional field details`} {
		if !strings.Contains(html, want) {
			t.Fatalf("icons field specimen missing %s: %s", want, html)
		}
	}
	preview := webview.ComponentPreview{
		Cases: []webview.ComponentCase{c},
		Controls: []webview.PreviewControl{
			{Name: "compare", Label: "Show", Selected: "interactive", Options: []string{"states", "variants", "interactive"}},
			{Name: "variant", Label: "Variant", Selected: "filled", Options: []string{"filled", "outlined"}},
			{Name: "width", Label: "Value", Selected: "empty", Options: []string{"empty", "populated"}},
		},
	}
	if preview.ControlFamily() != "field" || preview.HasSizingControls() || !preview.HasEnvironmentControls() {
		t.Fatalf("field preview must use Component API + Environment controls without an unused width slider")
	}
	singleChipPreview := webview.ComponentPreview{
		Cases: []webview.ComponentCase{{Family: "chip", Variant: "filter"}},
	}
	if singleChipPreview.ControlFamily() != "chip" || singleChipPreview.HasSizingControls() {
		t.Fatalf("single-chip preview must not expose a width slider")
	}
	chipSetCase := webview.ComponentCase{Family: "chip", Variant: "filter", ChipLayout: "set", ChipSelectionMode: "single", State: "interactive"}
	chipSetPreview := webview.ComponentPreview{Cases: []webview.ComponentCase{chipSetCase}}
	if !chipSetPreview.HasChipSet() || !chipSetPreview.HasSizingControls() || !chipSetPreview.HasEnvironmentControls() {
		t.Fatalf("chip-set preview must expose Available width sizing in Environment")
	}
	var chipOut bytes.Buffer
	if err := webrender.SpecimenChip(chipSetCase).Render(context.Background(), &chipOut); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`tokens-chip-preview`, `class="md-chip-set"`, `role="radiogroup"`, `role="radio"`, `data-selected="true"`, `Transit`, `Parks`} {
		if !strings.Contains(chipOut.String(), want) {
			t.Fatalf("chip-set specimen missing %s: %s", want, chipOut.String())
		}
	}
}
