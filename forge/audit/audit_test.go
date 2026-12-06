package audit

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/marmenlind/TokenCatalog/source/publish"
)

func TestSelectorSpecificity(t *testing.T) {
	cases := []struct {
		sel  string
		want Specificity
	}{
		{".md-chip", Specificity{0, 1, 0}},
		{":is(.md-filter-chip, .md-input-chip):where([data-control=\"expressive\"])", Specificity{0, 1, 0}},
		{".md-filter-chip:where(:not([data-selected=\"true\"])) .md-chip-check", Specificity{0, 2, 0}},
		{":is(.md-filter-chip, .md-input-chip):has(> .md-chip-remove) > .md-chip-primary", Specificity{0, 3, 0}},
		{".md-button[data-size=\"xsmall\"]:disabled::before", Specificity{0, 3, 1}},
		{"#root .card > span, .fallback", Specificity{1, 1, 1}},
		{"li:nth-child(2n of .item.active)", Specificity{0, 3, 1}},
		{`[data-text="a, b [c]"]`, Specificity{0, 1, 0}},
	}
	for _, tc := range cases {
		got := SelectorSpecificity(tc.sel)
		if got != tc.want {
			t.Errorf("SelectorSpecificity(%q) = %v, want %v", tc.sel, got, tc.want)
		}
	}
}

func TestScanCSSDeclarations(t *testing.T) {
	css := `/* leading comment */
.md-chip {
  --_chip-gap: 4px;
  background: url("data:image/svg+xml;utf8,<svg></svg>");
}
@media (prefers-reduced-motion: reduce) {
  .md-chip {
    --_chip-gap: 0px;
  }
}
@starting-style {
  .md-chip {
    opacity: 0;
  }
}
@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}`
	decls := scanCSSDeclarations("styles/chips.css", css)
	if len(decls) != 4 {
		t.Fatalf("got %d declarations, want 4: %+v", len(decls), decls)
	}
	if decls[0].AtRule != "" || decls[0].Line != 3 || decls[0].Property != "--_chip-gap" {
		t.Errorf("unexpected first decl: %+v", decls[0])
	}
	if !strings.Contains(decls[1].Value, ";") {
		t.Errorf("data URL semicolon split incorrectly: %+v", decls[1])
	}
	if decls[2].AtRule != "@media (prefers-reduced-motion: reduce)" || decls[2].Line != 8 {
		t.Errorf("unexpected @media decl: %+v", decls[2])
	}
	if decls[3].AtRule != "@starting-style" || decls[3].Property != "opacity" {
		t.Errorf("unexpected @starting-style decl: %+v", decls[3])
	}
}

type fixtureToken struct {
	Name      string
	Subject   string
	ValueJSON string
	Notice    *LifecycleNotice
}

func writeFixturePublication(t *testing.T, dir, pubID, snapID string, tokens []fixtureToken) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dir, "tokens.sqlite")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if _, err := db.Exec(publish.SchemaSQL); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO publication VALUES (1, ?, '2026-12-06T00:00:00Z', ?)`, pubID, snapID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO snapshots VALUES (?, '2026-12-06T00:00:00Z', 'hash', 'complete', 'approved')`, snapID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO source_payloads VALUES ('p1', 'https://example.test/tokens.json', 'h1', 'TOKEN_TABLE', 'components', 'chips', 'components', '[]')`); err != nil {
		t.Fatal(err)
	}

	seenSubjects := make(map[string]bool)
	for i, tok := range tokens {
		subj := tok.Subject
		if subj == "" {
			subj = "chips"
		}
		if !seenSubjects[subj] {
			seenSubjects[subj] = true
			if _, err := db.Exec(`INSERT INTO subjects VALUES ('component', ?, ?, '[]')`, subj, subj); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := db.Exec(`INSERT INTO tokens VALUES ('component', ?, ?, ?, 'DIMENSION', '{}', '{}', 'ACTIVE')`,
			subj, tok.Name, tok.Name); err != nil {
			t.Fatal(err)
		}
		valJSON := tok.ValueJSON
		if valJSON == "" {
			valJSON = `{"length":{"value":8,"unit":"DIPS"}}`
		}
		if _, err := db.Exec(`INSERT INTO token_values VALUES ('component', ?, ?, '[]', '["default"]', 1, ?, '[]', '{}', '[]')`,
			subj, tok.Name, valJSON); err != nil {
			t.Fatal(err)
		}
		if tok.Notice != nil {
			if _, err := db.Exec(`INSERT INTO lifecycle_notices VALUES (?, 'component', ?, ?, ?, ?, 'p1', 'r1')`,
				tok.Name+":"+string(rune('a'+i)), subj, tok.Notice.State, tok.Name, tok.Notice.Message); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestRunAuditEndToEnd(t *testing.T) {
	root := t.TempDir()

	// Authored workspace structure expected by audit.Run.
	mustWrite := func(rel, content string) {
		t.Helper()
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	mustWrite("forge/material/overrides.json", `{
  "md.comp.chip.changed.masked": 99,
  "md.comp.chip.old.dep.override": 1
}`)
	mustWrite("forge/components/style-sources.json", `["styles/chips.css", "styles/extra.css"]`)
	mustWrite("forge/components/foundations/elevation.css", `.md-elevation { --_elevation-base: 0; }`)
	mustWrite("forge/components/styles/chips.css", `
.md-chip {
  --_chip-gap: 8px;
  --_chip-missing: var(--md-does-not-exist);
}
.md-chip:where([data-control="expressive"]):is(:disabled) {
  --_chip-gap: 2px;
}
.md-chip-direct {
  --md-comp-chips-gap: 10px;
}
@media (prefers-reduced-motion: reduce) {
  .md-chip-direct {
    --md-comp-chips-gap: 10px;
  }
}
@starting-style {
  .md-chip {
    --_chip-gap: 0px;
  }
}
.md-dup {
  color: red;
}
`)
	mustWrite("forge/components/styles/extra.css", `
.md-dup {
  color: blue;
}
`)
	mustWrite("forge/site/site.css", `.md-chip { --_chip-site-var: 4px; }`)
	mustWrite("catalog/web/assets/styles/app.css", `body { margin: 0; }`)
	mustWrite("catalog/web/assets/styles/illustrations.css", ``)
	mustWrite("catalog/web/assets/styles/token-table.css", ``)

	baseDir := filepath.Join(root, "base")
	currDir := filepath.Join(root, "curr")
	assetsDir := filepath.Join(currDir, "assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	writeFixturePublication(t, baseDir, "pub-base", "snap-base", []fixtureToken{
		{Name: "md.comp.chip.gap", Subject: "chips", ValueJSON: `{"length":{"value":8,"unit":"DIPS"}}`},
		{Name: "md.comp.chip.old.color", Subject: "chips", ValueJSON: `{"length":{"value":4,"unit":"DIPS"}}`, Notice: &LifecycleNotice{State: "deprecated", Message: "Use new color."}},
		{Name: "md.comp.chip.new.color", Subject: "chips", ValueJSON: `{"length":{"value":8,"unit":"DIPS"}}`},
		{Name: "md.comp.chip.excluded.dep", Subject: "chips", ValueJSON: `{"length":{"value":8,"unit":"DIPS"}}`, Notice: &LifecycleNotice{State: "deprecated", Message: "Excluded deprecated."}},
		{Name: "md.comp.chip.changed.mapped", Subject: "chips", ValueJSON: `{"length":{"value":12,"unit":"DIPS"}}`},
		{Name: "md.comp.chip.changed.masked", Subject: "chips", ValueJSON: `{"length":{"value":10,"unit":"DIPS"}}`},
		{Name: "md.comp.chip.changed.unmapped", Subject: "chips", ValueJSON: `{"length":{"value":2,"unit":"DIPS"}}`},
		{Name: "md.comp.chip.removed.breaking", Subject: "chips"},
		{Name: "md.comp.chip.removed.unused", Subject: "chips"},
		{Name: "md.comp.chip.will.deprecate", Subject: "chips"},
		{Name: "md.comp.chip.old.dep.override", Subject: "chips", Notice: &LifecycleNotice{State: "deprecated", Message: "Deprecated override."}},
	})

	writeFixturePublication(t, currDir, "pub-curr", "snap-curr", []fixtureToken{
		{Name: "md.comp.chip.gap", Subject: "chips", ValueJSON: `{"length":{"value":8,"unit":"DIPS"}}`},
		{Name: "md.comp.chip.old.color", Subject: "chips", ValueJSON: `{"length":{"value":4,"unit":"DIPS"}}`, Notice: &LifecycleNotice{State: "deprecated", Message: "Use new color."}},
		{Name: "md.comp.chip.new.color", Subject: "chips", ValueJSON: `{"length":{"value":8,"unit":"DIPS"}}`},
		{Name: "md.comp.chip.excluded.dep", Subject: "chips", ValueJSON: `{"length":{"value":8,"unit":"DIPS"}}`, Notice: &LifecycleNotice{State: "deprecated", Message: "Excluded deprecated."}},
		{Name: "md.comp.chip.changed.mapped", Subject: "chips", ValueJSON: `{"length":{"value":16,"unit":"DIPS"}}`},
		{Name: "md.comp.chip.changed.masked", Subject: "chips", ValueJSON: `{"length":{"value":20,"unit":"DIPS"}}`},
		{Name: "md.comp.chip.changed.unmapped", Subject: "chips", ValueJSON: `{"length":{"value":4,"unit":"DIPS"}}`},
		{Name: "md.comp.chip.will.deprecate", Subject: "chips", Notice: &LifecycleNotice{State: "deprecated", Message: "Now deprecated."}},
		{Name: "md.comp.chip.added.mapped", Subject: "chips", ValueJSON: `{"length":{"value":6,"unit":"DIPS"}}`},
		{Name: "md.comp.chip.added.excluded", Subject: "chips", ValueJSON: `{"length":{"value":6,"unit":"DIPS"}}`},
		{Name: "md.comp.chip.added.unmapped", Subject: "other", ValueJSON: `{"length":{"value":2,"unit":"DIPS"}}`},
		{Name: "md.comp.chip.old.dep.override", Subject: "chips", Notice: &LifecycleNotice{State: "deprecated", Message: "Deprecated override."}},
	})

	// Write coverage & generated CSS.
	compCoverage := map[string]any{
		"mapped": []map[string]any{
			{"token": "md.comp.chip.new.color", "selector": ".md-chip", "property": "--_chip-color", "values": map[string]string{"light-default": "8px"}},
			{"token": "md.comp.chip.old.color", "selector": ".md-chip", "property": "--_chip-color", "values": map[string]string{"light-default": "4px"}},
			{"token": "md.comp.chip.gap", "selector": ".md-chip:where([data-variant=\"plain\"])", "property": "--_chip-gap", "values": map[string]string{"light-default": "4px"}},
			{"token": "md.comp.chip.changed.mapped", "selector": ".md-chip", "property": "--_chip-pad", "values": map[string]string{"light-default": "16px"}},
			{"token": "md.comp.chip.removed.breaking", "selector": ".md-chip", "property": "--_chip-gone", "values": map[string]string{"light-default": "8px"}},
			{"token": "md.comp.chip.will.deprecate", "selector": ".md-chip", "property": "--_chip-warn", "values": map[string]string{"light-default": "8px"}},
			{"token": "md.comp.chip.added.mapped", "selector": ".md-chip", "property": "--_chip-new", "values": map[string]string{"light-default": "6px"}},
		},
		"excluded": []map[string]string{
			{"token": "md.comp.chip.excluded.dep", "reason": "Explicitly excluded."},
			{"token": "md.comp.chip.added.excluded", "reason": "Superseded."},
		},
	}
	btnCoverage := map[string]any{
		"mapped": []map[string]any{
			{"token": "md.comp.chip.site.token", "selector": ".md-chip", "property": "--_chip-site-var", "values": map[string]string{"light-default": "4px"}},
		},
		"excluded": []map[string]string{
			{"name": "md.comp.button.unused", "reason": "Legacy"},
		},
	}
	writeJSON := func(name string, v any) {
		b, _ := json.Marshal(v)
		if err := os.WriteFile(filepath.Join(assetsDir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeJSON("components-coverage.json", compCoverage)
	writeJSON("buttons-coverage.json", btnCoverage)

	// Make old.color appear AFTER new.color in components.css so deprecated wins.
	if err := os.WriteFile(filepath.Join(assetsDir, "components.css"), []byte(`
.md-chip { --_chip-color: var(--md-comp-chip-new-color); }
.md-chip { --_chip-color: var(--md-comp-chip-old-color); }
.md-chip:where([data-variant="plain"]) { --_chip-gap: var(--md-comp-chip-gap); }
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assetsDir, "buttons.css"), []byte(`.md-chip { --_chip-site-var: var(--md-comp-chip-site-token); }`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assetsDir, "theme.css"), []byte(`:root {
  --md-comp-chip-new-color: 8px;
  --md-comp-chip-old-color: 4px;
  --md-comp-chip-gap: 4px;
  --md-comp-chip-changed-mapped: 16px;
  --md-comp-chip-removed-breaking: 8px;
  --md-comp-chip-will-deprecate: 8px;
  --md-comp-chip-added-mapped: 6px;
  --md-comp-chip-site-token: 4px;
}`), 0o644); err != nil {
		t.Fatal(err)
	}

	report, err := Run(Options{
		Root:      root,
		Published: currDir,
		Assets:    assetsDir,
		Against:   baseDir,
	})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if report.Summary.DeprecatedApplied != 2 {
		t.Errorf("DeprecatedApplied = %d, want 2: %+v", report.Summary.DeprecatedApplied, report.DeprecatedApplied)
	}
	if report.Summary.DeprecatedExcluded != 1 {
		t.Errorf("DeprecatedExcluded = %d, want 1", report.Summary.DeprecatedExcluded)
	}
	if report.Summary.DeprecatedOverrides != 1 || report.DeprecatedOverrides[0].Token != "md.comp.chip.old.dep.override" {
		t.Errorf("DeprecatedOverrides = %+v", report.DeprecatedOverrides)
	}

	if report.Summary.Collisions != 1 {
		t.Fatalf("Collisions = %d, want 1: %+v", report.Summary.Collisions, report.Collisions)
	}
	col := report.Collisions[0]
	if col.Kind != "deprecated-vs-active" || !col.DeprecatedWins || !col.ValueDiffers || col.Winner != "md.comp.chip.old.color" {
		t.Errorf("unexpected collision: %+v", col)
	}

	if report.Summary.SafeBaseDefaults != 1 {
		t.Errorf("SafeBaseDefaults = %d, want 1 (.md-chip { --_chip-gap: 8px })", report.Summary.SafeBaseDefaults)
	}
	if report.Summary.AuthoredOverrides != 2 {
		t.Errorf("AuthoredOverrides = %d, want 2 (higher-specificity + later-stylesheet): %+v", report.Summary.AuthoredOverrides, report.AuthoredOverrides)
	}
	if report.Summary.DirectTokenWrites != 2 {
		t.Errorf("DirectTokenWrites = %d, want 2: %+v", report.Summary.DirectTokenWrites, report.DirectTokenWrites)
	}
	if report.Summary.AuthoredConflicts != 1 || !report.AuthoredConflicts[0].ValuesDiffer || report.AuthoredConflicts[0].Selector != ".md-dup" {
		t.Errorf("AuthoredConflicts = %+v", report.AuthoredConflicts)
	}
	if report.Summary.UnresolvedCSS != 1 || !slices.Equal(report.UnresolvedCSS[0].UnknownVariables, []string{"--md-does-not-exist"}) {
		t.Errorf("UnresolvedCSS = %+v", report.UnresolvedCSS)
	}

	if report.Impact == nil {
		t.Fatal("Impact is nil")
	}
	if len(report.Impact.Added.Mapped) != 1 || len(report.Impact.Added.Excluded) != 1 || len(report.Impact.Added.Unmapped) != 1 {
		t.Errorf("Added = %+v", report.Impact.Added)
	}
	if len(report.Impact.Removed.BreakingMapped) != 1 || len(report.Impact.Removed.Other) != 1 {
		t.Errorf("Removed = %+v", report.Impact.Removed)
	}
	if len(report.Impact.Changed.Mapped) != 1 || len(report.Impact.Changed.OverrideMasked) != 1 || len(report.Impact.Changed.Unmapped) != 1 {
		t.Errorf("Changed = %+v", report.Impact.Changed)
	}
	if len(report.Impact.NewlyDeprecated.Mapped) != 1 || len(report.Impact.NewlyDeprecated.Unmapped) != 0 {
		t.Errorf("NewlyDeprecated = %+v", report.Impact.NewlyDeprecated)
	}

	// Component filtering & FormatText smoke test.
	filtered, err := Run(Options{
		Root:      root,
		Published: currDir,
		Assets:    assetsDir,
		Against:   baseDir,
		Component: "other",
		Sections:  []string{"impact"},
	})
	if err != nil {
		t.Fatalf("filtered Run() error = %v", err)
	}
	if filtered.Summary.ImpactAddedUnmapped != 1 || filtered.Summary.Collisions != 0 {
		t.Errorf("unexpected filtered summary: %+v", filtered.Summary)
	}
	text := FormatText(report, false, nil)
	for _, wantSubstr := range []string{"deprecated-wins", "value-differs", "higher-specificity", "later-stylesheet", "breaking-removed", "changed-override-masked"} {
		if !strings.Contains(text, wantSubstr) {
			t.Errorf("FormatText missing %q:\n%s", wantSubstr, text)
		}
	}

	if _, err := Run(Options{Root: root, Published: currDir, Assets: assetsDir, Sections: []string{"bogus"}}); err == nil {
		t.Error("expected error for unknown section")
	}
}

func TestAnalyzeUpdateImpact(t *testing.T) {
	root := t.TempDir()
	baseDir := filepath.Join(root, "base")
	currDir := filepath.Join(root, "curr")
	assetsDir := filepath.Join(root, "site-assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	writeFixturePublication(t, baseDir, "pub-base", "snap-base", []fixtureToken{
		{Name: "md.comp.chip.changed.mapped", Subject: "chips", ValueJSON: `{"length":{"value":12,"unit":"DIPS"}}`},
		{Name: "md.comp.chip.changed.masked", Subject: "chips", ValueJSON: `{"length":{"value":10,"unit":"DIPS"}}`},
		{Name: "md.comp.chip.removed.breaking", Subject: "chips"},
		{Name: "md.comp.chip.will.deprecate", Subject: "chips"},
	})
	writeFixturePublication(t, currDir, "pub-curr", "snap-curr", []fixtureToken{
		{Name: "md.comp.chip.changed.mapped", Subject: "chips", ValueJSON: `{"length":{"value":16,"unit":"DIPS"}}`},
		{Name: "md.comp.chip.changed.masked", Subject: "chips", ValueJSON: `{"length":{"value":20,"unit":"DIPS"}}`},
		{Name: "md.comp.chip.will.deprecate", Subject: "chips", Notice: &LifecycleNotice{State: "deprecated", Message: "Now deprecated."}},
		{Name: "md.comp.chip.added.mapped", Subject: "chips"},
		{Name: "md.comp.chip.added.excluded", Subject: "chips"},
		{Name: "md.comp.chips.added.unmapped", Subject: "chips"},
	})

	// Test graceful nil when site-assets/components-coverage.json does not exist.
	missing, err := AnalyzeUpdateImpact(currDir, baseDir, filepath.Join(root, "missing-assets"))
	if err != nil || missing != nil {
		t.Fatalf("expected (nil, nil) when coverage missing, got (%+v, %v)", missing, err)
	}

	writeJSON := func(name string, v any) {
		b, _ := json.Marshal(v)
		if err := os.WriteFile(filepath.Join(assetsDir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeJSON("buttons-coverage.json", map[string]any{"mapped": []any{}, "excluded": []any{}})
	writeJSON("components-coverage.json", map[string]any{
		"mapped": []map[string]any{
			{"token": "md.comp.chip.changed.mapped", "selector": ".md-chip", "property": "--_chip-pad", "values": map[string]string{"light-default": "16px"}},
			{"token": "md.comp.chip.removed.breaking", "selector": ".md-chip", "property": "--_chip-gone", "values": map[string]string{"light-default": "8px"}},
			{"token": "md.comp.chip.will.deprecate", "selector": ".md-chip", "property": "--_chip-warn", "values": map[string]string{"light-default": "8px"}},
			{"token": "md.comp.chip.added.mapped", "selector": ".md-chip", "property": "--_chip-new", "values": map[string]string{"light-default": "6px"}},
		},
		"excluded": []map[string]string{
			{"token": "md.comp.chip.added.excluded", "reason": "Superseded."},
		},
	})
	// site-assets/overrides.json uses array format [{token, value}].
	writeJSON("overrides.json", []map[string]any{
		{"token": "md.comp.chip.changed.masked", "value": 99},
	})

	summary, err := AnalyzeUpdateImpact(currDir, baseDir, assetsDir)
	if err != nil {
		t.Fatalf("AnalyzeUpdateImpact() error = %v", err)
	}
	if summary == nil {
		t.Fatal("AnalyzeUpdateImpact() returned nil summary")
	}
	if summary.AddedTotal != 3 || summary.AddedMapped != 1 || summary.AddedExcluded != 1 || summary.AddedUnmapped != 1 {
		t.Errorf("unexpected added counts: %+v", summary)
	}
	if len(summary.UnmappedPrefixes) != 1 || summary.UnmappedPrefixes[0] != (PrefixCount{Prefix: "md.comp.chips", Count: 1}) {
		t.Errorf("UnmappedPrefixes = %+v", summary.UnmappedPrefixes)
	}
	if summary.RemovedBreaking != 1 || !slices.Equal(summary.BreakingRemovedTokens, []string{"md.comp.chip.removed.breaking"}) {
		t.Errorf("unexpected removed fields: %+v", summary)
	}
	if summary.ChangedMapped != 1 || summary.ChangedMasked != 1 {
		t.Errorf("unexpected changed counts: %+v", summary)
	}
	if summary.NewlyDeprecatedMapped != 1 {
		t.Errorf("NewlyDeprecatedMapped = %d, want 1", summary.NewlyDeprecatedMapped)
	}
}
