package model

import (
	"fmt"
	"github.com/a-h/templ"
)

type GroupWidth string

const (
	GroupHug  GroupWidth = "hug"
	GroupFill GroupWidth = "fill"
)

type GroupItemResize string

const (
	GroupItemFixed    GroupItemResize = "fixed"
	GroupItemFlexible GroupItemResize = "flexible"
)

const (
	GroupNone           = "none"
	GroupSingle         = "single"
	GroupSingleOptional = "single-optional"
	GroupMultiple       = "multiple"
)

type GroupProps struct {
	Label, Variant, Selection string
	Size                      Size
	Width                     GroupWidth
	OuterShape                ButtonShape
	Connected                 bool
	Attrs                     templ.Attributes
}

func (p GroupProps) WidthResolved() GroupWidth {
	switch p.Width {
	case GroupFill, GroupHug:
		return p.Width
	}
	if p.Connected {
		return GroupFill
	}
	return GroupHug
}

func (p GroupProps) Attributes() templ.Attributes {
	control := "standard"
	shape := GroupNone
	if p.Connected {
		control = "connected"
		shape = GroupSingle
		if p.Selection == GroupMultiple {
			shape = GroupMultiple
		}
	} else {
		switch p.Selection {
		case GroupSingle, GroupSingleOptional:
			shape = GroupSingle
		case GroupMultiple:
			shape = GroupMultiple
		}
	}
	a := templ.Attributes{"class": "md-button-group", "data-width": string(p.WidthResolved()), "role": "group", "aria-label": p.Label, "data-control": control, "data-variant": Fallback(p.Variant, "filled"), "data-size": Fallback(string(p.Size), "small"), "data-shape": shape}
	if p.Selection == GroupSingleOptional {
		a["data-selection"] = "optional"
	}
	if p.Connected && p.OuterShape == Square {
		a["data-outer-shape"] = string(Square)
	}
	return Attributes(a, p.Attrs)
}

type GroupItemProps struct {
	Label, Icon, AriaLabel, IconWidth string
	Index                             int
	Selected, Disabled, Connected     bool
	Pressed                           *bool
	Variant                           ButtonVariant
	Size                              Size
	Shape                             ButtonShape
	Resize                            GroupItemResize
	Attrs                             templ.Attributes
}

func (p GroupItemProps) IsIconOnly() bool {
	return p.Label == "" && p.Icon != ""
}

func (p GroupItemProps) Attributes() templ.Attributes {
	var a templ.Attributes
	if !p.Connected && p.IsIconOnly() {
		a = (IconButtonProps{
			Label: Fallback(p.AriaLabel, p.Icon), Icon: p.Icon, Variant: string(p.Variant),
			Width: p.IconWidth, Size: p.Size, Shape: p.Shape, Pressed: p.Pressed, Disabled: p.Disabled,
		}).Attributes()
	} else {
		a = (ButtonProps{Variant: p.Variant, Size: p.Size, Shape: p.Shape, Disabled: p.Disabled, Pressed: p.Pressed}).Attributes()
	}
	a["data-group-button"] = fmt.Sprint(p.Index)
	a["tabindex"] = "-1"
	if p.Index == 0 {
		a["tabindex"] = "0"
	}
	if (p.Resize == GroupItemFixed || p.Resize == GroupItemFlexible) && !(!p.Connected && p.IsIconOnly()) {
		a["data-group-resize"] = string(p.Resize)
	}
	if p.Connected {
		a["aria-pressed"] = fmt.Sprint(p.Selected)
		a["data-button-toggle"] = ""
		if p.IsIconOnly() {
			a["data-icon-only"] = ""
			a["aria-label"] = Fallback(p.AriaLabel, p.Icon)
		} else if p.AriaLabel != "" {
			a["aria-label"] = p.AriaLabel
		}
	}
	return Attributes(a, p.Attrs)
}
