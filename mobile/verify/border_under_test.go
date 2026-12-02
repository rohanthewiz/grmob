package verify

import (
	"strings"
	"testing"
)

// A box's border is painted under its children, on every target (N-164).
//
// CSS paints a box's background, then its border, then its in-flow children
// (CSS 2.1, Appendix E), so a child that crosses its parent's border is drawn
// over the line. Both natives drew the border last: Compose's Modifier.border
// draws after drawContent(), and SwiftUI's grMobBorder was an .overlay. Nothing
// crossed a border while every rounded box clipped to its shape; once N-155
// stopped that, N-155's probe screen (a blue bar translated past a
// 2px-bordered rounded box) showed the grey line drawn across the bar on the
// emulator and the simulator, and under it in headless Chrome.
//
//	                        web             Compose            SwiftUI
//	paint order             fill, border,   fill, borderUnder, GrMobFill,
//	                        children        content            GrMobBorderUnder,
//	                                                           content
//	a box that clips cuts   padding edge    PaddingEdgeShape   GrMobPaddingEdge
//	  its content at        (inside the     (a second clip,    (on the content,
//	                        border)         bordered boxes)    bordered boxes)
//
// The second row is the other half of the same change. While the border was
// drawn over the content, it hid whatever a clipping box's content put in the
// border's ring, so a clip at the box's outer edge drew what CSS's clip at the
// padding edge draws. Under the content, that ring would show the content, so
// a bordered box that clips now cuts its content at the border's inner edge,
// each corner's radius less the border's width, as CSS does.
//
// The web's half is the CSS spec's and needs no pin. None of the native half
// runs under `go test ./...`, so these hold the spellings.

// Compose: borderUnder in boxModifier's chain, between the fill and the
// gestures; it paints behind the content; and the padding-edge clip sits
// after the gestures and before the padding.
func TestComposeDrawsTheBorderUnderTheContent(t *testing.T) {
	box := codeOf(t, kotlinStyle, "fun GrMobStyle?.boxModifier(")
	if strings.Contains(box, ".border(") {
		t.Errorf("%s: boxModifier calls Modifier.border again, which draws the line over "+
			"the content: an opaque child crossing the border is striped by it", kotlinStyle)
	}

	// Earlier in a Compose chain is further out, and drawn first.
	order := []struct{ expr, what string }{
		{"background?.let { m = m.background(it, shape ?: RectangleShape) }", "the fill"},
		{"m = m.borderUnder(borderWidth.dp, borderColor, shape ?: RectangleShape)", "the border"},
		{"m = m.then(gestures)", "the gestures"},
		{"m = m.clip(PaddingEdgeShape(shape ?: RectangleShape, borderInset.dp))", "the padding-edge clip"},
		{"start = (padding.left + borderInset).dp", "the padding"},
	}
	last := -1
	for i, step := range order {
		at := strings.Index(box, step.expr)
		if at < 0 {
			t.Fatalf("%s: boxModifier is missing %s (%q); if it was restructured, update "+
				"this test rather than deleting it", kotlinStyle, step.what, step.expr)
		}
		if at < last {
			t.Errorf("%s: %s is applied before %s; the order is fill, border, gestures, "+
				"padding-edge clip, padding", kotlinStyle, step.what, order[i-1].what)
		}
		last = at
	}

	// The second clip is taken only by a bordered box that clips for CSS's
	// reasons. A box that clips only for its ripple must not take it: CSS
	// clips nothing there.
	// valuesOf, not codeOf: "hidden" is a literal.
	cond := valuesOf(t, kotlinStyle, "fun GrMobStyle?.boxModifier(")
	if !strings.Contains(cond,
		`if (borderInset > 0f && ((shape != null && cssClips(overflow, clipContent)) || overflow == "hidden")) {`) {
		t.Errorf("%s: the padding-edge clip's condition changed; it must be a drawn border "+
			"and a box CSS clips (cssClips for a rounded box, Overflow(\"hidden\") for any), "+
			"and never the ripple's clip alone", kotlinStyle)
	}

	under := codeOf(t, kotlinStyle, "private fun Modifier.borderUnder(")
	if !strings.Contains(under, "onDrawBehind") {
		t.Errorf("%s: borderUnder no longer paints with onDrawBehind", kotlinStyle)
	}
	for _, refused := range []string{"onDrawWithContent", "drawContent()"} {
		if strings.Contains(under, refused) {
			t.Errorf("%s: borderUnder uses %s, which is how a border ends up drawn over "+
				"the content", kotlinStyle, refused)
		}
	}
	if !strings.Contains(under, "insetOutline(outer, w)") {
		t.Errorf("%s: borderUnder's ring no longer stops at insetOutline, the edge "+
			"PaddingEdgeShape clips at; the two would leave a gap or an overlap", kotlinStyle)
	}

	// CSS's inner border radius: the outer radius less the width, floored at
	// zero, on both of a corner's radii.
	// between, not codeOf: the cut stops at the first nested declaration
	// (insetOutline's local `less`, PaddingEdgeShape's createOutline).
	kotlin := codeIn(t, kotlinStyle)
	inset := between(t, kotlin, "private fun insetOutline(", "private class PaddingEdgeShape(")
	for _, want := range []string{
		"(c.x - inset).coerceAtLeast(0f)", "(c.y - inset).coerceAtLeast(0f)",
	} {
		if !strings.Contains(inset, want) {
			t.Errorf("%s: insetOutline no longer reduces a corner by the inset (%q)", kotlinStyle, want)
		}
	}
	shape := between(t, kotlin, "private class PaddingEdgeShape(", "\n}\n")
	if !strings.Contains(shape, "insetOutline(outline,") {
		t.Errorf("%s: PaddingEdgeShape no longer insets through insetOutline", kotlinStyle)
	}
}

// SwiftUI: GrMobBorderUnder inside GrMobFill in grMobBox's chain, the border
// as a background of the content rather than an overlay, and the content
// clipped to GrMobPaddingEdge when the box clips.
func TestSwiftUIDrawsTheBorderUnderTheContent(t *testing.T) {
	code := codeIn(t, swiftStyle)
	if strings.Contains(code, ".grMobBorder(") {
		t.Errorf("%s: grMobBox draws its border with grMobBorder again, an overlay over the "+
			"content; that is the Button's (Renderer.swift) and no one else's", swiftStyle)
	}

	// Later in a SwiftUI chain is further out, and drawn on top of what is
	// inside it. A .background goes under the view it is put on, so the
	// border placed on the content, and the fill placed outside that, paint
	// fill, border, content from the bottom up.
	underAt := strings.Index(code, ".modifier(GrMobBorderUnder(shape: shape, color: s?.borderColor,")
	fillAt := strings.Index(code, ".modifier(GrMobFill(color: s?.background, shape: shape))")
	growAt := strings.Index(code, ".grMobGrow(grow, alignment: alignment)")
	if underAt < 0 || fillAt < 0 || growAt < 0 {
		t.Fatalf("%s: grMobBox was restructured; update this test rather than deleting it "+
			"(grow=%d border=%d fill=%d)", swiftStyle, growAt, underAt, fillAt)
	}
	if !(growAt < underAt && underAt < fillAt) {
		t.Errorf("%s: GrMobBorderUnder must come after grMobGrow (it draws on the whole "+
			"box) and before GrMobFill (the fill goes under the border)", swiftStyle)
	}

	body := between(t, code, "struct GrMobBorderUnder: ViewModifier {", "struct GrMobPaddingEdge: Shape {")
	if strings.Contains(body, "overlay") {
		t.Errorf("%s: GrMobBorderUnder draws an overlay, which puts the line over the content",
			swiftStyle)
	}
	stroke := ".background { (shape ?? UnevenRoundedRectangle()).strokeBorder(color, lineWidth: width) }"
	if n := strings.Count(body, stroke); n != 2 {
		t.Errorf("%s: GrMobBorderUnder puts its stroke behind the content in %d arms, want 2 "+
			"(clipped and not): %q", swiftStyle, n, stroke)
	}
	if !strings.Contains(body, ".clipShape(GrMobPaddingEdge(outline: clip, inset: width))") {
		t.Errorf("%s: GrMobBorderUnder no longer clips a clipping box's content at the "+
			"border's inner edge; that content would be drawn over the line", swiftStyle)
	}

	edge := between(t, code, "struct GrMobPaddingEdge: Shape {", "\n}\n")
	for _, want := range []string{
		"rect.insetBy(dx: inset, dy: inset)",
		"max(0, r.topLeading - inset)", "max(0, r.bottomLeading - inset)",
		"max(0, r.bottomTrailing - inset)", "max(0, r.topTrailing - inset)",
		"style: outline.style",
		"var layoutDirectionBehavior: LayoutDirectionBehavior { outline.layoutDirectionBehavior }",
	} {
		if !strings.Contains(edge, want) {
			t.Errorf("%s: GrMobPaddingEdge no longer has %q; it is CSS's padding edge, the "+
				"outline inset by the width with each radius less the width", swiftStyle, want)
		}
	}
}

// between is code from the first occurrence of start up to the next end
// after it, for a struct whose members codeOf's cut would stop at.
func between(t *testing.T, code, start, end string) string {
	t.Helper()
	at := strings.Index(code, start)
	if at < 0 {
		t.Fatalf("no %q in code", start)
	}
	rest := code[at+len(start):]
	if stop := strings.Index(rest, end); stop >= 0 {
		rest = rest[:stop]
	}
	return start + rest
}
