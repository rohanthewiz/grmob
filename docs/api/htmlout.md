# Package htmlout

```go
import "github.com/rohanthewiz/grmob/htmlout"
```

Package htmlout exports a rendered core.Node tree as a standalone HTML document. It is the demo/inspection path (the example apps print its output); the WASM runtime does not consume it, so readability is favored over compactness.

## Index

- [Constants](#constants) — `ChartTableStyle`, `MirrorTransform`, `OverlayChassis`, `OverlayChildDecl`
- [`func AlignFallbackAxes`](#func-alignfallbackaxes)
- [`func AlignFallbackAxisFor`](#func-alignfallbackaxisfor)
- [`func AlignFallbackTypes`](#func-alignfallbacktypes)
- [`func AriaOrientationDefaults`](#func-ariaorientationdefaults)
- [`func AriaOrientationFor`](#func-ariaorientationfor)
- [`func BorderResetTypes`](#func-borderresettypes)
- [`func CanvasClip`](#func-canvasclip)
- [`func CanvasClipID`](#func-canvasclipid)
- [`func CanvasGradient`](#func-canvasgradient)
- [`func CanvasGradientID`](#func-canvasgradientid)
- [`func CanvasMirrorScale`](#func-canvasmirrorscale)
- [`func CanvasShapeAttrs`](#func-canvasshapeattrs)
- [`func CanvasStrokeGradient`](#func-canvasstrokegradient)
- [`func CanvasStrokeGradientID`](#func-canvasstrokegradientid)
- [`func CanvasTextAttrs`](#func-canvastextattrs)
- [`func CanvasTextContainment`](#func-canvastextcontainment)
- [`func CanvasTextFallbackProps`](#func-canvastextfallbackprops)
- [`func CarriesOwnRole`](#func-carriesownrole)
- [`func ChartDataOf`](#func-chartdataof)
- [`func ChartTableRows`](#func-charttablerows)
- [`func CrossAxisAlignFor`](#func-crossaxisalignfor)
- [`func CrossAxisAligns`](#func-crossaxisaligns)
- [`func EdgeCSS`](#func-edgecss)
- [`func EdgeLogicalCSS`](#func-edgelogicalcss)
- [`func ExportHTML`](#func-exporthtml)
- [`func FieldFloorTypes`](#func-fieldfloortypes)
- [`func GenericTags`](#func-generictags)
- [`func InputModeFor`](#func-inputmodefor)
- [`func InputTypeFor`](#func-inputtypefor)
- [`func InputTypes`](#func-inputtypes)
- [`func IsGenericTag`](#func-isgenerictag)
- [`func IsOverlay`](#func-isoverlay)
- [`func IsTransparent`](#func-istransparent)
- [`func ModalChassis`](#func-modalchassis)
- [`func ObjectFitFor`](#func-objectfitfor)
- [`func ObjectFits`](#func-objectfits)
- [`func OverlayTypes`](#func-overlaytypes)
- [`func OwnRoleFor`](#func-ownrolefor)
- [`func PathData`](#func-pathdata)
- [`func ResetsUABorder`](#func-resetsuaborder)
- [`func StackAxes`](#func-stackaxes)
- [`func StackAxisFor`](#func-stackaxisfor)
- [`func StackPlacementFor`](#func-stackplacementfor)
- [`func StackPlacements`](#func-stackplacements)
- [`func StackTypes`](#func-stacktypes)
- [`func TagFor`](#func-tagfor)
- [`func Tags`](#func-tags)
- [`func TextAlignFor`](#func-textalignfor)
- [`func TextAligns`](#func-textaligns)
- [`func TransparentTypes`](#func-transparenttypes)
- [`func TurnTransform`](#func-turntransform)
- [`func ZeroesFieldFloor`](#func-zeroesfieldfloor)

## Constants

The two halves of the overlay's CSS, named here rather than written into styleValue so the WASM runtime has something to be compared against and so the pair reads as one decision.

OverlayChassis goes on the stack itself. \`align-items\` and \`justify-items\` are the grid spellings of "where does an item sit inside its cell", and centre on both axes is the alignment contract core.ZStack documents — the one arrangement a SwiftUI ZStack, a Compose Box and a grid cell all agree on. They are the \*items\* properties, not the \*content\* ones: \`justify-content\` would place the single track inside the container, which on an auto-sized container is a no-op, and that difference is easy to write and impossible to see.

OverlayChildDecl goes on every child, imposed by the parent (see imposed in export.go) because a child has no idea it is a layer. \`grid-area: 1/1\` is the whole of it: row 1, column 1, on all of them. The layer's placement inside that cell is appended after it, from stackPlacements below — the one part of the imposed declaration that differs from sibling to sibling.

```go
const (
	OverlayChassis   = "display:grid; align-items:center; justify-items:center"
	OverlayChildDecl = "grid-area:1/1"
)
```

<small>[htmlout/stack.go:222](https://github.com/rohanthewiz/grmob/blob/master/htmlout/stack.go#L222)</small>

ChartTableStyle is the table's inline style. The runtime restates it as CHART\_TABLE\_STYLE; wasm/verify/chart\_test.mjs holds them together.

```go
const ChartTableStyle = "position:absolute;width:1px;height:1px;padding:0;border:0;" +
	"overflow:hidden;clip:rect(0 0 0 0);clip-path:inset(50%);white-space:nowrap"
```

<small>[htmlout/charttable.go:51](https://github.com/rohanthewiz/grmob/blob/master/htmlout/charttable.go#L51)</small>

MirrorTransform is core.MirrorsRTL's transform function: a horizontal reflection under dir="rtl" (where core.TranslateDirectionCSS sets --grmob-inline to -1) and the identity everywhere else, including a page with no direction rule at all. Exported so wasm/verify can hold the WASM runtime's restatement to it.

```go
const MirrorTransform = "scale(var(--grmob-inline, 1), 1)"
```

<small>[htmlout/export.go:293](https://github.com/rohanthewiz/grmob/blob/master/htmlout/export.go#L293)</small>

## Functions

### func AlignFallbackAxes

```go
func AlignFallbackAxes() map[string]string
```

AlignFallbackAxes returns a copy of the gate table, for the WASM conformance test — table against table, like CrossAxisAligns.

<small>[htmlout/crossaxis.go:134](https://github.com/rohanthewiz/grmob/blob/master/htmlout/crossaxis.go#L134)</small>

### func AlignFallbackAxisFor

```go
func AlignFallbackAxisFor(nodeType string) string
```

AlignFallbackAxisFor returns the flex axis a node type stacks along, for the types that read the Align cross-axis fallback, and "" for every type that does not.

<small>[htmlout/crossaxis.go:128](https://github.com/rohanthewiz/grmob/blob/master/htmlout/crossaxis.go#L128)</small>

### func AlignFallbackTypes

```go
func AlignFallbackTypes() []string
```

AlignFallbackTypes returns the node types that read the fallback, sorted so a test looping over them reports in a stable order. The behavioral tests range over this rather than a hand-written list, for the reason TransparentTypes exists: a list in a test is the untracked second copy this file removes.

<small>[htmlout/crossaxis.go:145](https://github.com/rohanthewiz/grmob/blob/master/htmlout/crossaxis.go#L145)</small>

### func AriaOrientationDefaults

```go
func AriaOrientationDefaults() map[string]string
```

AriaOrientationDefaults returns a copy of the role → ARIA-default table, for the WASM runtime's conformance test — which compares table against table and so cannot go through AriaOrientationFor one key at a time.

A copy, not the map itself, for the reason StackAxes and Tags return one: a package-level map is reachable and writable by any importer.

<small>[htmlout/orientation.go:96](https://github.com/rohanthewiz/grmob/blob/master/htmlout/orientation.go#L96)</small>

### func AriaOrientationFor

```go
func AriaOrientationFor(role core.Role, nodeType string, dir core.FlexDirection) string
```

AriaOrientationFor answers the aria-orientation value for one node, or "" for a role the attribute is not defined on.

The axis is resolved exactly as styleValue resolves it for the CSS declaration — an explicit FlexDirection over the node type's own stacking direction — so the attribute and the layout cannot disagree. The prefix tests rather than equality are for "row-reverse" and "column-reverse", which run along the same axes as the two they reverse.

grmob-runtime.js restates this as ariaOrientation, and the table it dispatches on is pinned to AriaOrientationDefaults by TestRuntimeOrientationTableMatchesGo.

<small>[htmlout/orientation.go:113](https://github.com/rohanthewiz/grmob/blob/master/htmlout/orientation.go#L113)</small>

### func BorderResetTypes

```go
func BorderResetTypes() []string
```

BorderResetTypes returns those node types, sorted so that a test looping over them reports in a stable order. Exported for the reason GenericTags is: the WASM conformance test has to compare set against set.

<small>[htmlout/tag.go:486](https://github.com/rohanthewiz/grmob/blob/master/htmlout/tag.go#L486)</small>

### func CanvasClip

```go
func CanvasClip(props map[string]any) (d string, ok bool)
```

CanvasClip is the path data of a shape's clip (core.Shape.Clip) and whether it has one. An empty clip is still a clip, of nothing: its \<clipPath> holds a \<path d=""> and hides the shape, which is what core writes an empty list to mean.

<small>[htmlout/canvas.go:323](https://github.com/rohanthewiz/grmob/blob/master/htmlout/canvas.go#L323)</small>

### func CanvasClipID

```go
func CanvasClipID(canvasPath string, i int) string
```

CanvasClipID is the document id of shape i's \<clipPath>, scoped by the canvas's node path as CanvasGradientID is: "grmob-root-0-clip-2". The runtime restates it as canvasGradientId with the "clip" kind.

<small>[htmlout/canvas.go:315](https://github.com/rohanthewiz/grmob/blob/master/htmlout/canvas.go#L315)</small>

### func CanvasGradient

```go
func CanvasGradient(props map[string]any, id string) (tag string, attrs []string, stops [][]string)
```

CanvasGradient is the paint-server element for a shape's gradient props (see core.Gradient's wire keys): the tag, its attributes, and one attribute list per \<stop>. tag is "" when the shape has no gradient, or when the keys are malformed (mismatched stop and colour counts, wrong geometry length), in which case the shape paints no fill rather than a wrong one.

gradientUnits="userSpaceOnUse" puts the geometry in viewBox units, which is the contract core.Gradient states; SVG's default, objectBoundingBox, would read (0, 0)–(1, 1) as the shape's own bounds.

<small>[htmlout/canvas.go:561](https://github.com/rohanthewiz/grmob/blob/master/htmlout/canvas.go#L561)</small>

### func CanvasGradientID

```go
func CanvasGradientID(canvasPath string, i int) string
```

CanvasGradientID is the document id of the gradient shape i of the canvas at canvasPath fills with: the canvas's tab-style scope plus "-fill-i", so "root/0" shape 2 is "grmob-root-0-fill-2". Scoped by node path because a path is unique in the document, which an id must be, and because it is the one name both web targets can derive without talking to each other. The runtime restates it as canvasGradientId.

<small>[htmlout/canvas.go:541](https://github.com/rohanthewiz/grmob/blob/master/htmlout/canvas.go#L541)</small>

### func CanvasMirrorScale

```go
func CanvasMirrorScale(props map[string]any) string
```

CanvasMirrorScale is the value of a Canvas's CSS \`scale\` property: the reflection for a core.CanvasMirrorsRTL canvas, "" for every other one. Exported so wasm/verify can hold the runtime's applyCanvasProps to the string this exporter writes.

<small>[htmlout/canvas.go:202](https://github.com/rohanthewiz/grmob/blob/master/htmlout/canvas.go#L202)</small>

### func CanvasShapeAttrs

```go
func CanvasShapeAttrs(props map[string]any, fillID, strokeID, clipID string) []string
```

CanvasShapeAttrs is the SVG attribute list for one CanvasShape's props, as name/value pairs in a fixed order. Exported so wasm/verify can hold the runtime's copy to it.

fill="none" is written for a shape with no fill because SVG's default fill is black — the one place the two vocabularies disagree about "unset".

fillID and strokeID are the ids CanvasGradient's and CanvasStrokeGradient's elements carry for this shape (see CanvasGradientID and CanvasStrokeGradientID); a shape with a well-formed gradient paints with a reference to it. A malformed one falls to fill="none" (or no stroke), as no element is written for it and a reference to nothing would paint black in some engines rather than nothing.

clipID is the id of the shape's \<clipPath> (CanvasClipID); a shape with a clip refers to it right after its path data.

<small>[htmlout/canvas.go:641](https://github.com/rohanthewiz/grmob/blob/master/htmlout/canvas.go#L641)</small>

### func CanvasStrokeGradient

```go
func CanvasStrokeGradient(props map[string]any, id string) (tag string, attrs []string, stops [][]string)
```

CanvasStrokeGradient is CanvasGradient for the shape's stroke gradient keys (strokeGradient, strokeGradientAt, ...), with the same malformed-keys rule: no element, and the stroke falls to none.

userSpaceOnUse holds for a stroke under vector-effect="non-scaling-stroke" too: Chrome maps the gradient in the viewBox's space while keeping the stroke's width unscaled (checked headless, including a radial under preserveAspectRatio="none"), which is the split core.Shape documents.

<small>[htmlout/canvas.go:573](https://github.com/rohanthewiz/grmob/blob/master/htmlout/canvas.go#L573)</small>

### func CanvasStrokeGradientID

```go
func CanvasStrokeGradientID(canvasPath string, i int) string
```

CanvasStrokeGradientID is CanvasGradientID's twin for the shape's stroke gradient: "-stroke-i" in place of "-fill-i", so one shape can carry both. The runtime restates it as canvasGradientId with the "stroke" kind.

<small>[htmlout/canvas.go:548](https://github.com/rohanthewiz/grmob/blob/master/htmlout/canvas.go#L548)</small>

### func CanvasTextAttrs

```go
func CanvasTextAttrs(props map[string]any, clipID string, mirror bool) (group, text []string)
```

CanvasTextAttrs is the attribute lists for one CanvasText's wrapper \<g> and its \<text>, as name/value pairs in a fixed order. Exported so wasm/verify can hold the runtime's canvasTextAttrs to it.

	<g clip-path="url(#grmob-root-0-clip-3)">          ← the clip, if any
	  <text x="50" y="12" font-size="14" text-anchor="middle"
	        dominant-baseline="central" fill="#222" direction="ltr"
	        style="transform-box:view-box; transform-origin:50px 12px;
	               scale:var(--grmob-canvas-ix, 1) var(--grmob-canvas-iy, 1)">12</text>
	</g>

#### Why the size is a CSS scale

Inside the \<svg>, every length is in viewBox units and is scaled by the viewBox mapping, font-size included. core.CanvasText's Size is in layout units, as a stroke's width is, and SVG has no non-scaling-size that any browser implements. So the font is written at its layout size and the \<text> is scaled back by the inverse of the mapping, about its own anchor point: the anchor stays where the drawing put it and the glyphs come out at Size. --grmob-canvas-ix and -iy are 1/sx and 1/sy, set on the \<svg>. The live runtime writes them as numbers and rewrites them as the box resizes (syncCanvasTextScale). A static export has no script, so canvasChassis writes them as container-unit expressions that the browser resolves against the \<svg>'s box (see CanvasTextContainment). The fallback of 1 is the drawing's own scale, for a \<text> outside any canvas.

#### Why the clip is on a wrapper

clip-path with clipPathUnits="userSpaceOnUse" is resolved in the user space of the element that references it, \*after\* that element's own transform. On the \<text> it would be scaled by the counter-scale above and land somewhere else (checked headless: a clip at x ≤ 50 cut a centred label on both sides). The \<g> has no transform, so its user space is the canvas's and the clip lands where core.Shape.Clip put it.

#### Mirroring

In a core.CanvasMirrorsRTL canvas the \<svg> is reflected by a CSS scale of var(--grmob-inline, 1). Text multiplies its own x scale by the same variable, which reflects the glyphs back about the anchor, and it inherits the document's direction, which makes text-anchor's start the right-hand end under dir="rtl". Together: the anchor mirrors, the glyphs read normally, and a start-aligned label grows away from its tick in reading order, which is what core.CanvasText documents. A canvas that does not mirror pins direction="ltr", so its labels sit where they were drawn in either document direction.

#### The gap is a translate in the drawing's frame

core.CanvasText.Gap is in layout units and pushes the text away from its anchor in the direction it runs. It is written as the CSS translate property, which applies after the counter-scale and so is in the \<svg>'s user units. That makes it G·ix of them, G layout units on screen: calc(G \* var(--grmob-canvas-ix, 1) \* 1px).

Its sign is +G for start and −G for end, and it needs no reflection term, unlike the scale. In the drawing's own (unreflected) frame a start text always runs towards +x. Under dir="ltr" it does so plainly. Under dir="rtl" in a mirroring canvas, its start is its right-hand end, so its glyphs run leftwards in their own frame. The x scale's −1 turns that back towards +x of the drawing, which the \<svg>'s reflection then shows leftwards on screen. So the push the gap needs is towards +x of the drawing in every document direction. A per-glyph dx attribute could not say that: it is in the text's own frame, whose sense the direction flips.

#### A fallback is drawn by the live runtime only

These attributes are the text at its first place. A text with a fallback (core.CanvasText.Fallback) is moved to its second by the live runtime, which measures the \<text> and the \<svg> and rewrites the attributes from CanvasTextFallbackProps. A static export has no script to measure with, so it shows the first place. CSS cannot stand in here as it does for the scale: choosing a place needs the text's width, and no CSS unit or query reports how wide a run of text is drawn.

<small>[htmlout/canvas.go:415](https://github.com/rohanthewiz/grmob/blob/master/htmlout/canvas.go#L415)</small>

### func CanvasTextContainment

```go
func CanvasTextContainment(node *core.Node) []string
```

CanvasTextContainment is the declarations, as name/value pairs, that make a Canvas holding text a CSS size container, or nil for a canvas that holds none. Both web targets write them: this exporter in canvasChassis, the WASM runtime in syncCanvasTextScale, which wasm/verify holds to this list. Exported for that check.

#### Why the \<svg> is a container

A CanvasText is written at its layout size and scaled back by the inverse of the viewBox mapping, --grmob-canvas-ix and -iy (see CanvasTextAttrs). Those are vw/W and vh/H for a W × H box, and CSS can only state W and H as numbers inside a size container, through its query units: 100cqw is W as a length, and tan(atan2(100cqw, 1px)) is W as a number. So the export can give the text its size with no script once the \<svg> is a container:

	<svg style="…; container-type:size; contain-intrinsic-size:300px 150px;
	            --grmob-canvas-ix:calc(100 / tan(atan2(100cqw, 1px))); …">
	  <g><text style="…; scale:var(--grmob-canvas-ix, 1) …">
	                           └─ substituted here, so the cq units are
	                              resolved at the <text>, against the <svg>

The variables are unregistered custom properties, which inherit as unresolved tokens, so cqw means the \<svg>'s width where the \<text> reads it and not the width of a container around the \<svg>. No wrapper element is needed. tan(atan2()) rather than typed division (100px / 100cqw): the trigonometric functions reached every engine in 2023, within months of container queries, and typed arithmetic is much newer. Checked in headless Chrome 158 (2026-12-02): a 12 px label in stretched, fitted and mirrored canvases came out as wide as 12 px HTML text. Browser check 26 (wasm/verify/browser.mjs) keeps that true.

#### Why size rather than inline-size, and what it costs

inline-size would give cqw only. cqh is needed too: a stretched canvas's iy is vh/H, and a fitted one's scale is the smaller of W/vw and H/vh. H is the viewBox's ratio of W only when nothing else sizes the box, and a stated Height or a Row's stretch does.

Size containment lays the box out as if it were empty, which changes two things:

  - Its natural size becomes 0 × 0, where an \<svg> without width or height attributes has the default 300 × 150. A shrink-to-fit parent (inline-block, max-content, an auto grid track, a table cell, an absolutely positioned box) would collapse it to nothing. contain-intrinsic-size:300px 150px gives the default back, and the aspect-ratio still sets the height. Checked at 2:1, 15:8, 1:1 and 1:2: every such parent laid out the same with and without containment.
  - Its automatic minimum size in a flex container becomes 0. Without containment, Chrome holds a width:100% canvas at its full width, so a canvas beside a label in a Row overflows the Row, and one in a fixed-height Column keeps its ratio and overflows the Column. With containment it shrinks to fit: measured 300 → 241 wide beside a label in a 300 px Row, and 150 → 70 tall in a 100 px Column with a 30 px sibling. Under size containment neither contain-intrinsic-size (300 px, or even 9999 px) nor min-width:min-content brought the Row's case back. Chrome's old minimum is the parent's full width (600 in a 600 px Row), which no fixed intrinsic size states. A growing canvas with min-width:0 (comps.BarChart's plot) and a canvas in block flow (the tutorial's week chart) lay out the same either way.

The second is why the WASM runtime writes the containment too, though it measures the box itself and needs no query units: a text canvas then lays out alike on both web targets. It is written only on a canvas that holds text, because only text reads the units; a canvas without text keeps the layout every canvas had before.

<small>[htmlout/canvas.go:150](https://github.com/rohanthewiz/grmob/blob/master/htmlout/canvas.go#L150)</small>

### func CanvasTextFallbackProps

```go
func CanvasTextFallbackProps(props map[string]any) (map[string]any, bool)
```

CanvasTextFallbackProps is a CanvasText's props with its fallback place (core.CanvasText.Fallback) put in for its first: "at" moved to the fallback's x, "align" to its alignment, and "fill" to its colour when it has one. The fallback keys themselves are dropped, so the result reads as a text with no second place. ok is false for a text without a fallback.

It is what the live runtime draws once it has measured the text and found that it does not fit at its first place (canvasTextFallbackProps restates it), and what wasm/verify holds that rewrite to: CanvasTextAttrs of these props.

<small>[htmlout/canvas.go:479](https://github.com/rohanthewiz/grmob/blob/master/htmlout/canvas.go#L479)</small>

### func CarriesOwnRole

```go
func CarriesOwnRole(nodeType string) bool
```

CarriesOwnRole reports whether a node type states its own ARIA role, with no core.Style involved. See ownRoles.

Exported because the TabView wiring has to know: the role attribute has one slot per element, and a page whose type already filled it must not be given role="tabpanel" on top.

<small>[htmlout/tag.go:304](https://github.com/rohanthewiz/grmob/blob/master/htmlout/tag.go#L304)</small>

### func ChartDataOf

```go
func ChartDataOf(props map[string]any) (core.ChartData, bool)
```

ChartDataOf returns the chart data a node carries, if any.

<small>[htmlout/charttable.go:55](https://github.com/rohanthewiz/grmob/blob/master/htmlout/charttable.go#L55)</small>

### func ChartTableRows

```go
func ChartTableRows(d core.ChartData) (caption string, head []string, body [][]string)
```

ChartTableRows lays d out as a table: a caption, one header row, and the body rows, each body row's first cell being its row header.

A categorical chart is a row per category and a column per series, which is how the chart is read: across a row, one category's value in every series. A numeric one (ScatterChart) is a row per point, headed by its series, with its x and y. A missing value is an empty cell. A point's own Text (the chart's formatting) is preferred to the bare number.

The runtime restates this as chartTableRows; gen.go's chartCases computes Go's answer for real charts and chart\_test.mjs compares.

<small>[htmlout/charttable.go:71](https://github.com/rohanthewiz/grmob/blob/master/htmlout/charttable.go#L71)</small>

### func CrossAxisAlignFor

```go
func CrossAxisAlignFor(align string) string
```

CrossAxisAlignFor returns the CSS align-items value an alignment falls back to when AlignItems is unset, or "" for one that is absent, unrecognized, or a text-only Alignment.

It takes a string rather than a core.Alignment for the reason TextAlignFor does: the callers that need it most are reading the value back out of a place that has already lost the Go type.

<small>[htmlout/crossaxis.go:71](https://github.com/rohanthewiz/grmob/blob/master/htmlout/crossaxis.go#L71)</small>

### func CrossAxisAligns

```go
func CrossAxisAligns() map[string]string
```

CrossAxisAligns returns a copy of the whole table, keyed by the alignment's string form, for the two callers that must enumerate it rather than query it: the WASM runtime conformance test and the census test.

A copy, not the map itself, for the reason TextAligns hands out one — both callers delete from what they are given as they match rows.

<small>[htmlout/crossaxis.go:81](https://github.com/rohanthewiz/grmob/blob/master/htmlout/crossaxis.go#L81)</small>

### func EdgeCSS

```go
func EdgeCSS(e core.EdgeInsets) string
```

EdgeCSS serializes a core.EdgeInsets into the four-value CSS shorthand ("top right bottom left"), resolving the Horizontal/Vertical shorthand fields the way the native renderers do.

#### The resolution rule

core.EdgeInsets carries six fields, not four: the per-side Top/Right/ Bottom/Left plus a Horizontal/Vertical pair the DSL's PaddingHorizontal / PaddingVertical props write. A side that was not set explicitly takes its value from the shorthand for its axis:

	top    = Top    != 0 ? Top    : Vertical
	bottom = Bottom != 0 ? Bottom : Vertical
	left   = Left   != 0 ? Left   : Horizontal
	right  = Right  != 0 ? Right  : Horizontal

"Set explicitly" means non-zero, which is where the rule is lossy: in a hand-built EdgeInsets a zero Left is indistinguishable from an unset one, so {Horizontal: 16, Left: 0} cannot ask for a zero left inset. Both natives have the same limitation for the same reason (a Go zero value carries no "was it set?" bit), and reproducing it exactly is the point — an inset that resolves one way on device and another on the web is worse than one that is uniformly lossy.

The DSL is not subject to it. core.PaddingLeft and its three siblings dissolve the shorthand into the sides it was standing in for before writing their own, so PaddingHorizontal(16) followed by PaddingLeft(0) arrives here as {Left: 0, Right: 16} and resolves to a real zero. That is a transformation on the Style value, not a change to this rule; see core/padding\_sides.go, and TestSettlingAnAxisPreservesEveryResolvedSide for the proof that it leaves every other side resolving as it did.

#### The rule is also what lets the struct go on the wire sparsely

core.EdgeInsets' six fields are \`json:",omitzero"\`, which is safe precisely because of the rule above: a zero side already means "unset, take the axis", so a field at zero carries nothing and the three JSON readers each turn a missing key back into 0. This function never sees JSON — htmlout walks the Go tree directly — so it is unaffected either way; the note is here because this is where the rule is written down, and the tags rest on it.

This is a restatement of GrMobStyle.swift's parseEdges and GrMobStyle.kt's parseEdges, which have honored the shorthand since they were written. Until this function existed the two web targets read the four per-side fields only, so core.PaddingHorizontal(16) applied cleanly, rendered as 16px of padding on both natives, and as nothing at all in the browser. The WASM runtime's copy is edgeLogicalCSS in wasm/grmob-runtime.js.

<small>[htmlout/edges.go:56](https://github.com/rohanthewiz/grmob/blob/master/htmlout/edges.go#L56)</small>

### func EdgeLogicalCSS

```go
func EdgeLogicalCSS(e core.EdgeInsets) (block, inline string)
```

EdgeLogicalCSS is the same resolved inset as EdgeCSS, stated as the two logical shorthands the exporter actually writes: block is "top bottom" and inline is "left right", where Left is the \*leading\* side.

Leading, because that is what core.EdgeInsets' Left has always meant on both natives (Compose's \`padding(start = left)\`, SwiftUI's \`EdgeInsets(leading: left)\`). A physical \`padding:\` put a Left inset on the left edge of a right-to-left page and on the right edge of the same screen's phone app. padding-inline follows the element's direction, and in LTR it names exactly the side padding-left did, so no LTR export changes its picture. EdgeCSS is kept as the four-number contract the fixtures and the natives' harnesses parse; only the declaration moved.

The runtime's copy is edgeLogicalCSS in wasm/grmob-runtime.js.

<small>[htmlout/edges.go:88](https://github.com/rohanthewiz/grmob/blob/master/htmlout/edges.go#L88)</small>

### func ExportHTML

```go
func ExportHTML(node *core.Node) string
```

ExportHTML renders the node tree into a complete HTML document.

Output is built on the element library rather than hand-assembled strings so that escaping is handled once, in one place: element quote-escapes every attribute value (a raw double quote is the attribute-breakout character), and text content goes through TE(), which entity-escapes it. User-originated strings — Text content, input values, labels, image srcs — therefore cannot re-enter the document as live markup.

<small>[htmlout/export.go:26](https://github.com/rohanthewiz/grmob/blob/master/htmlout/export.go#L26)</small>

### func FieldFloorTypes

```go
func FieldFloorTypes() []string
```

FieldFloorTypes returns those node types, sorted, for the WASM conformance test to compare set against set (BorderResetTypes' reason).

<small>[htmlout/tag.go:468](https://github.com/rohanthewiz/grmob/blob/master/htmlout/tag.go#L468)</small>

### func GenericTags

```go
func GenericTags() []string
```

GenericTags returns the role-free tags, sorted so that a test looping over them reports in a stable order. Exported for the reason Tags and TransparentTypes are: the WASM conformance test has to compare set against set, and a hand-written list there would be exactly the untracked second copy this file exists to remove.

<small>[htmlout/tag.go:206](https://github.com/rohanthewiz/grmob/blob/master/htmlout/tag.go#L206)</small>

### func InputModeFor

```go
func InputModeFor(kind string) string
```

InputModeFor maps a core.KeyboardKind to HTML's inputmode: the attribute a mobile browser reads to choose its software keyboard. "" is no attribute, the browser's text keyboard. Exported for the WASM runtime's table to be checked against, as InputTypeFor is.

<small>[htmlout/export.go:1076](https://github.com/rohanthewiz/grmob/blob/master/htmlout/export.go#L1076)</small>

### func InputTypeFor

```go
func InputTypeFor(nodeType string) string
```

InputTypeFor returns the HTML \<input> type attribute a node type renders as, or "" for a node that is not an \<input>.

<small>[htmlout/inputtype.go:46](https://github.com/rohanthewiz/grmob/blob/master/htmlout/inputtype.go#L46)</small>

### func InputTypes

```go
func InputTypes() map[string]string
```

InputTypes returns a copy of the whole table, for the callers that must enumerate it rather than query it — currently only the WASM runtime conformance test, which has to compare table against table and so cannot go through InputTypeFor one key at a time.

A copy, not the map itself: a package-level map is reachable and writable by any importer, and a table this small is cheaper to copy than to defend.

<small>[htmlout/inputtype.go:57](https://github.com/rohanthewiz/grmob/blob/master/htmlout/inputtype.go#L57)</small>

### func IsGenericTag

```go
func IsGenericTag(tag string) bool
```

IsGenericTag reports whether a tag's implicit ARIA role is \`generic\`, and so whether a role= attribute may be written onto it. See genericTags.

<small>[htmlout/tag.go:197](https://github.com/rohanthewiz/grmob/blob/master/htmlout/tag.go#L197)</small>

### func IsOverlay

```go
func IsOverlay(nodeType string) bool
```

IsOverlay reports whether a node type draws its children on top of one another. See overlayTypes.

<small>[htmlout/stack.go:188](https://github.com/rohanthewiz/grmob/blob/master/htmlout/stack.go#L188)</small>

### func IsTransparent

```go
func IsTransparent(nodeType string) bool
```

IsTransparent reports whether a node type renders its children directly into the parent, with no element of its own.

<small>[htmlout/tag.go:255](https://github.com/rohanthewiz/grmob/blob/master/htmlout/tag.go#L255)</small>

### func ModalChassis

```go
func ModalChassis() [][2]string
```

ModalChassis returns the fixed declarations of a Modal's overlay look, for the WASM runtime conformance test.

The runtime states the same set in styleFromGrMob, spelled as CSSOM property names with a \`||\` per line so an author's Style wins — which is what this exporter gets from the cascade by writing the chassis first. The two are compared by TestRuntimeModalChassisMatchesGo.

display and background are deliberately not in it. Both are prop-driven, and the two targets get them by different routes: this exporter writes the whole declaration list at once from props it can see, while the runtime's style pass never sees a prop and abstains from display entirely, leaving it to the visible prop's own path.

A copy, not the slice itself, for the reason StackAxes returns one: a package-level slice is reachable and writable by any importer.

<small>[htmlout/export.go:1422](https://github.com/rohanthewiz/grmob/blob/master/htmlout/export.go#L1422)</small>

### func ObjectFitFor

```go
func ObjectFitFor(mode string) string
```

ObjectFitFor returns the CSS object-fit value a content mode maps to, or "" for a mode that is absent or unrecognized.

It takes a string rather than a core.ContentMode because every caller is reading it back out of a node's Props, where it arrives as one — the same reason InputTypeFor and TagFor take strings.

<small>[htmlout/objectfit.go:52](https://github.com/rohanthewiz/grmob/blob/master/htmlout/objectfit.go#L52)</small>

### func ObjectFits

```go
func ObjectFits() map[string]string
```

ObjectFits returns a copy of the whole table, keyed by the mode's string form, for the callers that must enumerate it rather than query it: the WASM runtime conformance test, which compares table against table, and the census test that holds this table to core.ContentModes().

A copy, not the map itself, for the reason InputTypes and Tags return one. Keyed by string rather than by core.ContentMode because both callers are comparing against something that has already lost the Go type — a parsed JavaScript literal, and a set built from strings.

<small>[htmlout/objectfit.go:65](https://github.com/rohanthewiz/grmob/blob/master/htmlout/objectfit.go#L65)</small>

### func OverlayTypes

```go
func OverlayTypes() []string
```

OverlayTypes returns those node types, sorted so a test looping over them reports in a stable order — the service StackTypes and BorderResetTypes provide, for the reason they give.

<small>[htmlout/stack.go:195](https://github.com/rohanthewiz/grmob/blob/master/htmlout/stack.go#L195)</small>

### func OwnRoleFor

```go
func OwnRoleFor(nodeType string) string
```

OwnRoleFor returns the ARIA role a node type states for itself, or "" for a type that states none. See ownRoles.

Exported for the reason Tags is: the WASM runtime has the same two node types to answer for and cannot ask Go at runtime, so wasm/verify holds its copy against this one rather than against a list written twice.

<small>[htmlout/tag.go:315](https://github.com/rohanthewiz/grmob/blob/master/htmlout/tag.go#L315)</small>

### func PathData

```go
func PathData(ops []float64) string
```

PathData turns core's flat path opcodes into an SVG path string. The opcodes are core.PathMove, PathLine, PathCubic and PathClose, and SVG has a command letter for each with the same operands in the same order, so this is a spelling change and nothing else. A truncated or unknown operation ends the path there: a renderer must not fail a drawing over one bad shape.

<small>[htmlout/canvas.go:692](https://github.com/rohanthewiz/grmob/blob/master/htmlout/canvas.go#L692)</small>

### func ResetsUABorder

```go
func ResetsUABorder(nodeType string) bool
```

ResetsUABorder reports whether a node type needs an explicit "no border" written for it when the style declares none. See borderResetTypes.

<small>[htmlout/tag.go:479](https://github.com/rohanthewiz/grmob/blob/master/htmlout/tag.go#L479)</small>

### func StackAxes

```go
func StackAxes() map[string]string
```

StackAxes returns a copy of the whole table, for the WASM runtime conformance test, which compares table against table and so cannot go through StackAxisFor one key at a time.

A copy, not the map itself, for the reason Tags returns one: a package-level map is reachable and writable by any importer, and the test deletes from what it is given as it matches rows.

<small>[htmlout/stack.go:131](https://github.com/rohanthewiz/grmob/blob/master/htmlout/stack.go#L131)</small>

### func StackAxisFor

```go
func StackAxisFor(nodeType string) string
```

StackAxisFor returns the flex axis a node type stacks its children along, or "" for a type that is not a stack container.

The "" answer is load-bearing in two ways at the call sites: it is what keeps a Text or a Button that happens to set a container prop from being given a stacking default it never asked for, and it is what a caller reads as "this node is only a flex container if its Style makes it one".

<small>[htmlout/stack.go:120](https://github.com/rohanthewiz/grmob/blob/master/htmlout/stack.go#L120)</small>

### func StackPlacementFor

```go
func StackPlacementFor(align core.StackAlignment) string
```

StackPlacementFor returns the CSS declarations that place a layer.

Total over core.StackAlignment's declared values, centre included. A value the table does not name — which can only be a hand-written string, since the type is closed by its const block — falls back to the centre rather than to nothing, so an unrecognised placement renders as the contract's default instead of leaving a layer wherever a stray flex prop put it.

<small>[htmlout/stack.go:289](https://github.com/rohanthewiz/grmob/blob/master/htmlout/stack.go#L289)</small>

### func StackPlacements

```go
func StackPlacements() map[string]string
```

StackPlacements returns a copy of the whole table, keyed by the placement's string form — the service CrossAxisAligns provides, for the reason it gives: the conformance test in wasm/verify compares table against table, and a caller that could mutate the original would be comparing the runtime against whatever the last test left behind.

<small>[htmlout/stack.go:301](https://github.com/rohanthewiz/grmob/blob/master/htmlout/stack.go#L301)</small>

### func StackTypes

```go
func StackTypes() []string
```

StackTypes returns the stack container types, sorted so a test looping over them reports in a stable order — the same service AlignFallbackTypes and TransparentTypes provide, and for the same reason: a hand-written list in a test is the untracked second copy these tables exist to remove.

<small>[htmlout/stack.go:141](https://github.com/rohanthewiz/grmob/blob/master/htmlout/stack.go#L141)</small>

### func TagFor

```go
func TagFor(nodeType string) string
```

TagFor returns the HTML tag a node type renders as.

Fragment and Theme are not in the table and must not be asked: see transparentTypes. The lookup answers \*which element\*, never \*whether an element\*, and a caller that has not made the transparency decision first gets defaultTag — a box those two node types are not supposed to have.

<small>[htmlout/tag.go:146](https://github.com/rohanthewiz/grmob/blob/master/htmlout/tag.go#L146)</small>

### func Tags

```go
func Tags() map[string]string
```

Tags returns a copy of the whole table, for the callers that must enumerate it rather than query it — the WASM runtime conformance test, which has to compare table against table and so cannot go through TagFor one key at a time, and this package's own test that the exporter agrees with it.

A copy, not the map itself, for the reason InputTypes returns one: a package-level map is reachable and writable by any importer.

<small>[htmlout/tag.go:160](https://github.com/rohanthewiz/grmob/blob/master/htmlout/tag.go#L160)</small>

### func TextAlignFor

```go
func TextAlignFor(align string) string
```

TextAlignFor returns the CSS text-align value an alignment maps to, or "" for one that is absent, unrecognized, or a cross-axis-only Alignment.

It takes a string rather than a core.Alignment for the reason ObjectFitFor, InputTypeFor and TagFor do: the callers that need it most are reading the value back out of a place that has already lost the Go type.

<small>[htmlout/textalign.go:71](https://github.com/rohanthewiz/grmob/blob/master/htmlout/textalign.go#L71)</small>

### func TextAligns

```go
func TextAligns() map[string]string
```

TextAligns returns a copy of the whole table, keyed by the alignment's string form, for the two callers that must enumerate it rather than query it: the WASM runtime conformance test, which compares table against table, and the census test that holds this table to core.TextAlignments().

A copy, not the map itself, for the reason ObjectFits hands out one — both callers delete from what they are given as they match rows.

<small>[htmlout/textalign.go:82](https://github.com/rohanthewiz/grmob/blob/master/htmlout/textalign.go#L82)</small>

### func TransparentTypes

```go
func TransparentTypes() []string
```

TransparentTypes returns the transparent node types, sorted so that a test looping over them reports in a stable order. Exported for the same reason Tags is: the WASM conformance test has to know which types are excluded from the tag comparison, and a hand-written list there would be exactly the untracked second copy this file exists to remove.

<small>[htmlout/tag.go:264](https://github.com/rohanthewiz/grmob/blob/master/htmlout/tag.go#L264)</small>

### func TurnTransform

```go
func TurnTransform(deg float64) string
```

TurnTransform is core.RotateY's two transform functions for an angle: the fixed perspective, then the turn, its angle multiplied by --grmob-inline so that a positive angle sends the trailing edge away in either layout direction. Exported so wasm/verify can hold the WASM runtime's restatement to it, as MirrorTransform is held.

<small>[htmlout/export.go:370](https://github.com/rohanthewiz/grmob/blob/master/htmlout/export.go#L370)</small>

### func ZeroesFieldFloor

```go
func ZeroesFieldFloor(nodeType string, flexGrow float64) bool
```

ZeroesFieldFloor reports whether a node gets min-width:0 when its style states no MinWidth: a text field (see fieldFloorTypes), or any node that grows (flexGrow > 0).

The grow arm is the same floor one level up. A flex item's automatic minimum is its min-content width, and for text that is its longest word, so a growing Text or Column holding a long identifier could not shrink below it and spilled out of its Row. That happened on CI's Linux fonts at 360px and not on macOS's narrower ones (browser check 24, N-109):

	Row 48..312 ─────────────────────────────┐
	│ •  core.AccessibilityKeyShortcuts presses│ a…   ← the grower's floor is
	└──────────────────────────────────────────┘        its longest word

A grower is a Compose weight and a SwiftUI flexible frame, and both give the child its share with no content floor; the word then breaks under overflow-wrap: break-word (bodyStyle), as it does on both natives. min-width is inert where the node is not a Row's item: it is a column's cross axis, and a block's automatic minimum is already 0. The WASM runtime's styleFromGrMob applies the same rule.

<small>[htmlout/tag.go:462](https://github.com/rohanthewiz/grmob/blob/master/htmlout/tag.go#L462)</small>

