package audit

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// PrefixCount groups unmapped token counts by three-segment set prefix.
type PrefixCount struct {
	Prefix string `json:"prefix"`
	Count  int    `json:"count"`
}

// ImpactSummary summarizes downstream Forge impact of a candidate publication against a baseline.
type ImpactSummary struct {
	AddedTotal            int           `json:"addedTotal"`
	AddedMapped           int           `json:"addedMapped"`
	AddedExcluded         int           `json:"addedExcluded"`
	AddedUnmapped         int           `json:"addedUnmapped"`
	UnmappedPrefixes      []PrefixCount `json:"unmappedPrefixes,omitempty"`
	RemovedTotal          int           `json:"removedTotal"`
	RemovedBreaking       int           `json:"removedBreaking"`
	BreakingRemovedTokens []string      `json:"breakingRemovedTokens,omitempty"`
	ChangedTotal          int           `json:"changedTotal"`
	ChangedMapped         int           `json:"changedMapped"`
	ChangedMasked         int           `json:"changedMasked"`
	NewlyDeprecatedTotal  int           `json:"newlyDeprecatedTotal"`
	NewlyDeprecatedMapped int           `json:"newlyDeprecatedMapped"`
}

// AnalyzeUpdateImpact computes downstream Forge impact without requiring authored workspace CSS.
// Returns (nil, nil) if candidateDir, baseDir, or active coverage assets are unavailable.
func AnalyzeUpdateImpact(candidateDir, baseDir, assetsDir string) (*ImpactSummary, error) {
	if candidateDir == "" || baseDir == "" || assetsDir == "" {
		return nil, nil
	}
	if _, err := os.Stat(filepath.Join(assetsDir, "components-coverage.json")); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}

	currPub, err := loadPublicationData(filepath.Join(candidateDir, "tokens.sqlite"))
	if err != nil {
		return nil, err
	}
	basePub, err := loadPublicationData(filepath.Join(baseDir, "tokens.sqlite"))
	if err != nil {
		return nil, fmt.Errorf("load baseline publication: %w", err)
	}

	mappedBindings, excludedByToken, err := loadCoverage(assetsDir, "", "")
	if err != nil {
		return nil, err
	}
	mappedByToken := make(map[string][]mappedBinding)
	for _, b := range mappedBindings {
		mappedByToken[b.Token] = append(mappedByToken[b.Token], b)
	}

	overrides, err := loadFlexibleOverrides(filepath.Join(assetsDir, "overrides.json"))
	if err != nil {
		return nil, err
	}

	impact := computeImpact(basePub, currPub, mappedByToken, excludedByToken, overrides, func(...string) bool { return true })
	if impact == nil {
		return nil, nil
	}

	summary := &ImpactSummary{
		AddedMapped:           len(impact.Added.Mapped),
		AddedExcluded:         len(impact.Added.Excluded),
		AddedUnmapped:         len(impact.Added.Unmapped),
		RemovedBreaking:       len(impact.Removed.BreakingMapped),
		ChangedMapped:         len(impact.Changed.Mapped),
		ChangedMasked:         len(impact.Changed.OverrideMasked),
		NewlyDeprecatedMapped: len(impact.NewlyDeprecated.Mapped),
	}
	summary.AddedTotal = summary.AddedMapped + summary.AddedExcluded + summary.AddedUnmapped
	summary.RemovedTotal = summary.RemovedBreaking + len(impact.Removed.Other)
	summary.ChangedTotal = summary.ChangedMapped + summary.ChangedMasked + len(impact.Changed.Unmapped)
	summary.NewlyDeprecatedTotal = summary.NewlyDeprecatedMapped + len(impact.NewlyDeprecated.Unmapped)

	for _, g := range summarizeTokenPrefixes(impact.Added.Unmapped) {
		summary.UnmappedPrefixes = append(summary.UnmappedPrefixes, PrefixCount{Prefix: g.prefix, Count: g.count})
	}
	for _, item := range impact.Removed.BreakingMapped {
		summary.BreakingRemovedTokens = append(summary.BreakingRemovedTokens, item.Token)
	}
	return summary, nil
}

// loadFlexibleOverrides reads either site-assets/overrides.json (array of {token, value})
// or forge/material/overrides.json (object map), returning an empty map if absent.
func loadFlexibleOverrides(path string) (map[string]json.RawMessage, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return map[string]json.RawMessage{}, nil
		}
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return map[string]json.RawMessage{}, nil
	}
	out := make(map[string]json.RawMessage)
	if strings.HasPrefix(trimmed, "[") {
		var rows []struct {
			Token string          `json:"token"`
			Value json.RawMessage `json:"value"`
		}
		if err := json.Unmarshal(data, &rows); err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		for _, r := range rows {
			if r.Token != "" {
				out[r.Token] = r.Value
			}
		}
		return out, nil
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return out, nil
}
