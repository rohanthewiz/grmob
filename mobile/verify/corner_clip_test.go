package verify

import (
	"strings"
	"testing"

	"github.com/rohanthewiz/grmob/core"
	"github.com/rohanthewiz/grmob/htmlout"
)

// A corner radius rounds a box's own paint and clips nothing it holds, on
// every target (N-155).
//
// CSS's border-radius rounds the background, the border and the box-shadow,
// and a child that reaches a corner or runs past the box is drawn whole; an
// overflow other than visible is what clips, and then to the curve. Both
// natives used to clip every rounded box to its shape, and Compose also
// clipped every box with a Shadow (Modifier.shadow's own default). Lesson
// 8.2's "Repair (set B = A)" showed it: at 360dp it runs past its Row, and
// Android cut it at the demo panel's 12dp corner where a browser draws it
// whole.
//
//	                       web     Compose            SwiftUI
//	Overflow not visible   clips   clips              clips
//	Image, CodeEditor,     clips   clips              clips      (clipContent)
//	  TextGrid, MapView,
//	  CameraView
//	a tappable box         —       clips (ripple)     —
//	anything else          —       —                  —
//
// None of the native half runs under `go test ./...`, so these hold the
// spellings; the web half is rendered.

// The web is the reference: htmlout writes no overflow for a radius, and
// writes the author's when there is one. If this changes, the natives are
// following the wrong target.
func TestTheWebClipsARoundedBoxOnlyWhenAsked(t *testing.T) {
	ctx := core.NewContext()
	rounded := htmlout.ExportHTML(core.Box(core.BorderRadius(12), core.Text("x")).Render(ctx))
	// "overflow:" and not "overflow": the page's body writes overflow-wrap.
	if strings.Contains(rounded, "overflow:") {
		t.Errorf("a rounded box with no Overflow exported an overflow, so the web clips it "+
			"and the natives no longer agree: %s", rounded)
	}
	asked := htmlout.ExportHTML(core.Box(core.BorderRadius(12), core.Overflow("hidden"),
		core.Text("x")).Render(ctx))
	if !strings.Contains(asked, "overflow:hidden") {
		t.Errorf("a rounded box asking for Overflow(\"hidden\") exported none: %s", asked)
	}
}

// Compose: the clip is decided by clipsToShape, the fill and the border take
// the shape themselves, and no shadow clips.
func TestComposeClipsARoundedBoxOnlyWhenItShould(t *testing.T) {
	box := codeOf(t, kotlinStyle, "fun GrMobStyle?.boxModifier(")
	for _, pin := range []struct{ expr, why string }{
		{"if (shape != null && clipsToShape(overflow, clipContent, gestures)) {",
			"the one clip decision; a bare `if (shape != null)` clips every rounded box"},
		{"m = m.background(it, shape ?: RectangleShape)",
			"the fill in the box's shape, so an unclipped rounded box still paints round corners"},
		{"m = m.borderUnder(borderWidth.dp, borderColor, shape ?: RectangleShape)",
			"the border in the same shape (drawn behind the content: N-164, border_under_test.go)"},
		{"shape = shape ?: RoundedCornerShape(0.dp), clip = false)",
			"the opaque shadow; Modifier.shadow clips to its outline unless told not to"},
		{"elevation = shadow.dp, shape = outline, clip = false,",
			"the translucent shadow (API 28+), for the same reason"},
		{"clip = false\n",
			"the API < 28 shadow layer, for the same reason"},
	} {
		if !strings.Contains(box, pin.expr) {
			t.Errorf("%s: boxModifier is missing %q — %s", kotlinStyle, pin.expr, pin.why)
		}
	}
	if strings.Contains(box, "clip = true") {
		t.Errorf("%s: a shadow layer clips again (clip = true); the clip is decided once, "+
			"by clipsToShape", kotlinStyle)
	}

	// The CSS half of the rule is its own function since N-164, which asks
	// it alone for the clip at a border's inner edge.
	rule := codeOf(t, kotlinStyle, "private fun clipsToShape(")
	for _, want := range []string{"cssClips(overflow, clipContent)", "gestures !== Modifier"} {
		if !strings.Contains(rule, want) {
			t.Errorf("%s: clipsToShape no longer reads %q", kotlinStyle, want)
		}
	}
	css := codeOf(t, kotlinStyle, "private fun cssClips(")
	for _, want := range []string{"overflow.isNotEmpty()", "clipContent"} {
		if !strings.Contains(css, want) {
			t.Errorf("%s: cssClips no longer reads %q", kotlinStyle, want)
		}
	}

	// The node types a browser cuts whatever their Overflow.
	for _, pin := range []struct{ file, expr, what string }{
		{kotlinRenderer, ".boxModifier(extra, gestureModifier(node), clipContent = true),", "Image"},
		{kotlinRenderer, "s.boxModifier(extra, gestureModifier(node), clipContent = true)\n", "TextGrid"},
		{kotlinCodeEditor, "s.boxModifier(extra, clipContent = true)", "CodeEditor"},
		// The preview is cover-fitted past the box; the browser's CameraView
		// chassis is overflow: hidden.
		{kotlinRenderer, "boxModifier(extra, clipContent = true)) {\n            GrMobCameraPreview(", "CameraView"},
	} {
		if !strings.Contains(codeIn(t, pin.file), pin.expr) {
			t.Errorf("%s: the %s no longer asks for its clip (%q); a rounded one would "+
				"spill past corners a browser cuts it to", pin.file, pin.what, pin.expr)
		}
	}
}

// SwiftUI: the outline and the clip are separate shapes, and the fill is
// drawn in the outline.
func TestSwiftUIClipsARoundedBoxOnlyWhenItShould(t *testing.T) {
	// The whole file rather than codeOf: a struct's cut stops at its first
	// member, and every spelling below is unique to grMobBox's chain.
	body := codeIn(t, swiftStyle)
	for _, pin := range []struct{ expr, why string }{
		{"let shape = grMobShape(s, direction: layoutDirection)",
			"the outline, which no longer asks for a clip"},
		{"let clip = grMobClipsToShape(s, clipsContent: clipsContent)",
			"the one clip decision"},
		{".modifier(GrMobFill(color: s?.background, shape: shape))",
			"the fill in the outline, so an unclipped rounded box still paints round corners"},
		{".grMobClip(clip)",
			"the clip; grMobClip(shape) would clip every rounded box again"},
		{".modifier(GrMobBorderUnder(shape: shape, color: s?.borderColor",
			"the border in the outline (drawn behind the content: N-164, border_under_test.go)"},
	} {
		if !strings.Contains(body, pin.expr) {
			t.Errorf("%s: GrMobBoxModifier is missing %q — %s", swiftStyle, pin.expr, pin.why)
		}
	}

	// The rounded fill is a shape view. background(_:in:) draws the same
	// fill and also makes the shape the container shape of the box's
	// content, and every plain-filled child then filled that shape: a square
	// bar inside a rounded box drew as a pill on the simulator.
	// Anchored on the body: a struct's cut stops at its first member.
	fill := codeOf(t, swiftStyle, "if let shape, let color {")
	if !strings.Contains(fill, "content.background { shape.fill(color) }") {
		t.Errorf("%s: GrMobFill no longer draws the rounded fill as a shape view", swiftStyle)
	}
	if strings.Contains(fill, "in: shape") {
		t.Errorf("%s: GrMobFill uses background(_:in:), which sets the container shape "+
			"and rounds every plain-filled child of a rounded box", swiftStyle)
	}

	for _, pin := range []struct{ file, what string }{
		{swiftRenderer, "Image and TextGrid"},
		{swiftCodeEditor, "CodeEditor"},
		{swiftMap, "MapView"},
	} {
		if !strings.Contains(codeIn(t, pin.file), "clipsContent: true") {
			t.Errorf("%s: the %s no longer asks for its clip (clipsContent: true); a "+
				"rounded one would spill past corners a browser cuts it to", pin.file, pin.what)
		}
	}
	if n := strings.Count(codeIn(t, swiftRenderer), "clipsContent: true"); n != 3 {
		t.Errorf("%s: %d grMobBox calls pass clipsContent, want 3 (Image, TextGrid, CameraView)",
			swiftRenderer, n)
	}
}
