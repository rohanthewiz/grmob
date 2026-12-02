package verify

import (
	"strings"
	"testing"
)

// Both natives keep a node's identity when a prop toggles (N-106).
//
// A @ViewBuilder branch is part of a SwiftUI view's structural identity, so a
// modifier that writes `if flag { content } else { content.something() }`
// rebuilds the whole subtree whenever the flag flips: state is dropped and no
// Transition can animate, because the old view is gone and a new one arrives
// already in place. comps.Drawer flips two such flags on every open and close,
// AccessibilityHidden on both layers and an OnEscape claim on the panel
// layer. On the iOS 26.5 simulator the panel went from shut to open within one
// 60fps frame, where Drawer documents a 250ms slide. Each fix alone left it
// that way, measured on a screen recording; both together give the slide
// (seven intermediate positions over about 300ms), and Reduce Motion still
// snaps it. These pins keep both flags arguments rather than branches.
//
// Compose had the same fault in another form: RenderNode called its content
// at one call site when no CompositionLocal changed and at another inside
// CompositionLocalProvider when one did, and Compose keys state by call site.
// The Drawer's layers flip Inert, which is one of those locals, so the panel's
// animation state was composed again at its target. At ten times the
// animator scale the emulator showed it fully open in the first frame.
func TestTogglesKeepTheNodesIdentityOnBothNatives(t *testing.T) {
	style := codeIn(t, swiftStyle)
	// Since N-171 the argument travels through GrMobHidden, whose iOS 18 arm
	// is the two-argument form; TestAShownNodeStatesNothingAboutHiding pins
	// what that arm says.
	if !strings.Contains(style, ".modifier(GrMobHidden(hidden: hidden))") {
		t.Errorf("%s: grMobAccessibility no longer passes hidden to GrMobHidden as an argument", swiftStyle)
	}
	if strings.Contains(style, "if s?.accessibilityHidden == true {") {
		t.Errorf("%s: grMobAccessibility branches on AccessibilityHidden again; a node "+
			"that is hidden or shown is rebuilt instead of updated, and a drawer opens without its slide",
			swiftStyle)
	}
	renderer := codeIn(t, swiftRenderer)
	if !strings.Contains(renderer, "content.background {\n            if !id.isEmpty {") {
		t.Errorf("%s: GrMobEscapeClaim must keep its condition inside the background; "+
			"a branch around content rebuilds a node that gains or loses its claim", swiftRenderer)
	}

	kotlin := codeIn(t, kotlinRenderer)
	if !strings.Contains(kotlin, "CompositionLocalProvider(*provided.toTypedArray()) { RenderNodeContent(node, mods) }") {
		t.Errorf("%s: RenderNode no longer composes its content through the one provider call", kotlinRenderer)
	}
	if strings.Contains(kotlin, "if (!disable && !bound && !boundWidth && !named && !inert") {
		t.Errorf("%s: RenderNode calls its content from two places again; a node whose "+
			"local flips (Inert, Disabled) is composed again and loses its state and its animation",
			kotlinRenderer)
	}
}

// A node that is not AccessibilityHidden says nothing about hiding on iOS
// (N-171).
//
// SwiftUI settles accessibilityHidden by the outermost value stated, so a
// container saying `accessibilityHidden(false)` re-exposes every hidden view
// below it. From N-106 to N-171 every shown node said exactly that, the
// screen's root first, and AccessibilityHidden hid nothing on iOS: a shut
// comps.Drawer's ✕ and destinations were in XCUITest's tree, and a scratch
// app walking UIKit's accessibility containers read a flipped comps.Gallery
// card's front picture after its back. GrMobHidden in GrMobStyle.swift has
// the measurements.
//
// The pins, on GrMobHidden alone:
//
//   - iOS 18 and later take `accessibilityHidden(true, isEnabled: hidden)`,
//     which is SwiftUI's own "no effect" when hidden is false and the same
//     modifier type either way, so N-106's identity holds;
//   - it is not a branch on hidden, which would state nothing when shown but
//     rebuild the node whenever hidden flips (N-106, the pin above);
//   - and the only one-argument call left is the iOS 17 arm, under the
//     #available check, because iOS 17 has no two-argument form.
//
// ios/GrMobUITests/TutorialHiddenSubtreeUITests is the runtime half: it fails
// on the old modifier with "a shut drawer's ✕ is in the accessibility tree".
func TestAShownNodeStatesNothingAboutHiding(t *testing.T) {
	hide := swiftTypeBody(t, swiftStyle, "private struct GrMobHidden: ViewModifier")
	if !strings.Contains(hide, "content.accessibilityHidden(true, isEnabled: hidden)") {
		t.Errorf("%s: GrMobHidden no longer hides with isEnabled; a shown node that states "+
			"accessibilityHidden(false) re-exposes every hidden subtree below it", swiftStyle)
	}
	if strings.Contains(hide, "if hidden") {
		t.Errorf("%s: GrMobHidden branches on hidden; a node whose AccessibilityHidden flips "+
			"is rebuilt instead of updated (N-106)", swiftStyle)
	}
	avail := strings.Index(hide, "if #available(iOS 18.0")
	legacy := strings.Index(hide, "content.accessibilityHidden(hidden)")
	if avail < 0 || legacy < avail || strings.Count(hide, "content.accessibilityHidden(hidden)") != 1 {
		t.Errorf("%s: the one-argument accessibilityHidden must appear once, in GrMobHidden's "+
			"pre-iOS 18 arm only", swiftStyle)
	}
	// Nothing else in the file may state a computed hidden flag: a second
	// `.accessibilityHidden(x)` on a shown node would say false again.
	style := codeIn(t, swiftStyle)
	if n := strings.Count(style, ".accessibilityHidden(") - strings.Count(style, ".accessibilityHidden(true"); n != 1 {
		t.Errorf("%s: %d accessibilityHidden call(s) with a computed flag, want 1 (GrMobHidden's "+
			"iOS 17 arm); stating false anywhere re-exposes hidden subtrees", swiftStyle, n)
	}
}
