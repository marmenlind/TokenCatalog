package playground

import (
	"errors"
	"fmt"
	"net/url"

	"sort"
	"strings"

	webview "github.com/marmenlind/TokenCatalog/catalog/web/internal/presentation"
)

var ErrPreviewInput = errors.New("invalid playground selection")

// Only one dimension varies in a comparison. The source configurations define
// valid combinations; the page never constructs a Cartesian product.
func SelectComponentPreview(cases []webview.ComponentCase, query url.Values) (*webview.ComponentPreview, error) {

	scrollField := len(cases) > 0 && cases[0].Family == "scroll-field"
	if scrollField {
		specimens := make([]webview.ComponentCase, 0, len(cases))
		for _, c := range cases {
			if c.Variant == "numeric" {
				specimens = append(specimens, c)
			}
		}
		cases = specimens
	}
	if len(cases) > 0 && cases[0].Family == "list" {
		expanded := append([]webview.ComponentCase(nil), cases...)
		for _, c := range cases {
			if c.Control == "select" && c.Width == "none" {
				for _, width := range []string{"checkbox", "radio"} {
					copy := c
					copy.Width = width
					expanded = append(expanded, copy)
				}
			}
		}
		cases = expanded
	}
	if len(cases) > 0 && cases[0].Family == "split" {
		expanded := make([]webview.ComponentCase, 0, len(cases)*3)
		for _, c := range cases {
			for _, content := range []string{"icon-label", "label", "icon"} {
				c.Shape = content
				expanded = append(expanded, c)
			}
		}
		cases = expanded
	}
	if len(cases) > 0 && cases[0].Family == "button-group" {
		filtered := make([]webview.ComponentCase, 0, len(cases))
		for _, c := range cases {
			if c.Control == "standard" && c.Variant == "elevated" {
				continue
			}
			filtered = append(filtered, c)
		}
		cases = filtered
	}
	if len(cases) > 0 && cases[0].Family == "toolbar" {
		queryCopy := make(url.Values, len(query))
		for key, values := range query {
			queryCopy[key] = append([]string(nil), values...)
		}
		query = queryCopy
		if query.Get("preview.variant") == "floating-fab" {
			query.Set("preview.variant", "floating")
			if query.Get("preview.size") == "" {
				query.Set("preview.size", "small")
			}
		}
		if query.Get("preview.compare") == "variants" {
			query.Set("preview.orientation", "horizontal")
			query.Set("preview.size", "none")
		}
		if query.Get("preview.compare") == "sizes" {
			query.Set("preview.variant", "floating")
		}
	}
	options := map[string][]string{}
	for _, c := range cases {
		for key, value := range webview.PreviewDimensions(c) {
			if value != "" && !ContainsPreview(options[key], value) {
				options[key] = append(options[key], value)
			}
		}
	}
	comparisons := []string{"states"}
	if len(options["size"]) > 1 {
		comparisons = append(comparisons, "sizes")
	}
	if len(options["variant"]) > 1 {
		comparisons = append(comparisons, "variants")
	}
	comparisons = append(comparisons, "interactive")
	search := len(cases) > 0 && cases[0].Family == "search"
	if search {
		comparisons = []string{"layouts", "styles", "states", "interactive"}
	}
	comparison := query.Get("preview.compare")
	if scrollField && (comparison == "" || comparison == "variants") {
		comparison = "sizes"
	}
	if search && comparison == "variants" {
		comparison = "layouts"
	}
	if comparison == "" {
		comparison = "states"
		if len(options["variant"]) > 1 {
			comparison = "variants"
		}
	}
	if search && comparison == "variants" {
		comparison = "layouts"
	}
	if !ContainsPreview(comparisons, comparison) {
		return nil, fmt.Errorf("%w: comparison %s", ErrPreviewInput, comparison)
	}
	varying := map[string]string{"states": "state", "sizes": "size", "variants": "variant", "layouts": "variant", "styles": "control"}[comparison]
	timePrimary := len(cases) > 0 && cases[0].Family == "time" && (varying == "variant" || comparison == "interactive")
	result := &webview.ComponentPreview{Interactive: comparison == "interactive", Dimension: varying}
	result.Controls = append(result.Controls, webview.PreviewControl{Name: "compare", Label: "Show", Selected: comparison, Options: comparisons})
	defaults := map[string]string{"variant": "tonal", "size": "small", "shape": "round", "state": "enabled", "selection": "plain", "control": "indeterminate"}
	if len(cases) > 0 && cases[0].Family == "menu" {
		defaults["variant"] = "standard"
	}
	if len(cases) > 0 && cases[0].Family == "slider" {
		defaults["size"] = "xsmall"
		defaults["shape"] = "value-indicator"
	}
	if len(cases) > 0 && (cases[0].Family == "fab" || cases[0].Family == "extended-fab") {
		defaults["size"] = "default"
		defaults["variant"] = "primary-container"
	}
	if len(cases) > 0 && cases[0].Family == "search" {
		defaults["variant"] = "adaptive"
		defaults["control"] = "contained"
		if comparison == "layouts" || comparison == "styles" {
			defaults["disclosure"] = "expanded"
		}
	}
	if len(cases) > 0 && cases[0].Family == "button-group" {
		filtered := make([]webview.ComponentCase, 0, len(cases))
		for _, c := range cases {
			if c.Control == "standard" && c.Variant == "elevated" {
				continue
			}
			filtered = append(filtered, c)
		}
		cases = filtered
	}
	if len(cases) > 0 && cases[0].Family == "toolbar" {
		defaults["size"] = "none"
	}
	if len(cases) > 0 && cases[0].Family == "icon" {
		defaults["variant"] = "filled"
	}
	if len(cases) > 0 && cases[0].Family == "button-group" {
		defaults["control"] = "connected"
	}
	selected := map[string]string{}
	keys := []string{"control", "mode", "disclosure", "variant", "headline", "orientation", "size", "shape", "width", "selection", "elevation", "error", "state"}
	if len(cases) > 0 && cases[0].Family == "time" {
		keys = []string{"style", "variant", "placement", "orientation", "width", "control", "shape", "selection", "state"}
		if timePrimary {
			keys = []string{"style", "variant", "placement", "orientation", "width", "state"}
		}
		defaults["style"], defaults["variant"], defaults["placement"] = "expressive", "clock", "modal"
	}
	if len(cases) > 0 && cases[0].Family == "scroll-field" {
		keys = []string{"size", "width", "state"}
		if result.Interactive {
			defaults["width"] = "fill"
		}
	}
	if len(cases) > 0 && cases[0].Family == "date" {
		keys = []string{"mode", "variant", "control", "selection", "state"}
	}
	if len(cases) > 0 && cases[0].Family == "menu" {
		keys = []string{"control", "mode", "variant", "orientation", "size", "shape", "disclosure", "width", "selection", "elevation", "error", "state"}
	}
	if len(cases) > 0 && cases[0].Family == "dialog" {
		keys = []string{"variant", "headline", "control", "mode", "orientation", "shape", "width", "state"}
	}
	if len(cases) > 0 && cases[0].Family == "chip" {
		keys = []string{"variant", "control", "shape", "width", "selection", "elevation", "state"}
		defaults["control"] = "expressive"
	}
	if len(cases) > 0 && (cases[0].Family == "field" || cases[0].Family == "select" || cases[0].Family == "autocomplete") {
		keys = []string{"control", "style", "variant", "shape", "width", "error", "state"}
		defaults["control"] = "field"
		defaults["style"] = "expressive"
		control := query.Get("preview.control")
		if control == "" {
			control = defaults["control"]
		}
		if control == "field" {
			defaults["variant"] = "filled"
		} else {
			defaults["variant"] = "outlined"
		}
	}
	for _, key := range keys {
		var values []string
		for _, candidate := range cases {
			dims := webview.PreviewDimensions(candidate)
			matches := true
			for prior, value := range selected {
				if prior != varying && dims[prior] != "" && dims[prior] != value {
					matches = false
					break
				}
			}
			if value := dims[key]; matches && value != "" && !ContainsPreview(values, value) {
				values = append(values, value)
			}
		}
		if len(values) == 0 {
			continue
		}
		value := query.Get("preview." + key)
		if cases[0].Family == "button-group" && key == "shape" {
			switch value {
			case "default":
				if selected["control"] == "connected" {
					value = "single"
				} else {
					value = "none"
				}
			case "single-optional":
				value = "single"
			}
		}
		if value == "" {
			value = defaults[key]
			if key == "size" && cases[0].Family != "button-group" && cases[0].Family != "icon" {
				for _, preferred := range []string{"medium", "default"} {
					if ContainsPreview(values, preferred) {
						value = preferred
						break
					}
				}
			}
			if !ContainsPreview(values, value) {
				value = values[0]
			}
		}
		if !ContainsPreview(options[key], value) {
			return nil, fmt.Errorf("%w: %s %s", ErrPreviewInput, key, value)
		}
		if !ContainsPreview(values, value) {
			value = values[0]
		}
		if cases[0].Family == "tabs" && key == "selection" && comparison != "states" {
			value = "selected"
		}
		if search && comparison == "states" && key == "disclosure" {
			value = "collapsed"
		}
		if comparison == "interactive" && key == "state" {
			value = "enabled"
		}
		selected[key] = value
		if key != varying && (len(values) > 1 || cases[0].Family == "time" && key == "variant" && varying != "variant") && !(search && comparison == "states" && key == "disclosure") && !(comparison == "interactive" && key == "state") && !(cases[0].Family == "tabs" && key == "selection" && comparison != "states") {
			result.Controls = append(result.Controls, webview.PreviewControl{Name: key, Label: PreviewControlLabel(cases[0].Family, key), Selected: value, Options: values})
		}
	}
	for _, c := range cases {
		if timePrimary {
			primaryControl := map[string]string{"clock": "value", "input": "field", "scroll": "scroll"}[c.Variant]
			if c.Control != primaryControl || c.Shape != "hour" || c.Selection == "unselected" {
				continue
			}
		}
		if c.Family == "search" && comparison == "layouts" && c.Variant == "adaptive" {
			continue
		}
		matches := true
		for key, value := range webview.PreviewDimensions(c) {
			if scrollField && key == "variant" {
				continue
			}
			if timePrimary && (key == "control" || key == "shape" || key == "selection") {
				continue
			}
			if key != varying && value != "" && value != selected[key] {
				matches = false
				break
			}
		}
		if matches {
			if result.Interactive {
				c.State = "interactive"
			}
			result.Cases = append(result.Cases, c)
		}
	}
	if len(result.Cases) > 0 && result.Cases[0].Family == "badge" {
		if err := ConfigureBadgePreview(result, query); err != nil {
			return nil, err
		}
	}
	if len(result.Cases) > 0 && result.Cases[0].Family == "carousel" {
		if err := ConfigureCarouselPreview(result, query); err != nil {
			return nil, err
		}
	}
	if len(result.Cases) > 0 && result.Cases[0].Family == "menu" {
		if err := ConfigureMenuPreview(result, query); err != nil {
			return nil, err
		}
	}
	if len(result.Cases) > 0 && result.Cases[0].Family == "slider" {
		if err := ConfigureSliderPreview(result, query); err != nil {
			return nil, err
		}
	}
	if len(result.Cases) > 0 && result.Cases[0].Family == "toolbar" {
		if err := ConfigureToolbarPreview(result, query); err != nil {
			return nil, err
		}
	}
	if len(result.Cases) > 0 && result.Cases[0].Family == "segmented" {
		if err := ConfigureSegmentedPreview(result, query); err != nil {
			return nil, err
		}
	}
	if len(result.Cases) > 0 && result.Cases[0].Family == "search" {
		if err := ConfigureSearchPreview(result, query); err != nil {
			return nil, err
		}
	}
	if len(result.Cases) > 0 && result.Cases[0].Family == "tabs" {
		if err := ConfigureTabsPreview(result, query); err != nil {
			return nil, err
		}
	}
	if len(result.Cases) > 0 && result.Cases[0].Family == "nav-bar" {
		if err := ConfigureNavBarPreview(result, query); err != nil {
			return nil, err
		}
	}
	if len(result.Cases) > 0 && result.Cases[0].Family == "nav-rail" {
		if err := ConfigureNavigationPreview(result, query); err != nil {
			return nil, err
		}
	}
	if len(result.Cases) > 0 && result.Cases[0].Family == "list" {
		if err := ConfigureListPreview(result, query); err != nil {
			return nil, err
		}
	}
	if len(cases) > 0 && cases[0].Family == "date" {
		for i := range result.Controls {
			if result.Controls[i].Name == "variant" {
				result.Controls[i].Labels = map[string]string{"docked": "Docked date picker", "modal": "Modal date picker", "input": "Modal date input", "full-screen": "Full-screen date picker"}
			}
		}
	}
	if len(cases) > 0 && cases[0].Family == "dialog" {
		for i := range result.Controls {
			if result.Controls[i].Name == "shape" {
				result.Controls[i].Labels = map[string]string{"plain": "None", "icon": "Icon", "divided": "Dividers", "icon-divided": "Icon and dividers"}
			}
		}
	}
	if len(result.Cases) > 0 && result.Cases[0].Family == "chip" && comparison == "interactive" {
		layout := query.Get("preview.layout")
		if layout == "" {
			layout = "set"
		}
		if !ContainsPreview([]string{"set", "single"}, layout) {
			return nil, fmt.Errorf("%w: layout %s", ErrPreviewInput, layout)
		}
		result.Controls = append(result.Controls, webview.PreviewControl{
			Name: "layout", Label: "Layout", Selected: layout, Options: []string{"set", "single"},
			Labels: map[string]string{"set": "Chip set", "single": "Single chip"},
		})
		mode := ""
		if layout == "set" && (result.Cases[0].Variant == "filter" || result.Cases[0].Variant == "input") {
			mode = query.Get("preview.selection_mode")
			if mode == "" {
				mode = "multiple"
			}
			if !ContainsPreview([]string{"multiple", "single"}, mode) {
				return nil, fmt.Errorf("%w: selection_mode %s", ErrPreviewInput, mode)
			}
			result.Controls = append(result.Controls, webview.PreviewControl{
				Name: "selection_mode", Label: "Selection mode", Selected: mode, Options: []string{"multiple", "single"},
				Labels: map[string]string{"multiple": "Multi-select", "single": "Single-select"},
			})
		}
		for i := range result.Cases {
			result.Cases[i].ChipLayout = layout
			result.Cases[i].ChipSelectionMode = mode
		}
	}
	if len(result.Cases) > 0 && result.Cases[0].Family == "field" && result.Cases[0].FieldStyle == "expressive" {
		layout := query.Get("preview.layout")
		if layout == "" {
			layout = "standard"
		}
		if !ContainsPreview([]string{"standard", "connected"}, layout) {
			return nil, fmt.Errorf("%w: layout %s", ErrPreviewInput, layout)
		}
		result.Controls = append(result.Controls, webview.PreviewControl{
			Name: "layout", Label: "Layout", Selected: layout, Options: []string{"standard", "connected"},
		})
		for i := range result.Cases {
			result.Cases[i].FieldLayout = layout
		}
	}
	if len(result.Cases) > 0 && result.Cases[0].Family == "button" {
		color := query.Get("preview.color")
		sameVariant := comparison != "variants"
		if sameVariant {
			defaultColor := "primary"
			colors := []string{"default", "secondary", "tertiary", "error"}
			if result.Cases[0].Variant == "tonal" {
				defaultColor = "secondary"
				colors = []string{"primary", "default", "tertiary", "error"}
			}
			if color == "" || color == defaultColor {
				color = "default"
			}
			if !ContainsPreview(colors, color) {
				return nil, fmt.Errorf("%w: color %s", ErrPreviewInput, color)
			}
			result.Controls = append(result.Controls, webview.PreviewControl{
				Name: "color", Label: "Color", Selected: color, Options: colors,
				Labels: map[string]string{"default": webview.PreviewLabel(defaultColor) + " (default)"},
			})
			if color != "default" {
				for i := range result.Cases {
					result.Cases[i].Color = color
				}
			}
		} else {
			colors := []string{"default", "primary", "secondary", "tertiary", "error"}
			if color == "" {
				color = "default"
			}
			if !ContainsPreview(colors, color) {
				return nil, fmt.Errorf("%w: color %s", ErrPreviewInput, color)
			}
			result.Controls = append(result.Controls, webview.PreviewControl{
				Name: "color", Label: "Color", Selected: color, Options: colors,
				Labels: map[string]string{"default": "Per variant (default)"},
			})
			if color != "default" {
				for i := range result.Cases {
					result.Cases[i].Color = color
				}
			}
		}
	}
	if len(result.Cases) > 0 && result.Cases[0].Family == "scroll-field" {
		if err := configureScrollFieldPreview(result, query); err != nil {
			return nil, err
		}
	}
	if len(result.Cases) > 0 && result.Cases[0].Family == "time" {
		if err := configureTimePickerPreview(result, query); err != nil {
			return nil, err
		}
	}
	if len(result.Cases) > 0 && result.Cases[0].Family == "button-group" {
		connected := result.Cases[0].Control == "connected"
		optional := query.Get("preview.shape") == "single-optional"
		for i := range result.Controls {
			if result.Controls[i].Name == "size" {
				result.Controls[i].Labels = map[string]string{"small": "Small (default)"}
			}
			if result.Controls[i].Name == "shape" {
				if connected {
					result.Controls[i].Options = []string{"default", "single-optional", "multiple"}
					result.Controls[i].Labels = map[string]string{
						"default":         "Single (required, default)",
						"single-optional": "Single (optional)",
						"multiple":        "Multiple",
					}
					switch result.Controls[i].Selected {
					case "single":
						if optional {
							result.Controls[i].Selected = "single-optional"
						} else {
							result.Controls[i].Selected = "default"
						}
					}
				} else {
					result.Controls[i].Options = []string{"default", "single", "single-optional", "multiple"}
					result.Controls[i].Labels = map[string]string{
						"default":         "None (default)",
						"single":          "Single (required)",
						"single-optional": "Single (optional)",
						"multiple":        "Multiple",
					}
					switch result.Controls[i].Selected {
					case "none":
						result.Controls[i].Selected = "default"
					case "single":
						if optional {
							result.Controls[i].Selected = "single-optional"
						}
					}
				}
			}
		}

		defaultContent := "icon-label"
		contentOptions := []string{"default", "label", "mixed"}
		contentLabels := map[string]string{
			"default": "Icon and label (default)",
			"label":   "Label",
			"mixed":   "Mixed buttons & icons",
		}
		if connected {
			defaultContent = "label"
			contentOptions = []string{"default", "icon-label", "icon"}
			contentLabels = map[string]string{
				"default":    "Label (default)",
				"icon-label": "Icon and label",
				"icon":       "Icon only",
			}
		}
		content := query.Get("preview.content")
		if content == "" || content == defaultContent {
			content = "default"
		} else if !ContainsPreview(contentOptions, content) {
			if ContainsPreview([]string{"label", "icon-label", "icon", "mixed"}, content) {
				content = "default"
			} else {
				return nil, fmt.Errorf("%w: content %s", ErrPreviewInput, content)
			}
		}
		result.Controls = append(result.Controls, webview.PreviewControl{
			Name: "content", Label: "Content", Options: contentOptions, Selected: content, Labels: contentLabels,
		})
		resolvedContent := content
		if resolvedContent == "default" {
			resolvedContent = defaultContent
		}

		shapeOptions := []string{"round", "square"}
		outerShape := query.Get("preview.outer-shape")
		if outerShape == "" {
			outerShape = "round"
		}
		if !ContainsPreview(shapeOptions, outerShape) {
			return nil, fmt.Errorf("%w: outer-shape %s", ErrPreviewInput, outerShape)
		}
		shapeLabel := "Shape"
		if connected {
			shapeLabel = "Outer shape"
		}
		result.Controls = append(result.Controls, webview.PreviewControl{
			Name: "outer-shape", Label: shapeLabel, Options: shapeOptions, Selected: outerShape,
			Labels: map[string]string{"round": "Round (default)", "square": "Square"},
		})

		defaultWidth := "hug"
		widths := []string{"default", "fill"}
		widthLabels := map[string]string{"default": "Hug (default)", "fill": "Fill"}
		if connected {
			defaultWidth = "fill"
			widths = []string{"default", "hug"}
			widthLabels = map[string]string{"default": "Fill (default)", "hug": "Hug"}
		}
		width := query.Get("preview.width")
		if width == "" || width == defaultWidth {
			width = "default"
		}
		if !ContainsPreview(widths, width) {
			return nil, fmt.Errorf("%w: width %s", ErrPreviewInput, width)
		}
		result.Controls = append(result.Controls, webview.PreviewControl{
			Name: "width", Label: "Width", Options: widths, Selected: width, Labels: widthLabels,
		})
		resolvedWidth := width
		if resolvedWidth == "default" {
			resolvedWidth = defaultWidth
		}
		for i := range result.Cases {
			result.Cases[i].Width = resolvedWidth
			result.Cases[i].GroupContent = resolvedContent
			result.Cases[i].GroupOuterShape = outerShape
			result.Cases[i].GroupSelectionOptional = optional
		}
	}
	if len(result.Cases) > 0 && result.Cases[0].Family == "icon" {
		for i := range result.Controls {
			switch result.Controls[i].Name {
			case "variant":
				result.Controls[i].Labels = map[string]string{"filled": "Filled (default)"}
			case "size":
				result.Controls[i].Labels = map[string]string{"small": "Small (default)"}
			case "shape":
				result.Controls[i].Labels = map[string]string{"round": "Round (default)"}
			case "width":
				result.Controls[i].Labels = map[string]string{"default": "Default"}
			case "selection":
				result.Controls[i].Labels = map[string]string{
					"plain":      "Default (no toggle)",
					"unselected": "Toggle (unselected)",
					"selected":   "Toggle (selected)",
				}
			}
		}
	}
	for key, values := range query {
		if strings.HasPrefix(key, "preview.") {
			continue
		}
		for _, value := range values {
			result.Hidden = append(result.Hidden, webview.PreviewHidden{Name: key, Value: value})
		}
	}
	sort.Slice(result.Hidden, func(i, j int) bool {
		if result.Hidden[i].Name != result.Hidden[j].Name {
			return result.Hidden[i].Name < result.Hidden[j].Name
		}
		return result.Hidden[i].Value < result.Hidden[j].Value
	})
	return result, nil
}

func ContainsPreview(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}

func PreviewControlLabel(family, key string) string {
	if family == "nav-rail" && key == "width" {
		return "Collapsed width"
	}
	if family == "nav-rail" && key == "orientation" {
		return "Label layout"
	}
	if family == "nav-rail" && key == "size" {
		return "Item height"
	}
	if family == "divider" {
		if key == "control" {
			return "Content"
		}
		if key == "width" {
			return "Outer spacing"
		}
		if key == "shape" {
			return "Inset sides"
		}
	}
	if family == "menu" {
		if key == "shape" {
			return "Content"
		}
		if key == "disclosure" {
			return "Submenu"
		}
	}
	if family == "dialog" {
		switch key {
		case "control":
			return "State target"
		case "orientation":
			return "Actions"
		case "width":
			return "Scroll position"
		case "shape":
			return "Decoration"
		case "mode":
			return "Content length"
		}
	}

	if family == "field" || family == "select" || family == "autocomplete" {
		if key == "style" {
			return "Style"
		}
		if key == "layout" {
			return "Layout"
		}
		if key == "shape" {
			return "Content"
		}
		if key == "width" {
			return "Value"
		}
	}

	if family == "chip" {
		if key == "control" {
			return "Style"
		}
		if key == "shape" {
			return "Leading content"
		}
		if key == "width" {
			return "Removal"
		}
	}
	if family == "scroll-field" {
		if key == "width" {
			return "Width"
		}
	}
	if family == "time" {
		switch key {
		case "style":
			return "Style"
		case "placement":
			return "Placement"
		case "width":
			return "Time format"
		case "control":
			return "Picker part"
		case "shape":
			return "Active field"
		case "orientation":
			return "Layout"
		}
	}
	if family == "date" {
		if key == "mode" {
			return "Selection"
		}
		if key == "control" {
			return "Calendar view"
		}
		if key == "selection" {
			return "Date appearance"
		}
	}
	if family == "search" {
		switch key {
		case "control":
			return "Style"
		case "variant":
			return "Layout"
		case "shape":
			return "Leading content"
		case "width":
			return "Trailing action"
		}
	}
	if family == "carousel" {
		if key == "control" {
			return "Item outline"
		}
		if key == "size" {
			return "Preview size"
		}
	}
	if family == "list" {
		switch key {
		case "control":
			return "Behavior"
		case "variant":
			return "Layout"
		case "width":
			return "Leading content"
		case "shape":
			return "Shapes"
		case "size":
			return "Text lines"
		case "mode":
			return "Selection mode"
		}
	}
	if family == "fab-menu" && key == "control" {
		return "State target"
	}
	if family == "button-group" && key == "control" {
		return "Layout"
	}
	if family == "button-group" && key == "shape" {
		return "Selection mode"
	}
	if strings.HasSuffix(family, "-sheet") && key == "control" {
		return "Behavior"
	}
	if strings.HasSuffix(family, "-sheet") && key == "orientation" {
		return "Edge"
	}
	if family == "toolbar" && key == "control" {
		return "Color"
	}
	if (family == "toolbar" || family == "split") && key == "shape" {
		return "Content"
	}
	if family == "slider" && key == "shape" {
		return "Value label"
	}
	return webview.PreviewLabel(key)
}
