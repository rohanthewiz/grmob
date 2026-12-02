package verify

import (
	"strings"
	"testing"
)

// core.MirrorsRTL on both native renderers.
//
// It fails the three ways Rotate can (a key parsed and handed to nothing, a
// modifier missing, a layer at the wrong place) and neither native runs under
// `go test ./...`, so the call sites are pinned from source here. The layer
// order is its own failure: a reflection does not commute with a turn, so the
// one place this modifier can go is between the fixed rotation and the spin,
// and a move in either direction compiles and draws an open chevron pointing
// up under RTL.

// Both parsers must read the key off the wire.
func TestBothNativeParsersReadMirrorRTL(t *testing.T) {
	for _, pin := range []struct{ file, key string }{
		{swiftStyle, `s.mirrorRTL = obj["MirrorRTL"] as? Bool ?? false`},
		{kotlinStyle, `mirrorRTL = obj.optBoolean("MirrorRTL", false)`},
	} {
		if src := valuesIn(t, pin.file); !strings.Contains(src, pin.key) {
			t.Errorf("%s: does not parse %s — core.MirrorsRTL crosses the bridge "+
				"and is dropped on this target", pin.file, pin.key)
		}
	}
}

// Compose: the reflection is a layer placed only under Rtl, and it sits
// outside the fixed rotation and inside the spin. Earlier in a Compose chain
// is further out.
func TestComposeMirrorsBetweenTheSpinAndTheTurn(t *testing.T) {
	kotlin := codeIn(t, kotlinStyle)
	for _, want := range []string{
		"if (mirrorRTL) m = m.then(MirrorElement)",
		// The direction is read where a layout node can read it, and the
		// layer exists only on the Rtl arm: an Ltr node is placed plain.
		"val rtl = layoutDirection == LayoutDirection.Rtl",
		"if (rtl) placeable.placeWithLayer(0, 0) { scaleX = -1f } else placeable.place(0, 0)",
	} {
		if !strings.Contains(kotlin, want) {
			t.Errorf("%s: missing %q", kotlinStyle, want)
		}
	}
	spinAt := strings.Index(kotlin, "if (spinMs != 0) m = m.then(SpinElement(spinMs))")
	mirrorAt := strings.Index(kotlin, "if (mirrorRTL) m = m.then(MirrorElement)")
	rotateAt := strings.Index(kotlin, "if (rotate != 0f) m = m.rotate(rotate)")
	bgAt := strings.Index(kotlin, "background?.let { m = m.background(it, shape ?: RectangleShape) }")
	if spinAt < 0 || mirrorAt < 0 || rotateAt < 0 || bgAt < 0 {
		t.Fatalf("%s: boxModifier was restructured; update this test rather than "+
			"deleting it (spin=%d mirror=%d rotate=%d background=%d)",
			kotlinStyle, spinAt, mirrorAt, rotateAt, bgAt)
	}
	if !(spinAt < mirrorAt && mirrorAt < rotateAt) {
		t.Errorf("%s: the reflection must sit between the spin (outside) and the "+
			"fixed rotation (inside) — spin=%d mirror=%d rotate=%d. Outside the spin "+
			"reverses a spinner under RTL; inside the turn points an open chevron up",
			kotlinStyle, spinAt, mirrorAt, rotateAt)
	}
	if mirrorAt > bgAt {
		t.Errorf("%s: the reflection is applied after the background, so only the "+
			"content mirrors inside a box that stays put", kotlinStyle)
	}
}

// SwiftUI: the platform's own modifier, always applied, directly outside the
// fixed rotation and inside the spin. Later in a SwiftUI chain is further out.
func TestSwiftUIMirrorsBetweenTheTurnAndTheSpin(t *testing.T) {
	swift := codeIn(t, swiftStyle)
	const flip = ".flipsForRightToLeftLayoutDirection(s?.mirrorRTL ?? false)"
	rotAt := strings.Index(swift, ".grMobRotate(s?.rotate ?? 0)")
	flipAt := strings.Index(swift, flip)
	motionAt := strings.Index(swift, ".modifier(GrMobMotion(spinMs: s?.spin ?? 0,")
	shadowAt := strings.Index(swift, ".grMobShadow(s?.shadow ?? 0)")
	if rotAt < 0 || flipAt < 0 || motionAt < 0 || shadowAt < 0 {
		t.Fatalf("%s: grMobBox was restructured; update this test rather than "+
			"deleting it (rotate=%d flip=%d motion=%d shadow=%d)",
			swiftStyle, rotAt, flipAt, motionAt, shadowAt)
	}
	if !(rotAt < flipAt && flipAt < motionAt) {
		t.Errorf("%s: %s must sit between grMobRotate (inside) and GrMobMotion's "+
			"spin (outside) — rotate=%d flip=%d motion=%d", swiftStyle, flip, rotAt, flipAt, motionAt)
	}
	if flipAt < shadowAt {
		t.Errorf("%s: the reflection is inside the shadow, so the box's own paint "+
			"does not mirror with its content", swiftStyle)
	}
}
