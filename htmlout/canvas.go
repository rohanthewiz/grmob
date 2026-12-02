package htmlout

import (
	"html"
	"strconv"
	"strings"

	"github.com/rohanthewiz/element"
	"github.com/rohanthewiz/grmob/core"
)

// core.Canvas, on the HTML side.
//
// # An <svg>, and its shapes are <path> children
//
// SVG is the browser's own vector primitive, and it already means exactly what
// core.Canvas means: a viewBox mapped onto a box, shapes painted in document
// order, fill then stroke. So the export is a transliteration rather than a
// drawing — each CanvasShape node is one <path>, which also keeps the patch
// addressing positional in the live runtime (a shape's element is the canvas's
// i-th child, the way a GridRow is a <pre>'s).
//
//	core.Canvas(100, 50, shapes, core.CanvasStretch)
//	    ↓
//	<svg viewBox="0 0 100 50" preserveAspectRatio="none"
//	     style="display:block; width:100%; aspect-ratio:100 / 50; …author…">
//	  <path d="M0 0L50 25" fill="none" stroke="#000" stroke-width="2"
//	        vector-effect="non-scaling-stroke"/>
//	</svg>
//
// # The chassis, and why it goes first
//
// An <svg> in HTML sizes like a replaced element whose default is 300 × 150,
// which matches nothing core promises. The chassis states core's rule instead —
// fill the width, take the viewBox's aspect ratio — ahead of the author's
// declarations, so a Width or Height the author set wins by coming later. Once
// both are set, CSS ignores aspect-ratio on its own, which is the same "a
// stated Height turns the ratio off" the natives implement by hand.
//
// overflow:visible, because a stroke centred on the viewBox's edge (a chart's
// baseline at y = h) is half outside it, and an <svg> clips at its box by
// default where the natives' canvases do not.

// canvasChassis is the fixed CSS of a Canvas, as a function of its viewBox
// and of whether it holds text.
//
// A core.CanvasMirrorsRTL canvas adds `scale: var(--grmob-inline, 1) 1`: the
// individual property, so it composes with Rotate's `transform` and
// Translate's `translate` instead of replacing either, and the custom property
// core.TranslateDirectionCSS sets to -1 under dir="rtl", so the drawing
// reflects about its box's centre only in a right-to-left document. The WASM
// runtime's applyCanvasProps writes the same declaration.
//
// A canvas holding text adds CanvasTextContainment, which both web targets
// write, and then canvasTextScaleVars, which only this exporter writes. See
// CanvasTextContainment for both.
func canvasChassis(node *core.Node) string {
	props := node.Props
	css := "display:block; width:100%; overflow:visible; aspect-ratio:" +
		formatNumber(props["vw"]) + " / " + formatNumber(props["vh"])
	if m := CanvasMirrorScale(props); m != "" {
		css += "; scale:" + m
	}
	if c := CanvasTextContainment(node); c != nil {
		decls := []string{css}
		for i := 0; i+1 < len(c); i += 2 {
			decls = append(decls, c[i]+":"+c[i+1])
		}
		decls = append(decls, canvasTextScaleVars(props))
		css = strings.Join(decls, "; ")
	}
	return css
}

// canvasTextContainment is CanvasTextContainment's answer for a canvas that
// holds text. A package variable rather than a literal in the function so the
// tests can name it; nothing writes to it.
var canvasTextContainment = []string{
	"container-type", "size",
	"contain-intrinsic-size", "300px 150px",
}

// CanvasTextContainment is the declarations, as name/value pairs, that make
// a Canvas holding text a CSS size container, or nil for a canvas that holds
// none. Both web targets write them: this exporter in canvasChassis, the
// WASM runtime in syncCanvasTextScale, which wasm/verify holds to this list.
// Exported for that check.
//
// # Why the <svg> is a container
//
// A CanvasText is written at its layout size and scaled back by the inverse
// of the viewBox mapping, --grmob-canvas-ix and -iy (see CanvasTextAttrs).
// Those are vw/W and vh/H for a W × H box, and CSS can only state W and H
// as numbers inside a size container, through its query units: 100cqw is W
// as a length, and tan(atan2(100cqw, 1px)) is W as a number. So the export
// can give the text its size with no script once the <svg> is a container:
//
//	<svg style="…; container-type:size; contain-intrinsic-size:300px 150px;
//	            --grmob-canvas-ix:calc(100 / tan(atan2(100cqw, 1px))); …">
//	  <g><text style="…; scale:var(--grmob-canvas-ix, 1) …">
//	                           └─ substituted here, so the cq units are
//	                              resolved at the <text>, against the <svg>
//
// The variables are unregistered custom properties, which inherit as
// unresolved tokens, so cqw means the <svg>'s width where the <text> reads
// it and not the width of a container around the <svg>. No wrapper element
// is needed. tan(atan2()) rather than typed division (100px / 100cqw):
// the trigonometric functions reached every engine in 2023, within months
// of container queries, and typed arithmetic is much newer. Checked in
// headless Chrome 158 (2026-12-02): a 12 px label in stretched, fitted and
// mirrored canvases came out as wide as 12 px HTML text. Browser check 26
// (wasm/verify/browser.mjs) keeps that true.
//
// # Why size rather than inline-size, and what it costs
//
// inline-size would give cqw only. cqh is needed too: a stretched canvas's
// iy is vh/H, and a fitted one's scale is the smaller of W/vw and H/vh. H is
// the viewBox's ratio of W only when nothing else sizes the box, and a
// stated Height or a Row's stretch does.
//
// Size containment lays the box out as if it were empty, which changes two
// things:
//
//   - Its natural size becomes 0 × 0, where an <svg> without width or
//     height attributes has the default 300 × 150. A shrink-to-fit parent
//     (inline-block, max-content, an auto grid track, a table cell, an
//     absolutely positioned box) would collapse it to nothing.
//     contain-intrinsic-size:300px 150px gives the default back, and the
//     aspect-ratio still sets the height. Checked at 2:1, 15:8, 1:1 and 1:2:
//     every such parent laid out the same with and without containment.
//   - Its automatic minimum size in a flex container becomes 0. Without
//     containment, Chrome holds a width:100% canvas at its full width, so a
//     canvas beside a label in a Row overflows the Row, and one in a
//     fixed-height Column keeps its ratio and overflows the Column. With
//     containment it shrinks to fit: measured 300 → 241 wide beside a label
//     in a 300 px Row, and 150 → 70 tall in a 100 px Column with a 30 px
//     sibling. Under size containment neither contain-intrinsic-size
//     (300 px, or even 9999 px) nor min-width:min-content brought the
//     Row's case back. Chrome's old minimum is the parent's full width
//     (600 in a 600 px Row), which no fixed intrinsic size states. A
//     growing canvas with min-width:0
//     (comps.BarChart's plot) and a canvas in block flow (the tutorial's
//     week chart) lay out the same either way.
//
// The second is why the WASM runtime writes the containment too, though
// it measures the box itself and needs no query units: a text canvas then
// lays out alike on both web targets. It is written only on a canvas that
// holds text, because only text reads the units; a canvas without text
// keeps the layout every canvas had before.
func CanvasTextContainment(node *core.Node) []string {
	for _, c := range node.Children {
		if c.Type == "CanvasText" {
			return canvasTextContainment
		}
	}
	return nil
}

// canvasTextScaleVars is --grmob-canvas-ix and -iy as container-unit
// expressions, for a static export, which has no script to measure the
// <svg> with. The live runtime writes the same two properties as numbers
// from its ResizeObserver (applyCanvasTextScale), so it never writes
// these. The two are the same arithmetic, core.CanvasMapping's scale
// inverted:
//
//	CanvasStretch  ix = vw / W               iy = vh / H
//	CanvasFit      ix = iy = max(vw / W, vh / H)    (1 / min(W/vw, H/vh))
//
// with W and H the <svg>'s box as numbers of px (see CanvasTextContainment
// for why tan(atan2()) is how CSS says that).
//
// A box with no width or height divides by zero. CSS clamps the infinity to
// the largest number it holds rather than failing, and a box with no area
// paints nothing, so no text is drawn at that scale (checked headless). A
// browser without container query units cannot resolve the expressions.
// There the text's scale and gap are invalid at computed-value time, so it
// draws at the drawing's own scale with no gap.
func canvasTextScaleVars(props map[string]any) string {
	side := func(v any) string {
		f, _ := v.(float64)
		if f <= 0 {
			// core.CanvasMapping's rule for a non-positive side.
			f = 100
		}
		return strconv.FormatFloat(f, 'g', -1, 64)
	}
	vw, vh := side(props["vw"]), side(props["vh"])
	const w, h = "tan(atan2(100cqw, 1px))", "tan(atan2(100cqh, 1px))"
	ix := "calc(" + vw + " / " + w + ")"
	iy := "calc(" + vh + " / " + h + ")"
	if getStr(props["scale"]) != string(core.CanvasStretch) {
		ix = "max(" + vw + " / " + w + ", " + vh + " / " + h + ")"
		iy = ix
	}
	return "--grmob-canvas-ix:" + ix + "; --grmob-canvas-iy:" + iy
}

// CanvasMirrorScale is the value of a Canvas's CSS `scale` property: the
// reflection for a core.CanvasMirrorsRTL canvas, "" for every other one.
// Exported so wasm/verify can hold the runtime's applyCanvasProps to the
// string this exporter writes.
func CanvasMirrorScale(props map[string]any) string {
	if props["mirror"] == true {
		return "var(--grmob-inline, 1) 1"
	}
	return ""
}

// preserveAspectRatio is the SVG spelling of a core.CanvasScale. Anything but
// "stretch" is fit, the default core writes and the only other value.
func preserveAspectRatio(scale string) string {
	if scale == string(core.CanvasStretch) {
		return "none"
	}
	return "xMidYMid meet"
}

// renderCanvas writes the <svg>, its gradients, and its shapes.
//
// # Gradients live in a leading <defs>, not inside their <path>
//
// SVG 2 allows a paint server as a child of the shape it paints, which would
// have kept each shape one self-contained element. Chrome does not resolve
// one there (a url(#id) fill pointing into a <path> paints nothing; checked
// headless), so the gradients go where every browser finds them: a <defs> at
// the head of the <svg>.
//
//	<svg viewBox="0 0 100 50">
//	  <defs data-grmob-chrome="gradients">          ← chrome: no node path
//	    <linearGradient id="grmob-root-0-fill-0" gradientUnits="userSpaceOnUse" …>
//	      <stop offset="0" stop-color="#2A78D666"/> …
//	  </defs>
//	  <path d="…" fill="url(#grmob-root-0-fill-0)"/>  ← still the canvas's
//	  <path d="…" stroke="…"/>                           i-th *node* child
//	</svg>
//
// It is marked data-grmob-chrome like a TabView's bar, which is how the live
// runtime's add-child patches skip it (chromeOffset), and it is written only
// when some shape has a gradient, so a flat canvas exports as it always did.
//
// Servers are written shape by shape, each shape's fill gradient before its
// stroke gradient — the order the runtime's syncCanvasGradients rebuilds them
// in, which is what lets wasm/verify compare the two <defs> child by child.
func renderCanvas(b *element.Builder, node *core.Node, attrs []string, path string) {
	lead := []string{
		"viewBox", "0 0 " + formatNumber(node.Props["vw"]) + " " + formatNumber(node.Props["vh"]),
		"preserveAspectRatio", preserveAspectRatio(getStr(node.Props["scale"])),
	}
	e := b.Ele("svg", withLead(attrs, lead...)...)
	var defs element.Element
	open := false
	server := func(tag string, gattrs []string, stops [][]string) {
		if tag == "" {
			return
		}
		if !open {
			defs, open = b.Ele("defs", "data-grmob-chrome", "gradients"), true
		}
		// The server's own tags are written by hand, because the element
		// builder lowercases every tag name and SVG's are camelCase. An HTML
		// parser restores "linearGradient" in foreign content, so a browser
		// never noticed, but an XML reader of the export (XHTML, an SVG
		// extracted from it, an image pipeline) matches names exactly and
		// would find no gradient. <stop> is lowercase already and goes
		// through the builder.
		writeSVGOpen(b, tag, gattrs)
		for _, st := range stops {
			b.Ele("stop", st...).R()
		}
		_ = b.WriteString("</" + tag + ">")
	}
	// A clip is a <clipPath> holding one <path>, written after the shape's
	// gradients. clipPathUnits is spelled out although userSpaceOnUse is its
	// default, so a reader of the export sees the unit core.Shape.Clip
	// documents without knowing SVG's defaults.
	clip := func(id string, d string, ok bool) {
		if !ok {
			return
		}
		if !open {
			defs, open = b.Ele("defs", "data-grmob-chrome", "gradients"), true
		}
		writeSVGOpen(b, "clipPath", []string{"id", id, "clipPathUnits", "userSpaceOnUse"})
		b.Ele("path", "d", d).R()
		_ = b.WriteString("</clipPath>")
	}
	for i, c := range node.Children {
		server(CanvasGradient(c.Props, CanvasGradientID(path, i)))
		server(CanvasStrokeGradient(c.Props, CanvasStrokeGradientID(path, i)))
		id := CanvasClipID(path, i)
		d, ok := CanvasClip(c.Props)
		clip(id, d, ok)
	}
	if open {
		defs.R()
	}
	mirror := node.Props["mirror"] == true
	for i, c := range node.Children {
		if c.Type == "CanvasText" {
			// Directly rather than through renderNode, because a text's
			// attributes depend on the canvas (whether it mirrors), which
			// renderNode's per-node view cannot see. A text shape has no
			// style, label or callbacks for renderNode to add.
			renderCanvasText(b, c, CanvasClipID(path, i), mirror)
			continue
		}
		renderNode(b, c, imposed{}, childPath(path, i))
	}
	e.R()
}

// CanvasClipID is the document id of shape i's <clipPath>, scoped by the
// canvas's node path as CanvasGradientID is: "grmob-root-0-clip-2". The
// runtime restates it as canvasGradientId with the "clip" kind.
func CanvasClipID(canvasPath string, i int) string {
	return tabScope(canvasPath) + "-clip-" + strconv.Itoa(i)
}

// CanvasClip is the path data of a shape's clip (core.Shape.Clip) and
// whether it has one. An empty clip is still a clip, of nothing: its
// <clipPath> holds a <path d=""> and hides the shape, which is what core
// writes an empty list to mean.
func CanvasClip(props map[string]any) (d string, ok bool) {
	v, ok := props["clip"]
	if !ok {
		return "", false
	}
	return PathData(floats(v)), true
}

// renderCanvasText writes one CanvasText: a <g> carrying the clip, around the
// <text>. See CanvasTextAttrs for why there are two elements.
func renderCanvasText(b *element.Builder, node *core.Node, clipID string, mirror bool) {
	group, text := CanvasTextAttrs(node.Props, clipID, mirror)
	b.Ele("g", group...).R(
		b.Ele("text", text...).TE(getStr(node.Props["text"])),
	)
}

// CanvasTextAttrs is the attribute lists for one CanvasText's wrapper <g>
// and its <text>, as name/value pairs in a fixed order. Exported so
// wasm/verify can hold the runtime's canvasTextAttrs to it.
//
//	<g clip-path="url(#grmob-root-0-clip-3)">          ← the clip, if any
//	  <text x="50" y="12" font-size="14" text-anchor="middle"
//	        dominant-baseline="central" fill="#222" direction="ltr"
//	        style="transform-box:view-box; transform-origin:50px 12px;
//	               scale:var(--grmob-canvas-ix, 1) var(--grmob-canvas-iy, 1)">12</text>
//	</g>
//
// # Why the size is a CSS scale
//
// Inside the <svg>, every length is in viewBox units and is scaled by the
// viewBox mapping, font-size included. core.CanvasText's Size is in layout
// units, as a stroke's width is, and SVG has no non-scaling-size that any
// browser implements. So the font is written at its layout size and the
// <text> is scaled back by the inverse of the mapping, about its own anchor
// point: the anchor stays where the drawing put it and the glyphs come out at
// Size. --grmob-canvas-ix and -iy are 1/sx and 1/sy, set on the <svg>. The
// live runtime writes them as numbers and rewrites them as the box resizes
// (syncCanvasTextScale). A static export has no script, so canvasChassis
// writes them as container-unit expressions that the browser resolves against
// the <svg>'s box (see CanvasTextContainment). The fallback of 1 is the
// drawing's own scale, for a <text> outside any canvas.
//
// # Why the clip is on a wrapper
//
// clip-path with clipPathUnits="userSpaceOnUse" is resolved in the user
// space of the element that references it, *after* that element's own
// transform. On the <text> it would be scaled by the counter-scale above and
// land somewhere else (checked headless: a clip at x ≤ 50 cut a centred label
// on both sides). The <g> has no transform, so its user space is the
// canvas's and the clip lands where core.Shape.Clip put it.
//
// # Mirroring
//
// In a core.CanvasMirrorsRTL canvas the <svg> is reflected by a CSS scale of
// var(--grmob-inline, 1). Text multiplies its own x scale by the same
// variable, which reflects the glyphs back about the anchor, and it inherits
// the document's direction, which makes text-anchor's start the right-hand
// end under dir="rtl". Together: the anchor mirrors, the glyphs read
// normally, and a start-aligned label grows away from its tick in reading
// order, which is what core.CanvasText documents. A canvas that does not
// mirror pins direction="ltr", so its labels sit where they were drawn in
// either document direction.
//
// # The gap is a translate in the drawing's frame
//
// core.CanvasText.Gap is in layout units and pushes the text away from its
// anchor in the direction it runs. It is written as the CSS translate
// property, which applies after the counter-scale and so is in the
// <svg>'s user units. That makes it G·ix of them, G layout units on
// screen: calc(G * var(--grmob-canvas-ix, 1) * 1px).
//
// Its sign is +G for start and −G for end, and it needs no reflection
// term, unlike the scale. In the drawing's own (unreflected) frame a start
// text always runs towards +x. Under dir="ltr" it does so plainly. Under
// dir="rtl" in a mirroring canvas, its start is its right-hand end, so its
// glyphs run leftwards in their own frame. The x scale's −1 turns that
// back towards +x of the drawing, which the <svg>'s reflection then shows
// leftwards on screen. So the push the gap needs is towards +x of the drawing
// in every document direction.
// A per-glyph dx attribute could not say that: it is in the text's own frame,
// whose sense the direction flips.
//
// # A fallback is drawn by the live runtime only
//
// These attributes are the text at its first place. A text with a fallback
// (core.CanvasText.Fallback) is moved to its second by the live runtime,
// which measures the <text> and the <svg> and rewrites the attributes from
// CanvasTextFallbackProps. A static export has no script to measure with,
// so it shows the first place. CSS cannot stand in here as it does for the
// scale: choosing a place needs the text's width, and no CSS unit or query
// reports how wide a run of text is drawn.
func CanvasTextAttrs(props map[string]any, clipID string, mirror bool) (group, text []string) {
	if _, ok := CanvasClip(props); ok {
		group = []string{"clip-path", "url(#" + clipID + ")"}
	}
	at := floats(props["at"])
	x, y := 0.0, 0.0
	if len(at) == 2 {
		x, y = at[0], at[1]
	}
	num := func(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }
	anchor := "start"
	switch getStr(props["align"]) {
	case "middle", "end":
		anchor = getStr(props["align"])
	}
	baseline := "central"
	switch getStr(props["valign"]) {
	case "top":
		baseline = "text-before-edge"
	case "bottom":
		baseline = "text-after-edge"
	}
	text = []string{
		"x", num(x), "y", num(y),
		"font-size", formatNumber(props["size"]),
		"text-anchor", anchor,
		"dominant-baseline", baseline,
	}
	if props["bold"] == true {
		text = append(text, "font-weight", "700")
	}
	fill := getStr(props["fill"])
	if fill == "" {
		fill = "none"
	}
	text = append(text, "fill", fill)
	sx := "var(--grmob-canvas-ix, 1)"
	if mirror {
		sx = "calc(var(--grmob-inline, 1) * var(--grmob-canvas-ix, 1))"
	} else {
		text = append(text, "direction", "ltr")
	}
	style := "transform-box:view-box; transform-origin:" + num(x) + "px " + num(y) + "px; scale:" +
		sx + " var(--grmob-canvas-iy, 1)"
	if gap, ok := props["gap"].(float64); ok && gap > 0 && anchor != "middle" {
		if anchor == "end" {
			gap = -gap
		}
		style += "; translate:calc(" + num(gap) + " * var(--grmob-canvas-ix, 1) * 1px) 0"
	}
	text = append(text, "style", style)
	return group, text
}

// CanvasTextFallbackProps is a CanvasText's props with its fallback place
// (core.CanvasText.Fallback) put in for its first: "at" moved to the
// fallback's x, "align" to its alignment, and "fill" to its colour when it
// has one. The fallback keys themselves are dropped, so the result reads as a
// text with no second place. ok is false for a text without a fallback.
//
// It is what the live runtime draws once it has measured the text and found
// that it does not fit at its first place (canvasTextFallbackProps restates
// it), and what wasm/verify holds that rewrite to: CanvasTextAttrs of these
// props.
func CanvasTextFallbackProps(props map[string]any) (map[string]any, bool) {
	at, ok := props["fallbackAt"].(float64)
	if !ok {
		return nil, false
	}
	out := make(map[string]any, len(props))
	for k, v := range props {
		switch k {
		case "fallbackAt", "fallbackAlign", "fallbackFill", "fallbackSpan":
			continue
		}
		out[k] = v
	}
	y := 0.0
	if a := floats(props["at"]); len(a) == 2 {
		y = a[1]
	}
	out["at"] = []float64{at, y}
	delete(out, "align")
	if a := getStr(props["fallbackAlign"]); a != "" {
		out["align"] = a
	}
	if f := getStr(props["fallbackFill"]); f != "" {
		out["fill"] = f
	}
	return out, true
}

// writeSVGOpen writes an opening tag whose name keeps its case. Attribute
// values are escaped with html.EscapeString, a superset of what the builder
// escapes (it quotes only '"'), so nothing written here is less safe than a
// b.Ele call.
func writeSVGOpen(b *element.Builder, tag string, attrs []string) {
	var sb strings.Builder
	sb.WriteString("<" + tag)
	for i := 0; i+1 < len(attrs); i += 2 {
		sb.WriteString(" " + attrs[i] + `="` + html.EscapeString(attrs[i+1]) + `"`)
	}
	sb.WriteString(">")
	_ = b.WriteString(sb.String())
}

// renderCanvasShape writes one <path>. The attribute set is CanvasShapeAttrs,
// which the WASM runtime restates as canvasShapeAttrs in grmob-runtime.js.
// path is the shape's own node path; its parent's is everything before the
// last slash, which is what the gradient id is scoped by.
func renderCanvasShape(b *element.Builder, node *core.Node, attrs []string, path string) {
	canvas, i := path, 0
	if slash := strings.LastIndexByte(path, '/'); slash >= 0 {
		canvas = path[:slash]
		i, _ = strconv.Atoi(path[slash+1:])
	}
	b.Ele("path", withLead(attrs, CanvasShapeAttrs(node.Props,
		CanvasGradientID(canvas, i), CanvasStrokeGradientID(canvas, i), CanvasClipID(canvas, i))...)...).R()
}

// CanvasGradientID is the document id of the gradient shape i of the canvas
// at canvasPath fills with: the canvas's tab-style scope plus "-fill-i", so
// "root/0" shape 2 is "grmob-root-0-fill-2". Scoped by node path because a
// path is unique in the document, which an id must be, and because it is the
// one name both web targets can derive without talking to each other. The
// runtime restates it as canvasGradientId.
func CanvasGradientID(canvasPath string, i int) string {
	return tabScope(canvasPath) + "-fill-" + strconv.Itoa(i)
}

// CanvasStrokeGradientID is CanvasGradientID's twin for the shape's stroke
// gradient: "-stroke-i" in place of "-fill-i", so one shape can carry both.
// The runtime restates it as canvasGradientId with the "stroke" kind.
func CanvasStrokeGradientID(canvasPath string, i int) string {
	return tabScope(canvasPath) + "-stroke-" + strconv.Itoa(i)
}

// CanvasGradient is the paint-server element for a shape's gradient props
// (see core.Gradient's wire keys): the tag, its attributes, and one attribute
// list per <stop>. tag is "" when the shape has no gradient, or when the keys
// are malformed (mismatched stop and colour counts, wrong geometry length),
// in which case the shape paints no fill rather than a wrong one.
//
// gradientUnits="userSpaceOnUse" puts the geometry in viewBox units, which is
// the contract core.Gradient states; SVG's default, objectBoundingBox, would
// read (0, 0)–(1, 1) as the shape's own bounds.
func CanvasGradient(props map[string]any, id string) (tag string, attrs []string, stops [][]string) {
	return canvasPaintServer(props, "", id)
}

// CanvasStrokeGradient is CanvasGradient for the shape's stroke gradient keys
// (strokeGradient, strokeGradientAt, ...), with the same malformed-keys rule:
// no element, and the stroke falls to none.
//
// userSpaceOnUse holds for a stroke under vector-effect="non-scaling-stroke"
// too: Chrome maps the gradient in the viewBox's space while keeping the
// stroke's width unscaled (checked headless, including a radial under
// preserveAspectRatio="none"), which is the split core.Shape documents.
func CanvasStrokeGradient(props map[string]any, id string) (tag string, attrs []string, stops [][]string) {
	return canvasPaintServer(props, "stroke", id)
}

// canvasPaintServer reads the gradient keys under a paint prefix; see
// core.GradientKey.
func canvasPaintServer(props map[string]any, prefix, id string) (tag string, attrs []string, stops [][]string) {
	kind := getStr(props[core.GradientKey(prefix, "gradient")])
	at := floats(props[core.GradientKey(prefix, "gradientAt")])
	offsets := floats(props[core.GradientKey(prefix, "gradientStops")])
	colors := strs(props[core.GradientKey(prefix, "gradientColors")])
	if len(offsets) == 0 || len(offsets) != len(colors) {
		return "", nil, nil
	}
	num := func(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }
	switch {
	case kind == "linear" && len(at) == 4:
		tag = "linearGradient"
		attrs = []string{"id", id, "gradientUnits", "userSpaceOnUse",
			"x1", num(at[0]), "y1", num(at[1]), "x2", num(at[2]), "y2", num(at[3])}
	case kind == "radial" && len(at) == 3:
		tag = "radialGradient"
		attrs = []string{"id", id, "gradientUnits", "userSpaceOnUse",
			"cx", num(at[0]), "cy", num(at[1]), "r", num(at[2])}
	default:
		return "", nil, nil
	}
	for i, o := range offsets {
		stops = append(stops, []string{"offset", num(o), "stop-color", colors[i]})
	}
	return tag, attrs, stops
}

// strs reads a []string prop, accepting the []any a JSON-decoded node carries.
func strs(v any) []string {
	switch s := v.(type) {
	case []string:
		return s
	case []any:
		out := make([]string, 0, len(s))
		for _, e := range s {
			str, ok := e.(string)
			if !ok {
				return nil
			}
			out = append(out, str)
		}
		return out
	}
	return nil
}

// CanvasShapeAttrs is the SVG attribute list for one CanvasShape's props, as
// name/value pairs in a fixed order. Exported so wasm/verify can hold the
// runtime's copy to it.
//
// fill="none" is written for a shape with no fill because SVG's default fill
// is black — the one place the two vocabularies disagree about "unset".
//
// fillID and strokeID are the ids CanvasGradient's and CanvasStrokeGradient's
// elements carry for this shape (see CanvasGradientID and
// CanvasStrokeGradientID); a shape with a well-formed gradient paints with a
// reference to it. A malformed one falls to fill="none" (or no stroke), as no
// element is written for it and a reference to nothing would paint black in
// some engines rather than nothing.
//
// clipID is the id of the shape's <clipPath> (CanvasClipID); a shape with a
// clip refers to it right after its path data.
func CanvasShapeAttrs(props map[string]any, fillID, strokeID, clipID string) []string {
	out := []string{"d", PathData(floats(props["d"]))}
	if _, ok := CanvasClip(props); ok {
		out = append(out, "clip-path", "url(#"+clipID+")")
	}
	fill := getStr(props["fill"])
	if tag, _, _ := CanvasGradient(props, fillID); tag != "" {
		fill = "url(#" + fillID + ")"
	}
	if fill != "" {
		out = append(out, "fill", fill)
		if rule := getStr(props["fillRule"]); rule == "evenodd" {
			out = append(out, "fill-rule", rule)
		}
	} else {
		out = append(out, "fill", "none")
	}
	stroke := getStr(props["stroke"])
	if tag, _, _ := CanvasStrokeGradient(props, strokeID); tag != "" {
		stroke = "url(#" + strokeID + ")"
	}
	if stroke == "" {
		return out
	}
	out = append(out,
		"stroke", stroke,
		"stroke-width", formatNumber(props["strokeWidth"]),
		// Strokes are layout units on every target; see core.Canvas.
		"vector-effect", "non-scaling-stroke",
	)
	if v := getStr(props["cap"]); v != "" {
		out = append(out, "stroke-linecap", v)
	}
	if v := getStr(props["join"]); v != "" {
		out = append(out, "stroke-linejoin", v)
	}
	if dash := floats(props["dash"]); len(dash) > 0 {
		parts := make([]string, len(dash))
		for i, d := range dash {
			parts[i] = strconv.FormatFloat(d, 'g', -1, 64)
		}
		out = append(out, "stroke-dasharray", strings.Join(parts, " "))
	}
	return out
}

// PathData turns core's flat path opcodes into an SVG path string. The
// opcodes are core.PathMove, PathLine, PathCubic and PathClose, and SVG has a
// command letter for each with the same operands in the same order, so this is
// a spelling change and nothing else. A truncated or unknown operation ends the
// path there: a renderer must not fail a drawing over one bad shape.
func PathData(ops []float64) string {
	var sb strings.Builder
	num := func(v float64) {
		sb.WriteString(strconv.FormatFloat(v, 'g', -1, 64))
	}
	for i := 0; i < len(ops); {
		var letter byte
		var operands int
		switch ops[i] {
		case core.PathMove:
			letter, operands = 'M', 2
		case core.PathLine:
			letter, operands = 'L', 2
		case core.PathCubic:
			letter, operands = 'C', 6
		case core.PathClose:
			letter, operands = 'Z', 0
		default:
			return sb.String()
		}
		if i+operands >= len(ops) && operands > 0 {
			return sb.String()
		}
		sb.WriteByte(letter)
		for j := 1; j <= operands; j++ {
			if j > 1 {
				sb.WriteByte(' ')
			}
			num(ops[i+j])
		}
		i += 1 + operands
	}
	return sb.String()
}

// floats reads a []float64 prop, accepting the []any a node decoded from JSON
// carries as well as the typed slice core builds.
func floats(v any) []float64 {
	switch s := v.(type) {
	case []float64:
		return s
	case []any:
		out := make([]float64, 0, len(s))
		for _, e := range s {
			f, ok := e.(float64)
			if !ok {
				return out
			}
			out = append(out, f)
		}
		return out
	}
	return nil
}
