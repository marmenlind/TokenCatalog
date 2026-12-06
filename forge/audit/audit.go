// Package audit inspects active Forge token bindings, deprecations, CSS overrides, and update impact.
package audit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/marmenlind/TokenCatalog/forge/cssusage"
)

// Options configures a read-only Forge audit run.
type Options struct {
	Root      string
	Published string
	Assets    string
	Against   string
	Component string
	Sections  []string
}

type BindingSlot struct {
	Selector string `json:"selector"`
	Property string `json:"property"`
	Source   string `json:"source"`
}

type DeprecatedBinding struct {
	Token                string            `json:"token"`
	Subject              string            `json:"subject,omitempty"`
	State                string            `json:"state"`
	Notices              []LifecycleNotice `json:"notices,omitempty"`
	Slots                []BindingSlot     `json:"slots"`
	SharesSlotWithActive bool              `json:"sharesSlotWithActive"`
}

type DeprecatedOverride struct {
	Token   string            `json:"token"`
	Value   json.RawMessage   `json:"value"`
	Notices []LifecycleNotice `json:"notices,omitempty"`
}

type CollisionEntry struct {
	Token      string `json:"token"`
	Deprecated bool   `json:"deprecated"`
	Value      string `json:"value,omitempty"`
	Source     string `json:"source"`
}

type BindingCollision struct {
	Selector       string           `json:"selector"`
	Property       string           `json:"property"`
	Kind           string           `json:"kind"`
	Winner         string           `json:"winner"`
	DeprecatedWins bool             `json:"deprecatedWins"`
	ValueDiffers   bool             `json:"valueDiffers"`
	Entries        []CollisionEntry `json:"entries"`
}

type AuthoredOverride struct {
	File            string   `json:"file"`
	Line            int      `json:"line"`
	AtRule          string   `json:"atRule,omitempty"`
	Selector        string   `json:"selector"`
	Specificity     string   `json:"specificity"`
	MinGenerated    string   `json:"minGeneratedSpecificity"`
	Property        string   `json:"property"`
	Value           string   `json:"value"`
	ValueKind       string   `json:"valueKind"`
	Reason          string   `json:"reason"`
	GeneratedTokens []string `json:"generatedTokens,omitempty"`
}

type DirectTokenWrite struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	AtRule   string `json:"atRule,omitempty"`
	Selector string `json:"selector"`
	Property string `json:"property"`
	Value    string `json:"value"`
}

type AuthoredConflictEntry struct {
	File  string `json:"file"`
	Line  int    `json:"line"`
	Value string `json:"value"`
}

type AuthoredConflict struct {
	AtRule       string                  `json:"atRule,omitempty"`
	Selector     string                  `json:"selector"`
	Property     string                  `json:"property"`
	ValuesDiffer bool                    `json:"valuesDiffer"`
	Entries      []AuthoredConflictEntry `json:"entries"`
}

type UnresolvedDeclaration struct {
	File             string   `json:"file"`
	Line             int      `json:"line"`
	Selector         string   `json:"selector"`
	Property         string   `json:"property"`
	Value            string   `json:"value"`
	UnknownVariables []string `json:"unknownVariables"`
}

type ImpactToken struct {
	Token         string            `json:"token"`
	Subject       string            `json:"subject,omitempty"`
	State         string            `json:"state,omitempty"`
	Value         string            `json:"value,omitempty"`
	Before        string            `json:"before,omitempty"`
	After         string            `json:"after,omitempty"`
	Reason        string            `json:"reason,omitempty"`
	OverrideValue string            `json:"overrideValue,omitempty"`
	Slots         []BindingSlot     `json:"slots,omitempty"`
	Notices       []LifecycleNotice `json:"notices,omitempty"`
}

type AddedImpact struct {
	Mapped   []ImpactToken `json:"mapped,omitempty"`
	Excluded []ImpactToken `json:"excluded,omitempty"`
	Unmapped []ImpactToken `json:"unmapped,omitempty"`
}

type RemovedImpact struct {
	BreakingMapped []ImpactToken `json:"breakingMapped,omitempty"`
	Other          []ImpactToken `json:"other,omitempty"`
}

type ChangedImpact struct {
	Mapped         []ImpactToken `json:"mapped,omitempty"`
	OverrideMasked []ImpactToken `json:"overrideMasked,omitempty"`
	Unmapped       []ImpactToken `json:"unmapped,omitempty"`
}

type DeprecatedImpact struct {
	Mapped   []ImpactToken `json:"mapped,omitempty"`
	Unmapped []ImpactToken `json:"unmapped,omitempty"`
}

type UpdateImpact struct {
	Added           AddedImpact      `json:"added"`
	Removed         RemovedImpact    `json:"removed"`
	Changed         ChangedImpact    `json:"changed"`
	NewlyDeprecated DeprecatedImpact `json:"newlyDeprecated"`
}

type Summary struct {
	MappedBindings              int `json:"mappedBindings"`
	MappedTokens                int `json:"mappedTokens"`
	DeprecatedApplied           int `json:"deprecatedApplied"`
	DeprecatedExcluded          int `json:"deprecatedExcluded"`
	DeprecatedOverrides         int `json:"deprecatedOverrides"`
	Collisions                  int `json:"collisions"`
	CollisionsDeprecatedVsActive int `json:"collisionsDeprecatedVsActive"`
	CollisionsDeprecatedWins    int `json:"collisionsDeprecatedWins"`
	CollisionsValueDiffers      int `json:"collisionsValueDiffers"`
	AuthoredOverrides           int `json:"authoredOverrides"`
	SafeBaseDefaults            int `json:"safeBaseDefaults"`
	DirectTokenWrites           int `json:"directTokenWrites"`
	AuthoredConflicts           int `json:"authoredConflicts"`
	UnresolvedCSS               int `json:"unresolvedCSS"`
	ImpactAdded                 int `json:"impactAdded,omitempty"`
	ImpactAddedMapped           int `json:"impactAddedMapped,omitempty"`
	ImpactAddedExcluded         int `json:"impactAddedExcluded,omitempty"`
	ImpactAddedUnmapped         int `json:"impactAddedUnmapped,omitempty"`
	ImpactRemoved               int `json:"impactRemoved,omitempty"`
	ImpactRemovedBreaking       int `json:"impactRemovedBreaking,omitempty"`
	ImpactChanged               int `json:"impactChanged,omitempty"`
	ImpactChangedMapped         int `json:"impactChangedMapped,omitempty"`
	ImpactChangedMasked         int `json:"impactChangedMasked,omitempty"`
	ImpactNewlyDeprecated       int `json:"impactNewlyDeprecated,omitempty"`
	ImpactNewlyDeprecatedMapped int `json:"impactNewlyDeprecatedMapped,omitempty"`
}

type Report struct {
	Publication         string                  `json:"publication"`
	SnapshotID          string                  `json:"snapshotId"`
	AgainstPublication  string                  `json:"againstPublication,omitempty"`
	AgainstSnapshotID   string                  `json:"againstSnapshotId,omitempty"`
	ComponentFilter     string                  `json:"componentFilter,omitempty"`
	Summary             Summary                 `json:"summary"`
	DeprecatedApplied   []DeprecatedBinding     `json:"deprecatedApplied"`
	DeprecatedOverrides []DeprecatedOverride    `json:"deprecatedOverrides"`
	Collisions          []BindingCollision      `json:"collisions"`
	AuthoredOverrides   []AuthoredOverride      `json:"authoredOverrides"`
	DirectTokenWrites   []DirectTokenWrite      `json:"directTokenWrites"`
	AuthoredConflicts   []AuthoredConflict      `json:"authoredConflicts"`
	UnresolvedCSS       []UnresolvedDeclaration `json:"unresolvedCSS"`
	Impact              *UpdateImpact           `json:"impact,omitempty"`
}

var ValidSections = []string{"deprecated", "collisions", "authored", "unresolved", "impact"}

// ValidateSections checks requested section names and returns normalized lowercase names.
func ValidateSections(sections []string) ([]string, error) {
	if len(sections) == 0 {
		return nil, nil
	}
	var out []string
	seen := make(map[string]bool)
	for _, raw := range sections {
		for _, part := range strings.Split(raw, ",") {
			name := strings.ToLower(strings.TrimSpace(part))
			if name == "" {
				continue
			}
			if !slices.Contains(ValidSections, name) {
				return nil, fmt.Errorf("unknown audit section %q (expected one of: %s)", name, strings.Join(ValidSections, ", "))
			}
			if !seen[name] {
				seen[name] = true
				out = append(out, name)
			}
		}
	}
	return out, nil
}

type mappedBinding struct {
	Token    string
	Selector string
	Property string
	Source   string
	Value    string
	Offset   int
}

type coverageFile struct {
	Mapped []struct {
		Token    string            `json:"token"`
		Selector string            `json:"selector"`
		Property string            `json:"property"`
		Values   map[string]string `json:"values"`
	} `json:"mapped"`
	Excluded []struct {
		Token  string `json:"token"`
		Name   string `json:"name"`
		Reason string `json:"reason"`
	} `json:"excluded"`
}

type authoredSourceFile struct {
	Path           string
	Content        string
	AfterGenerated bool
}

// Run performs a read-only audit of Forge bindings, CSS, overrides, and optional upstream diff.
func Run(opts Options) (Report, error) {
	if _, err := ValidateSections(opts.Sections); err != nil {
		return Report{}, err
	}
	root := opts.Root
	if root == "" {
		root = "."
	}
	published := opts.Published
	if published == "" {
		published = filepath.Join(root, "published")
	} else if !filepath.IsAbs(published) && root != "." {
		published = filepath.Join(root, published)
	}
	assets := opts.Assets
	if assets == "" {
		assets = filepath.Join(published, "assets")
	} else if !filepath.IsAbs(assets) && root != "." {
		assets = filepath.Join(root, assets)
	}

	pub, err := loadPublicationData(filepath.Join(published, "tokens.sqlite"))
	if err != nil {
		return Report{}, err
	}

	buttonsCSS, componentsCSS, themeCSS, err := loadGeneratedCSS(assets)
	if err != nil {
		return Report{}, err
	}

	mappedBindings, excludedByToken, err := loadCoverage(assets, buttonsCSS, componentsCSS)
	if err != nil {
		return Report{}, err
	}

	overrides, err := loadOverrides(root)
	if err != nil {
		return Report{}, err
	}

	authoredList, authoredMap, err := loadAuthoredCSS(root)
	if err != nil {
		return Report{}, err
	}

	mappedByToken := make(map[string][]mappedBinding)
	mappedBySlot := make(map[string][]mappedBinding)
	minGenSpecByProp := make(map[string]Specificity)
	hasGenProp := make(map[string]bool)
	genTokensByProp := make(map[string][]string)
	genTokenSeenByProp := make(map[string]map[string]bool)

	for _, b := range mappedBindings {
		mappedByToken[b.Token] = append(mappedByToken[b.Token], b)
		slotKey := b.Selector + "\x00" + b.Property
		mappedBySlot[slotKey] = append(mappedBySlot[slotKey], b)

		spec := SelectorSpecificity(b.Selector)
		if !hasGenProp[b.Property] || spec.Compare(minGenSpecByProp[b.Property]) < 0 {
			minGenSpecByProp[b.Property] = spec
			hasGenProp[b.Property] = true
		}
		if genTokenSeenByProp[b.Property] == nil {
			genTokenSeenByProp[b.Property] = make(map[string]bool)
		}
		if !genTokenSeenByProp[b.Property][b.Token] {
			genTokenSeenByProp[b.Property][b.Token] = true
			genTokensByProp[b.Property] = append(genTokensByProp[b.Property], b.Token)
		}
	}
	for prop := range genTokensByProp {
		slices.Sort(genTokensByProp[prop])
	}

	filter := strings.ToLower(strings.TrimSpace(opts.Component))
	matchFilter := func(fields ...string) bool {
		if filter == "" {
			return true
		}
		for _, f := range fields {
			if strings.Contains(strings.ToLower(f), filter) {
				return true
			}
		}
		return false
	}

	// 1. Applied deprecated tokens and deprecated overrides.
	var deprecatedApplied []DeprecatedBinding
	var mappedTokenNames []string
	for tok := range mappedByToken {
		mappedTokenNames = append(mappedTokenNames, tok)
	}
	slices.Sort(mappedTokenNames)

	filteredMappedBindings := 0
	filteredMappedTokens := 0
	for _, tok := range mappedTokenNames {
		bindings := mappedByToken[tok]
		subject := pub.Tokens[tok].Subject
		tokMatches := matchFilter(tok, subject)
		if !tokMatches {
			for _, b := range bindings {
				if matchFilter(b.Selector, b.Property) {
					tokMatches = true
					break
				}
			}
		}
		if tokMatches {
			filteredMappedTokens++
			filteredMappedBindings += len(bindings)
		}
		if !pub.DeprecatedSet[tok] || !tokMatches {
			continue
		}
		var slots []BindingSlot
		sharesActive := false
		for _, b := range bindings {
			slots = append(slots, BindingSlot{Selector: b.Selector, Property: b.Property, Source: b.Source})
			for _, sibling := range mappedBySlot[b.Selector+"\x00"+b.Property] {
				if !pub.DeprecatedSet[sibling.Token] {
					sharesActive = true
				}
			}
		}
		notices := pub.Notices[tok]
		state := "deprecated"
		if len(notices) > 0 && notices[0].State != "" {
			state = notices[0].State
		} else if rec, ok := pub.Tokens[tok]; ok && rec.Lifecycle != "" && !strings.EqualFold(rec.Lifecycle, "active") {
			state = strings.ToLower(rec.Lifecycle)
		}
		deprecatedApplied = append(deprecatedApplied, DeprecatedBinding{
			Token:                tok,
			Subject:              subject,
			State:                state,
			Notices:              notices,
			Slots:                slots,
			SharesSlotWithActive: sharesActive,
		})
	}

	excludedDeprecated := 0
	for tok := range excludedByToken {
		if pub.DeprecatedSet[tok] && matchFilter(tok, pub.Tokens[tok].Subject) {
			excludedDeprecated++
		}
	}

	var overrideKeys []string
	for tok := range overrides {
		overrideKeys = append(overrideKeys, tok)
	}
	slices.Sort(overrideKeys)
	var deprecatedOverrides []DeprecatedOverride
	for _, tok := range overrideKeys {
		if pub.DeprecatedSet[tok] && matchFilter(tok, pub.Tokens[tok].Subject) {
			deprecatedOverrides = append(deprecatedOverrides, DeprecatedOverride{
				Token:   tok,
				Value:   overrides[tok],
				Notices: pub.Notices[tok],
			})
		}
	}

	// 2. Collisions among generated bindings sharing (Selector, Property).
	var slotKeys []string
	for key, group := range mappedBySlot {
		if len(group) >= 2 {
			slotKeys = append(slotKeys, key)
		}
	}
	slices.Sort(slotKeys)

	var collisions []BindingCollision
	for _, key := range slotKeys {
		group := append([]mappedBinding(nil), mappedBySlot[key]...)
		slices.SortStableFunc(group, func(a, b mappedBinding) int {
			if a.Offset < b.Offset {
				return -1
			}
			if a.Offset > b.Offset {
				return 1
			}
			return 0
		})
		seenTok := make(map[string]bool)
		var unique []mappedBinding
		for _, item := range group {
			if !seenTok[item.Token] {
				seenTok[item.Token] = true
				unique = append(unique, item)
			}
		}
		if len(unique) < 2 {
			continue
		}
		sel := unique[0].Selector
		prop := unique[0].Property
		slotMatch := matchFilter(sel, prop)
		var entries []CollisionEntry
		hasDep, hasAct := false, false
		distinctVals := make(map[string]bool)
		for _, item := range unique {
			dep := pub.DeprecatedSet[item.Token]
			if dep {
				hasDep = true
			} else {
				hasAct = true
			}
			if item.Value != "" {
				distinctVals[item.Value] = true
			}
			if matchFilter(item.Token, pub.Tokens[item.Token].Subject) {
				slotMatch = true
			}
			entries = append(entries, CollisionEntry{
				Token:      item.Token,
				Deprecated: dep,
				Value:      item.Value,
				Source:     item.Source,
			})
		}
		if !slotMatch {
			continue
		}
		kind := "active-vs-active"
		if hasDep && hasAct {
			kind = "deprecated-vs-active"
		} else if hasDep {
			kind = "deprecated-vs-deprecated"
		}
		winner := entries[len(entries)-1]
		collisions = append(collisions, BindingCollision{
			Selector:       sel,
			Property:       prop,
			Kind:           kind,
			Winner:         winner.Token,
			DeprecatedWins: winner.Deprecated,
			ValueDiffers:   len(distinctVals) > 1,
			Entries:        entries,
		})
	}

	// 3. Hand-authored CSS audit: overrides of generated --_*, direct --md-* writes, authored-vs-authored duplicates.
	var authoredOverrides []AuthoredOverride
	var directTokenWrites []DirectTokenWrite
	safeBaseDefaults := 0

	type conflictKey struct {
		atRule   string
		selector string
		property string
	}
	conflictBuckets := make(map[conflictKey][]AuthoredConflictEntry)

	for _, src := range authoredList {
		decls := scanCSSDeclarations(src.Path, src.Content)
		for _, d := range decls {
			matches := matchFilter(d.File, d.Selector, d.Property, d.Value)

			if d.AtRule != "@starting-style" && hasGenProp[d.Property] {
				authoredSpec := SelectorSpecificity(d.Selector)
				minGenSpec := minGenSpecByProp[d.Property]
				cmp := authoredSpec.Compare(minGenSpec)
				isOverride := (src.AfterGenerated && cmp >= 0) || (!src.AfterGenerated && cmp > 0)
				genTokens := genTokensByProp[d.Property]
				if !matches {
					for _, gt := range genTokens {
						if matchFilter(gt, pub.Tokens[gt].Subject) {
							matches = true
							break
						}
					}
				}
				if matches {
					if isOverride {
						reason := "higher-specificity"
						if src.AfterGenerated && cmp == 0 {
							reason = "later-stylesheet"
						}
						authoredOverrides = append(authoredOverrides, AuthoredOverride{
							File:            d.File,
							Line:            d.Line,
							AtRule:          d.AtRule,
							Selector:        d.Selector,
							Specificity:     authoredSpec.String(),
							MinGenerated:    minGenSpec.String(),
							Property:        d.Property,
							Value:           d.Value,
							ValueKind:       classifyCSSValue(d.Value),
							Reason:          reason,
							GeneratedTokens: genTokens,
						})
					} else {
						safeBaseDefaults++
					}
				}
			}

			if strings.HasPrefix(d.Property, "--md-") && matches {
				directTokenWrites = append(directTokenWrites, DirectTokenWrite{
					File:     d.File,
					Line:     d.Line,
					AtRule:   d.AtRule,
					Selector: d.Selector,
					Property: d.Property,
					Value:    d.Value,
				})
			}

			key := conflictKey{
				atRule:   d.AtRule,
				selector: normalizeSpaces(d.Selector),
				property: d.Property,
			}
			conflictBuckets[key] = append(conflictBuckets[key], AuthoredConflictEntry{
				File:  d.File,
				Line:  d.Line,
				Value: d.Value,
			})
		}
	}

	var conflictKeys []conflictKey
	for key, entries := range conflictBuckets {
		if len(entries) < 2 {
			continue
		}
		distinctFiles := make(map[string]bool)
		distinctVals := make(map[string]bool)
		for _, e := range entries {
			distinctFiles[e.File] = true
			distinctVals[normalizeSpaces(e.Value)] = true
		}
		if len(distinctVals) > 1 || len(distinctFiles) > 1 {
			conflictKeys = append(conflictKeys, key)
		}
	}
	slices.SortFunc(conflictKeys, func(a, b conflictKey) int {
		if a.selector != b.selector {
			return strings.Compare(a.selector, b.selector)
		}
		if a.property != b.property {
			return strings.Compare(a.property, b.property)
		}
		return strings.Compare(a.atRule, b.atRule)
	})

	var authoredConflicts []AuthoredConflict
	for _, key := range conflictKeys {
		entries := conflictBuckets[key]
		distinctVals := make(map[string]bool)
		matched := matchFilter(key.selector, key.property)
		for _, e := range entries {
			distinctVals[normalizeSpaces(e.Value)] = true
			if matchFilter(e.File, e.Value) {
				matched = true
			}
		}
		if !matched {
			for _, gt := range genTokensByProp[key.property] {
				if matchFilter(gt) {
					matched = true
					break
				}
			}
		}
		if !matched {
			continue
		}
		authoredConflicts = append(authoredConflicts, AuthoredConflict{
			AtRule:       key.atRule,
			Selector:     key.selector,
			Property:     key.property,
			ValuesDiffer: len(distinctVals) > 1,
			Entries:      entries,
		})
	}

	// 4. Unresolved declarations from cssusage.Inspect (with generated buttons+components as bindingsCSS).
	usageReport := cssusage.Inspect(authoredMap, buttonsCSS+"\n"+componentsCSS, themeCSS)
	var unresolvedCSS []UnresolvedDeclaration
	for _, decl := range usageReport.Declarations {
		if decl.Kind != "Unresolved" {
			continue
		}
		if !matchFilter(decl.File, decl.Selector, decl.Property, decl.Value, strings.Join(decl.UnknownVariables, " ")) {
			continue
		}
		unresolvedCSS = append(unresolvedCSS, UnresolvedDeclaration{
			File:             filepath.ToSlash(decl.File),
			Line:             decl.Line,
			Selector:         decl.Selector,
			Property:         decl.Property,
			Value:            decl.Value,
			UnknownVariables: decl.UnknownVariables,
		})
	}

	report := Report{
		Publication:         pub.PublicationID,
		SnapshotID:          pub.SnapshotID,
		ComponentFilter:     opts.Component,
		DeprecatedApplied:   deprecatedApplied,
		DeprecatedOverrides: deprecatedOverrides,
		Collisions:          collisions,
		AuthoredOverrides:   authoredOverrides,
		DirectTokenWrites:   directTokenWrites,
		AuthoredConflicts:   authoredConflicts,
		UnresolvedCSS:       unresolvedCSS,
	}

	// 5. Optional upstream diff against baseline publication.
	if opts.Against != "" {
		againstDir := opts.Against
		if !filepath.IsAbs(againstDir) && root != "." {
			againstDir = filepath.Join(root, againstDir)
		}
		basePub, err := loadPublicationData(filepath.Join(againstDir, "tokens.sqlite"))
		if err != nil {
			return Report{}, fmt.Errorf("load --against publication: %w", err)
		}
		report.AgainstPublication = basePub.PublicationID
		report.AgainstSnapshotID = basePub.SnapshotID
		report.Impact = computeImpact(basePub, pub, mappedByToken, excludedByToken, overrides, matchFilter)
	}

	report.Summary = computeSummary(report, filteredMappedBindings, filteredMappedTokens, excludedDeprecated, safeBaseDefaults)
	return report, nil
}

func computeSummary(r Report, mappedBindings, mappedTokens, excludedDeprecated, safeBaseDefaults int) Summary {
	s := Summary{
		MappedBindings:      mappedBindings,
		MappedTokens:        mappedTokens,
		DeprecatedApplied:   len(r.DeprecatedApplied),
		DeprecatedExcluded:  excludedDeprecated,
		DeprecatedOverrides: len(r.DeprecatedOverrides),
		Collisions:          len(r.Collisions),
		AuthoredOverrides:   len(r.AuthoredOverrides),
		SafeBaseDefaults:    safeBaseDefaults,
		DirectTokenWrites:   len(r.DirectTokenWrites),
		AuthoredConflicts:   len(r.AuthoredConflicts),
		UnresolvedCSS:       len(r.UnresolvedCSS),
	}
	for _, c := range r.Collisions {
		if c.Kind == "deprecated-vs-active" {
			s.CollisionsDeprecatedVsActive++
		}
		if c.DeprecatedWins {
			s.CollisionsDeprecatedWins++
		}
		if c.ValueDiffers {
			s.CollisionsValueDiffers++
		}
	}
	if r.Impact != nil {
		s.ImpactAddedMapped = len(r.Impact.Added.Mapped)
		s.ImpactAddedExcluded = len(r.Impact.Added.Excluded)
		s.ImpactAddedUnmapped = len(r.Impact.Added.Unmapped)
		s.ImpactAdded = s.ImpactAddedMapped + s.ImpactAddedExcluded + s.ImpactAddedUnmapped
		s.ImpactRemovedBreaking = len(r.Impact.Removed.BreakingMapped)
		s.ImpactRemoved = s.ImpactRemovedBreaking + len(r.Impact.Removed.Other)
		s.ImpactChangedMapped = len(r.Impact.Changed.Mapped)
		s.ImpactChangedMasked = len(r.Impact.Changed.OverrideMasked)
		s.ImpactChanged = s.ImpactChangedMapped + s.ImpactChangedMasked + len(r.Impact.Changed.Unmapped)
		s.ImpactNewlyDeprecatedMapped = len(r.Impact.NewlyDeprecated.Mapped)
		s.ImpactNewlyDeprecated = s.ImpactNewlyDeprecatedMapped + len(r.Impact.NewlyDeprecated.Unmapped)
	}
	return s
}

func computeImpact(
	basePub, currPub publicationData,
	mappedByToken map[string][]mappedBinding,
	excludedByToken map[string]string,
	overrides map[string]json.RawMessage,
	matchFilter func(...string) bool,
) *UpdateImpact {
	impact := &UpdateImpact{}

	slotsFor := func(tok string) []BindingSlot {
		var out []BindingSlot
		for _, b := range mappedByToken[tok] {
			out = append(out, BindingSlot{Selector: b.Selector, Property: b.Property, Source: b.Source})
		}
		return out
	}

	tokenMatch := func(tok, subject string) bool {
		if matchFilter(tok, subject) {
			return true
		}
		for _, b := range mappedByToken[tok] {
			if matchFilter(b.Selector, b.Property) {
				return true
			}
		}
		return false
	}

	// Added & Changed & NewlyDeprecated (in currPub).
	for _, tok := range currPub.TokensOrdered {
		rec := currPub.Tokens[tok]
		if !tokenMatch(tok, rec.Subject) {
			continue
		}
		currVal := currPub.DefaultValues[tok]
		if _, inBase := basePub.Tokens[tok]; !inBase {
			item := ImpactToken{
				Token:   tok,
				Subject: rec.Subject,
				Value:   currVal.Summary,
			}
			if reason, excluded := excludedByToken[tok]; excluded {
				item.Reason = reason
				impact.Added.Excluded = append(impact.Added.Excluded, item)
			} else if len(mappedByToken[tok]) > 0 {
				item.Slots = slotsFor(tok)
				impact.Added.Mapped = append(impact.Added.Mapped, item)
			} else {
				impact.Added.Unmapped = append(impact.Added.Unmapped, item)
			}
		} else {
			baseVal := basePub.DefaultValues[tok]
			if baseVal.ValueJSON != currVal.ValueJSON || baseVal.ReferencesJSON != currVal.ReferencesJSON {
				item := ImpactToken{
					Token:   tok,
					Subject: rec.Subject,
					Before:  baseVal.Summary,
					After:   currVal.Summary,
				}
				if rawOverride, pinned := overrides[tok]; pinned {
					item.OverrideValue = strings.TrimSpace(string(rawOverride))
					impact.Changed.OverrideMasked = append(impact.Changed.OverrideMasked, item)
				} else if len(mappedByToken[tok]) > 0 {
					item.Slots = slotsFor(tok)
					impact.Changed.Mapped = append(impact.Changed.Mapped, item)
				} else {
					impact.Changed.Unmapped = append(impact.Changed.Unmapped, item)
				}
			}
		}

		if currPub.DeprecatedSet[tok] && !basePub.DeprecatedSet[tok] {
			notices := currPub.Notices[tok]
			state := "deprecated"
			if len(notices) > 0 && notices[0].State != "" {
				state = notices[0].State
			}
			item := ImpactToken{
				Token:   tok,
				Subject: rec.Subject,
				State:   state,
				Notices: notices,
			}
			if len(mappedByToken[tok]) > 0 {
				item.Slots = slotsFor(tok)
				impact.NewlyDeprecated.Mapped = append(impact.NewlyDeprecated.Mapped, item)
			} else {
				impact.NewlyDeprecated.Unmapped = append(impact.NewlyDeprecated.Unmapped, item)
			}
		}
	}

	// Removed (in basePub, absent from currPub).
	for _, tok := range basePub.TokensOrdered {
		if _, inCurr := currPub.Tokens[tok]; inCurr {
			continue
		}
		rec := basePub.Tokens[tok]
		if !tokenMatch(tok, rec.Subject) {
			continue
		}
		item := ImpactToken{
			Token:   tok,
			Subject: rec.Subject,
		}
		if len(mappedByToken[tok]) > 0 {
			item.Slots = slotsFor(tok)
			impact.Removed.BreakingMapped = append(impact.Removed.BreakingMapped, item)
		} else {
			impact.Removed.Other = append(impact.Removed.Other, item)
		}
	}

	return impact
}

func classifyCSSValue(val string) string {
	if strings.Contains(val, "--md-") {
		return "token-redirect"
	}
	if strings.Contains(val, "--_") {
		return "internal-alias"
	}
	return "literal"
}

func loadGeneratedCSS(assets string) (buttonsCSS, componentsCSS, themeCSS string, err error) {
	read := func(name string) (string, error) {
		data, err := os.ReadFile(filepath.Join(assets, name))
		if err != nil {
			return "", fmt.Errorf("read %s: %w", filepath.Join(assets, name), err)
		}
		return string(data), nil
	}
	if buttonsCSS, err = read("buttons.css"); err != nil {
		return "", "", "", err
	}
	if componentsCSS, err = read("components.css"); err != nil {
		return "", "", "", err
	}
	if themeCSS, err = read("theme.css"); err != nil {
		return "", "", "", err
	}
	return buttonsCSS, componentsCSS, themeCSS, nil
}

func loadCoverage(assets, buttonsCSS, componentsCSS string) ([]mappedBinding, map[string]string, error) {
	var all []mappedBinding
	excluded := make(map[string]string)

	loadOne := func(filename, source, cssText string, baseOffset int) error {
		path := filepath.Join(assets, filename)
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
		var cov coverageFile
		if err := json.Unmarshal(data, &cov); err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		for _, ex := range cov.Excluded {
			tok := ex.Token
			if tok == "" {
				tok = ex.Name
			}
			if tok != "" {
				excluded[tok] = ex.Reason
			}
		}
		for _, m := range cov.Mapped {
			val := pickDefaultCoverageValue(m.Values)
			cssVar := "--" + strings.ReplaceAll(m.Token, ".", "-")
			offset := findCSSVarOffset(cssText, cssVar)
			all = append(all, mappedBinding{
				Token:    m.Token,
				Selector: m.Selector,
				Property: m.Property,
				Source:   source,
				Value:    val,
				Offset:   baseOffset + offset,
			})
		}
		return nil
	}

	if err := loadOne("buttons-coverage.json", "buttons", buttonsCSS, 0); err != nil {
		return nil, nil, err
	}
	if err := loadOne("components-coverage.json", "components", componentsCSS, len(buttonsCSS)+1); err != nil {
		return nil, nil, err
	}
	return all, excluded, nil
}

func findCSSVarOffset(cssText, cssVar string) int {
	for _, suffix := range []string{")", ",", ":"} {
		if idx := strings.Index(cssText, cssVar+suffix); idx >= 0 {
			return idx
		}
	}
	if idx := strings.Index(cssText, cssVar); idx >= 0 {
		return idx
	}
	return len(cssText)
}

func pickDefaultCoverageValue(values map[string]string) string {
	if len(values) == 0 {
		return ""
	}
	if v, ok := values["light-default"]; ok {
		return v
	}
	var keys []string
	for k := range values {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return values[keys[0]]
}

func loadOverrides(root string) (map[string]json.RawMessage, error) {
	path := filepath.Join(root, "forge/material/overrides.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return out, nil
}

func loadAuthoredCSS(root string) ([]authoredSourceFile, map[string]string, error) {
	manifestPath := filepath.Join(root, "forge/components/style-sources.json")
	manifestBytes, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", manifestPath, err)
	}
	var styleRel []string
	if err := json.Unmarshal(manifestBytes, &styleRel); err != nil {
		return nil, nil, fmt.Errorf("parse %s: %w", manifestPath, err)
	}

	type entry struct {
		rel            string
		afterGenerated bool
	}
	var entries []entry
	entries = append(entries, entry{rel: "forge/components/foundations/elevation.css", afterGenerated: false})
	for _, s := range styleRel {
		entries = append(entries, entry{rel: filepath.ToSlash(filepath.Join("forge/components", s)), afterGenerated: false})
	}
	for _, siteFile := range []string{
		"forge/site/site.css",
		"catalog/web/assets/styles/app.css",
		"catalog/web/assets/styles/illustrations.css",
		"catalog/web/assets/styles/token-table.css",
	} {
		entries = append(entries, entry{rel: siteFile, afterGenerated: true})
	}

	var list []authoredSourceFile
	files := make(map[string]string, len(entries))
	for _, e := range entries {
		diskPath := filepath.Join(root, filepath.FromSlash(e.rel))
		data, err := os.ReadFile(diskPath)
		if err != nil {
			return nil, nil, fmt.Errorf("read %s: %w", diskPath, err)
		}
		text := string(data)
		list = append(list, authoredSourceFile{
			Path:           e.rel,
			Content:        text,
			AfterGenerated: e.afterGenerated,
		})
		files[e.rel] = text
	}
	return list, files, nil
}
