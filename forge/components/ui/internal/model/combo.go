package model

import (
	"fmt"
	"github.com/a-h/templ"
)

type FieldProps struct {
	TextFieldProps
	Kind, Prefix, Suffix, PrefixDescription, SuffixDescription string
	Options                                                    []Option
	MenuIcons                                                  bool
	HelpAttrs                                                  templ.Attributes
}

func (p FieldProps) HasSupporting() bool {
	return p.Supporting != "" || len(p.HelpAttrs) > 0
}

func (p FieldProps) Attributes() templ.Attributes {
	v := "filled"
	if p.Outlined {
		v = "outlined"
	}
	kind := Fallback(p.Kind, "text-field")
	if kind == "text" {
		kind = "text-field"
	}
	a := templ.Attributes{"class": "md-" + v + "-" + kind, "data-field-example": "", "data-variant": v, "data-populated": fmt.Sprint(p.Value != ""), "data-shape": map[bool]string{true: "icons", false: "label"}[p.MenuIcons]}
	if kind == "text-field" && p.Style == "baseline" {
		a["data-control"] = "baseline"
	}
	return Attributes(a, p.Attrs)
}

func (p FieldProps) FieldInput() templ.Attributes {
	base := p.TextFieldProps
	base.ID = p.ID + "-input"
	a := base.InputResolved()
	if p.HasSupporting() {
		a["aria-describedby"] = p.ID + "-help"
	} else {
		delete(a, "aria-describedby")
	}
	if v := p.InputAttrs["aria-describedby"]; v != nil {
		a["aria-describedby"] = v
	}
	if p.Kind == "select" || p.Kind == "autocomplete" {
		delete(a, "name")
		for _, option := range p.Options {
			if option.Value == p.Value {
				a["value"] = option.Label
				break
			}
		}
		a["role"] = "combobox"
		a["aria-expanded"] = "false"
		a["aria-haspopup"] = "listbox"
		a["aria-controls"] = p.ID + "-options"
		a["data-field-combo"] = ""
		a["aria-autocomplete"] = "list"
		if p.Kind == "select" {
			a["readonly"] = true
			a["aria-autocomplete"] = "none"
		}
	}
	return a
}
