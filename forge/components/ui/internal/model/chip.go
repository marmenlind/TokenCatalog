package model

import (
	"fmt"
	"github.com/a-h/templ"
)

type ChipProps struct {
	Label, Variant, Style, Icon, Avatar     string
	Selected, Disabled, Elevated, Removable bool
	Attrs                                   templ.Attributes
}

func (p ChipProps) Attributes() templ.Attributes {
	v := Fallback(p.Variant, "filter")
	a := templ.Attributes{"class": "md-" + v + "-chip", "data-family": "chip", "data-variant": v, "data-selected": fmt.Sprint(p.Selected), "data-elevated": fmt.Sprint(p.Elevated), "data-shape": "label"}
	if (v == "filter" || v == "input") && p.Style == "expressive" {
		a["data-control"] = "expressive"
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
