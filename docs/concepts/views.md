# Views & Composition

Everything on screen is a `View`:

```go
type View interface {
    Render(ctx *Context) *Node
}

type ComponentFunc func(ctx *Context) *Node // adapts a function to a View
```

This is the `http.HandlerFunc` pattern applied to rendering. A
**component** is a View written in Go out of other views: a function
returning a View, a `ComponentFunc`, or any struct implementing `Render`
(the idiom the [widget library](../components.md) uses). Components compose
by calling each other, and there is no registration step. The **primitives**
this page describes (containers and leaves) are the node types every host
draws itself. [Components](components.md) defines the vocabulary and the
contract a component keeps.

## Containers

The flex-style containers — `Row`, `Column`, `Card`, `Box`, `HBox`, `List` — share
one argument contract: a mixed variadic list of **style props**, **behavior
props**, and **child views**, in any order.

```go
core.Row(
    core.Gap(8),                       // style prop
    core.OnClick(func() { ... }),      // behavior prop → applies to the Row
    core.Text("left"),                 // child
    core.Text("right", core.FlexGrow(1)),
)
```

- `Row` / `Column` — horizontal / vertical flex stacks, themed base padding.
- `Card` — a themed surface (background, radius, shadow).
- `Box` — the unopinionated container: a `Column` with no theme base. It
  stacks its children vertically like one, on all four targets; it is not an
  overlay. (It drew as a Compose `Box` / SwiftUI `ZStack` on the natives until
  that was fixed, so two children landed on top of each other on device and
  down the page in a browser. `ZStack` below is where that behaviour went, as
  a node type of its own.) Reach for it when you want a styled container and
  none of the theme's opinions.
- `HBox` — `Box`'s horizontal twin: a `Row` with no theme base. The theme's
  Row inset (8/16) suits a screen-level strip and is wrong for most rows
  nested inside an inset parent, which is what `core.Row(core.Padding(0), …)`
  has been spelling out. `HBox(…)` says the same without the zero. It emits an
  ordinary `Row` node, because the theme base is applied in Go and no renderer
  looks one up by type, so it lays out exactly as a `Row` on every target.
- `List` — the virtualized sibling of `Column`: children are laid out lazily
  by the native renderer (Compose `LazyColumn`, SwiftUI `LazyVStack`), so a
  thousand-row feed composes only what is on screen. Use `Column` + `Scroll`
  for short content, `List` for long data-driven collections — and give
  every row a stable identity with `Keyed`.
- `Scroll` — a vertically scrolling region, taking the same argument list as
  the other containers (it used to take a bare `...View`; existing calls are
  unaffected). Like `Box` it has no theme base, so wrapping a screen in one
  does not inset it.
- `SafeArea` — insets its content from the system bars and the display
  cutout, and is a `Column` below that inset: children stack and stretch to
  its width on all four targets. (Like `Box`, it drew as an overlay on the
  natives until that was fixed, which also left a screen's content column
  hugging its widest child rather than filling the screen.)
- `ZStack` — the overlay, and the one thing `Box` deliberately is not: every
  child is drawn in the same box, in tree order, so the last one written is on
  top. A SwiftUI `ZStack`, a Compose `Box` and a single-cell CSS grid, all told
  to **centre** rather than left to their own defaults (Compose's is the
  top-left corner, the other two centre). Like `Box` it carries no theme base,
  and it sizes to its largest child.

  A layer that wants to sit somewhere else says so with `StackAlign`:

  ```go
  core.ZStack(
      core.Width("160px"), core.Height("160px"),
      rose,                                          // painted first, underneath
      core.Text("▼", core.StackAlign(core.StackAlignTop)),
  )
  ```

  Nine placements, laid out as the 3×3 grid they are:

  | | | |
  |---|---|---|
  | `StackAlignTopStart` | `StackAlignTop` | `StackAlignTopEnd` |
  | `StackAlignStart` | *(the zero value)* | `StackAlignEnd` |
  | `StackAlignBottomStart` | `StackAlignBottom` | `StackAlignBottomEnd` |

  The centre is `StackAlignCenter` and has **no spelling** — it is the empty
  string, so an unset `Style.StackAlign` *is* it and a layer that says nothing
  is placed exactly as every layer was before the prop existed.

  It is honoured on all four targets: a SwiftUI `Alignment`, a Compose
  `Alignment` and a CSS grid item's `justify-self`/`align-self` turn out to be
  the same nine values. The flexbox `AlignSelf` in the
  [style reference](styling-and-theming.md#what-each-target-honors) is the
  one-axis counterpart for a `Row` or `Column` child, honoured on all four too
  since 2026-10-10.

  !!! note "It is the stack that places the layer, not the layer itself"
      On the web the declaration is written by the *container* onto each child
      (htmlout's `imposed` channel), so a `StackAlign` on a child of a `Row` or
      a `Column` reaches the markup as nothing at all. That is deliberate:
      `align-self` means something else to a flex item, and a layer prop that
      re-placed a row's children on the web alone would be worse than one that
      did nothing.

      The same rule closes an older leak in the other direction — a layer's own
      `AlignSelf` used to move it on the two DOM targets and nowhere else, in
      contradiction of the centring contract. A stack now states the centre on
      its unplaced layers explicitly, so nothing else can.

  !!! note "The iOS divergence this used to carry is closed"
      SwiftUI has no per-child `ZStack` alignment, so the iOS renderer used to
      place a layer by wrapping it in a frame that filled the stack — and a
      filling frame is greedy. An **unsized** stack with an aligned layer
      therefore grew to its parent's proposal on iOS, where a Compose `Box` and
      a CSS grid track both stay the size of their largest child.

      It now places by coordinate through a custom SwiftUI `Layout`, so the
      stack is the size of its largest child on all four targets whether or not
      a layer is placed. The arithmetic is pure and `ios/verify` measures it —
      which is what the old divergence never had, being documented in four
      places and asserted in none. Stating the stack's own `Width`/`Height` is
      still worth doing for the reason the sizing note above gives; it is no
      longer the difference between two renderings.

  `Gap`, `JustifyContent`, `AlignItems` and `FlexDirection` are inert on a
  `ZStack`: there is one cell and nothing to space along. They do not promote
  it to a flex container, which would silently cost it the overlay.
  `comps.Compass` is the widget this was added for — its index mark spent
  three releases stacked *above* the rose because nothing portable could draw
  it over.
- `Spacer(px)`, `Divider(height, color)`, `Fragment`.
  (`Divider` force-applies `Margin(8)`; for a rule inside a list use
  `comps.Separator`, which leaves spacing to the caller and defaults
  its own hairline tint.)

Behavior props (`OnClick`, `OnTouch`, `OnLongPress`, `OnFocus`, `OnBlur`, or
the generic `On(event, fn)`) register their callbacks in argument order,
before any child renders — a container's callback IDs always precede its
children's.

The input family (`Input`, `InputWithSubmit`, `InputPassword`, `NumericInput`,
`TextArea`, `Checkbox`, `Select`) takes the same mixed argument list, minus children —
which is what makes [`OnFocus`/`OnBlur`](events.md) reachable on the nodes
that actually receive focus. A builder's own callbacks (its `onChange`, an
`onSubmit`) always take the lower IDs, so no argument a caller writes can move
them. Passing a `View` to one of these is a [debug-mode](debug-mode.md)
concern: a leaf has nowhere to put a child.

### The software keyboard

`core.KeyboardAware()` is a prop, not a container: the node it is applied to
ends where the software keyboard begins, for as long as the keyboard is up.

```go
core.Scroll(core.KeyboardAware(), form)   // the viewport shortens
```

On a **scrolling** node (`Scroll`, `List`) that shortens the viewport. The
content does not move by itself — but with the viewport now ending above the
keyboard, the platform's own scroll-the-focused-field-into-view has somewhere
visible to put the field, which it cannot do while the viewport still claims
the rows the keyboard is sitting on. This is the form case, and
`comps.Screen{Scroll: true, KeyboardAware: true}` is the short way to say
it (`examples/signup`).

On **any other** node it lifts that subtree whole — the case for a screen with
something docked at the bottom, a chat composer or a checkout bar, which sits
outside any scrolling region by construction and is the one thing the keyboard
covers (`examples/chat`).

| | |
|---|---|
| Android | `Modifier.imePadding()`, injected at the one funnel every node passes through. Needs the window to have stopped fitting the system windows itself — the demo activity calls `enableEdgeToEdge()` and the manifest sets `windowSoftInputMode="adjustResize"`. Without both, the platform resizes the whole window instead and the prop reads a consumed, zero-height inset. |
| iOS | SwiftUI treats the keyboard as its own safe-area region and insets a `ScrollView` for it *by itself*, so the shrink is the platform default with or without the flag. What the flag adds is `.scrollDismissesKeyboard(.interactively)` on the two scrolling node types. |
| HTML / WASM | Nothing — a browser has no software keyboard to inset for. |

That asymmetry is why this is a flag rather than something `Scroll` always
does, and it is also why `SafeArea` does not carry it: Android's
`WindowInsets.safeDrawing` bundles the keyboard in with the system bars, so
applying it there would resize every screen whole *and* consume the inset
before an inner region could ask for it. The renderer subtracts the IME from
that set deliberately — the same split SwiftUI makes.

Nothing here dismisses the keyboard on a tap outside — that is a separate
request, [`core.DismissKeyboard`](events.md#setting-focus), and keeping the
two apart is the point: this prop decides which region yields the space, and
a chat composer that wants the inset emphatically does not want a stray tap
closing the keyboard between messages. The iOS drag-to-dismiss above is the
platform's own gesture, not a handler of ours.

Whether the keyboard is up at all is a fact on the window record:
`hooks.UseWindow(ctx).KeyboardUp`. Focus is not the same fact. Android's
Back and the keyboard's own hide key put the keyboard away and leave focus,
caret and all, in the field, so a layout that switches arrangement "while
the user is typing" needs both. It is a bool, not a height: the yielding stays
this prop's, done natively a frame at a time, and the record says only which
arrangement to draw. A browser always reports `false`. See
[`core.Window`](../api/core-device.md#type-window).

### Scrolling sideways

`core.Horizontal()` turns a `Scroll` on its side: children lay out in a row
and the viewport pans across them. It is the chip strip, the tab strip and the
card carousel — a short, wider-than-the-screen row that must not wrap and must
not be clipped.

```go
core.Scroll(core.Horizontal(), core.Gap(8), chips...)
```

It is a `StyleProp`, not a props flag, because "sideways" is already spelled
in fields `Style` carries: `FlexDirection: row` plus `Overflow: auto`. Both
web targets therefore honour it with no code of their own, and the two natives
read the axis in their scroll composite (`Modifier.horizontalScroll`,
`ScrollView(.horizontal)`) and nowhere else. The overflow is *supplied* rather
than forced — an explicit `core.Overflow` wins in either argument order.

It is deliberately not a horizontal `List`: the lazy containers' cross-axis
and `FlexGrow` contracts are written for a vertical main axis on both natives,
and a strip of chips is short by construction, which is what `Scroll` is for.

### List: sticky headers and the end of the list

`core.StickyHeader()` pins a `List` child to the top of the viewport while the
rows it introduces scroll past underneath it. `core.OnEndReached(fn)` fires
when the reader gets within a few rows of the bottom.

```go
core.List(
    core.OnEndReached(pager.LoadNext),
    core.Keyed("group:2026-01", core.Row(core.StickyHeader(), monthLabel)),
    core.Keyed("s1", row), core.Keyed("s2", row),
)
```

| | `StickyHeader` | `OnEndReached` |
|---|---|---|
| Android | `LazyColumn { stickyHeader {} }` | last visible index ≥ n−3, off `LazyListState` |
| iOS | `LazyVStack(pinnedViews: .sectionHeaders)` + `Section(header:)` | `.onAppear` on the last row |
| WASM DOM | `position: sticky` | `IntersectionObserver` on the last child |
| `htmlout` | `position: sticky` | the callback ID as `data-onendreached`; a static document has no observer |

`StickyHeader` is `Position: sticky` — the value `core.Style` has always
carried and the web has always emitted — plus a `Top` and a `ZIndex`, without
which a sticky box silently never sticks or is painted over by the rows
sliding under it. Both are supplied only when unset. It does something *in a
`List`*: both natives implement pinning inside their lazy container, so the
same marker on a `Column` child is web-only.

`OnEndReached` is debounced in Go rather than in four renderers. Every
platform reports the same bottom more than once — an observer re-fires on
resize, `.onAppear` re-fires on recycle, a snapshot flow emits per
visible-index change — so the prop remembers how many rows the list held when
its handler last ran and refuses to run again until that number changes. A
page that appends rows unlocks the next fire; a page that returns nothing
leaves the guard shut, so a feed that has reached its end goes quiet instead
of re-asking forever. An empty list never reports the edge at all: the first
page is the app's to ask for.

Where the prop sits in the argument list does not matter. The guard is keyed
by callback ID and callback IDs are positional, so a hand-written list looks
like it ought to care — but `containerNode` registers behavior props during
its argument loop and renders children only afterwards, so the `List`'s own ID
is assigned before any row can take one, in either spelling and at any row
count. What *does* move the ID is a varying number of callbacks registered
earlier in the same pass: a sibling above the list whose children grow with
the page, or a row helper that calls `view.Render(ctx)` itself instead of
returning a `View`. Then each page starts its guard afresh under a key
something else held last pass, and the double-load comes back.

`comps.GroupedList` wraps both (`StickyHeaders`, `OnEndReached`) and
`comps.ChipStrip{Scrollable: true}` wraps the horizontal scroll.

## Leaves

| Widget | Signature (abridged) |
|---|---|
| `Text` | `Text(content, styleProps...)` |
| `Button` | `Button(label, onClick, props...)` — also `ButtonWithEvent(label, event, fn, ...)` |
| `Input` | `Input(value, placeholder, onChange, ...)` — also `InputWithSubmit`, `InputPassword`, `NumericInput`, `TextArea` |
| `Checkbox` | `Checkbox(checked, onToggle, ...)` |
| `Switch` | `Switch(on, onToggle, ...)` — the *instant-effect* boolean: the control whose tap is the action, with no Submit behind it. Draws Material's `Switch`, SwiftUI's `Toggle`, and an `<input type="checkbox" switch role="switch">` on the web. A `Checkbox` is the other choice and means the other thing — a value something else will act on |
| `Select` | `Select(value, []SelectOption{{Value, Label}}, onChange, ...)` — the picker. `onChange` carries the option's **Value**, never its label or index; an empty `Label` falls back to the value. Reads the theme's `Components.Input` base, so it matches the text fields beside it. An option may also carry a `Group` (a heading over the *run* of consecutive options sharing it) and `Disabled` (drawn and announced, not choosable) |
| `Slider` | `Slider(value, min, max, onChange, ...)` with `OnSliderChangeEnd(fn)` (fires once on release — the one a seek bar acts on) and `SliderStep(s)` |
| `Image` | `Image(src, styleProps...)` |
| `TextGrid` | `TextGrid(rows []GridRow, props...)` — a monospace grid of styled runs (a terminal pane, a log tail); each `GridRun` has `Text`, `Fg`, `Bg` and `Attr` bits (`GridBold`, `GridDim`, `GridItalic`, `GridUnderline`, `GridStrike`). Rows are children, so a changed row is one patch |
| `CodeEditor` | `CodeEditor(value, onChange, rows []GridRow, props...)` — an editable monospace buffer whose decoration is a `TextGrid`'s rows. `LineNumbers()`, `ReadOnly()`, `TabSize(n)`, `CommentPrefix(s)`, `OnSelectionChange(fn)`, `EditorTarget(ref)`. A node type rather than a composition because `Style` has no font family, so a transparent `TextArea` over a `TextGrid` cannot be pitch-matched from outside — see below. Prefer the [`comps.CodeEditor`](../components.md#codeeditor) facade, which runs the lexer for you |
| `RichTextEditor` | `RichTextEditor(doc richtext.Doc, onChange, props...)` — an editable formatted document. `Placeholder(s)`, `ReadOnly()`, `OnRichSelectionChange(fn)`, `EditorTarget(ref)`. The value is a `richtext.Doc` on every target, crossing as JSON, so storage never sees a platform's own markup. Prefer the [`comps.RichTextEditor`](../components.md#richtexteditor) facade |
| `CameraView` | `CameraView(ref, props...)` — a live viewfinder (CameraX, AVFoundation, `getUserMedia`) with `WithOverlay(view)` drawn over it. `ref := UseCameraRef(ctx)` names it and `ref.Capture(maxSize, fn)` takes a `Photo`; `SetFacing(CameraFront)`, `CameraActive(b)`, `WithFlash(b)`, `CameraStyle(styleProps...)`, `OnError(fn)` (`"denied"`, `"unavailable"`, …). For one picture, `core.TakePhoto` and the platform's own camera is the smaller answer — see [Camera](../platforms/native.md#camera) |
| `MapView` | `MapView(Region{Lat, Lng, Zoom}, props...)` — the platform's own live map (MapKit, osmdroid, Leaflet). Pins are **child nodes**: `Marker(id, lat, lng, title)`, keyed by their id, so a marker that moves is one patch rather than a rebuilt annotation layer. `ShowUserLocation()`, `OnRegionChange(fn)`, `OnMarkerTap(fn)`, `OnMapTap(fn)`. Go's `Region` is applied only when it **changes** — see below. For "where is this", [`comps.StaticMap`](../components.md#staticmap) is the smaller answer |
| `Modal` | `Modal(Visible(b), OnDismiss(fn), Backdrop(color), ...)` |
| `TabView` | native tab bar — prefer the [`comps.Tabs`](../components.md#tabs) facade |

Inputs are **controlled**: you pass the current value in and receive changes
through `onChange`; the value on screen is whatever your state says it is.
The [tutorial](../tutorial-todo.md) covers the echo/rewrite contract in depth.

`CodeEditor` is controlled with two more rules on top, because Go owns the
*colours* of a buffer the host owns. **Decoration is advisory and per line**: a
host applies row *N*'s styling only when that row's text still equals its own
line *N*, so the line being typed goes plain for the frame Go is behind and no
other line does — and never the other way round, so a wrong lexer can make the
screen ugly and can never make it lose a character. **Commands are
epoch-stamped props**: `RunEditorCommand(ref, EditIndent)` bumps a counter on an
`EditorRef` and the host acts once when the counter changes, on its own
selection. A counter rather than a flag for `Focus`'s reason — the same command
twice has to reach the host twice — with one deliberate difference from a focus
command: an editor that mounts under a standing epoch adopts it without running
it, because a command names a moment and an editor that was not there missed it.

`RichTextEditor` shares the echo guard and the command epoch, and needs no
stale-line rule: the doc **is** the styled buffer, so there is no second fact to
disagree with the first. Its commands are `EditBold` and friends, plus
`EditLink(url)` and `EditBlock(kind)` — the two that carry an argument, which
rides in the command string after the first colon.

`MapView` is controlled too, with the one exception that makes it usable: its
`Region` is applied to the host map **only when it changes**, never re-asserted
on every patch. A map is the one widget whose value the user changes
continuously by touching it, so a render that re-centred on Go's region would
snap the map back under the user's finger — and an app echoing
`OnRegionChange` into state would fight its own round trip, because the echo
arrives a frame late. Each host remembers the region it last applied and
compares: Go *moving* the map is an instruction, Go merely re-rendering is not.
The same comparison suppresses the gesture report a host's own recentring would
otherwise send back.

## Conditional rendering

Render logic stays declarative with the conditional helpers:

```go
core.If(user != "", core.Text("Welcome, "+user))

core.IfElse(loading.Get(),
    core.Text("Loading…"),
    core.Text("Ready"))

core.Match(status.Get(),
    core.Case("ok",    core.Text("✅")),
    core.Case("error", core.Text("❌")),
    core.Default[string](core.Text("…")))

core.MatchBool(
    core.When(isGuest, guestBanner),
    core.When(isAdmin, adminPanel),
    core.Otherwise(memberView))
```

### Fragments are transparent

`Fragment` — and the `Theme` node `WithTheme` produces — are **grouping nodes**:
they hold children and carry no style of their own. `For` wraps everything it
generates in one, so a loop inside a container arrives as a single child:

```go
core.Row(
    core.Gap(8),
    core.For(labels, func(l string, i int) core.View { return chip(l, i) }),
)
```

All three targets inline that grouping node into the parent's layout, so the
three chips are what the `Row` spaces — not the `Fragment`. On iOS it is a
SwiftUI `Group`, on Android the children are emitted straight into the parent's
scope, and the HTML exporter writes the children with no wrapper element.

That last one was not always true. The exporter used to emit a `<div>` for every
grouping node, and a styleless `div` inside a flex container is a real flex item:
it became the container's only child, so `gap`, `flex-direction` and alignment
stopped at the wrapper instead of reaching the children. The HTML therefore
disagreed with both natives — visibly, in `examples/todoapp`, whose filter bar
lost its 8pt gap in the browser while keeping it on device. Grouping nodes now
emit their children directly.

The node still exists in the tree even though it draws nothing, which is the
distinction the next section turns on.

### One optional item: `MaybeProp`

`If` returns a view, and a false `If` returns an **empty `Fragment`** — a real
child node. The reconciler walks and diffs it on every pass, and it occupies a
child index, so anything addressing children by position counts it. And `If` is
`View → View`, so there was no expression form at all for an optional *style*
or *behavior* prop.

The empty `Fragment` does not *draw* anything: a grouping node with no children
renders no box on any of the three targets. (It briefly appeared to, because the
HTML exporter wrapped every grouping node in a `div` — a real flex item that
swallowed the parent's `gap`. That is fixed; see
[Fragments are transparent](#fragments-are-transparent) below.) The cost `MaybeProp`
removes is a node, not a gap.

`MaybeProp` covers both. It returns its argument when the condition holds and
`nil` otherwise, and the container builders skip a `nil` item outright — no
node, no slot, no style:

```go
core.Column(
    core.UseStyle(bubble),
    core.MaybeProp(!mine, core.Text(from)),          // an optional child
    core.MaybeProp(selected, core.Padding(12)),      // an optional style prop
    core.MaybeProp(onTap != nil, core.OnClick(onTap)), // an optional handler
    core.Text(body),
)
```

Reach for it instead of accumulating a `[]core.PropsAndChildren` by hand. Two
limits:

- The argument is **evaluated eagerly**, like any Go argument. That is free for
  the prop constructors (`core.Text` only builds a closure), but `MaybeProp` is
  not a substitute for an `if` around work that would be expensive or panic on
  the false path.
- It returns `PropsAndChildren` (i.e. `any`), so it only fits the container
  builders — `Row`, `Column`, `Card`, `Box`, `HBox`, `List`. `Text` and `Button` take
  `...StyleProp` and will not accept it.

Use `If` where the alternative is a whole branch of the tree; use `MaybeProp`
for a single optional item among siblings.

!!! tip "Debug mode catches the silent drop"
    Because `PropsAndChildren` is `any`, a container accepts *anything* at
    compile time and quietly ignores what it cannot classify — a bare
    `core.Style` where `core.UseStyle(style)` was meant is the classic case.
    [Debug mode](debug-mode.md) reports it as an
    `unknown-container-item` concern naming the container and the dropped type.
    `MaybeProp`'s `nil` is exempt: that is the contract, not a mistake.

!!! warning "Conditionals hide views, not hooks"
    `If`/`Match` decide which **view** renders — but a view that calls
    `NewState` and renders only sometimes violates the
    [rules of hooks](state-and-hooks.md#the-rules-of-hooks). Keep hook calls
    unconditional; let conditionals choose between hook-free views, or give
    each branch its own `ctx.Scope`.

## Lists and keys

`For` renders a slice into a sibling list:

```go
core.List(
    core.For(todos, func(t Todo, i int) core.View {
        return core.Keyed(fmt.Sprintf("todo-%d", t.ID), todoRow(t))
    }),
)
```

`Keyed(key, child)` stamps an identity onto the rendered node. The
reconciler uses it to detect when the occupant of a list slot changed —
diffing across different keys would leak state between logically distinct
rows (the classic un-keyed-list bug). Keys must be **unique among siblings**;
[debug mode](debug-mode.md) flags duplicates.

Derive keys from data identity (an ID), never from the index — deletion
shifts indices.

## Navigation

`Navigator` renders a route stack; the stack lives on the context tree, so
one app has exactly one:

```go
core.Navigator(HomeScreen)          // root view

core.Push(ctx, DetailsScreen)       // push a route
core.Pop(ctx)                       // back
core.Replace(ctx, OtherScreen)      // swap the top
core.PopToRoot(ctx)                 // unwind, keeping the root's state
core.Reset(ctx, HomeScreen)         // clear the stack to one fresh route
```

Routes are `func(*core.Context) core.View` — plain view functions. Each stack
frame renders into its own hook namespace, so routes may use hooks freely and
a frame's state is discarded when it leaves the stack. See
[Navigation](navigation.md) for the full picture.

!!! note
    `core.Reset(ctx, route)` (navigation) is unrelated to `ctx.Reset()`
    (the internal hook-cursor reset performed at each pass boundary).

## Composition patterns

Build screens out of small functions of their inputs:

```go
func todoRow(t Todo, setDone func(int, bool)) core.View {
    return core.Keyed(fmt.Sprintf("todo-%d", t.ID), core.Row(
        core.Checkbox(t.Done, func(v bool) { setDone(t.ID, v) }),
        core.Text(t.Title, core.FlexGrow(1)),
    ))
}
```

Rows like this are **pure functions of their data** — no hooks — which keeps
them safe to create and discard freely inside `For`. State lives higher up
and flows down as values + closures; see
[State & Hooks](state-and-hooks.md#where-state-should-live).

For reusable widgets with many optional knobs, prefer the struct idiom of the
[widget library](../components.md) — named fields scale where positional
arguments do not, and `View`-typed fields make natural slots.
[Components](components.md) walks through writing one, from the first field
to its tests.
