package verify

import (
	"strings"
	"testing"
)

// core.Opacity on both native renderers.
//
// The same three halves Rotate has, because it fails the same three ways and
// neither native runs under `go test ./...`: a key that is parsed and handed
// to nothing, a modifier at the wrong layer, and (Opacity's own) a Transition
// that does not reach it. wasm/verify's opacity_test.go holds the sentinel's
// number; these hold the call sites.

// Both parsers must read the key off the wire.
func TestBothNativeParsersReadOpacity(t *testing.T) {
	for _, pin := range []struct{ file, key string }{
		{swiftStyle, `num("Opacity")`},
		{kotlinStyle, `alphaOf(obj.optDouble("Opacity"`},
	} {
		if src := valuesIn(t, pin.file); !strings.Contains(src, pin.key) {
			t.Errorf("%s: does not parse %s — core.Opacity crosses the bridge and "+
				"is dropped on this target", pin.file, pin.key)
		}
	}
}

// Both renderers must hand the READING to the platform's alpha, never the raw
// field: the raw field is 0 for unset and -1 for transparent, which as an
// alpha draws every node invisible and crashes Compose on the one node that
// asked to fade out.
func TestBothNativeRenderersApplyTheOpacityReading(t *testing.T) {
	kotlin := codeIn(t, kotlinStyle)
	if !strings.Contains(kotlin, "if (layerAlpha < 1f && !alphaOnShadow) m = m.alpha(layerAlpha)") {
		t.Errorf("%s: no Modifier.alpha for core.Opacity in boxModifier — the "+
			"alpha parses and never fades anything", kotlinStyle)
	}

	swift := codeIn(t, swiftStyle)
	if !strings.Contains(swift, "(s?.alpha ?? 1)") {
		t.Errorf("%s: grMobBox's .opacity does not read s?.alpha. The raw "+
			"`opacity` field is the JSON as written, and as an alpha it hides "+
			"every node that never mentioned one", swiftStyle)
	}
}

// The layer order. An alpha is a drawing layer on both platforms, as a
// rotation is, and fades only what is painted inside it: below the background
// it would fade the content over a fill that stayed solid. CSS's opacity
// always fades the whole border box, so the natives are the only targets
// where the mistake is available.
func TestOpacityWrapsThePaintedBoxOnBothNatives(t *testing.T) {
	kotlin := codeIn(t, kotlinStyle)
	alphaAt := strings.Index(kotlin, "if (layerAlpha < 1f && !alphaOnShadow) m = m.alpha(layerAlpha)")
	shadowAt := strings.Index(kotlin, "m = m.shadow(elevation")
	bgAt := strings.Index(kotlin, "background?.let { m = m.background(it, shape ?: RectangleShape) }")
	if alphaAt < 0 || shadowAt < 0 || bgAt < 0 {
		t.Fatalf("%s: boxModifier was restructured; update this test rather than "+
			"deleting it (alpha=%d shadow=%d background=%d)", kotlinStyle, alphaAt, shadowAt, bgAt)
	}
	// Earlier in a Compose chain is further out.
	if alphaAt > shadowAt || alphaAt > bgAt {
		t.Errorf("%s: the Opacity layer is applied after the shadow or the "+
			"background, so the box's own paint does not fade with its content",
			kotlinStyle)
	}

	swift := codeIn(t, swiftStyle)
	opacityAt := strings.Index(swift, "(s?.alpha ?? 1)")
	shadowAt = strings.Index(swift, ".grMobShadow(s?.shadow ?? 0)")
	transitionAt := strings.Index(swift, ".grMobTransition(s, reduceMotion: reduceMotion)")
	if opacityAt < 0 || shadowAt < 0 || transitionAt < 0 {
		t.Fatalf("%s: grMobBox was restructured; update this test rather than "+
			"deleting it (opacity=%d shadow=%d transition=%d)", swiftStyle, opacityAt, shadowAt, transitionAt)
	}
	// SwiftUI is the mirror image: later in the chain is further out. The
	// alpha must be outside the painted box, and inside the .animation that
	// eases it.
	if opacityAt < shadowAt {
		t.Errorf("%s: .opacity is applied inside the shadow, so the box's own "+
			"paint does not fade with its content", swiftStyle)
	}
	if opacityAt > transitionAt {
		t.Errorf("%s: .opacity is applied outside grMobTransition, so a changed "+
			"alpha snaps under a Transition", swiftStyle)
	}
}

// A shadowed box at an opacity below 1 keeps its shadow on Compose (N-104).
//
// An alpha below 1 renders its layer offscreen into a buffer the size of the
// node, and the shadow, drawn inside that layer, fell outside the buffer and
// was cut: a Card at Opacity(0.5) drew no shadow at all on the emulator. Now
// the alpha goes inside the shadow when the box has both. On API 28 and up
// the shadow sits on its own layer outside the alpha, tinted to the opacity,
// so it fades linearly as CSS fades a box-shadow under `opacity`. Below 28,
// which has no shadow colours, the alpha shares the shadow's layer, which the
// platform casts from the outline and fades (twice) without cutting.
func TestComposeShadowSurvivesAnOpacity(t *testing.T) {
	kotlin := codeIn(t, kotlinStyle)
	for _, pin := range []struct{ code, why string }{
		{"val alphaOnShadow = shadow > 0f && layerAlpha < 1f",
			"a shadowed box below opacity 1 must take the shadow's arm, or its alpha layer cuts the shadow"},
		{"val tint = DefaultShadowColor.copy(alpha = layerAlpha)",
			"the shadow must fade with the box through its colour's alpha"},
		{"ambientColor = tint, spotColor = tint,\n            ).alpha(layerAlpha)",
			"the alpha must sit inside the shadow, or the shadow is drawn into the alpha's buffer and cut"},
		{"shadowElevation = shadow.dp.toPx()",
			"below API 28 the shadow and the alpha must share one layer"},
	} {
		if !strings.Contains(kotlin, pin.code) {
			t.Errorf("%s: lacks %q — %s", kotlinStyle, pin.code, pin.why)
		}
	}
}

// DisplayHidden's alpha is the Opacity layer's, not a second alpha at the
// foot of boxModifier. At the foot it sat inside the shadow, the background
// and the border, and faded only the content, so a hidden node with a fill
// still drew the fill on Compose alone (N-064): the web's visibility:hidden
// and SwiftUI's opacity hide the whole box.
func TestComposeHidesTheWholePaintedBox(t *testing.T) {
	// valuesIn, not codeIn: the mode is named by a string literal.
	kotlin := valuesIn(t, kotlinStyle)
	if !strings.Contains(kotlin, `val layerAlpha = if (display == "hidden") 0f else opacity`) {
		t.Errorf("%s: DisplayHidden no longer feeds the Opacity layer's alpha", kotlinStyle)
	}
	if strings.Contains(kotlin, `if (display == "hidden") m = m.alpha(0f)`) {
		t.Errorf("%s: a DisplayHidden alpha is back inside the painted box, where "+
			"it fades the content and leaves the fill, shadow and border drawn", kotlinStyle)
	}
}

// Compose animates nothing it is not told to. animatedStyle eases the alpha
// by hand, and without it a fade is the one thing core.Opacity was added for
// and the one thing this target would not do.
func TestComposeEasesOpacityUnderATransition(t *testing.T) {
	body := codeOf(t, kotlinRenderer, "internal fun animatedStyle(")
	for _, want := range []string{
		"remember { FloatAnimatable(s.opacity) }",
		"alpha.animateTo(s.opacity, s.transitionTween())",
		// Clamped: an overshooting easing steps outside [0, 1], and
		// Modifier.alpha throws there.
		"opacity = alpha.value.coerceIn(0f, 1f)",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("%s: animatedStyle is missing %q, so Opacity snaps where the "+
				"other three targets fade", kotlinRenderer, want)
		}
	}
}

// animatedStyle only eases what reaches it, and a composable reaches it only
// by calling it on its node's style before building the box. Every
// container composable did, and core.Scroll did not: its Translate, Opacity
// and fill snapped under a Transition while the size half
// (animateContentSize, in boxModifier) still eased. That was comps.Gallery's
// whole back face on Compose, a Scroll whose Rise and Fade flips jumped where
// the web and SwiftUI animate them (N-166). Image, CameraView, TabView, the
// rich text editor and the unknown-node fallback built their boxes the same
// way.
//
// So the rule is a spelling: no runtime file builds a box from the raw
// node.style, and each arm that used to is pinned to the animated form.
// Buttons, text fields and the code editor still read the raw style: they
// hand it to material3's own container or to a View, and none of them has
// been asked to fade or move yet.
func TestComposeBoxesReadTheAnimatedStyle(t *testing.T) {
	for _, file := range []string{kotlinRenderer, kotlinRichText} {
		src := codeIn(t, file)
		for _, raw := range []string{"node.style.boxModifier(", "node.style?.boxModifier("} {
			if strings.Contains(src, raw) {
				t.Errorf("%s: a box built with %s skips animatedStyle, so its Translate, "+
					"Opacity and fill snap under core.Transition", file, raw)
			}
		}
	}
	pinExprs(t, kotlinRenderer, []struct{ expr, why string }{
		{"BoxWithConstraints(animatedStyle(node.style).boxModifier(extra))",
			"a vertical Scroll must ease its own style; Gallery's back face is one"},
		{"animatedStyle(node.style).boxModifier(extra).horizontalScrollWhenBounded(",
			"a horizontal Scroll must ease its own style"},
		{"val s = animatedStyle(node.style)\n    val viewport = remember { StripViewport() }",
			"a strip with a grower is a Scroll too"},
		{"modifier = animatedStyle(style)?.copy(accessibilityLabel = \"\", accessibilityHint = \"\")",
			"an Image under a Transition must fade and move with its siblings"},
		{"\"CameraView\" -> Box(animatedStyle(style).boxModifier(extra, clipContent = true))",
			"a CameraView is a styled box like any other"},
		{"else -> Column(animatedStyle(style).boxModifier(extra))",
			"the unknown-node fallback is a styled box like any other"},
		{"Column(animatedStyle(node.style).boxModifier(extra)) {\n        TabRow(",
			"a TabView's outer box must ease its own style"},
	})
	pinExprs(t, kotlinRichText, []struct{ expr, why string }{
		{"modifier = animatedStyle(node.style).boxModifier(extra)",
			"the rich text editor's box must ease its own style"},
	})
}
