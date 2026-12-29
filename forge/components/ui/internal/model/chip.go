package model

import (
	"context"
	"fmt"
	"github.com/a-h/templ"
	"strings"
)

type chipSetGroup struct {
	singleSelect bool
	name         string
}

type chipSetSingleSelectKey struct{}

func chipGroupName(p ChipSetProps) string {
	raw := p.Label
	if id, ok := p.Attrs["id"]; ok && fmt.Sprint(id) != "" {
		raw = fmt.Sprint(id)
	}
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(raw)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	slug := strings.TrimRight(b.String(), "-")
	if slug == "" {
		return "chip-set"
	}
	return "chip-set-" + slug
}

func (p ChipSetProps) Context(ctx context.Context) context.Context {
	return context.WithValue(ctx, chipSetSingleSelectKey{}, chipSetGroup{
		singleSelect: p.SingleSelect,
		name:         chipGroupName(p),
	})
}

func (p ChipProps) Resolved(ctx context.Context) ChipProps {
	if g, ok := ctx.Value(chipSetSingleSelectKey{}).(chipSetGroup); ok && g.singleSelect {
		p.SingleSelect = true
	}
	return p
}

func (p ChipProps) RadioGroupName(ctx context.Context) string {
	if g, ok := ctx.Value(chipSetSingleSelectKey{}).(chipSetGroup); ok && g.name != "" {
		return g.name
	}
	return "chip-set"
}

type ChipProps struct {
	Label, Variant, Style, Icon, Avatar                   string
	Selected, Disabled, Elevated, Removable, SingleSelect bool
	Attrs                                                 templ.Attributes
}

type ChipSetProps struct {
	Label        string
	SingleSelect bool
	Attrs        templ.Attributes
}

func (p ChipSetProps) Attributes() templ.Attributes {
	role := "group"
	if p.SingleSelect {
		role = "radiogroup"
	}
	a := templ.Attributes{"class": "md-chip-set", "data-chip-set": "", "role": role}
	if p.Label != "" {
		a["aria-label"] = p.Label
	}
	return Attributes(a, p.Attrs)
}

func (p ChipProps) PrimaryAttrs() templ.Attributes {
	a := templ.Attributes{"class": "md-chip-primary", "type": "button", "data-chip-select": "", "disabled": p.Disabled}
	if p.SingleSelect {
		a["role"] = "radio"
		a["aria-checked"] = fmt.Sprint(p.Selected)
	} else {
		a["aria-pressed"] = fmt.Sprint(p.Selected)
	}
	return a
}

func (p ChipProps) Attributes() templ.Attributes {
	v := Fallback(p.Variant, "filter")
	a := templ.Attributes{"class": "md-" + v + "-chip", "data-family": "chip", "data-variant": v, "data-selected": fmt.Sprint(p.Selected), "data-elevated": fmt.Sprint(p.Elevated), "data-shape": "label"}
	if (v == "filter" || v == "input") && p.Style == "baseline" {
		a["data-control"] = "baseline"
	}
	if (v == "filter" || v == "input") && p.Disabled {
		a["aria-disabled"] = "true"
	}
	if p.Icon != "" {
		a["data-shape"] = "icon"
	}
	if p.Avatar != "" {
		a["data-shape"] = "avatar"
	}
	if v == "assist" || v == "suggestion" {
		a["type"] = "button"
		a["disabled"] = p.Disabled
		a["data-chip-action"] = ""
	}
	return Attributes(a, p.Attrs)
}
