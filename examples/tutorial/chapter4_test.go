package tutorial

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rohanthewiz/grmob/comps"
	"github.com/rohanthewiz/grmob/core"
	"github.com/rohanthewiz/grmob/grmobtest"
	"github.com/rohanthewiz/grmob/permission"
)

// Chapter 4 demo-liveness tests. The widget lessons are all synchronous —
// every change rides a dispatched callback — so no waiting primitive is
// needed; what is new is structural addressing for clickable *rows*: ListRow
// and the Accordion header register OnClick on a container, not a Button, so
// the tap helper's label lookup can't reach them.

// tapRow dispatches the click of the outermost clickable non-Button node
// whose subtree contains sub — a ListRow, an accordion header. It is
// openLesson's finder generalized to substring matching, because row titles
// here sit next to Sprintf-assembled captions the exact matcher would miss.
func tapRow(t *testing.T, app *grmobtest.Driver, sub string) {
	t.Helper()
	n := grmobtest.Find(app.Tree(), func(n *node) bool {
		_, clickable := n.Props["onClick"].(string)
		return clickable && n.Type != "Button" && hasTextContaining(n, sub)
	})
	if n == nil {
		t.Fatalf("no tappable row containing %q", sub)
	}
	app.Manager().DispatchCallback(n.Props["onClick"].(string))
}

// --- 4.1 Buttons ----------------------------------------------------------

func TestButtonDemoAxesDisableDispatch(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Buttons: two axes")

	// The preview button is live: taps land and are counted.
	app.Tap("Save changes")
	app.Tap("Save changes")
	cur := app.Tree()
	if !hasTextContaining(cur, "taps landed: 2") {
		t.Fatal("both taps on the preview button should land")
	}
	// With both axes at zero the printed literal must not name them — the
	// zero-value-contributes-nothing claim, checked against the demo's own
	// code block (the static intro block names Error/Outlined, never these).
	if hasTextContaining(cur, "comps.VariantWarning") ||
		hasTextContaining(cur, "comps.EmphasisGhost") {
		t.Fatal("the printed literal should omit zero-value axes")
	}

	// Moving the knobs rewrites the printed literal.
	app.Tap("Warning")
	app.Tap("Ghost")
	cur = app.Tree()
	if !hasTextContaining(cur, "comps.VariantWarning") {
		t.Fatal("selecting the Warning variant should print Variant in the literal")
	}
	if !hasTextContaining(cur, "comps.EmphasisGhost") {
		t.Fatal("selecting Ghost emphasis should print Emphasis in the literal")
	}

	// Disabling keeps the handler registered but swaps it for a no-op, so a
	// dispatched tap (the racing-tap window) must not count.
	toggleCheckbox(t, app, 0, true) // 0: Disabled, 1: Full width
	if !hasTextContaining(app.Tree(), "Disabled: true") {
		t.Fatal("the printed literal should show Disabled: true")
	}
	app.Tap("Save changes")
	if !hasTextContaining(app.Tree(), "taps landed: 2") {
		t.Fatal("a tap dispatched to a disabled button must not land")
	}
	grmobtest.NoConcerns(t)
}

// --- 4.2 Badges, chips & segments -----------------------------------------

func TestPillsDemoBadgeAndChipSelection(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Badges, chips & segments")

	// The badge renders the status the segmented control selects. Badge text
	// is a Text node; the segments are Buttons — hasText only sees the badge.
	cur := app.Tree()
	if !grmobtest.HasText(cur, "Draft") {
		t.Fatal("the badge should open on Draft")
	}
	app.Tap("Live")
	cur = app.Tree()
	if !grmobtest.HasText(cur, "Live") {
		t.Fatal("selecting Live should re-render the badge with it")
	}
	if grmobtest.HasText(cur, "Draft") {
		t.Fatal("the old badge text should be gone after the selection moves")
	}

	// Chips are a controlled multi-select over one map: taps toggle keys, and
	// the summary caption derives from the same map in topic order.
	if !hasTextContaining(cur, "nothing picked") {
		t.Fatal("the chip group should open with nothing picked")
	}
	app.Tap("generics")
	app.Tap("testing")
	if !hasTextContaining(app.Tree(), "picked: generics · testing") {
		t.Fatal("both picked topics should be summarized, in topic order")
	}
	app.Tap("generics")
	cur = app.Tree()
	if !hasTextContaining(cur, "picked: testing") || hasTextContaining(cur, "generics ·") {
		t.Fatal("re-tapping a picked chip should remove it from the map")
	}
	grmobtest.NoConcerns(t)
}

// The tab-strip arrangement on the same panel: the same SegmentedControl, two
// roles, and a state that comes out as the other ARIA attribute.
//
// The announcement is the whole lesson, so the announcement is what is
// checked, not just that the caption moved. Both halves matter and they fail
// separately — a strip that lost its roles still switches panes, and a strip
// that kept them but stopped stating the unselected tabs still announces the
// live one.
func TestPillsDemoTabStripArrangementAnnouncesEveryTab(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Badges, chips & segments")

	if !hasTextContaining(app.Tree(), "showing: Sermons") {
		t.Fatal("the tab strip should open on its first pane")
	}
	app.Tap("Articles")
	if !hasTextContaining(app.Tree(), "showing: Articles") {
		t.Fatal("tapping a tab should move the pane")
	}

	// A Chip renders as a Button carrying its caption in the label prop, not
	// as a Text child, so the tabs are found by that prop rather than by text.
	on, off := 0, 0
	for _, n := range grmobtest.FindAll(app.Tree(), func(n *node) bool {
		return n.Type == "Button" && n.Style != nil && n.Style.AccessibilityRole == "tab"
	}) {
		switch n.Style.AccessibilitySelected {
		case "true":
			on++
		case "false":
			off++
		default:
			t.Fatalf("a tab says nothing about its state (%q); an unselected tab has to "+
				"say so, not go quiet", n.Style.AccessibilitySelected)
		}
	}
	if on != 1 || off != 2 {
		t.Fatalf("tabs announced: %d selected, %d unselected — want 1 and 2", on, off)
	}
	grmobtest.NoConcerns(t)
}

// --- 4.3 ListRow & Avatar --------------------------------------------------

func TestListRowDemoControlledSelection(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "ListRow & Avatar")

	cur := app.Tree()
	if !hasTextContaining(cur, "No row selected") {
		t.Fatal("the roster should open with no selection")
	}
	// The Leading Avatar derives initials from the name (first word, last
	// word) — "June Gopher" must show as a JG disc.
	if !grmobtest.HasText(cur, "JG") {
		t.Fatal("June Gopher's avatar should render derived JG initials")
	}

	tapRow(t, app, "June Gopher")
	if !hasTextContaining(app.Tree(), "Selected: June Gopher") {
		t.Fatal("tapping a row should select it")
	}
	// Selection is single: choosing another row moves it, no unselect needed.
	tapRow(t, app, "Rex Burrows")
	cur = app.Tree()
	if !hasTextContaining(cur, "Selected: Rex Burrows") {
		t.Fatal("tapping another row should move the selection")
	}
	if hasTextContaining(cur, "Selected: June Gopher") {
		t.Fatal("the previous selection should be gone")
	}
	// Re-tapping the selected row clears — the toggle in the row's OnTap.
	tapRow(t, app, "Rex Burrows")
	if !hasTextContaining(app.Tree(), "No row selected") {
		t.Fatal("re-tapping the selected row should clear the selection")
	}
	grmobtest.NoConcerns(t)
}

// The roster is a listbox, and every row in it answers.
//
// The pairing is the subject, as it is for the outline below: an `option` is
// owned by a `listbox`, so the two halves are set in different places by
// different people — the caller roles the container, the widget states the
// row — and either alone is a role naming a structure that is not there.
//
// Both values are asserted, not just the chosen row's. A listbox in which only
// the selection answers announces the rest as plain rows, which is the exact
// failure core.SelectedOff exists to prevent one widget over.
func TestListRowDemoAnnouncesItsSelectionAsAState(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "ListRow & Avatar")

	tapRow(t, app, "June Gopher")
	cur := app.Tree()

	box := grmobtest.Find(cur, func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityRole == "listbox"
	})
	if box == nil {
		t.Fatal("no role=listbox in the tree — every option under the roster is an orphan, " +
			"and an orphan option is the structure-that-is-not-there failure")
	}

	options := grmobtest.FindAll(box, func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityRole == "option"
	})
	if len(options) != len(teamMembers) {
		t.Fatalf("%d options under the listbox, want %d", len(options), len(teamMembers))
	}

	on, off := 0, 0
	for i, n := range options {
		switch n.Style.AccessibilitySelected {
		case "true":
			on++
		case "false":
			off++
		default:
			t.Errorf("option %d states %q — an option that says nothing is announced as one "+
				"that cannot be chosen", i, n.Style.AccessibilitySelected)
		}
		// The name must have stopped moving: the state lives in the state now.
		if strings.Contains(n.Style.AccessibilityLabel, ", selected") {
			t.Errorf("option %d still spells the state into its name (%q) — that is the "+
				"fallback for a row with no role to carry it", i, n.Style.AccessibilityLabel)
		}
	}
	if on != 1 {
		t.Errorf("%d options are selected, want exactly 1", on)
	}
	if off != len(teamMembers)-1 {
		t.Errorf("%d options say they are unselected, want %d — the quiet ones read as "+
			"furniture beside the chosen row", off, len(teamMembers)-1)
	}

	grmobtest.NoConcerns(t)
}

// A flattened tree announces its depths, and the list around it owns them.
//
// core.Style.AccessibilityNestingLevel had no consumer anywhere in the
// framework until ListRow.NestingLevel: it was exported by both web targets
// and exercised only by their own unit tests. This is the first nested list,
// and it is the shape the field exists for — six rows that are siblings in the
// markup, because a list is a flat run of children, carrying a nesting that
// has nowhere else to live.
//
// The pairing is what the test is really for. A listitem is owned by a list,
// so the two halves are set in different places by different people — the
// widget states the depth, the caller states the container — and either alone
// is a role naming a structure that is not there.
func TestOutlineDemoStatesItsDepths(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "ListRow & Avatar")
	cur := app.Tree()

	list := grmobtest.Find(cur, func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityRole == "list"
	})
	if list == nil {
		t.Fatal("no role=list in the tree — every listitem under the demo is an orphan")
	}

	items := grmobtest.FindAll(list, func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityRole == "listitem"
	})
	if len(items) != len(canonOutline) {
		t.Fatalf("%d listitems under the list, want %d", len(items), len(canonOutline))
	}
	for i, n := range items {
		if got := n.Style.AccessibilityNestingLevel; got != canonOutline[i].depth {
			t.Errorf("row %d (%s): depth = %d, want %d",
				i, canonOutline[i].title, got, canonOutline[i].depth)
		}
	}

	// Three distinct depths, or the demo is an indent with a constant beside
	// it and would keep passing if every row said 1.
	seen := map[int]bool{}
	for _, n := range items {
		seen[n.Style.AccessibilityNestingLevel] = true
	}
	if len(seen) < 3 {
		t.Errorf("the outline spans %d depths, want at least 3 — a flat list states nothing "+
			"aria-level was added for", len(seen))
	}

	// The pixels half. indentBy is one core.PaddingLeft now, where it used to
	// be a whole EdgeInsets through UseStyle — which replaced all four sides,
	// so the helper also owned the top, bottom and right, in numbers copied
	// out of the theme that a theme edit would never reach.
	//
	// The baseline is the same lesson's other ListRow demo: the listbox rows
	// above, which are the same widget with no inset prop on them. Comparing
	// against those and not against literals is the whole point — a test that
	// spelled the theme's numbers would be the third copy of the thing the
	// conversion removed, and it would keep passing if indentBy went back to
	// hardcoding them.
	plain := grmobtest.FindAll(cur, func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityRole == "option"
	})
	if len(plain) == 0 {
		t.Fatal("no un-indented ListRow on the lesson to measure the indent against")
	}
	base := plain[0].Style.Padding
	if base.Left == 0 || base.Top == 0 {
		t.Fatalf("the baseline row carries no padding to compare against: %+v", base)
	}

	for i, n := range items {
		p := n.Style.Padding
		if want := 16 * canonOutline[i].depth; p.Left != want {
			t.Errorf("row %d (%s): left inset = %d, want %d",
				i, canonOutline[i].title, p.Left, want)
		}
		if p.Top != base.Top || p.Bottom != base.Bottom || p.Right != base.Right {
			t.Errorf("row %d (%s): the indent changed sides it does not own — %+v, "+
				"want top/bottom/right from the widget's own base %+v",
				i, canonOutline[i].title, p, base)
		}
	}

	grmobtest.NoConcerns(t)
}

// --- 4.4 Accordion ----------------------------------------------------------

func TestAccordionDemoTogglesContent(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Accordion: the stateful widget")

	// InitiallyExpanded seeds only the first accordion open; the others'
	// answers must not be in the tree at all while collapsed.
	cur := app.Tree()
	if !hasTextContaining(cur, "one and only hook user") {
		t.Fatal("the first accordion should open expanded")
	}
	if hasTextContaining(cur, "reads its neighbor's bool") {
		t.Fatal("a collapsed accordion's content should not render")
	}

	tapRow(t, app, "Why not wrap one in core.If?")
	if !hasTextContaining(app.Tree(), "reads its neighbor's bool") {
		t.Fatal("tapping a collapsed header should expand its content")
	}
	tapRow(t, app, "Where does the open state live?")
	if hasTextContaining(app.Tree(), "one and only hook user") {
		t.Fatal("tapping an expanded header should collapse its content")
	}
	grmobtest.NoConcerns(t)
}

// --- 4.5 Tabs ---------------------------------------------------------------

func TestTabsDemoSwitchesPagesAndKeepsState(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Tabs & the wire contract")

	// Unlike TabView (where every page is a child), the hand-rolled Match
	// puts only the selected page in the tree.
	cur := app.Tree()
	if !hasTextContaining(cur, "Pages are plain views") {
		t.Fatal("the demo should open on the Info page")
	}
	if hasTextContaining(cur, "gopher quota used") {
		t.Fatal("unselected pages should not be in the tree")
	}

	app.Tap("Stats")
	cur = app.Tree()
	if !hasTextContaining(cur, "gopher quota used") {
		t.Fatal("selecting Stats should switch the page")
	}
	if hasTextContaining(cur, "Pages are plain views") {
		t.Fatal("the Info page should leave the tree when deselected")
	}

	// The Settings checkbox writes a slot declared above the page switch, so
	// its value must survive the page being unmounted and remounted.
	app.Tap("Settings")
	toggleCheckbox(t, app, 0, true)
	if !hasTextContaining(app.Tree(), "email notifications: ON") {
		t.Fatal("toggling the Settings checkbox should flip its caption")
	}
	app.Tap("Info")
	app.Tap("Settings")
	if !hasTextContaining(app.Tree(), "email notifications: ON") {
		t.Fatal("page state declared above the switch should survive switching away and back")
	}
	grmobtest.NoConcerns(t)
}

// The half of 4.5 that has no visible effect and is the reason the lesson
// spends a paragraph on it: a hand-assembled strip states the relationship
// core.TabView writes from the node type. The strip and the region it switches
// are siblings drawn identically whether or not either end has been stated, so
// the style is the only place this exists.
func TestTabsDemoWiresTheStripToItsPanel(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Tabs & the wire contract")
	cur := app.Tree()

	// The region, named for whichever page is showing.
	panel := grmobtest.Find(cur, func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityID == tabDemoPanelID
	})
	if panel == nil {
		t.Fatalf("no element carries %q, so every segment's aria-controls dangles",
			tabDemoPanelID)
	}
	if panel.Style.AccessibilityLabel != "Info" {
		t.Errorf("panel name = %q, want the showing page's", panel.Style.AccessibilityLabel)
	}

	// The strip claims its children are tabs...
	if grmobtest.Find(cur, roleIs("tablist")) == nil {
		t.Error("the SegmentedControl row is not a tablist, so its chips announce as a " +
			"row of toggle buttons")
	}
	// ...and every one of them points at the one region. One id for three
	// tabs is right rather than lazy: there is a single region whose contents
	// change, so a per-tab id would name two regions that do not exist.
	tabs := grmobtest.FindAll(cur, roleIs("tab"))
	if len(tabs) != len(tabPageLabels) {
		t.Fatalf("found %d tabs, want %d", len(tabs), len(tabPageLabels))
	}
	for i, tab := range tabs {
		if got := tab.Style.AccessibilityControls; got != tabDemoPanelID {
			t.Errorf("tab %d controls %q, want %q", i, got, tabDemoPanelID)
		}
	}

	// The name follows the selection, so a reader arriving through the
	// relationship is told where it landed.
	app.Tap("Stats")
	panel = grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityID == tabDemoPanelID
	})
	if panel == nil || panel.Style.AccessibilityLabel != "Stats" {
		t.Error("the panel's name did not follow the tab")
	}
	grmobtest.NoConcerns(t)
}

// --- 4.6 Collections --------------------------------------------------------

// The banded demo: a Header override placing a comps.CollapseBand.
//
// The lesson is the first thing in the repository that uses CollapseBand at
// all — its only readers were its own tests, which is a slightly bigger hole
// than an unused widget usually is, because its second field (ControlStyle)
// exists to answer a question that only arises when somebody assembles a real
// custom band. So this test is about the assembly rather than about the
// control: the widget's own tests already say what a CollapseBand builds.
//
// Three claims, and each is a different half of the division GroupedList draws
// between the widget and a Header override:
//
//	the run hides                   the widget's half, which reaches past the
//	                                override — the rows are withheld by
//	                                Collapse.hides, not by anything here
//	the control toggles it          the override's half, wired to the *same*
//	                                Collapse, so the chevron and the run
//	                                cannot disagree
//	the count sits outside it       the caller's own chrome, in a row the
//	                                caller laid out
func TestTheBandedDemoCollapsesUnderItsOwnHeader(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Collections: GroupedList & DataTable")

	// Every month starts shut, so a title that appears in no other demo on
	// the page is the address for "the banded list's rows".
	//
	// "A Lamp on a Stand" is in January 2026, which the paged demo above
	// reaches only after two Load more taps and the table only on its last
	// page — so before either is touched, its presence is this list's alone.
	cur := app.Tree()
	if grmobtest.HasText(cur, "A Lamp on a Stand") {
		t.Fatal("the banded demo should open with every month shut")
	}

	band := findBand(cur, "January 2026")
	if band == nil {
		t.Fatal("no button for the January band — a shut run must still have a " +
			"control announcing it, or the rows are gone with no way back")
	}
	if got := band.Style.AccessibilityExpanded; got != "false" {
		t.Fatalf("the shut band announces AccessibilityExpanded %q, want "+
			"\"false\" — the state has to be restated on every pass, so the two "+
			"silent readings (unset, and set to the other value) must not be "+
			"reachable here", got)
	}

	// The badge is the caller's own and lives outside the control, because a
	// reader does not descend into a button: a count put inside it would stop
	// being announced and would join the button's name if it were.
	if grmobtest.HasText(band, "2") {
		t.Fatal("the group's count is inside the button, where it is not announced")
	}
	if !grmobtest.HasText(cur, "2") {
		t.Fatal("the January badge is not in the tree at all")
	}

	// The override's control and the widget's row hiding answer to one state.
	app.Manager().DispatchCallback(band.Props["onClick"].(string))
	cur = app.Tree()
	if !grmobtest.HasText(cur, "A Lamp on a Stand") {
		t.Fatal("tapping the band did not bring its run back")
	}
	reopened := findBand(cur, "January 2026")
	if reopened == nil {
		t.Fatal("the band lost its control on the way to being open")
	}
	if got := reopened.Style.AccessibilityExpanded; got != "true" {
		t.Fatalf("the open band announces AccessibilityExpanded %q, want \"true\"", got)
	}

	// And back, which is the assertion that a toggle is a toggle rather than a
	// one-way reveal — the demo clones the set on every press.
	app.Manager().DispatchCallback(reopened.Props["onClick"].(string))
	if grmobtest.HasText(app.Tree(), "A Lamp on a Stand") {
		t.Fatal("tapping the open band did not shut its run again")
	}

	// The insets are on the control, which is the whole subject of
	// CollapseBand.ControlStyle: padding on the row around the button is dead
	// space, because the button fills the box it was handed.
	//
	// The trailing inset and the vertical one, and deliberately not the
	// leading 16. A disclosure's control is a core.Row, which arrives carrying
	// the theme's own padding recipe — 16 horizontal, the same number the
	// default band's bandInsets uses — so a leading-edge assertion of 16 is
	// satisfied whether or not the demo asked for anything, which is a check
	// that cannot fail. That is not hypothetical: it is what this assertion
	// was, and a mutation deleting the demo's PaddingLeft passed it. The two
	// numbers below are the demo's own and are not the theme's.
	if got := band.Style.Padding.Right; got != 8 {
		t.Errorf("the band's control is padded %d on the trailing edge, want 8 — "+
			"ControlStyle is not reaching the button, so a caller's chrome would "+
			"land on the row instead, where a press does nothing", got)
	}
	if got := band.Style.Padding.Vertical; got != 10 {
		t.Errorf("the band's control is padded %d vertically, want 10 — same", got)
	}
	grmobtest.NoConcerns(t)
}

// The disclosure control of the band whose heading reads label.
//
// A node carrying core.RoleButton rather than a Button node: comps.
// disclosure builds the control as a styled Box, because ARIA's pattern nests
// the button *inside* the heading and the two have to be separate nodes for
// the tier and the name to land on the right one. Matching on the role is
// also what keeps this test honest if the control ever becomes a real Button
// — the claim is "a control announcing itself as one", not "this node type".
func findBand(root *node, label string) *node {
	return grmobtest.Find(root, func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityRole == "button" &&
			grmobtest.HasText(n, label)
	})
}

func TestCollectionsDemoSortsPagesAndLoadsMore(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Collections: GroupedList & DataTable")

	cur := app.Tree()
	// Client-side paging: nine rows, four per page, count derived.
	if !grmobtest.HasText(cur, "Page 1 of 3") {
		t.Fatal("the table should open on page 1 of 3")
	}
	if !grmobtest.HasText(cur, "The Narrow Gate") || grmobtest.HasText(cur, "Treasures in Heaven") {
		t.Fatal("page 1 shows the first four rows only")
	}
	app.Tap("Older ›")
	cur = app.Tree()
	if !grmobtest.HasText(cur, "Page 2 of 3") || !grmobtest.HasText(cur, "Treasures in Heaven") {
		t.Fatal("Next should move to page 2")
	}

	// Sorting is controlled: the header tap lands in the lesson's state and
	// the glyph reflects it; a second tap flips direction.
	tapRow(t, app, "Title")
	if !grmobtest.HasText(app.Tree(), "Title ▲") {
		t.Fatal("tapping the Title header should sort ascending")
	}
	tapRow(t, app, "Title ▲")
	cur = app.Tree()
	if !grmobtest.HasText(cur, "Title ▼") {
		t.Fatal("tapping the active header should flip to descending")
	}
	// Descending by title, page 2 (rows 5-8 of Wise, Two, Treasures,
	// Salt, Narrow, Lamp, Golden, Blessed, Ask) starts at "The Narrow Gate".
	if !grmobtest.HasText(cur, "The Narrow Gate") || grmobtest.HasText(cur, "Wise and Foolish Builders") {
		t.Fatal("the page should show the sorted window")
	}
	app.Tap("Clear sort")
	if hasTextContaining(app.Tree(), "Title ▼") {
		t.Fatal("clearing the sort should drop the glyph")
	}

	// Compact drops the Narrow Speaker column from header and body alike.
	if !grmobtest.HasText(cur, "Speaker") {
		t.Fatal("the Speaker column should be visible before Compact")
	}
	app.Tap("Compact")
	if grmobtest.HasText(app.Tree(), "Speaker") {
		t.Fatal("Compact should hide the Narrow Speaker column")
	}

	// The grouped list starts with one page and grows by Load more until the
	// archive is complete, at which point the tail is gone.
	cur = app.Tree()
	if !grmobtest.HasText(cur, "March 2026") || grmobtest.HasText(cur, "The Two Houses") {
		t.Fatal("the grouped list should open with the first three rows under March")
	}
	app.Tap("Load more")
	cur = app.Tree()
	if !grmobtest.HasText(cur, "February 2026") || !grmobtest.HasText(cur, "The Two Houses") {
		t.Fatal("Load more should reveal the next three rows and their month header")
	}
	app.Tap("Load more")
	cur = app.Tree()
	if !grmobtest.HasText(cur, "December 2025") {
		t.Fatal("the whole archive should be loaded")
	}
	if grmobtest.Find(cur, func(n *node) bool { return n.Type == "Button" && n.Props["label"] == "Load more" }) != nil {
		t.Fatal("a complete list has no Load more tail")
	}
	grmobtest.NoConcerns(t)
}

// --- 4.7 Screen furniture -------------------------------------------------

// countNodes is findNode's counting twin — the furniture demo asserts on how
// many placeholder bars a Skeleton drew, which is a number rather than a
// presence.
func countNodes(n *node, pred func(*node) bool) int {
	if n == nil {
		return 0
	}
	count := 0
	if pred(n) {
		count++
	}
	for _, c := range n.Children {
		count += countNodes(c, pred)
	}
	return count
}

// skeletonBars counts the demo's placeholder bars. A Skeleton bar is the only
// thing on this screen that is a filled Box with the widget's 4pt radius, and
// the wire tree carries both fields — which is why the count is addressed this
// way rather than by the accessibility label the widget also sets (nodeStyle
// decodes no accessibility fields).
func skeletonBars(n *node) int {
	return countNodes(n, func(n *node) bool {
		return n.Type == "Box" && n.Style != nil &&
			n.Style.BorderRadius == 4 && n.Style.Background != ""
	})
}

func TestScreenFurnitureDemoSearchesFiltersAndSwitchesStates(t *testing.T) {
	grmobtest.WithFakeClock(t, func(t *testing.T) {
		app := newApp(t)
		openLesson(t, app, "Screen furniture: bars, banners & placeholders")

		cur := app.Tree()
		if !hasTextContaining(cur, "9 of 9 sermons") {
			t.Fatal("the bar's subtitle should open with the whole archive")
		}
		// The lesson is a pushed screen, so CanPop is true and the automatic back
		// control is real — that is the demo's point, and it is also why the demo
		// sets OnBack.
		back := grmobtest.Find(cur, func(n *node) bool { return n.Type == "Button" && n.Props["label"] == "‹" })
		if back == nil {
			t.Fatal("a pushed lesson should give the demo AppBar its automatic back control")
		}
		app.Manager().DispatchCallback(back.Props["onClick"].(string))
		cur = app.Tree()
		if !hasTextContaining(cur, "OnBack ran instead of core.Pop") {
			t.Fatal("OnBack should have run")
		}
		// And it must have *replaced* Pop, not preceded it: the lesson is still on
		// screen.
		if !hasTextContaining(cur, "9 of 9 sermons") {
			t.Fatal("tapping back popped the lesson — OnBack should replace core.Pop")
		}

		// The field is controlled, so the keystroke lands immediately whatever the
		// debounce is doing. (Whether the *list* has moved yet is a race by
		// construction, so the assertions below go through the paths that are
		// synchronous: OnSubmit, which cancels and applies, and awaitText.)
		typeInto(t, app, "salt")
		if grmobtest.Find(app.Tree(), func(n *node) bool {
			return n.Type == "Input" && n.Props["value"] == "salt"
		}) == nil {
			t.Fatal("the field should show the keystroke immediately")
		}
		awaitText(t, app, "1 of 9 sermons")
		cur = app.Tree()
		if !grmobtest.HasText(cur, "Salt and Light") || grmobtest.HasText(cur, "The Narrow Gate") {
			t.Fatal("the debounced query should have narrowed the list")
		}

		// Enter means now: Cancel drops the pending call, then the caller acts.
		typeInto(t, app, "meek")
		submit := grmobtest.Find(app.Tree(), func(n *node) bool { return n.Type == "Input" })
		app.Manager().DispatchCallback(submit.Props["onSubmit"].(string))
		cur = app.Tree()
		if !grmobtest.HasText(cur, "Blessed Are the Meek") || grmobtest.HasText(cur, "Salt and Light") {
			t.Fatal("OnSubmit should apply the query synchronously")
		}

		// Nothing matches: the empty state, and its action as the way out of the
		// state that produced it.
		typeInto(t, app, "zzz")
		app.Manager().DispatchCallback(grmobtest.Find(app.Tree(), func(n *node) bool { return n.Type == "Input" }).Props["onSubmit"].(string))
		cur = app.Tree()
		if !grmobtest.HasText(cur, "Nothing matches that") {
			t.Fatal("a query with no matches should show the EmptyState")
		}
		app.Tap("Clear filters")
		cur = app.Tree()
		if !hasTextContaining(cur, "9 of 9 sermons") || !grmobtest.HasText(cur, "The Narrow Gate") {
			t.Fatal("Clear filters should restore the whole archive")
		}

		// The chip strip is a second, independent filter, and the StatTile reads
		// the same sentinel the "All" chip does.
		app.Tap("R. Okafor")
		cur = app.Tree()
		if !hasTextContaining(cur, "3 of 9 sermons") {
			t.Fatal("the speaker chip should narrow the list")
		}
		if !grmobtest.HasText(cur, "R. Okafor") || grmobtest.HasText(cur, "The Narrow Gate") {
			t.Fatal("only that speaker's sermons should remain")
		}
		app.Tap("All")
		if !hasTextContaining(app.Tree(), "9 of 9 sermons") {
			t.Fatal("the All chip should clear the speaker filter")
		}

		grmobtest.NoConcerns(t)
	})
}

// The demo's OnBack is also what Android's system back runs while the bar is
// on screen, so a handler that never popped trapped the reader in the lesson.
// The first press shows the note and stays; the second leaves.
func TestScreenFurnitureSecondBackLeavesTheLesson(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Screen furniture: bars, banners & placeholders")

	pressBack := func() {
		back := grmobtest.Find(app.Tree(), func(n *node) bool { return n.Type == "Button" && n.Props["label"] == "‹" })
		if back == nil {
			t.Fatal("the demo AppBar should draw its automatic back control")
		}
		app.Manager().DispatchCallback(back.Props["onClick"].(string))
	}

	pressBack()
	if cur := app.Tree(); !hasTextContaining(cur, "Back again leaves") || !hasTextContaining(cur, "9 of 9 sermons") {
		t.Fatal("the first back should show the note and keep the lesson on screen")
	}
	pressBack()
	if cur := app.Tree(); hasTextContaining(cur, "9 of 9 sermons") || !hasTextContaining(cur, "lessons opened") {
		t.Fatal("the second back should pop to the contents screen")
	}
	grmobtest.NoConcerns(t)
}

func TestScreenFurnitureDemoBannerAndSkeleton(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Screen furniture: bars, banners & placeholders")

	if n := skeletonBars(app.Tree()); n != 0 {
		t.Fatalf("a loaded list should draw no placeholder bars, got %d", n)
	}

	// The bar's own refresh action drives the loading state, so the demo shows
	// an AppBar action doing something rather than a decorative glyph.
	app.Tap("↻")
	cur := app.Tree()
	if n := skeletonBars(cur); n != 3 {
		t.Fatalf("the loading state should draw 3 placeholder bars, got %d", n)
	}
	if grmobtest.HasText(cur, "The Narrow Gate") {
		t.Fatal("the skeleton should stand in for the rows, not sit beside them")
	}
	app.Tap("↻")
	if !grmobtest.HasText(app.Tree(), "The Narrow Gate") {
		t.Fatal("the rows should come back")
	}

	// The banner is conditional, so it costs no node when there is nothing to
	// say — the idiom core.If exists for.
	if hasTextContaining(app.Tree(), "Showing a saved copy") {
		t.Fatal("no banner before anything has gone wrong")
	}
	app.Tap("Simulate offline")
	cur = app.Tree()
	if !hasTextContaining(cur, "Showing a saved copy") {
		t.Fatal("the offline simulation should raise the banner")
	}
	// Warning's glyph, and the action that clears the condition.
	if !grmobtest.HasText(cur, "⚠") {
		t.Fatal("a warning banner should carry the warning glyph")
	}
	app.Tap("Reconnect")
	if hasTextContaining(app.Tree(), "Showing a saved copy") {
		t.Fatal("the action should have cleared the banner")
	}

	grmobtest.NoConcerns(t)
}

// --- 4.8 Endless feeds -----------------------------------------------------

// The three props of the lesson, seen through the wire tree the renderers
// actually receive. None of them can be driven here the way a tap can —
// scrolling is the trigger for two of them and there is no viewport in a test
// — so what is checked is that each one reaches the tree in the shape the
// four renderers were written to read, and that the callback behind the edge
// does what the demo says when it is fired.
func TestEndlessFeedDemoCarriesTheThreeCollectionProps(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Endless feeds: sticky bands & sideways strips")

	cur := app.Tree()

	// B1: the chip strip is a Scroll on the row axis, not a wrapping Row.
	strip := grmobtest.Find(cur, func(n *node) bool {
		return n.Type == "Scroll" && n.Style != nil && n.Style.FlexDirection == "row"
	})
	if strip == nil {
		t.Fatal("ChipStrip{Scrollable: true} should render a Scroll on the row axis")
	}
	if strip.Style.Overflow != "auto" {
		t.Fatalf("the strip's overflow is %q — without it the browser clips the row "+
			"instead of panning it", strip.Style.Overflow)
	}

	// The footer strip: the other horizontal Scroll, shorter than the screen,
	// whose FlexGrow spacer pushes the count to the far edge. Found by its
	// "Start over" chip, since the chip strip above is the first match for
	// the strip test.
	footer := grmobtest.Find(cur, func(n *node) bool {
		return n.Type == "Scroll" && n.Style != nil && n.Style.FlexDirection == "row" &&
			grmobtest.Find(n, func(c *node) bool { return c.Type == "Button" && c.Props["label"] == "Start over" }) != nil
	})
	if footer == nil {
		t.Fatal(`the "Start over" chip should sit in a sideways strip`)
	}
	grows := 0
	for _, c := range footer.Children {
		if c.Style != nil && c.Style.FlexGrow > 0 {
			grows++
		}
	}
	if grows != 1 || feedCaption(t, footer) == "" {
		t.Fatalf("the footer strip should hold one FlexGrow spacer and the row/fetch count; %d grow", grows)
	}

	// B3: every group band carries the sticky marker, and the rows do not.
	list := grmobtest.Find(cur, func(n *node) bool { return n.Type == "List" })
	if list == nil {
		t.Fatal("the demo should render a List")
	}
	bands := 0
	for _, child := range list.Children {
		sticky := child.Style != nil && child.Style.Position == "sticky"
		if strings.HasPrefix(child.Key, "group:") {
			bands++
			if !sticky {
				t.Errorf("band %q is not pinned", child.Key)
			}
			continue
		}
		if sticky {
			t.Errorf("row %q was pinned along with the bands", child.Key)
		}
	}
	if bands == 0 {
		t.Fatal("no group bands rendered — StickyHeaders has nothing to pin without GroupBy")
	}

	// B2: the edge is advertised on the List itself.
	if _, ok := list.Props["onEndReached"].(string); !ok {
		t.Fatalf("the List carries no onEndReached prop: %#v", list.Props)
	}

	grmobtest.NoConcerns(t)
}

// The debounce, seen from the one angle a test without a viewport can reach.
//
// Each report here is followed by a real render, so consecutive reports are
// genuinely different bottoms and each one legitimately loads a page — that
// is the feature working, not the guard failing. What the guard is for is the
// case where a report changes nothing: once the archive is exhausted, a page
// adds no rows, and every further report of that same bottom must be refused.
// A feed that re-asked forever at the end of itself is exactly the bug
// core.OnEndReached's row-count ledger exists to prevent.
func TestEndlessFeedStopsAskingOnceTheArchiveIsExhausted(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Endless feeds: sticky bands & sideways strips")

	edge := func() string {
		list := grmobtest.Find(app.Tree(), func(n *node) bool { return n.Type == "List" })
		if list == nil {
			t.Fatal("the demo should render a List")
		}
		id, _ := list.Props["onEndReached"].(string)
		if id == "" {
			t.Fatal("the List carries no onEndReached prop")
		}
		return id
	}

	if !hasTextContaining(app.Tree(), "2 of 9 rows, 0 fetches") {
		t.Fatal("the demo should open with one page loaded and nothing fetched")
	}

	// One report, one page: the ordinary case.
	app.Manager().DispatchCallback(edge())
	if !hasTextContaining(app.Tree(), "4 of 9 rows, 1 fetches") {
		t.Fatal("reaching the end should have loaded the next page")
	}

	// Read to the bottom of the fixture. Generous enough to exhaust it
	// whatever the page size is, which is the point: the loop is not what is
	// under test.
	for range 10 {
		app.Manager().DispatchCallback(edge())
	}
	settled := feedCaption(t, app.Tree())
	if !strings.HasPrefix(settled, "9 of 9 rows") {
		t.Fatalf("the archive should be exhausted by now, caption reads %q", settled)
	}

	// Now the reports that must go nowhere: the bottom is the same bottom,
	// because the last page added no rows.
	app.Manager().DispatchCallback(edge())
	app.Manager().DispatchCallback(edge())
	if got := feedCaption(t, app.Tree()); got != settled {
		t.Fatalf("the feed kept fetching at the end of itself: %q became %q", settled, got)
	}

	grmobtest.NoConcerns(t)
}

// feedCaption returns the demo's "N of M rows, K fetches" line, which is the
// only place the fetch count is observable from outside.
func feedCaption(t *testing.T, n *node) string {
	t.Helper()
	found := grmobtest.Find(n, func(n *node) bool {
		content, ok := n.Props["content"].(string)
		return n.Type == "Text" && ok && strings.Contains(content, "fetches")
	})
	if found == nil {
		t.Fatal("the demo should show a row/fetch caption")
	}
	return found.Props["content"].(string)
}

// --- 4.9 Calendars ---------------------------------------------------------

// The demo's whole claim is that one selection drives two widgets: tap a day
// in the grid and the field under it reports the same date, because neither
// widget owns it.
func TestCalendarDemoSharesOneSelectionWithTheField(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Calendars: a month grid and a date field")

	cur := app.Tree()
	if !hasTextContaining(cur, "March 2026") {
		t.Fatal("the demo should open on the month its pinned today falls in")
	}
	if !hasTextContaining(cur, "Tap a dotted day") {
		t.Fatal("with nothing selected the caption should be the prompt")
	}

	// March 15 2026 carries "Salt and Light" in the 4.6 archive, so it is one
	// of the dotted days. A day cell is a tappable Box holding a numeral, not
	// a Button holding a caption, so the tap is addressed by the cell's spoken
	// name — which is also the only unambiguous handle on it, since the
	// numeral "15" appears in the field's sheet as well as in the grid.
	cell := grmobtest.Find(cur, func(n *node) bool {
		_, clickable := n.Props["onClick"].(string)
		return clickable && n.Style != nil && n.Style.AccessibilityLabel == "Sunday, March 15, 2026"
	})
	if cell == nil {
		t.Fatal("no day cell named \"Sunday, March 15, 2026\" — the grid should name its cells for screen readers")
	}
	app.Manager().DispatchCallback(cell.Props["onClick"].(string))

	cur = app.Tree()
	if !hasTextContaining(cur, "Salt and Light") {
		t.Fatal("selecting a dotted day should surface what is on it")
	}
	// The same state reaches the DatePicker's trigger, in its own layout.
	if !hasTextContaining(cur, "Mar 15, 2026") {
		t.Fatal("the date field should summarize the selection the grid just made")
	}

	grmobtest.NoConcerns(t)
}

// The two things the counted Marked and the deselectable grid buy this demo,
// neither of which a caption can show: the cluster under a day is as many dots
// as the day has things on it, and tapping the chosen day again empties the
// selection the field below shares.
func TestCalendarDemoCountsItsDotsAndClearsOnASecondTap(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Calendars: a month grid and a date field")
	cur := app.Tree()

	// dots returns the mark cluster of the named cell: the cell's second
	// child, after the numeral. findNode is depth-first and the standalone
	// grid precedes the DatePicker's, whose sheet carries cells with the very
	// same spoken names.
	dots := func(name string) []*node {
		t.Helper()
		cell := grmobtest.Find(cur, func(n *node) bool {
			return n.Style != nil && strings.HasPrefix(n.Style.AccessibilityLabel, name)
		})
		if cell == nil {
			t.Fatalf("no day cell named %q", name)
		}
		if len(cell.Children) < 2 {
			t.Fatalf("cell %q has %d children, want the numeral and the cluster", name, len(cell.Children))
		}
		return cell.Children[1].Children
	}
	inked := func(name string) int {
		n := 0
		for _, d := range dots(name) {
			if d.Style != nil && d.Style.Background != "#00000000" {
				n++
			}
		}
		return n
	}

	// March 1 carries "Ask, Seek, Knock" plus two other things, March 15 a
	// sermon plus one, March 22 a sermon alone, March 8 nothing at all.
	for _, tc := range []struct {
		name string
		want int
	}{
		{"Sunday, March 1, 2026", 3},
		{"Sunday, March 15, 2026", 2},
		{"Sunday, March 22, 2026", 1},
		{"Sunday, March 8, 2026", 0},
	} {
		if got := inked(tc.name); got != tc.want {
			t.Errorf("%s: %d dots inked, want %d", tc.name, got, tc.want)
		}
	}
	// The empty day still carries its placeholder, which is what keeps the
	// numerals on one baseline across the grid.
	if n := len(dots("Sunday, March 8, 2026")); n != 1 {
		t.Errorf("an unmarked day holds %d dot boxes, want the one transparent placeholder", n)
	}

	// tap fires the first cell whose spoken name starts with name.
	tap := func(name string) {
		t.Helper()
		cell := grmobtest.Find(cur, func(n *node) bool {
			if n.Style == nil || !strings.HasPrefix(n.Style.AccessibilityLabel, name) {
				return false
			}
			_, clickable := n.Props["onClick"].(string)
			return clickable
		})
		if cell == nil {
			t.Fatalf("no tappable day cell named %q", name)
		}
		app.Manager().DispatchCallback(cell.Props["onClick"].(string))
		cur = app.Tree()
	}

	tap("Sunday, March 15, 2026")
	if !hasTextContaining(cur, "Salt and Light") {
		t.Fatal("the first tap should select the day and surface what is on it")
	}
	if !hasTextContaining(cur, "and 1 more that day") {
		t.Error("the caption should name what the second dot stands for; the grid can count and cannot say")
	}

	// The same cell again — now announced as selected, which is why the tap
	// helper matches on a prefix.
	tap("Sunday, March 15, 2026")
	if hasTextContaining(cur, "Salt and Light") {
		t.Fatal("a second tap on the chosen day should clear the selection, not keep it")
	}
	if !hasTextContaining(cur, "Tap a dotted day") {
		t.Error("with the selection cleared the caption should be the prompt again")
	}

	grmobtest.NoConcerns(t)
}

// Today is a field, and the range bounds the arrows. Both are checked through
// the tree because both are invisible to a caption.
func TestCalendarDemoRingsItsPinnedTodayAndStopsAtTheRange(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Calendars: a month grid and a date field")
	cur := app.Tree()

	// Found by the state, not by a suffix: the name is the date alone, and
	// today is core.CurrentDate — aria-current="date" on the web, a ", today"
	// the natives append themselves.
	today := grmobtest.Find(cur, func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityLabel == "Wednesday, March 11, 2026"
	})
	if today == nil {
		t.Fatal("the pinned today's cell should be in the grid, named by its date")
	}
	if today.Style.AccessibilityCurrent != core.CurrentDate {
		t.Errorf("the pinned today states current %q, want core.CurrentDate", today.Style.AccessibilityCurrent)
	}
	if today.Style.BorderWidth != 1 {
		t.Errorf("today is drawn without its ring: border width %v", today.Style.BorderWidth)
	}

	// March 2026 is the demo's Max month, so the forward arrow has nowhere to
	// go and says so rather than paging into an empty April.
	fwd := grmobtest.Find(cur, func(n *node) bool {
		return n.Type == "Button" && n.Style != nil && n.Style.AccessibilityLabel == "Next month"
	})
	if fwd == nil {
		t.Fatal("the header should carry a next-month arrow")
	}
	if !fwd.Style.Disabled {
		t.Error("the forward arrow should be dead at the top of the range")
	}
	back := grmobtest.Find(cur, func(n *node) bool {
		return n.Type == "Button" && n.Style != nil && n.Style.AccessibilityLabel == "Previous month"
	})
	if back == nil || back.Style.Disabled {
		t.Error("February is inside the range, so the back arrow should be live")
	}

	grmobtest.NoConcerns(t)
}

// The picker's own two states: the sheet opens on the trigger and closes on
// the tap that picks, with no Done button in between.
func TestCalendarDemoDatePickerOpensAndPicksInOneTap(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Calendars: a month grid and a date field")

	modal := func() *node {
		return grmobtest.Find(app.Tree(), func(n *node) bool { return n.Type == "Modal" })
	}
	if m := modal(); m == nil || m.Props["visible"] != false {
		t.Fatal("the picker's sheet should start closed")
	}

	tapRow(t, app, "Choose a date")
	if modal().Props["visible"] != true {
		t.Fatal("tapping the trigger should open the sheet")
	}

	// The sheet's grid follows the same selection, so it opens on March too.
	// Searched inside the Modal, not the page: the lesson renders two
	// calendars over one selection, and the inline one carries a cell with
	// this very name.
	cell := grmobtest.Find(modal(), func(n *node) bool {
		_, clickable := n.Props["onClick"].(string)
		return clickable && n.Style != nil && n.Style.AccessibilityLabel == "Sunday, March 22, 2026"
	})
	if cell == nil {
		t.Fatal("the sheet should open on the month the field is showing")
	}
	app.Manager().DispatchCallback(cell.Props["onClick"].(string))

	cur := app.Tree()
	if grmobtest.Find(cur, func(n *node) bool { return n.Type == "Modal" }).Props["visible"] != false {
		t.Error("picking a day should close the sheet — there is nothing left to confirm")
	}
	if !hasTextContaining(cur, "The Narrow Gate") {
		t.Error("the picker's selection is the demo's one selection and should reach the caption")
	}

	grmobtest.NoConcerns(t)
}

// --- 4.10 the compass -------------------------------------------------------

// The rose turns against the chosen bearing, and the caption names the
// rotation it applied. A sign error here is invisible in prose and obvious in
// the tree.
func TestCompassDemoTurnsTheRoseAgainstTheChosenBearing(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Sensors: the compass")

	cur := app.Tree()
	// The lesson opens on 45 degrees.
	if !hasTextContaining(cur, "45° NE") {
		t.Fatal("the demo should open showing its 45 degree bearing")
	}
	rose := grmobtest.Find(cur, func(n *node) bool {
		return n.Style != nil && n.Style.Rotate == -45
	})
	if rose == nil {
		t.Fatal("no node rotated by -45: the rose should turn against the heading")
	}

	// 359 is the chip that matters. A compass that looks right in the middle
	// of the circle and wrong beside north has a normalisation bug, and the
	// readout is where it shows.
	//
	// A Chip renders as a Button carrying its caption in the "label" prop
	// rather than as a Text child, so it is found by the prop and not by
	// hasTextContaining — the same distinction the Load-more and arrow
	// lookups above make.
	chip := grmobtest.Find(cur, func(n *node) bool {
		return n.Type == "Button" && n.Props["label"] == "359°"
	})
	if chip == nil {
		t.Fatal("no 359° chip — the seam is the bearing worth being able to pick")
	}
	app.Manager().DispatchCallback(chip.Props["onClick"].(string))

	cur = app.Tree()
	if !hasTextContaining(cur, "359° N") {
		t.Fatal("a bearing one degree short of north should read as N, not NNW")
	}
	if grmobtest.Find(cur, func(n *node) bool { return n.Style != nil && n.Style.Rotate == -359 }) == nil {
		t.Fatal("the rose should carry the unfolded -359, not a normalised 1")
	}

	grmobtest.NoConcerns(t)
}

// The live half, in the state a test always finds it in: mounted, sensor
// started, no host event yet. "Waiting" and "no compass" are different
// sentences and this is the one that must be showing.
func TestCompassDemoDistinguishesWaitingFromAbsent(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Sensors: the compass")

	cur := app.Tree()
	if !hasTextContaining(cur, "Waiting for the first reading") {
		t.Fatal("with no reading delivered the live panel should say it is waiting")
	}
	if hasTextContaining(cur, "No compass here") {
		t.Fatal("a sensor that has not answered yet was reported as absent")
	}
	if !hasTextContaining(cur, "Received=false") {
		t.Fatal("the live panel should show the flags it is explaining")
	}

	grmobtest.NoConcerns(t)
}

// The permission half of the same lesson, in the state a test is always in:
// no host attached, so nothing can grant anything.
//
// Unavailable rather than Unknown is the assertion that matters. The check is
// asynchronous, so the obvious implementation leaves a headless run sitting on
// the zero value forever — which is exactly the state the screen draws
// "Checking…" for. permission.send short-circuits instead, because "there is
// no platform to ask" is what Unavailable means, and a Go test is one of the
// three places (with a static export and an unwired embedder) that is really
// in it.
//
// The lesson must also offer no button here: an "ask" that cannot ask is the
// dead control the four-value Status exists to prevent.
func TestCompassDemoReportsLocationAsUnavailableWithNoHost(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Sensors: the compass")

	cur := app.Tree()
	if !hasTextContaining(cur, "permission.Location — unavailable") {
		t.Fatal("a headless run should resolve the permission immediately, not sit on the " +
			"zero value drawing its placeholder")
	}
	if hasTextContaining(cur, "Checking…") {
		t.Fatal("the check never resolved; a permission-gated screen would spin forever " +
			"under test")
	}
	if grmobtest.Find(cur, func(n *node) bool {
		return n.Type == "Button" && n.Props["label"] == "Use my location"
	}) != nil {
		t.Fatal("an ask button on a platform that cannot grant anything — the button is " +
			"only for Prompt, which is the one status where asking does something")
	}

	grmobtest.NoConcerns(t)
}

// The accordion lesson's three FAQ headers each announce as a disclosure, and
// the state follows the taps.
//
// Through the live app rather than the widget, because what is being checked
// is that the lesson *demonstrates* what its prose now teaches: three
// accordions on one screen, one open and two shut, is the arrangement that
// makes ExpandedClosed visible as a value rather than as an absence.
//
// It is also the assertion with no visible effect. The chevrons already flip,
// the sections already open, and every one of those keeps working if the state
// is deleted — which is exactly how the widget shipped for as long as it did.
func TestTheAccordionDemoAnnouncesEachHeaderAsADisclosure(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Accordion: the stateful widget")

	states := func() []string {
		var out []string
		for _, n := range grmobtest.FindAll(app.Tree(), roleIs("button")) {
			if n.Style.AccessibilityExpanded != "" {
				out = append(out, string(n.Style.AccessibilityExpanded))
			}
		}
		return out
	}

	// The seeded arrangement: accordionFAQ opens the first entry and leaves
	// the other two shut. Every header answers — the two shut ones are what a
	// two-valued field would have left silent.
	got := states()
	// The literals are ARIA's own spellings, which is what crosses the wire —
	// core.ExpandedOpen and core.ExpandedClosed are these two strings, and
	// this side of the bridge sees only the strings.
	want := []string{"true", "false", "false"}
	if len(got) != len(want) {
		t.Fatalf("found %d disclosure headers, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("header %d states %q, want %q", i, got[i], want[i])
		}
	}

	// And it moves. Tapping the second question opens it, which is the half a
	// hard-coded state would still pass the check above with.
	//
	// Not tap(): an accordion header is a Row with an OnClick, not a Button
	// node — the tap target is the whole row, which is what lets the chevron
	// and the title share it. So the header is found by its button *role*, the
	// thing the widget now states, and the tree is walked the way openLesson
	// walks it.
	header := grmobtest.FindAll(app.Tree(), roleIs("button"))[1]
	app.Manager().DispatchCallback(header.Props["onClick"].(string))
	if got := states(); got[1] != "true" {
		t.Errorf("after the tap the second header states %q, want \"true\" — the state is "+
			"not following the widget's own bool", got[1])
	}
}

// --- The heading outline, end to end ----------------------------------------

// A lesson screen carries a 1-2-3 outline and nobody wrote the 3.
//
// The accordion lesson is the one screen in the app where all three tiers are
// live at once, which is what makes it the place to assert them: the lesson's
// own name is level 1 (lessonHeader, a call site — a lesson screen has no
// AppBar to claim it), "Key points" is level 2 (keyPoints, also a call site),
// and each FAQ question is level 3 straight out of comps.Accordion's
// default. Before that default existed the third tier had no consumer anywhere
// in the framework and levels 3 through 6 were plumbing nothing reached.
//
// Through the live app rather than against the widget, because the widget test
// can only see its own node. What is being checked here is a *relationship* —
// that the three tiers nest — and that only exists once three widgets from
// three different files are on one screen.
func TestALessonScreenHasAThreeTierOutline(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Accordion: the stateful widget")
	cur := app.Tree()

	// Two shapes of heading, because the third tier changed shape when
	// comps.Accordion's header became a button. Levels 1 and 2 ride the
	// words, which is where every heading in the components package lives;
	// level 3 rides the Box wrapped around an accordion's header row, named by
	// an explicit AccessibilityLabel, because the row itself has to be the
	// button that carries aria-expanded. Both are matched here so the
	// *relationship* — the thing this test exists for — is still asserted
	// across the change rather than around it.
	levelOf := func(content string) int {
		n := grmobtest.Find(cur, func(n *node) bool {
			if n.Style == nil || n.Style.AccessibilityRole != "heading" {
				return false
			}
			return (n.Type == "Text" && n.Props["content"] == content) ||
				n.Style.AccessibilityLabel == content
		})
		if n == nil {
			t.Fatalf("no heading reading %q on the lesson screen", content)
		}
		return n.Style.AccessibilityHeadingLevel
	}

	if got := levelOf("4.4  Accordion: the stateful widget"); got != 1 {
		t.Errorf("the lesson's own name is level %d, want 1 — there is no AppBar above it", got)
	}
	if got := levelOf("Key points"); got != 2 {
		t.Errorf("the recap is level %d, want 2 — a section of the lesson", got)
	}
	if got := levelOf("Where does the open state live?"); got != 3 {
		t.Errorf("an accordion question is level %d, want 3 — a disclosure inside a section", got)
	}

	// And every heading on the screen states a tier. A role with no level
	// announces a heading a reader cannot place, which is the state the
	// outline exists to end; one unplaced heading among three placed ones is
	// worse than none at all, because the reader trusts the other two.
	for _, n := range grmobtest.FindAll(cur, func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityRole == "heading"
	}) {
		level := n.Style.AccessibilityHeadingLevel
		if level < 1 || level > 6 {
			// Named by content where there is any, and by the accessibility
			// label otherwise — an accordion's heading is a wrapper Box with
			// no text of its own.
			name, _ := n.Props["content"].(string)
			if name == "" {
				name = n.Style.AccessibilityLabel
			}
			t.Errorf("heading %q carries level %d, which every target drops", name, level)
		}
	}

	grmobtest.NoConcerns(t)
}

// roleIs matches a node by its core.AccessibilityRole. The wire carries the
// role as the ARIA spelling, which is the string every renderer reads.
func roleIs(role string) func(*node) bool {
	return func(n *node) bool {
		return n.Style != nil && string(n.Style.AccessibilityRole) == role
	}
}

// --- 4.11 Maps ------------------------------------------------------------

// The map lesson's demo is a URL builder with a picture attached, so what the
// test drives is the three knobs and what it reads is the URL the widget
// actually requested — which the lesson prints, for exactly this reason.
//
// The two awkward coordinates are the point of the last assertions: a widget
// that looks right over Lisbon and wrong at 179°E has a wrapping bug, and the
// clamp and the wrap are two different rules that a single "normalise" would
// have collapsed.
func TestStaticMapDemoBuildsTheURLItPrints(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Maps: a picture and a hand-off")

	cur := app.Tree()
	if !hasTextContaining(cur, "Requested: https://staticmap.openstreetmap.de") {
		t.Fatal("the demo should print the URL it requested through the default provider")
	}
	// Lisbon, the marker on, street zoom: the seeded state.
	if !hasTextContaining(cur, "center=38.7223%2C-9.1393") {
		t.Error("the seeded place should be centred in the URL")
	}
	if !hasTextContaining(cur, "markers=") {
		t.Error("the marker switch starts on, so the URL should carry a marker")
	}

	// The switch is a setting: one toggle, no confirmation, and the URL moves.
	toggleBool(t, app, "Switch", 0, false)
	if hasTextContaining(app.Tree(), "markers=") {
		t.Error("turning the marker off should drop it from the requested URL")
	}

	// A zoom chip, which is the other half of what a provider is handed.
	app.Tap("Building")
	if !hasTextContaining(app.Tree(), "zoom=18") {
		t.Error("the Building chip should request zoom 18")
	}

	// The antimeridian: 178.4419°E is an ordinary longitude and must survive.
	app.Tap("Suva")
	if !hasTextContaining(app.Tree(), "center=-18.1416%2C178.4419") {
		t.Error("a longitude just short of 180 must pass through untouched")
	}

	// And past the pole, where the latitude is held at Mercator's limit.
	app.Tap("Past the pole")
	if !hasTextContaining(app.Tree(), "center=85.0511%2C20") {
		t.Error("a latitude past Mercator's limit should be clamped to it")
	}
	grmobtest.NoConcerns(t)
}

// --- 4.12 Live maps -------------------------------------------------------

// mapNodeProp reads one prop off the single MapView in the current tree. The
// map's three callbacks are what the demo is made of, and they are addressed by
// name rather than by position because they all ride the same text channel.
func mapNodeProp(t *testing.T, app *grmobtest.Driver, prop string) string {
	t.Helper()
	n := grmobtest.Find(app.Tree(), func(n *node) bool { return n.Type == "MapView" })
	if n == nil {
		t.Fatal("no MapView in the current tree")
	}
	id, ok := n.Props[prop].(string)
	if !ok {
		t.Fatalf("MapView has no %s callback: %v", prop, n.Props)
	}
	return id
}

// markerIDs lists the ids of the map's Marker children, in tree order — which is
// also the order the keys were assigned, so this is what a test asserting "the
// pin was added and the others were left alone" reads.
func markerIDs(t *testing.T, app *grmobtest.Driver) []string {
	t.Helper()
	var out []string
	for _, n := range grmobtest.FindAll(app.Tree(), func(n *node) bool { return n.Type == "Marker" }) {
		id, _ := n.Props["id"].(string)
		out = append(out, id)
	}
	return out
}

// The live-map lesson drives all three map callbacks, and the assertion that
// matters most is the *negative* one: a reported region must not move the region
// the demo is asking for. That separation is the lesson, and a demo that echoed
// it would show nothing.
func TestLiveMapDemoAddsPinsAndKeepsTheTwoRegionsApart(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Live maps: markers and the echo guard")

	if got := markerIDs(t, app); len(got) != 3 || got[0] != "rossio" {
		t.Fatalf("seed markers = %v, want the three landmarks", got)
	}
	if !hasTextContaining(app.Tree(), "Nothing reported yet") {
		t.Fatal("the reported line should start empty")
	}

	// A map tap drops a pin and selects it, which is core.OnMapTap's whole
	// purpose — a "choose a place" screen.
	app.Manager().DispatchTextCallback(mapNodeProp(t, app, "onMapTap"), "38.72,-9.13")
	cur := app.Tree()
	if got := markerIDs(t, app); len(got) != 4 || got[3] != "pin-1" {
		t.Fatalf("markers after a map tap = %v, want a fourth keyed pin-1", got)
	}
	if !hasTextContaining(cur, "pin-1 selected") {
		t.Error("a dropped pin should be the selected one")
	}

	// A marker tap reports the id, not a coordinate: the id is what an app has
	// an index of.
	app.Manager().DispatchTextCallback(mapNodeProp(t, app, "onMarkerTap"), "belem")
	if !hasTextContaining(app.Tree(), "belem selected") {
		t.Error("a marker tap should select by id")
	}

	// A reported region moves the readout and nothing else. The demo renders
	// from its own region slot, so this is the visible form of "Go merely
	// re-rendering is not an instruction".
	app.Manager().DispatchTextCallback(mapNodeProp(t, app, "onRegionChange"), "40.1234,-8.5,16.5")
	cur = app.Tree()
	if !hasTextContaining(cur, "Reported: 40.1234, -8.5000 at zoom 16.50") {
		t.Error("the reported region did not reach the readout")
	}
	if !hasTextContaining(cur, "Asking for: 38.7139, -9.1394 at zoom 13.00") {
		t.Error("a reported pan moved the region the app is asking for — the two " +
			"slots are the lesson")
	}

	// And a button is an instruction, which is the other half.
	app.Tap("Show Belém")
	if !hasTextContaining(app.Tree(), "Asking for: 38.6970, -9.2065 at zoom 15.00") {
		t.Error("the button did not move the region the app is asking for")
	}

	app.Tap("Reset pins")
	if got := markerIDs(t, app); len(got) != 3 {
		t.Errorf("markers after a reset = %v, want the three seeds", got)
	}
	grmobtest.NoConcerns(t)
}

// The live map's position readout: the pair of hooks that used to have no
// consumer anywhere in the repository.
//
// # Why this test is behavioural and not a grep
//
// Before this lesson panel existed, `hooks.UseLocation` appeared twice in
// examples/tutorial and both were inside strings — one prose(...) and one
// codeBlock(...). So the hook, core.OnLocation's subscription path and both
// native sensors had no consumer any run could exercise, and a source search
// for the name said otherwise. This drives the rendered tree instead: the
// readout can only say what it says if the hook actually ran.
//
// # What a headless run is, and why that is the interesting case
//
// A Go test registers no system-event sink, so permission.Check resolves to
// Unavailable immediately and core.StartLocation reaches nothing — which is
// the state a static export and a browser with no geolocation are also in.
// The lesson has to say so rather than spin, and the ordering that makes that
// true is the permission being consulted before Received: with Received first
// this screen would print "waiting for the first fix" forever on every host
// that can never have one.
//
// The hooks being called unconditionally is checked by assertNoConcerns, which
// is this package's TestMain audit — a UseLocation inside the permission's
// Granted arm fails there, which is how the shape of the panel was decided and
// why hooks.UseLocation's own doc no longer recommends the other one.
func TestLiveMapDemoRunsTheLocationHookAndSaysWhenItCannot(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Live maps: markers and the echo guard")
	cur := app.Tree()

	if !hasTextContaining(cur, "No position, and none on the way") {
		t.Error("the fix readout does not report a headless run as hopeless — a host " +
			"that can never be granted the permission must not be shown a spinner")
	}
	if hasTextContaining(cur, "Waiting for the first fix") {
		t.Error("the readout is waiting for a fix on a host with no sensor at all: " +
			"Received is only a question about time once a permission exists for the " +
			"fix to arrive under")
	}
	if !hasTextContaining(cur, "This platform cannot grant it at all") {
		t.Error("the permission line does not draw the Unavailable state, so a reader " +
			"in a browser preview is told nothing about why there is no position")
	}
	if hasTextContaining(cur, "Checking…") {
		t.Error("the permission check never resolved; the panel would spin forever " +
			"under test")
	}

	// The ask button belongs to Prompt alone — asking is pointless on a
	// platform that cannot grant, and the compass lesson pins the same rule.
	if grmobtest.Find(cur, func(n *node) bool {
		return n.Type == "Button" && n.Props["label"] == "Use my location"
	}) != nil {
		t.Error("an ask button on a platform that cannot grant anything")
	}

	// "Centre the map on me" is disabled rather than absent, because a tap
	// with no fix would set the region to 0,0 — a real place in the Gulf of
	// Guinea, and a map that looks like it worked.
	centre := grmobtest.Find(cur, func(n *node) bool {
		return n.Type == "Button" && n.Props["label"] == "Centre the map on me"
	})
	if centre == nil {
		t.Fatal("the centre-on-me button is missing, so the codeBlock above it shows " +
			"a line the panel does not run")
	}
	if centre.Style == nil || !centre.Style.Disabled {
		t.Error("the centre-on-me button is live with no fix in hand — tapping it " +
			"would centre the map on 0,0 and look like a working feature")
	}

	// And the fix reaches the readout when one arrives, which is the path
	// core.OnLocation -> ctx.RequestRender -> this text exists for. Fed
	// through core.ReceiveLocation, the typed entry every host funnels into.
	//
	// core's location record is process-wide, so this leaks into whatever runs
	// next unless it is put back. The cleanup can only put back so much —
	// Received is a one-way latch by design, since "this device has answered
	// once" is exactly what separates "not yet" from "never" — but an
	// unavailable fix restores the sentence the panel shows, which is what a
	// later test would read.
	t.Cleanup(func() {
		core.ReceiveLocation(core.Location{Error: "no location host in a test"})
	})
	core.ReceiveLocation(core.Location{
		Lat: 38.7223, Lng: -9.1393, Accuracy: 12, Available: true,
	})
	cur = app.Tree()
	if !hasTextContaining(cur, "38.72230, -9.13930 — accurate to about 12 m") {
		t.Error("a fix delivered to core never reached the lesson's readout, so the " +
			"hook's subscription is not wired")
	}
	if hasTextContaining(cur, "No position, and none on the way") {
		t.Error("the readout still says there is no position while holding one")
	}

	grmobtest.NoConcerns(t)
}

// The second gate: the lesson's GPS switch, which is hooks.UseLocationWhen's
// first screen consumer.
//
// # Why a test and not just a demo
//
// The hook it exercises is the one a session added with nothing but its own
// unit tests behind it, which is the shape the live-map readout above exists to
// avoid: a hook whose documented use appears only inside strings. This drives
// the rendered tree, so the switch can only read the way it reads if the flag
// actually reached the hook.
//
// The default is true, deliberately — flipping it is what a reader does, and
// the lesson's behaviour on mount has to be what it was before the switch
// existed, or the emulator run that verified this panel would be verifying
// something else.
func TestTheLiveMapLessonGatesItsSensorWithAFlag(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Live maps: markers and the echo guard")
	cur := app.Tree()

	toggle := grmobtest.Find(cur, func(n *node) bool { return n.Type == "Switch" })
	if toggle == nil {
		t.Fatal("the GPS switch is missing, so the prose beside it describes a control " +
			"the panel does not have")
	}
	if on, _ := toggle.Props["checked"].(bool); !on {
		t.Fatal("the GPS switch starts off — mounting the lesson must behave exactly as " +
			"it did when the hook was called unconditionally")
	}
	if hasTextContaining(cur, "The GPS is off") {
		t.Error("the readout says the GPS is off while the switch says it is on")
	}

	// By position, which is the only address a Switch has here — the same walk
	// the checkbox demos use. It is the lesson's only one.
	toggleBool(t, app, "Switch", 0, false)
	cur = app.Tree()
	if !hasTextContaining(cur, "The GPS is off") {
		t.Error("flicking the switch off never reached the readout, so the flag is not " +
			"the thing the hook is reading")
	}
	// The arm has to outrank a fix, because core keeps the last one: a
	// coordinate printed beside a switch that says the GPS is off is the panel
	// contradicting itself.
	if hasTextContaining(cur, "accurate to about") {
		t.Error("a coordinate is printed while the GPS is switched off")
	}

	grmobtest.NoConcerns(t)
}

// --- 4.15 Small controls ------------------------------------------------------

// tapLabelled dispatches the click of the node whose accessibility label is
// name: the glyph buttons and bar cells carry their names as labels rather
// than as Button props.
func tapLabelled(t *testing.T, app *grmobtest.Driver, name string) {
	t.Helper()
	n := grmobtest.Find(app.Tree(), func(n *node) bool {
		_, clickable := n.Props["onClick"].(string)
		return clickable && n.Style != nil && n.Style.AccessibilityLabel == name
	})
	if n == nil {
		t.Fatalf("no tappable node labelled %q", name)
	}
	app.Manager().DispatchCallback(n.Props["onClick"].(string))
}

func TestSmallControlsDemoDrivesAllFourWidgets(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Small controls: Stepper, Rating, Spinner & BottomBar")

	// Stepper: the + clamps at Max 8 and stops reporting.
	for range 10 {
		tapLabelled(t, app, "Increase")
	}
	if !grmobtest.HasText(app.Tree(), "Booking for 8") {
		t.Fatal("ten taps of + should clamp the guests at 8")
	}

	// Rating: tap the fourth star.
	if !grmobtest.HasText(app.Tree(), "Not rated yet") {
		t.Fatal("the rating starts empty")
	}
	tapLabelled(t, app, "4 of 5")
	if !grmobtest.HasText(app.Tree(), "You rated it 4 of 5") {
		t.Fatal("tapping the fourth star should rate 4")
	}

	// Spinner: rendered hidden until loading starts, then shown, then hidden.
	status := func() *node {
		return grmobtest.Find(app.Tree(), func(n *node) bool {
			return n.Style != nil && n.Style.AccessibilityLabel == "Loading the demo"
		})
	}
	if s := status(); s == nil || s.Style.Display != core.DisplayNone {
		t.Fatal("the spinner is in the tree from the start, hidden")
	}
	app.Tap("Simulate loading")
	if s := status(); s.Style.Display == core.DisplayNone {
		t.Fatal("loading should show the spinner")
	}
	app.Tap("Stop loading")
	if s := status(); s.Style.Display != core.DisplayNone {
		t.Fatal("stopping should hide the spinner again")
	}

	// BottomBar: the current cell states the current page; its name stays.
	tapLabelled(t, app, "Search")
	cur := app.Tree()
	if !grmobtest.HasText(cur, "Showing: Search") {
		t.Fatal("tapping Search should switch the tab")
	}
	if grmobtest.Find(cur, func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityLabel == "Search" &&
			n.Style.AccessibilityCurrent == core.CurrentPage
	}) == nil {
		t.Fatal("the current cell should announce itself as selected")
	}
	grmobtest.NoConcerns(t)
}

// --- 4.16 Choices and progress ------------------------------------------------

func TestChoicesLessonRadioGroupPicksByRow(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Radio groups, steps & timelines")

	// The radio group is the flow's Shipping step.
	app.Tap("Next")
	if !grmobtest.HasText(app.Tree(), "On Shipping · shipping: Standard") {
		t.Fatal("the group starts on Standard")
	}
	tapLabelled(t, app, "Express")
	if !grmobtest.HasText(app.Tree(), "On Shipping · shipping: Express") {
		t.Fatal("tapping the Express row should choose it")
	}
	tapLabelled(t, app, "Pick up in store")
	if !grmobtest.HasText(app.Tree(), "On Shipping · shipping: Express") {
		t.Fatal("a disabled option must not be chosen")
	}

	express := grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityLabel == "Express"
	})
	if express.Style.AccessibilityRole != core.RoleRadio {
		t.Fatalf("row role = %q, want radio", express.Style.AccessibilityRole)
	}
	grmobtest.NoConcerns(t)
}

func TestChoicesLessonStepIndicatorGoesBackOnlyToDoneSteps(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Radio groups, steps & timelines")

	strip := func() *node {
		return grmobtest.Find(app.Tree(), func(n *node) bool {
			return n.Type == "Scroll" && n.Style != nil && n.Style.AccessibilityRole == core.RoleNavigation
		})
	}
	if s := strip(); s == nil || s.Style.AccessibilityLabel != "Checkout, step 1 of 4: Account" {
		t.Fatal("the strip starts on Account and is named by its position")
	}

	app.Tap("Next")
	app.Tap("Next")
	if strip().Style.AccessibilityLabel != "Checkout, step 3 of 4: Payment" {
		t.Fatal("two Nexts should reach Payment")
	}

	// An upcoming step has no handler; a done one takes the flow back.
	if grmobtest.Find(app.Tree(), func(n *node) bool {
		_, clickable := n.Props["onClick"].(string)
		return clickable && n.Style != nil && n.Style.AccessibilityLabel == "Step 4: Review"
	}) != nil {
		t.Fatal("an upcoming step must not be tappable")
	}
	tapLabelled(t, app, "Step 1: Account, done")
	if strip().Style.AccessibilityLabel != "Checkout, step 1 of 4: Account" {
		t.Fatal("tapping a done step should go back to it")
	}
	grmobtest.NoConcerns(t)
}

func TestChoicesLessonTimelineGrowsWithTheOrder(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Radio groups, steps & timelines")

	events := func() int {
		list := grmobtest.Find(app.Tree(), func(n *node) bool {
			return n.Style != nil && n.Style.AccessibilityRole == core.RoleList &&
				n.Style.AccessibilityLabel == "Order history"
		})
		if list == nil {
			t.Fatal("no Order history list")
		}
		return len(list.Children)
	}

	if events() != 2 {
		t.Fatalf("the order starts with 2 events, got %d", events())
	}
	app.Tap("Advance the order")
	app.Tap("Advance the order")
	if events() != 4 || !grmobtest.HasText(app.Tree(), "Delivered") {
		t.Fatal("two advances should reach Delivered")
	}
	// Disabled at the end: the handler stays registered but the flow stops.
	app.Tap("Advance the order")
	if events() != 4 {
		t.Fatal("the order cannot advance past Delivered")
	}
	grmobtest.NoConcerns(t)
}

// --- 4.17 Menus & searchable selects ----------------------------------------

// openSheets returns every visible Modal. Each menu in 4.17 carries its own,
// closed ones included, so "the" sheet is the one that is showing.
func openSheets(root *node) []*node {
	return grmobtest.FindAll(root, func(n *node) bool {
		return n.Type == "Modal" && n.Props["visible"] == true
	})
}

// tapInSheet taps the button with this label inside the one open sheet. The
// labels repeat across the rows' closed menus, so a search of the whole tree
// could land on a button nobody can see.
func tapInSheet(t *testing.T, app *grmobtest.Driver, label string) {
	t.Helper()
	open := openSheets(app.Tree())
	if len(open) != 1 {
		t.Fatalf("%d sheets open, want exactly 1", len(open))
	}
	n := grmobtest.Find(open[0], func(n *node) bool {
		return n.Type == "Button" && n.Props["label"] == label
	})
	if n == nil {
		t.Fatalf("no Button labeled %q in the open sheet", label)
	}
	app.Manager().DispatchCallback(n.Props["onClick"].(string))
}

// menuNoteTitles returns the note titles in row order, skipping the Modals:
// each row's sheet repeats the note's title as its heading.
func menuNoteTitles(root *node) []string {
	var out []string
	var walk func(*node)
	walk = func(n *node) {
		if n.Type == "Modal" {
			return
		}
		if n.Type == "Text" {
			switch n.Props["content"] {
			case "Groceries", "Trip ideas", "Books to read":
				out = append(out, n.Props["content"].(string))
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(root)
	return out
}

func TestMenusLessonRowMenusPinDeleteAndRestore(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Menus & searchable selects")

	want := func(why string, titles ...string) {
		t.Helper()
		if got := menuNoteTitles(app.Tree()); !slices.Equal(got, titles) {
			t.Fatalf("%s: rows = %v, want %v", why, got, titles)
		}
	}
	if n := len(openSheets(app.Tree())); n != 0 {
		t.Fatalf("%d sheets open at start, want none", n)
	}
	want("newest first", "Trip ideas", "Groceries", "Books to read")

	tapLabelled(t, app, "Actions for Books to read")
	tapInSheet(t, app, "Pin to top")
	if n := len(openSheets(app.Tree())); n != 0 {
		t.Fatal("picking an item must close the menu")
	}
	want("a pinned note leads", "Books to read", "Trip ideas", "Groceries")

	// Cancel closes without acting.
	tapLabelled(t, app, "Actions for Trip ideas")
	tapInSheet(t, app, "Cancel")
	if n := len(openSheets(app.Tree())); n != 0 {
		t.Fatal("Cancel must close the menu")
	}

	// Deleting a row changes the row count under one open-state; the next
	// row's menu still opens and is still the only one showing.
	tapLabelled(t, app, "Actions for Trip ideas")
	tapInSheet(t, app, "Delete")
	want("Trip ideas deleted", "Books to read", "Groceries")
	if !grmobtest.HasText(app.Tree(), "✓ deleted Trip ideas") {
		t.Fatal("Delete should report itself")
	}
	tapLabelled(t, app, "Actions for Groceries")
	if n := len(openSheets(app.Tree())); n != 1 {
		t.Fatalf("%d sheets open after a delete, want the one just opened", n)
	}
	tapInSheet(t, app, "Cancel")

	app.Tap("Restore deleted notes")
	want("restored", "Books to read", "Trip ideas", "Groceries")
	grmobtest.NoConcerns(t)
}

func TestMenusLessonSortPickerChecksTheCurrentOrder(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Menus & searchable selects")

	if trigger := grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Type == "Button" && n.Style != nil && n.Style.AccessibilityLabel == "Sort: Newest"
	}); trigger == nil || trigger.Style.AccessibilityHasPopup != core.PopupDialog {
		t.Fatal("the sort menu's trigger says it opens a dialog")
	}
	tapLabelled(t, app, "Sort: Newest")
	sheet := openSheets(app.Tree())
	if len(sheet) != 1 {
		t.Fatalf("%d sheets open, want the sort menu", len(sheet))
	}
	if grmobtest.Find(sheet[0], func(n *node) bool {
		return n.Type == "Button" && n.Props["label"] == "✓ Newest" &&
			n.Style != nil && n.Style.AccessibilityLabel == "Newest" &&
			n.Style.AccessibilityCurrent == core.CurrentTrue
	}) == nil {
		t.Fatal("the current order is checked and states itself as the current one")
	}

	tapInSheet(t, app, "Title")
	if got := menuNoteTitles(app.Tree()); !slices.Equal(got, []string{"Books to read", "Groceries", "Trip ideas"}) {
		t.Fatalf("sorted by title: rows = %v", got)
	}
	if !grmobtest.HasText(app.Tree(), "✓ sorted by title") {
		t.Fatal("the pick should report itself")
	}

	tapLabelled(t, app, "Sort: Title")
	tapInSheet(t, app, "✓ Title")
	if n := len(openSheets(app.Tree())); n != 0 {
		t.Fatal("picking the checked item still closes the menu")
	}
	grmobtest.NoConcerns(t)
}

// countryField is 4.17's SearchableSelect input, found by its name.
func countryField(t *testing.T, root *node) *node {
	t.Helper()
	n := grmobtest.Find(root, func(n *node) bool {
		return n.Type == "Input" && n.Style != nil && n.Style.AccessibilityLabel == "Country"
	})
	if n == nil {
		t.Fatal("no Country field in the lesson")
	}
	return n
}

// countryOptions returns the labels of the rows in the Country listbox, or nil
// when the list is shut.
func countryOptions(root *node) []string {
	lb := grmobtest.Find(root, func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityRole == core.RoleListBox &&
			n.Style.AccessibilityLabel == "Country suggestions"
	})
	if lb == nil {
		return nil
	}
	var out []string
	for _, c := range lb.Children {
		if c.Style != nil && c.Style.AccessibilityRole == core.RoleOption {
			out = append(out, c.Style.AccessibilityLabel)
		}
	}
	return out
}

func TestSearchableSelectLessonFiltersPicksAndClears(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Menus & searchable selects")

	typeCountry := func(text string) {
		t.Helper()
		app.Manager().DispatchTextCallback(countryField(t, app.Tree()).Props["onChange"].(string), text)
	}

	if countryOptions(app.Tree()) != nil || !grmobtest.HasText(app.Tree(), "Ships to: nothing chosen yet") {
		t.Fatal("the select starts shut with nothing chosen")
	}

	// "an" matches six; MaxResults 5 shows five and the status says so.
	typeCountry("an")
	want := []string{"Canada", "France", "Germany", "Ghana", "Japan"}
	if got := countryOptions(app.Tree()); !slices.Equal(got, want) {
		t.Fatalf("\"an\" lists %v, want %v", got, want)
	}
	if !grmobtest.HasText(app.Tree(), "5 of 6 matches") {
		t.Fatal("the status line should say five of six matched")
	}
	// The field is the combobox, pointing at the list it filters.
	if f := countryField(t, app.Tree()); f.Style.AccessibilityRole != core.RoleComboBox ||
		f.Style.AccessibilityExpanded != core.ExpandedOpen ||
		f.Style.AccessibilityControls == "" {
		t.Fatalf("the Country field should be an expanded combobox controlling its list, got %+v", f.Style)
	}

	tapLabelled(t, app, "Japan")
	cur := app.Tree()
	if !grmobtest.HasText(cur, "Ships to: Japan") || countryField(t, cur).Props["value"] != "Japan" {
		t.Fatal("a pick sets the value and writes the label into the field")
	}
	if countryOptions(cur) != nil {
		t.Fatal("the pick closes the list")
	}

	// A disabled option is listed and refuses the pick.
	typeCountry("antar")
	if got := countryOptions(app.Tree()); !slices.Equal(got, []string{"Antarctica"}) {
		t.Fatalf("\"antar\" lists %v", got)
	}
	tapLabelled(t, app, "Antarctica")
	if !grmobtest.HasText(app.Tree(), "Ships to: Japan") {
		t.Fatal("a disabled option must not be chosen")
	}

	typeCountry("zz")
	if countryOptions(app.Tree()) != nil || !grmobtest.HasText(app.Tree(), "No matches") {
		t.Fatal("no matches shows no list and says so")
	}

	tapLabelled(t, app, "Clear Country")
	cur = app.Tree()
	if !grmobtest.HasText(cur, "Ships to: nothing chosen yet") || countryField(t, cur).Props["value"] != "" {
		t.Fatal("Clear empties the field and the choice")
	}
	grmobtest.NoConcerns(t)
}

// The Country field is first in a two-field order, so its return key is Next;
// the list is not a field and is not in the order.
func TestSearchableSelectLessonReturnKeyMovesToCity(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Menus & searchable selects")

	app.Manager().DispatchTextCallback(countryField(t, app.Tree()).Props["onChange"].(string), "an")
	field := countryField(t, app.Tree())
	if field.Props["imeAction"] != "next" {
		t.Fatalf("Country's return key = %v, want next", field.Props["imeAction"])
	}
	app.Manager().DispatchCallback(field.Props["onSubmit"].(string))
	city := grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Type == "Input" && n.Style != nil && n.Style.AccessibilityLabel == "City"
	})
	if city == nil || city.Props["focusAction"] != "focus" {
		t.Fatal("Next on Country should put focus on City")
	}
	grmobtest.NoConcerns(t)
}

// --- 4.18 Drawers ------------------------------------------------------------

// drawerLayers returns the demo drawer's two ZStack layers: the screen Box and
// the Row holding the panel and the scrim.
func drawerLayers(t *testing.T, app *grmobtest.Driver) (screen, layer *node) {
	t.Helper()
	stack := grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Type == "ZStack" && len(n.Children) == 2 &&
			len(n.Children[1].Children) == 2 &&
			n.Children[1].Children[0].Style != nil &&
			n.Children[1].Children[0].Style.AccessibilityLabel == "Notebook"
	})
	if stack == nil {
		t.Fatal("no drawer ZStack with a panel named Notebook")
	}
	return stack.Children[0], stack.Children[1]
}

// drawerIsOpen reads the open state from the panel layer, which is displayed
// either way so that it can slide and is inert while shut, and checks the
// panel's offset and the screen layer's hidden flag agree with it.
func drawerIsOpen(t *testing.T, app *grmobtest.Driver) bool {
	t.Helper()
	screen, layer := drawerLayers(t, app)
	open := !layer.Style.Inert
	if screen.Style.AccessibilityHidden != open {
		t.Fatalf("panel open=%v but screen hidden=%v; they must agree", open, screen.Style.AccessibilityHidden)
	}
	if offscreen := layer.Children[0].Style.TranslateX != ""; offscreen == open {
		t.Fatalf("panel open=%v but translated=%v; an open panel sits at its place", open, offscreen)
	}
	return open
}

// focusActionOf is the focus command the node labelled name carries, or "".
func focusActionOf(t *testing.T, app *grmobtest.Driver, name string) string {
	t.Helper()
	n := grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityLabel == name
	})
	if n == nil {
		t.Fatalf("no node labelled %q", name)
	}
	a, _ := n.Props["focusAction"].(string)
	return a
}

func TestDrawersLessonPicksASectionAndCloses(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Drawers")

	if drawerIsOpen(t, app) {
		t.Fatal("the drawer must start shut")
	}
	if !grmobtest.HasText(app.Tree(), "Showing Inbox") {
		t.Fatal("the first section shows first")
	}

	tapLabelled(t, app, "Open navigation")
	if !drawerIsOpen(t, app) {
		t.Fatal("☰ must open the drawer")
	}
	if got := focusActionOf(t, app, "Close Notebook"); got != "focus" {
		t.Errorf("opening must focus the ✕, its focusAction = %q", got)
	}
	// The current section states CurrentPage; picking another moves it.
	if grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityLabel == "Inbox" &&
			n.Style.AccessibilityCurrent == core.CurrentPage
	}) == nil {
		t.Fatal("the drawer's current section must state CurrentPage")
	}
	tapLabelled(t, app, "Inbox")
	if drawerIsOpen(t, app) {
		t.Fatal("picking a destination must close the drawer")
	}
	if got := focusActionOf(t, app, "Open navigation"); got != "focus" {
		t.Errorf("dismissing must hand focus back to the ☰, its focusAction = %q", got)
	}

	tapLabelled(t, app, "Open navigation")
	tapLabelled(t, app, "Starred")
	if drawerIsOpen(t, app) || !grmobtest.HasText(app.Tree(), "Showing Starred") {
		t.Fatal("picking Starred must show it and close the drawer")
	}
	if grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityLabel == "Starred" &&
			n.Style.AccessibilityCurrent == core.CurrentPage
	}) == nil {
		t.Error("Starred must now be the current row")
	}
	grmobtest.NoConcerns(t)
}

func TestDrawersLessonClosesOnTheCrossAndTheScrim(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Drawers")

	tapLabelled(t, app, "Open navigation")
	tapLabelled(t, app, "Close Notebook")
	if drawerIsOpen(t, app) {
		t.Fatal("the ✕ must close the drawer")
	}

	tapLabelled(t, app, "Open navigation")
	_, layer := drawerLayers(t, app)
	scrim := layer.Children[1]
	if !scrim.Style.AccessibilityHidden {
		t.Error("the scrim must be hidden from assistive technology")
	}
	app.Manager().DispatchCallback(scrim.Props["onClick"].(string))
	if drawerIsOpen(t, app) {
		t.Fatal("a scrim tap must close the drawer")
	}
	if !grmobtest.HasText(app.Tree(), "Showing Inbox") {
		t.Error("closing without a pick must leave the section alone")
	}
	grmobtest.NoConcerns(t)
}

// 4.21 reads the process-wide window record, so the test sets one: a
// book-style foldable half-opened like a book. The readout must name the
// posture and the fold, and the TwoPane demo must split at the hinge rather
// than by its 0.4 ratio.
//
// The report is sent after newApp and before the first render, which is
// when a host sends its boot report too: grmobtest resets the record when it
// opens the app, so a report sent before would be dropped, and it resets it
// again when the test ends, so no later test reads this fold.
func TestFoldablesLessonReadsTheWindowAndSplitsAtTheHinge(t *testing.T) {
	app := newApp(t)
	core.ReceiveWindow(core.Window{Width: 841, Height: 673, HasFold: true,
		Fold: core.Fold{State: core.FoldHalfOpened, Orientation: core.FoldVertical, Separating: true,
			Bounds: core.WindowRect{X: 420, Height: 673}}})
	openLesson(t, app, "Foldables and window size")

	root := app.Tree()
	for _, want := range []string{"841 × 673", "medium", "book", "half_opened, vertical at x 420, separating"} {
		if !grmobtest.HasText(root, want) {
			t.Errorf("the readout does not show %q", want)
		}
	}
	if grmobtest.Find(root, func(n *node) bool { return n.Style != nil && n.Style.Width == "420.00px" }) == nil {
		t.Error("the TwoPane demo did not size its first pane to the hinge")
	}

	app.Tap("Trip ideas")
	if !hasTextContaining(app.Tree(), "A lake with a short trail") {
		t.Error("picking a note must show it in the detail pane")
	}

	// Folding shut is a window change the lesson hears with no tap: the
	// record's subscribers re-render it.
	core.ReceiveWindow(core.Window{Width: 411, Height: 891})
	root = app.Tree()
	if !grmobtest.HasText(root, "compact") || !grmobtest.HasText(root, "none") {
		t.Error("a folded window must read compact with no fold")
	}

	// The keyboard is a window report like the others: down until a host says
	// it is up, whatever has focus.
	if !grmobtest.HasText(root, "down") {
		t.Error("the readout must say the keyboard is down")
	}
	core.ReceiveWindow(core.Window{Width: 411, Height: 891, KeyboardUp: true})
	if !grmobtest.HasText(app.Tree(), "up") {
		t.Error("the readout must follow the keyboard coming up")
	}
	grmobtest.NoConcerns(t)
}

// --- 4.22 The floating action button -----------------------------------------

func TestFABLessonFloatsTheDiscAndAddsNotes(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "The floating action button")

	root := app.Tree()
	if !grmobtest.HasText(root, "3 notes") {
		t.Fatal("the demo starts with three notes")
	}
	// The disc floats: it is the bottom-end layer of a ZStack whose other
	// layer fills the stack, the shape Screen.Floating builds.
	// Found by what its top layer holds rather than as the first two-layer
	// stack. Every codeBlock was once a two-layer ZStack too (its Copy button).
	stack := grmobtest.Find(root, func(n *node) bool {
		return n.Type == "ZStack" && len(n.Children) == 2 &&
			grmobtest.Find(n.Children[1], func(c *node) bool {
				return c.Style != nil && c.Style.AccessibilityLabel == "New note"
			}) != nil
	})
	if stack == nil {
		t.Fatal("the demo draws a two-layer ZStack")
	}
	// The test's node mirrors only the style fields lessons have needed so
	// far; the width is among them and stands for the pair, and the placement
	// is pinned by comps' own Screen tests.
	if base := stack.Children[0]; base.Style == nil || base.Style.Width != "100%" {
		t.Error("the content layer must fill the stack")
	}
	if disc := grmobtest.Find(stack.Children[1], func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityLabel == "New note"
	}); disc == nil || disc.Style.BorderRadius != 28 {
		t.Error("the top layer holds the 56-point disc")
	}

	tapLabelled(t, app, "New note")
	if !grmobtest.HasText(app.Tree(), "4 notes") {
		t.Fatal("tapping the FAB adds a note")
	}
	grmobtest.NoConcerns(t)
}

// 4.23. The lesson's claim is that the error-correction level changes the
// symbol: more redundancy needs a bigger symbol for the same payload, which at
// a fixed drawn width is what shrinks the modules. The Canvas's viewBox is that
// symbol's module count plus its quiet zone, so it is the number to watch — and
// it is a prop rather than anything in the tree's text, which is why the demo
// is checked here rather than by its caption alone.
func TestQRCodeLessonRedrawsTheSymbolPerLevel(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Codes a camera can read")

	symbol := func() (*node, float64) {
		t.Helper()
		n := grmobtest.Find(app.Tree(), func(n *node) bool {
			return n.Type == "Canvas" && n.Style != nil && n.Style.AccessibilityLabel == "Scan to pair this device"
		})
		if n == nil {
			t.Fatal("the demo draws a named QR code")
		}
		view, ok := n.Props["vw"].(float64)
		if !ok {
			t.Fatalf("the canvas has no viewBox width: %#v", n.Props)
		}
		return n, view
	}

	// The lesson opens on M, the widget's own default, and the code is two
	// shapes: the light field and one path holding every dark module.
	code, atMedium := symbol()
	if len(code.Children) != 2 {
		t.Errorf("%d shapes, want the light field and one path of modules", len(code.Children))
	}
	if !hasTextContaining(app.Tree(), "Level M recovers") {
		t.Error("the lesson opens on the widget's own default level")
	}

	// L holds less back, so the same payload fits in a smaller symbol; H holds
	// more back and needs a larger one.
	tapLabelled(t, app, "Level L")
	if _, atLow := symbol(); atLow >= atMedium {
		t.Errorf("L gives a %v-unit symbol and M %v; less redundancy must not cost more room", atLow, atMedium)
	}
	tapLabelled(t, app, "Level H")
	_, atHigh := symbol()
	if atHigh <= atMedium {
		t.Errorf("H gives a %v-unit symbol and M %v; more redundancy must cost room", atHigh, atMedium)
	}
	if !hasTextContaining(app.Tree(), "Level H recovers") {
		t.Error("the caption follows the selection")
	}

	grmobtest.NoConcerns(t)
}

// 4.24. The lesson's two claims that a tree can answer without waiting out a
// real ten seconds: moving Until forward *is* the restart (the reading goes
// back to the top with no reset call anywhere), and the stopwatch's controls
// are the caller's three assignments rather than anything the widget holds.
//
// OnDone's once-per-crossing is not driven here — it costs ten wall-clock
// seconds and comps' own TestCountdownFiresOnDoneOnceOnTheCrossing pins it
// against a controlled deadline. What this checks is that the demo is wired to
// it at all: the caption exists and starts at zero.
func TestTimersLessonRestartsTheDeadlineAndBanksTheStopwatch(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Counting down, counting up")

	// The digits are Text nodes named by the spoken duration, which is what
	// tells the two widgets apart: one says "remaining", the other "elapsed".
	reading := func(sense string) *node {
		t.Helper()
		n := grmobtest.Find(app.Tree(), func(n *node) bool {
			return n.Type == "Text" && n.Style != nil &&
				strings.HasSuffix(n.Style.AccessibilityLabel, sense)
		})
		if n == nil {
			t.Fatalf("no timer whose label ends in %q", sense)
		}
		return n
	}
	digits := func(sense string) string {
		t.Helper()
		s, _ := reading(sense).Props["content"].(string)
		return s
	}

	// The deadline is set on the mount pass, so the lesson opens at the top of
	// its ten seconds.
	if got := digits("remaining"); got != "0:10" {
		t.Errorf("countdown opens at %q, want 0:10", got)
	}
	if !grmobtest.HasText(app.Tree(), "Ran out 0 times") {
		t.Error("the OnDone caption starts at zero")
	}
	if got := digits("elapsed"); got != "0:00" {
		t.Errorf("stopwatch opens at %q, want 0:00", got)
	}

	// The stopwatch's button is the state: Start banks nothing and begins a
	// run, Pause ends it, and the label follows Running both ways.
	app.Tap("Start")
	if grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Type == "Button" && n.Props["label"] == "Pause"
	}) == nil {
		t.Fatal("starting the stopwatch must offer Pause")
	}
	app.Tap("Pause")
	if grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Type == "Button" && n.Props["label"] == "Start"
	}) == nil {
		t.Fatal("pausing must offer Start again")
	}
	app.Tap("Reset")
	if got := digits("elapsed"); got != "0:00" {
		t.Errorf("reset stopwatch reads %q, want 0:00", got)
	}

	// The restart. Nothing is reset: Until moves, and the widget's reading
	// follows it — which is the whole of the claim.
	app.Tap("Restart")
	if got := digits("remaining"); got != "0:10" {
		t.Errorf("restarted countdown reads %q, want 0:10", got)
	}
	grmobtest.NoConcerns(t)
}

// --- 4.25 Date ranges -----------------------------------------------------

// The three claims of 4.25 that only a running tree can make: two taps produce
// one report, the tap after a completed range starts a new one rather than
// moving an end, and Calendar's two fields draw a band on a grid that takes no
// taps at all.
func TestDateRangeLessonMakesASpanInTwoTapsAndRestartsOnTheThird(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Picking a span of days")

	// The summary grid's cells are named by the demo's own DayLabel, which is
	// what tells them from the picker sheet's cells: both grids carry a cell
	// for every day of March 2026, and findNode is depth-first.
	summaryCell := func(day int) *node {
		t.Helper()
		want := fmt.Sprintf("%d March 2026, summary", day)
		n := grmobtest.Find(app.Tree(), func(n *node) bool {
			return n.Style != nil && strings.HasPrefix(n.Style.AccessibilityLabel, want)
		})
		if n == nil {
			t.Fatalf("no cell on the summary grid named %q", want)
		}
		return n
	}
	// A cell in the picker's sheet: the same date, under the default naming.
	sheetCell := func(day int) *node {
		t.Helper()
		want := time.Date(2026, time.March, day, 12, 0, 0, 0, time.UTC).
			Format("Monday, January 2, 2006")
		n := grmobtest.Find(app.Tree(), func(n *node) bool {
			_, clickable := n.Props["onClick"].(string)
			return clickable && n.Style != nil &&
				strings.HasPrefix(n.Style.AccessibilityLabel, want)
		})
		if n == nil {
			t.Fatalf("no tappable cell named %q", want)
		}
		return n
	}
	tapDay := func(day int) {
		t.Helper()
		app.Manager().DispatchCallback(sheetCell(day).Props["onClick"].(string))
	}

	if !hasTextContaining(app.Tree(), "Nothing booked") {
		t.Fatal("the lesson should open with an empty field")
	}
	tapRow(t, app, "Choose your nights")

	// One tap reports nothing: the half-made range is the widget's.
	tapDay(16)
	if !hasTextContaining(app.Tree(), "Nothing booked") {
		t.Fatal("the first tap must not report a range")
	}

	// The second completes it, in the order the two taps make sense in
	// regardless of which was tapped first — this one is deliberately the
	// earlier day, which is the out-of-order case.
	tapDay(13)
	cur := app.Tree()
	if !hasTextContaining(cur, "Fri 13 Mar → Mon 16 Mar · 3 nights") {
		t.Fatal("two taps should report one ordered span, and the caption should count its nights")
	}
	if !hasTextContaining(cur, "Mar 13, 2026 – Mar 16, 2026") {
		t.Fatal("the field's trigger should summarize the span the picker just reported")
	}

	// The band reaches the grid that takes no taps: the two ends wear a fill
	// and keep their corners, the days between wear one and give theirs up.
	for _, day := range []int{13, 16} {
		if cell := summaryCell(day); cell.Style.Background == "" || cell.Style.BorderRadius == 0 {
			t.Errorf("summary cell %d is fill %q radius %v, want an endpoint's pill",
				day, cell.Style.Background, cell.Style.BorderRadius)
		}
	}
	for _, day := range []int{14, 15} {
		cell := summaryCell(day)
		if cell.Style.Background == "" {
			t.Errorf("summary cell %d carries no band", day)
		}
		if cell.Style.BorderRadius != 0 {
			t.Errorf("summary cell %d keeps radius %v; the band's interior squares off so a run of it tiles",
				day, cell.Style.BorderRadius)
		}
	}
	if cell := summaryCell(12); cell.Style.Background != "" {
		t.Errorf("summary cell 12 is outside the span and is filled %q", cell.Style.Background)
	}
	// And nothing on it can be picked, which is the point of drawing it: the
	// two fields are display. The cells still carry a handler — Calendar pairs
	// core.Disabled with a registered no-op so a tap already in flight lands
	// somewhere — so the claim is the disabled state, not a missing callback.
	if !summaryCell(14).Style.Disabled {
		t.Error("the summary grid has no OnSelect, so every cell in it should be inert")
	}

	// The third tap starts a new range rather than moving the nearer end.
	tapRow(t, app, "Mar 13, 2026")
	tapDay(20)
	if !hasTextContaining(app.Tree(), "Mar 13, 2026 – Mar 16, 2026") {
		t.Fatal("the tap after a completed range starts a new one and reports nothing yet")
	}
	tapDay(22)
	if !hasTextContaining(app.Tree(), "Fri 20 Mar → Sun 22 Mar · 2 nights") {
		t.Fatal("the fourth tap should complete the new span")
	}

	grmobtest.NoConcerns(t)
}

// --- 4.26 Time of day -----------------------------------------------------

// The claims of 4.26 that only a running tree can make: a pick is reported at
// once with no sheet and no confirm, a DatePicker and a TimePicker edit one
// time.Time without disturbing each other's half, and the 24-hour switch
// reconfigures the field and the clock with the one word.
func TestTimePickerLessonReportsEachPickAndKeepsTheDate(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Picking a time of day")

	// The field's pickers in order — hour, minute, and the period when the
	// clock is a 12-hour one. The lesson has no other Select on the screen.
	selects := func() []*node {
		return grmobtest.FindAll(app.Tree(), func(n *node) bool { return n.Type == "Select" })
	}
	pick := func(i int, value string) {
		t.Helper()
		sels := selects()
		if i >= len(sels) {
			t.Fatalf("select %d of %d", i, len(sels))
		}
		app.Manager().DispatchTextCallback(sels[i].Props["onChange"].(string), value)
	}

	if !hasTextContaining(app.Tree(), "Holding Wed 11 Mar 2026, 09:30") {
		t.Fatal("the lesson should open holding half past nine on the demo's today")
	}
	if n := len(selects()); n != 3 {
		t.Fatalf("selects = %d, want hour, minute and AM/PM on the 12-hour default", n)
	}

	// One pick, one report, on the same day: no sheet was opened to make it.
	pick(0, "4")
	pick(2, "pm")
	if !hasTextContaining(app.Tree(), "Holding Wed 11 Mar 2026, 16:30") {
		t.Fatal("an hour pick and a period pick should each land at once, on the same date")
	}

	// The date half moves the day and leaves the clock alone.
	tapRow(t, app, "Mar 11, 2026")
	cell := grmobtest.Find(app.Tree(), func(n *node) bool {
		_, clickable := n.Props["onClick"].(string)
		return clickable && n.Style != nil &&
			strings.HasPrefix(n.Style.AccessibilityLabel, "Friday, March 20, 2026")
	})
	if cell == nil {
		t.Fatal("no tappable cell for the 20th in the date sheet")
	}
	app.Manager().DispatchCallback(cell.Props["onClick"].(string))
	if !hasTextContaining(app.Tree(), "Holding Fri 20 Mar 2026, 16:30") {
		t.Fatal("picking a date should keep the time the TimePicker set")
	}

	// One word for both: the period picker goes, and the clock's marker with it.
	// The marker is asserted present first, so its absence below means the
	// switch removed it rather than that it was never drawn.
	if !grmobtest.HasText(app.Tree(), "PM") {
		t.Fatal("the 12-hour DigitalClock should draw a PM marker at 16:30")
	}
	tapRowTitled(t, app, "24-hour clock")
	cur := app.Tree()
	if n := len(grmobtest.FindAll(cur, func(n *node) bool { return n.Type == "Select" })); n != 2 {
		t.Errorf("selects = %d on a 24-hour clock, want hour and minute only", n)
	}
	if grmobtest.HasText(cur, "PM") {
		t.Error("the DigitalClock should drop its marker under the same switch")
	}
	grmobtest.NoConcerns(t)
}

// --- 4.27 Seven small pieces ----------------------------------------------

// Every piece on the order screen does its one job: a crumb reports its
// ancestor, the receipt opens and closes, the password reveals and hides
// again, and visiting the Inbox clears its badge because the count is the
// caller's.
func TestSmallPiecesLessonDrivesEachPiece(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Seven small pieces")

	cur := app.Tree()
	if hasTextContaining(cur, "Back to") {
		t.Fatal("no crumb has been tapped yet")
	}
	if grmobtest.Find(cur, func(n *node) bool { return n.Type == "Button" && n.Props["label"] == "#40121" }) != nil {
		t.Error("the current crumb should not be a button")
	}
	app.Tap("Orders")
	if !grmobtest.HasText(app.Tree(), "Back to Orders.") {
		t.Error("tapping the first crumb should report it")
	}

	// The facts and the facepile are named for a reader.
	cur = app.Tree()
	if grmobtest.Find(cur, func(n *node) bool { return n.Style != nil && n.Style.AccessibilityLabel == "Total, $42.10" }) == nil {
		t.Error("a fact should be one named item")
	}
	if grmobtest.Find(cur, func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityLabel == "Ada Lovelace, Grace Hopper, Katherine Johnson and 3 others"
	}) == nil {
		t.Error("the avatar stack should be one picture naming who is drawn and counting the rest")
	}

	// The receipt: shut, open, shut.
	lightbox := func() *node {
		return grmobtest.Find(app.Tree(), func(n *node) bool {
			return n.Type == "Modal" && grmobtest.HasText(n, "Receipt #40121")
		})
	}
	if lightbox().Props["visible"] != false {
		t.Fatal("the lightbox should start shut")
	}
	app.Tap("View receipt")
	if lightbox().Props["visible"] != true {
		t.Fatal("View receipt should open the lightbox")
	}
	app.Tap("✕")
	if lightbox().Props["visible"] != false {
		t.Error("the close button should shut it")
	}

	// The password: dots, then text, then dots, with the same name throughout.
	inputType := func() string {
		n := grmobtest.Find(app.Tree(), func(n *node) bool {
			return (n.Type == "Input" || n.Type == "InputPassword") && n.Style != nil && n.Style.AccessibilityLabel == "Password"
		})
		if n == nil {
			t.Fatal("no password input")
		}
		return n.Type
	}
	if got := inputType(); got != "InputPassword" {
		t.Fatalf("input = %q, want the dots first", got)
	}
	app.Tap("Show")
	if got := inputType(); got != "Input" {
		t.Errorf("after Show the input = %q, want the text in the open", got)
	}
	app.Tap("Hide")
	if got := inputType(); got != "InputPassword" {
		t.Errorf("after Hide the input = %q", got)
	}

	// The badge is the lesson's count, drawn; visiting the Inbox reads it.
	inbox := func() *node {
		return grmobtest.Find(app.Tree(), func(n *node) bool {
			return n.Style != nil && strings.HasPrefix(n.Style.AccessibilityLabel, "Inbox")
		})
	}
	if got := inbox().Style.AccessibilityLabel; got != "Inbox, 3 unread" {
		t.Fatalf("inbox name = %q, want the count in it", got)
	}
	if !grmobtest.HasText(inbox(), "3") {
		t.Fatal("the badge should be drawn")
	}
	app.Manager().DispatchCallback(inbox().Props["onClick"].(string))
	if got := inbox().Style.AccessibilityLabel; got != "Inbox" {
		t.Errorf("inbox name after visiting = %q, want the badge gone", got)
	}
	if grmobtest.HasText(inbox(), "3") {
		t.Error("the badge should clear once the Inbox is visited")
	}
	grmobtest.NoConcerns(t)
}

// --- 4.28 Heat and spread -------------------------------------------------

// Logging a workout steps today's cell up and changes the calendar's sentence;
// the bin target re-bins the histogram on round edges.
func TestHeatAndSpreadLessonDrivesTheCharts(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Heat and spread")

	summary := func(prefix string) string {
		t.Helper()
		n := grmobtest.Find(app.Tree(), func(n *node) bool {
			return n.Style != nil && strings.HasPrefix(n.Style.AccessibilityLabel, prefix)
		})
		if n == nil {
			t.Fatalf("no chart announced as %q…", prefix)
		}
		return n.Style.AccessibilityLabel
	}

	before := summary("Workouts: ")
	if !strings.Contains(before, "over 17 weeks") {
		t.Fatalf("calendar summary = %q, want seventeen weeks", before)
	}
	for range 6 {
		app.Tap("Log a workout")
	}
	after := summary("Workouts: ")
	if after == before {
		t.Error("logging workouts should change the calendar's sentence")
	}
	if !strings.Contains(after, "most on Wed 11 Mar 2026") {
		t.Errorf("after six extra today, summary = %q, want today the busiest", after)
	}
	if !grmobtest.HasText(app.Tree(), "Today: 6 logged by you.") {
		t.Error("the caption should count the taps")
	}

	if got := summary("Orders by hour: "); !strings.Contains(got, "1 cell with no data") {
		t.Errorf("matrix summary = %q, want the missing slot counted", got)
	}

	auto := summary("Response time (ms): ")
	app.Tap("4")
	four := summary("Response time (ms): ")
	if four == auto {
		t.Error("a bin target of 4 should re-bin the histogram")
	}
	if !strings.Contains(four, "in 3 bins") && !strings.Contains(four, "in 4 bins") {
		t.Errorf("summary = %q, want at most four bins", four)
	}
	grmobtest.NoConcerns(t)
}

// 4.30. Headless there is no player, but core records a load optimistically,
// which is enough to see the widget recognize its own track: Play turns into
// "Loading…" and the controls that drive a stream come alive. The shared
// record is reset afterwards, since it outlives the test.
func TestAudioPlayerLessonLoadsItsTrack(t *testing.T) {
	t.Cleanup(core.AudioStop)
	app := newApp(t)
	openLesson(t, app, "An audio player")

	skip := func() *node {
		t.Helper()
		n := grmobtest.Find(app.Tree(), func(n *node) bool {
			return n.Type == "Button" && n.Style != nil && n.Style.AccessibilityLabel == "Back 15 seconds"
		})
		if n == nil {
			t.Fatal("the back button is missing")
		}
		return n
	}
	if !skip().Style.Disabled {
		t.Error("before loading, skip has no stream to act on")
	}
	app.Tap("Play")
	if !grmobtest.HasText(app.Tree(), "Loading…") {
		t.Error("after Play the second line should say the track is loading")
	}
	if skip().Style.Disabled {
		t.Error("with its own track loaded, skip is live")
	}
	grmobtest.NoConcerns(t)
}

// 4.31. The transcript: Ana's second line draws no sender and still speaks
// her name (MessageBubble.Continued), the reader's is named "You", and
// sending appends a bubble of the reader's own.
func TestMessageBubblesLessonSendsAndGroups(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Message bubbles")

	named := func(name string) *node {
		return grmobtest.Find(app.Tree(), func(n *node) bool {
			return n.Style != nil && n.Style.AccessibilityLabel == name
		})
	}
	if named("Ana, Did you see the new release?, 10:41") == nil {
		t.Error("the first line names its sender")
	}
	second := named("Ana, Bubbles are a widget now., 10:41")
	if second == nil {
		t.Fatal("the second of Ana's lines should still speak her name")
	}
	if grmobtest.Find(second, func(n *node) bool { return n.Type == "Text" && n.Props["content"] == "Ana" }) != nil {
		t.Error("the second of Ana's lines draws her name again")
	}
	if named("You, Not yet — what changed?, 10:42") == nil {
		t.Error("the reader's own line is named You")
	}

	in := grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Type == "Input" && n.Props["placeholder"] == "Message…"
	})
	if in == nil {
		t.Fatal("the composer is missing")
	}
	app.Manager().DispatchTextCallback(in.Props["onChange"].(string), "Looks good")
	app.Tap("Send")
	if named("You, Looks good, 10:43") == nil {
		t.Error("sending should append the reader's bubble")
	}
	grmobtest.NoConcerns(t)
}

// 4.32. The long review has a toggle and the short one does not; opening
// lifts the cap; the rating steps by halves and says so.
func TestReadMoreAndHalfStarsLesson(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Read more, and half a star")

	toggles := func() []*node {
		return grmobtest.FindAll(app.Tree(), func(n *node) bool {
			return n.Type == "Button" && n.Style != nil && n.Style.AccessibilityLabel == "Read more"
		})
	}
	if n := len(toggles()); n != 1 {
		t.Fatalf("Read more toggles = %d, want one, under the long review only", n)
	}
	app.Tap("Read more")
	if grmobtest.Find(app.Tree(), func(n *node) bool { return n.Type == "Button" && n.Props["label"] == "Read less" }) == nil {
		t.Error("opening should flip the caption to Read less")
	}

	rating := func() string {
		n := grmobtest.Find(app.Tree(), func(n *node) bool {
			return n.Style != nil && n.Style.AccessibilityLabel == "Average rating"
		})
		if n == nil {
			t.Fatal("the rating is missing")
		}
		return n.Style.AccessibilityValue.Text
	}
	if got := rating(); got != "3.5 of 5" {
		t.Errorf("rating = %q, want 3.5 of 5", got)
	}
	app.Tap("+ 0.5")
	if got := rating(); got != "4 of 5" {
		t.Errorf("after +0.5 rating = %q, want 4 of 5", got)
	}
	grmobtest.NoConcerns(t)
}

// 4.33. The thread opens on the newest page; reaching the top loads the page
// before once, shows the loading caption while it is in flight, and prepends
// it; the start caption appears once the history is exhausted.
func TestMessageThreadLessonLoadsOlderPages(t *testing.T) {
	grmobtest.WithFakeClock(t, func(t *testing.T) {
		app := newApp(t)
		openLesson(t, app, "Message threads")

		list := func() *node {
			return grmobtest.Find(app.Tree(), func(n *node) bool { return n.Type == "List" && n.Props["startAtEnd"] == true })
		}
		if list() == nil {
			t.Fatal("the lesson has no StartAtEnd list")
		}
		if !hasTextContaining(app.Tree(), "12 of 48 messages loaded") {
			t.Fatal("the thread should open on its newest page of 12")
		}
		// waitFor polls the tree, because the pretend fetch lands on a timer.
		waitFor := func(text string) bool {
			for range 60 {
				if hasTextContaining(app.Tree(), text) {
					return true
				}
				time.Sleep(50 * time.Millisecond)
			}
			return false
		}
		for page := 1; page <= 3; page++ {
			id := list().Props["onStartReached"].(string)
			app.Manager().DispatchCallback(id)
			// A second report of the same top, mid-fetch, loads nothing more.
			app.Manager().DispatchCallback(id)
			if !grmobtest.HasText(app.Tree(), "Loading older messages…") {
				t.Fatalf("page %d: reaching the top did not show the loading caption", page)
			}
			want := fmt.Sprintf("%d of 48 messages loaded · %d older page", 12*(page+1), page)
			if !waitFor(want) {
				t.Fatalf("page %d: want %q", page, want)
			}
		}
		if !grmobtest.HasText(app.Tree(), "This is the start of the conversation.") {
			t.Error("with all 48 loaded the caption should say the conversation starts here")
		}
		if _, ok := list().Props["onStartReached"]; ok {
			t.Error("with nothing older the top edge is still wired")
		}
		grmobtest.NoConcerns(t)
	})
}

// 4.34. The indicator stays in the tree when switched off; a reaction tap
// toggles the reader's own and an unheld emoji is not drawn; a vote turns the
// poll's buttons into results that total 100, and the closed poll shows the
// 34 / 33 / 33 split the largest-remainder rule exists for.
func TestChatFamilyLesson(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Typing, reactions and polls")

	labelled := func(name string) *node {
		return grmobtest.Find(app.Tree(), func(n *node) bool {
			return n.Style != nil && n.Style.AccessibilityLabel == name
		})
	}
	button := func(label string) *node {
		return grmobtest.Find(app.Tree(), func(n *node) bool { return n.Type == "Button" && n.Props["label"] == label })
	}

	// The indicator: a status, visible, and still present once switched off.
	status := grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityRole == "status" && n.Style.AccessibilityLabel == "Ana is typing"
	})
	if status == nil || status.Style.Display == "none" {
		t.Fatal("the typing indicator should open visible")
	}
	box := grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Type == "Checkbox" && n.Style != nil && n.Style.AccessibilityLabel == "Ana is typing"
	})
	if box == nil {
		t.Fatal("the typing switch is missing")
	}
	app.Manager().DispatchBoolCallback(box.Props["onToggle"].(string), false)
	status = grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityRole == "status" && n.Style.AccessibilityLabel == "Ana is typing"
	})
	if status == nil || status.Style.Display != "none" {
		t.Error("switched off, the indicator is display none and still in the tree: it owns hooks")
	}

	// Reactions: the unheld 🤔 is not drawn; tapping 🎉 makes it the reader's.
	if button("🤔 0") != nil {
		t.Error("a reaction with no count is not drawn")
	}
	app.Tap("🎉 1")
	if labelled("party popper, 2 reactions") == nil {
		t.Error("tapping 🎉 should add the reader's reaction")
	}
	app.Tap("👍 3")
	if labelled("thumbs up, 2 reactions") == nil {
		t.Error("tapping the reader's own 👍 should take it back off")
	}

	// The closed poll is already showing thirds that total 100.
	for _, want := range []string{
		"Tabs, 34 percent, 1 vote", "Spaces, 33 percent, 1 vote", "Whatever gofmt says, 33 percent, 1 vote",
	} {
		if labelled(want) == nil {
			t.Errorf("the closed poll should read %q", want)
		}
	}

	// The open poll: vote, read the results, reset.
	app.Tap("Spaces")
	if labelled("Spaces, 50 percent, 2 votes, your choice") == nil || labelled("Tabs, 25 percent, 1 vote") == nil {
		t.Error("a vote for Spaces should show 50 / 25 / 25 with the reader's choice marked")
	}
	if button("Spaces") != nil {
		t.Error("the option buttons should be gone once the reader has voted")
	}
	app.Tap("Reset the poll")
	if button("Spaces") == nil {
		t.Error("reset should ask again")
	}
	grmobtest.NoConcerns(t)
}

// 4.35. The tree opens from the caller's map and reports IDs; the two buttons
// under it rewrite the map whole. The wizard blocks on an empty name, offers
// Skip on the empty optional note, keeps the name across Back, and finishes
// through OnFinish. The lesson renders its wizard inside an IfElse and its
// step bodies come and go, so the empty concern list at the end is the
// lesson's own claim (no hook in a body, none in the widgets) under test.
func TestTreeAndWizardLesson(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Trees and wizards")

	labelled := func(name string) *node {
		return grmobtest.Find(app.Tree(), func(n *node) bool {
			return n.Style != nil && n.Style.AccessibilityLabel == name
		})
	}
	button := func(label string) *node {
		return grmobtest.Find(app.Tree(), func(n *node) bool { return n.Type == "Button" && n.Props["label"] == label })
	}
	text := func(s string) *node {
		return grmobtest.Find(app.Tree(), func(n *node) bool { return n.Type == "Text" && n.Props["content"] == s })
	}
	field := func(placeholder string) *node {
		return grmobtest.Find(app.Tree(), func(n *node) bool { return n.Type == "Input" && n.Props["placeholder"] == placeholder })
	}

	// The tree opens with docs open and guide.md chosen; src is shut, so
	// main.go is not in the tree at all.
	if labelled("guide.md") == nil || labelled("main.go") != nil {
		t.Fatal("docs should open expanded and src shut")
	}
	if g := labelled("guide.md"); g.Style.AccessibilityCurrent != "true" {
		t.Errorf("guide.md should be the current item, got %q", g.Style.AccessibilityCurrent)
	}
	tapLabelled(t, app, "src")
	if labelled("main.go") == nil {
		t.Error("tapping src should open it")
	}
	tapLabelled(t, app, "main.go")
	if text("Chosen: src/main.go") == nil {
		t.Error("tapping main.go should choose it by its ID")
	}
	// The empty folder is a branch: it toggles, and draws no list.
	if a := labelled("assets"); a == nil || a.Style.AccessibilityExpanded == "" {
		t.Error("assets has no children and should still state its expansion")
	}

	app.Tap("Collapse all")
	if labelled("guide.md") != nil || labelled("main.go") != nil {
		t.Error("an empty map should shut every branch")
	}
	app.Tap("Reveal core.md")
	if c := labelled("core.md"); c == nil || c.Style.AccessibilityCurrent != "true" {
		t.Error("revealing should open both ancestors and choose the file")
	}

	// The wizard. Step one blocks on the empty name and has no Back.
	if button("Back") != nil {
		t.Error("the first step has no Back")
	}
	if next := button("Next"); next == nil || !next.Style.Disabled {
		t.Fatal("Next should be disabled while the name is empty")
	}
	app.Manager().DispatchTextCallback(field("Ada Lovelace").Props["onChange"].(string), "Grace")
	if next := button("Next"); next == nil || next.Style.Disabled {
		t.Fatal("a name should enable Next")
	}
	app.Tap("Next")

	// Step two is optional: Skip while empty, Next once written.
	if text("Step 2 of 3, optional") == nil || button("Skip") == nil {
		t.Fatal("the empty optional step should offer Skip")
	}
	app.Manager().DispatchTextCallback(field("Happy birthday!").Props["onChange"].(string), "Enjoy")
	if button("Skip") != nil || button("Next") == nil {
		t.Error("a written note should turn Skip back into Next")
	}

	// Back, and the name is still there: it never belonged to the step.
	app.Tap("Back")
	if f := field("Ada Lovelace"); f == nil || f.Props["value"] != "Grace" {
		t.Error("the name should survive leaving and re-entering its step")
	}
	// A done step in the strip is a way forward only to where we have been:
	// step 2 is not done from step 1, so it offers no tap.
	if s := labelled("Step 2: Gift note"); s == nil || s.Props["onClick"] != nil {
		t.Error("an upcoming step should not be tappable")
	}
	app.Tap("Next")
	app.Tap("Next")
	if text("Grace") == nil || text("Enjoy") == nil {
		t.Error("the review should show both values")
	}
	tapLabelled(t, app, "Step 1: Your name, done")
	if field("Ada Lovelace") == nil {
		t.Error("a done step in the strip should go back to it")
	}
	app.Tap("Next")
	app.Tap("Next")
	app.Tap("Finish")
	if grmobtest.Find(app.Tree(), func(n *node) bool {
		c, _ := n.Props["content"].(string)
		return strings.Contains(c, "Order placed for Grace")
	}) == nil {
		t.Error("Finish should place the order")
	}
	if button("Finish") != nil {
		t.Error("the wizard should be gone once the order is placed")
	}
	app.Tap("Start again")
	if next := button("Next"); next == nil || !next.Style.Disabled {
		t.Error("starting again should return to an empty, blocked first step")
	}
	grmobtest.NoConcerns(t)
}

// 4.36. Each demo's control reaches its chart: the convention swaps which
// colour the candles' legend and shapes use without changing the sentence,
// the rates switch takes the percentages off the funnel, the second profile
// adds a legend and a clause to the radar, and Forward moves the waveform's
// playhead. The funnel's stages only shrink, so the empty concern list at
// the end also says the lesson's data does not trip the grows check.
func TestFourMoreChartsLesson(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Four more charts")

	summary := func(prefix string) string {
		t.Helper()
		n := grmobtest.Find(app.Tree(), func(n *node) bool {
			return n.Style != nil && strings.HasPrefix(n.Style.AccessibilityLabel, prefix)
		})
		if n == nil {
			t.Fatalf("no chart announced as %q…", prefix)
		}
		return n.Style.AccessibilityLabel
	}
	// fills are the flat fill colours of the shapes under the chart
	// announced with prefix, in drawing order.
	fills := func(prefix string) []any {
		t.Helper()
		chart := grmobtest.Find(app.Tree(), func(n *node) bool {
			return n.Style != nil && strings.HasPrefix(n.Style.AccessibilityLabel, prefix)
		})
		var out []any
		for _, s := range grmobtest.FindAll(chart, func(n *node) bool { return n.Type == "CanvasShape" }) {
			if f, ok := s.Props["fill"]; ok {
				out = append(out, f)
			}
		}
		return out
	}

	candles := summary("ACME: ")
	if !strings.HasSuffix(candles, "8 up, 2 down.") {
		// Day 6 is a doji and counts as up: it did not close below its open.
		t.Errorf("candles = %q, want 8 up and 2 down", candles)
	}
	if !strings.Contains(candles, "low 101 in 1, high 118 in 10") {
		t.Errorf("candles = %q, want the fortnight's range", candles)
	}
	before := fills("ACME: ")
	app.Tap("Red rises")
	if summary("ACME: ") != candles {
		t.Error("the convention is ink only; the sentence should not change")
	}
	// Rising bodies are drawn before falling ones, so the swap reverses the pair.
	if after := fills("ACME: "); len(before) != 2 || len(after) != 2 ||
		before[0] == before[1] || after[0] != before[1] || after[1] != before[0] {
		t.Errorf("body fills before %v, after %v: want the two colours exchanged", before, after)
	}

	funnel := summary("Checkout: ")
	if !strings.Contains(funnel, "Signed up 744, 62% of the step before") || !strings.HasSuffix(funnel, "8% overall.") {
		t.Errorf("funnel = %q", funnel)
	}
	if !grmobtest.HasText(app.Tree(), "62%") {
		t.Error("rates start shown")
	}
	toggleBool(t, app, "Switch", 0, false)
	if grmobtest.HasText(app.Tree(), "62%") {
		t.Error("the switch should take the rates off")
	}

	if got := summary("Player: "); strings.Contains(got, "Bo") {
		t.Errorf("radar = %q before the rival is added", got)
	}
	if len(fills("Player: ")) != 2 {
		t.Errorf("one filled profile wants a tint and its markers, got %v", fills("Player: "))
	}
	toggleBool(t, app, "Switch", 1, true)
	if got := summary("Player: "); !strings.Contains(got, "Bo, Speed 5, Power 9") {
		t.Errorf("radar = %q, want Bo's clause", got)
	}
	if !grmobtest.HasText(app.Tree(), "Bo") {
		t.Error("two profiles want a legend")
	}

	if got := summary("Audio waveform"); got != "Audio waveform, 30 percent played" {
		t.Errorf("waveform = %q", got)
	}
	app.Tap("Forward")
	app.Tap("Forward")
	if got := summary("Audio waveform"); got != "Audio waveform, 50 percent played" {
		t.Errorf("waveform after two Forwards = %q", got)
	}
	if !grmobtest.HasText(app.Tree(), "50% played.") {
		t.Error("the caption should follow the playhead")
	}
	grmobtest.NoConcerns(t)
}

// 4.37. The budget sheet end to end, through the app: a commit reaches the
// total, a refused one does not, a bool cell toggles the unpaid share, the row
// menu deletes through the caller, and Undo walks back through all of it.
// Keystrokes on their own must leave the total alone, which is the lesson's
// first claim.
func TestEditableGridLesson(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "A grid you can type into")

	total := func() string {
		t.Helper()
		n := grmobtest.Find(app.Tree(), func(n *node) bool {
			s, _ := n.Props["content"].(string)
			return n.Type == "Text" && strings.HasPrefix(s, "Total ")
		})
		if n == nil {
			t.Fatal("no total line")
		}
		return n.Props["content"].(string)
	}
	submit := func() {
		t.Helper()
		n := grmobtest.Find(app.Tree(), func(n *node) bool { return n.Type == "Input" })
		if n == nil {
			t.Fatal("no editor open")
		}
		app.Manager().DispatchCallback(n.Props["onSubmit"].(string))
	}
	editing := func() bool {
		return grmobtest.Find(app.Tree(), func(n *node) bool { return n.Type == "Input" }) != nil
	}

	if got := total(); got != "Total $1622.50, of which $358.50 is unpaid." {
		t.Fatalf("opening total = %q", got)
	}

	// Format is display only: the cell reads $48.00 and the editor opens on 48.
	tapLabelled(t, app, "Amount, row 4, $48.00")
	if n := grmobtest.Find(app.Tree(), func(n *node) bool { return n.Type == "Input" }); n == nil || n.Props["value"] != "48" {
		t.Fatalf("the editor should open on the stored value, got %+v", n)
	}
	typeInto(t, app, "58")
	if got := total(); got != "Total $1622.50, of which $358.50 is unpaid." {
		t.Errorf("a keystroke moved the total: %q", got)
	}
	submit()
	if got := total(); got != "Total $1632.50, of which $368.50 is unpaid." {
		t.Errorf("after the commit, total = %q", got)
	}

	// A refused commit: the editor stays, the message shows, the total holds.
	tapLabelled(t, app, "Amount, row 1, $1200.00")
	typeInto(t, app, "-5")
	submit()
	if !editing() || !grmobtest.HasText(app.Tree(), "An amount cannot be negative.") {
		t.Error("a negative amount should be refused in place, with its message")
	}
	if got := total(); got != "Total $1632.50, of which $368.50 is unpaid." {
		t.Errorf("a refused commit moved the total: %q", got)
	}
	tapLabelled(t, app, "Discard edit")
	if editing() {
		t.Error("✕ should close the editor")
	}

	// One tap on a bool cell, and the unpaid share follows.
	tapLabelled(t, app, "Paid, row 2, not checked")
	if got := total(); got != "Total $1632.50, of which $58.00 is unpaid." {
		t.Errorf("after paying the groceries, total = %q", got)
	}

	// The row menu deletes through the caller.
	tapLabelled(t, app, "Row 3")
	app.Tap("Delete")
	if got := total(); got != "Total $1568.50, of which $58.00 is unpaid." {
		t.Errorf("after deleting the bus pass, total = %q", got)
	}
	tapLabelled(t, app, "Row 1")
	app.Tap("Insert below")
	if grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityLabel == "Item, row 2, empty"
	}) == nil {
		t.Error("Insert below should put an empty row second")
	}

	// Four changes reached the caller, so Undo has four to give back.
	for _, want := range []string{
		"Total $1568.50, of which $58.00 is unpaid.",
		"Total $1632.50, of which $58.00 is unpaid.",
		"Total $1632.50, of which $368.50 is unpaid.",
		"Total $1622.50, of which $358.50 is unpaid.",
	} {
		n := grmobtest.Find(app.Tree(), func(n *node) bool {
			l, _ := n.Props["label"].(string)
			return n.Type == "Button" && strings.HasPrefix(l, "Undo")
		})
		app.Manager().DispatchCallback(n.Props["onClick"].(string))
		if got := total(); got != want {
			t.Errorf("after an undo, total = %q, want %q", got, want)
		}
	}
	grmobtest.NoConcerns(t)
}

// 4.38. The whole pretend payment, through the app: the total follows the
// cart and the currency, Pay goes pending and disabled, a decline comes back
// as an alert with the button live again, and a success leaves the summary
// as a disabled receipt.
func TestStripeCheckoutLesson(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Checkout with Stripe")

	payButton := func() *node {
		t.Helper()
		n := grmobtest.Find(app.Tree(), func(n *node) bool {
			l, _ := n.Props["label"].(string)
			return n.Type == "Button" && (strings.HasPrefix(l, "Pay") || strings.HasPrefix(l, "Redirecting"))
		})
		if n == nil {
			t.Fatal("no Pay button")
		}
		return n
	}
	payLabel := func() string { return payButton().Props["label"].(string) }
	disabled := func() bool { n := payButton(); return n.Style != nil && n.Style.Disabled }

	// 4500 + 2 × 650 + 500 shipping.
	if got := payLabel(); got != "Pay $63.00" {
		t.Fatalf("opening Pay label = %q", got)
	}
	if !grmobtest.HasText(app.Tree(), "2 × $6.50") {
		t.Error("a quantity above one should draw quantity × unit price as the detail line")
	}
	toggleCheckbox(t, app, 0, true)
	if got := payLabel(); got != "Pay $58.00" {
		t.Errorf("with the discount, Pay label = %q", got)
	}

	// The same minor units in the other two kinds of currency.
	app.Tap("JPY")
	if got := payLabel(); got != "Pay ¥5,800" {
		t.Errorf("in yen, Pay label = %q", got)
	}
	app.Tap("KWD")
	if got := payLabel(); got != "Pay KWD 5.800" {
		t.Errorf("in dinars, Pay label = %q", got)
	}
	app.Tap("USD")

	// Pay → pending → declined.
	app.Manager().DispatchCallback(payButton().Props["onClick"].(string))
	if got := payLabel(); got != "Redirecting to Stripe…" || !disabled() {
		t.Errorf("while redirecting the button should say so and be disabled; got %q, disabled %v", got, disabled())
	}
	app.Tap("Card declined")
	if !grmobtest.HasText(app.Tree(), "Your card was declined. Nothing was charged.") {
		t.Error("a decline should come back as the Error line")
	}
	if got := payLabel(); got != "Pay $58.00" || disabled() {
		t.Errorf("after a decline Pay should be live again; got %q, disabled %v", got, disabled())
	}

	// Pay again → pending → paid.
	app.Manager().DispatchCallback(payButton().Props["onClick"].(string))
	if grmobtest.HasText(app.Tree(), "Your card was declined. Nothing was charged.") {
		t.Error("a new attempt should clear the last attempt's error")
	}
	app.Tap("Payment succeeded")
	n := grmobtest.Find(app.Tree(), func(n *node) bool { return n.Type == "Button" && n.Props["label"] == "Paid" })
	if n == nil || n.Style == nil || !n.Style.Disabled {
		t.Errorf("once paid, the button should read Paid and be disabled, got %+v", n)
	}
	app.Tap("Start over")
	if got := payLabel(); got != "Pay $58.00" {
		t.Errorf("Start over should bring Pay back, got %q", got)
	}
	grmobtest.NoConcerns(t)
}

// paragraphText joins a Paragraph's runs, and says whether any run is bold:
// in 4.39 the bold runs are the verse numbers.
func paragraphText(n *node) (text string, bold bool) {
	runs, _ := n.Props["runs"].([]any)
	var b strings.Builder
	for _, r := range runs {
		m, _ := r.(map[string]any)
		s, _ := m["t"].(string)
		b.WriteString(s)
		if _, ok := m["b"]; ok {
			bold = true
		}
	}
	return b.String(), bold
}

// 4.39. The canned passages and the three fetch states: numbers for two
// verses and none for one, the switch that hides them, a skeleton named by
// the reference, and an error whose Retry brings the passage back.
func TestBibleVerseLesson(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Quoting a Bible passage")

	passage := func() (string, bool) {
		t.Helper()
		n := grmobtest.Find(app.Tree(), func(n *node) bool {
			if n.Type != "Paragraph" {
				return false
			}
			s, _ := paragraphText(n)
			return strings.Contains(s, "LORD") || strings.Contains(s, "God so loved")
		})
		if n == nil {
			return "", false
		}
		return paragraphText(n)
	}

	// Psalm 23 opens: two verses, so numbered, and BLB's spelling under it.
	text, bold := passage()
	if !strings.HasPrefix(text, "1 A Psalm of David.") || !strings.Contains(text, "2 He maketh me") || !bold {
		t.Errorf("Psalm 23:1-2 should be numbered, got %q (bold runs: %v)", text, bold)
	}
	if !grmobtest.HasText(app.Tree(), "Psalms 23:1-2 (KJV)") {
		t.Error("the reference line should be BLB's spelling with the translation")
	}
	if grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Type == "Button" && n.Props["label"] == "Read on Blue Letter Bible"
	}) == nil && !grmobtest.HasText(app.Tree(), "Read on Blue Letter Bible") {
		t.Error("the link back to Blue Letter Bible should be drawn")
	}

	toggleCheckbox(t, app, 0, true)
	if text, bold := passage(); strings.HasPrefix(text, "1") || bold {
		t.Errorf("Hide verse numbers should drop them, got %q", text)
	}
	toggleCheckbox(t, app, 0, false)

	// One verse: no number, whatever the switch says.
	app.Tap("John 3:16")
	if text, bold := passage(); !strings.HasPrefix(text, "For God so loved") || bold {
		t.Errorf("a single verse should have no number, got %q", text)
	}

	app.Tap("Loading")
	if grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityLabel == "Loading John 3:16"
	}) == nil {
		t.Error("Loading should draw a skeleton named by the reference")
	}
	if text, _ := passage(); text != "" {
		t.Error("the passage should not be drawn while loading")
	}

	app.Tap("Failed")
	if !hasTextContaining(app.Tree(), "Couldn't reach Blue Letter Bible") {
		t.Error("Failed should draw the error")
	}
	app.Tap("Retry")
	if text, _ := passage(); !strings.HasPrefix(text, "For God so loved") {
		t.Errorf("Retry should bring the passage back, got %q", text)
	}
	grmobtest.NoConcerns(t)
}

// 4.40. The thread through the app: a like flips the chip and its count, a
// reply puts the composer under the comment and the new comment under it
// too, a fold hides a thread, and a reply past MaxDepth still counts its
// level.
func TestDiscussionLesson(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Threaded comments")

	if !grmobtest.HasText(app.Tree(), "6 comments") {
		t.Fatal("the thread should open on 6 comments")
	}
	// The deleted line is an italic run, so a Paragraph rather than a Text.
	if grmobtest.Find(app.Tree(), func(n *node) bool {
		s, _ := paragraphText(n)
		return n.Type == "Paragraph" && s == "This comment was deleted."
	}) == nil {
		t.Error("Dev's comment should be drawn deleted, in its place")
	}

	// Ana's like: ♡ 3, not mine → ♥ 4, mine.
	tapLabelled(t, app, "Like, 3")
	if grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityLabel == "Like, 4" && n.Style.AccessibilitySelected == "true"
	}) == nil {
		t.Error("liking Ana's comment should make it Like, 4 and selected")
	}

	// Reply to Chen, who is already two levels down: past MaxDepth 2.
	tapLabelled(t, app, "Reply to Chen")
	if n := grmobtest.Find(app.Tree(), func(n *node) bool { return n.Type == "Input" }); n == nil || n.Props["placeholder"] != "Reply to Chen…" {
		t.Fatalf("the composer should be answering Chen, got %+v", n)
	}
	typeInto(t, app, "Thanks, both.")
	app.Tap("Post")
	if !grmobtest.HasText(app.Tree(), "7 comments") || !grmobtest.HasText(app.Tree(), "Thanks, both.") {
		t.Fatal("posting should add the reply and count it")
	}
	mine := grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityLabel == "You, reply to Chen, now"
	})
	if mine == nil {
		t.Fatal("the reply should be named as a reply to Chen")
	}
	item := grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityNestingLevel == 4 && grmobtest.HasText(n, "Thanks, both.")
	})
	if item == nil {
		t.Error("a reply past MaxDepth should still be a level deeper in the outline (level 4)")
	}
	if n := grmobtest.Find(app.Tree(), func(n *node) bool { return n.Type == "Input" }); n == nil || n.Props["placeholder"] != "Add a comment…" {
		t.Error("after posting, the composer should go back to the top")
	}

	// Fold Ana's thread: Ben's comment goes, Ana's stays.
	fold := grmobtest.Find(app.Tree(), func(n *node) bool {
		_, ok := n.Props["onClick"].(string)
		return ok && grmobtest.HasText(n, "2 replies")
	})
	if fold == nil {
		t.Fatal("no fold for Ana's two replies")
	}
	app.Manager().DispatchCallback(fold.Props["onClick"].(string))
	if grmobtest.HasText(app.Tree(), "It does on my Pixel. I haven't tried an iPhone.") {
		t.Error("folding Ana's thread should hide Ben's reply")
	}
	if !grmobtest.HasText(app.Tree(), "Does the new build stop the keyboard covering the message box?") {
		t.Error("folding should keep Ana's own comment")
	}
	grmobtest.NoConcerns(t)
}

func TestStockTickerLesson(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "A stock ticker")

	// Pause first, so the 3-second interval cannot step the tape between the
	// reads below; Step then moves it deterministically.
	toggleCheckbox(t, app, 0, true)

	tape := func() *node {
		return grmobtest.Find(app.Tree(), func(n *node) bool {
			return n.Type == "Scroll" && n.Style != nil && n.Style.AccessibilityLabel == "Stock prices"
		})
	}
	firstQuote := func() string {
		for _, c := range tape().Children {
			if c.Style != nil && c.Style.AccessibilityRole == core.RoleButton {
				return c.Style.AccessibilityLabel
			}
		}
		return ""
	}

	// Tick 0 is the listed figures exactly.
	if got := firstQuote(); got != "Apple, AAPL, 189.12, up 1.23, 0.65 percent" {
		t.Fatalf("first quote = %q, want Apple at its opening figures", got)
	}
	if !grmobtest.HasText(tape(), "0.00 (0.00%)") {
		t.Error("TSLA should open unchanged")
	}

	// Step: Start advances, so Microsoft leads.
	app.Tap("Step")
	if got := firstQuote(); !strings.HasPrefix(got, "Microsoft, MSFT, ") {
		t.Errorf("after a step the tape should open on Microsoft, got %q", got)
	}

	// OnTap reports the quote.
	tapLabelled(t, app, firstQuote())
	if !grmobtest.HasText(app.Tree(), "OnTap got Microsoft (MSFT)") {
		t.Error("tapping a quote should show it in the readout")
	}

	// Red rises: a rise's ink becomes the Error role's.
	rise := func() string {
		n := grmobtest.Find(tape(), func(n *node) bool {
			s, _ := n.Props["content"].(string)
			return n.Type == "Text" && strings.HasPrefix(s, "▲ ")
		})
		if n == nil {
			t.Fatal("no rise on the tape")
		}
		return n.Style.TextColor
	}
	if got := rise(); got != comps.VariantSuccess.AsInk(core.DefaultTheme) {
		t.Errorf("rise ink = %q, want the success ink by default", got)
	}
	toggleCheckbox(t, app, 1, true)
	if got := rise(); got != comps.VariantError.AsInk(core.DefaultTheme) {
		t.Errorf("rise ink = %q, want the error ink under Red rises", got)
	}

	// Glide. Paused (checkbox 0 is still on), a gliding tape is the stepping
	// Scroll at Start 0, which can be swiped; unpaused, it is two gliding
	// copies in a clipping box, the first of them the labelled list, with
	// one pass at three seconds a quote.
	toggleCheckbox(t, app, 2, true)
	if tape() == nil {
		t.Fatal("paused, a gliding tape should be the swipeable Scroll")
	}
	if got := firstQuote(); !strings.HasPrefix(got, "Apple, AAPL, ") {
		t.Errorf("a gliding tape holds Start at 0, so Apple should lead, got %q", got)
	}
	toggleCheckbox(t, app, 0, false)
	gliding := grmobtest.Find(app.Tree(), func(n *node) bool {
		return n.Type == "Row" && n.Style != nil && n.Style.AccessibilityLabel == "Stock prices"
	})
	if gliding == nil {
		t.Fatal("unpaused with Glide on, the tape should be a Row copy carrying the label")
	}
	if g := gliding.Style.Glide; g != 15000 {
		t.Errorf("five quotes at three seconds each should be a 15000ms pass, got %d", g)
	}
	toggleCheckbox(t, app, 0, true)
	grmobtest.NoConcerns(t)
}

func TestShoppingCartLesson(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "A shopping cart")

	named := func(name string) *node {
		return grmobtest.Find(app.Tree(), func(n *node) bool {
			return n.Style != nil && n.Style.AccessibilityLabel == name
		})
	}
	want := func(names ...string) {
		t.Helper()
		for _, name := range names {
			if named(name) == nil {
				t.Errorf("nothing named %q", name)
			}
		}
	}

	// Opens on a kettle and two filter packs: $58.00, shipping free over
	// $50, 8.25% tax.
	want("Cart, 3 items", "Subtotal, 3 items, $58.00", "Shipping, Free", "Tax, $4.79", "Total, $62.79")

	// An Add button reaches the store, and every widget reading it follows.
	app.Tap("Add stoneware mug")
	want("Cart, 4 items", "Stoneware mug, $12.00", "Total, $75.78")

	// The mug's own "+" (each stepper is named for its item).
	stepper := named("Quantity, Stoneware mug")
	plus := grmobtest.Find(stepper, func(n *node) bool {
		return n.Style != nil && n.Style.AccessibilityLabel == "Increase"
	})
	app.Manager().DispatchCallback(plus.Props["onClick"].(string))
	want("Cart, 5 items", "Stoneware mug, 2 × $12.00, $24.00")

	// A refused code is announced; a good one is priced and shown as a pill.
	typeField(t, app, "Promo code", "nope")
	app.Tap("Apply")
	if !grmobtest.HasText(app.Tree(), "That code isn't valid") {
		t.Error("a refused code shows why")
	}
	typeField(t, app, "Promo code", "spring10")
	app.Tap("Apply")
	want("Spring sale, SPRING10, -$8.20", "Remove SPRING10")

	// Remove takes the line out everywhere.
	tapLabelled(t, app, "Remove Stoneware mug")
	if named("Remove Stoneware mug") != nil {
		t.Error("the mug's line is gone")
	}
	want("Cart, 3 items")

	// Review step: no line controls.
	toggleCheckbox(t, app, 1, true)
	if named("Remove Pour-over kettle") != nil {
		t.Error("the review step draws no Remove buttons")
	}
	grmobtest.NoConcerns(t)
}

// --- 4.44 BibleStudy -----------------------------------------------------------

// 4.44. A verse tapped opens its sheet; a tool opens that verse's study page
// on BLB, keyed by the canned passage's chapter; switching passages with the
// sheet open leaves it closed.
func TestBibleStudyLesson(t *testing.T) {
	var opened []string
	core.SetSystemEventHandler(func(name string, data map[string]any) {
		if name == "open_url" {
			opened = append(opened, data["url"].(string))
		}
	})
	t.Cleanup(func() { core.SetSystemEventHandler(nil) })

	app := newApp(t)
	openLesson(t, app, "Digging deeper on Blue Letter Bible")

	// Psalm 23 opens, as in 4.39: two rows, each a button named for its verse.
	tapLabelled(t, app, "Verse 2, He maketh me to lie down in green pastures: he leadeth me beside the still waters.")
	if len(openSheets(app.Tree())) != 1 || !grmobtest.HasText(app.Tree(), "Psalms 23:2 (KJV)") {
		t.Fatal("tapping verse 2 should open one sheet, titled \"Psalms 23:2 (KJV)\"")
	}
	tapInSheet(t, app, "Cross-references")
	want := "https://www.blueletterbible.org/kjv/psa/23/2/t_corr_501002"
	if len(opened) != 1 || opened[0] != want {
		t.Errorf("opened %v, want [%s]", opened, want)
	}
	if len(openSheets(app.Tree())) != 0 {
		t.Error("picking a tool should close the sheet")
	}

	// John 3:16 is BLB's chapter 1000, and a single verse is still a row.
	app.Tap("John 3:16")
	tapLabelled(t, app, "Verse 16, For God so loved the world, that he gave his only begotten Son, "+
		"that whosoever believeth in him should not perish, but have everlasting life.")
	tapInSheet(t, app, "Interlinear & Strong's")
	if want := "https://www.blueletterbible.org/kjv/jhn/3/16/t_conc_1000016"; len(opened) != 2 || opened[1] != want {
		t.Errorf("opened %v, want %s second", opened, want)
	}
	grmobtest.NoConcerns(t)
}

// --- 4.46 ----------------------------------------------------------------

// scanCamera returns the CameraView on screen, or nil. 4.46 draws at most one,
// because its two scanners take turns with the camera.
func scanCamera(app *grmobtest.Driver) *node {
	return grmobtest.Find(app.Tree(), func(n *node) bool { return n.Type == "CameraView" })
}

// scanReport delivers a host's report to the scanner on screen, in the wire
// shape every host builds: the format, a newline, the text. It goes through
// the view's onBarcode callback, so core's decoding (and its refusal of a
// format the view did not ask for) is part of what is tested.
func scanReport(t *testing.T, app *grmobtest.Driver, format core.BarcodeFormat, text string) {
	t.Helper()
	cam := scanCamera(app)
	if cam == nil {
		t.Fatal("no CameraView on screen to report a code to")
	}
	id, ok := cam.Props["onBarcode"].(string)
	if !ok {
		t.Fatalf("the CameraView is not a scanner: %#v", cam.Props)
	}
	app.Manager().DispatchTextCallback(id, string(format)+"\n"+text)
}

// scanError delivers an OnError reason to the viewfinder on screen.
func scanError(t *testing.T, app *grmobtest.Driver, reason string) {
	t.Helper()
	cam := scanCamera(app)
	if cam == nil {
		t.Fatal("no CameraView on screen to report an error from")
	}
	id, ok := cam.Props["onCameraError"].(string)
	if !ok {
		t.Fatalf("the CameraView has no OnError: %#v", cam.Props)
	}
	app.Manager().DispatchTextCallback(id, reason)
}

// 4.46's one-shot scanner. What it claims: opening the lesson starts no
// camera; the scanner asks the host for QR codes only; a QR that is not a
// pairing link is named and the scan goes on; a pairing link pairs and takes
// the camera away. A product code is never delivered, because the view did
// not ask for one, and core drops it before the callback.
func TestScanLessonPairsOnThePairingLinkAndNothingElse(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Scanning a code")

	if scanCamera(app) != nil {
		t.Fatal("opening the lesson must not start a camera")
	}

	app.Tap("Scan a pairing code")
	if got := scanCamera(app).Props["barcodes"]; got != "qr" {
		t.Errorf("the pairing scanner asks for %v, want only qr", got)
	}

	scanReport(t, app, core.BarcodeEAN13, "4006381333931")
	if hasTextContaining(app.Tree(), "4006381333931") {
		t.Error("a product code reached a QR-only scanner")
	}

	scanReport(t, app, core.BarcodeQR, "https://example.com/menu")
	if !hasTextContaining(app.Tree(), "is not a pairing link. Still looking.") {
		t.Error("a QR that is not a pairing link should be named, and the scan go on")
	}
	if scanCamera(app) == nil {
		t.Fatal("a refused code must not end the scan")
	}

	// The payload 4.23 draws, so the two lessons can be used together.
	scanReport(t, app, core.BarcodeQR, "https://grmob.example/pair?t=9f2c1a&host=studio.local")
	if scanCamera(app) != nil {
		t.Error("pairing must take the viewfinder away and release the camera")
	}
	if !app.Shows("Paired with studio.local.") {
		t.Error("the caption should name the paired host")
	}
	app.Tap("Scan again")
	if scanCamera(app) == nil {
		t.Error("Scan again should bring the viewfinder back")
	}
	app.Tap("Cancel")
	if scanCamera(app) != nil {
		t.Error("Cancel should take the viewfinder away")
	}
	grmobtest.NoConcerns(t)
}

// Where the host cannot scan, OnError hears "unsupported" and the lesson
// offers to paste the link. The pasted link goes through the same check as a
// scanned one, and the field stays after Cancel, since a browser that cannot
// scan still leaves the person with a link to pair with.
func TestScanLessonOffersPasteWhereTheHostCannotScan(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Scanning a code")

	app.Tap("Scan a pairing code")
	scanError(t, app, "unsupported")
	if !hasTextContaining(app.Tree(), "cannot read codes. Paste the link instead.") {
		t.Fatal("unsupported should say so and point at the paste field")
	}
	app.Tap("Cancel")

	app.Type("Paste a pairing link", "not a link")
	app.Tap("Pair")
	if !hasTextContaining(app.Tree(), "“not a link” is not a pairing link.") {
		t.Error("a pasted non-link should be refused by the same check")
	}

	app.Type("Paste a pairing link", "cats://pair?t=1&host=den.local")
	app.Tap("Pair")
	if !app.Shows("Paired with den.local.") {
		t.Error("a pasted pairing link should pair")
	}
	if hasTextContaining(app.Tree(), "Paste the link instead") {
		t.Error("pairing should clear the fallback")
	}
	grmobtest.NoConcerns(t)
}

// 4.46's running scanner. Every report the host makes is one more on the
// tally; the host's quiet window is what makes a report mean "shown again",
// and that rule is pinned on each host (mobile/verify, wasm/verify), not
// here. What is pinned here: the retail formats are the ones asked for, a
// repeat raises a row's count rather than adding a row, the same digits in
// another format are another row, and Stop releases the camera without
// losing the tally.
func TestScanLessonCountsEachReportOfAProductCode(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Scanning a code")

	app.Tap("Start counting")
	if got := scanCamera(app).Props["barcodes"]; got != "ean13,ean8,upca,upce" {
		t.Errorf("the counting scanner asks for %v, want the four retail formats", got)
	}

	scanReport(t, app, core.BarcodeEAN13, "4006381333931")
	if !app.Shows("1 code, 1 scan.") {
		t.Error("one report should be 1 code and 1 scan, in the singular")
	}
	scanReport(t, app, core.BarcodeEAN13, "4006381333931")
	scanReport(t, app, core.BarcodeUPCA, "036000291452")
	scanReport(t, app, core.BarcodeQR, "https://example.com/manual") // not asked for

	if !app.Shows("2 codes, 3 scans.") {
		t.Error("two ean13 reports and one upca should be 2 codes and 3 scans")
	}
	if !app.Shows("×2") || !app.Shows("×1") {
		t.Error("each row's badge should show its own count")
	}

	app.Tap("Stop")
	if scanCamera(app) != nil {
		t.Error("Stop should take the viewfinder away")
	}
	if !app.Shows("2 codes, 3 scans.") {
		t.Error("stopping must keep the tally")
	}
	app.Tap("Clear")
	if !hasTextContaining(app.Tree(), "Nothing counted yet.") {
		t.Error("Clear should empty the tally")
	}
	grmobtest.NoConcerns(t)
}

// Starting one scanner stops the other: there is one camera, and a lesson
// that drew two viewfinders would ask each host to open it twice.
func TestScanLessonRunsOneScannerAtATime(t *testing.T) {
	app := newApp(t)
	openLesson(t, app, "Scanning a code")

	app.Tap("Scan a pairing code")
	app.Tap("Start counting")
	cams := grmobtest.FindAll(app.Tree(), grmobtest.OfType("CameraView"))
	if len(cams) != 1 || cams[0].Props["barcodes"] != "ean13,ean8,upca,upce" {
		t.Fatalf("want only the counting viewfinder, got %d viewfinders", len(cams))
	}
	grmobtest.NoConcerns(t)
}

func TestPairingHostReadsBothLinkShapesAndNothingElse(t *testing.T) {
	for _, c := range []struct {
		in, host string
		ok       bool
	}{
		{"https://grmob.example/pair?t=9f2c1a&host=studio.local", "studio.local", true},
		{"cats://pair?t=9f2c1a&host=studio.local", "studio.local", true},
		{"  cats://pair?t=1&host=den.local\n", "den.local", true},   // a pasted link's whitespace
		{"https://grmob.example/pair?host=studio.local", "", false}, // no token
		{"https://grmob.example/pair?t=9f2c1a", "", false},          // no host
		{"https://grmob.example/menu?t=1&host=x", "", false},        // another route
		{"pair?t=1&host=x", "", false},                              // no scheme
		{"hello", "", false},
		{"", "", false},
	} {
		host, ok := pairingHost(c.in)
		if host != c.host || ok != c.ok {
			t.Errorf("pairingHost(%q) = %q, %v; want %q, %v", c.in, host, ok, c.host, c.ok)
		}
	}
}

func TestAddCountNeverWritesToTheSliceItWasGiven(t *testing.T) {
	code := core.Barcode{Format: core.BarcodeEAN13, Text: "4006381333931"}
	first := addCount(nil, code)
	second := addCount(first, code)
	if first[0].seen != 1 {
		t.Errorf("the earlier tally changed to %d; State still holds it", first[0].seen)
	}
	if second[0].seen != 2 {
		t.Errorf("a repeat should raise the count to 2, got %d", second[0].seen)
	}
	upca := addCount(second, core.Barcode{Format: core.BarcodeUPCA, Text: "4006381333931"})
	if len(upca) != 2 {
		t.Errorf("the same digits in another format are another row; got %d rows", len(upca))
	}
}

// 4.47's timer, run to its end from the lesson's own buttons: it rings, the
// ring is answered, and Repeat starts the same length again.
func TestTimerLessonRunsRingsAndRepeats(t *testing.T) {
	grmobtest.WithFakeClock(t, func(t *testing.T) {
		app := newApp(t)
		openLesson(t, app, "Timer and Do Not Disturb")

		app.Tap("10 sec")
		app.Tap("Start")
		app.AwaitText("0:10")
		// Past the end by less than a tick, so what is seen is the ring and
		// not a later redraw.
		time.Sleep(10*time.Second + 100*time.Millisecond)
		app.AwaitText("Time's up")
		if !app.Shows("Finished: 1") {
			t.Error("the lesson's own count did not move when the timer finished")
		}

		app.Tap("Repeat")
		app.AwaitText("0:10")
		if app.HasText("Time's up") {
			t.Error("Repeat left the ring panel up")
		}
		app.Tap("Cancel")
		if !app.Shows("Start") {
			t.Error("Cancel should bring the pickers back")
		}
		grmobtest.NoConcerns(t)
	})
}

// The option is offered or explained, never drawn dead: where the platform has
// no Do Not Disturb the switch is gone and a line says why. A Go test has no
// host, which is such a platform; then a phone's answers arrive.
func TestTimerLessonOffersDoNotDisturbOnlyWhereItWorks(t *testing.T) {
	const theSwitch = "Hold calls and notifications"
	app := newApp(t)
	openLesson(t, app, "Timer and Do Not Disturb")
	if app.Shows(theSwitch) || !app.Shows("Android has it") {
		t.Error("with no Do Not Disturb to turn on, the lesson should say so and draw no switch")
	}

	permission.Receive(permission.DoNotDisturb, permission.Denied)
	if !app.Shows(theSwitch) || app.Shows("Android has it") {
		t.Error("a platform that has it should be offered the switch")
	}
	app.Toggle("Do Not Disturb", true)
	if !app.Shows("Allow in Settings") {
		t.Error("turned on without access, the lesson should offer the way to it")
	}
	permission.Receive(permission.DoNotDisturb, permission.Granted)
	if app.Shows("Allow in Settings") {
		t.Error("the button should go once access is granted")
	}
	grmobtest.NoConcerns(t)
}
