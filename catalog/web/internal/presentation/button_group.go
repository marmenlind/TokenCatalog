package presentation

import (
	"fmt"

	"github.com/a-h/templ"
	"github.com/marmenlind/TokenCatalog/forge/components/ui"
)

func (c ComponentCase) ButtonGroupProps() ui.GroupProps {
	attrs := c.Attributes()
	delete(attrs, "data-width")
	selection := c.Shape
	if c.GroupSelectionOptional {
		selection = ui.GroupSingleOptional
	}
	return ui.GroupProps{
		Label: "Actions", Variant: c.Variant, Size: ui.Size(c.Size), Width: ui.GroupWidth(c.Width),
		OuterShape: ui.ButtonShape(c.GroupOuterShape), Connected: c.Control == "connected", Selection: selection, Attrs: attrs,
	}
}

func (c ComponentCase) isGroupIconOnly(index int) bool {
	if c.Control == "connected" {
		return c.GroupContent == "icon"
	}
	return c.GroupContent == "mixed" && index != 1
}

func (c ComponentCase) GroupLabel(index int) string {
	if index < len(c.IllustrationLabels) && c.IllustrationLabels[index] != "" {
		return c.IllustrationLabels[index]
	}
	if c.isGroupIconOnly(index) {
		return ""
	}
	if c.Control == "connected" {
		return []string{"First", "Second", "Third"}[index]
	}
	return []string{"Back", "Edit", "Next"}[index]
}

func (c ComponentCase) GroupAriaLabel(index int) string {
	if !c.isGroupIconOnly(index) {
		return ""
	}
	if c.Control == "connected" {
		return []string{"Align left", "Align center", "Align right"}[index]
	}
	return []string{"Back", "Edit", "Next"}[index]
}

func (c ComponentCase) GroupIcon(index int) string {
	if c.Control == "connected" {
		if c.GroupContent == "icon-label" || c.GroupContent == "icon" {
			return []string{"format_align_left", "format_align_center", "format_align_right"}[index]
		}
		return ""
	}
	if c.GroupContent == "label" {
		return ""
	}
	return []string{"arrow_back", "edit", "chevron_right"}[index]
}

func (c ComponentCase) GroupItemShape(index int) ui.ButtonShape {
	if c.Control != "connected" && c.GroupOuterShape == string(ui.Square) {
		return ui.Square
	}
	return ui.Round
}

func (c ComponentCase) GroupItemVariant(index int) ui.ButtonVariant {
	return ui.ButtonVariant(c.Variant)
}

func (c ComponentCase) GroupButton(index int) templ.Attributes {
	state := "enabled"
	if c.State == "interactive" || index == 1 {
		state = c.State
	}
	selection := ""
	if c.Control == "connected" || (c.Shape != "" && c.Shape != "none") {
		selection = "unselected"
		if index == 1 && c.Selected || index == 0 && !c.Selected && c.Shape == "single" && !c.GroupSelectionOptional {
			selection = "selected"
		}
	}
	if c.Control != "connected" && c.isGroupIconOnly(index) {
		attrs := templ.Attributes{
			"data-group-button": fmt.Sprint(index),
			"tabindex":          "-1",
		}
		if index == 0 {
			attrs["tabindex"] = "0"
		}
		if selection != "" {
			attrs["aria-pressed"] = fmt.Sprint(selection == "selected")
			attrs["data-button-toggle"] = ""
		}
		if state == "disabled" {
			attrs["disabled"] = true
		} else if state != "interactive" {
			attrs["data-component-state"] = state
		}
		return attrs
	}
	attrs := (ButtonCase{Variant: c.Variant, Size: c.Size, Shape: string(c.GroupItemShape(index)), State: state, Selection: selection}).Attributes()
	attrs["data-group-button"] = fmt.Sprint(index)
	attrs["tabindex"] = "-1"
	if index == 0 {
		attrs["tabindex"] = "0"
	}
	return attrs
}
