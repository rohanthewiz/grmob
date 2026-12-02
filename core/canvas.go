package core

import "math"

// Canvas draws vector shapes — lines, curves, arcs, filled polygons — in a
// coordinate space of its own, scaled into whatever box the layout gives it.
//
//	p := core.NewPath().MoveTo(0, 80).LineTo(40, 20).LineTo(100, 50)
//
//	core.Canvas(100, 100, []core.Shape{
//	    {Path: core.Circle(50, 50, 48), Fill: t.Colors.Surface},
//	    {Path: p, Stroke: t.Colors.Primary, StrokeWidth: 2, Cap: core.CapRound},
//	}, core.Width("100%"))
//
// It is the one primitive in core that can join two arbitrary points, which is
// what line, area, pie and scatter charts are made of. Everything else in the
// vocabulary is a flex box, and a box can only fake a diagonal by turning.
//
// # The coordinate space is not the size
//
// w × h is a viewBox: the units the shapes are written in, with the origin at
// the top-left and y growing downwards (screen convention, which is what all
// three platforms' drawing APIs use). The node's size on screen comes from its
// Style like any other node's, and the drawing is mapped onto that box by the
// CanvasScale prop:
//
//	CanvasFit      one scale for both axes, centred — a clock face stays round
//	               in a wide box. The default. SVG `xMidYMid meet`.
//	CanvasStretch  each axis scaled on its own — a line chart spans a wide box.
//	               SVG `none`.
//
// A Canvas whose Style gives no Height takes the viewBox's aspect ratio, and
// one that gives no Width fills its parent's width, so the common case — a
// chart as wide as the screen — needs no sizing props at all.
//
// # Strokes are in layout units, never scaled
//
// A StrokeWidth of 2 is 2 px (dp, pt) whatever the scale, on every target.
// Scaled strokes would make a stretched chart's lines fat on one axis and thin
// on the other, and would make the same chart's lines change weight between a
// phone and a tablet. SVG says this with vector-effect: non-scaling-stroke; the
// natives transform the path's points and stroke the result untransformed,
// which is the same thing.
//
// # Four opcodes on the wire
//
// Path offers moves, lines, quadratic and cubic Béziers, and circular arcs, but
// what reaches a renderer is only move, line, cubic and close. Quadratics are
// raised to cubics exactly, and arcs are approximated by cubic segments of at
// most 90° (error under 0.03% of the radius) — in Go, once.
//
// The alternative was teaching three languages four arc conventions: SVG's
// endpoint form with its large-arc and sweep flags, Compose's bounding
// rectangle with degrees, SwiftUI's centre with radians and a clockwise flag
// that is flipped in a y-down space. Each is a place for the three targets to
// disagree by a sign, and a disagreement there draws a plausible wrong
// picture rather than failing. Every renderer already has moveTo, lineTo,
// cubicTo and close with identical meaning, so that is the whole contract.
//
// # One child per shape
//
// A Canvas is a container of CanvasShape nodes, the shape TextGrid has with
// its rows and for the same reason: the reconciler pairs children by index and
// compares props by value, so a pass that moves one hand of a clock sends one
// update-props patch and leaves the face alone. Shapes are drawn in order, so
// a later shape paints over an earlier one.
//
// Shapes take no props of their own and are never built directly by app code.
// Behavior props (OnClick, ...) apply to the canvas as a whole; a shape that
// should answer a tap of its own says so with Shape.OnClick (see "Tapping a
// shape" below).
//
// A shape with Shape.Text set is a run of text rather than a path, and goes
// on the wire as a CanvasText child instead of a CanvasShape, so a slot that
// changes between the two is replaced rather than patched. See CanvasText.
//
// # Accessibility
//
// A drawing has no text a reader could find in it — text drawn with
// Shape.Text included, which is paint, not a Text node. A Canvas without an
// AccessibilityLabel is treated as decoration and hidden; one with a label is
// a single image element that speaks it. A chart should always be given one
// that states what the chart shows, not that it is a chart.
//
// # Tapping a shape
//
// A shape with an OnClick runs it when a tap lands on what the shape paints:
// inside its fill (by its fill rule) or on its stroke, and inside its Clip.
// The hit-test is done here in Go, once, the way arcs are flattened here
// once: a host only reports where in the canvas's box the tap landed
// ("onShapeTap", a text callback carrying "x,y,boxWidth,boxHeight" in layout
// units, already reflected back when a CanvasMirrorsRTL drawing is
// mirrored), and every target therefore picks the same shape for the same
// point.
//
//	tap ──host──▶ "x,y,w,h" ──Go──▶ CanvasMapping⁻¹ ──▶ topmost shape hit ──▶ its OnClick
//	                                                    └─ none ──▶ the canvas's own OnClick
//
// The rules, which are SVG's pointer-events="visiblePainted" with two
// simplifications:
//
//   - Shapes are tried topmost first (the reverse of paint order), and only
//     shapes with an OnClick take part: a gridline or a label drawn over a
//     bar does not swallow the bar's tap.
//   - A fill counts only if the shape has one; a stroke only if it has one.
//     A transparent colour ("#00000000") still counts, so a thin line can be
//     given a wide, invisible stroke to make it easier to hit.
//   - The stroke is tested as if its caps and joins were round and it had no
//     dashes, which errs by at most half the width at a corner and makes a
//     dashed line tappable in its gaps.
//   - A text shape is never hit: its extent depends on a font only the host
//     has measured.
//
// A tap that hits no shape runs the canvas's own OnClick, if it has one. Its
// keyboard and screen-reader activation are unchanged, and are the only way
// to reach it without a pointer, so a canvas whose shapes do something
// should offer the same actions somewhere a reader can find them.
//
// # Not in v1
//
// Hit-testing text, clipping by even-odd, a stroke or gradient on text, and
// text that wraps. Fills and strokes are flat or a Gradient; fills use the
// nonzero rule, every target's default, unless a shape asks for FillEvenOdd.
func Canvas(w, h float64, shapes []Shape, props ...PropsAndChildren) View {
	return ComponentFunc(func(ctx *Context) *Node {
		if w <= 0 {
			w = 100
		}
		if h <= 0 {
			h = 100
		}
		n := leafNode(ctx, "Canvas", Style{}, map[string]any{
			"vw":    w,
			"vh":    h,
			"scale": string(CanvasFit),
		}, props)
		// core.MirrorsRTL on a Canvas is the canvas's own reflection. The
		// Style form would reflect the whole <svg> or view, which mirrors
		// the CanvasText glyphs into unreadable shapes and leaves a tap
		// reported in the unreflected frame; CanvasMirrorsRTL handles both.
		// The field is cleared so no renderer ever sees two reflections of
		// one canvas (they would cancel), and so the web runtime's style
		// pass, which writes `transform` on the <svg> itself, has nothing of
		// this to write there.
		if n.Style.MirrorRTL {
			n.Props["mirror"] = true
			n.Style.MirrorRTL = false
		}
		// Decoration unless named; see "Accessibility" above. Written into the
		// style rather than left for each renderer to infer, so the four
		// targets share one rule instead of four readings of it.
		if n.Style.AccessibilityLabel == "" {
			n.Style.AccessibilityHidden = true
		} else if n.Style.AccessibilityRole == RoleNone {
			n.Style.AccessibilityRole = RoleImg
		}

		places := coordinatePlaces(max(w, h))
		n.Children = make([]*Node, 0, len(shapes))
		var hits []canvasHitShape
		for _, s := range shapes {
			child := s.node(places)
			n.Children = append(n.Children, child)
			// Collected from the wire form rather than the Shape, so the
			// hit-test sees the rounded coordinates the hosts drew and the
			// same "is there a fill" answer the wire gives (a gradient that
			// degenerated to nothing paints nothing, and is not hit).
			if s.OnClick != nil && child.Type == "CanvasShape" {
				hits = append(hits, canvasHitShapeOf(child.Props, s.OnClick))
			}
		}
		// Registered after leafNode has applied the props, so the canvas's
		// scale (a CanvasScale prop) and its own onClick are known, and
		// only when a shape can be hit: a canvas without shape handlers sends
		// exactly the wire it always did. A disabled canvas takes no taps,
		// as a disabled node's OnClick takes none on any host.
		if len(hits) > 0 && !n.Style.Disabled {
			scale, _ := n.Props["scale"].(string)
			canvasClick, _ := n.Props["onClick"].(string)
			n.Props["onShapeTap"] = ctx.registerTextCallback(func(at string) {
				bx, by, bw, bh, ok := parseCanvasTap(at)
				if !ok {
					return
				}
				if i := canvasHit(hits, w, h, CanvasScale(scale), bx, by, bw, bh); i >= 0 {
					hits[i].onClick()
				} else if canvasClick != "" {
					ctx.TriggerCallback(canvasClick)
				}
			})
		}
		return n
	})
}

// CanvasScale says how a Canvas's viewBox is mapped onto its box. It is passed
// among a Canvas's props like a StyleProp:
//
//	core.Canvas(200, 100, shapes, core.CanvasStretch, core.Height("160px"))
type CanvasScale string

const (
	// CanvasFit scales both axes by the same factor, the largest that fits
	// the whole drawing in the box, and centres it. The default.
	CanvasFit CanvasScale = "fit"

	// CanvasStretch scales each axis independently so the viewBox exactly
	// fills the box. Shapes distort; strokes do not (see Canvas).
	CanvasStretch CanvasScale = "stretch"
)

// Apply makes a CanvasScale a BehaviorProp: it writes a node prop rather than
// a Style field, because it means nothing to any node but a Canvas.
func (c CanvasScale) Apply(_ *Context, n *Node) {
	if n.Type != "Canvas" {
		return
	}
	if c != CanvasStretch {
		c = CanvasFit
	}
	n.Props["scale"] = string(c)
}

// CanvasMirror says whether a Canvas's drawing follows the layout direction.
// It is passed among a Canvas's props like a CanvasScale:
//
//	core.Canvas(100, 50, shapes, core.CanvasStretch, core.CanvasMirrorsRTL)
//
// # Why a canvas needs to be told
//
// Everything else in a right-to-left layout mirrors by itself: a Row runs
// from the right, start and end alignment swap, and Translate's x flips. A
// Canvas does not, on any target, because its shapes are written in absolute
// viewBox coordinates with x growing rightwards. A chart is a Canvas with its
// labels laid out around it as Text, so under RTL the labels mirrored and the
// drawing did not: a line chart's "Jan" sat under December's point, a
// horizontal bar grew away from its own zero, and a radar's rim labels moved
// to the opposite spokes (N-071, seen in lessons 4.20 and 4.36).
//
// With CanvasMirrorsRTL the drawing is reflected about the box's vertical
// centre line when the layout is right-to-left, so Go draws in reading order
// once and the widget's labels and its marks agree in both directions.
//
// # Opt-in, not the default
//
// Some drawings must never mirror: a clock face, a QR code, a compass rose, a
// map-like picture of the physical world. That is also the platforms' own
// stance (Android's drawables mirror only when marked autoMirrored, SwiftUI's
// images only under flipsForRightToLeftLayoutDirection), and it keeps every
// existing Canvas drawing exactly what it drew before. The prop is written to
// the wire only when set, so an unmirrored Canvas's patch is unchanged too.
//
// # What it reflects
//
// The whole drawing, gradients included, and nothing else: strokes keep their
// width (a reflection has scale magnitude 1), and the box does not move. Under
// CanvasFit the drawing is centred in its box, so reflecting the box
// reflects the drawing in place. The mapping is MirrorCanvasMapping.
//
//	web      scale: var(--grmob-inline, 1) 1 on the <svg>; the same custom
//	         property Translate reads, so it follows dir="rtl" live
//	Compose  the viewport mirrored when the DrawScope's layoutDirection is Rtl
//	SwiftUI  the viewport mirrored when the environment's layoutDirection is
//	         rightToLeft
type CanvasMirror bool

// CanvasMirrorsRTL reflects a Canvas's drawing under a right-to-left layout.
// See CanvasMirror.
const CanvasMirrorsRTL CanvasMirror = true

// Apply makes a CanvasMirror a BehaviorProp, for the reason CanvasScale is
// one. False writes nothing, so the default wire is the one every existing
// Canvas already sends.
func (m CanvasMirror) Apply(_ *Context, n *Node) {
	if n.Type != "Canvas" {
		return
	}
	if m {
		n.Props["mirror"] = true
	} else {
		delete(n.Props, "mirror")
	}
}

// MirrorCanvasMapping reflects a mapping from CanvasMapping about the vertical
// centre line of a boxW-wide box: a point drawn at x·sx + ox lands at
// boxW − (x·sx + ox) instead, which is x·(−sx) + (boxW − ox). y is untouched.
//
// It is the statement the two native renderers restate when a mirrored Canvas
// is laid out right-to-left, and internal/canvasfixture holds them to it. The
// web targets never call it: CSS reflects the <svg> element, which is the same
// transform about the same line.
func MirrorCanvasMapping(sx, ox, boxW float64) (float64, float64) {
	return -sx, boxW - ox
}

// CanvasMapping is how a w × h viewBox lands in a boxW × boxH box under a
// scale: a viewBox point (x, y) is drawn at (x·sx + ox, y·sy + oy).
//
//	CanvasStretch  sx = boxW/w, sy = boxH/h, no offset
//	CanvasFit      sx = sy = the smaller of the two, and the slack on the
//	               other axis split evenly — SVG's "xMidYMid meet"
//
// The web targets never call this; they hand the viewBox to SVG, which
// applies the same rule itself. It is the statement the two native renderers
// restate (canvasViewport in GrMobCanvasGeometry.kt, the Swift equivalent),
// and internal/canvasfixture holds them to it. A non-positive viewBox side
// reads as 100, which is what Canvas writes for one.
func CanvasMapping(w, h, boxW, boxH float64, scale CanvasScale) (sx, sy, ox, oy float64) {
	if w <= 0 {
		w = 100
	}
	if h <= 0 {
		h = 100
	}
	sx, sy = boxW/w, boxH/h
	if scale == CanvasStretch {
		return sx, sy, 0, 0
	}
	k := min(sx, sy)
	return k, k, (boxW - w*k) / 2, (boxH - h*k) / 2
}

// LineCap is how an open stroke's ends are drawn.
type LineCap string

const (
	CapButt   LineCap = "butt" // flush with the end point; the default
	CapRound  LineCap = "round"
	CapSquare LineCap = "square"
)

// LineJoin is how a stroke turns a corner. A miter longer than 4× half the
// stroke width is cut to a bevel on every target — SVG's and Compose's default
// miter limit, pinned explicitly on iOS, whose own default is 10.
type LineJoin string

const (
	JoinMiter LineJoin = "miter" // the default
	JoinRound LineJoin = "round"
	JoinBevel LineJoin = "bevel"
)

// Shape is one path drawn once: filled, stroked, or both (fill first, then the
// stroke over it, on every target). A shape with neither colour draws nothing
// and still occupies its child slot, which keeps the slots of the shapes after
// it stable while it comes and goes.
type Shape struct {
	Path *Path

	// Fill and Stroke are CSS colours ("#rrggbb", "#rrggbbaa"); "" for none.
	Fill   string
	Stroke string

	// FillGradient paints the fill with a gradient instead of the flat Fill
	// colour, and wins when both are set. Build one with LinearGradientFill or
	// RadialGradientFill. See Gradient.
	FillGradient *Gradient

	// StrokeGradient paints the stroke with a gradient instead of the flat
	// Stroke colour, and wins when both are set. Its geometry is in viewBox
	// units like a fill's, while the stroke's width stays in layout units:
	// the gradient says what colour a point of the drawing is, the width only
	// how much of the drawing around the path is painted. The same
	// constructors build it (LinearGradientFill, RadialGradientFill); the
	// "Fill" in their names is historical, not a restriction.
	StrokeGradient *Gradient

	// FillRule decides which regions of a self-overlapping path the fill
	// (flat or gradient) paints; the zero value is FillNonZero. See FillRule.
	FillRule FillRule

	// StrokeWidth is in layout units, not viewBox units; 0 means 1.
	StrokeWidth float64

	Cap  LineCap
	Join LineJoin

	// Dash alternates dash and gap lengths, in layout units like StrokeWidth.
	// Nil for a solid line.
	Dash []float64

	// Clip confines the shape's paint (fill, stroke, or text) to the inside
	// of this path, in viewBox units like Path. Nil for no clip. Inside is
	// decided by the nonzero rule. A stroke is clipped like everything else,
	// so a stroke along the clip's own edge shows only its inner half.
	//
	//	core.Shape{Path: area, Fill: fade, Clip: core.Rect(0, 0, w, h)}
	//
	// Per shape rather than per canvas: a chart clips its plot to the plot
	// area while its axis strokes run along that area's edge, unclipped.
	//
	//	SVG       <clipPath clipPathUnits="userSpaceOnUse"> in the leading
	//	          <defs>, referred to by clip-path="url(#…)"
	//	Compose   DrawScope.clipPath around the shape's draws
	//	SwiftUI   GraphicsContext.clip(to:) on a copy of the context
	Clip *Path

	// Text, when set, makes the shape a run of text instead of a path: Path,
	// the stroke fields, Dash and the gradients are ignored, and Fill is the
	// colour of the glyphs (as SVG's <text> paints with fill). "" for Fill
	// paints nothing, as it does for a path. Clip still applies. See
	// CanvasText.
	Text *CanvasText

	// OnClick runs when a tap lands on what this shape paints. See "Tapping
	// a shape" on Canvas for the rules. Ignored on a text shape.
	OnClick func()
}

// CanvasText is a single line of text drawn inside a Canvas, set on a
// Shape's Text field.
//
//	core.Shape{Fill: t.Colors.Text, Text: &core.CanvasText{
//	    X: 50, Y: 12, Content: "12", Size: 14, Bold: true,
//	    Align: core.CanvasAlignMiddle,
//	}}
//
// # The anchor is in viewBox units, the size is not
//
// (X, Y) is a point of the drawing and goes through the canvas's mapping like
// every other point, so a label stays on the tick it names in any box. Size
// is in layout units, as StrokeWidth is: 12 is a 12 px (dp, pt) font at every
// scale, so a chart's labels read the same on a phone and a tablet, and a
// stretched canvas does not stretch its glyphs.
//
// On the web the text is scaled back by the inverse of the canvas's mapping.
// The live runtime measures the canvas and corrects the scale as it resizes.
// htmlout's static export has no script, so it makes the <svg> a CSS size
// container and states the same inverse in container query units, which the
// browser resolves against the box. Both web targets make a canvas holding
// text a size container, which changes how that canvas shrinks in a flex
// container: see htmlout.CanvasTextContainment.
//
// # Alignment
//
// Align places the text's start, middle or end on X; VAlign its top, middle
// or bottom on Y. The vertical edges are the font's line box (ascent and
// descent), not the ink of the particular glyphs, so a row of labels with
// the same VAlign shares one baseline whatever letters they hold.
//
// In a CanvasMirrorsRTL canvas laid out right to left, the anchor point
// mirrors with the drawing and the glyphs do not (mirrored text would be
// unreadable). Align follows the reading direction there: Start is the text's
// right-hand end, which keeps a label on the same side of its tick as the
// rest of the mirrored drawing.
//
//	target    element
//	SVG       <text> with text-anchor, dominant-baseline, and a CSS scale
//	          about the anchor for the size and the mirror
//	Compose   TextMeasurer + DrawScope.drawText at the aligned top-left
//	SwiftUI   GraphicsContext.draw(Text, at:, anchor:)
//
// # Gap
//
// Gap holds a start- or end-aligned text that many layout units away from
// X, in the direction the text runs: past X for Start, short of it for End.
// It is in layout units, like Size, because what it keeps apart is the text
// and the thing at X (a bar's tip, a tick), whose distance should read the
// same at every scale. A viewBox offset would be squeezed and stretched with
// the drawing. A Middle text ignores it.
//
// # Fallback: a second place, for text that would not fit
//
// Only the host knows how wide a run of text comes out and how wide the
// canvas is drawn, so only the host can tell whether a label fits where it
// was put. A Fallback names a second place for it, and the host picks
// between the two at draw time, each time the canvas is laid out:
//
//	the text at (X, Align) lies inside the canvas's box     → there
//	else at (Fallback.X, Fallback.Align) it lies inside the
//	box and inside Fallback's span, when it has one         → there, in Fallback.Fill
//	else                                                    → at X, as if there were no Fallback
//
// A bar chart's value is the case it was made for: just past the bar's tip
// when the plot has room there, else inside the bar against its end, in an
// ink that reads on the bar. The span keeps the inside place from being
// taken when the label is longer than the bar. Without it, the label would
// run past the bar's foot onto the plot, in an ink chosen for the bar.
//
//	Text:     &CanvasText{X: tip, Align: CanvasAlignStart, Gap: 4, ...}
//	Fallback: &CanvasTextFallback{X: tip, Align: CanvasAlignEnd,
//	                              Fill: inkOnTheBar, From: zero, To: tip}
//
// "Inside" is horizontal only: the box's left and right edges, in layout
// units, with half a unit's grace so that a label which exactly fits is not
// moved over a rounding error. Y is the same in both places. The rule is
// CanvasTextPlacement, which every native host restates and
// internal/canvasfixture holds them to.
//
//	target    measures                       draws the fallback by
//	web       <text>.getComputedTextLength   rewriting the <text>'s
//	          and the <svg>'s client width,  attributes from the fallback's
//	          on every resize                props (htmlout.CanvasTextFallbackProps)
//	Compose   the TextMeasurer's layout      drawing at the place it chose
//	SwiftUI   the resolved Text's measure    drawing at the place it chose
//	htmlout   nothing: no script runs in a static export, and CSS cannot
//	          measure text, so it draws the text at X
type CanvasText struct {
	// X and Y are the anchor point, in viewBox units.
	X, Y float64

	// Content is the text. A newline does not start a new line; it is drawn
	// as the platform draws a newline inside one line.
	Content string

	// Size is the font size in layout units; 0 means 12.
	Size float64

	// Bold draws the text in the platform font's bold weight.
	Bold bool

	// Align is the horizontal anchor; the zero value is CanvasAlignStart.
	Align CanvasAlign

	// VAlign is the vertical anchor; the zero value is CanvasVAlignMiddle,
	// which centres the line on Y.
	VAlign CanvasVAlign

	// Gap is the distance, in layout units, between X and the aligned edge
	// of the text. See "Gap" above. 0 or less is none.
	Gap float64

	// Fallback, when set, is where the host draws the text instead if it
	// would not fit inside the canvas's box at X. See "Fallback" above.
	Fallback *CanvasTextFallback
}

// CanvasTextFallback is a CanvasText's second place, used when the text would
// not fit at its first. See "Fallback" on CanvasText.
type CanvasTextFallback struct {
	// X is the anchor's x in the second place, in viewBox units. Y and Gap
	// are the text's own.
	X float64

	// Align is the horizontal anchor in the second place.
	Align CanvasAlign

	// Fill is the glyphs' colour in the second place. "" keeps the shape's
	// Fill.
	Fill string

	// From and To are two x positions, in viewBox units and in either order,
	// between which the text must also lie for the second place to be used:
	// a bar's foot and tip, for a label inside the bar. Equal values, the
	// zero value among them, leave the canvas's box as the only bound.
	From, To float64
}

// CanvasAlign is which part of a CanvasText sits on its X.
type CanvasAlign string

const (
	CanvasAlignStart  CanvasAlign = "start" // the default
	CanvasAlignMiddle CanvasAlign = "middle"
	CanvasAlignEnd    CanvasAlign = "end"
)

// CanvasVAlign is which part of a CanvasText's line sits on its Y.
type CanvasVAlign string

const (
	CanvasVAlignMiddle CanvasVAlign = "middle" // the default
	CanvasVAlignTop    CanvasVAlign = "top"
	CanvasVAlignBottom CanvasVAlign = "bottom"
)

// textNode is the wire form of a text shape. As with node, only set fields
// are written:
//
//	text     the content, always present
//	at       [x, y] in viewBox units, rounded to the canvas's places
//	size     layout units, always present (12 when unset)
//	fill     the glyphs' colour; absent paints nothing
//	bold     true, only when set
//	align    "middle" | "end", absent for start
//	valign   "top" | "bottom", absent for middle
//	gap      layout units, only when positive
//	clip     path ops, as Shape.Clip
//
// and, only with a Fallback, its fields as flat keys beside them. They are
// flat rather than one nested object so that each host reads them the way it
// reads "align" and "fill", with no second decoder, and a change to one of
// them patches one key, as the gradient keys do:
//
//	fallbackAt     the fallback's x in viewBox units, rounded as "at" is;
//	               its presence is what says the text has a fallback
//	fallbackAlign  "middle" | "end", absent for start
//	fallbackFill   the fallback's colour; absent keeps "fill"
//	fallbackSpan   [from, to] in viewBox units, absent when they are equal
func (s Shape) textNode(places int) *Node {
	t := s.Text
	scale := math.Pow(10, float64(places))
	round := func(v float64) float64 { return math.Round(v*scale) / scale }
	size := t.Size
	if size <= 0 {
		size = 12
	}
	props := map[string]any{
		"text": t.Content,
		"at":   []float64{round(t.X), round(t.Y)},
		"size": size,
	}
	if s.Fill != "" {
		props["fill"] = s.Fill
	}
	if t.Bold {
		props["bold"] = true
	}
	if t.Align == CanvasAlignMiddle || t.Align == CanvasAlignEnd {
		props["align"] = string(t.Align)
	}
	if t.VAlign == CanvasVAlignTop || t.VAlign == CanvasVAlignBottom {
		props["valign"] = string(t.VAlign)
	}
	// NaN fails the > test, so only a real, positive gap is written. An
	// infinite one would push the text off every box; it is dropped too.
	if t.Gap > 0 && !math.IsInf(t.Gap, 0) {
		props["gap"] = t.Gap
	}
	if f := t.Fallback; f != nil {
		props["fallbackAt"] = round(f.X)
		if f.Align == CanvasAlignMiddle || f.Align == CanvasAlignEnd {
			props["fallbackAlign"] = string(f.Align)
		}
		if f.Fill != "" {
			props["fallbackFill"] = f.Fill
		}
		// Compared after rounding, so two ends that round to one point write
		// no span rather than a zero-width one that nothing could fit in.
		if from, to := round(f.From), round(f.To); from != to {
			props["fallbackSpan"] = []float64{from, to}
		}
	}
	s.writeClip(props, places)
	return &Node{Type: "CanvasText", Props: props}
}

// canvasTextGrace is how far, in layout units, a text may cross an edge and
// still count as inside it (see "Fallback" on CanvasText). Half a unit: a
// label that fits exactly must not flip over a rounding difference between
// a host's measurement and its layout, and half a pixel over an edge is
// not visible.
const canvasTextGrace = 0.5

// CanvasTextPlacement is where a host draws a CanvasText that is w layout
// units wide, in a canvas box boxW wide whose x mapping is (sx, ox): the
// text's left edge in the box, and whether it took its Fallback. It is the
// rule "Fallback" on CanvasText describes, stated once here for the hosts to
// restate. internal/canvasfixture holds them to it.
//
// sx and ox are the mapping the host draws with: CanvasMapping's, passed
// through MirrorCanvasMapping when mirrored is true. Under a mirror, Start
// is the text's right-hand end. So the share of the width left of the anchor
// is reversed, and the gap pushes the other way:
//
//	align    share left of anchor   gap      mirrored: share   gap
//	start    0                      +Gap               1       −Gap
//	middle   ½                      0                  ½       0
//	end      1                      −Gap               0       +Gap
//
// The verdict does not depend on the mirror. A reflection about the box's
// centre maps the box onto itself, and every extent and span onto its mirror
// image. A host may therefore decide in either frame. Only the left edge it
// draws at differs.
//
// Y is not involved: both places share it, and "inside the box" is
// horizontal only.
func CanvasTextPlacement(t CanvasText, w, boxW, sx, ox float64, mirrored bool) (left float64, fallback bool) {
	gap := t.Gap
	if !(gap > 0) || math.IsInf(gap, 0) {
		gap = 0
	}
	// place is the text's [lo, hi] extent with its anchor at viewBox x.
	place := func(x float64, align CanvasAlign) (lo, hi float64) {
		share, push := 0.0, gap
		switch align {
		case CanvasAlignMiddle:
			share, push = 0.5, 0
		case CanvasAlignEnd:
			share, push = 1, -gap
		}
		if mirrored {
			share, push = 1-share, -push
		}
		lo = x*sx + ox + push - share*w
		return lo, lo + w
	}
	within := func(lo, hi, a, b float64) bool {
		return lo >= a-canvasTextGrace && hi <= b+canvasTextGrace
	}

	lo, hi := place(t.X, t.Align)
	f := t.Fallback
	if f == nil || within(lo, hi, 0, boxW) {
		return lo, false
	}
	flo, fhi := place(f.X, f.Align)
	a, b := 0.0, boxW
	if f.From != f.To {
		// Mapped, then ordered: under a mirror sx is negative and the span's
		// ends swap sides.
		s0, s1 := f.From*sx+ox, f.To*sx+ox
		a, b = max(a, min(s0, s1)), min(b, max(s0, s1))
	}
	if within(flo, fhi, a, b) {
		return flo, true
	}
	return lo, false
}

// writeClip writes the "clip" key for a shape with a Clip. A Clip with no
// ops is written as an empty list rather than left out: an empty clip path
// encloses nothing, so it hides the shape, which is what SVG paints for a
// <clipPath> with no children and what the natives' clip to an empty path
// does. Leaving it out would have drawn the shape unclipped instead.
func (s Shape) writeClip(props map[string]any, places int) {
	if s.Clip == nil {
		return
	}
	c := s.Clip.wire(places)
	if c == nil {
		c = []float64{}
	}
	props["clip"] = c
}

// node is the wire form of one shape. Only set fields are written, so an
// unchanged shape compares equal across passes and a solid, unfilled line
// costs four keys.
func (s Shape) node(places int) *Node {
	if s.Text != nil {
		return s.textNode(places)
	}
	props := map[string]any{}
	var d []float64
	if s.Path != nil {
		d = s.Path.wire(places)
	}
	// Always present, and never nil: a nil and an empty slice would compare
	// unequal across passes and patch a shape that did not change.
	if d == nil {
		d = []float64{}
	}
	props["d"] = d
	// A gradient that paints is written in place of "fill"; one that
	// normalises to a single colour is sent as that flat fill, so a renderer
	// never meets a degenerate gradient (see Gradient.wire). The two keys are
	// exclusive on the wire, which is what lets each renderer read "is there
	// a fill" as "fill or gradient".
	filled := false
	if g := s.FillGradient; g != nil {
		if flat, ok := g.wire(props, places, ""); ok {
			filled = true
		} else if flat != "" {
			props["fill"] = flat
			filled = true
		}
	}
	if !filled && s.Fill != "" {
		props["fill"] = s.Fill
		filled = true
	}
	// Only the non-default rule is written, like cap and join, and only with
	// a fill: a rule on an unfilled shape paints nothing.
	if filled && s.FillRule == FillEvenOdd {
		props["fillRule"] = string(FillEvenOdd)
	}
	// The stroke follows the fill's rule, under its own key prefix:
	// "strokeGradient…" or "stroke", never both, and a degenerate gradient
	// arrives as the flat stroke colour it reduces to.
	stroked := false
	if g := s.StrokeGradient; g != nil {
		if flat, ok := g.wire(props, places, "stroke"); ok {
			stroked = true
		} else if flat != "" {
			props["stroke"] = flat
			stroked = true
		}
	}
	if !stroked && s.Stroke != "" {
		props["stroke"] = s.Stroke
		stroked = true
	}
	if stroked {
		w := s.StrokeWidth
		if w <= 0 {
			w = 1
		}
		props["strokeWidth"] = w
		if s.Cap != "" && s.Cap != CapButt {
			props["cap"] = string(s.Cap)
		}
		if s.Join != "" && s.Join != JoinMiter {
			props["join"] = string(s.Join)
		}
		if len(s.Dash) > 0 {
			props["dash"] = append([]float64(nil), s.Dash...)
		}
	}
	s.writeClip(props, places)
	return &Node{Type: "CanvasShape", Props: props}
}

// Gradient is a fill that varies across a shape: linear along a line, or
// radial out from a centre. Build one with LinearGradientFill or RadialGradientFill
// and hand it to Shape.FillGradient or Shape.StrokeGradient.
//
// (The names carry "Fill" because core.LinearGradient already exists: an
// older helper that formats a CSS linear-gradient() string for a Style
// background, unrelated to Canvas.)
//
//	fade := core.LinearGradientFill(0, 0, 0, 100,
//	    core.Stop(0, "#2A78D666"),
//	    core.Stop(1, "#2A78D600"))
//	core.Shape{Path: area, FillGradient: fade}
//
// # Its geometry is in viewBox units, like the shapes'
//
// The points and radius are written in the same coordinate space as the paths
// they fill, and mapped onto the box by the same CanvasScale. So a gradient
// from y=0 to y=100 in a 100-unit-tall viewBox runs top to bottom of the box
// however tall the box is, and under CanvasStretch it stretches with the
// shapes: a radial gradient in a stretched canvas becomes an ellipse, and a
// diagonal linear one keeps its bands parallel to the diagonal *in viewBox
// space*. That is SVG's gradientUnits="userSpaceOnUse" under
// preserveAspectRatio="none", and the natives match it by giving the shader
// the viewport's own scale-and-offset matrix rather than mapping the end
// points (mapping only the points would keep the bands perpendicular on
// screen, which differs on a diagonal).
//
// One space for everything was chosen over the shape's own bounding box
// (SVG's objectBoundingBox): a chart's bands share one gradient that should
// line up across them, and a bounding box is a different frame per band.
//
// # Beyond the ends
//
// Past the first and last stop the end colours extend (pad): SVG's
// spreadMethod="pad", Compose's TileMode.Clamp, SwiftUI's default. Repeat and
// reflect are not offered.
//
// # Stops are normalised in Go, once
//
// Offsets are clamped to [0, 1] and each is raised to at least the one before
// it, which is the rule SVG applies to out-of-order stops; Android's shader
// leaves that case undefined, so it is decided here rather than per target.
// A gradient with no stops paints nothing, and one with a single stop — or
// whose line has no length, or whose radius is not positive — is sent as a
// flat fill in its last stop's colour, which is what SVG paints for the
// degenerate cases.
//
// # Fading to transparent
//
// Colours interpolate per channel, alpha included, and the targets do not all
// premultiply. Fade to the *same* hue at zero alpha ("#2A78D600"), not to
// "transparent" or "#00000000": interpolating toward transparent black would
// grey the middle on a target that does not premultiply.
//
//	target    element
//	SVG       <linearGradient> / <radialGradient>, userSpaceOnUse, in a
//	          leading <defs> the canvas's shapes refer to by id
//	Compose   LinearGradientShader / RadialGradientShader + local matrix
//	SwiftUI   GraphicsContext.Shading .linearGradient / .radialGradient,
//	          filled in a context carrying the viewport transform
type Gradient struct {
	// Kind is GradientLinear or GradientRadial.
	Kind GradientKind

	// Linear: the line the stops are laid along, from (X1, Y1) at offset 0 to
	// (X2, Y2) at offset 1.
	X1, Y1, X2, Y2 float64

	// Radial: offset 0 at the centre (CX, CY), offset 1 at radius R.
	CX, CY, R float64

	Stops []GradientStop
}

// GradientKind names a Gradient's geometry.
type GradientKind string

const (
	GradientLinear GradientKind = "linear"
	GradientRadial GradientKind = "radial"
)

// GradientStop is one colour at an offset along a gradient, 0 at its start
// and 1 at its end. Color is a CSS hex colour, as Shape.Fill is.
type GradientStop struct {
	Offset float64
	Color  string
}

// Stop is a GradientStop, for brevity at the call site.
func Stop(offset float64, color string) GradientStop {
	return GradientStop{Offset: offset, Color: color}
}

// LinearGradientFill runs from (x1, y1) to (x2, y2), in viewBox units.
func LinearGradientFill(x1, y1, x2, y2 float64, stops ...GradientStop) *Gradient {
	return &Gradient{Kind: GradientLinear, X1: x1, Y1: y1, X2: x2, Y2: y2, Stops: stops}
}

// RadialGradientFill runs out from (cx, cy) to radius r, in viewBox units.
func RadialGradientFill(cx, cy, r float64, stops ...GradientStop) *Gradient {
	return &Gradient{Kind: GradientRadial, CX: cx, CY: cy, R: r, Stops: stops}
}

// wire writes the gradient's keys into props and reports true when it paints
// as a gradient. When it does not, flat is the single colour it degenerates to
// ("" for one that paints nothing), and props is left untouched.
//
// The keys, all written together, for a fill (prefix ""):
//
//	gradient        "linear" | "radial"
//	gradientAt      [x1, y1, x2, y2] | [cx, cy, r]    viewBox units
//	gradientStops   [offset, ...]                    non-decreasing, in [0, 1]
//	gradientColors  [color, ...]                     one per offset
//
// and for a stroke (prefix "stroke") the same four as strokeGradient,
// strokeGradientAt, strokeGradientStops and strokeGradientColors. The fill's
// names stay unprefixed because they shipped first; a prefix rather than a
// nested object keeps every key a flat scalar or list, which is all the
// readers decode.
//
// Offsets and colours are two parallel flat lists rather than a list of
// pairs, because every reader of this wire (Kotlin, Swift, JS, Go's htmlout)
// decodes a flat list of one type without a type switch.
func (g *Gradient) wire(props map[string]any, places int, prefix string) (flat string, ok bool) {
	var offsets []float64
	var colors []string
	prev := 0.0
	for _, st := range g.Stops {
		if st.Color == "" {
			continue
		}
		o := math.Max(prev, math.Max(0, math.Min(1, st.Offset)))
		// Four places is a ten-thousandth of the gradient's length, finer
		// than any band a screen can show, and it keeps the offsets as short
		// on the wire as the coordinates.
		o = math.Round(o*1e4) / 1e4
		offsets = append(offsets, o)
		colors = append(colors, st.Color)
		prev = o
	}
	if len(colors) == 0 {
		return "", false
	}
	last := colors[len(colors)-1]
	if len(colors) == 1 {
		return last, false
	}

	scale := math.Pow(10, float64(places))
	round := func(v float64) float64 { return math.Round(v*scale) / scale }
	var at []float64
	switch g.Kind {
	case GradientRadial:
		at = []float64{round(g.CX), round(g.CY), round(g.R)}
		if at[2] <= 0 {
			return last, false
		}
	default:
		at = []float64{round(g.X1), round(g.Y1), round(g.X2), round(g.Y2)}
		if at[0] == at[2] && at[1] == at[3] {
			return last, false
		}
	}
	kind := GradientLinear
	if g.Kind == GradientRadial {
		kind = GradientRadial
	}
	props[GradientKey(prefix, "gradient")] = string(kind)
	props[GradientKey(prefix, "gradientAt")] = at
	props[GradientKey(prefix, "gradientStops")] = offsets
	props[GradientKey(prefix, "gradientColors")] = colors
	return "", true
}

// GradientKey is the wire key for one of a gradient's four names under a
// paint prefix: GradientKey("", "gradientAt") is "gradientAt", and
// GradientKey("stroke", "gradientAt") is "strokeGradientAt". Exported so
// htmlout reads the keys core writes by the same rule.
func GradientKey(prefix, name string) string {
	if prefix == "" || name == "" {
		return name
	}
	return prefix + string(name[0]-'a'+'A') + name[1:]
}

// FillRule is how a fill decides whether a point is inside a path whose
// subpaths overlap or wind around each other.
//
//	nonzero   inside when the path winds around the point a nonzero number
//	          of times, counting direction: a ring whose two circles run the
//	          same way fills solid, and one whose inner circle runs backwards
//	          has a hole
//	evenodd   inside when a ray from the point crosses the path an odd number
//	          of times, ignoring direction: any inner subpath is a hole
//
// Even-odd is the one to reach for when a shape has holes and its subpaths
// come from code that does not track direction, as core.Path's Arc and a
// data-built outline do not. Every target has both:
//
//	SVG       fill-rule="nonzero" | "evenodd"
//	Compose   PathFillType.NonZero | PathFillType.EvenOdd
//	SwiftUI   FillStyle(eoFill: false | true)
type FillRule string

const (
	FillNonZero FillRule = "nonzero"
	FillEvenOdd FillRule = "evenodd"
)

// Wire opcodes. The numbers after each are its operands:
//
//	0 x y                   move to
//	1 x y                   line to
//	2 x1 y1 x2 y2 x y       cubic Bézier to, via two control points
//	3                       close the subpath
//
// Held to the renderers by the canvas tests in mobile/verify and wasm/verify.
const (
	PathMove  = 0
	PathLine  = 1
	PathCubic = 2
	PathClose = 3
)

// Path is a sequence of subpaths built by chained calls. The builder methods
// mutate and return the receiver, so a Path should be finished before it is
// handed to a Shape: the node takes a copy when the Canvas renders, and a
// change after that is invisible (see Node immutability).
type Path struct {
	ops []float64

	// The current point and the start of the current subpath, which LineTo's
	// successors and Close need, and whether there is a current point at all.
	cx, cy float64
	sx, sy float64
	open   bool
}

// NewPath returns an empty path.
func NewPath() *Path { return &Path{} }

// MoveTo starts a new subpath at (x, y).
func (p *Path) MoveTo(x, y float64) *Path {
	p.ops = append(p.ops, PathMove, x, y)
	p.cx, p.cy, p.sx, p.sy, p.open = x, y, x, y, true
	return p
}

// LineTo draws a straight segment to (x, y). With no current point it moves
// there instead, which is what every platform's API does and what makes a
// polyline a single loop body.
func (p *Path) LineTo(x, y float64) *Path {
	if !p.open {
		return p.MoveTo(x, y)
	}
	p.ops = append(p.ops, PathLine, x, y)
	p.cx, p.cy = x, y
	return p
}

// CubicTo draws a cubic Bézier to (x, y) via control points (x1, y1) and
// (x2, y2).
func (p *Path) CubicTo(x1, y1, x2, y2, x, y float64) *Path {
	if !p.open {
		p.MoveTo(p.cx, p.cy)
	}
	p.ops = append(p.ops, PathCubic, x1, y1, x2, y2, x, y)
	p.cx, p.cy = x, y
	return p
}

// QuadTo draws a quadratic Bézier to (x, y) via control point (qx, qy). It is
// sent as the cubic that traces the identical curve: each cubic control point
// sits two thirds of the way from an end point to the quadratic one.
func (p *Path) QuadTo(qx, qy, x, y float64) *Path {
	x0, y0 := p.cx, p.cy
	return p.CubicTo(
		x0+2.0/3.0*(qx-x0), y0+2.0/3.0*(qy-y0),
		x+2.0/3.0*(qx-x), y+2.0/3.0*(qy-y),
		x, y,
	)
}

// Arc draws part of a circle centred on (cx, cy) with radius r, starting at
// startDeg and sweeping sweepDeg. Angles are degrees clockwise from the
// positive x-axis (three o'clock) — clockwise on screen, the same sense as
// core.Rotate — and a negative sweep goes anticlockwise.
//
// If the path has a current point, a straight line joins it to the arc's
// start, so a pie wedge is MoveTo(centre).Arc(...).Close(). Otherwise the arc
// starts a new subpath.
//
// # How it is approximated
//
// The sweep is split into segments of at most 90°, and each becomes the cubic
// whose control points lie on the tangents at its ends, at distance
// k = 4/3 · tan(θ/4) · r. That k makes the curve's midpoint lie exactly on the
// circle; the worst radial error for a 90° segment is about 0.027% of r, below
// a pixel for any radius a phone can show.
//
//	P1 ──k── C1
//	           ╲         C1 = P1 + k · tangent(P1)
//	            C2       C2 = P2 − k · tangent(P2)
//	             │
//	             P2
func (p *Path) Arc(cx, cy, r, startDeg, sweepDeg float64) *Path {
	if r <= 0 || sweepDeg == 0 {
		return p
	}
	// A sweep past a full turn draws the circle once; more would only
	// overdraw it, and an unbounded segment count is a way to stall a render.
	sweepDeg = math.Max(-360, math.Min(360, sweepDeg))

	a0 := startDeg * math.Pi / 180
	x0, y0 := cx+r*math.Cos(a0), cy+r*math.Sin(a0)
	if p.open {
		p.LineTo(x0, y0)
	} else {
		p.MoveTo(x0, y0)
	}

	segments := int(math.Ceil(math.Abs(sweepDeg)/90 - 1e-9))
	step := sweepDeg / float64(segments) * math.Pi / 180
	k := 4.0 / 3.0 * math.Tan(step/4)
	for i := range segments {
		t0 := a0 + float64(i)*step
		t1 := t0 + step
		c0, s0 := math.Cos(t0), math.Sin(t0)
		c1, s1 := math.Cos(t1), math.Sin(t1)
		// The tangent of (cos t, sin t) is (−sin t, cos t); k carries the
		// sweep's sign, so an anticlockwise segment's controls point back
		// along it.
		p.CubicTo(
			cx+r*(c0-k*s0), cy+r*(s0+k*c0),
			cx+r*(c1+k*s1), cy+r*(s1-k*c1),
			cx+r*c1, cy+r*s1,
		)
	}
	return p
}

// Close joins the current point back to the start of the subpath. A later
// LineTo continues from that start, as it does on every platform.
func (p *Path) Close() *Path {
	if !p.open {
		return p
	}
	p.ops = append(p.ops, PathClose)
	p.cx, p.cy = p.sx, p.sy
	return p
}

// wire returns a copy of the ops with coordinates rounded to places decimal
// places. Opcodes are small integers and round to themselves.
func (p *Path) wire(places int) []float64 {
	if len(p.ops) == 0 {
		return nil
	}
	scale := math.Pow(10, float64(places))
	out := make([]float64, len(p.ops))
	for i, v := range p.ops {
		out[i] = math.Round(v*scale) / scale
	}
	return out
}

// coordinatePlaces is how many decimal places a coordinate keeps for a
// viewBox whose larger side is extent: enough for 1/10000 of the drawing,
// which is finer than any screen can show and keeps the JSON short —
// 33.33333333333333 becomes 33.33 in a 100-unit box.
func coordinatePlaces(extent float64) int {
	return max(0, 4-int(math.Floor(math.Log10(extent))))
}

// Line is a single straight segment.
func Line(x1, y1, x2, y2 float64) *Path {
	return NewPath().MoveTo(x1, y1).LineTo(x2, y2)
}

// Polyline joins the points (x0, y0, x1, y1, ...) with straight segments. An
// odd trailing coordinate is ignored.
func Polyline(xy ...float64) *Path {
	p := NewPath()
	for i := 0; i+1 < len(xy); i += 2 {
		p.LineTo(xy[i], xy[i+1])
	}
	return p
}

// Rect is a closed rectangle with its top-left corner at (x, y).
func Rect(x, y, w, h float64) *Path {
	return NewPath().MoveTo(x, y).LineTo(x+w, y).LineTo(x+w, y+h).LineTo(x, y+h).Close()
}

// Circle is a closed circle, drawn clockwise from three o'clock.
func Circle(cx, cy, r float64) *Path {
	return NewPath().Arc(cx, cy, r, 0, 360).Close()
}

// Sector is a closed ring segment between radii inner and outer — a pie
// wedge when inner is 0, a donut segment otherwise. Angles are as for
// Path.Arc.
func Sector(cx, cy, inner, outer, startDeg, sweepDeg float64) *Path {
	p := NewPath()
	if inner <= 0 {
		return p.MoveTo(cx, cy).Arc(cx, cy, outer, startDeg, sweepDeg).Close()
	}
	// Out along the outer edge, back along the inner one: the Arc's joining
	// line is the wedge's far side.
	p.Arc(cx, cy, outer, startDeg, sweepDeg)
	p.Arc(cx, cy, inner, startDeg+sweepDeg, -sweepDeg)
	return p.Close()
}
