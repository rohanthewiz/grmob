package verify

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rohanthewiz/grmob/core"
)

// core.Scale, core.RotateY and core.BackfaceHidden on both native renderers:
// the same two halves as every paint transform here (parsed off the wire, and
// applied at the right place in the chain), plus the one number each native
// restates, core.TurnPerspective.
//
// The order is the part a type check cannot see. core's turn.go fixes it for
// every target (outermost first): translate, spin, the turn, the reflection,
// the fixed angle, the scale. Put the turn inside the reflection and a
// mirroring node flips the wrong way under RTL; put the scale outside the
// turn and a zoomed card turns over at the wrong depth. Both still compile.
// What the arithmetic and the rendering do is held by ios/verify's turn.swift
// on SwiftUI; Compose has no headless renderer, so its half is this file and
// a look on the emulator.

func TestBothNativeParsersReadScaleAndTheTurn(t *testing.T) {
	for _, pin := range []struct{ file, key string }{
		{swiftStyle, `num("Scale")`},
		{swiftStyle, `num("RotateY")`},
		{swiftStyle, `obj["BackfaceHidden"] as? Bool`},
		{kotlinStyle, `scaleOf(obj.optDouble("Scale", 0.0).toFloat())`},
		{kotlinStyle, `optDouble("RotateY"`},
		{kotlinStyle, `optBoolean("BackfaceHidden"`},
	} {
		if src := valuesIn(t, pin.file); !strings.Contains(src, pin.key) {
			t.Errorf("%s: does not parse %s — the prop crosses the bridge and is "+
				"dropped on this target", pin.file, pin.key)
		}
	}
}

// Compose: earlier in the chain is further out, so the five layers must
// appear in core's order, all of them before the fill they transform.
func TestComposeAppliesTheTransformsInCoresOrder(t *testing.T) {
	kotlin := codeIn(t, kotlinStyle)
	order := []string{
		"m = m.then(TranslateElement(translateX, translateY))",
		"if (spinMs != 0) m = m.then(SpinElement(spinMs))",
		"if (rotateY != 0f || backfaceHidden) m = m.then(TurnElement(rotateY, backfaceHidden))",
		"if (mirrorRTL) m = m.then(MirrorElement)",
		"if (rotate != 0f) m = m.rotate(rotate)",
		"if (scale != 1f) m = m.scale(scale)",
		"background?.let { m = m.background(it, shape ?: RectangleShape) }",
	}
	last := -1
	for _, want := range order {
		at := strings.Index(kotlin, want)
		if at < 0 {
			t.Fatalf("%s: missing %q; if boxModifier was restructured, update this "+
				"test rather than deleting it", kotlinStyle, want)
		}
		if at < last {
			t.Errorf("%s: %q is out of core's transform order (outermost first: %s)",
				kotlinStyle, want, strings.Join(order, " → "))
		}
		last = at
	}
	for _, want := range []string{
		// Leading-relative: the layer's angle is physical.
		"val leading = if (layoutDirection == LayoutDirection.Rtl) -1f else 1f",
		"rotationY = ROTATION_Y_SIGN * leading * degrees",
		// The camera distance is in Skia's inches; see TurnElement.
		"val camera = TURN_PERSPECTIVE_DP * density / 72f",
		"cameraDistance = camera",
		"alpha = if (backfaceHidden && away) 0f else 1f",
	} {
		if !strings.Contains(kotlin, want) {
			t.Errorf("%s: TurnNode is missing %q", kotlinStyle, want)
		}
	}
	renderer := codeIn(t, kotlinRenderer)
	for _, want := range []string{"rotate = rot.value", "rotateY = rotY.value", "scale = scl.value.coerceAtLeast(0f)"} {
		if !strings.Contains(renderer, want) {
			t.Errorf("%s: animatedStyle does not ease %q, so a turn or a zoom snaps "+
				"where the other targets ease it", kotlinRenderer, want)
		}
	}
}

// SwiftUI: the scale and the turn are GrMobTurn, the first thing GrMobMotion
// applies, so they sit inside the spin and outside the reflection and fixed
// angle grMobBox applied before it.
func TestSwiftUIAppliesTheTurnInsideTheSpin(t *testing.T) {
	swift := codeIn(t, swiftStyle)
	for _, want := range []string{
		"scale: s?.scaleFactor ?? 1,",
		"rotateY: s?.rotateY ?? 0,",
		"backfaceHidden: s?.backfaceHidden ?? false))",
		"struct GrMobTurn: GeometryEffect",
	} {
		if !strings.Contains(swift, want) {
			t.Errorf("%s: missing %q", swiftStyle, want)
		}
	}
	turnAt := strings.Index(swift, ".modifier(GrMobTurn(scale: scale, degrees: rotateY, backfaceHidden: backfaceHidden))")
	loopAt := strings.Index(swift, ".modifier(GrMobLoop(spinMs: spinMs, glideMs: glideMs))")
	if turnAt < 0 || loopAt < 0 || turnAt > loopAt {
		t.Errorf("%s: GrMobMotion must apply GrMobTurn before (inside) the spin "+
			"(turn=%d loop=%d)", swiftStyle, turnAt, loopAt)
	}
	mirrorAt := strings.Index(swift, ".flipsForRightToLeftLayoutDirection(s?.mirrorRTL ?? false)")
	motionAt := strings.Index(swift, ".modifier(GrMobMotion(")
	if mirrorAt < 0 || motionAt < 0 || motionAt < mirrorAt {
		t.Errorf("%s: GrMobMotion, which carries the turn, must come after (outside) "+
			"the reflection (mirror=%d motion=%d)", swiftStyle, mirrorAt, motionAt)
	}
}

// core.TurnPerspective, restated once on each native. A drift deepens or
// flattens every turn on one target only.
func TestBothNativesTurnAtCoresPerspective(t *testing.T) {
	for _, pin := range []struct{ file, want string }{
		{kotlinStyle, fmt.Sprintf("private const val TURN_PERSPECTIVE_DP = %df", core.TurnPerspective)},
		{swiftStyle, fmt.Sprintf("static let perspective: CGFloat = %d", core.TurnPerspective)},
	} {
		if !strings.Contains(codeIn(t, pin.file), pin.want) {
			t.Errorf("%s: no %q — the turn's perspective has drifted from "+
				"core.TurnPerspective", pin.file, pin.want)
		}
	}
}
