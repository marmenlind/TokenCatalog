package server

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	webassets "github.com/marmenlind/TokenCatalog/catalog/web/assets"
	"github.com/marmenlind/TokenCatalog/source/publish"
)

func TestThemeValuesAreTypedCSS(t *testing.T) {
	for raw, expected := range map[string]string{
		`{"length":{"value":50,"unit":"PERCENT"}}`:  "50%",
		`{"color":{"alpha":1}}`:                     "rgba(0, 0, 0, 1)",
		`{"color":{"green":1,"alpha":1}}`:           "rgba(0, 255, 0, 1)",
		`{"color":{}}`:                              "",
		`{"color":{"alpha":null}}`:                  "",
		`{"fontWeight":null}`:                       "",
		`{"fontTracking":{"unit":"POINTS"}}`:        "0px",
		`{"length":{"value":24,"unit":"DIPS"}}`:     "24px",
		`{"fontSize":{"value":16,"unit":"POINTS"}}`: "16px",
		`{"shape":{"family":"SHAPE_FAMILY_ROUNDED_CORNERS","defaultSize":{"value":12,"unit":"DIPS"}}}`:                                                                     "12px",
		`{"shape":{"family":"SHAPE_FAMILY_ROUNDED_CORNERS","defaultSize":{"unit":"DIPS"}}}`:                                                                                "0px",
		`{"shape":{"family":"SHAPE_FAMILY_ROUNDED_CORNERS","defaultSize":{"unit":"DIPS"},"topRight":{"value":16,"unit":"DIPS"},"bottomRight":{"value":16,"unit":"DIPS"}}}`: "0px 16px 16px 0px",
		`{"shape":{"family":"SHAPE_FAMILY_CIRCULAR"}}`:                                                                                                                     "calc(infinity * 1px)",
		`{"fontNames":{"values":["Roboto"]}}`:                                                                                                                              `"Roboto", sans-serif`,
		`{"elevation":{"unit":"DIPS"}}`:                                                                                                                                    "0",
		`{"elevation":{"value":0,"unit":"DIPS"}}`:                                                                                                                          "0",
		`{"elevation":{"value":1,"unit":"DIPS"}}`:                                                                                                                          "1",
		`{"elevation":{"value":3,"unit":"DIPS"}}`:                                                                                                                          "2",
		`{"elevation":{"value":6,"unit":"DIPS"}}`:                                                                                                                          "3",
		`{"elevation":{"value":8,"unit":"DIPS"}}`:                                                                                                                          "4",
		`{"elevation":{"value":12,"unit":"DIPS"}}`:                                                                                                                         "5",
		`{"elevation":{"value":2,"unit":"DIPS"}}`:                                                                                                                          "",
		`{"elevation":{"value":1,"unit":"POINTS"}}`:                                                                                                                        "",
		`{"opacity":0.08}`:                           "0.08",
		`{"length":{"unit":"DIPS"}}`:                 "0px",
		`{"undefined":true}`:                         "",
		`{"arbitrary":"red; } body { display:none"}`: "",
	} {
		if got := themeValue(json.RawMessage(raw)); got != expected {
			t.Errorf("themeValue(%s) = %q, want %q", raw, got, expected)
		}
	}
}

func TestStylesUseMaterialRolesWithoutLegacyAliases(t *testing.T) {
	legacy := regexp.MustCompile(`--(?:tokens-(?:ink|page|rule|accent|font)|table-|token-(?:ink|color))`)
	for _, file := range []string{"static/app.css", "static/token-table.css"} {
		css, err := webassets.ReadStaticFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if match := legacy.Find(css); match != nil {
			t.Fatalf("%s still uses legacy styling alias %s; use the Material role directly", file, match)
		}
	}
}

func TestComponentStateProperties(t *testing.T) {
	css, err := webassets.ReadStaticFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}

	buttons, err := webassets.ReadStaticFile("static/buttons.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, variant := range []string{"filled", "tonal", "elevated"} {
		for _, state := range []string{"hovered", "focused", "pressed"} {
			if !strings.Contains(string(buttons), "--_elevation-level: var(--md-comp-button-"+variant+"-"+state+"-container-elevation)") {
				t.Fatal("missing generated elevation", variant, state)
			}
		}
	}
	if strings.Contains(string(css), ".md-filled-button") || strings.Contains(string(css), ".md-filled-tonal-button") {
		t.Fatal("handwritten button rules remain")
	}
	components, err := webassets.ReadStaticFile("static/components.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, variant := range []string{"outlined", "filled", "elevated"} {
		if !strings.Contains(string(components), "--_card-elevation: var(--md-comp-"+variant+"-card-focus-container-elevation)") {
			t.Fatal("missing generated card focus elevation", variant)
		}
	}
	if strings.Contains(string(css), ".md-outlined-card.md-interactive-card") {
		t.Fatal("handwritten card states remain")
	}
}

func assertCSSProperty(t *testing.T, css, selector, property, expected string) {
	t.Helper()
	rule := regexp.MustCompile(regexp.QuoteMeta(selector) + `\s*\{([^}]+)\}`)
	for _, match := range rule.FindAllStringSubmatch(css, -1) {
		if regexp.MustCompile(regexp.QuoteMeta(property) + `\s*:\s*` + regexp.QuoteMeta(expected) + `\s*[;}]`).MatchString(match[1] + "}") {
			return
		}
	}
	t.Errorf("%s must set %s to %s", selector, property, expected)
}

func TestThemeStillRequiresCapturedGeometryAndTypography(t *testing.T) {
	server := New(publish.PublishedState{}, "")
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, httptest.NewRequest("GET", "/theme.css", nil))
	if response.Code != 503 || !strings.Contains(response.Body.String(), "md-sys-typescale-") || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("generated colors must not invent missing geometry or typography")
	}
}

func TestStylesHaveNoSeparatePaletteOrTypeScale(t *testing.T) {
	for _, file := range []string{"static/app.css", "static/token-table.css"} {
		css, err := webassets.ReadStaticFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b|font-size:\s*[0-9.]|border-radius:\s*[0-9.]`).Match(css) {
			t.Errorf("%s contains a hard-coded palette, text size or corner size", file)
		}
	}
}

func TestReadableRolesAndDistinctCardSurface(t *testing.T) {
	app, err := webassets.ReadStaticFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(app), "typo-") || !strings.Contains(string(app), "background:var(--md-sys-color-surface-container-low)") || !strings.Contains(string(app), "background:var(--md-sys-color-surface);") {
		t.Fatal("use Material role names and a card surface separate from the page")
	}
	table, err := webassets.ReadStaticFile("static/token-table.css")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(table), "font-size: var(--md-sys-typescale-body-large-size)") || !strings.Contains(string(table), "line-height: var(--md-sys-typescale-body-large-line-height)") {
		t.Fatal("primary token content must use the readable body-large role")
	}
	response := httptest.NewRecorder()
	New(publish.PublishedState{}, "").Handler().ServeHTTP(response, httptest.NewRequest("GET", "/changes", nil))
	if strings.Contains(response.Body.String(), "typo-") || !strings.Contains(response.Body.String(), `class="md-typescale-body-large">Dates show`) {
		t.Fatal("instructions should be readable body text, not tiny metadata")
	}
}

// Opt-in check against the actual served publication, not a mock theme.
func TestThemeFromPublication(t *testing.T) {
	path := os.Getenv("TOKEN_CATALOG_THEME_DB")
	if path == "" {
		t.Skip("set TOKEN_CATALOG_THEME_DB to validate a real publication")
	}
	state, err := publish.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	css, err := publicationTheme(state)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(css, "--md-sys-color-primary:") || !strings.Contains(css, "--md-sys-typescale-body-large-font:") {
		t.Fatal("publication did not provide color and typography")
	}
	variants := make(map[string]bool)
	for _, theme := range []string{"light", "dark"} {
		for _, contrast := range []string{"default", "medium", "high"} {
			selector := `:root[data-theme="` + theme + `"][data-contrast="` + contrast + `"]`
			start := strings.Index(css, selector)
			if start < 0 {
				t.Fatalf("missing runtime theme %s / %s", theme, contrast)
			}
			block := strings.SplitN(css[start:], "}", 2)[0]
			if !strings.Contains(block, "color-scheme: "+theme) {
				t.Fatal("native controls do not follow the selected theme")
			}
			variants[strings.SplitN(block, "{", 2)[1]] = true
		}
	}
	if len(variants) != 6 {
		t.Fatal("the six appearance settings must use distinct published values")
	}
	response := httptest.NewRecorder()
	New(state, "").Handler().ServeHTTP(response, httptest.NewRequest("GET", "/theme.css", nil))
	if response.Code != 200 || response.Body.String() != css || response.Header().Get("Content-Type") != "text/css; charset=utf-8" {
		t.Fatal("theme endpoint did not serve the current publication's CSS")
	}
	response = httptest.NewRecorder()
	server := New(state, "")
	server.Handler().ServeHTTP(response, httptest.NewRequest("GET", "/changes", nil))
	if !strings.Contains(response.Body.String(), "/theme.css?v="+webassets.AssetVersion([]byte(css))) || !strings.Contains(response.Body.String(), webassets.StaticURL("app.css")) {
		t.Fatal("HTML must reference the current theme and stylesheet content versions")
	}
	response = httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/theme.css?v="+webassets.AssetVersion([]byte(css)), nil)
	server.Handler().ServeHTTP(response, request)
	if response.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Fatal("publication theme should be browser-cached")
	}
	etag := response.Header().Get("ETag")
	request.Header.Set("If-None-Match", etag)
	response = httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != 304 || response.Body.Len() != 0 {
		t.Fatal("unchanged theme should not transfer CSS again")
	}
	for _, file := range []string{"roboto-latin.woff2", "roboto-latin-ext.woff2"} {
		font, err := webassets.ReadStaticFile("static/fonts/" + file)
		if err != nil || len(font) < 4 || string(font[:4]) != "wOF2" {
			t.Fatalf("missing or invalid self-hosted font: %s", file)
		}
	}
}

func TestThemeReferencesAcceptFormattedCSS(t *testing.T) {
	css := "color:var(--md-sys-color-primary); background:var(\n --md-comp-filled-tonal-icon-button-unselected-container-color\n); border-color:var( --md-sys-color-outline, transparent);"
	matches := themeTokenReference.FindAllStringSubmatch(css, -1)
	if len(matches) != 3 || matches[1][1] != "md-comp-filled-tonal-icon-button-unselected-container-color" || matches[2][1] != "md-sys-color-outline" {
		t.Fatal("formatted token references must remain part of theme validation")
	}
}
