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
	if !strings.Contains(style, ".modifier(GrMobHidden(hidden: hidden, quiet: quiet))") {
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
//   - iOS 18 and later take `accessibilityHidden(true, isEnabled: hidden ||
//     inherited)`, which is SwiftUI's own "no effect" when neither the node
//     nor an ancestor is hidden, and the same modifier type either way, so
//     N-106's identity holds (inherited since N-174: see
//     TestAQuietContainerStatesNoAccessibilityModifier);
//   - it is not a branch on hidden, which would state nothing when shown but
//     rebuild the node whenever hidden flips (N-106, the pin above);
//   - and the only one-argument call left is the iOS 17 arm, under the
//     #available check, because iOS 17 has no two-argument form.
//
// ios/GrMobUITests/TutorialHiddenSubtreeUITests is the runtime half: it fails
// on the old modifier with "a shut drawer's ✕ is in the accessibility tree".
func TestAShownNodeStatesNothingAboutHiding(t *testing.T) {
	hide := swiftTypeBody(t, swiftStyle, "private struct GrMobHidden: ViewModifier")
	if !strings.Contains(hide, "content.accessibilityHidden(true, isEnabled: hidden || inherited)") {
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

// A container with nothing to say states no accessibility modifier on iOS
// (N-174).
//
// SwiftUI folds a view that is not an accessibility element, and states any
// accessibility modifier at all, into its one visible element when it has
// exactly one, and that element's frame becomes the union of the whole view,
// hidden Text included. Every GrMob node stated two such modifiers whatever
// it had to say (GrMobHidden's `isEnabled: false` and grMobRole's empty
// traits), so comps.StockTicker's tape reported both copies' width (2194pt
// for 1085pt of quotes) and comps.Gallery's current card the off-stage cards
// (724pt on a 354pt stage), which is where VoiceOver draws its focus ring.
// GrMobHidden's doc has the plain-SwiftUI measurements.
//
// The pins:
//
//   - a quiet container skips both modifiers, through the concrete modifiers
//     GrMobHidden and GrMobRoleModifier, never a branch in grMobBox's chain;
//   - quietness reads none of AccessibilityHidden, so a node that is hidden
//     and shown keeps its identity (N-106);
//   - every node that does state hiding hides when an ancestor is hidden, so
//     a quiet container's hiding still reaches the elements below it;
//   - and Row (both arms), Column/Card/Box and ZStack are the containers that
//     may be quiet, and nothing else.
//
// ios/GrMobUITests/TutorialHiddenSubtreeUITests'
// testTheCurrentCardsFrameLeavesOutTheHiddenCards and the StockTicker glide
// test are the runtime half: both fail on the old modifiers.
func TestAQuietContainerStatesNoAccessibilityModifier(t *testing.T) {
	hide := swiftTypeBody(t, swiftStyle, "private struct GrMobHidden: ViewModifier")
	if !strings.Contains(hide, "if quiet {\n                content\n            } else {") {
		t.Errorf("%s: GrMobHidden's iOS 18 arm no longer states nothing for a quiet container", swiftStyle)
	}
	if !strings.Contains(hide, "@Environment(\\.grMobAccessibilityHidden) private var inherited") {
		t.Errorf("%s: GrMobHidden no longer reads the inherited hiding; a quiet hidden container's "+
			"elements would be reachable", swiftStyle)
	}
	role := swiftTypeBody(t, swiftStyle, "private struct GrMobRoleModifier: ViewModifier")
	if !strings.Contains(role, "if quiet {\n            content\n        } else {") {
		t.Errorf("%s: GrMobRoleModifier no longer states nothing for a quiet container", swiftStyle)
	}
	quiet := codeOf(t, swiftStyle, "func grMobStatesNoSemantics(")
	if strings.Contains(quiet, "accessibilityHidden") || strings.Contains(quiet, "display") {
		t.Errorf("%s: grMobStatesNoSemantics reads whether the node is hidden; a node whose "+
			"AccessibilityHidden flips would move between arms and be rebuilt (N-106)", swiftStyle)
	}
	style := codeIn(t, swiftStyle)
	if !strings.Contains(style, "let quiet = quietable && grMobStatesNoSemantics(s, onTap: onTap, onLongPress: onLongPress)") {
		t.Errorf("%s: GrMobBoxModifier no longer decides quietness from quietable and the node's semantics", swiftStyle)
	}
	renderer := codeIn(t, swiftRenderer)
	if n := strings.Count(renderer, "quietable: true"); n != 4 {
		t.Errorf("%s: %d grMobBox calls pass quietable: true, want 4 (GrMobRow's two arms, "+
			"GrMobColumn, GrMobZStack); a List or a Scroll draws parts no node below it would hide",
			swiftRenderer, n)
	}
}

// A Button's label Text hides in step with the Button on iOS (N-174).
//
// Once a SwiftUI Button's hiding has gone from on to off, its own or an
// ancestor's, its label Text comes back as an element of its own under the
// Button, and XCTest's hit test at the Button, which asks the app's
// accessibility runtime as an assistive technology does, answers with that
// Text. In plain SwiftUI every arrangement
// measured did it except one: the label Text stating the same
// `accessibilityHidden(true, isEnabled:)` as the Button. Since quiet
// containers leave their hiding to the elements below them, comps.Gallery's
// back-face "Show picture" toggled with each Turn flip, gained a "⟲" child,
// and XCUITest found no hit point for it. GrMobControlLabelHidden has the
// measurements.
//
// The pins:
//
//   - GrMobControlLabelHidden reads the hiding from the environment, which
//     inside the Button's label already holds the Button's own flag and every
//     ancestor's, and states the two-argument form, never a branch on it
//     (N-106);
//   - GrMobButton applies it inside its label closure, where the Text is,
//     not on the Button.
//
// ios/GrMobUITests/TutorialGallerySwipeUITests'
// testTheTurnFlipShowsOneFaceAtATime is the runtime half: with quiet
// containers and without this, its tap on Show picture fails "Not hittable".
func TestAButtonsLabelHidesInStepWithTheButton(t *testing.T) {
	label := swiftTypeBody(t, swiftStyle, "struct GrMobControlLabelHidden: ViewModifier")
	if !strings.Contains(label, "@Environment(\\.grMobAccessibilityHidden) private var hidden") {
		t.Errorf("%s: GrMobControlLabelHidden no longer reads the hiding from the environment; "+
			"a Button hidden by an ancestor would keep a label that is not", swiftStyle)
	}
	if !strings.Contains(label, "content.accessibilityHidden(true, isEnabled: hidden)") {
		t.Errorf("%s: GrMobControlLabelHidden no longer states the two-argument form", swiftStyle)
	}
	if strings.Contains(label, "if hidden") {
		t.Errorf("%s: GrMobControlLabelHidden branches on hidden; a label whose hiding flips "+
			"would be rebuilt instead of updated (N-106)", swiftStyle)
	}
	button := swiftTypeBody(t, swiftRenderer, "private struct GrMobButton: View")
	open := strings.Index(button, "Button(action: press) {")
	style := strings.Index(button, ".buttonStyle(GrMobButtonStyle(")
	use := strings.Index(button, ".modifier(GrMobControlLabelHidden())")
	if open < 0 || style < 0 || use < open || use > style {
		t.Errorf("%s: GrMobButton no longer hides its label Text with GrMobControlLabelHidden "+
			"inside the label closure; after a hide and show the Text is an element of its own", swiftRenderer)
	}
}
