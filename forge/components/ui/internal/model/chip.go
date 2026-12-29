package model

import (
	"context"
	"fmt"
	"github.com/a-h/templ"
)

type chipSetSingleSelectKey struct{}

func (p ChipSetProps) Context(ctx context.Context) context.Context {
	return context.WithValue(ctx, chipSetSingleSelectKey{}, p.SingleSelect)
}

func (p ChipProps) Resolved(ctx context.Context) ChipProps {
	if single, _ := ctx.Value(chipSetSingleSelectKey{}).(bool); single {
		p.SingleSelect = true
	}
	return p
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
