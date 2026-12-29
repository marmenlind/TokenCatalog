package ui

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"golang.org/x/net/html"
)

func renderAPI(t *testing.T, c templ.Component) (string, Assets) {
	t.Helper()
	var out bytes.Buffer
	assets := Assets{}
	if err := c.Render(WithAssets(context.Background(), assets), &out); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	tree, err := html.Parse(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	var visit func(*html.Node)
	visit = func(n *html.Node) {
		seen := map[string]bool{}
		for _, a := range n.Attr {
			if seen[a.Key] {
				t.Fatalf("duplicate %s on %s: %s", a.Key, n.Data, text)
			}
			seen[a.Key] = true
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	visit(tree)
	return text, assets
}
func TestTypedControlsPreserveNativeFormValues(t *testing.T) {
	for _, c := range []templ.Component{TextField(TextFieldProps{ID: "title", Name: "title", Label: "Title", Value: "A < B", Required: true}), CheckboxField(ChoiceProps{ID: "notify", Name: "notify", Label: "Notify me", Value: "yes", Checked: true}), Radio(ChoiceProps{ID: "delivery", Name: "delivery", Label: "Express", Value: "express", Checked: true})} {
		text, _ := renderAPI(t, c)
		if !strings.Contains(text, `name="`) {
			t.Fatal(text)
		}
	}
	text, _ := renderAPI(t, TextField(TextFieldProps{ID: "title", Label: "Title", Value: "A < B", Supporting: "Required", Invalid: true}))
	for _, want := range []string{`for="title"`, `A &lt; B`, `aria-describedby="title-help"`, `id="title-help"`, `aria-invalid="true"`} {
		if !strings.Contains(text, want) {
			t.Fatal(want, text)
		}
	}
}
func TestNestedComponentsRegisterTheirOwnModules(t *testing.T) {
	p := ListItemProps{Label: "Updates", LeadingKind: LeadingAvatar, Avatar: "M", Badge: Badge("small", "", nil), Trailing: SwitchControl(ChoiceProps{ID: "updates", Label: "Updates"})}
	text, assets := renderAPI(t, ListRow(p))
	if !strings.Contains(text, "<div data-list-static") {
		t.Fatal("a display-only row must opt out of row feedback", text)
	}
	for _, module := range []string{"common", "list", "badge", "switch"} {
		if !assets[module] {
			t.Fatal("missing", module, assets)
		}
	}
	if strings.Contains(text, "data-unread") {
		t.Fatal("read row marked unread", text)
	}
}
func TestSliderAPIKeepsBoundsAndRangeValues(t *testing.T) {
	start := 15.0
	text, assets := renderAPI(t, Range(SliderProps{ID: "price", Name: "price", Label: "Price", Min: 10, Max: 80, Value: 70, Step: 5, Start: &start}))
	for _, want := range []string{`name="price-start"`, `name="price-end"`, `value="15"`, `value="70"`, `min="10"`, `max="80"`, `step="5"`} {
		if !strings.Contains(text, want) {
			t.Fatal(want, text)
		}
	}
	if !assets["slider"] {
		t.Fatal(assets)
	}
}
func TestSliderPaintsItsInitialValueBeforeBehaviorLoads(t *testing.T) {
	zero, _ := renderAPI(t, Range(SliderProps{ID: "spacing", Max: 32}))
	if !strings.Contains(zero, `style="--_slider-start:0;--_slider-end:0;--_slider-mid:0;"`) {
		t.Fatal(zero)
	}
	start := 20.0
	selected, _ := renderAPI(t, Range(SliderProps{ID: "range", Min: 10, Max: 50, Start: &start, Value: 40,
		Attrs: templ.Attributes{"style": "max-width:600px"}}))
	if !strings.Contains(selected, `style="--_slider-start:0.25;--_slider-end:0.75;--_slider-mid:0.5;max-width:600px"`) {
		t.Fatal(selected)
	}
}

func TestButtonGroupWidth(t *testing.T) {
	for _, test := range []struct {
		props GroupProps
		want  string
	}{
		{GroupProps{}, "hug"},
		{GroupProps{Connected: true}, "fill"},
		{GroupProps{Connected: true, Width: GroupHug}, "hug"},
		{GroupProps{Width: GroupFill}, "fill"},
	} {
		markup, _ := renderAPI(t, ButtonGroupSurface(test.props))
		if !strings.Contains(markup, `data-width="`+test.want+`"`) {
			t.Fatalf("expected button group width %s: %s", test.want, markup)
		}
	}
}

func TestButtonGroupCapabilities(t *testing.T) {
	connectedIconLabel, _ := renderAPI(t, GroupItem(GroupItemProps{Label: "Left", Icon: "format_align_left", Connected: true}))
	if strings.Contains(connectedIconLabel, `md-group-check`) || !strings.Contains(connectedIconLabel, `<svg`) || !strings.Contains(connectedIconLabel, `<span>Left</span>`) {
		t.Fatalf("connected custom icon item unexpected: %s", connectedIconLabel)
	}
	connectedLabelOnly, _ := renderAPI(t, GroupItem(GroupItemProps{Label: "Day", Connected: true}))
	if !strings.Contains(connectedLabelOnly, `md-group-check`) || !strings.Contains(connectedLabelOnly, `<span>Day</span>`) {
		t.Fatalf("connected label-only item missing check: %s", connectedLabelOnly)
	}
	connectedIconOnly, _ := renderAPI(t, GroupItem(GroupItemProps{Icon: "format_align_center", AriaLabel: "Center", Connected: true}))
	if !strings.Contains(connectedIconOnly, `data-icon-only=""`) || !strings.Contains(connectedIconOnly, `aria-label="Center"`) || strings.Contains(connectedIconOnly, `<span>`) {
		t.Fatalf("connected icon-only item unexpected: %s", connectedIconOnly)
	}
	squareOptional, _ := renderAPI(t, ButtonGroupSurface(GroupProps{Connected: true, Selection: GroupSingleOptional, OuterShape: Square}))
	for _, want := range []string{`data-shape="single"`, `data-selection="optional"`, `data-outer-shape="square"`} {
		if !strings.Contains(squareOptional, want) {
			t.Fatalf("connected group missing %s: %s", want, squareOptional)
		}
	}
	standardSquare, _ := renderAPI(t, GroupItem(GroupItemProps{Label: "Edit", Icon: "edit", Shape: Square}))
	if !strings.Contains(standardSquare, `data-shape="square"`) {
		t.Fatalf("standard square item missing shape: %s", standardSquare)
	}
	standardIconOnly, _ := renderAPI(t, GroupItem(GroupItemProps{Icon: "arrow_back", AriaLabel: "Back", Variant: Tonal}))
	for _, want := range []string{`md-icon-button md-tonal-icon-button`, `data-group-button="0"`, `aria-label="Back"`} {
		if !strings.Contains(standardIconOnly, want) {
			t.Fatalf("standard icon-only item missing %s: %s", want, standardIconOnly)
		}
	}
	stdNone, _ := renderAPI(t, ButtonGroupSurface(GroupProps{}))
	if !strings.Contains(stdNone, `data-control="standard"`) || !strings.Contains(stdNone, `data-shape="none"`) {
		t.Fatalf("standard default group missing none selection: %s", stdNone)
	}
	stdOptional, _ := renderAPI(t, ButtonGroupSurface(GroupProps{Selection: GroupSingleOptional}))
	if !strings.Contains(stdOptional, `data-shape="single"`) || !strings.Contains(stdOptional, `data-selection="optional"`) {
		t.Fatalf("standard optional group unexpected: %s", stdOptional)
	}
	stdMultiple, _ := renderAPI(t, ButtonGroupSurface(GroupProps{Selection: GroupMultiple}))
	if !strings.Contains(stdMultiple, `data-shape="multiple"`) {
		t.Fatalf("standard multiple group unexpected: %s", stdMultiple)
	}
	pressed := true
	stdToggleBtn, _ := renderAPI(t, GroupItem(GroupItemProps{Label: "Bold", Pressed: &pressed}))
	if !strings.Contains(stdToggleBtn, `aria-pressed="true"`) || !strings.Contains(stdToggleBtn, `data-button-toggle`) {
		t.Fatalf("standard toggle button missing aria-pressed: %s", stdToggleBtn)
	}
	stdToggleIcon, _ := renderAPI(t, GroupItem(GroupItemProps{Icon: "format_bold", AriaLabel: "Bold", Variant: Filled, Pressed: &pressed}))
	if !strings.Contains(stdToggleIcon, `md-icon-button md-filled-icon-button`) || !strings.Contains(stdToggleIcon, `aria-pressed="true"`) {
		t.Fatalf("standard toggle icon button unexpected: %s", stdToggleIcon)
	}
	flexItem, _ := renderAPI(t, GroupItem(GroupItemProps{Label: "Save", Resize: GroupItemFlexible}))
	if !strings.Contains(flexItem, `data-group-resize="flexible"`) {
		t.Fatalf("flexible item missing data-group-resize: %s", flexItem)
	}
	fixedItem, _ := renderAPI(t, GroupItem(GroupItemProps{Label: "Skip", Resize: GroupItemFixed}))
	if !strings.Contains(fixedItem, `data-group-resize="fixed"`) {
		t.Fatalf("fixed item missing data-group-resize: %s", fixedItem)
	}
	stdIconWithResize, _ := renderAPI(t, GroupItem(GroupItemProps{Icon: "arrow_back", AriaLabel: "Back", Resize: GroupItemFlexible}))
	if strings.Contains(stdIconWithResize, `data-group-resize`) {
		t.Fatalf("standard icon-only item should not emit data-group-resize: %s", stdIconWithResize)
	}
}
func TestTimePickerRendersItsConfiguredValue(t *testing.T) {
	text, assets := renderAPI(t, TimePicker(TimePickerProps{ID: "alarm", Name: "alarm", Hour: 21, Minute: 45, Format24: true}))
	for _, want := range []string{`value="21:45"`, `data-hour="21"`, `data-minute="45"`, `value="21"`, `value="45"`, `data-ring="inner"`, `--_time-angle:270deg;`} {
		if !strings.Contains(text, want) {
			t.Fatal(want, text)
		}
	}
	if !assets["time"] {
		t.Fatal(assets)
	}
	panel, assets := renderAPI(t, TimePickerPanel(TimePickerProps{ID: "alarm", Name: "alarm", Hour: 21, Minute: 45}))
	for _, want := range []string{`id="alarm-time"`, `name="alarm" value="21:45" data-time-value-input`} {
		if !strings.Contains(panel, want) {
			t.Fatal(want, panel)
		}
	}
	if !assets["time"] || !assets["dialog"] {
		t.Fatal(assets)
	}
}
func TestTimePickerInlineWidth(t *testing.T) {
	for _, test := range []struct {
		width TimePickerWidth
		want  string
	}{{"", "fill"}, {TimePickerHug, "hug"}, {TimePickerFill, "fill"}} {
		props := TimePickerProps{ID: "alarm", Inline: true, Expressive: true, ScrollMode: true, Width: test.width}
		picker, _ := renderAPI(t, TimePicker(props))
		panel, _ := renderAPI(t, TimePickerPanel(props))
		for _, markup := range []string{picker, panel} {
			if !strings.Contains(markup, `data-time-width="`+test.want+`"`) || strings.Count(markup, `data-scroll-fill="true"`) != 2 {
				t.Fatalf("expected inline width %s with two filling fields: %s", test.want, markup)
			}
		}
	}
}
func TestScrollFieldKeepsLabelsAndFormValuesSeparate(t *testing.T) {
	text, _ := renderAPI(t, ScrollField(ScrollFieldProps{ID: "schedule", Name: "schedule", Items: []ScrollFieldOption{
		{Label: "Morning", Value: "shift-a"}, {Label: "Morning", Value: "shift-b"},
	}, Index: 1}))
	for _, want := range []string{`aria-valuetext="Morning"`, `aria-valuenow="2"`, `name="schedule" value="shift-b"`} {
		if !strings.Contains(text, want) {
			t.Fatal(want, text)
		}
	}
}
func TestScrollFieldModeButtonIsSeparateAndCanTargetAPair(t *testing.T) {
	p := ScrollFieldProps{ID: "month", Label: "Month", Options: []string{"Nov", "Dec"}}
	field, _ := renderAPI(t, ScrollField(p))
	if strings.Contains(field, "md-scroll-entry") || strings.Contains(field, "data-scroll-toggle") {
		t.Fatal("plain rotor contains text-entry controls", field)
	}
	p.DirectEntry = true
	field, _ = renderAPI(t, ScrollField(p))
	if !strings.Contains(field, `id="month-scroll-field"`) || !strings.Contains(field, "md-scroll-entry") || strings.Contains(field, "data-scroll-toggle") {
		t.Fatal("typing must be available independently of the mode button", field)
	}
	button, assets := renderAPI(t, ScrollFieldModeButton([]string{"month", "day"}, true, IconButtonProps{}))
	for _, want := range []string{`aria-controls="month-scroll-field day-scroll-field"`, `aria-label="Switch to scrolling"`, `data-scroll-text-entry`} {
		if !strings.Contains(button, want) {
			t.Fatal(want, button)
		}
	}
	if !assets["scroll-field"] {
		t.Fatal(assets)
	}
}
func TestModalAndSheetOwnAccessiblePanelReferences(t *testing.T) {
	text, _ := renderAPI(t, Modal(DialogProps{ID: "delete", Title: "Delete?", Description: "Can be restored."}))
	for _, want := range []string{`id="delete"`, `aria-labelledby="delete-heading"`, `id="delete-heading"`, `aria-describedby="delete-support"`, `id="delete-support"`} {
		if !strings.Contains(text, want) {
			t.Fatal(want, text)
		}
	}
	text, _ = renderAPI(t, Sheet(SheetProps{ID: "details", Title: "Details", Modal: true}))
	for _, want := range []string{`<dialog`, `aria-controls="details-content"`, `id="details-content"`, `aria-labelledby="details-heading"`, `id="details-heading"`} {
		if !strings.Contains(text, want) {
			t.Fatal(want, text)
		}
	}
}
func TestInteractiveCardsKeepNativeSemantics(t *testing.T) {
	text, _ := renderAPI(t, CardLink("/artwork", CardProps{Headline: "Artwork"}))
	if !strings.Contains(text, `href="/artwork"`) {
		t.Fatal(text)
	}
	text, _ = renderAPI(t, CardButton(CardProps{Headline: "Select", Attrs: templ.Attributes{"class": "md-card", "aria-pressed": "false"}}))
	if strings.Contains(text, "<h2") || strings.Contains(text, "<div") || strings.Contains(text, "md-card md-card") {
		t.Fatal(text)
	}
}

func TestCSSProgressRequiresOnlyCommonStyles(t *testing.T) {
	text, assets := renderAPI(t, Progress(ProgressProps{CSSOnly: true, Label: "Loading page"}))
	for _, want := range []string{`class="md-progress-css"`, `role="progressbar"`, `aria-label="Loading page"`, `data-control="indeterminate"`} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %s in %s", want, text)
		}
	}
	if !assets["common"] || assets["progress"] || strings.Contains(text, "<svg") {
		t.Fatalf("CSS progress requested SVG rendering: %v %s", assets, text)
	}
	value := 40.0
	text, assets = renderAPI(t, Progress(ProgressProps{CSSOnly: true, Value: &value}))
	if !assets["progress"] || !strings.Contains(text, `aria-valuenow="40"`) || !strings.Contains(text, "<svg") {
		t.Fatalf("determinate progress lost SVG rendering: %v %s", assets, text)
	}
}

func TestAllComponentFamiliesRenderWithoutCatalog(t *testing.T) {
	date := func(year, month, day int) time.Time {
		return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	}
	cases := []struct {
		name, module string
		component    templ.Component
	}{
		{"icon button", "common", IconButton(IconButtonProps{Label: "Favorite", Icon: "star", Variant: "tonal"})},
		{"chip", "common", Chip(ChipProps{Label: "Landscape", Selected: true, Removable: true})},
		{"floating action", "fab", FAB(FABProps{Label: "Create", Icon: "add"})},
		{"extended action", "fab", FAB(FABProps{Label: "Compose", Icon: "edit", Extended: true})},
		{"split action", "split", SplitButton(SplitButtonProps{ID: "send", Label: "Send", Icon: "send"})},
		{"button group", "button-group", GroupItem(GroupItemProps{Label: "Pause", Icon: "pause", Connected: true, Selected: true})},
		{"segmented control", "segmented", Segment(SegmentProps{Name: "view", Value: "week", Label: "Week", Selected: true})},
		{"tab", "tabs", Tab(TabProps{ID: "tab", PanelID: "panel", Label: "Activity", Content: "label", Selected: true})},
		{"navigation bar", "navigation", NavigationRegion(NavigationProps{ID: "nav", Label: "Main", Kind: "bar"})},
		{"navigation rail", "navigation", NavigationRegion(NavigationProps{ID: "rail", Label: "Main", Kind: "rail"})},
		{"navigation drawer", "navigation", Drawer("drawer", true, "Folders")},
		{"app bar", "appbar", AppBar(AppBarProps{Title: "Courses", Variant: "medium-flexible"})},
		{"toolbar", "toolbar", ToolbarSurface(ToolbarProps{Label: "Formatting"})},
		{"menu", "common", Menu("menu", "Document commands", true)},
		{"fab menu", "fab-menu", FABMenu(FABMenuProps{ID: "create", Label: "Create"})},
		{"carousel", "carousel", CarouselItem(CarouselItemProps{Index: 0, Count: 3, Label: "Collection", ImageSrc: "/painting.webp"})},
		{"search", "search", Search(SearchProps{ID: "search", Label: "Search collection", Disclosure: true})},
		{"snackbar", "messages", SnackbarMessage(SnackbarProps{ID: "notice", Text: "Archived"})},
		{"tooltip", "messages", PlainTooltip("tip", "Archive")},
		{"date picker", "date", DatePicker(DatePickerProps{ID: "date", Name: "visit_date", Value: date(2024, 2, 29), Today: date(2024, 2, 28)})},
		{"select", "common", Field(FieldProps{TextFieldProps: TextFieldProps{ID: "choice", Label: "Choose", Name: "choice"}, Kind: "select", Options: []Option{{Value: "one", Label: "One"}}})},
		{"autocomplete", "common", Field(FieldProps{TextFieldProps: TextFieldProps{ID: "find", Label: "Find", Name: "find"}, Kind: "autocomplete", Options: []Option{{Value: "one", Label: "One"}}})},
		{"divider", "common", Divider("middle", nil)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			text, assets := renderAPI(t, tc.component)
			if !assets[tc.module] {
				t.Fatal("missing module", tc.module, assets)
			}
			if strings.Contains(text, "data-component-state") || strings.Contains(text, "data-component-case") {
				t.Fatal("playground state in component", text)
			}
		})
	}
}
func TestDatePickerUsesCivilDatesAcrossYearsAndLeapDays(t *testing.T) {
	value := time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC)
	end := value.AddDate(0, 0, 2)
	p := DatePickerProps{ID: "booking", Name: "start", EndName: "end", Value: value, End: end, Today: value, Range: true}
	text, _ := renderAPI(t, DatePicker(p))
	for _, want := range []string{`name="start"`, `name="end"`, `value="2024-02-29"`, `value="2024-03-02"`, `data-month="2024-02"`, `data-date="2024-02-29"`} {
		if !strings.Contains(text, want) {
			t.Fatal(want, text)
		}
	}
	rows := p.Rows(value)
	if len(rows) != 5 || rows[0][0].ISO != "2024-01-28" || rows[4][6].ISO != "2024-03-02" {
		t.Fatal(rows)
	}
	for _, row := range rows {
		for _, day := range row {
			if day.ISO == "2024-02-29" && (!day.Today || !day.Start || !day.Selected) {
				t.Fatal(day)
			}
		}
	}
}

func TestDatePickerRendersInitialCalendarHeight(t *testing.T) {
	for _, tc := range []struct {
		month string
		rows  string
	}{{"2026-02-01", "4"}, {"2026-10-01", "5"}, {"2026-05-01", "6"}} {
		t.Run(tc.month, func(t *testing.T) {
			month, err := time.Parse("2006-01-02", tc.month)
			if err != nil {
				t.Fatal(err)
			}
			text, _ := renderAPI(t, DatePicker(DatePickerProps{
				ID: "calendar", Variant: "docked", Inline: true, Month: month,
				PanelAttrs: templ.Attributes{"style": "color:inherit"},
			}))
			if !strings.Contains(text, `style="color:inherit;--_date-rows:`+tc.rows+`"`) {
				t.Fatal("missing initial row count or consumer style", text)
			}
		})
	}
}

func TestConsumerChipAndSelectNeedNoPlaygroundAttributes(t *testing.T) {
	chip, _ := renderAPI(t, Chip(ChipProps{Label: "Saved", Variant: "filter"}))
	if !strings.Contains(chip, `data-family="chip"`) || !strings.Contains(chip, `data-chip-select`) {
		t.Fatal(chip)
	}
	selectHTML, _ := renderAPI(t, SelectField(SelectProps{ID: "platform", Name: "context.Platform", Label: "Platform", Value: "web", Options: []Option{{Value: "web", Label: "Web browser"}, {Value: "ios", Label: "iOS"}, {Value: "android", Label: "Android"}}}))
	for _, want := range []string{`name="context.Platform"`, `data-field-display>Web browser`, `data-field-value="web"`, `aria-controls="platform-options"`} {
		if !strings.Contains(selectHTML, want) {
			t.Fatal(want, selectHTML)
		}
	}
	if strings.Count(selectHTML, `name="context.Platform"`) != 1 || !strings.Contains(selectHTML, `<option value="web" selected>`) {
		t.Fatal("native selection must be the only submitted value", selectHTML)
	}
	if strings.Contains(selectHTML, "md-field-menu-divider") || strings.Contains(selectHTML, "data-component-state") {
		t.Fatal(selectHTML)
	}
	field, _ := renderAPI(t, Field(FieldProps{TextFieldProps: TextFieldProps{ID: "result", Name: "result", Value: "web", Label: "Platform", Invalid: true, Supporting: "Choose a platform."}, Kind: "select", Options: []Option{{Value: "web", Label: "Web browser"}}}))
	for _, want := range []string{`value="Web browser"`, `name="result" value="web"`, `Choose a platform.`} {
		if !strings.Contains(field, want) {
			t.Fatal(want, field)
		}
	}
	if strings.Contains(field, "Enter a valid value.") {
		t.Fatal(field)
	}
}

func TestModalCanUseItsContentRegionAsANativeForm(t *testing.T) {
	text, _ := renderAPI(t, Modal(DialogProps{ID: "download", Title: "Download", FormAttrs: templ.Attributes{"id": "export-form", "action": "/export", "method": "get"}, Actions: Action(ButtonProps{Type: "submit", Attrs: templ.Attributes{"form": "export-form"}})}))
	tree, err := html.Parse(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	forms := 0
	var visit func(*html.Node)
	visit = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "form" {
			a := map[string]string{}
			for _, v := range n.Attr {
				a[v.Key] = v.Val
			}
			if a["id"] == "export-form" && a["class"] == "md-dialog-content" && a["action"] == "/export" && a["method"] == "get" {
				forms++
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	visit(tree)
	if forms != 1 || !strings.Contains(text, `form="export-form"`) {
		t.Fatal(text)
	}
}

func TestChipAndGroupConditionalContent(t *testing.T) {
	for _, component := range []templ.Component{
		Chip(ChipProps{Label: "Painting", Variant: "filter"}),
		Chip(ChipProps{Label: "Maya", Variant: "input", Avatar: "M"}),
		GroupItem(GroupItemProps{Label: "Play", Connected: true, Icon: "play_arrow"}),
	} {
		text, _ := renderAPI(t, component)
		if strings.Contains(text, "else") {
			t.Fatalf("conditional rendered as content: %s", text)
		}
	}
	text, _ := renderAPI(t, Chip(ChipProps{Label: "Maya", Variant: "input", Avatar: "M", Icon: "star"}))
	if strings.Contains(text, `data-slot="leading-icon"`) {
		t.Fatalf("avatar and leading icon both rendered: %s", text)
	}
}

func TestMenuAndBadgePreserveBaseClassesForConsumers(t *testing.T) {
	for _, component := range []templ.Component{
		MenuItem(templ.Attributes{"class": "consumer"}, "Save", nil, nil),
		Badge("small", "", templ.Attributes{"class": "consumer"}),
	} {
		text, _ := renderAPI(t, component)
		if !strings.Contains(text, `class="md-`) || !strings.Contains(text, ` consumer"`) {
			t.Fatal(text)
		}
	}
}

func TestBottomSheetHeightAnchorsAreExplicitAndFullHeightIsOptional(t *testing.T) {
	for _, full := range []bool{false, true} {
		text, _ := renderAPI(t, Sheet(SheetProps{ID: "routes", Title: "Routes", Modal: true, AllowFullHeight: full}))
		if !strings.Contains(text, `data-sheet-size="default"`) {
			t.Fatal(text)
		}
		if strings.Contains(text, `data-sheet-allow-full`) != full {
			t.Fatal(text)
		}
	}
	text, _ := renderAPI(t, Sheet(SheetProps{ID: "routes", Title: "Routes", Modal: true, Minimized: true}))
	if !strings.Contains(text, `data-sheet-size="minimized"`) || !strings.Contains(text, `aria-label="Restore sheet"`) {
		t.Fatal(text)
	}
}

func TestRailCompositionOwnsFABAndNestedDependencies(t *testing.T) {
	for _, variant := range []string{"collapsed", "expanded"} {
		text, assets := renderAPI(t, NavigationRail(RailProps{NavigationProps: NavigationProps{Label: "Mail", Variant: variant}, Menu: true, FAB: &FABProps{Label: "Compose", Icon: "edit"}}))
		for _, module := range []string{"navigation", "fab", "common"} {
			if !assets[module] {
				t.Fatalf("%s missing %s", variant, module)
			}
		}
		for _, part := range []string{"md-nav-fab", "data-navigation-expand", "<span>Compose</span>", "md-nav-items"} {
			if !strings.Contains(text, part) {
				t.Fatalf("%s missing %s", variant, part)
			}
		}
	}
}

func TestCalendarLabelsRemainReplaceableThroughPublicAPI(t *testing.T) {
	previous := DateWeekdays
	DateWeekdays = append([]string(nil), previous...)
	DateWeekdays[0] = "Custom Sunday"
	t.Cleanup(func() { DateWeekdays = previous })
	markup, _ := renderAPI(t, DatePicker(DatePickerProps{Inline: true}))
	if !strings.Contains(markup, `aria-label="Custom Sunday"`) {
		t.Fatal("calendar ignored replacement of public weekday labels")
	}
}

func TestExpressiveTextFieldAndFieldPublicAPIDefaultsAndSemantics(t *testing.T) {
	plain, _ := renderAPI(t, TextField(TextFieldProps{ID: "name", Label: "Name", Value: "Alex"}))
	for _, want := range []string{`class="md-filled-text-field"`, `data-populated="true"`, `md-icon-button md-standard-icon-button md-field-clear`, `data-field-clear`, `aria-label="Clear Name"`} {
		if !strings.Contains(plain, want) {
			t.Fatalf("default TextField missing %s: %s", want, plain)
		}
	}
	for _, reject := range []string{`data-control="baseline"`, `md-field-outline`, `tabindex="-1"`} {
		if strings.Contains(plain, reject) {
			t.Fatalf("default TextField should not contain %s: %s", reject, plain)
		}
	}

	outlined, _ := renderAPI(t, TextField(TextFieldProps{ID: "city", Label: "City", Outlined: true, NoClear: true}))
	if !strings.Contains(outlined, `class="md-outlined-text-field"`) || strings.Contains(outlined, `md-field-outline`) || strings.Contains(outlined, `data-field-clear`) {
		t.Fatalf("expressive outlined opt-out unexpected: %s", outlined)
	}

	baseline, _ := renderAPI(t, TextField(TextFieldProps{ID: "old", Label: "Legacy", Outlined: true, Style: "baseline"}))
	if !strings.Contains(baseline, `data-control="baseline"`) || !strings.Contains(baseline, `md-field-outline`) || strings.Contains(baseline, `data-field-clear`) {
		t.Fatalf("baseline outlined TextField unexpected: %s", baseline)
	}

	invalidTF, _ := renderAPI(t, TextField(TextFieldProps{ID: "addr", Label: "Address", Value: "Bad", Invalid: true, Supporting: "Enter a valid address."}))
	for _, want := range []string{`role="img" aria-label="Error"`, `role="alert"`, `Enter a valid address.`} {
		if !strings.Contains(invalidTF, want) {
			t.Fatalf("invalid TextField missing %s: %s", want, invalidTF)
		}
	}
	if strings.Contains(invalidTF, `data-field-clear`) {
		t.Fatalf("invalid TextField should show error icon instead of Clear: %s", invalidTF)
	}

	leadBtn := IconButton(IconButtonProps{Label: "Search", Icon: "search"})
	invalidField, _ := renderAPI(t, Field(FieldProps{TextFieldProps: TextFieldProps{ID: "email", Label: "Email", Value: "x", Invalid: true, Supporting: "Enter a valid email.", Leading: leadBtn}}))
	for _, want := range []string{`aria-label="Search"`, `role="img" aria-label="Error"`, `role="alert"`, `Enter a valid email.`} {
		if !strings.Contains(invalidField, want) {
			t.Fatalf("Field missing %s: %s", want, invalidField)
		}
	}
	if strings.Contains(invalidField, `data-slot="leading-icon" aria-hidden="true"`) {
		t.Fatalf("interactive Leading slot must not be wrapped in aria-hidden: %s", invalidField)
	}
	if strings.Index(invalidField, `aria-label="Search"`) > strings.Index(invalidField, `<input `) {
		t.Fatalf("Leading icon button must precede input in DOM tab order: %s", invalidField)
	}

	noSupport, _ := renderAPI(t, Field(FieldProps{TextFieldProps: TextFieldProps{ID: "clean", Label: "Clean"}}))
	if strings.Contains(noSupport, `data-slot="supporting-text"`) || strings.Contains(noSupport, `aria-describedby`) {
		t.Fatalf("Field without supporting text should omit empty supporting element: %s", noSupport)
	}

	legacyFilledTF, _ := renderAPI(t, TextField(TextFieldProps{ID: "legacy-tf", Label: "Legacy", Filled: true}))
	if !strings.Contains(legacyFilledTF, `class="md-filled-text-field"`) {
		t.Fatalf("Filled:true TextField must remain source-compatible: %s", legacyFilledTF)
	}
	legacyFilledField, _ := renderAPI(t, Field(FieldProps{TextFieldProps: TextFieldProps{ID: "legacy-f", Label: "Legacy", Filled: true}}))
	if !strings.Contains(legacyFilledField, `class="md-filled-text-field"`) {
		t.Fatalf("Filled:true Field must remain source-compatible: %s", legacyFilledField)
	}

	baselineInvalidField, _ := renderAPI(t, Field(FieldProps{Kind: "text", TextFieldProps: TextFieldProps{ID: "base-err", Label: "Legacy", Style: "baseline", Invalid: true, Supporting: "Invalid."}}))
	if !strings.Contains(baselineInvalidField, `role="img" aria-label="Error"`) {
		t.Fatalf("invalid baseline Field must emit error icon: %s", baselineInvalidField)
	}

	trailBtn := IconButton(IconButtonProps{Label: "Show password", Icon: "visibility"})
	invalidWithTrailingTF, _ := renderAPI(t, TextField(TextFieldProps{ID: "pw-tf", Label: "Password", Invalid: true, Trailing: trailBtn}))
	for _, want := range []string{`role="img" aria-label="Error"`, `aria-label="Show password"`} {
		if !strings.Contains(invalidWithTrailingTF, want) {
			t.Fatalf("invalid TextField with custom trailing missing %s: %s", want, invalidWithTrailingTF)
		}
	}
	invalidWithTrailingField, _ := renderAPI(t, Field(FieldProps{Kind: "text", TextFieldProps: TextFieldProps{ID: "pw-f", Label: "Password", Invalid: true, Trailing: trailBtn}}))
	for _, want := range []string{`role="img" aria-label="Error"`, `aria-label="Show password"`} {
		if !strings.Contains(invalidWithTrailingField, want) {
			t.Fatalf("invalid Field with custom trailing missing %s: %s", want, invalidWithTrailingField)
		}
	}

	strippedHelp, _ := renderAPI(t, Field(FieldProps{
		Kind: "text", Prefix: "$", Suffix: "/kg",
		TextFieldProps: TextFieldProps{ID: "price", Label: "Price", InputAttrs: templ.Attributes{"aria-describedby": "price-prefix price-suffix price-help"}},
	}))
	if strings.Contains(strippedHelp, `price-help`) || !strings.Contains(strippedHelp, `aria-describedby="price-prefix price-suffix"`) {
		t.Fatalf("Field without supporting must strip absent -help while preserving affixes: %s", strippedHelp)
	}

	defaultSelect, _ := renderAPI(t, Field(FieldProps{Kind: "select", TextFieldProps: TextFieldProps{ID: "sel", Label: "Pick"}}))
	if !strings.Contains(defaultSelect, `class="md-outlined-select"`) || !strings.Contains(defaultSelect, `md-field-outline`) {
		t.Fatalf("zero-value select Field must remain outlined: %s", defaultSelect)
	}
	defaultAuto, _ := renderAPI(t, Field(FieldProps{Kind: "autocomplete", TextFieldProps: TextFieldProps{ID: "ac", Label: "Find"}}))
	if !strings.Contains(defaultAuto, `class="md-outlined-autocomplete"`) || !strings.Contains(defaultAuto, `md-field-outline`) {
		t.Fatalf("zero-value autocomplete Field must remain outlined: %s", defaultAuto)
	}
	filledSelect, _ := renderAPI(t, Field(FieldProps{Kind: "select", TextFieldProps: TextFieldProps{ID: "sel-f", Label: "Pick", Filled: true}}))
	if !strings.Contains(filledSelect, `class="md-filled-select"`) {
		t.Fatalf("Filled:true select Field must render filled: %s", filledSelect)
	}
}

func TestDatePickerFieldsKeepBaselineOutlineContract(t *testing.T) {
	markup, _ := renderAPI(t, DatePicker(DatePickerProps{ID: "d", Range: true}))
	if got := strings.Count(markup, `class="md-outlined-text-field" data-control="baseline"`); got != 4 {
		t.Fatalf("expected 4 baseline outlined date fields (2 entry + 2 panel), got %d: %s", got, markup)
	}
}

func TestChipSetAndSingleSelectRadioSemantics(t *testing.T) {
	children := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if err := Chip(ChipProps{Label: "Small", Selected: true}).Render(ctx, w); err != nil {
			return err
		}
		return Chip(ChipProps{Label: "Large"}).Render(ctx, w)
	})
	ctx := templ.WithChildren(context.Background(), children)
	var out bytes.Buffer
	if err := ChipSet(ChipSetProps{Label: "Size", SingleSelect: true}).Render(ctx, &out); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	for _, want := range []string{`class="md-chip-set"`, `data-chip-set`, `role="radiogroup"`, `aria-label="Size"`, `role="radio"`, `aria-checked="true"`, `aria-checked="false"`, `type="radio"`, `name="chip-set-size"`} {
		if !strings.Contains(text, want) {
			t.Fatalf("single-select ChipSet missing %s: %s", want, text)
		}
	}
	if strings.Contains(text, `aria-pressed`) || strings.Contains(text, `type="checkbox"`) {
		t.Fatalf("ordinary children inside single-select ChipSet must inherit radio semantics in both enhanced and noscript markup: %s", text)
	}
}
