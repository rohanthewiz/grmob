# Package core — Styling: style props

```go
import "github.com/rohanthewiz/grmob/core"
```

The StyleProp constructors: spacing and per-side insets, flex, typography, colour, borders, per-corner radii, right-to-left mirroring, scaling and turning over, and animation.

One of 11 topic pages of [package core](core.md), which has the package overview and an index of every topic. This page documents the declarations in `core/style_props.go`, `core/margin_sides.go`, `core/padding_sides.go`, `core/corners.go`, `core/opacity.go`, `core/mirror.go`, `core/turn.go`, `core/animation.go`.

## Index

- [Constants](#constants) — `GlideKeyframes`, `OpacityClear`, `ReducedMotionCSS`, `ScaleNone`, `SpinKeyframes`, `TranslateDirectionCSS`, `TurnPerspective`
- [`func AccentColor`](#func-accentcolor)
- [`func AccessibilityControls`](#func-accessibilitycontrols)
- [`func AccessibilityCurrent`](#func-accessibilitycurrent)
- [`func AccessibilityExpanded`](#func-accessibilityexpanded)
- [`func AccessibilityHasPopup`](#func-accessibilityhaspopup)
- [`func AccessibilityHeadingLevel`](#func-accessibilityheadinglevel)
- [`func AccessibilityHidden`](#func-accessibilityhidden)
- [`func AccessibilityHint`](#func-accessibilityhint)
- [`func AccessibilityID`](#func-accessibilityid)
- [`func AccessibilityKeyShortcuts`](#func-accessibilitykeyshortcuts)
- [`func AccessibilityLabel`](#func-accessibilitylabel)
- [`func AccessibilityNestingLevel`](#func-accessibilitynestinglevel)
- [`func AccessibilityRole`](#func-accessibilityrole)
- [`func AccessibilitySelected`](#func-accessibilityselected)
- [`func AccessibilitySelectionFollowsFocus`](#func-accessibilityselectionfollowsfocus)
- [`func AccessibilityValue`](#func-accessibilityvalue)
- [`func Align`](#func-align)
- [`func AlignItemsProp`](#func-alignitemsprop)
- [`func AlignSelf`](#func-alignself)
- [`func BackfaceHidden`](#func-backfacehidden)
- [`func Background`](#func-background)
- [`func BackgroundColor`](#func-backgroundcolor)
- [`func BorderRadius`](#func-borderradius)
- [`func Bottom`](#func-bottom)
- [`func ColumnGap`](#func-columngap)
- [`func CornerRadii`](#func-cornerradii)
- [`func Disabled`](#func-disabled)
- [`func Display`](#func-display)
- [`func FlexBasis`](#func-flexbasis)
- [`func FlexDir`](#func-flexdir)
- [`func FlexGrow`](#func-flexgrow)
- [`func FlexShrink`](#func-flexshrink)
- [`func FlexWrap`](#func-flexwrap)
- [`func FontSize`](#func-fontsize)
- [`func FontWeight`](#func-fontweight)
- [`func Gap`](#func-gap)
- [`func Glide`](#func-glide)
- [`func Height`](#func-height)
- [`func Inert`](#func-inert)
- [`func Justify`](#func-justify)
- [`func Left`](#func-left)
- [`func LinearGradient`](#func-lineargradient)
- [`func Margin`](#func-margin)
- [`func MarginBottom`](#func-marginbottom)
- [`func MarginHorizontal`](#func-marginhorizontal)
- [`func MarginLeft`](#func-marginleft)
- [`func MarginRight`](#func-marginright)
- [`func MarginTop`](#func-margintop)
- [`func MarginVertical`](#func-marginvertical)
- [`func MaxHeight`](#func-maxheight)
- [`func MaxLines`](#func-maxlines)
- [`func MaxWidth`](#func-maxwidth)
- [`func MinHeight`](#func-minheight)
- [`func MinWidth`](#func-minwidth)
- [`func MirrorsRTL`](#func-mirrorsrtl)
- [`func Opacity`](#func-opacity)
- [`func Overflow`](#func-overflow)
- [`func Padding`](#func-padding)
- [`func PaddingBottom`](#func-paddingbottom)
- [`func PaddingLeft`](#func-paddingleft)
- [`func PaddingRight`](#func-paddingright)
- [`func PaddingTop`](#func-paddingtop)
- [`func PaddingVertical`](#func-paddingvertical)
- [`func Responsive`](#func-responsive)
- [`func Right`](#func-right)
- [`func Rotate`](#func-rotate)
- [`func RotateY`](#func-rotatey)
- [`func RowGap`](#func-rowgap)
- [`func Scale`](#func-scale)
- [`func Shadow`](#func-shadow)
- [`func Spin`](#func-spin)
- [`func TextColor`](#func-textcolor)
- [`func Transition`](#func-transition)
- [`func Translate`](#func-translate)
- [`func WhiteSpace`](#func-whitespace)
- [`func Width`](#func-width)
- [`func ZIndex`](#func-zindex)
- [`type Corners`](#type-corners)
    - [`func (Corners) Set`](#func-corners-set)
- [`type Easing`](#type-easing)

## Constants

GlideKeyframes is the stylesheet rule both web targets pair with Style.Glide: the individual \`translate\` property run from rest to one full width toward the leading edge, with x multiplied by --grmob-inline so that the slide is leading-relative (see TranslateDirectionCSS, which must be on the page too; without it the multiplier falls back to 1, which is right for every left-to-right document). A percentage in \`translate\` is of the element's own box, which is exactly the distance Glide promises.

The second rule is the same name declared again under the reduce-motion media query, with both ends at rest. Of two @keyframes with one name the later wins, and a conditional group that does not match is not consulted, so the tape glides normally and stands still, at its start, the moment the reader asks the system for less motion — live, with no script and no render, which is the same shape ReducedMotionCSS has. It is one constant rather than a keyframes rule plus a separate reduced-motion rule because the two are only ever wanted together: a page with no glide needs neither.

Both web targets must name and shape it identically for an export and a live page to move the same way; htmlout reads this constant and the WASM runtime restates it, and wasm/verify holds the restatement to it.

```go
const GlideKeyframes = "@keyframes grmob-glide{from{translate:0px 0px}to{translate:calc(var(--grmob-inline,1)*-100%) 0px}}" +
	"@media (prefers-reduced-motion:reduce){@keyframes grmob-glide{from,to{translate:0px 0px}}}"
```

<small>[core/animation.go:97](https://github.com/rohanthewiz/grmob/blob/master/core/animation.go#L97)</small>

OpacityClear is what core.Opacity(0) stores, and what every renderer must read as an opacity of zero: fully transparent.

#### Why a sentinel, and why the same one as ShrinkNone

Every optional number in Style means "unset" by being zero, and that is right wherever the property's own initial value is zero. Opacity is the second field where it is not (flex-shrink was the first; see ShrinkNone). Its initial value is 1, so zero and unset are opposite pictures:

	unset   the node is drawn as it always was, fully opaque
	zero    the node is not drawn at all

A plain zero would be dropped three times over before it reached a screen: by \`omitzero\` on the wire, by applyTo's "non-zero wins" merge, and by every renderer's \`if Opacity != 0\` guard. "Fade this out completely" is the one value a fade most needs, and it would have compiled and done nothing.

The alternative was to store the complement (a Fade of 0 for opaque), whose zero is its own value and needs no sentinel. It was declined for the wire: Style's field names are CSS's and ARIA's own spellings on purpose (see the note on Style), a dumped tree should say Opacity:0.4 where the page says opacity:0.4, and 1-(1-0.7) is 0.7000000000000001 in every renderer that has to undo the complement.

\-1 because CSS's opacity is an \<alpha-value> clamped to \[0, 1], so no author can mean a negative one, and because core.Opacity is the only door into the field and it clamps before it stores. It is deliberately ShrinkNone's number: one rule, "-1 is this property's zero", in each of the four runtimes.

#### What each target does with it

	htmlout        writes opacity:0
	WASM runtime   writes opacity "0"
	Compose        Modifier.alpha(0f), animated under a Transition
	SwiftUI        .opacity(0), animated under a Transition

```go
const OpacityClear = -1
```

<small>[core/opacity.go:42](https://github.com/rohanthewiz/grmob/blob/master/core/opacity.go#L42)</small>

ReducedMotionCSS is the stylesheet rule both web targets pair with Style.Transition: under the reduce-motion media query, every transition a node declares inline is switched off. See Transition, "Reduced motion".

A stylesheet rule rather than a check in the runtime, for three reasons. The media query is live, so a reader who turns the setting on mid-session is honoured on the next change without a render pass or a listener. It works in an htmlout export, which has no script. And it is the only way to reach an inline declaration from outside: \`!important\` in a sheet beats a normal inline style.

The selector matches on the inline style attribute rather than on \`\*\`, so the rule reaches only elements a grmob renderer gave a transition (a hosting page's own transitions are the page's to manage). Both web targets write the property inline as "transition", and an element with no transition has nothing for the rule to switch off anyway, so the match is exact in the only direction that matters.

```go
const ReducedMotionCSS = `@media (prefers-reduced-motion:reduce){[style*="transition"]{transition:none!important}}`
```

<small>[core/animation.go:117](https://github.com/rohanthewiz/grmob/blob/master/core/animation.go#L117)</small>

ScaleNone is what core.Scale(0) stores, and what every renderer must read as a scale of zero: the node shrunk to nothing at its centre.

It is OpacityClear's argument again, for the same reason: Scale's initial value is 1, so a plain zero would mean "unset" to \`omitzero\`, to applyTo's "non-zero wins" merge and to every renderer's guard, and the zero a pop-in starts from would compile and do nothing. -1 because core.Scale clamps a negative factor to zero (a reflection is MirrorsRTL's job, and a scale of -1 is Rotate(180)), so no stored factor can mean it. The same number as OpacityClear and ShrinkNone on purpose: one rule, "-1 is this property's zero", in each runtime.

	htmlout        writes scale(0) in the transform list
	WASM runtime   writes scale(0)
	Compose        Modifier.scale(0f), eased under a Transition
	SwiftUI        a zero scale inside GrMobTurn, eased under a Transition

```go
const ScaleNone = -1
```

<small>[core/turn.go:49](https://github.com/rohanthewiz/grmob/blob/master/core/turn.go#L49)</small>

SpinKeyframes is the stylesheet rule both web targets pair with Style.Spin. It animates the individual \`rotate\` property rather than \`transform\`, so the spin composes with Style.Rotate's \`transform: rotate()\` instead of replacing it (see Spin). One constant, read by htmlout and restated in the WASM runtime, because the two web targets must name and shape it identically for an export and a live page to turn the same way.

```go
const SpinKeyframes = "@keyframes grmob-spin{from{rotate:0deg}to{rotate:360deg}}"
```

<small>[core/animation.go:75](https://github.com/rohanthewiz/grmob/blob/master/core/animation.go#L75)</small>

TranslateDirectionCSS is the stylesheet rule both web targets pair with a non-zero Style.TranslateX: it sets --grmob-inline to -1 under dir="rtl" and back to 1 under dir="ltr", so the web's physical translate becomes Translate's leading-relative one. Custom properties inherit, so matching the dir attribute where it is written covers every element beneath it, and a nested dir="ltr" inside an RTL page switches back. The attribute rather than :dir(), which also reads only the attribute, because the plain selector is supported everywhere and matches far fewer elements.

```go
const TranslateDirectionCSS = "[dir=rtl]{--grmob-inline:-1}[dir=ltr]{--grmob-inline:1}"
```

<small>[core/style_props.go:352](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L352)</small>

TurnPerspective is the distance, in px (dp on Compose, points on SwiftUI), from the viewer to the plane a RotateY turns in: CSS's perspective(1000px), the same number on every target.

#### Why a constant and not a second argument

A perspective is a viewing distance, and one screen has one viewer. The only use so far is a card turning over in comps.Gallery, where 1000 reads as a card held at arm's length: at 45 degrees a 340px card's near edge draws about 14% taller than its far one. CSS cannot make the distance relative to the box (perspective() takes a length, not a percentage), so a per-node distance would have to be a pixel count every caller chose by eye. A caller that needs a different one is the trigger for an argument.

#### What each target makes of it

	CSS       perspective(1000px) before rotateY() in the transform list
	Compose   graphicsLayer cameraDistance = 1000 × density / 72. The layer's
	          camera distance is in Skia's inches at 72 points an inch, so
	          the platform's own default (8) is a perspective of 576 device
	          pixels whatever the density; dividing out the 72 and
	          multiplying in the density is what makes 1000 the same 1000dp
	          that CSS's 1000px is on the web.
	SwiftUI   GrMobTurn's ProjectionTransform carries -1/1000 in its
	          perspective row: CSS's own matrix, built by hand rather than
	          through rotation3DEffect, whose perspective parameter is a
	          fraction of the view's size.

```go
const TurnPerspective = 1000
```

<small>[core/turn.go:144](https://github.com/rohanthewiz/grmob/blob/master/core/turn.go#L144)</small>

## Functions

### func AccentColor

```go
func AccentColor(hex string) StyleProp
```

AccentColor sets the tint of a platform-drawn control: a Switch's on track, a Slider's filled track, a Checkbox's box. It overrides the theme's Primary, which those three use by default. See Style.AccentColor.

<small>[core/style_props.go:203](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L203)</small>

### func AccessibilityControls

```go
func AccessibilityControls(id string) StyleProp
```

AccessibilityControls says which element this control switches, by the AccessibilityID that element was given. It becomes aria-controls on both web targets and is deliberately unread on both natives.

	core.Box(
		core.AccessibilityRole(core.RoleTab),
		core.AccessibilitySelected(core.SelectedWhen(tab == "home")),
		core.AccessibilityID("home-tab"),
		core.AccessibilityControls("app-panel"),
		core.Text("Home"),
	)

It is written verbatim and nothing checks that the target exists: an export is one document at a time and a runtime patch is one element at a time, so neither target can see the whole page at the moment the attribute is written. A reference to an id nothing answers to is inert rather than harmful, which is the same trade aria-description makes. See Style.AccessibilityID for why this is the one relationship the vocabulary carries.

<small>[core/style_props.go:755](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L755)</small>

### func AccessibilityCurrent

```go
func AccessibilityCurrent(kind CurrentKind) StyleProp
```

AccessibilityCurrent says this item is the current one of its set.

	core.Column(core.AccessibilityRole(core.RoleButton),
		core.AccessibilityCurrent(core.CurrentPage), …)

aria-current on both web targets, on any role. Both natives announce it as selected unless AccessibilitySelected is stated. See CurrentKind and Style.AccessibilityCurrent.

<small>[core/style_props.go:666](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L666)</small>

### func AccessibilityExpanded

```go
func AccessibilityExpanded(state ExpandedState) StyleProp
```

AccessibilityExpanded says whether this disclosure is open — the accordion section showing its body, the twisty that has been turned.

	core.Button(title, toggle,
		core.AccessibilityExpanded(core.ExpandedWhen(open.Get())),
	)

Use core.ExpandedWhen to convert the bool the widget already holds. Setting only the open case and leaving the shut one unset is the mistake the three-valued type exists to prevent: a closed disclosure that says nothing is announced as an ordinary button, and "collapsed" is the whole of what invites the press.

Paired with a role that can carry it, as a level and a selection both are — and \*not\* the same list a selection takes. aria-expanded is defined for button, link, listbox, row, columnheader and combobox among the roles this framework carries, which drops option and adds link and listbox. A core.Button needs no role of its own, the node type being one; anything else is dropped by both web targets. See Style.AccessibilityExpanded for the full table, for the dialog-shaped near miss it deliberately does not cover, and for why one native maps this and the other cannot.

<small>[core/style_props.go:635](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L635)</small>

### func AccessibilityHasPopup

```go
func AccessibilityHasPopup(kind PopupKind) StyleProp
```

AccessibilityHasPopup says what activating this control opens.

	comps.Button{Label: "⋯", AccessibilityLabel: "Note actions",
		Style: []core.StyleProp{core.AccessibilityHasPopup(core.PopupDialog)}}

It is the relationship AccessibilityExpanded deliberately does not cover: a trigger that presents a core.Modal is not a disclosure, and says so with this instead. Paired with a role ARIA 1.2 defines the attribute on — button, link, tab, columnheader and combobox among core's — or with a core.Button, whose node type is one; anything else is dropped by both web targets. Neither native reads it. See PopupKind and Style.AccessibilityHasPopup.

<small>[core/style_props.go:652](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L652)</small>

### func AccessibilityHeadingLevel

```go
func AccessibilityHeadingLevel(level int) StyleProp
```

AccessibilityHeadingLevel says how deep a heading sits — 1 for the screen's name, 2 for a section inside it, down to 6.

	core.Box(
		core.AccessibilityRole(core.RoleHeading),
		core.AccessibilityHeadingLevel(2),
		core.Text("March"),
	)

Paired with RoleHeading, never alone: the role says the node is a heading and this says which tier, so a level with no role describes the depth of something that is not a heading and every renderer drops it. The two are separate props rather than one because the tier is genuinely optional — every heading written before this existed is still a correct heading, it just does not say where it sits.

What a level buys is the outline. Without one, a screen with a bar title over a run of section bands announces a flat list of peers, and a reader navigating by heading cannot tell the screen's name from the band inside it. comps.AppBar and comps.GroupedList set 1 and 2 for exactly that pair, so the common case needs no call site at all.

See Style.AccessibilityHeadingLevel for the range rule (out-of-range is dropped, not clamped) and for which of the four renderers can express a level — Compose cannot, and that is stated rather than faked.

<small>[core/style_props.go:546](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L546)</small>

### func AccessibilityHidden

```go
func AccessibilityHidden() StyleProp
```

AccessibilityHidden removes the element (and its subtree) from the accessibility tree — for decorative content a screen reader should skip.

<small>[core/style_props.go:763](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L763)</small>

### func AccessibilityHint

```go
func AccessibilityHint(hint string) StyleProp
```

AccessibilityHint describes the \*result\* of activating the element ("Opens the article"). VoiceOver reads it natively; TalkBack has no hint slot, so the Android renderer appends it to the content description.

<small>[core/style_props.go:494](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L494)</small>

### func AccessibilityID

```go
func AccessibilityID(id string) StyleProp
```

AccessibilityID gives this element a document-global name that another element can point at with AccessibilityControls. It becomes the \`id\` attribute on both web targets and is deliberately unread on both natives.

	core.Box(core.AccessibilityID("app-panel"), core.AccessibilityLabel("Home"), …)

Uniqueness is the caller's, as it is in hand-written HTML, and the "grmob-" prefix is reserved for core.TabView's own wiring. See Style.AccessibilityID for the whole argument — including why this and AccessibilityControls are the only two IDREF props in the vocabulary.

<small>[core/style_props.go:730](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L730)</small>

### func AccessibilityKeyShortcuts

```go
func AccessibilityKeyShortcuts(keys string) StyleProp
```

AccessibilityKeyShortcuts declares the keys that activate this control from elsewhere on the screen, in aria-keyshortcuts spelling.

	comps.Button{Label: "›", Style: []core.StyleProp{
		core.AccessibilityKeyShortcuts("PageDown")}}

A chord holding Control, Alt or Meta ("Control+S") is answered from anywhere on the screen, on the web, Compose and SwiftUI; a bare key ("PageDown") only by a widget that owns it, which today is a grid's PageUp and PageDown on the web. See Style.AccessibilityKeyShortcuts for the table and the reasons.

<small>[core/style_props.go:682](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L682)</small>

### func AccessibilityLabel

```go
func AccessibilityLabel(label string) StyleProp
```

AccessibilityLabel gives screen readers a name for the element (TalkBack contentDescription, VoiceOver label). Set it on anything non-textual a user can perceive or activate — images, icon buttons, tappable rows.

<small>[core/style_props.go:485](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L485)</small>

### func AccessibilityNestingLevel

```go
func AccessibilityNestingLevel(level int) StyleProp
```

AccessibilityNestingLevel says how deep an item sits inside a nested collection — 1 for a top-level item, 2 for one inside it, upward with no ceiling.

	core.Box(
		core.AccessibilityRole(core.RoleListItem),
		core.AccessibilityNestingLevel(2),
		core.Text("Compline"),
	)

Paired with RoleListItem or RoleRow, never alone, and never with RoleHeading — the depth of a heading is AccessibilityHeadingLevel, which is a different question with a different range. Both become aria-level on the web, and which one is read is decided entirely by the role, so the two can never contend for the attribute.

What a depth buys is the shape of the tree. A flattened nested list — every item a sibling of every other — is what a reader gets from a run of divs, and it is also what it gets from a correctly roled list whose items do not say how deep they are: "list, twelve items" for something the eye reads as three groups of four.

Nothing in the framework sets one. Neither DataTable's rows (a flat table) nor any bundled widget nests a collection inside itself, so unlike the heading pair — which comps.AppBar and comps.GroupedList set for every app without a call site — this is a prop an application reaches for when it builds the nesting itself.

See Style.AccessibilityNestingLevel for why this is a second field rather than a widened first one, and for the two natives that cannot express a depth at all.

<small>[core/style_props.go:583](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L583)</small>

### func AccessibilityRole

```go
func AccessibilityRole(role Role) StyleProp
```

AccessibilityRole says what the element is: a heading, a table cell, a search landmark, a tappable Box that is really a button.

	core.Box(core.AccessibilityRole(core.RoleHeading), core.Text("Sermons"))

It is the third question a screen reader asks, after the name (AccessibilityLabel) and the effect (AccessibilityHint), and the one nothing here could answer until it existed — every container exports as a \<div> and announces as text. See core.Role for the vocabulary and for which of the four renderers honors which value.

Roles are not synthesized from node type or from props: a Box with an OnTap is a button only if it says so. Guessing would mean a widget that wraps a tappable row in a tappable card announcing two nested buttons, and the widget is the only layer that knows which one is the control.

<small>[core/style_props.go:515](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L515)</small>

### func AccessibilitySelected

```go
func AccessibilitySelected(state SelectedState) StyleProp
```

AccessibilitySelected says whether this control is on — the applied filter chip, the tab that is showing, the chosen day in a calendar.

	core.Box(
		core.AccessibilityRole(core.RoleTab),
		core.AccessibilitySelected(core.SelectedWhen(i == current)),
		core.Text(label),
	)

Use core.SelectedWhen to convert the bool a widget already holds. Passing core.SelectedOn alone and leaving the other controls unset is the mistake the three-valued type exists to prevent — see SelectedState.

Paired with a role that can carry a state, exactly as a level is: tab, row and columnheader take aria-selected, a button takes aria-pressed, and a state on anything else is dropped by both web targets because ARIA does not define either attribute there. A core.Button needs no role of its own; the node type is one. See Style.AccessibilitySelected for the two-attribute mapping and for why the natives do not scope it the same way.

<small>[core/style_props.go:608](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L608)</small>

### func AccessibilitySelectionFollowsFocus

```go
func AccessibilitySelectionFollowsFocus() StyleProp
```

AccessibilitySelectionFollowsFocus makes a composite widget choose the member the arrow keys land on, by invoking that member's own OnTap.

Set on the container — the listbox or the tablist — not on the members. See Style.AccessibilitySelectionFollowsFocus for when it is right and when it is the wrong thing to ask for.

A no-arg flag rather than a bool, like AccessibilityHidden and unlike Disabled: a caller does not have this in a variable, and there is no case for forcing it back off — a widget that does not want it writes no prop.

<small>[core/style_props.go:779](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L779)</small>

### func AccessibilityValue

```go
func AccessibilityValue(v ValueRange) StyleProp
```

AccessibilityValue says where a valued control sits inside its range — how far an upload has got, which step a wizard is on.

	core.Row(
		core.AccessibilityRole(core.RoleProgressBar),
		core.AccessibilityLabel("Upload"),
		core.AccessibilityValue(core.ValueOf(45, 0, 100)),
		…
	)

Use core.ValueOf to convert the numbers the widget is already holding, and .WithText when the digits are not what a listener wants to hear ("step 3 of 5"). Leaving it unset beside RoleProgressBar is not an omission — it is ARIA's own spelling of an \*indeterminate\* bar, one that is running with no idea how far.

Paired with a role that can carry it, as the level, the selection and the disclosure all are, and with the narrowest list of the four: aria-valuenow and its bounds are defined for six roles and core carries one of them, progressbar. core.Slider is the near miss and is deliberately outside — it exports as \<input type="range">, which states its own range natively.

ValueRange.Text is the half that is not web-only: it reaches Compose's stateDescription and SwiftUI's accessibilityValue, neither of which asks what the node is. See Style.AccessibilityValue for the guard table and core.ValueRange for why the numbers are strings.

<small>[core/style_props.go:714](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L714)</small>

### func Align

```go
func Align(a Alignment) StyleProp
```

<small>[core/style_props.go:219](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L219)</small>

### func AlignItemsProp

```go
func AlignItemsProp(a AlignItems) StyleProp
```

<small>[core/style_props.go:427](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L427)</small>

### func AlignSelf

```go
func AlignSelf(value AlignItems) StyleProp
```

AlignSelf places this child across its Row's or Column's line, in place of the container's AlignItems: CSS align-self, on all four targets. See Style.AlignSelf for how the natives size a child that places or stretches itself.

	core.Text("Terms", core.AlignSelf(core.AlignItemsStart))               // hugs in a stretching Column
	core.Box(core.Width("2px"), core.AlignSelf(core.AlignItemsStretch)) // a rule as tall as its Row

<small>[core/style_props.go:40](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L40)</small>

### func BackfaceHidden

```go
func BackfaceHidden() StyleProp
```

BackfaceHidden stops the node drawing while its RotateY has turned it away from the viewer, which is CSS's backface-visibility: hidden. Two nodes laid on one another (a ZStack's layers) make a card with two faces:

	front := core.Box(core.RotateY(angle), core.BackfaceHidden(), turn, ...)
	back  := core.Box(core.RotateY(angle-180), core.BackfaceHidden(), turn, ...)

Moving angle from 0 to 180 under a Transition turns the front away as the back comes round, and each face disappears at the instant it is edge-on.

#### Its own angle alone

Facing is decided by the node's own RotateY: it is turned away when the cosine of that angle is negative (TurnedAway), so between 90 and 270 degrees, and every 360 after. An ancestor's turn does not count, which is CSS's rule for an element in a flat parent and the only rule the natives can follow, since neither composes 3-D transforms down a tree. Rotate, Scale and MirrorsRTL never change which way a node faces.

#### What a hidden face still does

It is not drawn, and that is all the flag promises. Whether it still takes taps differs (Compose's layer alpha keeps hit-testing, the web's hidden backface and SwiftUI's collapsed projection do not), and every target still reads it to a screen reader. A face that is turned away should say so as well: Inert and AccessibilityHidden, which is what comps.Gallery puts on the face that is not showing.

	CSS       backface-visibility: hidden, with the 3-D transform always
	          written (see RotateY, "Zero")
	Compose   the turn layer's alpha is 0 while TurnedAway
	SwiftUI   GrMobTurn collapses its projection to the centre while turned
	          away

<small>[core/turn.go:236](https://github.com/rohanthewiz/grmob/blob/master/core/turn.go#L236)</small>

### func Background

```go
func Background(w string) StyleProp
```

<small>[core/style_props.go:397](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L397)</small>

### func BackgroundColor

```go
func BackgroundColor(hex string) StyleProp
```

<small>[core/style_props.go:214](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L214)</small>

### func BorderRadius

```go
func BorderRadius(px float64) StyleProp
```

BorderRadius rounds all four corners of the node's own box: its background, its border and its Shadow. It clips nothing the node holds, on any target, as CSS's border-radius does not: a child that reaches a corner, or runs past the box, is drawn whole. Overflow("hidden") is what cuts the content to the curve.

	core.Card(core.BorderRadius(12), core.Padding(0), core.Overflow("hidden"),
		core.ImageWithMode(src, core.ContentModeFill, core.Width("100%")),
	)

Without the Overflow the picture's square corners show past the card's.

Three node types are cut to their corners anyway, because a browser cuts them whatever their Overflow says: an Image (CSS trims a replaced element's picture to its corners, which is how comps.Avatar is round), a CodeEditor and a TextGrid (both web targets make them scroll containers), and a MapView (Leaflet hides its container's overflow). Both natives follow the same list.

One difference is the platform's: on Android a rounded box that takes a tap or long-press still clips, because Compose bounds its ripple by the node's clip and nothing else, and a ripple drawn in a square would show past the corners on every press.

Both natives clipped every rounded box until N-155, and lesson 8.2 showed it: a button running past its Row at 360dp was cut at the demo panel's corner on Android, where a browser draws it whole.

<small>[core/style_props.go:266](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L266)</small>

### func Bottom

```go
func Bottom(v string) StyleProp
```

<small>[core/style_props.go:448](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L448)</small>

### func ColumnGap

```go
func ColumnGap(px float64) StyleProp
```

<small>[core/style_props.go:60](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L60)</small>

### func CornerRadii

```go
func CornerRadii(topLeft, topRight, bottomRight, bottomLeft float64) StyleProp
```

CornerRadii gives each corner its own radius, in CSS's order:

	core.CornerRadii(18, 18, 4, 18)   // a bubble whose tail is bottom-right
	core.CornerRadii(12, 0, 0, 12)    // a range's start, square toward the band

A zero is a square corner. It replaces BorderRadius while any corner is non-zero, and a later BorderRadius replaces it in turn, so the last of the two in an argument list is the shape drawn: the rule every other style prop follows.

Like BorderRadius it shapes the node's own fill, border and shadow and clips nothing the node holds; Overflow("hidden") cuts the content to the corners. See BorderRadius for the node types that are cut anyway.

<small>[core/corners.go:68](https://github.com/rohanthewiz/grmob/blob/master/core/corners.go#L68)</small>

### func Disabled

```go
func Disabled(disabled bool) StyleProp
```

Disabled hands the node to the platform's own disabled state: it stops accepting taps, keystrokes and focus, and screen readers announce it as disabled (Compose \`enabled = false\`, SwiftUI \`.disabled(true)\`, the HTML \`disabled\` attribute). See Style.Disabled for the full contract.

It takes the value rather than being a no-arg flag (unlike AccessibilityHidden) because the caller almost always has a bool in hand — \`core.Disabled(sending.Get())\` — and because passing false is the only way to force a node back to enabled: UseStyle's "a zero value means unset" rule means a Style{Disabled: false} cannot clear a flag already on the target.

<small>[core/style_props.go:795](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L795)</small>

### func Display

```go
func Display(mode DisplayMode) StyleProp
```

<small>[core/style_props.go:225](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L225)</small>

### func FlexBasis

```go
func FlexBasis(value string) StyleProp
```

<small>[core/style_props.go:27](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L27)</small>

### func FlexDir

```go
func FlexDir(dir FlexDirection) StyleProp
```

<small>[core/style_props.go:415](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L415)</small>

### func FlexGrow

```go
func FlexGrow(value float64) StyleProp
```

<small>[core/style_props.go:5](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L5)</small>

### func FlexShrink

```go
func FlexShrink(value float64) StyleProp
```

FlexShrink sets a flex item's shrink factor. Zero means "do not shrink", and it is stored as core.ShrinkNone — see that constant for why this one number cannot use the zero-means-unset convention every other number in Style does.

The mapping lives here rather than in Style.Merge because this is the only door into the field: a caller writes core.FlexShrink(0) and a renderer reads Style.ShrinkFactor(), and nothing in between has to know about the sentinel.

<small>[core/style_props.go:18](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L18)</small>

### func FlexWrap

```go
func FlexWrap(enabled bool) StyleProp
```

<small>[core/style_props.go:45](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L45)</small>

### func FontSize

```go
func FontSize(size float64) StyleProp
```

<small>[core/style_props.go:174](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L174)</small>

### func FontWeight

```go
func FontWeight(weight Weight) StyleProp
```

<small>[core/style_props.go:354](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L354)</small>

### func Gap

```go
func Gap(px float64) StyleProp
```

<small>[core/style_props.go:208](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L208)</small>

### func Glide

```go
func Glide(periodMs int) StyleProp
```

Glide slides the node its own width toward the leading edge every periodMs milliseconds, then starts again from rest, for as long as it is displayed. A negative period runs the slide the other way (from one width away back to rest); zero (the default) holds it still. It is the looping translate to Spin's looping rotation, and it exists so that a tape that moves on its own — comps.StockTicker with Glide set — is driven by the platform's frame clock rather than by patches stepped from Go.

	CSS       animation: grmob-glide <ms>ms linear infinite [reverse], with
	          GlideKeyframes on the individual `translate` property
	Compose   a layout modifier node placing the box in a graphics layer whose
	          translationX follows withInfiniteAnimationFrameMillis
	SwiftUI   TimelineView(.animation) moving the box with the same
	          GeometryEffect Translate uses, the fraction computed from the
	          timeline's date

All three compute the offset from elapsed time modulo the period rather than accumulating per-frame increments, so a dropped frame costs a skipped distance, never a tape that drifts slower than declared.

#### Why the distance is the node's own width

A loop restarts, and a restart is invisible only when the end state draws the same pixels as the start. For a translation that is true at exactly one distance: the node's own extent, with a copy of the node standing beside it. As the first copy leaves by its own width the second arrives where the first began, and at the restart both are back where they started with nothing on screen having moved. So the distance is not a parameter — any other value would be a visible jump every period — and the caller's half of the contract is to lay two identical copies side by side with no gap between them that is not also inside each copy:

	tape := func() core.View {
	    return core.HBox(core.Glide(12000), core.FlexShrink(0), core.Gap(16),
	        core.PaddingLeft(16), quotes...)
	}
	core.HBox(core.Overflow("hidden"), tape(), tape())

FlexShrink(0) is what keeps each copy at its natural width inside the clipping box on every target (SwiftUI floors a pinned child at its base size; Compose measures a Row of nothing but pinned children with no width limit, which is what lets it place the second copy after the first's real width rather than after the clip's), and the leading padding on each copy is the gap between the last quote of one copy and the first of the next. Every child of the clipping box must be pinned for that Compose rule to apply, which the two-copies shape satisfies by construction.

#### Linear, always

No easing, for Spin's reason: an eased pass would slow to a stop at the same point every period, which reads as a stutter, and the seam that linear motion hides becomes a jolt.

#### It replaces Translate on its node

A gliding node's TranslateX and TranslateY are not applied, on any target. CSS cannot add the two without a custom property per axis in the keyframes (an animation on \`translate\` overrides the inline declaration outright), and a fixed shift beside a loop of one's own width has no use that a wrapper node does not serve. The rule is stated rather than left to CSS's cascade so that the natives, which could add them, do the same thing.

#### Leading, not left

A positive period moves toward the leading edge — the direction a ticker reads, right to left in a left-to-right layout and the reverse under RTL — and a negative one toward the trailing edge. The natives mirror by themselves (a layer's translationX is negated under RTL in the Compose node; SwiftUI mirrors a GeometryEffect), and the web multiplies by --grmob-inline as Translate does, so a gliding node also brings TranslateDirectionCSS onto the page.

#### What it costs

Nothing crosses the bridge after the style that declares it, exactly as with Spin, and a node with Display none draws no frames.

#### Reduced motion: it stops

The opposite of Spin's rule, and for the setting's own reason: content sliding across the screen is the motion a reduce-motion setting exists to remove, and a tape's movement is a convenience rather than its message (the quotes are all there, at rest). Under the setting a gliding node stands at rest, which is where its first copy is, and it resumes when the setting is turned off; the setting is read live on every target.

	CSS       GlideKeyframes declares the name a second time under
	          prefers-reduced-motion with both ends at rest
	Compose   the frame loop reads the MotionDurationScale of its coroutine
	          context, which "Remove animations" sets to 0, and holds at rest
	SwiftUI   @Environment(\.accessibilityReduceMotion) holds the fraction at 0

A tape at rest shows only as much as fits, so a caller that glides should still give the reader a way to see the rest — the stepping form of comps.StockTicker pans under the finger, which is why it is the default. Content that moves by itself for more than five seconds also needs a way to stop it (WCAG 2.2.2); Glide(0) rests the node, and the caller owns that switch.

<small>[core/animation.go:313](https://github.com/rohanthewiz/grmob/blob/master/core/animation.go#L313)</small>

### func Height

```go
func Height(w string) StyleProp
```

<small>[core/style_props.go:387](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L387)</small>

### func Inert

```go
func Inert(inert bool) StyleProp
```

Inert takes the node and everything inside it out of reach on the web: out of the tab order, out of pointer events and out of the accessibility tree (the HTML \`inert\` attribute). On Compose it takes the subtree out of the keyboard's focus traversal. On iOS its text controls refuse focus and the keyboard, which are what an iPad keyboard's Tab reaches. See Style.Inert for why it is a flag of its own and for what each native does.

	core.Box(core.Inert(drawerOpen), screen)

A bool for Disabled's reason: passing false is the only way to clear a flag UseStyle has already put on the target.

<small>[core/style_props.go:812](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L812)</small>

### func Justify

```go
func Justify(j JustifyContent) StyleProp
```

<small>[core/style_props.go:421](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L421)</small>

### func Left

```go
func Left(v string) StyleProp
```

<small>[core/style_props.go:454](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L454)</small>

### func LinearGradient

```go
func LinearGradient(x, y, z string) string
```

<small>[core/style_props.go:403](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L403)</small>

### func Margin

```go
func Margin(all int) StyleProp
```

<small>[core/style_props.go:407](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L407)</small>

### func MarginBottom

```go
func MarginBottom(px int) StyleProp
```

MarginBottom sets the bottom margin alone. A zero clears.

This is the stacking prop: the gap under one item in a run that a parent's Gap does not describe, which is what examples/chat's message bubble wanted.

	core.Box(core.MarginBottom(8), bubble)

<small>[core/margin_sides.go:80](https://github.com/rohanthewiz/grmob/blob/master/core/margin_sides.go#L80)</small>

### func MarginHorizontal

```go
func MarginHorizontal(px int) StyleProp
```

MarginHorizontal sets the left and right margins.

This is the inset prop: a rule that stops short of the screen edge, which is what comps.Separator's Inset wanted.

	core.Box(core.MarginHorizontal(16), rule)

It writes the explicit sides as well as the shorthand, for the reason given on PaddingHorizontal.

<small>[core/margin_sides.go:114](https://github.com/rohanthewiz/grmob/blob/master/core/margin_sides.go#L114)</small>

### func MarginLeft

```go
func MarginLeft(px int) StyleProp
```

MarginLeft sets the left margin alone. A zero clears. Left is the leading side, the right edge under RTL (see EdgeInsets).

<small>[core/margin_sides.go:89](https://github.com/rohanthewiz/grmob/blob/master/core/margin_sides.go#L89)</small>

### func MarginRight

```go
func MarginRight(px int) StyleProp
```

MarginRight sets the right margin alone. A zero clears. Right is the trailing side, the left edge under RTL (see EdgeInsets).

<small>[core/margin_sides.go:98](https://github.com/rohanthewiz/grmob/blob/master/core/margin_sides.go#L98)</small>

### func MarginTop

```go
func MarginTop(px int) StyleProp
```

MarginTop sets the top margin alone, leaving the other three as they were. A zero clears whatever a theme or an earlier prop supplied.

<small>[core/margin_sides.go:67](https://github.com/rohanthewiz/grmob/blob/master/core/margin_sides.go#L67)</small>

### func MarginVertical

```go
func MarginVertical(px int) StyleProp
```

MarginVertical sets the top and bottom margins. Writes the explicit sides as well as the shorthand, for the reason given on PaddingHorizontal.

<small>[core/margin_sides.go:124](https://github.com/rohanthewiz/grmob/blob/master/core/margin_sides.go#L124)</small>

### func MaxHeight

```go
func MaxHeight(w string) StyleProp
```

<small>[core/style_props.go:392](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L392)</small>

### func MaxLines

```go
func MaxLines(n int) StyleProp
```

MaxLines caps a Text at n lines and ends the last one with an ellipsis ("…") where the text is cut; n ≤ 0 removes the cap. It is the one portable way to keep a label to its box: WhiteSpace("nowrap") is web-only, and without a cap a label wider than a flex slot widens the slot.

	CSS (both web targets)
	  n = 1   white-space:nowrap; overflow:hidden; text-overflow:ellipsis
	  n > 1   display:-webkit-box; -webkit-box-orient:vertical;
	          -webkit-line-clamp:n; overflow:hidden
	Compose   Text(maxLines = n, overflow = TextOverflow.Ellipsis)
	SwiftUI   .lineLimit(n).truncationMode(.tail)

One line uses the nowrap spelling rather than line-clamp:1 because a clamp only cuts between lines: a single word wider than the box would overflow it uncut, where nowrap + ellipsis cuts inside the word as the natives do.

#### The minimum it leaves a flex item

A capped Text can be squeezed to nothing on every target, which is what lets it sit in a weighted slot without widening it. On the web that falls out of overflow:hidden (CSS's automatic minimum of a box that clips is 0); Compose's weighted children take the width they are given and truncate in it; and iOS's min-content floor (GrMobMinContent) floors a capped Text at 0 to match the web rather than at its widest word.

Only Text reads it. The web targets write the declarations on any node, as they do every CSS-shaped field, but the natives apply it to Text alone.

<small>[core/style_props.go:150](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L150)</small>

### func MaxWidth

```go
func MaxWidth(w string) StyleProp
```

MaxWidth caps a node's width: CSS \`max-width\`, honoured on all four targets.

The value is a dimension string: "320px" (or a bare number, in points on the natives), a percentage of the width the parent offers, or "" / "none" for no cap. The cap limits the painted box, padding included, and never the margin around it. It never grows a box — a label narrower than its cap keeps its own width — and it wins over a wider Width: Width("600px") with MaxWidth("520px") draws 520.

A stretched child of a Column (the default for most children) fills the column up to the cap and sits at the start of the line, as in a browser; centre it with the parent's AlignItems. The web targets pass the string through verbatim, so units the natives do not read ("vw", "em") cap only there. One case differs on the natives: a FlexGrow child of a Row whose cap binds keeps its share of the row and leaves the rest empty, where CSS hands the remainder to the other growers.

<small>[core/style_props.go:382](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L382)</small>

### func MinHeight

```go
func MinHeight(value string) StyleProp
```

<small>[core/style_props.go:71](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L71)</small>

### func MinWidth

```go
func MinWidth(value string) StyleProp
```

<small>[core/style_props.go:65](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L65)</small>

### func MirrorsRTL

```go
func MirrorsRTL() StyleProp
```

MirrorsRTL reflects the node about its own vertical centre line when the layout is right-to-left, so a directional glyph points the way the reading goes. In a left-to-right layout it does nothing.

	core.Text("▸", core.MirrorsRTL()) // ▸ in English, ◂ in Arabic

#### Why a Text has to be told

Everything a layout arranges mirrors by itself under RTL: a Row runs from the right, padding's leading side swaps, Translate's x flips. The glyphs inside a Text do not, because a text engine decides each character's shape and it only flips the characters Unicode marks Bidi\_Mirrored. Those are the paired punctuation marks: ( ) \[ ] « » ‹ › and their kin, which draw as their partner in a right-to-left paragraph on every host. The filled triangles are not on that list, and neither are the arrows: "▸" (U+25B8) and "→" (U+2192) point right in an Arabic paragraph as in an English one. So a disclosure chevron pointed against the reading direction on all three hosts (N-098), and nothing in the Text API could turn it round.

#### Opt-in, and what it must not go on

Off by default, for CanvasMirrorsRTL's reason and the platforms': Android's drawables mirror only when marked autoMirrored, SwiftUI's views only under flipsForRightToLeftLayoutDirection. Most things must not mirror:

  - Words. A reflected word is unreadable. This is for a glyph that is an icon, never for a label.
  - A Bidi\_Mirrored character (‹ › « » and the brackets). The text engine has already drawn it as its partner, and a second reflection turns it back: AppBar's default "‹" back glyph is right without this, and wrong with it.
  - What points at the physical world or at time: a play ▶ (media controls keep their direction in every locale, on both platforms' guidelines), a clock face, a check mark, a compass rose.

#### What it reflects, and in what order

The node's painted box, the way Rotate turns it: background, border, content and touch target together, about the box's centre. The box keeps its size and place, so nothing around it moves, and a tap lands on the same box it would have.

The order against the other paint transforms is fixed and the same on every target, from the outside in:

	Translate   moves the box, as before (its x is already leading-relative)
	Spin        turns the reflected picture, clockwise as it was asked
	MirrorsRTL  reflects
	Rotate      turns the node before it is reflected

Rotate goes inside for the case a disclosure would animate: a "▸" turned 90° to point down while open must still point down under RTL, and it does only when the turn is applied first (a reflection of "▾" is "▾"). The other order would point an open chevron up.

#### On a Canvas

A Canvas carries its own reflection, CanvasMirrorsRTL, which also reflects taps back into the drawing's frame and keeps its CanvasText readable. So core.Canvas turns this into that and clears the field: one name works on any node, and a canvas never gets the cruder reflection of its whole box.

#### What each target does with it

	htmlout     transform: scale(var(--grmob-inline, 1), 1) [rotate(Ndeg)]
	WASM        the same declaration; --grmob-inline is -1 under dir="rtl"
	            through core.TranslateDirectionCSS, which either web target
	            adds when a node mirrors, so a direction change reflects the
	            node with no patch
	Compose     a graphics layer with scaleX = -1, placed only when the
	            node's layoutDirection is Rtl
	SwiftUI     .flipsForRightToLeftLayoutDirection(true), which SwiftUI
	            applies only under layoutDirection .rightToLeft

On the web the reflection is a transform function inside Rotate's own \`transform\` declaration rather than the individual \`scale\` property. That keeps it out of the way of CanvasMirrorsRTL, which owns \`scale\` on an \<svg>, and the function order in the list is the composition order above. A CSS transform does not apply to an inline box; every GrMob container is a flex or grid container, so a Text is always laid out as one of its items, which is a block box, exactly as it is for Rotate.

Merges one way under UseStyle, like AccessibilityHidden: a role style can make a node mirror and cannot make it stop.

<small>[core/mirror.go:87](https://github.com/rohanthewiz/grmob/blob/master/core/mirror.go#L87)</small>

### func Opacity

```go
func Opacity(alpha float64) StyleProp
```

Opacity sets how opaque the node and everything inside it is drawn: 1 is fully opaque (and what an unset node is), 0 is fully transparent, 0.4 lets 60% of what is behind the node show through.

	core.Opacity(0.4)                                   // dimmed
	core.Opacity(0), core.Transition(200, core.EaseOut) // fades out

#### Group opacity, on every target

The node is composited as one picture and that picture is faded, which is what CSS's \`opacity\` means: a child overlapping its parent's fill does not show the fill through itself. Compose's Modifier.alpha and SwiftUI's .opacity are both layer alphas of the same kind. This is the difference from an alpha byte in Background or TextColor, which fades one paint and lets overlapping paints add up.

It multiplies down the tree, as layers do: a 0.5 child of a 0.5 parent is drawn at 0.25, and no child can be more opaque than its parent.

#### Paint only

The box keeps its size and its place, like Rotate and Translate, so fading a node never reflows its siblings. A faded node also keeps its semantics: a screen reader still reads a node at Opacity(0), and on the web and Compose it still takes taps. SwiftUI alone stops hit-testing a view at exactly zero, so do not lean on either behaviour. A node that should be out of reach says so: Display(DisplayNone) or DisplayHidden, Inert, or AccessibilityHidden, alongside the fade.

#### Under a Transition

Opacity is animatable everywhere, which is what it was added for: a fade is the one motion a background-colour ease cannot stand in for when the thing fading is text, an image or a whole subtree.

	CSS       the transition the node declares covers `opacity` with the rest
	Compose   animatedStyle (Renderer.kt) eases the alpha by hand, beside the
	          background and the translation
	SwiftUI   the node's one .animation(value: style) covers it

Under reduced motion it snaps with everything else; see core.Transition.

#### The values at the edges

The argument is clamped to \[0, 1], as CSS clamps it. Zero is stored as OpacityClear (see that constant for why), 1 is stored as 1 so that a later Opacity(1), or a merged style carrying one, can bring a dimmed node back to opaque: the clear that Rotate's merge cannot do, this one can. NaN is stored as unset, which is opaque.

<small>[core/opacity.go:93](https://github.com/rohanthewiz/grmob/blob/master/core/opacity.go#L93)</small>

### func Overflow

```go
func Overflow(value string) StyleProp
```

Overflow says what happens to content that does not fit the node's box: "visible" (the default, the same as saying nothing), "hidden", "scroll" or "auto", CSS's words.

"hidden" clips, on every target: to the box, or to its rounded corners when it has a BorderRadius or CornerRadii. It is the only way to ask for the clip, since a radius alone rounds the box's own paint and nothing it holds (see BorderRadius). A Drawer keeps its shut panel from drawing beside it with it, and comps.Gallery cuts its pictures to a card's corners.

"scroll" and "auto" make the box scroll on the web. The natives scroll through Scroll and List instead, so there they only clip a rounded box to its curve, as a browser's scroll container does, and leave a square one alone.

A box that is not "visible" has no automatic minimum size as a flex item, as CSS specifies: a squeezed Row or Column can shrink it below its content. The web does this by CSS; both natives' Row floors read Overflow for it (N-163), and iOS's Column floor does too. That is what a clipped strip wants, and the reason not to spend "hidden" on a box only to round its corners when nothing reaches them.

<small>[core/style_props.go:98](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L98)</small>

### func Padding

```go
func Padding(all int) StyleProp
```

<small>[core/style_props.go:231](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L231)</small>

### func PaddingBottom

```go
func PaddingBottom(px int) StyleProp
```

PaddingBottom sets the bottom inset alone. A zero clears.

<small>[core/padding_sides.go:143](https://github.com/rohanthewiz/grmob/blob/master/core/padding_sides.go#L143)</small>

### func PaddingLeft

```go
func PaddingLeft(px int) StyleProp
```

PaddingLeft sets the left inset alone. A zero clears.

Left is the leading side: under a right-to-left layout it is the right edge, on every target (see EdgeInsets).

This is the indent prop: a nested row states its own depth without having to restate the three sides its theme container already got right.

	core.Row(core.PaddingLeft(16*depth), ...)

<small>[core/padding_sides.go:159](https://github.com/rohanthewiz/grmob/blob/master/core/padding_sides.go#L159)</small>

### func PaddingRight

```go
func PaddingRight(px int) StyleProp
```

PaddingRight sets the right inset alone. A zero clears. Right is the trailing side, the left edge under RTL (see EdgeInsets).

<small>[core/padding_sides.go:168](https://github.com/rohanthewiz/grmob/blob/master/core/padding_sides.go#L168)</small>

### func PaddingTop

```go
func PaddingTop(px int) StyleProp
```

PaddingTop sets the top inset alone, leaving the other three as they were. A zero clears whatever the theme or an earlier prop supplied.

<small>[core/padding_sides.go:135](https://github.com/rohanthewiz/grmob/blob/master/core/padding_sides.go#L135)</small>

### func PaddingVertical

```go
func PaddingVertical(px int) StyleProp
```

PaddingVertical sets the top and bottom insets. Writes the explicit sides as well as the shorthand, for the reason given on PaddingHorizontal.

<small>[core/style_props.go:474](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L474)</small>

### func Responsive

```go
func Responsive(breakpoint string, style Style) StyleProp
```

Responsive registers a style variant under a named key in PseudoStates (":hover", ":focus", or a breakpoint name).

The entry is written into a fresh map rather than into whatever map the target already holds. A Style is copied by assignment throughout the framework — containerNode starts each node from a shallow copy of the theme's component Style — so the target's map may well be the theme's own. Writing into it in place would edit the theme for every render afterwards.

<small>[core/style_props.go:164](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L164)</small>

### func Right

```go
func Right(v string) StyleProp
```

<small>[core/style_props.go:460](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L460)</small>

### func Rotate

```go
func Rotate(deg float64) StyleProp
```

Rotate turns the node clockwise by deg degrees about its own centre, without disturbing the layout around it. See Style.Rotate for what each renderer maps it onto and why the angle is not normalised.

Unlike UseStyle, this setter can force zero: Rotate(0) writes the field, which is how a caller clears an angle a theme or role style supplied.

<small>[core/style_props.go:287](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L287)</small>

### func RotateY

```go
func RotateY(deg float64) StyleProp
```

RotateY turns the node by deg degrees about its own vertical centre line, in perspective: at 0 it faces the viewer, at 90 it is edge-on and draws nothing, at 180 it shows its back. A positive angle sends the trailing edge away from the viewer and brings the leading edge toward them.

	core.RotateY(180), core.BackfaceHidden(), core.Transition(450, core.EaseOut)

#### Leading, not left

The direction follows the layout, as Translate's x does: under RTL a positive angle sends the left edge away, so a card that turns "forward" turns toward the reading direction in either language. On the web the angle is multiplied by --grmob-inline (core.TranslateDirectionCSS); SwiftUI mirrors a GeometryEffect under RTL by itself; Compose negates the layer's angle where the MeasureScope says the layout is right to left.

#### Paint, not layout

Like Rotate: the box keeps its size and place, its siblings never reflow, and a parent's Overflow("hidden") clips the near edge where it grows past the box. The turn is about the box's own centre, through TurnPerspective, and composes with the other transforms in the order turn.go's header gives (inside Spin and Translate, outside MirrorsRTL, Rotate and Scale).

	CSS       perspective(1000px) rotateY(calc(var(--grmob-inline, 1) * Ndeg))
	Compose   a graphics layer's rotationY, in a layout modifier node that
	          reads the layout direction (TurnNode)
	SwiftUI   a GeometryEffect whose ProjectionTransform is CSS's matrix

All three hit-test the turned box where it is drawn.

#### Under a Transition

The angle is eased, not the matrix, on every target: CSS interpolates rotateY() functions pairwise, Compose's animatedStyle eases the float, and GrMobTurn's animatableData is the angle. So 0 → 180 sweeps through 90, and 350 → 10 sweeps 340 degrees back, Rotate's winding rule. Under reduced motion it snaps, with everything core.Transition eases.

#### Zero, and why a turning face should also hide its back

RotateY(0) writes no turn on the web, so an unturned node is not made a containing block for its fixed-position descendants. That costs a turn to or from zero its constant perspective there: CSS interpolates "perspective(1000px) rotateY(180deg)" to \`none\` through an identity perspective, so the visible half of the turn flattens. BackfaceHidden keeps the 3-D form written at every angle, zero included, which is one more reason a card's faces carry it. A single node that turns to or from zero with its back showing (a coin) should rest at 360 instead.

Unlike UseStyle, this setter can force zero: RotateY(0) writes the field.

<small>[core/turn.go:197](https://github.com/rohanthewiz/grmob/blob/master/core/turn.go#L197)</small>

### func RowGap

```go
func RowGap(px float64) StyleProp
```

<small>[core/style_props.go:54](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L54)</small>

### func Scale

```go
func Scale(factor float64) StyleProp
```

Scale magnifies the node's painted box by factor about its own centre, on both axes alike: 2 draws it twice the size, 0.5 half, 1 as it was.

	core.Scale(1.6), core.Transition(300, core.EaseOut) // zooms in place
	core.Scale(0), core.Transition(200, core.EaseIn)    // shrinks away

#### Paint, not layout

The box keeps the size and place it laid out with, so a scaled node never reflows its siblings: it draws over them when it grows, and a parent with Overflow("hidden") clips what spills, which is how a zoom stays inside its frame. The touch target scales with the pixels on every target, and so does everything the box paints: its shadow, border, corner radius and text.

	CSS       scale(N), last in the transform list
	Compose   Modifier.scale(N), a graphics layer about the layout centre
	SwiftUI   the scale part of GrMobTurn's projection, about the centre

#### One factor

Uniform, because a zoom is what it was added for and the one case a per-axis scale serves that nothing else does (squashing a box flat to fake a card flip) is RotateY's job now. A second axis would be a second field on every renderer for no consumer.

#### The values at the edges

Negative factors and zero are stored as ScaleNone, a box shrunk to nothing; 1 is stored as 1, so a later Scale(1) or a merged style carrying one brings a zoomed node back. NaN and the infinities are stored as unset, which draws at 1. There is no upper clamp: a factor that blows the box past the screen is the caller's to choose, and the parent's Overflow is what bounds it.

<small>[core/turn.go:83](https://github.com/rohanthewiz/grmob/blob/master/core/turn.go#L83)</small>

### func Shadow

```go
func Shadow(elevation float64) StyleProp
```

<small>[core/style_props.go:275](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L275)</small>

### func Spin

```go
func Spin(periodMs int) StyleProp
```

Spin turns the node one full revolution every periodMs milliseconds, round and round, for as long as it is displayed. A negative period turns it anticlockwise; zero (the default) holds it still. It is the looping counterpart of Transition, and it exists so that a continuously moving widget — the comps.Spinner ring — is driven by the platform's frame clock rather than by state changes stepped from Go.

	CSS       animation: grmob-spin <ms>ms linear infinite [reverse], with
	          SpinKeyframes on the individual `rotate` property
	Compose   a layout modifier node placing the box in a graphics layer whose
	          rotationZ follows withInfiniteAnimationFrameMillis
	SwiftUI   TimelineView(.animation) turning the box with .rotationEffect,
	          the angle computed from the timeline's date

All three compute the angle from elapsed time modulo the period rather than accumulating per-frame increments, so a dropped frame costs a skipped angle, never a spinner that drifts slower than declared.

#### Why a spin and not a general looping transition

Transition animates \*between\* two values, and the patch supplies both ends: the old style and the new one. A loop has no second patch to supply the other end, so a general loop would need vocabulary of its own — a from-style, a to-style, a repeat count, a direction — mapped onto three animation systems that do not agree on what repeating an arbitrary property means (Compose's infiniteRepeatable is per animated value, SwiftUI's repeatForever rides a transaction, CSS keyframes are a named rule). Rotation is a property whose cycle closes on its own: 360 degrees draws exactly what 0 does, so the restart is invisible and the loop needs no second endpoint and no alternate-direction mode.

Glide is the one other loop core has, and it is narrow for the same reason: a translation closes its cycle at exactly one distance, the node's own width, and only when a copy of the node stands beside it (see Glide). A pulse or a shimmer, whose cycles close only by reversing, would still need the general form, and until one is asked for the two narrow props are what all three targets implement identically.

#### Linear, always

There is no easing parameter. An eased revolution slows to a stop at the same angle every turn, which reads as a stutter rather than a spin, and the restart seam that is invisible under linear motion becomes a visible jolt. The period is the only knob.

#### Composition with Rotate

Spin is added to Rotate, not substituted for it. Both turn the box about its own centre, and rotations about one point commute, so each target applies them as two layers and draws the same pixels whichever is outermost.

#### What it costs

Nothing crosses the bridge after the style that declares it: no patches and no render passes. A node with Display none is not composed on either native and runs no CSS animation on the web, so a hidden spinning node draws no frames either.

#### Reduced motion: it keeps turning

A spin is not stopped or slowed when the platform's reduce-motion setting is on, on any target, while a Transition under the same setting snaps (see Transition). The choice, and what it was weighed against:

  - What a spin says. comps.Spinner is the one consumer, and its motion is the message: "still working". A ring frozen at an angle reads as a hung screen or as decoration, and nothing else on the widget says busy. WCAG 2.3.3 (Animation from Interactions) exempts motion that is essential to the information conveyed; an activity indicator is the textbook case of that.
  - What the setting is for. Reduce motion targets vestibular triggers: content sliding across the screen, zooms, parallax, large surfaces moving. A small glyph turning in place is none of those.
  - What the platforms do with their own spinner. UIActivityIndicatorView and SwiftUI's ProgressView keep spinning under Reduce Motion. The web has no built-in spinner, and Bootstrap's slows rather than stops. Android's indeterminate ProgressBar does freeze under "Remove animations", but that switch removes every animator in the system, including the ones apps rely on to show progress, and a frozen ring is the known cost of it rather than a design.
  - Why not slow it. A slower period is the web-library compromise, but the factor would be invented (twice? four times?), it would need a runtime read of the setting on Compose, where the loop is not a scaled animation, and a slow spin is still a spin to anyone it bothers.

So the frame loops stay as they are: Compose's withInfiniteAnimationFrameMillis does not read the animator duration scale, SwiftUI's TimelineView does not read the environment, and ReducedMotionCSS touches \`transition\` only, never \`animation\`. A caller for whom the motion is decoration rather than a status should not use Spin for it.

<small>[core/animation.go:209](https://github.com/rohanthewiz/grmob/blob/master/core/animation.go#L209)</small>

### func TextColor

```go
func TextColor(hex string) StyleProp
```

TextColor sets the ink of a Text. On a container it is also the ink of every Text inside it that states none, on every target, the way CSS's \`color\` is inherited:

	Web      the `color` property, which the browser inherits
	Android  LocalContentColor for the subtree, which Material's Text falls
	         back to (RenderNode)
	iOS      the subtree's foreground style, which a Text's `.primary`
	         resolves against (grMobInk)

The natives used to leave an unstyled Text in their own default ink (Material's black, SwiftUI's system primary) whatever its container said, so a page that set its ink once at the root read on the web and not on a phone.

<small>[core/style_props.go:194](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L194)</small>

### func Transition

```go
func Transition(durationMs int, easing Easing) StyleProp
```

Transition declares that changes to this node's animatable properties — background color, opacity, size, padding, list placement — should animate over the given duration instead of snapping. This is the "declare in Go, drive natively" model: Go only ships the declaration in the style; each frame of the animation is produced by the platform's animation system (Compose, SwiftUI, CSS transitions), never by patches over the bridge.

The canonical serialized form is "\<ms>ms \<easing>" (e.g. "250ms ease-in-out"), which the native parsers read; they also tolerate the CSS longhand ("all 0.3s ease") for styles written by hand.

#### Reduced motion

When the platform's reduce-motion setting is on, a Transition snaps: the change lands on the next frame, exactly as it would with no Transition declared. The setting is read by each target rather than passed from Go, so turning it on mid-session applies to the next change without a render.

	CSS       ReducedMotionCSS: under prefers-reduced-motion: reduce, any
	          element whose inline style declares a transition gets
	          transition: none !important
	Compose   nothing to add: Android's "Remove animations" sets the
	          animator duration scale to 0, which Compose's frame clock
	          already reads (MotionDurationScale), and a tween under scale 0
	          plays straight to its end value
	SwiftUI   @Environment(\.accessibilityReduceMotion) swaps the node's
	          Animation for nil

All properties snap, colour included, rather than only the ones that move (size, placement, a translation). A colour fade is not the motion the setting is about, and the web could keep it, but SwiftUI's Animation is scoped to a value and not to a property, so keeping fades there means splitting the box chain into per-property animations. One rule that every target implements the same way beats a finer one that holds on two.

<small>[core/animation.go:56](https://github.com/rohanthewiz/grmob/blob/master/core/animation.go#L56)</small>

### func Translate

```go
func Translate(x, y string) StyleProp
```

Translate shifts the node's painted box by x along the inline axis and y down the block axis, without disturbing the layout around it. Its purpose is motion: paired with core.Transition, changing it slides a node, which is how comps.Drawer brings its panel in from the edge.

	core.Box(core.Transition(250, core.EaseOut), core.Translate("-100%", ""))

Each axis takes "Npx", a bare number (the same px), or "N%" of the node's own box on that axis, so "-100%" moves a panel exactly its own width whatever that width is. "" or any zero leaves the axis where it is; any other form is ignored on all four targets alike.

#### Paint, not layout

Like Rotate, the box keeps the size and place it laid out with and its siblings never reflow; only the pixels, and the touch target with them, move. A node translated out of its parent overflows it and is clipped by the parent's Overflow("hidden"), which both natives read for exactly this.

	CSS       translate: calc(var(--grmob-inline, 1) * x) y
	Compose   a layout modifier placing the box at placeRelative(x, y)
	SwiftUI   a GeometryEffect whose translation is resolved against the
	          view's own size

All three hit-test the moved box where it is drawn. The CSS property is the individual \`translate\`, not \`transform\`, so it composes with Rotate's transform and Spin's \`rotate\` in CSS's fixed order: translate outermost. The natives apply it outside both rotations for the same result.

#### Leading, not left

A positive x moves toward the trailing edge: right in a left-to-right layout, left in a right-to-left one. That is the natives' own rule (Compose's placeRelative mirrors, and SwiftUI mirrors a GeometryEffect's translation under RTL, measured with ImageRenderer), and it is what a widget wants: a drawer on the leading edge hides at "-100%" in both directions. CSS translate is physical, so both web targets multiply x by --grmob-inline, a custom property TranslateDirectionCSS sets to -1 under dir="rtl". Without the rule on the page the multiplier falls back to 1, which is right for every left-to-right document. y has no such question.

Zero on both axes writes no declaration on the web, so an untranslated node never becomes a containing block for its fixed-position descendants, and a transition to zero still animates, because CSS interpolates to none.

<small>[core/style_props.go:337](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L337)</small>

### func WhiteSpace

```go
func WhiteSpace(value string) StyleProp
```

WhiteSpace controls how runs of spaces and line breaks in a Text are treated: "nowrap" keeps a line whole and lets the container scroll or clip it, "pre" additionally preserves the literal spacing, "normal" is the default wrapping behavior.

Style.WhiteSpace has been carried to both web targets since it was added, but nothing could set it — this is the missing constructor, not a new capability. It matters most for text whose columns mean something (code listings, tabular output), where wrapping restarts the continuation at column zero and makes the indentation actively misleading.

It is a no-op on the natives, which have no equivalent knob: SwiftUI and Compose wrap by line-break policy rather than by a CSS-style property.

<small>[core/style_props.go:117](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L117)</small>

### func Width

```go
func Width(w string) StyleProp
```

<small>[core/style_props.go:360](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L360)</small>

### func ZIndex

```go
func ZIndex(v int) StyleProp
```

<small>[core/style_props.go:466](https://github.com/rohanthewiz/grmob/blob/master/core/style_props.go#L466)</small>

## Types

### type Corners

```go
type Corners struct {
	TopLeft     float64 `json:",omitzero"`
	TopRight    float64 `json:",omitzero"`
	BottomRight float64 `json:",omitzero"`
	BottomLeft  float64 `json:",omitzero"`
}
```

Corners is a radius per corner, in points, in CSS's order: top-left, top-right, bottom-right, bottom-left.

#### Why per corner, and why physical

Style had one BorderRadius, and two widgets documented what that cost:

	DateRangePicker   a range endpoint is rounded on the outside and square
	                  where it meets the band, so a rounded endpoint beside a
	                  square band left a notch at every join
	MessageBubble     a tail is one corner sharper than the other three,
	                  pointing at the sender

Both are shapes, not decorations: one box with four radii, which every target draws natively (CSS border-radius with four values, Compose's AbsoluteRoundedCornerShape, SwiftUI's UnevenRoundedRectangle).

The corners are physical, as CSS's border-radius is, and not start/end. Both callers mean a side of the screen: a band runs left to right through the week, and a bubble's tail points at where its sender's bubbles line up. A caller that wants a logical corner mirrors the value itself for a right-to-left layout. SwiftUI names its corners by leading and trailing, so that renderer swaps them back under a right-to-left layout direction.

<small>[core/corners.go:26](https://github.com/rohanthewiz/grmob/blob/master/core/corners.go#L26)</small>

#### func (Corners) Set

```go
func (c Corners) Set() bool
```

Set reports whether any corner is non-zero. A zero Corners is "not stated" and leaves BorderRadius in charge; four square corners are BorderRadius(0), which already says so.

<small>[core/corners.go:36](https://github.com/rohanthewiz/grmob/blob/master/core/corners.go#L36)</small>

### type Easing

```go
type Easing string
```

Easing names the timing curve of a transition. The values are the CSS keywords — the Style.Transition field predates the native renderers and is CSS-shaped, so the DSL keeps that vocabulary and each renderer maps it onto its own curve type (Compose CubicBezierEasing, SwiftUI Animation). The cubic-bezier control points the CSS spec defines for each keyword are what the native mappings reproduce, so one Go declaration animates identically on Android, iOS, and the web backends.

<small>[core/animation.go:12](https://github.com/rohanthewiz/grmob/blob/master/core/animation.go#L12)</small>

```go
const (
	EaseLinear Easing = "linear"
	Ease       Easing = "ease"
	EaseIn     Easing = "ease-in"
	EaseOut    Easing = "ease-out"
	EaseInOut  Easing = "ease-in-out"
)
```

