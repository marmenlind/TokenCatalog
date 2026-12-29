package presentation

import (
	"fmt"
	"strings"
)

// componentCase configures Catalog specimens; it is not a public component API.
type ComponentCase struct {
	TimeStyle          string `json:"timeStyle,omitempty"`
	FieldStyle         string `json:"fieldStyle,omitempty"`
	FieldLayout        string `json:"fieldLayout,omitempty"`
	ChipLayout         string `json:"chipLayout,omitempty"`
	ChipSelectionMode  string `json:"chipSelectionMode,omitempty"`
	TimePlacement      string `json:"timePlacement,omitempty"`
	TimeContainer      bool
	TimeWidth          string
	ScrollMotion       string `json:"scrollMotion,omitempty"`
	ScrollContent      string
	ScrollScene        string
	ScrollWrap         bool
	TimeScrollFinite   bool
	ScrollDirectEntry  bool
	ScrollTextEntry    bool
	TabLayout          string `json:"tabLayout,omitempty"`
	TabCount           string `json:"tabCount,omitempty"`
	TabBadge           string `json:"tabBadge,omitempty"`
	TabDirection       string `json:"tabDirection,omitempty"`
	TabAlignment       string `json:"tabAlignment,omitempty"`
	NavCount           string `json:"navCount,omitempty"`
	NavViewport        string `json:"navViewport,omitempty"`
	NavDirection       string `json:"navDirection,omitempty"`
	NavBarAlignment    string `json:"navBarAlignment,omitempty"`
	BadgeContent       string `json:"badgeContent,omitempty"`
	BadgePlacement     string `json:"badgePlacement,omitempty"`
	BadgeDirection     string `json:"badgeDirection,omitempty"`
	IllustrationLabels [3]string
	// instanceID scopes nested controls without changing their token configuration.
	CarouselAction   string `json:"carouselAction,omitempty"`
	CarouselScroll   string `json:"carouselScroll,omitempty"`
	CarouselContent  string `json:"carouselContent,omitempty"`
	CarouselViewport string `json:"carouselViewport,omitempty"`
	InstanceID       string
	SliderIcon       string `json:"sliderIcon,omitempty"`
	SliderStops      string `json:"sliderStops,omitempty"`
	SliderDisplay    string `json:"sliderDisplay,omitempty"`
	SliderStart      string `json:"sliderStart,omitempty"`
	SliderEnd        string `json:"sliderEnd,omitempty"`
	SliderStep       string `json:"sliderStep,omitempty"`
	MenuMode         string `json:"menuMode,omitempty"`
	SegmentDensity         string `json:"segmentDensity,omitempty"`
	GroupContent           string `json:"groupContent,omitempty"`
	GroupOuterShape        string `json:"groupOuterShape,omitempty"`
	GroupSelectionOptional bool   `json:"groupSelectionOptional,omitempty"`
	SearchContent    string `json:"searchContent,omitempty"`
	DialogHeadline   string `json:"dialogHeadline,omitempty"`
	DateRange        bool   `json:"dateRange,omitempty"`
	ListMedia        string `json:"listMedia,omitempty"`
	ListContainer    string `json:"listContainer,omitempty"`
	ListDivider      string `json:"listDivider,omitempty"`
	ListTrailing     string `json:"listTrailing,omitempty"`
	ListText         string `json:"listText,omitempty"`
	ListInset        string `json:"listInset,omitempty"`
	ListSurface      string `json:"listSurface,omitempty"`
	ListExpandIcon   string `json:"listExpandIcon,omitempty"`
	NavLayout        string `json:"navLayout,omitempty"`
	NavCollapse      string `json:"navCollapse,omitempty"`
	NavAlign         string `json:"navAlign,omitempty"`
	NavHeader        string `json:"navHeader,omitempty"`
	NavIndicator     string `json:"navIndicator,omitempty"`
	NavBadge         string `json:"navBadge,omitempty"`
	Expanded         bool   `json:"expanded,omitempty"`
	Orientation      string `json:"orientation,omitempty"`
	Control          string `json:"control,omitempty"`
	Selection        string `json:"selection,omitempty"`
	Family           string `json:"family"`
	Color            string `json:"color,omitempty"`
	Variant          string `json:"variant"`
	Size             string `json:"size"`
	Shape            string `json:"shape"`
	Width            string `json:"width"`
	State            string `json:"state"`
	Selected         bool   `json:"selected"`
	Elevated         bool   `json:"elevated"`
	Invalid          bool   `json:"invalid"`
}

func (c ComponentCase) ID() string {
	if c.InstanceID != "" {
		return c.InstanceID
	}
	id := fmt.Sprintf("%s-%s-%s-%s-%s-%s-%t-%t-%t", c.Family, c.Variant, c.Size, c.Shape, c.Width, c.State, c.Selected, c.Elevated, c.Invalid)
	if c.DialogHeadline == "hidden" {
		id += "-no-headline"
	}
	if c.DateRange {
		id += "-range"
	}
	if c.Expanded {
		id += "-expanded"
	}
	if (c.Family == "list" || c.Family == "date" || c.Family == "time" || c.Family == "icon") && c.Selection != "" {
		id += "-" + c.Selection
	}
	if c.Control != "" {
		id += "-" + c.Control
	}
	if c.Family == "field" && c.FieldStyle != "" {
		id += "-" + c.FieldStyle
	}
	if c.Family == "field" && c.FieldLayout != "" && c.FieldLayout != "standard" {
		id += "-" + c.FieldLayout
	}
	if c.Orientation != "" {
		id += "-" + c.Orientation
	}
	if c.SegmentDensity != "" && c.SegmentDensity != "0" {
		id += "-density" + c.SegmentDensity
	}
	if c.Family == "button-group" {
		if c.GroupContent != "" {
			id += "-content-" + c.GroupContent
		}
		if c.GroupOuterShape != "" && c.GroupOuterShape != "round" {
			id += "-outer-" + c.GroupOuterShape
		}
		if c.GroupSelectionOptional {
			id += "-optional"
		}
	}
	return id
}

func (c ComponentCase) Label() string {
	if c.Family == "button" {
		return c.Button().Label()
	}
	parts := []string{c.Family}
	if c.Variant != "" {
		parts = append(parts, c.Variant)
	}
	if c.Size != "" {
		parts = append(parts, c.Size, c.Shape, c.Width+" width")
	}
	if c.Family == "chip" {
		if c.Elevated {
			parts = append(parts, "elevated")
		} else {
			parts = append(parts, "flat")
		}
	}
	if c.Family == "icon" {
		if c.Selection != "" {
			parts = append(parts, c.Selection)
		} else if c.Selected {
			parts = append(parts, "selected")
		} else {
			parts = append(parts, "default")
		}
	}
	if c.Family == "chip" || c.Family == "radio" || c.Family == "menu" {
		if c.Selected {
			parts = append(parts, "selected")
		} else {
			parts = append(parts, "unselected")
		}
	}
	if c.Invalid {
		parts = append(parts, "error")
	}
	return strings.Join(append(parts, c.State), " · ")
}

func (c ComponentCase) Button() ButtonCase {
	return ButtonCase{Variant: c.Variant, Size: c.Size, Shape: c.Shape, Selection: c.Selection, State: c.State}
}
