// Integration checks for playground.
package server

import (
	"bytes"
	"context"
	"errors"
	"github.com/marmenlind/TokenCatalog/catalog/web/internal/playground"
	webview "github.com/marmenlind/TokenCatalog/catalog/web/internal/presentation"
	webrender "github.com/marmenlind/TokenCatalog/catalog/web/internal/render"
	"net/url"
	"strings"
	"testing"
)

func TestSliderPreviewConfigurations(t *testing.T) {
	cases := []webview.ComponentCase{
		{Family: "slider", Variant: "continuous", Control: "single", Size: "medium", Shape: "label", State: "enabled"},
		{Family: "slider", Variant: "discrete", Control: "single", Size: "medium", Shape: "label", State: "enabled"},
	}
	page, err := playground.SelectComponentPreview(cases, url.Values{"preview.icon": {"volume"}, "preview.value": {"30"}, "preview.step": {"20"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, control := range page.Controls {
		if control.Name == "shape" {
			t.Fatal("token families exposed as bubble variants")
		}
	}
	for _, c := range page.Cases {
		var out bytes.Buffer
		if err := webrender.SpecimenSlider(c).Render(context.Background(), &out); err != nil {
			t.Fatal(err)
		}
		markup := out.String()
		if strings.Contains(markup, `md-slider-trailing`) || strings.Contains(markup, `@materialSymbol`) {
			t.Fatal("unexpected endpoint icon")
		}
		if c.Variant == "continuous" {
			if c.SliderInsetIcon() != "volume_up" || !strings.Contains(markup, `data-slider-inset`) {
				t.Fatal("missing meaningful single inset icon")
			}
		} else {
			if c.SliderInsetIcon() != "" || c.SliderValue("end") != "40" || len(c.SliderTicks()) != 4 || c.SliderInput("end")["step"] != "20" {
				t.Fatalf("invalid discrete configuration: %#v", c)
			}
		}
		if c.SliderDisplay != "always" {
			t.Fatal("preview should reveal the value label by default")
		}
	}
	_, err = playground.SelectComponentPreview(cases, url.Values{"preview.step": {"0"}})
	if !errors.Is(err, playground.ErrPreviewInput) {
		t.Fatalf("invalid step accepted: %v", err)
	}
}
func TestSliderInsetIconRestrictions(t *testing.T) {
	for _, c := range []webview.ComponentCase{
		{Variant: "continuous", Control: "range", Size: "medium", SliderIcon: "volume"},
		{Variant: "continuous", Control: "single", Size: "small", SliderIcon: "volume"},
		{Variant: "discrete", Control: "single", Size: "large", SliderIcon: "volume"},
	} {
		if c.SliderInsetIcon() != "" {
			t.Fatalf("unsupported inset icon: %#v", c)
		}
	}
	page := webview.ComponentPreview{Cases: []webview.ComponentCase{{Variant: "continuous", Control: "range", Size: "large"}}}
	if err := playground.ConfigureSliderPreview(&page, url.Values{"preview.lower": {"90"}, "preview.value": {"100"}}); err != nil {
		t.Fatal(err)
	}
	if page.Cases[0].SliderValue("start") != "90" || page.Cases[0].SliderValue("end") != "100" {
		t.Fatal("numeric range corrupted")
	}
	for _, c := range page.Controls {
		if c.Name == "icon" {
			t.Fatal("inset control offered for range slider")
		}
	}
}

func TestTabsLayoutsAndBadgeOwnership(t *testing.T) {
	for _, variant := range []string{"primary", "secondary"} {
		for _, control := range []string{"label", "icon", "icon-label"} {
			page := &webview.ComponentPreview{Cases: []webview.ComponentCase{{Family: "tabs", Variant: variant, Control: control, State: "interactive", Selected: true}}}
			err := playground.ConfigureTabsPreview(page, map[string][]string{"preview.layout": {"scrollable"}, "preview.badge": {"labeled"}, "preview.direction": {"rtl"}})
			if err != nil {
				t.Fatal(err)
			}
			c := page.Cases[0]
			var out bytes.Buffer
			if err := webrender.SpecimenTabs(c).Render(context.Background(), &out); err != nil {
				t.Fatal(err)
			}
			html := out.String()
			if strings.Count(html, `role="tab"`) != 6 || strings.Count(html, `role="tabpanel"`) != 6 || strings.Count(html, `aria-selected="true"`) != 1 {
				t.Fatal("tab/panel count or selection mismatch")
			}
			if strings.Count(html, `class="md-badge"`) != 1 || !strings.Contains(html, `dir="rtl"`) {
				t.Fatal("missing badge or RTL")
			}
			if c.TabHasBadge(0) || !c.TabHasBadge(1) {
				t.Fatal("badge must identify unread inactive tab")
			}
		}
	}
}
func TestTabsRejectCrampedFixedConfiguration(t *testing.T) {
	for _, count := range []string{"0", "1", "7"} {
		if playground.ConfigureTabsPreview(&webview.ComponentPreview{}, map[string][]string{"preview.count": {count}}) == nil {
			t.Fatal("invalid fixed count", count)
		}
	}
}
func TestNavigationBadgeSurvivesEitherInitialSelection(t *testing.T) {
	for _, selected := range []bool{true, false} {
		page := &webview.ComponentPreview{Cases: []webview.ComponentCase{{Family: "nav-bar", Variant: "vertical", Selected: selected}}}
		if err := playground.ConfigureNavBarPreview(page, nil); err != nil {
			t.Fatal(err)
		}
		c := page.Cases[0]
		count := 0
		for i := range c.NavigationLabels() {
			if c.NavigationHasBadge(i) {
				count++
				if i != 1 {
					t.Fatal("selection changed the badge destination")
				}
			}
		}
		if count != 1 {
			t.Fatal("missing default badge")
		}
		for _, control := range page.Controls {
			if control.Name == "text-size" {
				t.Fatal("text-size control should be removed")
			}
		}
	}
}

func TestTabsLayoutSwitchNormalizesCount(t *testing.T) {
	for _, layout := range []string{"fixed", "scrollable"} {
		count := "6"
		if layout == "scrollable" {
			count = "2"
		}
		p := &webview.ComponentPreview{Cases: []webview.ComponentCase{{Family: "tabs"}}}
		if err := playground.ConfigureTabsPreview(p, map[string][]string{"preview.layout": {layout}, "preview.count": {count}}); err != nil {
			t.Fatal(err)
		}
		if p.Cases[0].TabCount == count {
			t.Fatal("unsupported count retained")
		}
	}
}

func TestTabsExposeSelectionOnlyForStateComparison(t *testing.T) {
	var cases []webview.ComponentCase
	for _, selected := range []bool{true, false} {
		for _, variant := range []string{"primary", "secondary"} {
			for _, state := range []string{"enabled", "hovered", "focused", "pressed"} {
				cases = append(cases, webview.ComponentCase{Family: "tabs", Variant: variant, Control: "label", Selected: selected, State: state})
			}
		}
	}
	for _, comparison := range []string{"interactive", "variants", "states"} {
		page, err := playground.SelectComponentPreview(cases, map[string][]string{"preview.compare": {comparison}, "preview.selection": {"unselected"}})
		if err != nil {
			t.Fatal(err)
		}
		selection := false
		for _, control := range page.Controls {
			if control.Name == "viewport" {
				t.Fatal("tabs should not expose an artificial window selector")
			}
			if control.Name == "selection" {
				selection = true
				if control.Label != "First tab" || control.Labels["unselected"] != "Inactive" {
					t.Fatal("ambiguous selection control")
				}
			}
		}
		if selection != (comparison == "states") {
			t.Fatal("irrelevant selection control", comparison)
		}
		if comparison != "states" {
			for _, c := range page.Cases {
				if !c.Selected {
					t.Fatal("normal examples should start with first tab active")
				}
			}
		}
	}
}

func TestToolbarPreviewTreatsFABAsConfigurationAndPreservesOldLinks(t *testing.T) {
	cases := []webview.ComponentCase{
		{Family: "toolbar", Variant: "docked", Control: "standard", Orientation: "horizontal", Size: "none", Shape: "icon", State: "enabled"},
		{Family: "toolbar", Variant: "floating", Control: "vibrant", Orientation: "vertical", Size: "medium", Shape: "icon", State: "enabled"},
	}
	query := url.Values{"preview.compare": {"interactive"}, "preview.variant": {"floating-fab"}, "preview.control": {"vibrant"}, "preview.orientation": {"vertical"}, "preview.size": {"medium"}}
	page, err := playground.SelectComponentPreview(cases, query)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Cases) != 1 || page.Cases[0].Variant != "floating" || page.Cases[0].Size != "medium" {
		t.Fatalf("wrong FAB composition: %#v", page)
	}
	if query.Get("preview.variant") != "floating-fab" {
		t.Fatal("modified caller query")
	}
}

func TestToolbarComparisonsUseCompatibleContexts(t *testing.T) {
	cases := []webview.ComponentCase{
		{Family: "toolbar", Variant: "docked", Control: "standard", Orientation: "horizontal", Size: "none", Shape: "icon", State: "enabled"},
		{Family: "toolbar", Variant: "floating", Control: "standard", Orientation: "horizontal", Size: "none", Shape: "icon", State: "enabled"},
		{Family: "toolbar", Variant: "floating", Control: "standard", Orientation: "vertical", Size: "medium", Shape: "icon", State: "enabled"},
	}
	page, err := playground.SelectComponentPreview(cases, url.Values{"preview.compare": {"variants"}, "preview.orientation": {"vertical"}, "preview.size": {"medium"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Cases) != 2 {
		t.Fatalf("variant comparison lost a variant: %#v", page.Cases)
	}
	for _, control := range page.Controls {
		if control.Name == "orientation" || control.Name == "size" {
			t.Fatal("incompatible comparison filter exposed")
		}
	}
}

func TestChipActionsAndVariants(t *testing.T) {
	for _, variant := range []string{"filter", "assist", "suggestion", "input"} {
		control := ""
		if variant == "filter" || variant == "input" {
			control = "baseline"
		}
		c := webview.ComponentCase{Family: "chip", Variant: variant, Control: control, State: "disabled", Shape: "icon", Width: "removable", Selected: true}
		a := c.Attributes()
		if a["class"] != "md-"+variant+"-chip" || a["aria-disabled"] != "true" {
			t.Fatalf("missing native chip class or disabled state: %v", a)
		}
		d := webview.PreviewDimensions(c)
		if variant == "assist" || variant == "suggestion" {
			if _, ok := d["selection"]; ok {
				t.Fatal("action chips must not expose selection")
			}
			if a["disabled"] != true {
				t.Fatal("action chips need native disabled buttons")
			}
		}
		if variant == "input" {
			if _, ok := d["elevation"]; ok {
				t.Fatal("input chips have no elevated profile")
			}
		}
	}
	cases := []webview.ComponentCase{
		{Family: "chip", Variant: "filter", Control: "expressive", Shape: "icon", Width: "plain", State: "enabled"},
		{Family: "chip", Variant: "filter", Control: "baseline", Shape: "icon", Width: "plain", State: "enabled"},
		{Family: "chip", Variant: "assist", Shape: "icon", Width: "plain", State: "enabled"},
		{Family: "chip", Variant: "suggestion", Shape: "icon", Width: "plain", State: "enabled"},
		{Family: "chip", Variant: "input", Control: "expressive", Shape: "icon", Width: "removable", State: "enabled"},
		{Family: "chip", Variant: "input", Control: "baseline", Shape: "icon", Width: "removable", State: "enabled"},
	}
	preview, err := playground.SelectComponentPreview(cases, map[string][]string{"preview.compare": {"variants"}})
	if err != nil || len(preview.Cases) != 4 {
		t.Fatalf("variant comparison omitted a chip type: %v %v", preview, err)
	}
	if preview.Cases[0].Control != "expressive" || preview.Cases[3].Control != "expressive" {
		t.Fatalf("expected filter and input chips to default to expressive, got %v", preview.Cases)
	}
	var styleControl *webview.PreviewControl
	for i := range preview.Controls {
		if preview.Controls[i].Name == "control" {
			styleControl = &preview.Controls[i]
			break
		}
	}
	if styleControl == nil || styleControl.OptionLabel("expressive") != "Expressive" || styleControl.OptionLabel("baseline") != "Baseline" {
		t.Fatalf("unexpected chip style control: %+v", styleControl)
	}
	baselinePreview, err := playground.SelectComponentPreview(cases, map[string][]string{"preview.compare": {"variants"}, "preview.control": {"baseline"}})
	if err != nil || len(baselinePreview.Cases) != 4 {
		t.Fatalf("baseline variant comparison failed: %v %v", baselinePreview, err)
	}
	if baselinePreview.Cases[0].Control != "baseline" || baselinePreview.Cases[3].Control != "baseline" {
		t.Fatalf("expected filter and input chips to switch to baseline, got %v", baselinePreview.Cases)
	}
}

func TestChipInteractiveUsesChipSetWithoutLayoutOrSelectionControls(t *testing.T) {
	cases := []webview.ComponentCase{
		{Family: "chip", Variant: "filter", Control: "expressive", Shape: "icon", Width: "plain", State: "enabled", Selected: false},
		{Family: "chip", Variant: "filter", Control: "expressive", Shape: "icon", Width: "plain", State: "enabled", Selected: true},
		{Family: "chip", Variant: "assist", Shape: "icon", Width: "plain", State: "enabled"},
	}
	interactive, err := playground.SelectComponentPreview(cases, url.Values{
		"preview.compare":   {"interactive"},
		"preview.selection": {"selected"},
	})
	if err != nil || len(interactive.Cases) != 1 {
		t.Fatalf("interactive chip preview failed: %v %+v", err, interactive)
	}
	if !interactive.HasChipSet() || !interactive.HasSizingControls() || interactive.Cases[0].ChipLayout != "set" || interactive.Cases[0].ChipSelectionMode != "multiple" || interactive.Cases[0].Selected {
		t.Fatalf("unexpected interactive chip case: %+v", interactive.Cases[0])
	}
	hasSelectionMode := false
	for _, ctrl := range interactive.Controls {
		if ctrl.Name == "layout" || ctrl.Name == "selection" {
			t.Fatalf("interactive chip preview must not expose %q control: %+v", ctrl.Name, interactive.Controls)
		}
		if ctrl.Name == "selection_mode" {
			hasSelectionMode = true
		}
	}
	if !hasSelectionMode {
		t.Fatalf("interactive filter chip preview must expose selection_mode: %+v", interactive.Controls)
	}
	assist, err := playground.SelectComponentPreview(cases, url.Values{
		"preview.compare": {"interactive"},
		"preview.variant": {"assist"},
	})
	if err != nil || len(assist.Cases) != 1 || !assist.HasChipSet() {
		t.Fatalf("interactive assist chip preview failed: %v %+v", err, assist)
	}
	for _, ctrl := range assist.Controls {
		if ctrl.Name == "layout" || ctrl.Name == "selection" || ctrl.Name == "selection_mode" {
			t.Fatalf("assist interactive chip preview must not expose %q: %+v", ctrl.Name, assist.Controls)
		}
	}
}

func TestTextFieldStyleAndConnectedLayoutControls(t *testing.T) {
	cases := []webview.ComponentCase{
		{Family: "field", FieldStyle: "expressive", Variant: "filled", Shape: "plain", Width: "empty", State: "enabled"},
		{Family: "field", FieldStyle: "expressive", Variant: "outlined", Shape: "plain", Width: "empty", State: "enabled"},
		{Family: "field", FieldStyle: "baseline", Variant: "outlined", Shape: "plain", Width: "empty", State: "enabled"},
		{Family: "field", FieldStyle: "baseline", Variant: "filled", Shape: "plain", Width: "empty", State: "enabled"},
		{Family: "select", Variant: "outlined", Shape: "plain", Width: "empty", State: "enabled"},
		{Family: "select", Variant: "filled", Shape: "plain", Width: "empty", State: "enabled"},
	}
	preview, err := playground.SelectComponentPreview(cases, url.Values{"preview.compare": {"states"}})
	if err != nil || len(preview.Cases) != 1 {
		t.Fatalf("default text field states failed: %v %+v", err, preview)
	}
	if preview.Cases[0].Family != "field" || preview.Cases[0].FieldStyle != "expressive" || preview.Cases[0].Variant != "filled" || preview.Cases[0].FieldLayout != "standard" {
		t.Fatalf("expected expressive filled standard default, got %+v", preview.Cases[0])
	}
	connected, err := playground.SelectComponentPreview(cases, url.Values{"preview.compare": {"interactive"}, "preview.layout": {"connected"}})
	if err != nil || len(connected.Cases) != 1 || connected.Cases[0].FieldLayout != "connected" {
		t.Fatalf("connected layout selection failed: %v %+v", err, connected)
	}
	baseline, err := playground.SelectComponentPreview(cases, url.Values{"preview.compare": {"states"}, "preview.style": {"baseline"}})
	if err != nil || len(baseline.Cases) != 1 || baseline.Cases[0].FieldStyle != "baseline" || baseline.Cases[0].FieldLayout != "" {
		t.Fatalf("baseline style should omit connected layout, got %v %+v", err, baseline)
	}
}

func TestButtonColorAndButtonGroupControlsAvoidSecretDefaults(t *testing.T) {
	buttonCases := []webview.ComponentCase{
		{Family: "button", Variant: "filled", Size: "small", Shape: "round", State: "enabled"},
		{Family: "button", Variant: "tonal", Size: "small", Shape: "round", State: "enabled"},
	}
	tonal, err := playground.SelectComponentPreview(buttonCases, url.Values{"preview.compare": {"states"}, "preview.variant": {"tonal"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, control := range tonal.Controls {
		if control.Name != "color" {
			continue
		}
		if playground.ContainsPreview(control.Options, "secondary") || control.Selected != "default" || control.OptionLabel("default") != "Secondary (default)" {
			t.Fatalf("unexpected tonal color control: %#v", control)
		}
	}
	filledFromTonal, err := playground.SelectComponentPreview(buttonCases, url.Values{"preview.compare": {"states"}, "preview.variant": {"filled"}, "preview.color": {"default"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, control := range filledFromTonal.Controls {
		if control.Name == "color" && (playground.ContainsPreview(control.Options, "primary") || control.Selected != "default" || control.OptionLabel("default") != "Primary (default)") {
			t.Fatalf("unexpected filled color control: %#v", control)
		}
	}
	variants, err := playground.SelectComponentPreview(buttonCases, url.Values{"preview.compare": {"variants"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, control := range variants.Controls {
		if control.Name == "color" && control.OptionLabel("default") != "Per variant (default)" {
			t.Fatalf("unexpected multi-variant button color label: %#v", control)
		}
	}

	groupCases := []webview.ComponentCase{
		{Family: "button-group", Control: "connected", Variant: "filled", Size: "small", Shape: "single", State: "enabled", Selected: true},
		{Family: "button-group", Control: "connected", Variant: "tonal", Size: "small", Shape: "multiple", State: "enabled", Selected: false},
		{Family: "button-group", Control: "standard", Variant: "filled", Size: "small", Shape: "none", State: "enabled"},
		{Family: "button-group", Control: "standard", Variant: "filled", Size: "small", Shape: "single", State: "enabled", Selected: false},
		{Family: "button-group", Control: "standard", Variant: "filled", Size: "small", Shape: "single", State: "enabled", Selected: true},
		{Family: "button-group", Control: "standard", Variant: "filled", Size: "small", Shape: "multiple", State: "enabled", Selected: false},
		{Family: "button-group", Control: "standard", Variant: "elevated", Size: "small", Shape: "none", State: "enabled"},
	}
	conn, err := playground.SelectComponentPreview(groupCases, url.Values{"preview.compare": {"interactive"}, "preview.control": {"connected"}, "preview.width": {"fill"}, "preview.content": {"label"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, control := range conn.Controls {
		if control.Name == "shape" && (control.Selected != "default" || control.OptionLabel("default") != "Single (required, default)" || control.OptionLabel("single-optional") != "Single (optional)") {
			t.Fatalf("unexpected connected shape control: %#v", control)
		}
		if control.Name == "width" && (playground.ContainsPreview(control.Options, "fill") || control.Selected != "default" || control.OptionLabel("default") != "Fill (default)" || control.OptionLabel("hug") != "Hug") {
			t.Fatalf("unexpected connected width control: %#v", control)
		}
		if control.Name == "content" && (playground.ContainsPreview(control.Options, "label") || control.Selected != "default" || control.OptionLabel("default") != "Label (default)") {
			t.Fatalf("unexpected connected content control: %#v", control)
		}
		if control.Name == "size" && control.OptionLabel("small") != "Small (default)" {
			t.Fatalf("unexpected size label: %#v", control)
		}
	}
	// Switching Connected -> Standard with default form values automatically picks Standard defaults.
	std, err := playground.SelectComponentPreview(groupCases, url.Values{"preview.compare": {"interactive"}, "preview.control": {"standard"}, "preview.shape": {"default"}, "preview.width": {"default"}, "preview.content": {"default"}})
	if err != nil {
		t.Fatal(err)
	}
	if std.Cases[0].Width != "hug" || std.Cases[0].GroupContent != "icon-label" || std.Cases[0].Shape != "none" {
		t.Fatalf("standard defaults did not resolve cleanly: %+v", std.Cases[0])
	}
	for _, control := range std.Controls {
		if control.Name == "shape" && (control.Selected != "default" || control.OptionLabel("default") != "None (default)" || control.OptionLabel("single") != "Single (required)") {
			t.Fatalf("unexpected standard shape control: %#v", control)
		}
		if control.Name == "selection" {
			t.Fatalf("selection control should stay hidden when standard selection mode is None: %#v", control)
		}
		if control.Name == "width" && (playground.ContainsPreview(control.Options, "hug") || control.Selected != "default" || control.OptionLabel("default") != "Hug (default)" || control.OptionLabel("fill") != "Fill") {
			t.Fatalf("unexpected standard width control: %#v", control)
		}
		if control.Name == "content" && (playground.ContainsPreview(control.Options, "icon-label") || control.Selected != "default" || control.OptionLabel("default") != "Icon and label (default)") {
			t.Fatalf("unexpected standard content control: %#v", control)
		}
	}
	// Standard button group excludes elevated variant.
	stdVariants, err := playground.SelectComponentPreview(groupCases, url.Values{"preview.compare": {"variants"}, "preview.control": {"standard"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range stdVariants.Cases {
		if c.Variant == "elevated" {
			t.Fatalf("elevated variant should not be offered for standard button group: %+v", c)
		}
	}
}

func TestButtonGroupPlaygroundRendersNewCapabilities(t *testing.T) {
	groupCases := []webview.ComponentCase{
		{Family: "button-group", Control: "connected", Variant: "tonal", Size: "medium", Shape: "single", State: "enabled", Selected: false},
		{Family: "button-group", Control: "connected", Variant: "tonal", Size: "medium", Shape: "multiple", State: "enabled", Selected: true},
		{Family: "button-group", Control: "standard", Variant: "tonal", Size: "medium", Shape: "none", State: "enabled"},
		{Family: "button-group", Control: "standard", Variant: "tonal", Size: "medium", Shape: "single", State: "enabled", Selected: false},
		{Family: "button-group", Control: "standard", Variant: "tonal", Size: "medium", Shape: "single", State: "enabled", Selected: true},
		{Family: "button-group", Control: "standard", Variant: "tonal", Size: "medium", Shape: "multiple", State: "enabled", Selected: true},
	}
	conn, err := playground.SelectComponentPreview(groupCases, url.Values{
		"preview.compare":     {"interactive"},
		"preview.control":     {"connected"},
		"preview.shape":       {"single-optional"},
		"preview.content":     {"icon"},
		"preview.outer-shape": {"square"},
		"preview.selection":   {"unselected"},
	})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := webrender.SpecimenButtonGroup(conn.Cases[0]).Render(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	markup := out.String()
	for _, want := range []string{`data-selection="optional"`, `data-outer-shape="square"`, `data-icon-only=""`, `aria-label="Align left"`} {
		if !strings.Contains(markup, want) {
			t.Fatalf("connected specimen missing %s: %s", want, markup)
		}
	}
	if strings.Contains(markup, `aria-pressed="true"`) {
		t.Fatalf("single-optional unselected specimen should leave all items unselected: %s", markup)
	}

	mixed, err := playground.SelectComponentPreview(groupCases, url.Values{
		"preview.compare":     {"states"},
		"preview.control":     {"standard"},
		"preview.shape":       {"default"},
		"preview.content":     {"mixed"},
		"preview.outer-shape": {"square"},
	})
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := webrender.SpecimenButtonGroup(mixed.Cases[0]).Render(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	mixedMarkup := out.String()
	for _, want := range []string{`md-icon-button md-tonal-icon-button`, `aria-label="Back"`, `data-shape="square"`, `<span>Edit</span>`} {
		if !strings.Contains(mixedMarkup, want) {
			t.Fatalf("mixed standard specimen missing %s: %s", want, mixedMarkup)
		}
	}
	if strings.Contains(mixedMarkup, `aria-pressed`) {
		t.Fatalf("non-toggle standard specimen should not emit aria-pressed: %s", mixedMarkup)
	}

	stdToggle, err := playground.SelectComponentPreview(groupCases, url.Values{
		"preview.compare": {"interactive"},
		"preview.control": {"standard"},
		"preview.shape":   {"single-optional"},
		"preview.content": {"mixed"},
	})
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := webrender.SpecimenButtonGroup(stdToggle.Cases[0]).Render(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	toggleMarkup := out.String()
	for _, want := range []string{`data-shape="single"`, `data-selection="optional"`, `md-icon-button md-tonal-icon-button`, `aria-pressed="false"`, `data-button-toggle`} {
		if !strings.Contains(toggleMarkup, want) {
			t.Fatalf("toggle standard specimen missing %s: %s", want, toggleMarkup)
		}
	}
}

func TestIconButtonPlaygroundSupportsDefaultAndToggle(t *testing.T) {
	iconCases := []webview.ComponentCase{
		{Family: "icon", Variant: "filled", Size: "small", Shape: "round", Width: "default", Selection: "", State: "enabled"},
		{Family: "icon", Variant: "filled", Size: "small", Shape: "round", Width: "default", Selection: "unselected", State: "enabled"},
		{Family: "icon", Variant: "filled", Size: "small", Shape: "round", Width: "default", Selection: "selected", Selected: true, State: "enabled"},
		{Family: "icon", Variant: "tonal", Size: "small", Shape: "round", Width: "default", Selection: "", State: "enabled"},
		{Family: "icon", Variant: "filled", Size: "medium", Shape: "square", Width: "wide", Selection: "", State: "enabled"},
	}
	page, err := playground.SelectComponentPreview(iconCases, url.Values{"preview.compare": {"variants"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Cases) == 0 || page.Cases[0].Size != "small" || page.Cases[0].Shape != "round" || page.Cases[0].Width != "default" || page.Cases[0].Selection != "" {
		t.Fatalf("unexpected icon default selection: %+v", page.Cases)
	}
	for _, control := range page.Controls {
		switch control.Name {
		case "size":
			if control.Selected != "small" || control.OptionLabel("small") != "Small (default)" {
				t.Fatalf("unexpected icon size control: %#v", control)
			}
		case "shape":
			if control.Selected != "round" || control.OptionLabel("round") != "Round (default)" {
				t.Fatalf("unexpected icon shape control: %#v", control)
			}
		case "width":
			if control.Selected != "default" || control.OptionLabel("default") != "Default" {
				t.Fatalf("unexpected icon width control: %#v", control)
			}
		case "selection":
			if control.Selected != "plain" || control.OptionLabel("plain") != "Default (no toggle)" || control.OptionLabel("unselected") != "Toggle (unselected)" || control.OptionLabel("selected") != "Toggle (selected)" {
				t.Fatalf("unexpected icon selection control: %#v", control)
			}
		}
	}
	var out bytes.Buffer
	if err := webrender.SpecimenIcon(page.Cases[0]).Render(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	plainMarkup := out.String()
	if strings.Contains(plainMarkup, `aria-pressed`) || strings.Contains(plainMarkup, `data-button-toggle`) {
		t.Fatalf("default icon specimen should not emit toggle attributes: %s", plainMarkup)
	}

	for _, test := range []struct {
		selection string
		pressed   string
	}{
		{"unselected", "false"},
		{"selected", "true"},
	} {
		sel, err := playground.SelectComponentPreview(iconCases, url.Values{"preview.compare": {"variants"}, "preview.selection": {test.selection}})
		if err != nil {
			t.Fatal(err)
		}
		out.Reset()
		if err := webrender.SpecimenIcon(sel.Cases[0]).Render(context.Background(), &out); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), `aria-pressed="`+test.pressed+`"`) || !strings.Contains(out.String(), `data-button-toggle`) {
			t.Fatalf("%s toggle icon specimen missing expected attrs: %s", test.selection, out.String())
		}
	}

	interactive, err := playground.SelectComponentPreview(iconCases, url.Values{"preview.compare": {"interactive"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, control := range interactive.Controls {
		if control.Name == "variant" && (control.Selected != "filled" || control.OptionLabel("filled") != "Filled (default)") {
			t.Fatalf("unexpected icon variant default: %#v", control)
		}
	}
}
