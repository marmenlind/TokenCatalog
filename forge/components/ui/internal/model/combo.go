package model

import (
	"fmt"
	"github.com/a-h/templ"
	"strings"
)

type FieldProps struct {
	TextFieldProps
	Kind, Prefix, Suffix, PrefixDescription, SuffixDescription string
	Options                                                    []Option
	MenuIcons                                                  bool
	HelpAttrs                                                  templ.Attributes
}

func (p FieldProps) IsOutlined() bool {
	if p.Kind == "select" || p.Kind == "autocomplete" {
		if p.Outlined {
			return true
		}
		return !p.Filled
	}
	return p.TextFieldProps.IsOutlined()
}

func (p FieldProps) HasSupporting() bool {
	return p.Supporting != "" || len(p.HelpAttrs) > 0
}

func (p FieldProps) Attributes() templ.Attributes {
	v := "filled"
	if p.IsOutlined() {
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
	helpID := p.ID + "-help"
	if v := p.InputAttrs["aria-describedby"]; v != nil {
		if p.HasSupporting() {
			a["aria-describedby"] = v
		} else {
			var kept []string
			for _, id := range strings.Fields(fmt.Sprint(v)) {
				if id != helpID {
					kept = append(kept, id)
				}
			}
			if len(kept) > 0 {
				a["aria-describedby"] = strings.Join(kept, " ")
			} else {
				delete(a, "aria-describedby")
			}
		}
	} else if p.HasSupporting() {
		a["aria-describedby"] = helpID
	} else {
		delete(a, "aria-describedby")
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
