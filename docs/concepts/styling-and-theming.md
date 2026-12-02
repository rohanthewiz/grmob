# Styling & Theming

Styling in GrMob is pure configuration: a `Style` struct on each node,
assembled functionally from **style props**, with **themes** supplying the
defaults. No stylesheets, no cascade — what a node renders with is exactly
what its final `Style` struct says.

## Style props

Every widget accepts a variadic tail of `StyleProp`s:

```go
core.Text("Welcome",
    core.FontSize(18),
    core.TextColor("#333"),
    core.Padding(12),
)
```

A `StyleProp` is just a function over the node's style:

```go
type StyleProp interface{ Apply(*Style) }
```

Props apply in order, later ones overwriting the fields they touch. The
built-in set covers typography (`FontSize`, `FontWeight`, `TextColor`),
surfaces (`BackgroundColor`, `BorderRadius`, `Shadow`, `BorderColor`,
`BorderWidth`), box model (`Padding`, `Margin`, `Width`, `Height`,
`MinWidth`, `MaxWidth`, ...), flex layout (`FlexGrow`, `FlexShrink`,
`FlexBasis`, `Gap`, `Justify`, `AlignItemsProp`, `FlexDir`, `FlexWrap`),
positioning (`ZIndex`, `Left`, `Right`, `Bottom`), plus `Transition(ms,
easing)` for animated style changes and `Disabled(bool)` for the platform's
inert state.

`AlignItemsProp` takes the CSS values, `core.AlignItemsStretch` included: a
stretched child is sized to the container's cross axis rather than placed
along it, which both native renderers now implement (Compose has no stretch
alignment, so the children carry a fill modifier; SwiftUI's flex layout
proposes the cross extent directly).

### What each target honors

Most of `Style` means the same thing everywhere. Three groups do not, and the
difference is structural rather than an oversight:

| group | Android | iOS | WASM DOM | `htmlout` |
|---|---|---|---|---|
| typography, color, box model, borders, `Shadow`, `Gap`, `RowGap`/`ColumnGap`, `Justify`, `AlignItems`, `AlignSelf`, `FlexWrap`, `StackAlign`, `Transition`, `Rotate`, `Spin`, `Translate`, `Glide`, `Opacity`, `MirrorsRTL`, `Scale`, `RotateY`, `BackfaceHidden`, accessibility, `Disabled` | yes | yes | yes | yes |
| `Position` + `Top`/`Right`/`Bottom`/`Left`/`ZIndex`, `MaxHeight`, `WhiteSpace`, `FlexBasis`, `FlexDirection`, `Inert` | — | — | yes | yes |
| `MinWidth`, `MinHeight` | px, % | px, % | yes | yes |
| `Overflow` | `hidden` only | `hidden` only | yes | yes |
| `FlexShrink` | `0` only | yes | yes | yes |
| `MaxWidth` | px, % | px, % | yes | yes |
| `HoverStyle`, `FocusStyle`, `PseudoStates` | — | — | — | — |

`FlexShrink` has a row of its own because its gap is a different shape from the
others'. It is not that Compose has no way to say "do not shrink this item" —
it is that a Compose `Row` has no *proportional* shrink at all: an unweighted
child is measured against whatever main-axis space the children before it did
not take, so there is no factor in the arithmetic for a fractional value to
scale. Zero is not a proportion but a refusal, and a refusal is expressible —
`core.FlexShrink(0)` measures the child unbounded and lets the row overflow,
which is what the other three targets do with it. A fractional factor is
silently ignored on Android and honoured everywhere else.

`MaxWidth` left the second row once both natives could say it. It caps the
border box on all four targets, a stretched Column child fills up to the cap
and sits at the start of the line, and a wider `Width` loses to it. The natives
read the two forms `Width` takes there, points and percentages; any other CSS
unit is passed through verbatim to the web and ignored on device. One case
still differs: a `FlexGrow` child of a Row whose cap binds keeps its share and
leaves the rest of it empty, where CSS gives the remainder to the other growers.

The second row is CSS the natives have no direct equivalent for — Compose and
SwiftUI take a stack's axis from the node type and have no out-of-flow
placement model — so a layout that leans on it will not look the same on
device. The third row merges correctly on `Style` and is read by nothing: an
inline style cannot express a pseudo-state, so the web targets need a
generated stylesheet, not another declaration.

`StackAlign` and `AlignSelf` both let a child place itself, and they are two
props because they answer different containers. `AlignSelf` is CSS's flexbox
property: one axis, across the line of a `Row` or `Column`, whose identity
depends on the container's direction. `StackAlign` names both axes at once,
applies only inside a [`ZStack`](views.md#containers), and is the same nine
values as a SwiftUI `Alignment` and a Compose `Alignment`. See
[`ZStack`](views.md#containers) for the grid of placements and for why the
stack imposes them rather than the layer writing them.

`AlignSelf` moved into the first row on 2026-10-10 (N-100). It had been
listed with the out-of-flow CSS, but each native container knows its own axis
when it lays a child out, which is all the property needs: Compose places the
child with `Modifier.align` or fills it, and SwiftUI's flex layout reads the
value per child. comps had been leaning on it already — `comps.Link` hugs its
text with `AlignSelf(start)` and `comps.Discussion`'s thread line is an empty
box with `AlignSelf(stretch)` — and on both phones the link took taps across
the whole card and the line was not drawn at all. What the natives do with it:

- **start, center, end** place the child and size it fit-content across the
  line (its content's width, capped at the line), as CSS sizes an item that is
  not stretched. A child with no `AlignSelf` is sized as it always was.
- **stretch** fills the line. In a `Row` that needs the row's height first, so
  Compose measures its tallest child (as `AlignItems(stretch)` does) and skips
  that when a child is a `List` or a vertical `Scroll`, which cannot be
  measured that way; the child then keeps its own height.
- In a wrapping `Row` a stretched child sits at the top of its line, as
  `AlignItems(stretch)` does there. A `List`'s lazy rows do not read it.

`RowGap` and `ColumnGap` moved up into the first row once the natives learned
to read them, and `FlexWrap` with them: both are things a stack can express
(a Compose `Arrangement.spacedBy`, a SwiftUI stack `spacing`, a `FlowRow` /
wrapping `Layout`), unlike the out-of-flow placement the rest of the second
row asks for. They mean on every target what they mean in CSS — the axis
longhand wins over the isotropic `Gap`, and `row-gap` is the space *between
rows*, so it is a vertical stack's spacing and a wrapping row's line
spacing.

`BorderColor`/`BorderWidth` are drawn only when **both** are set — a width
with no color and a color with no width each draw nothing, on every target.
Two node-specific escapes from that rule are closed rather than documented as
quirks. A `core.Button` draws its own container on both natives, so it is
handed a style with the box-drawing fields stripped and each one fed back
through the platform control's own slot; the border used to be stripped and
not fed back, which is why `comps.Button`'s outlined emphasis had no rule
on device. And on the web a `<button>`, an `<input>`, a `<textarea>` and a `<select>` carry
the *user agent's* border, which no `BorderWidth(0)` could remove, because
emitting no declaration is exactly what leaves the browser in charge — so both
DOM renderers now write `border:none` for the node types a browser draws a
frame on. The set is keyed by node type because six of them share `<input>`
and only three want it: a `Checkbox`, a `Switch` and a `Slider` are drawn in
their entirety by the browser, and their border is the control rather than
chrome the Go style owns.

The text fields joined that set only once both bundled themes gave
`Components.Input` and `Components.TextArea` a border — resetting one nothing
replaces would have left every web field an unmarked rectangle, which is what
both phones already showed. The tone is `Colors.ControlBorder` and not the
palette's `Border` hairline: a divider between rows may be 1.26:1 and a rule
that identifies a control may not, since WCAG 1.4.11 puts a 3:1 floor under it.
`comps.DatePicker`'s trigger inherits the whole frame off the same
`Components.Input` base, so a picker between two text fields wears what they
wear.

`core.Select` joins on the same test, and the deciding fact is what the *other*
three targets do. Neither native builds it from a platform picker control —
SwiftUI's `.pickerStyle(.menu)` and Material's `ExposedDropdownMenuBox` each
draw a frame and an indicator that no Go style can remove — so each draws the
style's own box and hangs a menu off it. The frame is the theme's on three
targets out of four, and the web was again the one place a second one was being
drawn underneath. Only the frame is reset: a `<select>`'s drop-down indicator
is the thing that says the control is a picker, `border` does not touch it, and
it stays.

`Padding` and `Margin` carry a `Horizontal`/`Vertical` pair alongside the four
sides (`core.PaddingHorizontal(16)`). A side left at zero takes its axis's
shorthand; an explicit side wins. All four targets resolve it the same way,
including the one edge the rule cannot express — a zero value carries no "was
it set?" bit, so a hand-built `EdgeInsets{Horizontal: 16, Left: 0}` cannot ask
for a zero left inset.

#### One side at a time

`core.PaddingTop`, `PaddingBottom`, `PaddingLeft` and `PaddingRight` set one
inset and leave the other three alone. The alternative is a whole `EdgeInsets`
through `UseStyle`, which is not just longer: `UseStyle` replaces `Padding`
outright rather than merging edge by edge, so a screen that wants a left
indent has to restate the three sides it does not care about, in numbers
copied out of the theme — and those copies are what a later theme edit will
not reach.

```go
core.Row(core.PaddingLeft(16*depth), ...)   // the indent, and nothing else
```

These props are not subject to the shorthand's lossy edge. Each one dissolves
its axis's shorthand into the two sides it was standing in for and clears it
*before* writing its own side, so `PaddingHorizontal(16)` followed by
`PaddingLeft(0)` reaches every renderer as `{Left: 0, Right: 16}` and resolves
to a real zero. Nothing changed in any renderer to allow that — the settle is
a transformation on the `Style` value, and it is resolution-preserving by
construction, since the only sides it writes are ones that were taking the
shorthand anyway.

##### The wider brush goes first

Ordering is the ordinary last-one-wins, and the three widths — `Padding(all)`,
the two axis props, the four sides — are asymmetric in exactly one way:

- a **narrower** prop can override or clear a wider one that ran before it,
  because it settles the axis first and then owns its own side;
- a **wider** prop cannot preserve a narrower one that ran before it, because
  it writes every side it covers.

```go
core.PaddingHorizontal(16), core.PaddingLeft(0)   // 0 left, 16 right
core.PaddingLeft(0), core.PaddingHorizontal(16)   // 16 on both
```

Both are correct last-one-wins. Every combination is expressible, but only in
one order, so **state the wider brush first**.

There is deliberately no prop for "this side stays zero through a later axis
prop". It would be the one `StyleProp` in the framework whose effect outlives
the props written after it, and it would be invisible at the call site of
whatever it defeated. `TestTheWiderBrushGoesFirst` pins the lattice in both
directions on both families.

What makes the ordering rule reachable is a separate guarantee, and it is the
one the advice rests on: **a widget applies its own inset defaults before your
`Style`, never after**, so your props always have the last word. Every widget
says so on its `Style` field and
`TestACallerStylePropOutranksAWidgetsOwnInsets` is where it is checked —
clearing `GroupHeader`'s own horizontal padding, or one end of a
`Separator`'s `Inset`, from the outside.

`Margin` has the same six: `core.MarginTop`, `MarginBottom`, `MarginLeft`,
`MarginRight`, `MarginHorizontal` and `MarginVertical`. They are the padding
props with one identifier changed — the same `EdgeInsets`, the same two settle
helpers, the same resolution in all four renderers — so everything above
applies to them unchanged.

The reason to reach for them is stronger than it was for padding. A margin's
other three sides are usually zero, so a whole `EdgeInsets` through `UseStyle`
looks like it set one gap while silently clearing the rest:

```go
core.UseStyle(core.Style{Margin: core.EdgeInsets{Bottom: 8}})  // also clears any top, left, right
core.MarginBottom(8)                                            // one side, and only that side
```

A squashed row makes padding's version of that mistake obvious. Margin's shows
up as two elements touching, three screens away.

`Display` splits across two CSS properties on the web, matching what the
natives do with it: `DisplayNone` removes the node entirely (no pixels, no
space), while `DisplayHidden` keeps its space and drops its pixels — SwiftUI's
`.opacity(0)`, Compose's alpha 0, and CSS's `visibility: hidden`.

`Align` is the odd one, because it carries two roles. On a `Text` it is the
text alignment; on a container it is the cross-axis fallback consulted when
`AlignItems` is unset. `AlignStart`, `AlignCenter` and `AlignEnd` mean
something in both roles, `AlignJustify` only in the first, and `AlignStretch`
and `AlignBaseline` only in the second — so `core.TextAlignments()` names the
subset a text renderer is required to handle, and the other two are expected to
fall through wherever text is being drawn. Every renderer is held to that list;
`Align(AlignJustify)` used to justify text on Android alone, and
`Align(AlignStretch)` on a Column used to stretch on iOS alone. Both now agree
across all four targets. The cross-axis fallback is read only on a vertical
axis (a Column, not a Row), on both natives alike, because `Align` began life
as a text concept.

### Accessibility props

Accessibility semantics ride on `Style` so every builder supports them
without signature changes, and so changes to them patch like any visual
property:

```go
core.Button("✕", del,
    core.AccessibilityLabel("Delete "+t.Title))
core.Box(hairline, core.AccessibilityHidden())   // decorative — skip in screen readers
core.AccessibilityHint("Filters the task list")  // describes the result of activating
core.AccessibilityRole(core.RoleHeading)         // says what the node *is*
core.AccessibilityHeadingLevel(2)                // and how deep it sits
core.AccessibilityNestingLevel(2)                // the same question for a nested list item
core.AccessibilitySelected(core.SelectedOn)      // and whether this control is *on*
core.AccessibilityExpanded(core.ExpandedOpen)    // ...and whether this disclosure is *open*
core.AccessibilityHasPopup(core.PopupDialog)     // ...or that it opens a dialog instead
core.AccessibilityCurrent(core.CurrentPage)      // the current item of its set
core.AccessibilityID("app-panel")                // names this element so another can point at it
core.AccessibilityControls("app-panel")          // ...and the pointing
```

Renderers map them to `contentDescription` (Android),
`accessibilityLabel` / `accessibilityHint` / `accessibilityHidden` (iOS), and
`aria-label` / `aria-description` / `aria-hidden` (WASM DOM and `htmlout`).

`AccessibilityHidden` wins alone on every target: it prunes the node and its
subtree from the accessibility tree, which makes a label on the same node
contradictory rather than additive, so the label is dropped.

#### `AccessibilityRole`

A label says what a node is *called* and a hint says what activating it
*does*; the role says what it **is**. Without one, every container is a `div`
on the web and a plain view on both natives, so a carefully labelled screen
still reads as a flat run of text — a tappable `Box` is not announced as a
control, a section title is not a heading, and a grid of cells is not a table.

`core.Role`'s values are ARIA's own spellings, which is what lets both web
targets emit them verbatim as `role=`:

| | |
|---|---|
| tabular | `RoleTable` `RoleRowGroup` `RoleRow` `RoleColumnHeader` `RoleCell` |
| collections | `RoleList` `RoleListItem` |
| selectable collections | `RoleListBox` `RoleOption` |
| tabs | `RoleTab` `RoleTabList` |
| landmarks | `RoleBanner` `RoleNavigation` `RoleSearch` `RoleToolbar` |
| live regions | `RoleStatus` `RoleAlert` `RoleLog` |
| content | `RoleHeading` `RoleButton` `RoleLink` `RoleImg` |
| naming | `RoleGroup` |

The two natives map what their vocabularies can express — `heading` and
`columnheader` become a header trait / `heading()`, `button` becomes
`.isButton` / `Role.Button`, `link` becomes `.isLink` (the one place SwiftUI's
vocabulary is the richer of the two), `search` becomes `.isSearchField`, `img`
becomes `.isImage` / `Role.Image`, and `status` / `alert` / `log` become Compose
live regions — and name the rest as explicit no-ops, so a role that does
nothing there is a decision on record rather than an oversight. See
`core/role.go` for the full table and `mobile/verify/role_test.go` for the
check that holds both natives to it.

The tab pair is the one row where the two natives disagree about *which half*
they can say: Compose has `Role.Tab` for the control and nothing for the strip,
SwiftUI has `.isTabBar` for the strip and nothing for the control. Neither
vocabulary could have supplied the pair, which is a small argument for the set
being ARIA's. Both are for a **hand-built** strip; `core.TabView` writes these
two, the `tabpanel` half and the `aria-controls`/`aria-labelledby` wiring
between them from the node type. There is deliberately no `RoleTabPanel` — a
panel is one end of a relationship, the node type already owns both ends, and
the WASM runtime relies on `tabpanel` not being a `core.Role` to tell its own
wiring apart from an author's. A hand-built strip states the relationship with
`AccessibilityID` / `AccessibilityControls` instead; see below.

`RoleStatus` and `RoleLog` are both polite live regions and differ in the shape
of the content, not in how loudly they interrupt: a status is one advisory that
is *replaced* ("Saved", "3 new items"), a log is a record that is *appended to*
and whose order is meaningful (a chat transcript, a console). A transcript
marked `status` announces correctly and reads back as one region that has just
changed entirely.

`RoleButton` and `RoleLink` are a real distinction, not a synonym: a button
does something *here*, a link goes somewhere else, and nothing in the tree
carries the difference on its own — `core.OpenURL` is a callback like any
other, so a row that dials a number and a row that files a form are the same
tappable `Box` until one of them says which it is.

Roles are never inferred: a `Box` with an `OnTap` is a button only if it says
so, because a widget that wraps a tappable row in a tappable card would
otherwise announce two nested buttons. `AccessibilityHidden` wins over a role
for the same reason it wins over a label.

##### `RoleGroup`, and the one role you get without asking

`RoleGroup` is the exception to "never inferred", and it exists because a name
on a plain container did not work on the web at all.

Every layout node exports as a `<div>` or a `<span>`, whose implicit ARIA role
is `generic`, and ARIA **prohibits an accessible name on `generic`** — browsers
enforce it by pruning the name out of the accessibility tree. So this:

```go
core.Box(core.AccessibilityLabel("Unread messages"), …)
```

was read out perfectly by VoiceOver and TalkBack (both honour a label on any
node) and announced by nothing on either web target. Two targets fine, two
silent, which is what let it ship: the two that worked are the two you are most
likely to be testing on. It hit every `ListRow` with an `AccessibilityLabel`,
every `Accordion` header, every named `StatTile` and `Skeleton`.

Both web targets now **supply** `role="group"` to a node that has a name, no
role of its own, and a generic tag. Nothing changes at your call sites; the
name simply starts being announced. An author who says anything more specific
wins — the fallback only ever fills an empty slot.

`group` is the smallest role that makes a name legal, and that is why it is the
one chosen: it is nameable, it is *not* a landmark (so a named row does not
join the list of regions a reader jumps between), it requires no particular
children, and it does not make the children it has presentational. It says
these things belong together and this is what they are called, and nothing
else — which is what lets it be given to a container nothing has looked inside.
`region` would add six entries to a screen's table of contents; `button` would
claim a control and would silence a heading inside it; `img` claims the node is
a picture whose parts should be hidden, which is true of `comps.Compass`
and false of a list row.

You can also set it yourself, which is worth doing where the grouping is the
point rather than the name being rescued.

Neither native does anything with it, and for the opposite of the usual reason:
they do not *need* it. A `contentDescription` and an `accessibilityLabel` are
honoured on any node, so the role that unlocks the name on the web buys them
nothing.

The **listbox pair** is the collection pair's selectable cousin, and the
difference is not a shade of meaning: `aria-selected` is scoped to `gridcell`,
`option`, `row`, `tab` and `columnheader` and *not* to `listitem`, so a list
item that says it is chosen says it into a void on both web targets. A list is
content; a listbox is a control, and only the control side has the state. That
is why `comps.ListRow` spelled `", selected"` into its own accessible name
for three versions of the widget — `RoleButton` would have made it a foreign
child of the enclosing list, and `RoleListItem` cannot carry the state at all.
`ListRow.Selectable` is the door this pair opened.

A listbox in ARIA's full pattern also takes keyboard focus and moves an active
option with the arrow keys. `core.Role` is a vocabulary and nothing in `core`
stamps a `tabindex` or reads an arrow key, so that half is the author's on the
web; on both phones it costs nothing, because VoiceOver and TalkBack navigate a
collection by swipe. Neither native names a listbox or an option at all — both
spell a chosen item as the *state* instead, and honour it on any node.

An `option` takes `aria-selected` and no `aria-level`; a `listitem` takes
`aria-level` and no `aria-selected`. A row is therefore one or the other, never
both. ARIA's role for an item that is both is `treeitem` inside a `tree`, which
`core.Role` deliberately does not carry: a tree is a third pattern with its own
expansion state and keyboard contract, and nothing here has one.

**A structural role owns what is inside it.** The tabular five and the two
collection pairs are not labels on a container — they are claims about what it
holds. `role="list"` says its children are listitems; `role="listbox"` says its
children are options; `role="table"` says its children are rows, or rowgroups
holding rows. A reader acts on that claim: it
announces a count, it offers item-by-item navigation, it reads structure rather
than text.

Two things break the claim, and both are worse than no role:

- **A gap in the chain** — an unroled element between the container and its
  items. `role="table"` around a plain `div` around the rows reports a table
  with *no rows*. That is what `RoleRowGroup` exists to close.
- **A foreign child** — a footer, a section heading, a spinner sharing the
  container with the items. ARIA specifies the children a role requires and not
  what to do with any others, so the odd child's fate is an implementation's
  choice rather than a promise.

So **a container that mixes items with chrome cannot take a structural role**.
Move the chrome outside the container, or leave the container roleless — its
contents are then announced as the text they are, which is what they were
before roles existed. A paged list whose "Load more" footer sits inside the
`core.List` is the common shape: it is not a list, whatever it looks like.

`RoleTabList` makes the same claim — a strip that also holds a count or an add
button is not a tablist. `RoleTab` does not: it describes one control, the way
`RoleButton` does, and only the strip around it claims what it contains.

The landmarks, live regions and content roles carry no such promise. A banner
or a navigation region owns whatever it likes, and `RoleHeading` / `RoleButton`
/ `RoleLink` / `RoleImg` describe the node itself.

#### The two pairs that come with a keyboard

`RoleListBox`/`RoleOption` and `RoleTabList`/`RoleTab` are the two that name
real ARIA *controls*, and a control's pattern includes behaviour: the widget is
one stop in the page's tab order and the arrow keys move between its members.
The WASM runtime supplies that from what these roles already say — plus
`AccessibilitySelected` for where a keyboard enters, and the container's own
layout axis for which arrow pair moves — so a hand-built listbox or tab strip
becomes keyboard-operable by declaring what it is, with no extra prop and no
handler of the author's. A `RoleListBox` also answers a printable key by
jumping to the next option whose name starts with it, which is what makes a
long one usable at all; `RoleTabList` does not, which is ARIA's division rather
than a shortcut — a strip's members are all on screen. Both phones never needed
any of it (VoiceOver and TalkBack navigate a collection by swipe) and a static
`htmlout` export deliberately writes no tab stops. See
[WASM — Composite widgets are operable](../platforms/wasm.md#composite-widgets-are-operable).

The role has to be on the *container*, which is the same rule the structural
claim above states: an `option` in an unroled Box is an option with nothing to
be an option of, and gets no keyboard.

The axis is announced as well as obeyed. Both web targets write
`aria-orientation` on a `RoleListBox`, a `RoleTabList` or a `RoleToolbar`, from
that container's own layout direction, and the runtime's arrow keys read the
attribute back — so which way a widget runs is one statement rather than a
behaviour and an announcement free to disagree. They did disagree: ARIA's
default for a `tablist` is horizontal, so a strip laid out as a `Column` took
Up/Down while telling a reader in browse mode the opposite, and a `listbox` had
the same gap in mirror.

#### `RoleTabPanel`, and what a hand-built strip needs

`RoleTab` and `RoleTabList` say what a control and a strip are; `RoleTabPanel`
says what the region a tab shows is, and it is the one role in the vocabulary
that says almost nothing without a reference beside it. A panel announces as
"tab panel, Sermons" because a tab is pointing at it, so it arrives with
`AccessibilityID` and `AccessibilityControls` rather than alone:

```go
// the strip
core.Row(core.AccessibilityRole(core.RoleTabList),
    Chip{Label: "Home", Style: []core.StyleProp{
        core.AccessibilityRole(core.RoleTab),
        core.AccessibilitySelected(core.SelectedWhen(tab == "home")),
        core.AccessibilityControls("app-panel"),
    }},
)
// the region it switches
core.Box(core.AccessibilityRole(core.RoleTabPanel),
    core.AccessibilityID("app-panel"), core.AccessibilityLabel("Home"), …)
```

`core.TabView` writes all of this from the node type and needs no author to.
The constant exists for the strips people build by hand, which is a shape that
turns up whenever the bundled bar is the wrong look.

#### `AccessibilityValue`

`core.ValueRange` says where a valued control sits inside its range, and it is
read alongside exactly one role — `RoleProgressBar`, the only one of ARIA's six
range roles this vocabulary carries.

```go
core.Row(core.AccessibilityRole(core.RoleProgressBar),
    core.AccessibilityLabel("Upload"),
    core.AccessibilityValue(core.ValueOf(45, 0, 100)))
```

The three numbers are one field rather than three, because they are one fact in
three parts: `45` is 45% out of ARIA's implicit `0..100` and step 45 out of
`1..50`, so two `Style`s each merging half a range would state something neither
of them said. They are *strings* for a reason worth knowing before reaching for
a float: `Style` merges on "non-zero wins", and a bar at the start of an upload
is a stated `0` that a float field could not tell from an unstated one.
`core.ValueOf` is the constructor that keeps a caller from having to think about
either.

Leaving the range unset beside the role is not an omission — it is ARIA's own
spelling of an *indeterminate* bar, one that is running with no idea how far.

`ValueRange.Text` (`core.ValueOf(3, 1, 5).WithText("step 3 of 5")`) is the half
that is not web-only: it reaches Compose's `stateDescription` and SwiftUI's
`accessibilityValue`, neither of which asks what the node is. Leave it empty
where the number speaks for itself, because ARIA and Compose both announce it
*instead of* the number — and the number is localized by the platform where the
words would not be.

#### `AccessibilityHeadingLevel`

`RoleHeading` says a node *is* a heading; the level says where it sits — 1 for
the screen's own name, 2 for a section inside it, down to 6.

```go
core.Text("March",
    core.AccessibilityRole(core.RoleHeading),
    core.AccessibilityHeadingLevel(2))
```

Without a level, a screen with a bar title above a run of section bands
announces a flat list of peers, and a reader navigating by heading cannot tell
the screen's name from a band inside it.

##### The package's heading outline

`comps` fills the range in rather than leaving it to call sites, so the
ordinary screen needs none:

| widget | tier | fixed? |
|---|---|---|
| `AppBar.Title` | 1 | **yes** — an AppBar is the screen's own bar, so there is nothing above it to be a section of |
| `GroupHeader` (via `GroupedList` / `DataTable`) | 2 | no — `HeadingLevel` |
| `Card.Title` | 2 | no — `HeadingLevel` |
| `Accordion.Title` | 3 | no — `HeadingLevel` |

A widget can state its own tier only where its position is fixed, and only the
bar's is. The other three are *usually* where the table says and can
legitimately be anywhere: a grouped list inside a card is a tier deeper than
the card, a screen made entirely of accordions has them at the top, and a
bandless feed on a screen with no bar starts at 1. So those three take a
`HeadingLevel` field whose zero value is the tier above, and levels 4 to 6 are
a caller's to reach.

Two shared rules. The field applies to the **default** content only — a
`Card.Header` or an `Accordion.Header` replaces the line and is yours to
describe — and the role rides the **words**, never the row around them, so a
band's heading is named "March" rather than "March, 12" and an accordion's is
"Advanced options" rather than "▸ Advanced options".

A **negative** level asks for a heading with no tier at all. It needs no case
in the resolution: an out-of-range level is dropped rather than clamped (see
below), so it survives to the exporters and is written by none of them, which
is exactly what every heading in the package announced before it had a tier.

| target | what it becomes |
|---|---|
| HTML / WASM | `aria-level` |
| iOS | `.accessibilityHeading(.h1 … .h6)` |
| Android | nothing — Compose's `heading()` takes no argument and the semantics package has no level property |

Two rules, and neither is defensive coding:

- **It is read only alongside `RoleHeading`.** That is ARIA's own scoping —
  `aria-level` is defined for `heading`, `listitem` and `row`, and notably not
  for `columnheader`, which is why a `DataTable`'s column headers take the role
  and no tier.
- **Out-of-range values are dropped, not clamped.** `0` is the zero value and
  means "a heading, tier unstated" — what every heading was before the field
  existed. A `7` has no spelling on any target that can express a level, and
  rewriting it to a `6` would assert a structure the caller never described.

It is a separate `int` rather than a `RoleHeading2` … `RoleHeading6` set for a
decisive reason: `core.Role`'s values are ARIA's spellings, and there is no
`role="heading2"`, so lettered constants would cost both web targets the
mapping table the vocabulary was chosen to avoid — plus twelve native arms that
would all land on the heading primitive the plain `heading` arm already
reaches.

#### `AccessibilityNestingLevel`

`aria-level` serves three roles, not one. The other two are `listitem` and
`row`, where it means depth inside a nested collection rather than a tier in an
outline, and that is this field:

```go
core.Box(
    core.AccessibilityRole(core.RoleListItem),
    core.AccessibilityNestingLevel(2),
    core.Text("Compline"))
```

Without it, a correctly roled nested list still announces flat — "list, twelve
items" for something the eye reads as three groups of four.

| target | what it becomes |
|---|---|
| HTML / WASM | `aria-level` |
| iOS | nothing — SwiftUI has no nesting-depth property |
| Android | nothing — Compose's `collectionItemInfo` states an item's index within *one* collection, not its depth within nested ones |

**Why a second field and not a wider first one.** Both become the same
attribute, so one `AccessibilityLevel` reading all three roles was the obvious
alternative. It cannot carry the fact that the two are validated differently:
a heading stops at 6 because that is as far as `h1`–`h6` and SwiftUI's
`.h1`–`.h6` go, while ARIA asks a nesting depth only to be an integer of 1 or
more. One field needs one rule, and either rule is wrong for the other half —
capping a depth at 6 flattens a legitimate tree, and lifting the heading cap
exports a tier nothing can honor.

The two can never contend for the attribute, because the exporters dispatch on
the role and a node has exactly one. Set both fields and the role decides which
is read; the other is simply not looked at.

**The widget that spends it** is `comps.ListRow`, through its
`NestingLevel` field, which makes the row a `listitem` at that depth. It is the
one thing a flattened outline cannot say any other way: a list is a flat run of
siblings — which is also what makes it virtualizable — so an indent is pixels a
screen reader never sees, and the nesting has to travel as data.

```go
core.List(
    core.AccessibilityRole(core.RoleList),          // the caller's half
    comps.ListRow{Title: "Gospels", NestingLevel: 2},
    comps.ListRow{Title: "Matthew", NestingLevel: 3, Style: indent},
)
```

The field is **opt-in**, and the two halves are set in different places on
purpose. A `listitem` is owned by a `list` (see "a structural role owns what is
inside it" under [`AccessibilityRole`](#accessibilityrole)), and a row cannot see
its own container — so the caller roles the list and the widget states the
depth, and a row asked for no depth stays the unroled box it has always been.
An orphan `listitem` names a structure that is not there, which is the failure
the ownership rule exists to prevent.

One cost, stated because it is real: a row inside a `role="list"` must not also
be a `role="button"`, so a tappable row in an outline announces as an item at a
depth rather than as a control. That is the same foreign-child rule that kept
[`AccessibilitySelected`](#accessibilityselected) off `ListRow` until
`RoleOption` existed, read from the other side.

The two are still exclusive, and now for a sharper reason than availability: a
depth's role is `listitem`, one of aria-level's three, and a selection's is
`option`, which takes `aria-selected` and no level. A row is a depth *or* a
choice — `ListRow.Selectable` is where that precedence is written down.

#### `AccessibilitySelected`

Whether a control is **on** — the applied filter chip, the tab that is showing,
the chosen day in a calendar. A role says what a control is and a label says
what it is called; neither can say that this one of five is the live one.

```go
core.Box(
    core.AccessibilityRole(core.RoleTab),
    core.AccessibilitySelected(core.SelectedWhen(i == current)),
    core.Text(label),
)
```

`core.SelectedState` has three values, not two, and the third is the point:

| | |
|---|---|
| `SelectedUnset` | the zero value. A `Box`, a heading, a run of text — no claim, no attribute, which is what every node was before the field existed |
| `SelectedOn` | the chip that is applied, the tab that is showing |
| `SelectedOff` | a control that *could* be on and is not |

A bool has one spelling for the last two, and losing the distinction is not
cosmetic: a tablist where only the live tab carries a state announces the other
four as plain tabs, so the strip reads as one tab and four pieces of furniture.
Set the state on **every** control in a group — `core.SelectedWhen(bool)` is
the conversion, and it exists because the tempting hand-rolled version sets
`SelectedOn` and leaves the rest silent.

**One field, two attributes** — the mirror of the level pair above, resolved by
the same switch on the role:

| role | attribute |
|---|---|
| `option`, `tab`, `row`, `columnheader` | `aria-selected` |
| `button` (or a `core.Button` node) | `aria-pressed` |
| anything else | nothing at all |

ARIA has two words because it draws a real distinction. Selection is *one of
these* — a tab among tabs, and choosing one unchooses the rest. Pressed is
*this one, on or off* — a toggle answering only for itself. A filter chip is
pressed; a tab is selected.

`option` is the arm a row reaches for. It is the only role in the vocabulary
that lets a *collection item* carry a selection — `listitem`, which describes
the same visual row, is not scoped for either attribute — and it is why
`comps.ListRow.Selectable` exists and why the widget appended `",
selected"` to its own name before it did.

That is why `comps.SegmentedControl` becomes a tab strip with two props
and no new field: give the row `RoleTabList` and the segment template
`RoleTab`, and the state each `Chip` already sets goes out as `aria-selected`
instead. Neither widget knows which arrangement it is in.

| target | what it becomes |
|---|---|
| Android | `selected = true` / `false` in the semantics lambda |
| iOS | the `.isSelected` trait when on; SwiftUI has no word for *off*, so an unselected control looks like an unstated one there |
| HTML / WASM | `aria-selected` or `aria-pressed`, per the table above |

**Pair it with a role.** ARIA does not define either attribute for a generic
element, so a state on an unroled `Box` is dropped by screen readers exactly as
an accessible name on one is. Neither native scopes it, so such a state reaches
both of them and neither web target; the web is the strict one because ARIA is.
A `core.Button` is the one exception and needs no role, because the node type
already is one.

The *name* half of that failure is now rescued for you (`RoleGroup` above) and
the state half is not, which is deliberate rather than half-finished. `group`
fits any container, so supplying it invents nothing; there is no role that
carries a selection and fits any container — the four that do are `option`,
`tab`, `row` and `columnheader`, and choosing among them would be the exporter
deciding what your node is. A name is a fact you already stated; a role is not.

#### `AccessibilityExpanded`

Whether a disclosure is **open** — the accordion section showing its body, the
twisty that has been turned. It is the third state field, and it exists
because a control can be on *and* open at the same time.

```go
core.Button(title, toggle,
    core.AccessibilityExpanded(core.ExpandedWhen(open.Get())),
)
```

`core.ExpandedState` has the same three-valued shape as `SelectedState`, and
for the same reason arriving from the other end — there "off" and "not
selectable" were two facts a bool spells the same; here it is "closed" and
"not a disclosure":

| | |
|---|---|
| `ExpandedUnset` | the zero value. Not a disclosure, no attribute — what every node was before the field existed |
| `ExpandedOpen` | the section that is showing |
| `ExpandedClosed` | a disclosure that could be open and is not |

The third is again the one that would be lost, and losing it is worse here than
for a selection: a collapsed section that says nothing is announced as an
ordinary button, so a reader is told they can press it and *not* that there is
anything behind it. "Collapsed" is the whole of what invites the press. Use
`core.ExpandedWhen(bool)`.

**It is a separate type from `SelectedState`, deliberately.** The two carry
identical values, and reusing the type would compile and render. It is turned
down on two grounds, and the second is the one you will hit:

- They are *independent facts about one node*. A menu button can be both the
  current tab and showing its submenu. Two fields typed the same are two fields
  you can transpose, and `AccessibilitySelected(ExpandedOpen)` would type-check.
- They are *scoped to different roles*. ARIA's lists overlap and do not match:

  | role | selection | disclosure |
  |---|---|---|
  | `button` | `aria-pressed` | ✅ |
  | `tab`, `row`, `columnheader` | `aria-selected` | ✅ |
  | `option` | `aria-selected` | ❌ |
  | `link`, `listbox` | ❌ | ✅ |
  | `combobox` | ❌ | ✅ (required) |

  An `option` is a leaf choice — the thing that expands is the `listbox` around
  it. A shared guard would be wrong at four roles, and wrong silently.

A `core.Button` needs no role, on the same rule that gives a `Modal` its dialog
role. That is load-bearing rather than convenient: ARIA's disclosure pattern
*is* a button, so the node type that most wants this attribute is exactly the
one that carries no `core.Role`.

**There is no `RoleGroup`-shaped rescue here**, and the asymmetry with the name
is the same one the selection has. `group` is not among the roles above, so
there is no value the exporter could supply that both fits any container and
carries a disclosure. A widget that wants this attribute has to *be* a control
— which is what `comps.Accordion`'s header row became when it adopted it,
along with ARIA's own accordion nesting:

```
Box  role=heading  aria-level=3  aria-label="What is a hook"
  Row  role=button  aria-expanded="false"  aria-label="What is a hook"
    "▸"  "What is a hook"        presentational, inside the button
```

**The near miss: a control that opens a *dialog* is not expanded.**
`aria-expanded` says the content is here, in the page, and can be shown or
hidden. A trigger that opens a modal is a different relationship — ARIA spells
that `aria-haspopup`, which this vocabulary does not carry — so
`comps.DatePicker`'s trigger, which looks exactly like a disclosure and
even flips a glyph, deliberately states nothing.

| target | what it becomes |
|---|---|
| Android | the `expand()` / `collapse()` semantics action the state calls for, wired to the node's own click callback. TalkBack offers "double-tap to expand" on a closed one. A node with a state and no `OnClick` gets neither — an action nothing can perform is worse than none |
| iOS | nothing. `AccessibilityTraits` has no expanded member, and SwiftUI's own `DisclosureGroup` announces through a *localized accessibility value* this framework has no channel for. Emitting an English "expanded" from the renderer is the move `comps.Chip`'s `", selected"` name suffix was deleted for |
| HTML / WASM | `aria-expanded`, per the role table above |

That split runs the opposite way to the usual one, where the two phones agree
and the web is the strict target. Here the web and Android both say something
and iOS says nothing.

#### `AccessibilityHasPopup`

What a control **opens**, for the trigger that is not a disclosure. An
accordion header's content is in the page and `AccessibilityExpanded` says
whether it shows; a button that presents a `core.Modal` moves the reader into a
new surface, and ARIA's word for that is `aria-haspopup`.

```go
comps.Button{Label: "⋯", AccessibilityLabel: "Note actions",
    Style: []core.StyleProp{core.AccessibilityHasPopup(core.PopupDialog)}}
```

`core.PopupKind` carries one value, `PopupDialog`, where ARIA has seven. The
others are left out on purpose: `menu` (and its synonym `true`) would announce a
menu keyboard nothing supplies, `listbox` is a combobox's implicit popup and needs
no attribute, and `tree` and `grid` are patterns core refuses. `comps.Menu` and
`comps.DatePicker` set it for you — both open a Modal.

ARIA 1.2 retired the attribute as a global, so it is written only on `button`,
`link`, `tab`, `columnheader` and `combobox` (and on a `core.Button` with no role).
Neither native reads it: both present a Modal as a platform dialog that announces
itself when it opens.

#### `AccessibilityCurrent`

Whether an item is the **current** one of its set: the page a bottom bar is
showing, the step a wizard is on, the value a picker holds.

```go
core.Column(core.AccessibilityRole(core.RoleButton),
    core.AccessibilityCurrent(core.CurrentPage), …)
```

It is not a selection. `AccessibilitySelected` means one of a set of choices,
and ARIA ties it to particular roles: `aria-pressed` on a button would announce
a toggle a second tap does not undo. `aria-current` is a global, so both web
targets write it on any role and need no guard.

`core.CurrentKind` carries `CurrentPage`, `CurrentStep`, `CurrentTrue` and
`CurrentDate`. ARIA's `location` and `time` are left out until a widget uses
them.

Neither native has a current property. Both fold the state into their selected
state (`selected = true` on Compose, `.isSelected` on SwiftUI), which is how
their own navigation bars announce the current destination. A stated
`AccessibilitySelected` wins over the fold.

`CurrentDate` is the exception. `comps.Calendar` states it on today's cell, and
a calendar already has a selected day that is usually not today, so folding it
would announce the wrong day as chosen. Neither native folds it; both append
", today" to the node's name instead, with the word in the user's language
(Foundation's and ICU's relative-date formatters supply it, so a French phone
hears "aujourd’hui"). The web targets write `aria-current="date"` and leave the
name alone, so a screen reader says "current date" in its own language.

`comps.BottomBar`, `comps.Drawer`, `comps.StepIndicator`,
`comps.ActionSheet`'s `Checked` action and `comps.Calendar` set it for you, and
no longer add ", selected", ", current" or ", today" to the spoken name.
`StepIndicator`'s ", done" stays: no ARIA state means "completed". Its names
are translatable instead, through `StepLabel` and `PositionLabel`.

#### `AccessibilityID` and `AccessibilityControls`

The vocabulary's only two **references**. Everything else on `Style` is a
value — a name, a hint, a role, a level — and these two say that *this element*
points at *that element*.

```go
// the strip
core.Row(core.AccessibilityRole(core.RoleTabList),
    comps.Chip{Label: "Home", Style: []core.StyleProp{
        core.AccessibilityRole(core.RoleTab),
        core.AccessibilitySelected(core.SelectedWhen(tab == "home")),
        core.AccessibilityID("home-tab"),
        core.AccessibilityControls("app-panel"),
    }},
    …
)

// the region it switches
core.Box(
    core.AccessibilityID("app-panel"),
    core.AccessibilityLabel("Home"),
    page,
)
```

`AccessibilityID` becomes the `id` attribute; `AccessibilityControls` becomes
`aria-controls`. Both are written verbatim, both directions, on the two web
targets.

##### Why only these two, when half of ARIA is IDREF-shaped

`aria-labelledby`, `aria-describedby`, `aria-owns` and
`aria-activedescendant` are all references too, and adding them all would ask
every app to mint and track document-global ids for things there is a shorter
way to say. The line:

> A reference prop earns its place only when what it points at cannot be said
> as a value.

`aria-labelledby` points at *text*, and `AccessibilityLabel` already carries
text. `aria-describedby` points at text, and `AccessibilityHint` already
carries text (as `aria-description`, the same idea in value form). Neither
reference buys you anything but a saved copy of a string you are holding.
`aria-controls` points at *another element*, and no string stands in for one.

##### What asked for it

A tab strip built by hand. `core.TabView` mints its own ids and writes the
whole tab/panel wiring from the node type, so the wired case needed nothing —
but a strip assembled out of chips or buttons, which is what you build when you
want a different-looking bar, could say `role="tab"` and `role="tablist"` and
then had no way at all to say which region each tab shows. A reader announces
three tabs governing nothing. `examples/social`'s bottom bar is the worked
example.

##### Two rules worth knowing

**Uniqueness is yours**, exactly as in hand-written HTML: the framework does
not rewrite your string, so two elements given the same `AccessibilityID` are
two elements with the same id. The `grmob-` prefix is reserved for
`core.TabView`'s own minted ids.

**A `TabView` page carrying an `AccessibilityID` is left unwired.** You have
claimed the slot the wiring needs for its own `id`, and something else on the
page is pointing at your string, so the wiring stands down rather than taking
it — the same rule an authored role follows there.

Neither native reads either key. There is no such relationship in SwiftUI's or
Compose's semantics vocabulary, and neither reader needs one: both navigate a
strip by swiping to the next element rather than by following a reference. The
near miss is `accessibilityIdentifier` / `testTag`, and both are *test*
selectors rather than accessibility properties — mapping onto them would make
every hand-built tab a test handle and still announce nothing.

#### Roles a node type carries for itself

Some semantics are not the author's to state. `core.Button` is a `<button>` and
a real control on both natives, so nobody has to say `button` — `RoleButton`
exists for the *other* case, a `Box` or `Row` with an `OnTap`.

`core.Modal` is the same shape, and has no vocabulary entry at all. Both
natives present it through a platform dialog (a SwiftUI sheet, a Compose
`Dialog`) that announces itself; the two DOM renderers drew a plain `div`, so
the overlay was the one target where a dialog was not a dialog. Both now write
`role="dialog"` and `aria-modal="true"` from the node type, beside the
fixed-overlay rules. A closed modal needs no special case — it is
`display:none`, which takes it out of the accessibility tree entirely.

`core.Switch` is the second node type that does this, and for a reason one step
removed: HTML has no switch element at all. The control is an
`<input type="checkbox">` carrying HTML's own `switch` attribute — Safari draws
a track and a thumb from it, other engines still draw the box — so
`role="switch"` is what makes every browser *announce* the thing the app wrote.
Both natives need nothing: a Material `Switch` and a SwiftUI `Toggle` announce
themselves. `htmlout.ownRoles` is the table of both types, and the role a
self-roling node supplies is only ever a default — an author's
`AccessibilityRole` wins, as it does on a Modal.

There is deliberately no `RoleDialog`, and no `RoleSwitch` either. Adding one
would hand the author work that three of the four targets already do unasked,
and would cost two native arms that could only be empty — which in this
vocabulary means "this platform cannot say it", the opposite of the truth here. An author who sets
`AccessibilityRole` on a hand-built Modal node still wins — `dialog` is the
default the node type supplies, not a rule it imposes. The visual chassis
follows the same principle: a Modal's fixed positioning, centring and z-index
are written *under* whatever a hand-built node's `Style` says, on both web
targets and by the same table.

### `AccentColor`

`core.Switch`, `core.Slider` and `core.Checkbox` are drawn by the platform, and
every renderer reads only their margin and size, so no other `Style` field
reaches them. `AccentColor` is the one colour each platform lets an app give
such a control. The three builders default it to the theme's
`Colors.Primary`; `core.AccentColor` overrides it per control:

```go
core.Switch(on, set)                               // the theme's Primary
core.Switch(on, set, core.AccentColor("#34C759"))  // a green one
```

| target | what it becomes |
|---|---|
| web, htmlout | CSS `accent-color` |
| SwiftUI | `.tint`: the Toggle's on track, the Slider's filled track |
| Compose | the checked or active slots of `SwitchDefaults`, `SliderDefaults`, `CheckboxDefaults` |

The thumb, the tick and the off state keep each platform's own colours.
Before the field existed, these controls were Material purple on Android,
system green on iOS and the browser's blue on the web, whatever the theme
said.

### `Disabled`

`core.Disabled(bool)` rides `Style` for the same reason — one prop, every
builder — and every renderer hands it to the platform's own disabled state
rather than emulating one:

```go
core.Button("Send", submit, core.Disabled(draft == ""))
core.Input(v, "Email", onChange, core.Disabled(sending.Get()))
```

| target | what it becomes |
|---|---|
| Android | `enabled = false` on the material3 control; the gesture modifier is dropped from a tappable box |
| iOS | `.disabled(true)` |
| HTML / WASM | the `disabled` attribute on form controls; `aria-disabled` + `pointer-events: none` elsewhere |

Two consequences worth knowing:

- **It announces itself.** VoiceOver says "dimmed", TalkBack reads the
  disabled property, a browser reports the attribute. Do *not* also append
  `", disabled"` to an accessibility label — that announces the state twice.
- **It propagates.** Disabling a container disables its subtree, on all three
  targets. That is what makes "freeze this section while the form submits" a
  single declaration.

What it does **not** do is change any colors. How a disabled control looks is
a palette decision — `comps.Button` spends the theme's `Surface` and
`TextSecondary` on it — while `Disabled` says only what the control *is*.

Note the signature: `Disabled(false)` is meaningful, unlike the no-argument
`AccessibilityHidden()`. `UseStyle` treats a zero value as "not set", so
passing `false` through the prop is the only way to force a node that already
carries the flag back to enabled.

## Reusable styles

Define base styles as values and apply them with `UseStyle`:

```go
var headerStyle = core.Style{FontSize: 22, FontWeight: core.Bold}

core.Text("Dashboard", core.UseStyle(headerStyle))
```

`Style.With(other)` composes two styles (shallow merge of `other`'s set
fields onto a copy):

```go
core.UseStyle(primaryButton.With(core.Style{BorderRadius: 8}))
```

!!! note "UseStyle merges non-zero fields"
    `UseStyle` copies every field of `Style` that is set (non-zero) and
    leaves the rest of the target alone — that is what lets a role style
    layer onto theme defaults without blanking them out. `HoverStyle`,
    `FocusStyle` and `PseudoStates` merge recursively, field by field and
    key by key, so a value describing only `":hover"` will not delete a
    `":focus"` already present.

    The one consequence is that a zero value is indistinguishable from
    "not set", so you cannot *clear* a field through `UseStyle`. Use a
    direct prop for that — `core.Padding(0)` and
    `core.FontSize(0)` assign unconditionally.

    (Before 2026-08-31 this merged only fourteen fields; `Width`,
    `Height`, `Top`, the flex group and the accessibility fields were
    silently dropped. If you worked around that with dedicated props,
    nothing breaks — the props still win, since they run in argument
    order.)

## Themes

A `Theme` centralizes the design system:

```go
type Theme struct {
    Colors     ColorPalette      // Primary, Secondary, Background, Surface,
                                 // TextPrimary, TextSecondary, Error,
                                 // Border, ControlBorder, Success, Warning,
                                 // and the four ink tones
    Typography Typography        // Title, Subtitle, Body, Caption (each a Style)
    Spacing    SpacingScale      // XS SM MD LG XL
    Components ComponentDefaults // base Style per widget: Button, Card, Input, ...
}
```

Widgets resolve their base look from the theme, then apply your props on
top. The priority order, lowest to highest:

```mermaid
flowchart LR
    A["Theme component base<br/>(Components.Button, ...)"] --> B["Inline style props<br/>(in argument order)"]
    B --> C["Final Style struct<br/>on the Node"]
```

### Color roles

Name the *role*, never the literal, and one theme swap restyles the tree:

| role | meaning |
|---|---|
| `Primary`, `Secondary` | brand slots — a theme may tint these anything |
| `Background`, `Surface` | page ground and the raised/muted **fill** on top of it |
| `TextPrimary`, `TextSecondary` | ink and de-emphasized ink |
| `Error`, `Success`, `Warning` | the status triad — meaning, not brand |
| `Border` | strokes and hairlines: rules between rows, card outlines — a **divider** |
| `ControlBorder` | the edge that says *this rectangle is a control*: a field frame, a quiet chip's ring — a **boundary** |
| `PrimaryInk`, `SuccessInk`, `WarningInk`, `ErrorInk` | the same four roles again, in the weight that reads as **ink** on the theme's own page |
| `Chart` | a *list*: the categorical series colours, ordered so neighbours stay apart — read via `ChartColors()` |
| `Sequential` | a *list*: a quantity's scale, least to most, one hue in even lightness steps — read via `SequentialColors()` |

The distinctions the names do not make obvious:

- **`Chart` is not `Sequential`.** A series colour carries identity, and its
  list is ordered so adjacent series stay apart under colour-blindness; nothing
  in it says "more". A heatmap paints a quantity, which needs every step to
  read as more than the last — a monotone run of lightness. That is why
  `comps.Heatmap` reads its own role rather than cycling the chart hues, and
  why the role is a checked list rather than a ramp from `Primary`: from a
  white page `AmberTheme`'s amber spans less than half the lightness
  `DefaultTheme`'s blue does, and the same data would read flatter.
  "More" runs *away from the page*, so a dark theme states the list
  reversed (`DefaultDarkSequentialColors`).

- **`Border` is not `Surface`.** `Surface` is a fill, and on a light theme
  the two are near neighbors — a `Surface`-tinted hairline drawn on a
  `Surface` panel is invisible. `Border` exists so a stroke has its own knob.
- **`Success` is not `Secondary`,** even though `DefaultTheme` happens to
  tint both the same green. `Secondary` is a brand slot a theme is free to
  make teal or magenta (`MaterialTheme` makes it teal), while `Success`
  carries meaning — a magenta "saved" badge is a bug.
- **`Border` is not `ControlBorder`.** A rule *between* things is decoration
  and every bundled theme spends a faint hex on it (1.26:1 to 1.45:1
  against its own page); the edge that says *this rectangle is something you can
  operate* is the only thing identifying a control, which WCAG 1.4.11 puts a
  3:1 floor under. One hex cannot be both, for the same reason a role's fill
  tone cannot also be its ink.

  | | `Border` | `ControlBorder` |
  |---|---|---|
  | `DefaultTheme` | `#E5E5EA` 1.26:1 | `#89898E` 3.48:1 |
  | `MaterialTheme` | `#E0E0E0` 1.32:1 | `#757575` 4.61:1 |
  | `AmberTheme` | `#E0E0E0` 1.32:1 | `#8D6E63` 4.62:1 |
  | `DarkTheme` | `#38383A` 1.45:1 | `#8E8E93` 5.22:1 |

  The split shipped in two steps and the second one is the instructive half.
  The field frames moved first and lived in `Components.Input` and
  `Components.TextArea` alone, with no palette role, because nothing else
  spent a boundary. `comps.Chip` is what made that false: a quiet chip's
  ring is not a rule between things, it is the only edge a filter control has,
  and it was drawing it out of the divider role. A second spender is what a
  role is for.

  The two component bases still state their frame as a literal — a `Style` is
  a value and cannot call a resolver — so they are pinned to the role by
  `TestBundledFieldFramesAreTheControlBorderRole`. A widget that wants to look
  like a text field still reads the `Input` base itself, which is how
  `DatePicker`'s trigger gets its radius, its fill and its edge in one prop;
  the role is for a widget that wants only the edge.

  **A control has more than one backdrop.** The numbers above are against each
  theme's page. The same hex also meets the `Surface` panel, a `Card` fill and
  a field's own fill, so "`ControlBorder` clears 3:1" is a property of a
  *pair* rather than of the tone. Every pair a bundled theme can produce is
  enumerated and measured by `TestEveryControlBoundaryPairIsAccountedFor`, and
  every one of them clears:

  | | page | `Surface` | `Card` | field fill |
  |---|---|---|---|---|
  | `DefaultTheme` | 3.48:1 | 3.12:1 | 3.48:1 | 3.48:1 |
  | `MaterialTheme` | 4.61:1 | 4.23:1 | 4.61:1 | 4.41:1 |
  | `AmberTheme` | 4.62:1 | 4.35:1 | 4.62:1 | 4.35:1 |
  | `DarkTheme` | 5.22:1 | 4.27:1 | 4.27:1 | 5.22:1 |

  **The list of backdrops is derived, not remembered.** It used to be five
  fills named by hand with `Camera` left out by name — every entry correct and
  the shape wrong, because the set is a *consequence* of `ComponentDefaults`
  rather than a decision. A new field carrying a `Background` (a `Sheet`, a
  `Popover`) is a fill a control can sit on, and a hand-written list would
  simply not have measured it. `internal/palette` reflects over the struct
  instead, so adding a field adds a pair. Deriving the list found two pairs the
  hand-written one had never measured (a `CheckBox` fill and a `Text` fill);
  both clear.

  **Every field says which side it is on, and the value is the argument.**
  There are two tags, they are exclusive, and together they are total:

  ```go
  type ComponentDefaults struct {
      Button Style `notbackdrop:"a control's own fill, not a surface: …"`
      Card   Style `backdrop:"a panel: a Card is a container, so anything a screen puts inside one …"`
      Input  Style `backdrop:"a field's own interior, enclosed by its own frame …"`
      …
      Camera Style `notbackdrop:"a viewfinder: its fill is black in every theme …"`
  }
  ```

  That is where they belong, and the exclusion used to be a map in
  `internal/palette` — the one file a theme author never opens. Everything else
  about this list is derived from the struct precisely so a new field cannot go
  unmeasured, and the exception to that derivation was a name in an internal
  package, invisible in the diff that adds a field beside it.
  `palette.NotABackdrop()` and `palette.IsABackdrop()` are the *readings* of
  these tags rather than second lists, which makes two failure modes impossible
  rather than checked: a tag cannot name a field that does not exist, and it
  cannot drift from the field it names.

  **The second tag exists because the absence of the first said nothing.** With
  only `notbackdrop`, everything else was measured *because it was left over* —
  a set with no claim behind it, and that cost two things. A pair nothing builds
  was measured beside a pair three widgets build, at the same weight, so a
  shortfall in either read identically to whoever had to fix it. And worse: a
  `notbackdrop` tag could be **deleted** with no consequence but a pair quietly
  joining the census. Removing `Camera`'s adds a pair that clears 6:1, so the
  whole run stays green while a geometry claim has been thrown away. (`Button`'s
  is load-bearing by accident — `Primary` as a fill is 2.17:1 and the census
  fails — so half the exclusions were defended by their own numbers and half by
  nothing.)

  With both mandatory, a field carrying neither is `palette.Untagged()`, which
  `TestEveryComponentFillIsClassified` refuses to let the census run in.
  Deleting either tag is now the same kind of event as deleting a field's name.
  The reason is required on both, and the reachability claim travels with the
  pair (`palette.Backdrop.Why`) all the way into the census's failure message —
  which is the difference between *"`ControlBorder` is 2.9:1 on `Card`"* and
  *"a `FormField`'s frame inside a `Card` is 2.9:1"*.

  Classifying `Text` cost the census two pairs, and that was the payoff rather
  than a loss: `core.Text` is a leaf — it takes content and style props and
  never children — so nothing can be nested inside one and no control boundary
  can land on its fill, and two bundled themes gave it a white `Background` the
  census was dutifully measuring a boundary against.

  **The field itself is gone now, and the tag is why it was found.** Writing
  down *why* nothing draws a boundary on a text run — "`core.Text` is a leaf and
  takes no children" — is one sentence away from the larger fact, which is that
  nothing read `Components.Text` at all. `core.Text` builds its `Style` from its
  own props and never touches the theme, so the two bundled themes stating one
  were describing a widget that does not exist; the cost was a theme author who
  filled it in and watched nothing happen, and that is the whole cost an inert
  default ever has, which is why it survived. The theme's authority over a run
  of words is `Typography`, which widgets spend explicitly, so this was a second
  authority for something that already had one rather than a feature with a
  missing implementation.

  It was removed rather than wired. Giving `core.Text` an unconditional theme
  base would put a white fill and twelve points of padding behind every glyph in
  the framework, and stating an ink on every text node would override the
  inheritance a label inside a filled control depends on — so the honest
  spelling of "this field means nothing" is not to have it.

  `TestEveryComponentDefaultReachesAWidget` (in `core`) is what makes the next
  one fail on the day it lands. It renders a real widget per field through a
  theme whose base for that one field carries a marker no widget sets for
  itself, and looks for the marker on the node that comes back: a field whose
  widget stopped merging its base fails, and so does a field added with nothing
  behind it. It is the same shape as the tags above — a list of "fields that are
  read" would be one more claim nobody executes.

  **And the pairs are painted.** All of the above is arithmetic over hex
  strings: it proves the number and cannot prove the colour ever reaches a
  screen. `wasm/verify/browser.mjs` paints one swatch per pair in a real
  headless Chrome, screenshots them and reads the pixels back, which is the
  only place a translucent tone, a stray opacity or a dropped frame shows up.
  See [the WASM harness](../platforms/wasm.md#the-palette-on-a-screenshot).

  **And real widgets draw them.** Those swatches are a model of a control
  boundary, built by the harness itself; the route from the palette role to the
  hex runs through `comps`, which the browser pass cannot call. So
  `wasm/verify/gen.go` renders one quiet `comps.Chip` **and** one
  `core.Input` per bundled theme, reads the page fill, the widget's own fill and
  its boundary off the **rendered node**, and the browser samples all three —
  while `widget_test.go` holds each boundary to its own Go authority and both
  backdrops to the derived list above. A widget whose ring had drifted would
  paint perfectly and pass every string comparison; this is what notices.

  The two are there because the tone has two spenders that read it from two
  different places. `comps.chipRing` takes `Colors.ControlBorderColor()`,
  the role; `core.Input` takes `Components.Input.BorderColor`, a literal each
  theme states and `core/theme_test.go` pins to the role separately (a
  `core.Style` is a value, so a component default cannot call a resolver). They
  hold the same hex in all three bundled themes, so a swatch for one says
  nothing about the other — which is why each case names its own source and a
  case that names neither fails.

  The field is also a second *tag*. Both widgets draw over a user-agent border
  — a chip is a tappable control and exports as a `<button>` — but the rules
  differ (`<button>` is given `outset`, `<input>` `inset`, and an `<input>`
  arrives with a fill and padding of its own), and whether the theme's frame
  *replaces* the user agent's rather than tinting it has no answer in Go. A
  renderer emitting `border-color` and `border-width` without `border-style`
  leaves the UA style in force, painting one hex as two tones while every tree
  comparison and every contrast calculation passes. Both horizontal edges are
  scanned for exactly that reason — and for the one a single edge cannot see, a
  frame drawn on some sides and not others.

  **`DefaultTheme`'s tone is not Apple's `systemGray`, and this is the one
  value in that palette that leaves its published source.** `systemGray` is
  `#8E8E93`; it clears against the page at 3.26:1 and falls to 2.92:1 against
  `Surface`, which is the quiet chip's own fill.

  That shortfall stood for three sessions with an argument attached, and the
  argument was sound — a chip's fill is 1.12:1 against the page and identifies
  nothing, so the edge a reader picks the control out by is the outer one, and
  the inner pair is a boundary between two parts of one control. What retired
  it was not a better argument but a cheaper alternative. While the only way
  to evaluate a candidate tone was to go and find every fill a boundary lands
  on, defending the pair was less work than fixing it; once the census *is*
  that list, "does this hex clear every backdrop" is one test run, and
  `#89898E` — five steps darker, indistinguishable by eye — clears them.

  The census outlives the shortfall it was built to record. Its
  `knownBoundaryShortfalls` table is empty now, which is its resting state:
  it exists so that the *next* pair under 3:1 has to be either fixed or
  defended in writing, with the pair, the number and the argument in one
  place. A widget that draws a boundary on `Surface` used to inherit a
  shortfall without inheriting the argument; now it inherits a failing test.

`Border`, `Success` and `Warning` were added on 2026-08-31 and `ControlBorder`
on 2026-09-06, after the other seven. A theme written before that leaves them
empty, and an empty color is not "the default" — it is *no color*. So read
those four through their resolver methods, which fall back to
`core.FallbackBorder` / `FallbackControlBorder` / `FallbackSuccess` /
`FallbackWarning` (`DefaultTheme`'s own values):

```go
core.BorderColor(ctx.Theme().Colors.BorderColor())          // not .Colors.Border
core.BorderColor(ctx.Theme().Colors.ControlBorderColor())   // a control's edge
bg := ctx.Theme().Colors.SuccessColor()
```

The original seven need no resolver and deliberately have none: every theme
that exists predates them, so none can be missing.

#### The ink tones

These four fields were `PrimaryOnLight`, `SuccessOnLight`, `WarningOnLight`
and `ErrorOnLight` until `core.DarkTheme` was bundled. On a light page a
role's ink weight is the dark end of its hue; on a dark page it is the light
end, and a field called "on light" holding a light ink was a name that lied.
The resolvers (`PrimaryOnLightColor`, …) and the lookup (`Colors.OnLight`,
`Variant.OnLight`) remain as deprecated wrappers. The fields could not: a
second, deprecated field would make the release idiom below (clear the tone
when you re-brand the role) a silent no-op for code still writing the old
name, so the old field names are a compile error that points here.

A palette role is one hex, and one hex cannot do both jobs a role is asked to
do:

- **As a fill**, with an ink chosen over it, a mid-tone works.
  `comps.Variant.Ink` resolves that ink (see
  [the ink over a fill](#the-ink-over-a-fill) below), and a filled `Badge` or
  `Button` clears WCAG AA on both bundled themes.
- **As ink itself** — an outlined button's label and rule, a loud chip's
  outline, a banner's leading glyph — the backdrop is whatever the widget was
  placed on, which the widget cannot see, and a mid-tone loses.

Measured against each bundled theme's own white `Background`, five of the eight
role colors failed the 4.5:1 body-text floor when these fields were introduced:

| role | Default | Material |
|---|---|---|
| primary | 4.02:1 → **7.56:1** | 7.63:1 (already ink) |
| success | 2.22:1 → **5.40:1** | 5.13:1 (already ink) |
| warning | 2.20:1 → **5.28:1** | 3.08:1 → **5.60:1** |
| error | 3.55:1 → **5.38:1** | 7.33:1 (already ink) |

The widgets had the number and not the authority: darkening a role until it
passes would repaint a hex the theme author chose. So the second tone is the
theme's to declare and the widget's to spend.

!!! note "`DefaultTheme`'s primary row was later settled at the role"
    Its `Primary` is no longer the 4.02:1 systemBlue in that table — it is
    `#0040DD`, the same accessible blue `PrimaryInk` already carried, so
    the role and its tone are now one colour.

    The reason is that this role is not only read as ink. It is also the
    **fill** under every filled `Button`, under `Calendar`'s selected day and
    under `Badge`, `Avatar` and `ProgressBar` — and the white that
    `Components.Button` declares over that fill was 4.02:1 too. A second tone
    cannot reach a declared pairing; only the role can.

    Which gives the rule from the other side. **Darken the role** when the role
    is spent as a fill and the ink declared over it is the problem; **add a
    tone** when the role is a perfectly good fill and only fails as ink.
    Success and Warning are the second case — `DefaultTheme`'s green and orange
    carry black at ~9.5:1 — and Primary turned out to be the first. Four of the
    eight still need their tone.

```go
ink := ctx.Theme().Colors.PrimaryInkColor()   // by role
ink = ctx.Theme().Colors.AsInk(someAccent)    // by colour, for a widget
                                              // that holds a hex and no
                                              // name for it
```

`comps.Variant.AsInk(theme)` is the same lookup keyed by variant, and is
what `Button`'s outlined and ghost treatments, `Chip`'s loud prominence and
`Banner`'s edges now spend.

An unset tone falls back to **its own role**, not to a constant — a softer
fallback than `Border`/`Success`/`Warning` get, because those degrade to a
visible default (an empty color is no color) while an absent ink tone has
a perfectly good, merely weaker, answer beside it. So a theme written before
these fields renders exactly as it always did.

"The page" means the theme's own `Background`: `#FFFFFF` for the three light
bundled themes and `#1C1C1E` for `DarkTheme`, whose tones are Apple's
dark-mode accessible variants (green `#30DB5B` 9.24:1, orange `#FFB340`
9.54:1, red `#FF6961` 6.03:1, and its blue `#409CFF` already ink at 6.01:1).
A dark theme's role colors are often legible on its ground already, and one
that leaves these empty gets the role back from the fallback — which is why
these are four extra fields rather than a second palette every theme has to
fill in twice. `TestBundledInkTonesClearWCAGAA` holds every bundled theme's
tones to 4.5:1 on its own page.

#### The ink over a fill

The other half of the same problem: a widget that *paints* a role needs a label
colour to go over it, and the palette names none. `comps.Variant.Ink`
answers, in two steps and in this order.

**Ask the theme.** `Components.Button` is the one place a palette states a fill
and an ink *together* — a filled button is the control a theme cannot describe
without answering the question — so a fill that matches `Button.Background`
takes `Button.TextColor`. It is a reverse lookup, like `Colors.OnLight` one
property over, and it is why `comps.Chip` reads its accent off the Button
base rather than off `Colors.Primary`: a theme whose buttons are not
primary-coloured has said something, and the button is where it said it.

**Otherwise measure.** For a colour the theme has paired nothing with — a
status role, an explicit `Badge.Color` — the more legible of the theme's two
ink roles wins on WCAG contrast. That is what keeps white off `DefaultTheme`'s
`Success` (2.22:1) and `Warning` (2.20:1), where a fixed pairing would have
shipped a badge nobody can read.

Measurement alone is the wrong rule for a role the theme has an opinion about,
and `DefaultTheme`'s `Primary` was the case that showed it: against iOS
systemBlue `#007AFF` white measures 4.02:1 and black 5.23:1, so a pure contrast
rule picks **black** — while every filled `comps.Button` in the framework
paints white, because that is the pair the theme declares. `comps.Calendar`
used to compute its selected day's ink and so drew a black numeral on iOS
system blue. No third ink role was added to settle it, and the reason is
arithmetic rather than taste: nothing a theme could name would outscore black
on a mid-tone, so any fix expressed as another *candidate* would have lost the
same comparison. The question had to change.

The cost of asking the theme instead was that white on `#007AFF` is below AA
for body text, and this rule returned it where measurement returned a passing
black. That was not a regression waved through — it was the number every filled
button had always painted — and it was booked against the *palette*, because a
widget quietly disagreeing with its theme fixes nothing and hides the question.

`DefaultTheme` has since paid it: `Colors.Primary` is `#0040DD` and the
declared pair is 7.56:1.

!!! note "A third bundled theme now carries the rule — and one half of it cannot be carried at all"
    `DefaultTheme` and `MaterialTheme` each pair white with a fill dark enough
    that maximising contrast would pick white too, so neither of them can
    *show* the declaration being preferred: an implementation that deleted the
    first step and only measured would paint identical pixels under both. For
    two releases the evidence lived entirely in a test fixture — `comps`'
    `midTonePrimaryTheme`, which is `DefaultTheme` as it stood before the role
    was darkened.

    **`core.AmberTheme` was written to answer that.** Its brand is MD amber 700,
    a colour that is an excellent fill and 2.04:1 as ink on white, and its
    `Components.Button` declares MD brown 900 over it. Measured against that
    theme's own two inks the winner is `TextPrimary` at 8.39:1, not the declared
    brown at 6.77:1 — so deleting the declaration step repaints every `Primary`
    fill in that theme. `Colors.OnLight`'s `Primary` arm is witnessed there too,
    for the same reason: a role that cannot be ink needs a separate tone.

    **The strong form is unshippable, and that is arithmetic rather than an
    accident of these three palettes.** The dramatic case — the declaration
    picking the *opposite ink pole* from the measurement, which is the
    white-on-system-blue pairing this rule was written for — puts the declared
    ink at the lower-contrast end by definition. The two ratios against any
    fill multiply to a constant of the palette, at most 21 (white over black),
    so the loser can never exceed **√21 = 4.58:1** — while the AA check on every
    variant's ink asks 4.5:1. A bundled witness would have to sit inside
    `[4.50, 4.58]`, a band 1.8% wide at the very bottom of the legibility scale.

    Worse, the band only exists at all when the palette's two inks are close to
    pure black and white. Feasibility works out to
    `TextPrimary + 0.05 < (Background + 0.05) / 20.25`, which against a white
    page means a near-black darker than `#101010`. Two of the three bundled
    palettes use a *soft* near-black (`#212121`, `#1C1B1F`), and for them **no
    brand colour whatever** could host such a fill.

    So that half stays with the fixture, provably.
    `TestThePoleFlipBandIsTooNarrowToShip` states both halves of the argument as
    assertions, and `TestEveryPaletteRuleStillHasAWitness` records, per rule and
    per theme, which themes can still show each rule working — failing if the
    last witness disappears, and also if a new one appears, since a rule that
    has become observable under a bundled theme is one whose fixture may have
    stopped being load-bearing.

    Each row also states **what its witnesses amount to** — a bundled theme,
    the fixture alone, or nothing — and the test derives the same value from
    the list and compares. That column is not bookkeeping: before it existed
    the file's own prose said two rules rested on the fixture alone while the
    table beside it already listed `AmberTheme` for both, which was true when
    it was written and wrong the moment a palette was added. A row that does
    not rest on a shipped palette owes a sentence saying why, exactly as
    `internal/palette`'s backdrop exclusions do.

    The census is read down its columns as well as across its rows, because a
    new palette adds a column and the two extremes of one mean opposite things:
    a theme that witnesses **nothing** adds no evidence to any row and so can
    never be the answer when a witness is lost, while a theme that witnesses
    **everything** has just made every fixture-only row a bundled one. Both are
    legal, both look like ordinary row diffs, and
    `TestEveryKnownThemeLandsSomewhereStated` makes each cost a named entry
    with a reason.

    That failure is not hypothetical. The evidence for the two-step ink rule
    *used* to be `DefaultTheme` itself, and it was lost to the retint two
    paragraphs up: a straightforward palette improvement that quietly cost an
    assertion its teeth, with nothing to report it.

!!! note "A theme with no `Components.Button` has declared no pairing"
    Its fills are measured like any other colour, including for the default
    variant, which used to be exempt and return `Colors.Background` whatever it
    was given. Two things changed with the exemption: `Badge{Color: "#FFF9C4"}`
    with no variant now gets dark ink on pale yellow instead of white, which is
    what `Badge`'s own documentation always promised.

!!! warning "`ComponentDefaults` has no resolvers either — and *can* be missing"
    The same reasoning does not extend to `Theme.Components`. It is a plain
    struct literal, so a theme may simply not set `Button` (or `Card`, or
    `Input`), and the zero `Style` that results is genuinely no styling rather
    than a default. `examples/fintechapp` shipped for months with no
    `Components` block at all, invisibly, because every widget in it was
    hand-styled at the call site — the omission surfaced only when its action
    row moved onto [`comps.Button`](../components.md#button), whose zero
    value deliberately applies nothing so a theme's own base carries through.

    When you write a theme, fill in `Components.Button` at minimum.

Four themes ship with the framework: `core.DefaultTheme` (iOS-flavored),
`core.MaterialTheme`, `core.AmberTheme` — a warm brand palette whose
`Primary` is a fill rather than an ink, and whose button declares its own brand
label colour — and `core.DarkTheme`, `DefaultTheme`'s geometry in Apple's
dark-mode colours, for an app that follows the system scheme
(`hooks.UseWindow(ctx).Dark()`). `core.BundledThemes()` returns all four by
name; every palette census in the repository loops over that rather than over a
list of its own, so `DarkTheme` was asked every question the light three are,
and answered it.

Install one at the root:

```go
ctx := core.NewContext().WithTheme(core.DefaultTheme)
```

or scope one to a subtree:

```go
core.WithTheme(core.MaterialTheme,
    settingsPanel,
)
```

Inside a component, read the theme from the context — never hard-code what
the theme already names:

```go
t := ctx.Theme()
core.Text("Hello", core.UseStyle(t.Typography.Title))
core.Box(core.BackgroundColor(t.Colors.Surface))
core.Column(core.Gap(float64(t.Spacing.MD)))
```

With no theme installed, `ctx.Theme()` falls back to `DefaultTheme`.

### Overriding a theme base

Theme base styles sometimes need a paired override. The classic case from the
tutorial: the default `Button` base paints a white label on primary blue, so
a destructive button must override *both* colors together —

```go
core.Button("✕", remove,
    core.TextColor("#FFFFFF"),
    core.BackgroundColor(dangerRed),
)
```

— overriding only one leaves an illegible pairing. When you find yourself
repeating an override, either promote it into a custom `Theme` or wrap it in
a component (see the [widget library](../components.md) for the idiom).

## Rotation

`Rotate(deg)` turns a node clockwise about its own centre.

```go
core.Box(core.Width("48px"), core.Height("48px"), core.Rotate(-heading))
```

It is a **paint** transform on all four targets, not a layout one: the box
keeps the size and position it laid out with and only its pixels turn, so a
rotated node never reflows its siblings. All four also agree on degrees and on
clockwise-positive, which is why this is one float rather than a `Transform`
type — the moment translate and scale join it the platforms stop agreeing on
composition order and the type has to say what it means.

| target | mapping |
|---|---|
| htmlout / WASM | `transform: rotate(Ndeg)`, origin `50% 50%` |
| Compose | `Modifier.rotate(N)`, about the layout bounds' centre |
| SwiftUI | `.rotationEffect(.degrees(N), anchor: .center)` |

**Centre only.** There is no transform-origin: a caller who needs to swing a
node about some other point wraps it in a box whose centre is that point,
which costs one node and works identically everywhere.

**The angle is not normalised.** 370 and 10 point the same way and are not the
same animation — under a [transition](#transitions) the first sweeps 20 degrees
forwards and the second unwinds 340 the other way. Folding the value into
[0, 360) would take that choice away and pick the wrong one for a compass,
which would unwind the whole rose every time the bearing passed north.
`core.AngleDelta` is the arithmetic for accumulating an unwrapped angle.

## Opacity

`Opacity(alpha)` sets how opaque a node and everything inside it is drawn: 1 is
opaque (and what an unset node is), 0 is transparent.

```go
core.Box(core.Opacity(0.4))                                      // dimmed
core.Box(core.Opacity(0), core.Transition(200, core.EaseOut))    // fades out
```

| target | mapping |
|---|---|
| htmlout / WASM | `opacity: N` |
| Compose | `Modifier.alpha(N)`, eased by hand under a `Transition` |
| SwiftUI | `.opacity(N)`, under the node's one `.animation` |

**Group opacity.** The node is composited as one picture and the picture is
faded, on every target, so a child overlapping its parent's fill does not show
the fill through itself. That is the difference from an alpha byte in
`Background` or `TextColor`, which fades one paint. It multiplies down the
tree: a 0.5 child of a 0.5 parent is drawn at 0.25.

**Paint only.** The box keeps its size and place, as with `Rotate` and
`Translate`. A faded node also keeps its semantics: a screen reader still reads
a node at `Opacity(0)`, and on the web and Compose it still takes taps (SwiftUI
alone stops hit-testing at exactly zero). A node that should be out of reach
says so with `Display`, `Inert` or `AccessibilityHidden`, alongside the fade.

**Zero is a sentinel on the wire.** Every optional number in a `Style` means
"unset" by being zero, and opacity's initial value is 1, so a plain zero would
be dropped as unset three times before it reached a screen. `Opacity(0)` stores
`core.OpacityClear` (-1), and renderers read `Style.OpacityFactor()`. It is the
same arrangement `FlexShrink(0)` has, and the same number. The argument is
clamped to [0, 1], and both ends are stored non-zero, so a merged style can take
a node to transparent and back to opaque.

## Translate

`Translate(x, y)` shifts a node's painted box, and its touch target, without
moving anything around it. Paired with `Transition`, changing it slides the node;
`comps.Drawer` brings its panel in this way.

```go
core.Box(core.Transition(250, core.EaseOut), core.Translate("-100%", ""))
```

Each axis takes `"Npx"`, a bare number (the same px), or `"N%"` of the node's own
box on that axis. `""`, zero and any other unit leave the axis alone, on every
target.

| target | mapping |
|---|---|
| htmlout / WASM | the individual `translate` property, `calc(var(--grmob-inline, 1) * x) y` |
| Compose | a layout modifier that places the box at `placeRelative(x, y)` |
| SwiftUI | a `GeometryEffect` resolving percentages against the view's own size |

**Leading, not left.** A positive x moves toward the trailing edge: right in a
left-to-right layout, left in a right-to-left one, so a leading drawer hides at
`"-100%"` in both. The natives mirror by themselves; CSS translate is physical, so
the web multiplies x by `--grmob-inline`, which `core.TranslateDirectionCSS` sets to
-1 under `dir="rtl"`.

**Outside the rotations.** A node with `Rotate` or `Spin` as well slides along the
screen's axes, which is CSS's fixed order (translate, then rotate).

**Clip what leaves its parent.** A translated node overflows its parent like any
paint. `Overflow("hidden")` on the parent clips it, and it is the one `Overflow`
value both natives read.

## Mirroring under RTL

`MirrorsRTL()` reflects a node about its own vertical centre line when the layout
is right-to-left, and does nothing in a left-to-right one. It exists for
directional glyphs, which a text engine does not flip:

```go
core.Text("▸", core.MirrorsRTL()) // ▸ in English, ◂ in Arabic
```

A Row, padding's leading side and `Translate` all mirror by themselves. The
characters in a Text flip only if Unicode marks them Bidi_Mirrored, which is the
paired punctuation (`( ) [ ] « » ‹ ›`). The filled triangles and the arrows are
not on that list, so `"▸"` and `"→"` point right in Arabic too. Every disclosure
widget (Accordion, TreeView, Discussion, the grouping bands) mirrors its chevron
this way.

**Opt-in, and only for icons.** Never put it on words (a reflected word is
unreadable), on a Bidi_Mirrored character (it is already flipped, and a second
reflection turns it back), or on something that points at the physical world or
at time, such as a play `▶`, a clock face or a check mark.

**It reflects the whole box.** A Text wider than its glyph has the glyph carried
to the box's far end. Give the mirrored Text its own width and put a fixed column
on a wrapper, as TreeView does for its chevron.

**Turned first, then reflected.** With `Rotate` as well, the node is turned and
the turned node reflected, so a "▸" rotated to point down still points down under
RTL. `Spin` turns the reflected node in the direction it was asked for, and
`Translate` moves it as before.

| target | mapping |
|---|---|
| htmlout / WASM | `transform: scale(var(--grmob-inline, 1), 1)`, ahead of any `rotate(…)` in the same list, plus `core.TranslateDirectionCSS` |
| Compose | a layout modifier node that places the box in a graphics layer with `scaleX = -1` when its layout direction is Rtl |
| SwiftUI | `.flipsForRightToLeftLayoutDirection(true)` |

On a `Canvas` it becomes the canvas's own `CanvasMirrorsRTL`, which also reflects
taps back into the drawing and keeps `CanvasText` readable.

## Scaling and turning over

`Scale(f)` magnifies a node about its own centre: 2 is twice the size, 0 is
nothing. `RotateY(deg)` turns it about its vertical centre line in
perspective, so one edge comes toward you and the other recedes.
`BackfaceHidden()` stops a node drawing while its own `RotateY` has turned it
past 90 degrees. Two faces that each hide their backs make a card that turns
over:

```go
turn := core.Transition(450, core.EaseOut)
front := core.Box(core.RotateY(angle), core.BackfaceHidden(), turn /* … */)
back := core.Box(core.RotateY(angle-180), core.BackfaceHidden(), turn /* … */)
// angle 0 shows the front; 180 shows the back, the two turning as one card.
```

**Paint only.** Like `Rotate`, the box keeps its size and place. A grown or
turned box draws past its edges, and a parent's `Overflow("hidden")` clips it.

**Leading, not left.** A positive `RotateY` sends the trailing edge away: the
right edge in English, the left in Arabic, as `Translate` follows the layout.

**One perspective.** The viewer is `core.TurnPerspective` (1000) px from the
screen on every target. A 200 × 100 card at 40 degrees draws its near edge
about 107 tall and its far edge about 94, measured the same on the Android
emulator, in SwiftUI and in CSS.

**Order.** From the outside in: `Translate`, `Spin`, the turn, `MirrorsRTL`,
`Rotate`, `Scale`. A scaled card turns over as a bigger card.

**A hidden face is only not drawn.** It is still read by screen readers, and on
Compose it still takes taps. Mark the face that is turned away `Inert` and
`AccessibilityHidden` as well, as `comps.Gallery`'s turn does.

| target | mapping |
|---|---|
| htmlout / WASM | `transform: perspective(1000px) rotateY(calc(var(--grmob-inline, 1) * Ndeg)) … scale(N)`, `backface-visibility: hidden` |
| Compose | `Modifier.scale`; a layout modifier node with a graphics layer's `rotationY`, `cameraDistance = 1000 × density / 72`, and alpha 0 while turned away |
| SwiftUI | one GeometryEffect (`GrMobTurn`) that builds CSS's projection matrix and shrinks a turned-away hidden face to nothing |

`Scale(0)` is stored as `core.ScaleNone` (-1) for `Opacity`'s reason: an
unset scale is 1, so a zero has to be told apart from "not set".

## Transitions

`Transition(durationMs, easing)` animates subsequent style changes on the
node (easings: `core.EaseInOut` and friends). Because selection changes and
similar interactions arrive as `update-style` patches, a transition makes
the patched change glide instead of snap:

```go
core.Button(label, onTap,
    core.Transition(200, core.EaseInOut),
    core.BackgroundColor(bg), // animates when bg changes between renders
)
```

**Reduced motion snaps it.** With the platform's reduce-motion setting on, a
transitioned change lands at once, on every target, and the setting is read
live, so turning it on applies to the next change:

| target | how |
|---|---|
| htmlout / WASM | `core.ReducedMotionCSS` in the document: `transition: none !important` on elements with an inline transition, under `prefers-reduced-motion: reduce` |
| Compose | nothing added: "Remove animations" sets the animator duration scale to 0, and Compose's tweens already play straight to their end under it |
| SwiftUI | `@Environment(\.accessibilityReduceMotion)` swaps the node's `Animation` for nil |

Colour fades snap too. Only motion is the setting's concern, but SwiftUI scopes an
animation to a value rather than a property, and one rule held by every target
beats a finer one held by two.

## Spin

`Spin(periodMs)` turns a node one revolution every `periodMs` milliseconds,
continuously, for as long as it is displayed. A negative period turns it
anticlockwise and zero holds it still. It is the looping counterpart of
`Transition`: Go declares it once and the platform's frame clock draws every
frame, so a spinning node costs no patches and no render passes. `comps.Spinner`
is built on it.

| target | mapping |
|---|---|
| htmlout / WASM | `animation: grmob-spin <ms>ms linear infinite`, with a `@keyframes` rule on the `rotate` property added to the document |
| Compose | a layout modifier node that places the box in a graphics layer and advances its `rotationZ` each frame |
| SwiftUI | `TimelineView(.animation)` around `.rotationEffect`, the angle computed from the timeline's date |

**A rotation, not a general loop.** A transition gets both of its endpoints
from patches; a loop has no second patch to supply the far end. Rotation is a
property whose cycle closes by itself (360 degrees draws what 0 does), so it
needs no endpoints, no repeat count and no direction mode. There is no easing
parameter either: an eased revolution stutters at the same angle every turn.
`Glide` (below) is the one other loop, narrow for the same reason.

**It adds to `Rotate`.** Both turn the box about its centre, so a node can carry a
fixed angle and a spin together.

**Hidden stops it.** A node with `Display` none is not composed on the natives
and runs no CSS animation, so it draws no frames.

**Reduced motion: it keeps turning.** A spin is not stopped or slowed under the
platform's reduce-motion setting. Its motion is the message ("still working"),
an in-place turn of a small glyph is not the sliding or zooming the setting is
for, and iOS's own activity indicator keeps spinning too. Use `Spin` for status,
not for decoration. `Transition` is the opposite: see below. So is `Glide`.

## Glide

`Glide(periodMs)` slides a node its own width toward the leading edge every
`periodMs` milliseconds, then starts again from rest, for as long as it is
displayed. A negative period runs the slide the other way and zero holds it
still. It is the looping translate to `Spin`'s looping rotation, driven by the
platform's frame clock with nothing crossing the bridge while it moves.
`comps.StockTicker` with `Glide` set is built on it.

| target | mapping |
|---|---|
| htmlout / WASM | `animation: grmob-glide <ms>ms linear infinite`, with a `@keyframes` rule on the `translate` property (`core.GlideKeyframes`) added to the document, plus `core.TranslateDirectionCSS` |
| Compose | a layout modifier node that places the box in a graphics layer and advances its `translationX` each frame, negated under RTL |
| SwiftUI | `TimelineView(.animation)` around the same `GeometryEffect` `Translate` uses, the fraction computed from the timeline's date |

**Why one width, and why a copy.** A loop restarts, and the restart is
invisible only when the end draws what the start did. For a translation that
is true at exactly one distance, the node's own width, and only with a copy of
the node standing beside it: as the first copy leaves by its width the second
arrives where the first began. So the distance is not a parameter, and the
caller lays two identical copies side by side, each with `FlexShrink(0)` so it
keeps its natural width inside a box that clips, and with any gap carried
inside each copy (leading padding) so the seam is the same gap as the rest:

```go
tape := func() core.View {
    return core.HBox(core.Glide(12000), core.FlexShrink(0), core.Gap(16),
        core.PaddingLeft(16), quotes...)
}
core.HBox(core.Overflow("hidden"), tape(), tape())
```

**It replaces `Translate` on its node.** A gliding node's `TranslateX` and
`TranslateY` are not applied, on every target. Put a fixed shift on a wrapper.

**Leading, not left.** A positive period moves toward the leading edge, the
direction a ticker reads, and mirrors under RTL as `Translate` does.

**Linear, always**, for `Spin`'s reason, and **hidden stops it** likewise.

**Reduced motion: it stops.** The opposite of `Spin`, and for the setting's own
reason: content sliding across the screen is what a reduce-motion setting
exists to remove, and a tape's motion is a convenience rather than its message.
Under the setting a gliding node stands at rest, where its first copy is, and
resumes when the setting is turned off; the setting is read live everywhere.

| target | how |
|---|---|
| htmlout / WASM | `core.GlideKeyframes` declares `grmob-glide` a second time under `prefers-reduced-motion: reduce` with both ends at rest; the later declaration wins while the query matches |
| Compose | the frame loop reads the `MotionDurationScale` of its coroutine context, which "Remove animations" sets to 0, and holds at rest |
| SwiftUI | `@Environment(\.accessibilityReduceMotion)` holds the fraction at 0 and pauses the timeline |

A tape at rest shows only what fits, so a caller who glides should still give
the reader a way to see the rest, and content that moves by itself for more
than five seconds needs a way to stop it (WCAG 2.2.2). `Glide(0)` rests the
node, and the caller owns that switch; `comps.StockTicker` makes its paused
glide the stepping tape, which pans under the finger.
