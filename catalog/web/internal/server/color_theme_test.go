package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	webview "github.com/marmenlind/TokenCatalog/catalog/web/internal/presentation"
	"github.com/marmenlind/TokenCatalog/forge/material"
	"github.com/marmenlind/TokenCatalog/source/dtcg"
	"github.com/marmenlind/TokenCatalog/source/publish"
)

// The captured component uses a role which, in turn, references a source
// palette. A generated role must end that chain without changing the capture.
func colorPresetFixture() (*Server, publish.SubjectView) {
	key := publish.SubjectKey{Kind: publish.SubjectComponent, Slug: "buttons"}
	subject := publish.SubjectView{Key: key}
	for _, name := range []string{"md.comp.button.filled.container.color", "md.sys.color.primary", "md.ref.palette.primary40"} {
		token := publish.TokenView{SourceName: name, Category: "COLOR"}
		for _, audience := range []string{"1P Baseline", "3P"} {
			hex := "#6750a4"
			if audience == "1P Baseline" {
				hex = "#0b57d0"
			}
			value := publish.TokenValueView{ContextLabels: []string{"Audience: " + audience}, Value: material.SourceColor(hex)}
			switch name {
			case "md.comp.button.filled.container.color":
				value.References = []publish.TokenReference{{Name: "md.sys.color.primary", References: []publish.TokenReference{{Name: "md.ref.palette.primary40"}}}}
			case "md.sys.color.primary":
				value.References = []publish.TokenReference{{Name: "md.ref.palette.primary40"}}
			}
			for _, mode := range []string{"Light", "Dark"} {
				for _, contrast := range []string{"Default", "Medium contrast", "High contrast"} {
					item := value
					item.ContextLabels = []string{"Audience: " + audience, "Theme: " + mode, "Contrast: " + contrast}
					token.Values = append(token.Values, item)
				}
			}
		}
		subject.Tokens = append(subject.Tokens, token)
	}
	server := New(publish.PublishedState{Subjects: map[publish.SubjectKey]publish.SubjectView{key: subject}}, "")
	server.cssValues = map[string]map[string]string{}
	for _, token := range subject.Tokens {
		for _, value := range token.Values {
			server.cssValues[dtcg.ValueKey(value.Value)] = map[string]string{"": tokenColor(value.Value)}
		}
	}
	return server, subject
}

func TestAudienceContextsKeepTokenValuesAndExportsTogether(t *testing.T) {
	server, subject := colorPresetFixture()
	before, _ := json.Marshal(server.state)
	for _, mode := range []string{"Light", "Dark"} {
		for _, contrast := range []string{"Default", "Medium contrast", "High contrast"} {
			for _, preset := range []string{"Lindstruct", "1P Baseline", "3P"} {
				t.Run(mode+"/"+contrast+"/"+preset, func(t *testing.T) {
					query := url.Values{"scope": {"subject"}, "kind": {"component"}, "slug": {"buttons"}, "set": {"all"}, "context.Audience": {preset}, "context.Theme": {mode}, "context.Contrast": {contrast}}
					want := material.Colors(mode, contrast)["md.sys.color.primary"]
					if preset == "1P Baseline" {
						want = "#0b57d0"
					} else if preset == "3P" {
						want = "#6750a4"
					}
					browser := buildTokenBrowser(subject, query)
					rows := 0
					var visit func([]webview.TokenGroup)
					visit = func(groups []webview.TokenGroup) {
						for _, group := range groups {
							for _, row := range group.Tokens {
								if row.SourceName == "md.ref.palette.primary40" && preset == "Lindstruct" {
									continue // Dynamic role tones can change with contrast.
								}
								rows++
								if row.Value != strings.ToUpper(want) {
									t.Errorf("%s = %s, want %s", row.SourceName, row.Value, want)
								}
							}
							visit(group.Children)
						}
					}
					visit(browser.Selected.Groups)
					if rows < 2 {
						t.Fatal("missing table rows")
					}
					document, _, _, _, err := server.exportDocument(query)
					if err != nil {
						t.Fatal(err)
					}
					nodes := dtcg.NamedNodes(document)
					if preset == "Lindstruct" {
						if value, _ := json.Marshal(nodes["md.sys.color.primary"]["$value"]); string(value) == "null" || strings.Contains(string(value), "{md.") {
							t.Fatal("generated role still claims a captured palette reference")
						}
					}
					css, err := server.exportCSS(document)
					if err != nil {
						t.Fatal(err)
					}
					if !strings.Contains(string(css), "--md-comp-button-filled-container-color: var(--md-sys-color-primary)") {
						t.Fatal("component export lost its semantic mapping")
					}
					if preset == "Lindstruct" && !strings.Contains(string(css), "--md-sys-color-primary: "+want) {
						t.Fatal("CSS export uses captured colors")
					}
					query.Set("format", "source")
					body, _, filename, err := server.exportTokenFile(query)
					if err != nil {
						t.Fatal(err)
					}
					if preset == "Lindstruct" && (!strings.Contains(string(body), `"generated": true`) || !strings.Contains(filename, "lindstruct")) {
						t.Fatal("generated source-shaped export lacks provenance")
					}
				})
			}
		}
	}
	after, _ := json.Marshal(server.state)
	if string(before) != string(after) {
		t.Fatal("themed views or exports changed the captured publication")
	}
}

func TestAudienceContextDefaultsAndLinks(t *testing.T) {
	server, subject := colorPresetFixture()
	for _, test := range []struct{ query, audience string }{
		{"", "Lindstruct"}, {"context.Audience=1P+Baseline", "1P Baseline"},
		{"context.Audience=3P", "3P"}, {"context.Audience=Lindstruct", "Lindstruct"},
	} {
		query, _ := url.ParseQuery(test.query)
		for _, filter := range buildTokenBrowser(subject, query).Filters {
			if filter.Name == "Audience" && filter.Selected != test.audience {
				t.Errorf("%s: got %s, want %s", test.query, filter.Selected, test.audience)
			}
		}
		for _, control := range server.exportPage(&subject, query).Contexts {
			if control.Name == "Audience" && control.Selected != test.audience {
				t.Errorf("download %s: got %s, want %s", test.query, control.Selected, test.audience)
			}
		}
	}
}

func TestAudienceContextBatchDownload(t *testing.T) {
	server, _ := colorPresetFixture()
	query := url.Values{"scope": {"subject"}, "kind": {"component"}, "slug": {"buttons"}, "format": {"css", "source"}, "context.Audience": {"Lindstruct", "1P Baseline", "3P"}}
	choices, err := server.exportContextChoices(query)
	if err != nil || len(choices["Audience"]) != 3 {
		t.Fatalf("context choices: %v, %v", choices, err)
	}
	if query.Get("context.Audience") != "Lindstruct" {
		t.Fatal("validating choices mutated the selection")
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/downloads/export?"+query.Encode(), nil)
	if !server.handleExportBatch(w, r, query) || w.Code != 200 {
		t.Fatalf("batch: %d %s", w.Code, w.Body.String())
	}
	archive, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	colors := map[string]bool{}
	for _, file := range archive.File {
		if !strings.HasSuffix(file.Name, "-source.json") {
			continue
		}
		reader, _ := file.Open()
		data, _ := io.ReadAll(reader)
		reader.Close()
		var source struct {
			Subjects []publish.PublicSubject `json:"subjects"`
		}
		if err := json.Unmarshal(data, &source); err != nil {
			t.Fatal(err)
		}
		for _, subject := range source.Subjects {
			for _, token := range subject.Tokens {
				if token.Name == "md.sys.color.primary" && len(token.Values) == 1 {
					colors[tokenColorLabel(token.Values[0].Value)] = true
				}
			}
		}
	}
	if len(colors) != 3 {
		t.Fatalf("ZIP did not preserve the three contexts: %v", colors)
	}
}

func TestSourceColorPreservesSmallChannelValues(t *testing.T) {
	if got := tokenColorLabel(material.SourceColor("#000001")); got != "#000001" {
		t.Fatal(got)
	}
}
