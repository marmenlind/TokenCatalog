package audit

import (
	"fmt"
	"slices"
	"strings"
)

const textPreviewLimit = 20

// FormatText renders an audit report as scannable plain text.
func FormatText(r Report, verbose bool, sections []string) string {
	var b strings.Builder
	show := func(name string) bool {
		return len(sections) == 0 || slices.Contains(sections, name)
	}

	fmt.Fprintf(&b, "Publication: %s (snapshot %s)\n", r.Publication, r.SnapshotID)
	if r.AgainstPublication != "" {
		fmt.Fprintf(&b, "Against:     %s (snapshot %s)\n", r.AgainstPublication, r.AgainstSnapshotID)
	}
	if r.ComponentFilter != "" {
		fmt.Fprintf(&b, "Filter:      %s\n", r.ComponentFilter)
	}
	fmt.Fprintf(&b, "Mapped:      %d tokens across %d bindings\n", r.Summary.MappedTokens, r.Summary.MappedBindings)

	if show("deprecated") {
		fmt.Fprintf(&b, "\nDeprecated tokens (%d applied, %d excluded, %d overrides)\n",
			r.Summary.DeprecatedApplied, r.Summary.DeprecatedExcluded, r.Summary.DeprecatedOverrides)
		limit := limitFor(len(r.DeprecatedApplied), verbose)
		for i := 0; i < limit; i++ {
			item := r.DeprecatedApplied[i]
			slotDesc := ""
			if len(item.Slots) > 0 {
				slotDesc = fmt.Sprintf("%s %s", item.Slots[0].Property, truncate(item.Slots[0].Selector, 60))
				if len(item.Slots) > 1 {
					slotDesc += fmt.Sprintf(" (+%d slots)", len(item.Slots)-1)
				}
			}
			flag := ""
			if item.SharesSlotWithActive {
				flag = " [shares-slot-with-active]"
			}
			fmt.Fprintf(&b, "  [%s]%s %s -> %s\n", item.State, flag, item.Token, slotDesc)
			if verbose && len(item.Notices) > 0 {
				fmt.Fprintf(&b, "    notice: %s\n", item.Notices[0].Message)
			}
		}
		if len(r.DeprecatedApplied) > limit {
			fmt.Fprintf(&b, "  ... and %d more (use --verbose or --json)\n", len(r.DeprecatedApplied)-limit)
		}
		for _, ov := range r.DeprecatedOverrides {
			fmt.Fprintf(&b, "  [override-on-deprecated] %s = %s\n", ov.Token, strings.TrimSpace(string(ov.Value)))
		}
	}

	if show("collisions") {
		fmt.Fprintf(&b, "\nBinding collisions (%d total: %d deprecated-vs-active, %d deprecated-wins, %d value-differs)\n",
			r.Summary.Collisions, r.Summary.CollisionsDeprecatedVsActive, r.Summary.CollisionsDeprecatedWins, r.Summary.CollisionsValueDiffers)
		limit := limitFor(len(r.Collisions), verbose)
		for i := 0; i < limit; i++ {
			c := r.Collisions[i]
			var flags []string
			flags = append(flags, c.Kind)
			if c.DeprecatedWins {
				flags = append(flags, "deprecated-wins")
			}
			if c.ValueDiffers {
				flags = append(flags, "value-differs")
			}
			fmt.Fprintf(&b, "  [%s] %s -> %s (winner: %s)\n",
				strings.Join(flags, ", "), truncate(c.Selector, 72), c.Property, c.Winner)
			for _, e := range c.Entries {
				tag := "active"
				if e.Deprecated {
					tag = "DEPRECATED"
				}
				fmt.Fprintf(&b, "    - %s (%s) = %s\n", e.Token, tag, e.Value)
			}
		}
		if len(r.Collisions) > limit {
			fmt.Fprintf(&b, "  ... and %d more (use --verbose or --json)\n", len(r.Collisions)-limit)
		}
	}

	if show("authored") {
		fmt.Fprintf(&b, "\nAuthored CSS (%d token overrides, %d safe base defaults, %d direct --md-* writes, %d authored conflicts)\n",
			r.Summary.AuthoredOverrides, r.Summary.SafeBaseDefaults, r.Summary.DirectTokenWrites, r.Summary.AuthoredConflicts)
		limit := limitFor(len(r.AuthoredOverrides), verbose)
		for i := 0; i < limit; i++ {
			ov := r.AuthoredOverrides[i]
			at := ""
			if ov.AtRule != "" {
				at = " [" + ov.AtRule + "]"
			}
			fmt.Fprintf(&b, "  [override:%s/%s]%s %s:%d %s %s = %s (%s vs min %s)\n",
				ov.Reason, ov.ValueKind, at, ov.File, ov.Line, ov.Property, truncate(ov.Selector, 55), normalizeSpaces(ov.Value), ov.Specificity, ov.MinGenerated)
		}
		if len(r.AuthoredOverrides) > limit {
			fmt.Fprintf(&b, "  ... and %d more overrides (use --verbose or --json)\n", len(r.AuthoredOverrides)-limit)
		}

		for _, w := range limitSlice(r.DirectTokenWrites, verbose) {
			fmt.Fprintf(&b, "  [direct-md-token] %s:%d %s: %s (%s)\n", w.File, w.Line, w.Property, normalizeSpaces(w.Value), truncate(w.Selector, 50))
		}
		if !verbose && len(r.DirectTokenWrites) > textPreviewLimit {
			fmt.Fprintf(&b, "  ... and %d more direct --md-* writes (use --verbose or --json)\n", len(r.DirectTokenWrites)-textPreviewLimit)
		}

		for _, c := range limitSlice(r.AuthoredConflicts, verbose) {
			flag := "same-value"
			if c.ValuesDiffer {
				flag = "values-differ"
			}
			at := ""
			if c.AtRule != "" {
				at = " [" + c.AtRule + "]"
			}
			fmt.Fprintf(&b, "  [authored-conflict:%s]%s %s -> %s (%d rules)\n", flag, at, truncate(c.Selector, 60), c.Property, len(c.Entries))
			if verbose || c.ValuesDiffer {
				for _, e := range c.Entries {
					fmt.Fprintf(&b, "    - %s:%d = %s\n", e.File, e.Line, normalizeSpaces(e.Value))
				}
			}
		}
		if !verbose && len(r.AuthoredConflicts) > textPreviewLimit {
			fmt.Fprintf(&b, "  ... and %d more authored conflicts (use --verbose or --json)\n", len(r.AuthoredConflicts)-textPreviewLimit)
		}
	}

	if show("unresolved") {
		fmt.Fprintf(&b, "\nUnresolved CSS declarations (%d)\n", r.Summary.UnresolvedCSS)
		limit := limitFor(len(r.UnresolvedCSS), verbose)
		for i := 0; i < limit; i++ {
			u := r.UnresolvedCSS[i]
			fmt.Fprintf(&b, "  %s:%d %s -> %s (unknown: %s)\n",
				u.File, u.Line, truncate(u.Selector, 50), u.Property, strings.Join(u.UnknownVariables, ", "))
		}
		if len(r.UnresolvedCSS) > limit {
			fmt.Fprintf(&b, "  ... and %d more (use --verbose or --json)\n", len(r.UnresolvedCSS)-limit)
		}
	}

	if r.Impact != nil && show("impact") {
		fmt.Fprintf(&b, "\nUpdate impact vs %s\n", r.AgainstPublication)
		fmt.Fprintf(&b, "  Added:            %d total (%d mapped, %d excluded, %d unmapped)\n",
			r.Summary.ImpactAdded, r.Summary.ImpactAddedMapped, r.Summary.ImpactAddedExcluded, r.Summary.ImpactAddedUnmapped)
		fmt.Fprintf(&b, "  Removed:          %d total (%d breaking mapped, %d other)\n",
			r.Summary.ImpactRemoved, r.Summary.ImpactRemovedBreaking, len(r.Impact.Removed.Other))
		fmt.Fprintf(&b, "  Changed:          %d total (%d mapped, %d override-masked, %d unmapped)\n",
			r.Summary.ImpactChanged, r.Summary.ImpactChangedMapped, r.Summary.ImpactChangedMasked, len(r.Impact.Changed.Unmapped))
		fmt.Fprintf(&b, "  Newly deprecated: %d total (%d mapped, %d unmapped)\n",
			r.Summary.ImpactNewlyDeprecated, r.Summary.ImpactNewlyDeprecatedMapped, len(r.Impact.NewlyDeprecated.Unmapped))

		for _, item := range limitSlice(r.Impact.Removed.BreakingMapped, verbose) {
			fmt.Fprintf(&b, "  [breaking-removed] %s (%d slots)\n", item.Token, len(item.Slots))
		}
		for _, item := range limitSlice(r.Impact.NewlyDeprecated.Mapped, verbose) {
			fmt.Fprintf(&b, "  [newly-deprecated-mapped] %s (%s)\n", item.Token, item.State)
		}
		for _, item := range limitSlice(r.Impact.Changed.Mapped, verbose) {
			fmt.Fprintf(&b, "  [changed-mapped] %s: %s -> %s\n", item.Token, item.Before, item.After)
		}
		for _, item := range limitSlice(r.Impact.Changed.OverrideMasked, verbose) {
			fmt.Fprintf(&b, "  [changed-override-masked] %s: %s -> %s (override: %s)\n", item.Token, item.Before, item.After, item.OverrideValue)
		}
		if len(r.Impact.Added.Unmapped) > 0 {
			for _, g := range summarizeTokenPrefixes(r.Impact.Added.Unmapped) {
				fmt.Fprintf(&b, "  [added-unmapped] %s (%d tokens)\n", g.prefix, g.count)
			}
			if verbose {
				for _, item := range r.Impact.Added.Unmapped {
					fmt.Fprintf(&b, "    - %s = %s\n", item.Token, item.Value)
				}
			}
		}
		for _, item := range limitSlice(r.Impact.Added.Mapped, verbose) {
			fmt.Fprintf(&b, "  [added-mapped] %s = %s\n", item.Token, item.Value)
		}
		for _, item := range limitSlice(r.Impact.Added.Excluded, verbose) {
			fmt.Fprintf(&b, "  [added-excluded] %s (%s)\n", item.Token, item.Reason)
		}
	}

	return b.String()
}

type prefixGroup struct {
	prefix string
	count  int
}

func summarizeTokenPrefixes(items []ImpactToken) []prefixGroup {
	counts := make(map[string]int)
	for _, it := range items {
		parts := strings.Split(it.Token, ".")
		prefix := it.Token
		if len(parts) >= 3 {
			prefix = strings.Join(parts[:3], ".")
		}
		counts[prefix]++
	}
	var out []prefixGroup
	for prefix, count := range counts {
		out = append(out, prefixGroup{prefix: prefix, count: count})
	}
	slices.SortFunc(out, func(a, b prefixGroup) int {
		if a.count != b.count {
			return b.count - a.count
		}
		return strings.Compare(a.prefix, b.prefix)
	})
	return out
}

func limitFor(n int, verbose bool) int {
	if verbose || n <= textPreviewLimit {
		return n
	}
	return textPreviewLimit
}

func limitSlice[T any](items []T, verbose bool) []T {
	if verbose || len(items) <= textPreviewLimit {
		return items
	}
	return items[:textPreviewLimit]
}

func truncate(s string, max int) string {
	s = normalizeSpaces(s)
	if len(s) <= max {
		return s
	}
	if max <= 3 {
		return s[:max]
	}
	return s[:max-3] + "..."
}
