package model

import (
	"fmt"
	"github.com/a-h/templ"
	"strconv"
)

type TextFieldProps struct {
	ID, Name, Label, Value, Type, Supporting, Placeholder, Style     string
	Filled, Outlined, Disabled, Required, ReadOnly, Invalid, NoClear bool
	Leading, Trailing                                                templ.Component
	Attrs, InputAttrs                                                templ.Attributes
}

func (p TextFieldProps) IsOutlined() bool {
	return p.Outlined && !p.Filled
}

func (p TextFieldProps) ShowClear() bool {
	return !p.NoClear && p.Style != "baseline" && !p.ReadOnly && !p.Invalid && p.Trailing == nil
}

func (p TextFieldProps) SupportingAttrs(extra templ.Attributes) templ.Attributes {
	a := templ.Attributes{"id": p.ID + "-help", "data-slot": "supporting-text"}
	if p.Invalid {
		a["role"] = "alert"
	}
	return Attributes(a, extra)
}

func (p TextFieldProps) Attributes() templ.Attributes {
	variant := "filled"
	if p.IsOutlined() {
		variant = "outlined"
	}
	a := templ.Attributes{"class": "md-" + variant + "-text-field", "data-invalid": p.Invalid, "data-populated": fmt.Sprint(p.Value != "")}
	if p.Style == "baseline" {
		a["data-control"] = "baseline"
	}
	return Attributes(a, p.Attrs)
}

func (p TextFieldProps) InputResolved() templ.Attributes {
	a := templ.Attributes{"value": p.Value, "type": Fallback(p.Type, "text"), "placeholder": Fallback(p.Placeholder, " "), "disabled": p.Disabled, "required": p.Required, "readonly": p.ReadOnly, "aria-invalid": strconv.FormatBool(p.Invalid)}
	if p.ID != "" {
		a["id"] = p.ID
	}
	if p.Name != "" {
		a["name"] = p.Name
	}
	if p.Supporting != "" {
		a["aria-describedby"] = p.ID + "-help"
	}
	return Attributes(a, p.InputAttrs)
}
