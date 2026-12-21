# Package comps — Screens & structure

```go
import "github.com/rohanthewiz/grmob/comps"
```

Screen, app and bottom bars, the FAB, tabs, drawers, step indicators, wizards, tree views, two-pane and foldable layouts, cards, accordions, headings, breadcrumbs and separators, labelled or not.

One of 8 topic pages of [package comps](comps.md), which has the package overview and an index of every topic. This page documents the declarations in `comps/screen.go`, `comps/app_bar.go`, `comps/bottom_bar.go`, `comps/fab.go`, `comps/tabs.go`, `comps/drawer.go`, `comps/step_indicator.go`, `comps/wizard.go`, `comps/tree_view.go`, `comps/two_pane.go`, `comps/card.go`, `comps/accordion.go`, `comps/disclosure.go`, `comps/heading.go`, `comps/breadcrumb.go`, `comps/separator.go`, `comps/labeled_separator.go`.

## Index

- [Constants](#constants) — `ConcernTreeViewDuplicateID`, `ConcernTreeViewInert`, `ConcernWizardInert`, `ConcernWizardNoSteps`
- [`type Accordion`](#type-accordion)
    - [`func (Accordion) Render`](#func-accordion-render)
- [`type AppBar`](#type-appbar)
    - [`func (AppBar) Render`](#func-appbar-render)
- [`type BarItem`](#type-baritem)
- [`type BottomBar`](#type-bottombar)
    - [`func (BottomBar) Render`](#func-bottombar-render)
- [`type Breadcrumb`](#type-breadcrumb)
    - [`func (Breadcrumb) Render`](#func-breadcrumb-render)
- [`type Card`](#type-card)
    - [`func (Card) Render`](#func-card-render)
- [`type Drawer`](#type-drawer)
    - [`func (Drawer) Render`](#func-drawer-render)
- [`type DrawerItem`](#type-draweritem)
- [`type FAB`](#type-fab)
    - [`func (FAB) Render`](#func-fab-render)
- [`type FABSize`](#type-fabsize)
- [`type LabeledSeparator`](#type-labeledseparator)
    - [`func (LabeledSeparator) Render`](#func-labeledseparator-render)
- [`type Screen`](#type-screen)
    - [`func (Screen) Render`](#func-screen-render)
- [`type Separator`](#type-separator)
    - [`func (Separator) Render`](#func-separator-render)
- [`type StepIndicator`](#type-stepindicator)
    - [`func (StepIndicator) Render`](#func-stepindicator-render)
- [`type Tabs`](#type-tabs)
    - [`func (Tabs) Render`](#func-tabs-render)
- [`type TreeNode`](#type-treenode)
- [`type TreeView`](#type-treeview)
    - [`func (TreeView) Render`](#func-treeview-render)
- [`type TwoPane`](#type-twopane)
    - [`func (TwoPane) Render`](#func-twopane-render)
- [`type TwoPaneCompact`](#type-twopanecompact)
- [`type Wizard`](#type-wizard)
    - [`func (Wizard) Footer`](#func-wizard-footer)
    - [`func (Wizard) Render`](#func-wizard-render)
- [`type WizardStep`](#type-wizardstep)

## Constants

ConcernTreeViewDuplicateID is raised, in debug builds only, when two nodes of one TreeView share an ID, at any depth. Expanded, OnToggle, OnSelect and Selected all speak in IDs, so a shared one opens two branches with one tap and marks two rows as the chosen one.

```go
const ConcernTreeViewDuplicateID = "tree-view-duplicate-id"
```

<small>[comps/tree_view.go:14](https://github.com/rohanthewiz/grmob/blob/master/comps/tree_view.go#L14)</small>

ConcernTreeViewInert is raised, in debug builds only, when a TreeView has a branch and no OnToggle. The chevron promises that the row opens, and with no handler nothing a user does can open it.

```go
const ConcernTreeViewInert = "tree-view-inert"
```

<small>[comps/tree_view.go:19](https://github.com/rohanthewiz/grmob/blob/master/comps/tree_view.go#L19)</small>

ConcernWizardInert is raised, in debug builds only, when a Wizard with more than one step has no OnChange. Next and Back would report to nobody, so the flow could never leave its first step.

```go
const ConcernWizardInert = "wizard-inert"
```

<small>[comps/wizard.go:12](https://github.com/rohanthewiz/grmob/blob/master/comps/wizard.go#L12)</small>

ConcernWizardNoSteps is raised, in debug builds only, when a Wizard has no Steps. It renders an empty column, which is never what a caller meant.

```go
const ConcernWizardNoSteps = "wizard-no-steps"
```

<small>[comps/wizard.go:16](https://github.com/rohanthewiz/grmob/blob/master/comps/wizard.go#L16)</small>

## Types

### type Accordion

```go
type Accordion struct {
	Title string
	// Header replaces the default chevron+Title header content when set.
	// The tap target and toggle behavior stay with the Accordion either way.
	Header  core.View
	Content core.View

	// HeadingLevel is where the Title sits in the screen's outline. Zero is
	// level 3 — a disclosure sits inside a section, one tier below a Card
	// title or a GroupedList band — and a screen built entirely of accordions
	// under an AppBar should say 2.
	//
	// It applies to the default header only. A Header replaces that content
	// and is the caller's to describe, on the same division Card.Title and
	// Card.Header draw.
	//
	// # The heading wraps the control, which is ARIA's own accordion shape
	//
	// This is one of the two widgets in the package whose heading is not on
	// the words. The rest put the role on the Text node, because a row also
	// holds a badge or a chevron and a heading spanning the row would be named
	// "▸ What is a hook" rather than "What is a hook". Here the tier rides a
	// Box *around* the header row, and the row is a button:
	//
	//	Box    role=heading, aria-level=3, aria-label="What is a hook"
	//	  Row  role=button,  aria-expanded="false", aria-label="What is a hook"
	//	    Text "▸"        presentational, inside the button
	//	    Text "What is a hook"
	//
	// It took three tries to land there, both of the rejected ones looked
	// right, and the whole argument now lives on comps.disclosure — the
	// shared shape this widget and the collapsible GroupedList band are both
	// built out of. It moved there when the band arrived, because two copies
	// of a four-paragraph argument do not stay in step: the failure is not
	// that the second copy is wrong on the day it lands, it is that a later
	// fix to one leaves the other announcing something else.
	//
	// The wrapper is added only for the default header. A Header replaces the
	// content and is the caller's to describe, on the same division Card.Title
	// and Card.Header draw — so a custom header gets the button and its state
	// and no heading at all.
	//
	// See headingLevel in heading.go for the package's outline and for how to
	// ask for a heading with no tier at all.
	HeadingLevel int

	// InitiallyExpanded seeds the state on the first pass only; after that
	// the accordion follows the user's taps.
	InitiallyExpanded bool
	// Style is applied to the outer column.
	Style []core.StyleProp
}
```

Accordion is a collapsible section: a tappable header that shows or hides its Content.

It owns its expanded/collapsed state via NewState, which makes it the one widget in this package with hook obligations: render an Accordion unconditionally, in a stable position, every pass — exactly the rules for calling NewState directly (core.SetDebugMode reports violations as cursor-drift concerns). Content, on the other hand, is only rendered while expanded, so it must not contain hooks of its own: they would come and go with the toggle, which is the conditional-hook bug. Interactive, hook-free content (buttons, inputs bound to parent state) is fine — its callbacks re-register on every pass the content is visible.

<small>[comps/accordion.go:17](https://github.com/rohanthewiz/grmob/blob/master/comps/accordion.go#L17)</small>

#### func (Accordion) Render

```go
func (a Accordion) Render(ctx *core.Context) *core.Node
```

<small>[comps/accordion.go:70](https://github.com/rohanthewiz/grmob/blob/master/comps/accordion.go#L70)</small>

### type AppBar

```go
type AppBar struct {
	// Title is the screen's name. Subtitle is a quieter second line under it
	// — a count, a date, a connection state.
	Title    string
	Subtitle string

	// Content is the escape hatch for the growing middle: an arbitrary view
	// in place of the Title/Subtitle stack. Takes precedence when set.
	//
	// The middle is rendered either way, empty or not: it is the flexible
	// slot that pins Actions to the trailing edge, so making it conditional
	// would make the pinning conditional. Same rule, and the same reason, as
	// ListRow's middle column.
	Content core.View

	// Leading replaces the automatic back control entirely. A nil Leading
	// with HideBack unset draws the back button when core.CanPop is true.
	Leading core.View

	// HideBack suppresses the automatic back control on a screen that can pop
	// but should not offer it — a wizard step that must be completed or
	// abandoned through its own buttons.
	HideBack bool

	// OnBack replaces core.Pop as what the automatic back control does. Set
	// it to confirm before leaving, or to pop more than one frame; call
	// core.Pop yourself from inside it when the answer is yes.
	//
	// Android's system back runs it too, whenever the automatic control is
	// drawn: the bar row carries it as core.OnBack, which outranks the plain
	// pop core.Navigator attaches to the route around it. A Leading slot or
	// HideBack draws no control and attaches nothing, so back there is the
	// Navigator's pop.
	OnBack func()

	// BackGlyph is the back control's label. Empty is "‹". It is the one
	// piece of the automatic control worth a field of its own — swapping "‹"
	// for "←" or "Back" otherwise costs the caller the whole Leading slot,
	// CanPop test and Pop wiring included.
	//
	// It points the right way under RTL either way. "‹" is Bidi_Mirrored, so
	// every host's text engine already draws it as "›" in a right-to-left
	// layout. An arrow such as "←" is not, so the control reflects a glyph of
	// that kind itself (see backGlyphMirrors); a word such as "Back" is never
	// reflected.
	BackGlyph string

	// Actions are the trailing controls, in leading-to-trailing order. Nil
	// entries are skipped, so a conditional action can be a nil variable
	// rather than a filtered slice.
	Actions []core.View

	// HideSeparator drops the hairline under the bar.
	//
	// The rule is on by default because the zero value has to work on the
	// zero-value screen: an unstyled bar sits on the same Background as the
	// content below it, and with nothing between them the title reads as the
	// first line of the page. A bar given its own fill through Style
	// separates itself and will usually want this set.
	HideSeparator bool

	// Style is applied to the bar row, after the widget's own defaults and
	// before the children — so padding, background and alignment are all
	// overridable. It does not reach the separator; use a Leading/Content
	// slot or your own Separator for that.
	Style []core.StyleProp
}
```

AppBar is the title strip at the top of a screen: an optional back affordance, the screen's name, and trailing actions.

	comps.AppBar{Title: "Sermons"}
	comps.AppBar{Title: "Sermon", Actions: []core.View{shareButton}}

	┌ Box ─────────────────────────────────────────────────────────┐
	│ ┌ Row ───────────────────────────────────────────────────────┤
	│ │ [‹]  ┌ Box FlexGrow(1) ──────────┐  [Action] [Action]      │
	│ │      │ Title                     │                         │
	│ │      │ Subtitle                  │                         │
	│ │      └───────────────────────────┘                         │
	│ ├────────────────────────────────────────────────────────────┤
	│ │ Separator                                                  │
	└─┴────────────────────────────────────────────────────────────┘
	       └──── takes all the slack, pinning Actions right ────┘

#### It is a Row, not a platform navigation bar

grmob has no AppBar node, so there is nothing here that floats over the content, collapses on scroll, claims the status bar, or animates a title between screens. This is an ordinary row of ordinary widgets that happens to sit first in a screen's column — which is what makes it identical on all four targets, and what makes comps.Screen's SafeArea, not the bar, responsible for keeping it clear of the notch.

#### The back control appears only when there is somewhere to go

With no Leading and no HideBack, the bar draws a back button exactly when core.CanPop says the navigation stack has a screen underneath. The root of a tab shell therefore gets no arrow without the caller having to say so, and a pushed detail screen gets one without the caller having to wire it — which is the behavior every navigation framework has, reached here through the one question core exposes. See core.CanPop for why asking beats rendering a control that would no-op.

#### Slots beat fields, as everywhere in this package

Content overrides Title/Subtitle and Leading overrides the back control, the same simple-path-plus-slot idiom as Card.Title vs Card.Header. Setting Leading is also how you get a back control the widget would not have drawn — a close button on a modally presented screen, where CanPop is false.

<small>[comps/app_bar.go:51](https://github.com/rohanthewiz/grmob/blob/master/comps/app_bar.go#L51)</small>

#### func (AppBar) Render

```go
func (a AppBar) Render(ctx *core.Context) *core.Node
```

<small>[comps/app_bar.go:119](https://github.com/rohanthewiz/grmob/blob/master/comps/app_bar.go#L119)</small>

### type BarItem

```go
type BarItem struct {
	// Label is the text under the icon and the item's accessible name.
	Label string

	// Icon is an optional glyph or emoji drawn above the label.
	Icon string

	// OnTap is called when the item is pressed.
	OnTap func()

	// AccessibilityLabel replaces Label as the spoken name, for a bar whose
	// labels are abbreviated.
	AccessibilityLabel string

	// Badge is a count or a short word drawn over the icon's top-end corner;
	// empty draws none. See "Badges" on BottomBar.
	Badge string

	// BadgeLabel is how the badge is read as part of the item's name; empty
	// reads Badge itself. "3 unread" says more than "3".
	BadgeLabel string
}
```

BarItem is one cell of a BottomBar.

<small>[comps/bottom_bar.go:108](https://github.com/rohanthewiz/grmob/blob/master/comps/bottom_bar.go#L108)</small>

### type BottomBar

```go
type BottomBar struct {
	// Items are the destinations or actions, drawn leading to trailing.
	Items []BarItem

	// Selected is the index of the current destination. A negative value makes
	// the bar an action toolbar with no current item.
	Selected int

	// Style is applied to the bar row after the widget's own props.
	Style []core.StyleProp
}
```

BottomBar is the strip pinned to the bottom of a screen: two to five destinations (Home, Search, Me) or two to five actions (Reply, Archive, Delete), each an icon over a label.

	comps.Screen{
	    Children: []core.View{feed},
	    Footer: comps.BottomBar{
	        Items: []comps.BarItem{
	            {Icon: "🏠", Label: "Home", OnTap: home},
	            {Icon: "🔍", Label: "Search", OnTap: find},
	            {Icon: "👤", Label: "Me", OnTap: profile},
	        },
	        Selected: tab.Get(),
	    },
	}

It belongs in Screen.Footer, which pins it outside the scrolling region; a bar placed among Screen.Children scrolls away with the content.

#### Destinations or actions: the role follows Selected

SegmentedControl is a choice between views of one thing and styles its live segment as a filled chip, which is wrong for a bar. The bar's one design decision is what it announces itself as, and it is made by the field the caller already has to set:

	Selected >= 0   RoleNavigation   a set of destinations, one of them current
	Selected <  0   RoleToolbar      a strip of actions, none of them "current"

Selected's zero value picks the first item, the same rule SegmentedControl and Tabs follow, so an action strip says Selected: -1.

#### Items share the width equally

Each item is a Column with FlexGrow(1), so the tap targets tile the whole bar. Justify(JustifyAround) on content-sized buttons would draw the same spacing but leave dead gaps between targets, which is exactly where a thumb aimed at a small label lands.

#### How the current item is announced

The current cell states core.CurrentPage: aria-current="page" on the web, and the selected state on Compose and SwiftUI, which is how both platforms' own navigation bars announce the destination they show. It used to append ", selected" to its name, because core had no current state and RoleTab would claim a tab panel this bar does not control (examples/social builds that relationship explicitly when it wants it). The name is now the label alone, and stays the same as the selection moves. The Icon is decoration and is hidden from assistive technology, so the Label is what is read.

#### Badges

BarItem.Badge puts a count or a word on an item — "3" on Inbox — as a comps.Badge over the top-end corner of the icon. The icon becomes a two-layer core.ZStack: the glyph, centred, and the Badge placed core.StackAlignTopEnd.

	┌ ZStack ────────────────┐
	│            ┌───┐       │   the glyph keeps a margin either side, so
	│    ┌────┐  │ 3 │       │   the stack is wider than the glyph and the
	│    │ ✉  │──┴───┘       │   compact badge sits over the glyph's
	│    └────┘              │   top-end corner rather than across it
	└────────────────────────┘

The margin is horizontal only, and symmetric. A badge that rose above the glyph would need a negative offset, which no target takes portably, and a top margin on the glyph to make room would push a badged icon lower than its unbadged neighbours; the badge sits level with the glyph's top instead, and every icon in the bar stays on one line. An item with no Badge draws the icon exactly as before — no stack, no margin — so a bar that never uses one renders the tree it always did.

With no Icon the Label wears the badge, by the same two layers.

The count is read as part of the item's name ("Inbox, 3"), because the cell is one button with one name and a label on a button replaces the text inside it on every target; the badge's own Text is hidden so it is not heard twice where it would be. BadgeLabel is the spoken form when the digits alone say too little ("3 unread").

#### Theme roles read

	Bar background   Colors.Surface
	Current item     Colors.PrimaryInkColor(), bold
	Other items      Colors.TextSecondary
	Label text       Typography.Caption; Icon uses Typography.Subtitle
	Padding          Spacing.XS
	Badge            VariantError, through Badge — the colour both
	                 platforms give a notification count — at
	                 Typography.Caption less two points

<small>[comps/bottom_bar.go:95](https://github.com/rohanthewiz/grmob/blob/master/comps/bottom_bar.go#L95)</small>

#### func (BottomBar) Render

```go
func (b BottomBar) Render(ctx *core.Context) *core.Node
```

Render builds Row(Column(icon, label)...) with the role chosen by Selected.

<small>[comps/bottom_bar.go:132](https://github.com/rohanthewiz/grmob/blob/master/comps/bottom_bar.go#L132)</small>

### type Breadcrumb

```go
type Breadcrumb struct {
	// Items are the steps from the root to the current page, in that order.
	// The last is the current page.
	Items []string

	// OnTap receives the index of the ancestor tapped. It is never called for
	// the last item. Nil draws the whole trail as text.
	OnTap func(i int)

	// Label names the navigation landmark; empty gives "Breadcrumb".
	Label string

	// Separator is the glyph between items; empty gives "›".
	Separator string

	// Style is applied to the row after its defaults.
	Style []core.StyleProp
}
```

Breadcrumb is the trail from the root of a hierarchy to the current page — Files › Photos › 2026 — where every step but the last is a way back up.

	comps.Breadcrumb{
	    Items: []string{"Files", "Photos", "2026"},
	    OnTap: func(i int) { nav.PopTo(i) },
	}

	┌ Row role=navigation "Breadcrumb" ───────────────────┐
	│ [Files]  ›  [Photos]  ›  2026                       │
	└─────────────────────────────────────────────────────┘
	  ghost       ghost        Text, aria-current="page"
	  Buttons     Buttons

#### The last item is not a button

It is the page the reader is on, so tapping it would go nowhere; drawing it as a control would put a dead tab stop at the end of every trail. It is a Text in the primary ink carrying core.CurrentPage, which is how every target says "you are here" (aria-current on the web, the selected state on the natives — see core.AccessibilityCurrent).

#### Controlled, and read-only when OnTap is nil

Breadcrumb holds no state. OnTap reports the index of the ancestor tapped and the caller navigates; the trail it is handed next is the new truth. With OnTap nil every item is drawn as text, which is the trail as a location label (a heading's context line) rather than as navigation — a legitimate use, and why a nil OnTap is not a concern the way an inert picker is: nothing here pretends to be a control.

#### Long trails wrap

The row wraps (core.FlexWrap) rather than scrolling or truncating. A deep trail on a phone becomes two lines, every step still visible and tappable, which is what the reader who went five levels down needs to get back out. Collapsing the middle into "…" is a second design (a menu of the hidden steps) and a caller that wants it can pass the shortened Items itself.

#### Accessibility

The row is RoleNavigation named "Breadcrumb", ARIA's own breadcrumb pattern: a landmark a reader can jump to, whose items are its links. The chevrons are decoration and hidden, so a reader hears "Files, button; Photos, button; 2026, current page" and not the separators between them.

#### Theme roles read

	Ancestors  Colors.Primary's ink tone, through a ghost Button
	Current    Typography.Body over TextPrimary
	Chevron    Typography.Body over TextSecondary
	Gaps       Spacing.XS between every item

<small>[comps/breadcrumb.go:57](https://github.com/rohanthewiz/grmob/blob/master/comps/breadcrumb.go#L57)</small>

#### func (Breadcrumb) Render

```go
func (b Breadcrumb) Render(ctx *core.Context) *core.Node
```

Render builds Row(role=navigation, Button › Button › … › Text).

<small>[comps/breadcrumb.go:77](https://github.com/rohanthewiz/grmob/blob/master/comps/breadcrumb.go#L77)</small>

### type Card

```go
type Card struct {
	Title  string
	Header core.View // overrides Title when set
	Body   core.View
	Footer core.View

	// HeadingLevel is where the Title sits in the screen's outline. Zero is
	// level 2 — a card is a section of a screen, the same tier as a
	// GroupedList band — and a card nested inside one of those should say 3.
	//
	// It applies to Title alone. A Header replaces the line entirely, and the
	// view in it is the caller's to describe: this widget cannot know whether
	// it was handed a heading, a row of controls, or an avatar.
	//
	// See headingLevel in heading.go for the package's outline and for how to
	// ask for a heading with no tier at all.
	HeadingLevel int

	// Style is applied to the card container after the theme's Card base.
	Style []core.StyleProp
}
```

Card is a surface with optional header, body, and footer regions, rendered on core.Card (so it inherits the theme's Card base: background, padding, radius, shadow).

Title is the simple path — a themed title line; Header is the escape hatch — an arbitrary view in the same position, taking precedence over Title when both are set. This mirrors element's Card, whose Body (string) and BodyComponent (component) coexist the same way.

<small>[comps/card.go:13](https://github.com/rohanthewiz/grmob/blob/master/comps/card.go#L13)</small>

#### func (Card) Render

```go
func (c Card) Render(ctx *core.Context) *core.Node
```

<small>[comps/card.go:35](https://github.com/rohanthewiz/grmob/blob/master/comps/card.go#L35)</small>

### type Drawer

```go
type Drawer struct {
	// Open is the caller's open/shut state.
	Open bool

	// OnDismiss is called for the ✕, for a scrim tap, after any destination,
	// and for Android's system back while open. Nil draws no ✕, leaves the
	// scrim inert and claims no back, so the drawer closes only when the
	// caller flips Open.
	OnDismiss func()

	// Title names the panel: its heading and the navigation landmark's
	// accessible name. Empty draws no heading and leaves the landmark
	// unnamed; set it.
	Title string

	// Items are the destinations, top to bottom, each a full-width ListRow.
	Items []DrawerItem

	// Selected is the index of the current destination. Zero is the first
	// item; negative marks none.
	Selected int

	// Body replaces the Items rows with arbitrary content under the heading:
	// grouped destinations, an account row. Picking from it closes nothing
	// unless its own handlers call OnDismiss.
	Body core.View

	// Actions are controls for the panel itself, drawn in the heading row
	// between the Title and the ✕, in leading-to-trailing order: a pin that
	// docks the panel beside the screen, an edit toggle for the list. Nil
	// entries are skipped, as in AppBar.Actions, so a conditional action can
	// be a nil variable.
	//
	// They sit in the heading rather than in Body because the heading is the
	// panel's chrome: it is drawn whenever the panel is, above Items and Body
	// alike, and an action placed at the top of Body would be a second row of
	// chrome under the ✕ row. An action does not close the drawer; call
	// OnDismiss from it if it should.
	Actions []core.View

	// Content is the screen the drawer is drawn over.
	Content core.View

	// CloseLabel is the ✕'s accessible name. Empty is "Close " + Title, or
	// "Close navigation" with no Title.
	CloseLabel string

	// CloseRef names the ✕ for core.Focus. It has no node to name when
	// OnDismiss is nil, since the ✕ is not drawn.
	CloseRef *core.FocusRef

	// Width is the panel's width. Empty is "280px", which leaves a tappable
	// scrim beside it on a 320-point phone. A percentage is honoured on all
	// four targets, and so is a core.MaxWidth passed through PanelStyle to cap
	// it.
	Width string

	// Backdrop overrides the scrim colour. Empty is core.Modal's default.
	Backdrop string

	// PanelStyle is applied to the panel column after the widget's props,
	// so it can repaint the panel or replace the landmark's name.
	PanelStyle []core.StyleProp

	// Style is applied to the ZStack after its Width, so it can pin the
	// height the drawer covers (see the type doc).
	Style []core.StyleProp
}
```

Drawer is side navigation: a panel of destinations pinned to the leading edge over the screen, opened by a ☰ button and closed by picking a destination, by its ✕, or by a tap on the scrim beside it.

	open := core.NewState(ctx, false)
	closeRef := core.UseFocusRef(ctx)
	comps.Drawer{
	    Open:      open.Get(),
	    OnDismiss: func() { open.Set(false) },
	    Title:     "Notebook",
	    Items: []comps.DrawerItem{
	        {Icon: "📥", Label: "Inbox",   OnTap: func() { section.Set(0) }},
	        {Icon: "⭐", Label: "Starred", OnTap: func() { section.Set(1) }},
	    },
	    Selected: section.Get(),
	    CloseRef: closeRef,
	    Content: comps.Screen{Children: []core.View{
	        comps.AppBar{Title: "Inbox", Leading: comps.Button{
	            Label: "☰", AccessibilityLabel: "Open navigation",
	            Emphasis: comps.EmphasisGhost,
	            OnTap: func() { open.Set(true); core.Focus(closeRef) },
	        }},
	        body,
	    }},
	}

	┌ ZStack  Width 100%, then Style ──────────────────────────────┐
	│ ┌ Box 100% × 100%   AccessibilityHidden while Open ────────┐ │ layer 1:
	│ │ Content                                                  │ │ the screen
	│ └──────────────────────────────────────────────────────────┘ │
	│ ┌ Row 100% × 100%, clipped; inert + hidden while shut ─────┐ │ layer 2:
	│ │ ┌ Column  Width 280px ──┐ ┌ Box FlexGrow(1) ───────────┐ │ │ drawn over
	│ │ │ navigation, "Notebook"│ │ scrim: Backdrop fill,      │ │ │ layer 1
	│ │ │ Notebook [Actions][✕] │ │ tap = OnDismiss,           │ │ │
	│ │ │ 📥 Inbox   (selected) │ │ hidden from assistive tech │ │ │
	│ │ │ ⭐ Starred            │ │                            │ │ │
	│ │ └───────────────────────┘ └────────────────────────────┘ │ │
	│ └──────────────────────────────────────────────────────────┘ │
	└──────────────────────────────────────────────────────────────┘

#### A layer over the content, not a Modal

ActionSheet and Menu present through core.Modal, and a drawer could too. It does not, because a Modal's content lands wherever each host puts a dialog, and only the web puts it anywhere a leading edge could be reached from:

	target    Modal presents as                  a leading panel would be
	───────   ────────────────────────────────   ──────────────────────────
	web ×2    fixed overlay, flex column         possible: a Row filling it
	Compose   Dialog window at platform width,   a panel inside a centred
	          inset from every screen edge       window, off the edge
	SwiftUI   .sheet, medium/large detents       a bottom sheet

A ZStack draws its layers in one box on all four targets (a single-cell grid on the web, a Box on Compose, a stack Layout on SwiftUI), and a layer sized Width/Height "100%" fills that box on each. So the panel is the stack's second layer, and it is a drawer at the leading edge everywhere, with no host change.

What the Modal chassis would have supplied is the cost, and the widget buys back what it can:

  - Screen-reader confinement. A Dialog window and a sheet confine TalkBack and VoiceOver, and the DOM overlay says aria-modal. Here the content layer takes AccessibilityHidden while the drawer is open, which takes the screen behind out of the accessibility tree on every target, so exploration stays in the panel.
  - Focus. Nothing moves it on open, and the ☰ that had it is now inside a hidden layer. CloseRef names the ✕ so the opener can call core.Focus on it, as the example does; OnDismiss can hand focus back to the ☰ through that button's own FocusRef. The widget holds no ref itself, because a ref is a hook (see "No hooks").
  - Keyboard containment on the web. aria-hidden does not stop Tab, so the content layer is also core.Inert while the drawer is open: Tab and Shift-Tab stay in the panel (and the browser's own chrome), and a pointer cannot reach the screen through a gap in the scrim. Compose reads Inert too, so a hardware keyboard on Android stays in the panel. On iOS the screen's text fields and editors refuse Tab and the keyboard, and those are what an iPad keyboard reaches without Full Keyboard Access (see Style.Inert).
  - The Android back button. A Dialog closes on it; a layer does not, so the panel layer carries core.OnBack(OnDismiss) while open. The panel is inside the screen and composed after it, so back closes the drawer before a Navigator pops or an AppBar's back runs; the next back is theirs. With OnDismiss nil there is nothing to call and back falls through to them.
  - Escape. The open panel also carries core.OnEscape(OnDismiss), so a hardware keyboard closes it on every host, as it closes a Dialog.

#### It covers its own box, so give it one

The drawer covers the ZStack, not the window, and a ZStack is as big as its largest layer. Both layers ask for 100% of what the parent offers, so where the parent bounds the height (the app root, a Screen with Fill, a pinned Height) the drawer covers exactly that. In a scrolling column nothing bounds it: Compose's fill height is ignored under an unbounded constraint and the panel would sit centred at its own height. Pin a height through Style there, as the tutorial's demo does with core.Height.

#### The panel is off-screen when shut, not removed

The panel layer renders on every pass and stays displayed while shut. The tree is then the same shape open or shut, so opening is a style patch, and any hooks inside Body keep their slots: Body left out of a pass would shift every hook rendered after it, which is Accordion's rule. The content layer is always wrapped in its Box for the same reason. Toggling a prop is a patch; adding a wrapper around the screen would replace the screen.

#### It slides

The panel comes in from the leading edge and goes back out, and the scrim fades with it. Both are core.Transition on a style change, and a transition animates a change to a node that is displayed on both sides of it, so the shut panel is displayed and moved away rather than hidden with Display none (which both natives read as "not composed", and which CSS does not transition out of either):

  - The move is core.Translate("-100%", "") on the shut panel, and none on the open one. The percentage is of the panel's own width, so a percentage Width or a PanelStyle MaxWidth still hides it exactly, and Translate is leading-relative, so a right-to-left layout hides it off the right edge with no branch here.
  - The layer clips (Overflow "hidden", which both natives read as a clip for this), so the shut panel does not draw over whatever sits beside the drawer's box: the page around the tutorial's pinned demo, say.
  - Opening decelerates over 250ms (EaseOut) and closing accelerates over 200ms (EaseIn), the shape Material gives a panel that arrives and leaves. Every target times a change by the Transition of the style being moved to, so the shut style's own Transition times the close.
  - Under the platform's reduce-motion setting both snap, which is core.Transition's rule; the drawer then appears and disappears as it used to.

What a displayed shut panel would otherwise cost, and what buys it back:

  - Touch and pointer. The shut scrim has no fill and no tap handler, and the panel sits clipped away, so nothing on the layer takes a touch on the phones and taps reach the screen beneath. On the web the layer is Inert, which drops its pointer events, so clicks fall through too.
  - Readers and Tab. The whole layer is AccessibilityHidden and Inert while shut, so no reader finds the panel and, on the web, Tab skips it.
  - A hardware keyboard on the phones. Compose reads Inert (see core.Style.Inert), so on Android Tab passes a shut panel by. On iOS a text field or editor in a shut panel's Body refuses Tab and the keyboard. The ✕ and the rows are not Tab stops on an iPad without Full Keyboard Access. With it on, AccessibilityHidden is what is expected to keep them out, and that is unverified. Disabled would cover the ✕ and is not used: it dims the ✕, a native Button, for the length of the slide out.
  - Composition. The panel's subtree is composed while shut. A handful of rows is cheap; a Body holding a long list would pay for it.

#### Picking a destination closes the drawer

A row calls its item's OnTap, then OnDismiss, as an ActionSheet action does and as Material's navigation drawer does. A caller would otherwise write open.Set(false) into every destination.

The current destination is announced the way BottomBar's is: its row states core.CurrentPage through ListRow.Current, which is aria-current="page" on the web and the selected state on both natives. It used to take ListRow's ", selected" name suffix, before core had a current state. Selected also follows BottomBar and Tabs: the zero value selects the first item, and a negative Selected selects none.

#### No hooks

Open and focus are both the caller's, so Drawer takes no hook slot and is conditional-safe, like Menu.

#### Theme roles read

	Panel      Colors.Background
	Title      Typography.Subtitle, bold, Colors.TextPrimary
	Close      as comps.Button, ghost
	Rows       as comps.ListRow, whose selected look marks the current one
	Icon       Typography.Subtitle
	Scrim      Backdrop, else core.Modal's default #00000088

<small>[comps/drawer.go:183](https://github.com/rohanthewiz/grmob/blob/master/comps/drawer.go#L183)</small>

#### func (Drawer) Render

```go
func (d Drawer) Render(ctx *core.Context) *core.Node
```

Render builds ZStack(content layer, panel layer) as drawn in the type doc.

<small>[comps/drawer.go:284](https://github.com/rohanthewiz/grmob/blob/master/comps/drawer.go#L284)</small>

### type DrawerItem

```go
type DrawerItem struct {
	// Icon is an optional glyph or emoji before the label. It is decoration
	// and hidden from assistive technology.
	Icon string

	// Label is the row's title and its accessible name.
	Label string

	// Subtitle is an optional quieter second line, such as a count.
	Subtitle string

	// OnTap is called before the drawer's OnDismiss.
	OnTap func()
}
```

DrawerItem is one destination in a Drawer.

<small>[comps/drawer.go:253](https://github.com/rohanthewiz/grmob/blob/master/comps/drawer.go#L253)</small>

### type FAB

```go
type FAB struct {
	// Icon is the glyph on the disc, and leads the Label on the extended
	// form. A single character or emoji; the widget does not size an image.
	Icon string

	// Label turns the disc into a pill with the word beside the glyph.
	Label string

	// OnTap is the action. Nil leaves the button in place and inert.
	OnTap func()

	// Variant picks the fill. The zero value is the theme's own Button
	// pairing, which on every bundled theme is the primary fill.
	Variant Variant

	// Emphasis is passed through to the Button. The zero value is filled,
	// which is what a FAB is; an outlined or ghost FAB is unusual but not
	// forbidden.
	Emphasis Emphasis

	// Size picks the diameter. The zero value is FABRegular.
	Size FABSize

	// Disabled draws the button muted and drops taps, as Button does.
	Disabled bool

	// AccessibilityLabel is the spoken name. Required for an icon-only FAB;
	// on the extended form it replaces the Label as the name.
	AccessibilityLabel string

	// AccessibilityHint says what happens on activation, as on Button.
	AccessibilityHint string

	// Style is applied after the widget's own props and before Disabled, so
	// a look can be overridden and inertness cannot.
	Style []core.StyleProp

	// FocusRef lets the caller move focus to the button.
	FocusRef *core.FocusRef
}
```

FAB is the floating action button: the one primary action of a screen, drawn as a raised disc that sits over the content rather than in it.

	comps.FAB{Icon: "+", AccessibilityLabel: "New note", OnTap: create}
	comps.FAB{Icon: "✎", Label: "Compose", OnTap: compose}   // the extended form

It is a comps.Button in a circle, and nothing more: the treatment (Variant × Emphasis, disabled dimming, the caller's Style landing after the widget's own) is Button's, so a FAB and a Button on the same screen cannot disagree about what "primary" looks like.

#### Where it floats

The widget does not place itself. A floating thing needs a layer to float on, and the only container that draws one child over another is core.ZStack, which sizes to its largest layer — so a FAB that wrapped its own screen would have to know how big the screen is. The screen already knows: Screen.Floating takes the FAB and places it bottom-end over the content, above the Footer, and that is the intended way to use it.

	comps.Screen{
	    Scroll:   true,
	    Children: []core.View{list},
	    Floating: comps.FAB{Icon: "+", AccessibilityLabel: "Add", OnTap: add},
	    Footer:   comps.BottomBar{...},
	}

A FAB placed anywhere else is an ordinary round button in the flow, which is also fine — a toolbar can hold one — it just does not float.

#### Two shapes

Icon-only is a disc: Width and Height equal, BorderRadius half of that, no padding so the glyph centres. With Label set it is the \*extended\* FAB, a pill wide enough for the glyph and the word; the height is the same so the two forms sit at the same place on a screen and a label can be added without the button moving.

	┌──────┐        ┌─────────────────┐
	│  +   │        │  ✎  Compose     │
	└──────┘        └─────────────────┘
	  disc              extended

The sizes are fixed points rather than the theme's spacing scale, because a FAB is a \*touch target\* first: 56 is the platform norm for the regular size and 40 for the small one, and neither sits on a scale whose steps are 4, 8, 16, 24, 32. Spacing does still set the extended form's horizontal padding.

#### Accessibility

A "+" is a glyph, not a name, so an icon-only FAB needs AccessibilityLabel and the widget gives it nothing to fall back on: it would rather a screen reader say "plus" than say a wrong name the widget invented. The extended form is named by its Label like any button, and AccessibilityLabel replaces that where the word on the pill is too short to explain the action.

#### Theme roles read

	Fill and ink   as comps.Button: the theme's Button base for the zero
	               Variant, the variant's colour and contrast-picked ink
	               otherwise
	Padding        Spacing.MD, on the extended form's sides

<small>[comps/fab.go:71](https://github.com/rohanthewiz/grmob/blob/master/comps/fab.go#L71)</small>

#### func (FAB) Render

```go
func (f FAB) Render(ctx *core.Context) *core.Node
```

Render builds the round (or pill) Button.

<small>[comps/fab.go:139](https://github.com/rohanthewiz/grmob/blob/master/comps/fab.go#L139)</small>

### type FABSize

```go
type FABSize string
```

FABSize selects a FAB's height, and its width when it is a disc.

<small>[comps/fab.go:113](https://github.com/rohanthewiz/grmob/blob/master/comps/fab.go#L113)</small>

```go
const (
	// FABRegular is 56 points, the platform default; the zero value.
	FABRegular FABSize = ""
	// FABSmall is 40 points, for a secondary action beside a regular one or
	// a FAB in a dense layout.
	FABSmall FABSize = "small"
)
```

### type LabeledSeparator

```go
type LabeledSeparator struct {
	// Label is the word in the rule. Empty draws the rule unbroken.
	Label string

	// Color overrides the rules' tint, as Separator.Color does.
	Color string

	// Style is applied to the row after its defaults.
	Style []core.StyleProp
}
```

LabeledSeparator is the rule with a word in it — the "or" between "Sign in with Google" and the email form, the "Today" over a day's messages.

	comps.LabeledSeparator{Label: "or"}

	──────────────── or ────────────────

It is a Row of two Separators that each grow to half the slack, with the label between them, so the word stays centred at any width and the rules are the theme's own hairline rather than a second one drawn here. An empty Label draws one unbroken rule, which is just a Separator with more nodes; it is allowed so a label that is sometimes empty does not need a branch.

#### Accessibility

The rules are hidden, as every Separator is. The label is not: "or" between two ways to sign in is part of what the screen says, and a reader who skips it hears two sign-in buttons with nothing to say they are alternatives.

#### Theme roles read

	Rules   ColorPalette.BorderColor, through Separator
	Label   Typography.Caption over TextSecondary
	Gap     Spacing.SM either side of the label

<small>[comps/labeled_separator.go:29](https://github.com/rohanthewiz/grmob/blob/master/comps/labeled_separator.go#L29)</small>

#### func (LabeledSeparator) Render

```go
func (s LabeledSeparator) Render(ctx *core.Context) *core.Node
```

Render builds Row(Separator grow, Text, Separator grow).

<small>[comps/labeled_separator.go:41](https://github.com/rohanthewiz/grmob/blob/master/comps/labeled_separator.go#L41)</small>

### type Screen

```go
type Screen struct {
	// Children are the screen's content, laid out top to bottom in the
	// column. A nil entry is skipped (see above).
	Children []core.View

	// Scroll wraps the column in core.Scroll, making the whole screen
	// scrollable. Leave it false when the screen has its own scrolling region
	// inside it — a core.List, or a Scroll around one section — since a
	// scroll view nested in a scroll view fights for the same drag on both
	// natives.
	//
	// Following that advice with a List costs nothing in layout: the scaffold
	// drops its own inset when the List is the whole content, so the page sits
	// where the scrolled Column drew it. See "A scrolling child is the page".
	Scroll bool

	// KeyboardAware makes that scroll region shrink to sit above the software
	// keyboard, so a focused field near the bottom of a form is scrolled
	// somewhere visible rather than under the keys. See core.KeyboardAware
	// for what each platform does with it and what it deliberately does not
	// cover.
	//
	// Without Scroll it lifts the content column whole instead, which is the
	// behavior a screen with something docked at its bottom wants — chat's
	// composer, a checkout bar — since that bar sits outside any scrolling
	// region and is the one thing the keyboard covers.
	KeyboardAware bool

	// Gap is the uniform vertical spacing between children, in points. Zero
	// means "don't set one", not "zero spacing" — the theme's Column base
	// keeps whatever it had. Use Gap for uniform runs and core.Spacer between
	// specific children when the spacing differs (that rule predates this
	// widget; see examples/fintechapp).
	Gap float64

	// Fill makes the column claim the full height of the safe area
	// (FlexGrow(1)) rather than shrinking to its content. Set it when a child
	// needs to expand into the leftover space — a list that should fill the
	// screen and push a footer to the bottom — because a FlexGrow child can
	// only grow inside a parent that has height to give.
	//
	// Fill with Scroll makes the scrolled content at least as tall as the
	// viewport, which is how you bottom-anchor a footer on a short page, or
	// keep a screen's background reaching the bottom edge. The scroll region
	// grows too (FlexGrow(1) on the Scroll, as a Footer gives it), because the
	// content can only be as tall as the viewport if the viewport is the safe
	// area's height. The browser host page and Compose made the Scroll that
	// tall regardless. SwiftUI measures a Scroll in a column at its content
	// height and reads its viewport off its own size, so the minimum was the
	// content again: a short page left the window's white below it (seen on
	// the iOS 26.5 simulator).
	Fill bool

	// Footer is pinned below the content, outside the scroll region: the slot
	// for a comps.BottomBar, a checkout bar, or a composer that must not scroll
	// away. Nil keeps the scaffold exactly as it is without it.
	//
	// With a Footer the SafeArea holds two children instead of one, and the
	// content region takes the leftover height so the footer sits on the
	// bottom edge even when the content is short:
	//
	//	SafeArea
	//	  ├─ Scroll FlexGrow(1)   (or the Column, growing, when Scroll is false)
	//	  │    └─ Column
	//	  └─ Footer
	//
	// Growing is implied rather than requiring Fill as well, because a footer
	// that floats up under short content is never what a bottom bar means. The
	// footer takes no inset or style from the scaffold: it is the caller's
	// widget, full-width, and draws its own background and padding.
	//
	// KeyboardAware still lands on the scroll region or the column, so a
	// focused field in the content is kept visible. The footer itself is not
	// lifted over the keyboard, which is how both platforms treat a tab bar.
	Footer core.View

	// Floating is a view drawn over the content, pinned to the bottom-end
	// corner: a comps.FAB, almost always. When set, the content (the scroll
	// region, or the column when there is none) becomes the base layer of a
	// core.ZStack that grows to fill the safe area, and Floating is the layer
	// on top, placed core.StackAlignBottomEnd with a Spacing.LG margin.
	//
	//	SafeArea
	//	  ├─ ZStack FlexGrow(1)
	//	  │    ├─ Scroll / Column   Width 100%, Height 100%   ← the content
	//	  │    └─ Floating          StackAlignBottomEnd
	//	  └─ Footer
	//
	// The Footer stays below the stack, so a FAB floats above a BottomBar
	// rather than on it, which is where both platforms put one.
	//
	// The base layer states its size in percent because a stack centres and
	// hugs every layer that says nothing (see core.ZStack, "What the stack
	// sizes to"): without those two props the content would sit in the middle
	// of the screen as wide as its widest row. The stack, not the column, takes
	// FlexGrow(1): a layer of a stack has no main axis to grow along.
	//
	// Content under the button: the last row of a scrolling list can end
	// beneath it. The scaffold does not pad the content for it, because it
	// cannot see the list's own inset; give the last item room, or end the
	// list with a Spacer.
	//
	// Nil changes nothing, which keeps the zero value byte-identical to
	// SafeArea(Column(...)).
	Floating core.View

	// Style is applied to the column, after Gap and Fill, so a caller can
	// override either — or add padding and a background the scaffold itself
	// has no opinion about.
	Style []core.StyleProp
}
```

Screen is the root scaffold every app in this repo was hand-spelling: the safe-area inset, an optional scroll region, and the vertical column that holds the screen's content.

	SafeArea
	  └─ Scroll            (only when Scroll is true; KeyboardAware rides here)
	       └─ Column       ← Gap / Fill / Style land here
	            ├─ Children[0]
	            └─ …

Five call sites spelled some subset of that by hand, and each picked its own subset — one wrapped in Scroll, two set a Gap, one set FlexGrow(1), and no two agreed on the order the props were written in. The shape is not hard to type; the value of naming it is that there is now one place to hang the things a screen root will eventually need (a pull-to-refresh region, per-platform inset behavior) instead of five — KeyboardAware below is the first of them to arrive.

#### The zero value is exactly SafeArea(Column(children...))

Every field defaults to contributing nothing, so the zero value renders the bare scaffold and no style props at all — the theme's Column base carries through untouched. That is deliberate and it is what let all five migrations below stay byte-identical: a field only speaks when the caller sets it. It applies specifically to Gap, which is applied only when non-zero. An explicit core.Gap(0) would \*overwrite\* a gap the theme's Column base had set (style props mutate the style directly rather than merging into it), so "unset" and "zero" have to mean the same thing here — the absence of a gap, not the imposition of one.

#### Nil children are skipped

Children flows into core.Column's argument list, which skips nil items (the same contract that makes core.MaybeProp work). So the conditional-region idiom this codebase already uses for slots —

	var banner core.View
	if offline {
	    banner = OfflineBanner()
	}
	return comps.Screen{Children: []core.View{banner, body}}

— costs the tree no node at all when the condition is false, rather than the empty Fragment a core.If would leave behind for the reconciler to walk on every pass. (That Fragment draws nothing; the cost is the node, not a gap.)

#### A scrolling child is the page, and is inset once

Screen's column carries the theme's Components.Column base, whose only entry in every bundled theme is the standard 12/16 inset. So does core.List — it is the one other container in the tree built on that same base. A screen whose whole content is a List therefore used to be inset twice, and the doubling is invisible in code because neither inset is written anywhere:

	SafeArea
	  └─ Column   padding 12/16   ← the theme's, via Screen
	       └─ List padding 12/16   ← the theme's, again

Every child of that list drew 16 points further in than the same content in a Scroll'd Column, which is the shape Screen.Scroll's own documentation recommends migrating \*away\* from. So the scaffold now drops its column's padding when its content is a single scrolling page:

	Screen{Children: []core.View{core.List(rows...)}}   inset once, by the List

Three things about the rule are deliberate.

"Only child" is counted after nil entries are skipped, so the conditional-slot idiom above keeps working: a screen holding a nil banner and a List is a single-child screen, exactly as the tree the reconciler walks is. That is why the decision is made on the \*rendered\* child rather than on the Go value — the count that matters is the one core.Column would arrive at, and a wrapper widget (comps.GroupedList) is a List only after it renders.

The set is node types that scroll and arrive pre-inset, which today is core.List alone. core.Scroll is deliberately outside it: a Scroll carries no theme base, so its content is inset once — by this column — and dropping that would move the page rather than unstack it.

Style still wins. The cleared padding is applied ahead of the caller's Style props, so a screen that asks for core.Padding(24) around its list gets 24, and one that wants the old doubled behavior can still spell it. Nothing else about the column changes: a Gap, a Fill and a background all survive, because it is only the inset that was ever duplicated.

<small>[comps/screen.go:90](https://github.com/rohanthewiz/grmob/blob/master/comps/screen.go#L90)</small>

#### func (Screen) Render

```go
func (s Screen) Render(ctx *core.Context) *core.Node
```

<small>[comps/screen.go:252](https://github.com/rohanthewiz/grmob/blob/master/comps/screen.go#L252)</small>

### type Separator

```go
type Separator struct {
	// Color overrides the hairline tint. Empty takes the theme's Border role.
	Color string

	// Thickness is the rule's height in px; 0 means 1. Fractional values are
	// carried through to the platforms as-is (a "0.5px" hairline is a real
	// request on a 2x/3x display, and both renderers parse a float).
	Thickness float64

	// Inset indents the rule from both ends, in px. This is the list idiom
	// where the rule starts under the text rather than under the leading
	// avatar or checkbox, so the leading column reads as one continuous
	// stripe.
	//
	// It is applied as core.MarginHorizontal, which writes the two explicit
	// sides as well as the axis shorthand. The field has now been spelled
	// three ways for one reason each: a Left/Right pair, because the two web
	// targets once read the per-side fields only and dropped the shorthand; a
	// bare EdgeInsets.Horizontal, once every renderer resolved the shorthand
	// into the unset sides; and the prop, because a whole EdgeInsets through
	// UseStyle replaces Margin outright and so clears any vertical gap the
	// caller's Style below asked for. The prop touches one axis and leaves
	// the other alone, which is what this field always meant.
	Inset int

	// Style is applied last, so every default above is overridable.
	Style []core.StyleProp
}
```

Separator is the hairline rule between list rows and between sections.

core.Divider already draws a line, but it takes a literal color and force-applies Margin(8) — an unconditional gap that makes it wrong inside a list, which is presumably why neither example that wanted a rule used it. Separator leaves spacing to the caller and takes its tint from the theme's Border role, so the common case is the zero value:

	comps.Separator{}

The tint reads through ColorPalette.BorderColor rather than off the Border field, so a theme written before that role existed draws a visible default hairline instead of an invisible one. Surface would have been the nearest pre-existing neutral and is the wrong answer: it is a \*fill\* color, so on a Surface-colored panel a Surface hairline disappears.

It is always hidden from assistive technology. A rule is decoration: it carries no information a screen reader can use, and announcing one between every pair of rows in a list turns a 20-row feed into 39 utterances.

#### Horizontal only

There is no Vertical field yet. A vertical rule has to stretch to its row's height, which means cross-axis stretch, and that used to be the blocker: neither renderer mapped AlignItems "stretch", so the field would have advertised something that collapsed to zero height on both platforms.

Both renderers map it today — Compose pins a stretched Row to IntrinsicSize.Max and gives each child fillMaxHeight(), and SwiftUI's GrMobFlexStack proposes the full cross extent to a stretched child — so the field is now a widget change rather than a renderer one, waiting on a caller that wants it. One asymmetry to know when it lands: a Row reads alignItems alone and never the simpler Align fallback (Align is a text-alignment concept and has never applied to a row's vertical axis), so the containing row has to spell out AlignItems "stretch".

<small>[comps/separator.go:44](https://github.com/rohanthewiz/grmob/blob/master/comps/separator.go#L44)</small>

#### func (Separator) Render

```go
func (s Separator) Render(ctx *core.Context) *core.Node
```

<small>[comps/separator.go:73](https://github.com/rohanthewiz/grmob/blob/master/comps/separator.go#L73)</small>

### type StepIndicator

```go
type StepIndicator struct {
	// Steps are the step names, in order.
	Steps []string

	// Current is the zero-based index of the step in progress. It is clamped
	// into the Steps range, so a flow's "finished" index draws every step but
	// the last as done.
	Current int

	// OnTap receives the index of a tapped done step. Nil makes the strip a
	// display of progress with no targets.
	OnTap func(int)

	// Label prefixes the strip's accessible name, for a screen with more than
	// one flow ("Checkout, step 2 of 4: Address").
	Label string

	// StepLabel builds one step's accessible name from its zero-based index,
	// its entry in Steps and whether it is done. Nil gives "Step 2: Address",
	// with ", done" after a done step's. The current step's state is not a
	// parameter: it is announced as core.CurrentStep, in the platform's words.
	StepLabel func(index int, label string, done bool) string

	// PositionLabel builds the strip's accessible name from the zero-based
	// current index, the number of steps and the current step's entry in
	// Steps. Nil gives "Step 2 of 4: Address", prefixed by Label when set.
	// Label is not applied to a caller's PositionLabel, which can include it
	// itself.
	PositionLabel func(current, total int, label string) string

	// Style is applied to the strip after the widget's own props.
	Style []core.StyleProp
}
```

StepIndicator is the "step 2 of 4" header of a multi-screen flow: numbered circles joined by short rules, done steps ticked, the current step filled.

	comps.StepIndicator{
	    Steps:   []string{"Account", "Address", "Payment", "Review"},
	    Current: step.Get(),
	    OnTap:   step.Set, // done steps only
	}

	┌ Scroll Horizontal  role=navigation  "Step 2 of 4: Address" ───────────┐
	│ (✓) Account ── (2) Address ── (3) Payment ── (4) Review               │
	│  done, button    current        upcoming       upcoming              │
	└───────────────────────────────────────────────────────────────────────┘

#### The overflow decision: scroll, not collapse

Five or six labelled steps do not fit a phone's width. The plan offered two answers: collapse to "2 / 4" past a threshold, or let the strip scroll sideways. Collapsing needs a width to compare against, which Go does not have, so any threshold would be a guess that is wrong on some screen. The strip is a core.Scroll with core.Horizontal, which every target already scrolls, and a flow short enough to fit simply does not move.

The Scroll is the strip, as it is in ChipStrip, and nothing wraps it. Its first version sat inside a Row because the web host pages sized every Scroll as a screen's vertical viewport, which collapsed a sideways strip to 0px inside a column. That rule now leaves horizontal Scrolls their content height (see the Scroll rules in wasm/index.html), so the wrapper went away.

#### Which steps can be tapped

Only done steps, and only when OnTap is set. Going back to fix an address is what a flow allows; jumping ahead past a step that has not been validated is not, and a widget that made upcoming steps tappable would push every caller to write that guard. The current step is not tappable either: tapping it would do nothing.

#### Accessibility

The strip is RoleNavigation when OnTap is set, because done steps then are destinations, and RoleGroup when it is not, because a picture of progress is not navigation. Either way its name states the position: "Step 2 of 4: Address", prefixed by Label when one is given. Each step is named ("Step 1: Account, done", "Step 2: Address", "Step 3: Payment") and a tappable one is RoleButton. The circle, its glyph and the rules are drawn for sighted users and hidden from assistive technology, so a step is read once.

The current step states core.CurrentStep: aria-current="step" on the web and the selected state on both natives. It used to be a ", current" name suffix. "done" stays a word in the step's name, because no platform has a completed state: ARIA has no attribute for it, and Compose's and SwiftUI's semantics have no property either. The three ARIA near misses each say something false:

	aria-current    names the one step the flow is on. A done step is exactly
	                the one it is not on, and core.CurrentStep already marks
	                the step that is.
	aria-checked    a checkbox's state. It announces a control the user ticks
	                and unticks, and no step is ticked by being tapped.
	aria-selected   one choice of a set. Every done step is done at once, so
	                there is no set for it to be one of — and a tappable done
	                step is a button, which ARIA does not give aria-selected.

comps.Calendar's ", today" left its name when core.CurrentDate gave the web targets a word for it; ", done" has no such word to move to.

#### Names in the app's language

Since the word has to be in the name, the names are the caller's to write. StepLabel builds each step's name and PositionLabel the strip's; nil gives the English defaults above. This is the seam Calendar's DayLabel and MonthLabel are: the widget knows the facts (index, total, done), and the app knows the language.

#### Theme roles read

	Done circle        Colors.SuccessColor(), ink chosen by Variant.Ink
	Current circle     Colors.Primary, ink chosen by Variant.Ink
	Upcoming circle    Colors.ControlBorder ring (BorderColor() if unset),
	                   Colors.TextSecondary number
	Rule               Colors.SuccessColor() after a done step, else
	                   Colors.BorderColor()
	Labels             Typography.Body; the current step bold, upcoming steps
	                   in Colors.TextSecondary
	Glyphs             Typography.Caption, bold
	Gap                Spacing.XS

<small>[comps/step_indicator.go:97](https://github.com/rohanthewiz/grmob/blob/master/comps/step_indicator.go#L97)</small>

#### func (StepIndicator) Render

```go
func (s StepIndicator) Render(ctx *core.Context) *core.Node
```

Render builds the horizontal Scroll of steps and rules.

<small>[comps/step_indicator.go:144](https://github.com/rohanthewiz/grmob/blob/master/comps/step_indicator.go#L144)</small>

### type Tabs

```go
type Tabs struct {
	Items []core.TabItem // build with core.Tab(label, icon)
	// Selected is the controlled selection index; pair it with OnChange
	// writing to the state it is read from.
	Selected int
	OnChange func(int)
	// Content holds the tab pages. By the core.TabView contract all pages
	// are children of the node; the native side shows the selected one.
	Content []core.View
}
```

Tabs is the named-field facade over core.TabView.

Wrap, not supersede (the open question in the element-lessons plan): core.TabView defines a wire contract — the "TabView" node type with its tabs/selectedIndex/onTabChange props that the native renderers consume — and node-type contracts belong in core, next to the registry of types the renderers know. What TabView lacks is only ergonomics: four positional option props with no record of which is which at a call site. This struct supplies the field names and delegates everything else, so there is exactly one tab implementation to keep in sync with the renderers.

<small>[comps/tabs.go:15](https://github.com/rohanthewiz/grmob/blob/master/comps/tabs.go#L15)</small>

#### func (Tabs) Render

```go
func (t Tabs) Render(ctx *core.Context) *core.Node
```

<small>[comps/tabs.go:26](https://github.com/rohanthewiz/grmob/blob/master/comps/tabs.go#L26)</small>

### type TreeNode

```go
type TreeNode struct {
	// ID names the node to Expanded, OnToggle, OnSelect and Selected. It must
	// be unique in the whole tree and not only among siblings: the caller's
	// Expanded map has one key space.
	ID string

	// Label is the row's text and its spoken name.
	Label string

	// Leading is drawn between the chevron column and the label: a folder or
	// file icon. It is decoration and is hidden from accessibility; say what
	// it means in Label if it means something.
	Leading core.View

	// Children are the nodes under this one. A node with any is a branch.
	Children []TreeNode

	// Branch makes a node with no Children a branch all the same: an empty
	// folder, or one whose children are fetched when it first opens. Without
	// it such a node would draw as a leaf and could never be asked to open.
	Branch bool
}
```

TreeNode is one row of a TreeView, and everything under it.

<small>[comps/tree_view.go:22](https://github.com/rohanthewiz/grmob/blob/master/comps/tree_view.go#L22)</small>

### type TreeView

```go
type TreeView struct {
	// Nodes are the top-level nodes, in order.
	Nodes []TreeNode

	// Expanded says which branches are open, by ID. A missing ID is shut, so
	// a nil map is a fully collapsed tree.
	Expanded map[string]bool

	// OnToggle receives the ID of a tapped branch. The caller flips its entry
	// in Expanded. Nil with any branch in Nodes reports ConcernTreeViewInert.
	OnToggle func(id string)

	// OnSelect receives the ID of a tapped leaf. Nil draws leaves as text,
	// which is right for an outline that is only read.
	OnSelect func(id string)

	// Selected is the ID of the chosen leaf, or "" for none. A Selected that
	// names a branch, or a leaf inside a shut branch, marks nothing.
	Selected string

	// Indent is how far each level sits to the right of its parent, in
	// points. Zero takes the theme's Spacing.LG. An int because it is spent
	// as a padding, and core's paddings are whole points.
	Indent int

	// Label names the outer list for a screen reader ("Project files").
	Label string

	// Style is applied to the outer column after the widget's own props.
	Style []core.StyleProp
}
```

TreeView is an indented, expandable hierarchy: a file browser, a document outline, a category picker.

	comps.TreeView{
	    Label:    "Project files",
	    Nodes:    files,
	    Expanded: open.Get(),                  // map[string]bool, the caller's
	    OnToggle: func(id string) { … },       // flip open[id], Set a copy
	    Selected: chosen.Get(),
	    OnSelect: chosen.Set,
	}

	┌ Column  role=list  "Project files" ────────────────────────────────┐
	│ ┌ Box  role=listitem  level=1 ───────────────────────────────────┐ │
	│ │ Row  role=button  expanded   "docs"          ▾ 📁 docs         │ │
	│ │ ┌ Column  role=list  (after an Indent-wide spacer) ──────────┐ │ │
	│ │ │ Box  role=listitem  level=2                                │ │ │
	│ │ │   Row  role=button  current   "guide.md"      📄 guide.md  │ │ │
	│ │ └────────────────────────────────────────────────────────────┘ │ │
	│ └────────────────────────────────────────────────────────────────┘ │
	│ ┌ Box  role=listitem  level=1 ───────────────────────────────────┐ │
	│ │ Row  role=button  collapsed  "src"           ▸ 📁 src          │ │
	│ └────────────────────────────────────────────────────────────────┘ │
	└────────────────────────────────────────────────────────────────────┘

#### A branch toggles, a leaf selects

One row is one target, so a tap has one meaning: a branch row calls OnToggle and a leaf row calls OnSelect. A branch that could also be chosen would need two targets in one row (the chevron and the words), which is two buttons with the same name for a screen reader and a 20pt chevron for a thumb. A picker whose categories can themselves be chosen can say so in data: give the branch a first child that stands for it ("All of Fiction").

#### The caller owns what is open

Expanded is the caller's map and OnToggle only reports an ID. Which folders are open is navigation state: an app wants to restore it, to open the path to a search hit, to collapse everything. A widget that kept the map in a hook could offer none of those, and would also have to hold a hook, which would forbid rendering a TreeView conditionally. It holds none.

The map must be replaced and not mutated in place (copy, flip, Set), as any state value must.

#### Shut branches are not rendered

A shut branch's children are absent from the tree, not hidden in it, so a tree of ten thousand nodes costs what its open part costs. The price is that a node's own transient native state does not survive its parent closing; a TreeNode is a label, so it has none.

#### The roles: nested lists now, a tree later

ARIA's pattern for this widget is \`tree\` and \`treeitem\`, and core leaves the pair out on purpose (core/role.go, "The depth question"): it is a third collection pattern with its own keyboard contract (one tab stop, Up/Down to walk, Right/Left to open and shut), and that contract is the web runtime's to supply. Stamping the roles without it would announce a tree and then not behave like one.

So the structure is the one HTML itself uses for an outline, a list whose items hold lists: RoleList, RoleListItem with core.AccessibilityNestingLevel and, inside each item, a button. The button is inside the item rather than being it, because a list's child must be a listitem and a listitem is not a control. A branch's button is comps' shared disclosure shape, so it states expanded or collapsed on every pass; a reader hears "docs, collapsed, button, level 1". Every branch and leaf is a tab stop, which is slower than a tree's arrows and is never wrong.

The roles are not in the API. Swapping them for \`tree\` and \`treeitem\`, if core gains the pair, changes no caller.

On the two phones the difference does not exist: VoiceOver and TalkBack walk by swipe. Neither has a nesting-depth property, so the level reaches the web only (see core.Style's AccessibilityNestingLevel), and the indent is what says depth on a phone.

#### The chosen leaf

Selected's row states core.CurrentTrue, which is aria-current on the web and the selected state on both natives. It is not aria-selected, which ARIA allows on an option, a row, a tab or a gridcell, and never on a button.

#### Theme roles read

	Label          Typography.Body, Colors.TextPrimary
	Chosen leaf    bold, Colors.PrimaryInkColor(), on Colors.Surface
	Chevron        Typography.Body, Colors.TextSecondary
	Row padding    Spacing.XS by Spacing.SM; gap Spacing.SM
	Indent         Spacing.LG per level, unless Indent is set

<small>[comps/tree_view.go:139](https://github.com/rohanthewiz/grmob/blob/master/comps/tree_view.go#L139)</small>

#### func (TreeView) Render

```go
func (tv TreeView) Render(ctx *core.Context) *core.Node
```

Render builds the nested lists. It takes no hook slot.

<small>[comps/tree_view.go:188](https://github.com/rohanthewiz/grmob/blob/master/comps/tree_view.go#L188)</small>

### type TwoPane

```go
type TwoPane struct {
	// First and Second are the two panes: list and detail, content and
	// controls, left page and right page. First is leading (left in a
	// left-to-right layout) or top.
	First, Second core.View

	// Ratio is the fraction of the width First takes in a ratio split (rule
	// 3). Zero means 0.5; a value outside (0, 1) is clamped to it. A list
	// beside a detail usually wants about 0.4.
	Ratio float64

	// Gap is the space between the panes in a ratio split and in a stacked
	// compact layout. Zero means the theme's MD spacing. It is not applied
	// around a hinge — see "Lining up with the hinge".
	Gap float64

	// SplitAt is the smallest width class that splits side by side without
	// a fold. Zero means core.SizeMedium, which is where an unfolded
	// book-style foldable and a portrait tablet land; core.SizeExpanded keeps
	// medium windows single-pane for content that needs width on both sides.
	SplitAt core.SizeClass

	// Compact is what a compact window with no separating fold shows. Zero is
	// TwoPaneStack.
	Compact TwoPaneCompact

	// Origin is the TwoPane's top-left in window coordinates, for aligning to
	// a hinge when the pane does not start at the window's corner. Only X and
	// Y are read. The system-bar part of it is core.Window.Insets; see
	// "Lining up with the hinge" above.
	Origin core.WindowRect

	// IgnoreHorizontalFold skips rule 2, for a TwoPane inside a scrolling
	// column. Scrolling moves the pane up and down past a horizontal hinge,
	// so no fixed Origin.Y can say where the hinge falls in it, and a First
	// sized to a stale offset is worse than a ratio split. A vertical hinge
	// is unaffected: vertical scrolling does not move anything sideways.
	IgnoreHorizontalFold bool

	// Style is applied to the container after the widget's own props.
	Style []core.StyleProp
}
```

TwoPane lays two views out side by side when the window has room for both, one after the other (or just one) when it does not, and — on a foldable — on either side of the hinge rather than across it.

	comps.TwoPane{
	    First:   inboxList,
	    Second:  messageDetail,
	    Compact: comps.TwoPaneFirst, // a phone shows the list; a tap navigates
	}

#### The decision, in order

The first rule that applies wins:

 1. a separating fold, vertical     Row:    First | hinge | Second
 2. a separating fold, horizontal   Column: First / hinge / Second
 3. width class ≥ SplitAt           Row:    First | Gap | Second, by Ratio
 4. otherwise (compact)             Compact decides: both stacked, or one

A fold outranks width because it is a physical fact about the glass: an unfolded book-style device is medium or expanded \*and\* has a hinge down the middle, and a ratio split that happened to put a button on the crease is the bug foldable support exists to prevent. A horizontal fold is what the tabletop posture looks like — the natural layout there is content above the hinge and controls below, which is rule 2 with First above.

Only a \*separating\* fold is laid out around. A flat, continuous panel (a Galaxy Z Fold opened flat) reports a fold the platform says content may cross, and falls through to rule 3 so an app is not split in half on a screen with nothing in the middle.

#### Lining up with the hinge

Fold bounds are in window coordinates (see core/window.go) and a TwoPane lays out in its own, so the two agree only when the TwoPane starts where the window does. Origin is the pane's top-left corner in window coordinates, for the layouts where it does not: a TwoPane under an 64dp app bar in tabletop posture passes Origin{Y: statusBar + 64}. The status bar's share of that is core.Window.Insets.Top (see core.SafeInsets), so the value is a sum of what the window reports and what the caller drew itself, not a measurement it has to guess. A TwoPane that fills the window along the split axis — the usual arrangement for a vertical hinge, where nothing sits to its left — needs none.

First is sized to end exactly at the hinge (a fixed width or height) and Second grows to fill what remains, which means the split is exact on the First side and assumes the TwoPane reaches the window's far edge on the Second. A hinge the pane does not actually contain (First would be zero or negative, or the hinge sits past the window) falls through to the ratio rules rather than drawing a pane with no room.

An occluding hinge (a dual-screen seam with real width) becomes a spacer of that width, so nothing is drawn under it. A non-occluding one is a line and adds nothing; each pane's own padding keeps its content off the crease.

#### One hook

TwoPane calls hooks.UseWindow, so it re-renders itself when the device folds, unfolds or bends, with nothing for the caller to wire. That makes the rule Accordion and Snackbar document apply here too: render a TwoPane in a stable position on every pass rather than conditionally.

#### Filling

The container grows (FlexGrow 1) and stretches its panes along the cross axis. A side-by-side split has to fill the height it is given to look like two panes rather than two cards, and a top/bottom split has to fill the height for the hinge arithmetic to mean anything, so filling is the default and Style can undo it.

<small>[comps/two_pane.go:79](https://github.com/rohanthewiz/grmob/blob/master/comps/two_pane.go#L79)</small>

#### func (TwoPane) Render

```go
func (p TwoPane) Render(ctx *core.Context) *core.Node
```

Render reads the window, resolves the arrangement and builds it.

<small>[comps/two_pane.go:232](https://github.com/rohanthewiz/grmob/blob/master/comps/two_pane.go#L232)</small>

### type TwoPaneCompact

```go
type TwoPaneCompact int
```

TwoPaneCompact chooses what a compact window shows.

<small>[comps/two_pane.go:123](https://github.com/rohanthewiz/grmob/blob/master/comps/two_pane.go#L123)</small>

```go
const (
	// TwoPaneStack shows both panes, First above Second. Right for content
	// and controls that both belong on screen.
	TwoPaneStack TwoPaneCompact = iota
	// TwoPaneFirst shows only First — the list in list–detail, where the
	// caller navigates to the detail on a phone.
	TwoPaneFirst
	// TwoPaneSecond shows only Second — the detail, once something is
	// selected.
	TwoPaneSecond
)
```

### type Wizard

```go
type Wizard struct {
	// Steps are the flow's steps, in order.
	Steps []WizardStep

	// Current is the zero-based index of the step shown. It is clamped into
	// the Steps range.
	Current int

	// OnChange receives the index to move to: Current-1 from Back, Current+1
	// from Next, a done step's index from the indicator. Nil with more than
	// one step reports ConcernWizardInert.
	OnChange func(step int)

	// OnFinish is called by the last step's button. Nil leaves that button
	// disabled: a Finish that does nothing reads as a hung app.
	OnFinish func()

	// NextLabel, BackLabel, FinishLabel and SkipLabel are the buttons' words.
	// Empty gives "Next", "Back", "Finish" and "Skip".
	NextLabel, BackLabel, FinishLabel, SkipLabel string

	// PositionLabel builds the status line from the zero-based current index,
	// the number of steps and whether the step is Optional. Nil gives "Step 2
	// of 3", with ", optional" after an Optional step's. The seam
	// StepIndicator.PositionLabel is: the widget knows the facts, the app
	// knows the language.
	PositionLabel func(current, total int, optional bool) string

	// Label names the group, and prefixes the indicator's name ("Checkout,
	// step 2 of 3: Gift note").
	Label string

	// TitleRef, when set, names the step's title, and every step change
	// (Next, Back, a tap on a done step) moves focus to it after OnChange:
	// the focus-after-navigation rule a page-style flow follows, so a reader
	// who pressed Next lands on the new step rather than on a button that is
	// now about something else. A ref is a hook and the Wizard holds none, so
	// the caller makes it (core.UseFocusRef), as Drawer's CloseRef is made.
	// On the web the title takes focus; on iOS VoiceOver's focus moves to it;
	// Compose has no way for a node to take TalkBack's focus, so there it does
	// nothing and the status line is what speaks.
	TitleRef *core.FocusRef

	// DetachFooter leaves the footer out of the wizard's column, for a caller
	// that places Footer() elsewhere. See "Where the footer goes".
	DetachFooter bool

	// Style is applied to the outer column after the widget's own props.
	Style []core.StyleProp
}
```

Wizard is a multi-step flow on one screen: a StepIndicator, the current step's title and body, and a Back / Next footer.

	comps.Wizard{
	    Label:   "Checkout",
	    Steps:   []comps.WizardStep{
	        {Title: "Address", Body: addressForm, Blocked: !addr.Valid()},
	        {Title: "Gift note", Body: noteField, Optional: true, Blocked: note == ""},
	        {Title: "Review", Body: summary},
	    },
	    Current:  step.Get(),
	    OnChange: step.Set,
	    OnFinish: placeOrder,
	}

	┌ Column  role=group  "Checkout" ───────────────────────────────┐
	│ StepIndicator   (✓) Address ── (2) Gift note ── (3) Review    │
	│ Text  role=status   "Step 2 of 3, optional"                   │
	│ Text  role=heading  "Gift note"                               │
	│ <Steps[Current].Body>                                         │
	│ Footer():  [ Back ]                              [ Skip ]     │
	└───────────────────────────────────────────────────────────────┘

#### The caller holds Current

As with Tabs and StepIndicator. The step a flow is on is the state an app most wants to own: to resume a half-finished checkout, to jump to the step a server-side error belongs to, to leave the flow from outside. OnChange receives the index to move to and the caller Sets it.

#### Which moves are offered

	Back             to Current-1. Absent on the first step and not merely
	                 disabled: there is nothing it could ever do there, and a
	                 dead button is a question ("why can't I?") with no answer.
	Next             to Current+1. Disabled while the step is Blocked, unless
	                 the step is Optional, when it reads SkipLabel instead.
	Finish           the last step's Next. It calls OnFinish and not OnChange.
	A done step      in the indicator, tappable (StepIndicator.OnTap). Later
	                 steps are not: jumping ahead would pass a Blocked step
	                 without the wizard having been asked.

#### Bodies must not own hooks

ONLY THE CURRENT STEP'S BODY IS RENDERED. A Body that calls a hook (core.NewState, forms.UseForm, a comps widget that holds one, such as Accordion or DatePicker) is therefore rendered on some passes and not on others, which is a conditional hook: every hook after it shifts onto a neighbour's slot on the pass the step changes. Debug mode reports it as cursor drift.

Hold every step's state above the Wizard, and hand each Body the values:

	addr := forms.UseForm(ctx, addrSpec)      // all steps' hooks, every pass
	note := core.NewState(ctx, "")
	comps.Wizard{Steps: []comps.WizardStep{
	    {Title: "Address", Body: addressFields(addr)},   // views only
	    {Title: "Gift note", Body: noteField(note)},
	}}

This is also what a wizard wants: a step's input must survive going Back and forward again, and state owned by a Body would be discarded with it. A Body that cannot avoid hooks can take a scope of its own, ctx.Scope(title), whose cursor does not disturb its siblings.

The Wizard itself holds no hook.

#### Where the footer goes

By default at the end of the wizard's own column. A form long enough to scroll wants the buttons pinned instead, and the pin is comps.Screen's Footer, so the footer is an exported view and DetachFooter stops the wizard drawing it twice:

	w := comps.Wizard{…, DetachFooter: true}
	comps.Screen{Scroll: true, KeyboardAware: true,
	    Children: []core.View{w}, Footer: w.Footer()}

Inline is the default because it depends on nothing but a Column.

#### Accessibility

The column is a RoleGroup named by Label. The indicator states the position for a reader who goes looking ("Step 2 of 3: Gift note"). The line under it says the same in fewer words and is a RoleStatus, so that a step change is announced where live regions are: a Next that replaced the screen's content and said nothing would leave a reader on a button that is now about something else. The title is a heading, so the new content is one heading-jump away.

With TitleRef set it also moves focus to the new title on every step change, which is what a page-style navigation does, and on iOS it is what makes a step change heard at all: VoiceOver announces no live region (core/role.go). Compose cannot move TalkBack's focus to a node, so there the status line is still the announcement.

#### Theme roles read

	Position line   Typography.Caption, Colors.TextSecondary
	Title           Typography.Title
	Buttons         comps.Button: Back outlined, Next filled
	Gaps            Spacing.MD between parts, Spacing.SM in the footer

<small>[comps/wizard.go:142](https://github.com/rohanthewiz/grmob/blob/master/comps/wizard.go#L142)</small>

#### func (Wizard) Footer

```go
func (w Wizard) Footer() core.View
```

Footer is the Back / Next row, for a caller that places it outside the wizard (with DetachFooter set). It reads the same fields Render does, so it must be taken from the same Wizard value on the same pass.

	first step     [            ]            [ Next ]
	middle step    [ Back ]                  [ Next ]   or [ Skip ]
	last step      [ Back ]                  [ Finish ]

<small>[comps/wizard.go:333](https://github.com/rohanthewiz/grmob/blob/master/comps/wizard.go#L333)</small>

#### func (Wizard) Render

```go
func (w Wizard) Render(ctx *core.Context) *core.Node
```

Render builds the column. It takes no hook slot.

<small>[comps/wizard.go:245](https://github.com/rohanthewiz/grmob/blob/master/comps/wizard.go#L245)</small>

### type WizardStep

```go
type WizardStep struct {
	// Title names the step in the indicator and is drawn as the heading over
	// its Body.
	Title string

	// Body is the step's content. It is rendered only while the step is the
	// current one; see "Bodies must not own hooks" on Wizard.
	Body core.View

	// Blocked disables Next (or Finish) while the step's input is not yet
	// acceptable. The caller computes it on every pass, usually from a form:
	// Blocked: !form.Valid(). The zero value lets the step advance, so a step
	// that is only read needs no field set.
	Blocked bool

	// Optional lets a Blocked step be passed all the same. Next stays enabled
	// and reads SkipLabel while the step is Blocked, so the button says what
	// pressing it will do: the step's input is not taken.
	Optional bool
}
```

WizardStep is one step of a Wizard.

<small>[comps/wizard.go:19](https://github.com/rohanthewiz/grmob/blob/master/comps/wizard.go#L19)</small>

