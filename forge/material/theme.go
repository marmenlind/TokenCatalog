// Package material provides the generated Lindstruct color theme without
// changing captured Material publications.
package material

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"strconv"
	"strings"
)

//go:embed brand/color-theme.json
var colorThemeJSON []byte

type Appearance struct {
	ID       string            `json:"id"`
	Theme    string            `json:"theme"`
	Contrast string            `json:"contrast"`
	Values   map[string]string `json:"values"`
}

var colorTheme = func() struct {
	Version     string       `json:"version"`
	Appearances []Appearance `json:"appearances"`
} {
	var result struct {
		Version     string       `json:"version"`
		Appearances []Appearance `json:"appearances"`
	}
	if err := json.Unmarshal(colorThemeJSON, &result); err != nil {
		panic(err)
	}
	return result
}()

func Colors(theme, contrast string) map[string]string {
	theme = strings.ToLower(theme)
	contrast = strings.ToLower(strings.TrimSuffix(contrast, " contrast"))
	if theme != "dark" {
		theme = "light"
	}
	if contrast != "medium" && contrast != "high" {
		contrast = "default"
	}
	for _, appearance := range colorTheme.Appearances {
		if appearance.Theme == theme && appearance.Contrast == contrast {
			return maps.Clone(appearance.Values)
		}
	}
	panic("missing generated Lindstruct appearance")
}

func Version() string { return colorTheme.Version }

// SourceColor uses the captured-value representation consumed by Catalog.
func SourceColor(hex string) json.RawMessage {
	parts := make([]uint64, 3)
	for index := range parts {
		parts[index], _ = strconv.ParseUint(hex[1+index*2:3+index*2], 16, 8)
	}
	return json.RawMessage(fmt.Sprintf(`{"color":{"red":%g,"green":%g,"blue":%g,"alpha":1}}`, float64(parts[0])/255, float64(parts[1])/255, float64(parts[2])/255))
}

func DTCGColor(hex string) map[string]any {
	components := make([]float64, 3)
	for index := range components {
		value, _ := strconv.ParseUint(hex[1+index*2:3+index*2], 16, 8)
		components[index] = float64(value) / 255
	}
	return map[string]any{"colorSpace": "srgb", "components": components, "alpha": 1}
}
