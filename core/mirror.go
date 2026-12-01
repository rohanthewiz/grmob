package core

// MirrorsRTL reflects the node about its own vertical centre line when the
// layout is right-to-left, so a directional glyph points the way the reading
// goes. In a left-to-right layout it does nothing.
//
//	core.Text("▸", core.MirrorsRTL()) // ▸ in English, ◂ in Arabic
//
// # Why a Text has to be told
//
// Everything a layout arranges mirrors by itself under RTL: a Row runs from
// the right, padding's leading side swaps, Translate's x flips. The glyphs
// inside a Text do not, because a text engine decides each character's shape
// and it only flips the characters Unicode marks Bidi_Mirrored. Those are the
// paired punctuation marks: ( ) [ ] « » ‹ › and their kin, which draw as
// their partner in a right-to-left paragraph on every host. The filled
// triangles are not on that list, and neither are the arrows: "▸" (U+25B8)
// and "→" (U+2192) point right in an Arabic paragraph as in an English one.
// So a disclosure chevron pointed against the reading direction on all three
// hosts (N-098), and nothing in the Text API could turn it round.
//
// # Opt-in, and what it must not go on
//
// Off by default, for CanvasMirrorsRTL's reason and the platforms': Android's
// drawables mirror only when marked autoMirrored, SwiftUI's views only under
// flipsForRightToLeftLayoutDirection. Most things must not mirror:
//
//   - Words. A reflected word is unreadable. This is for a glyph that is an
//     icon, never for a label.
//   - A Bidi_Mirrored character (‹ › « » and the brackets). The text engine
//     has already drawn it as its partner, and a second reflection turns it
//     back: AppBar's default "‹" back glyph is right without this, and wrong
//     with it.
//   - What points at the physical world or at time: a play ▶ (media controls
//     keep their direction in every locale, on both platforms' guidelines), a
//     clock face, a check mark, a compass rose.
//
// # What it reflects, and in what order
//
// The node's painted box, the way Rotate turns it: background, border,
// content and touch target together, about the box's centre. The box keeps
// its size and place, so nothing around it moves, and a tap lands on the
// same box it would have.
//
// The order against the other paint transforms is fixed and the same on
// every target, from the outside in:
//
//	Translate   moves the box, as before (its x is already leading-relative)
//	Spin        turns the reflected picture, clockwise as it was asked
//	MirrorsRTL  reflects
//	Rotate      turns the node before it is reflected
//
// Rotate goes inside for the case a disclosure would animate: a "▸" turned
// 90° to point down while open must still point down under RTL, and it does
// only when the turn is applied first (a reflection of "▾" is "▾"). The other
// order would point an open chevron up.
//
// # On a Canvas
//
// A Canvas carries its own reflection, CanvasMirrorsRTL, which also reflects
// taps back into the drawing's frame and keeps its CanvasText readable. So
// core.Canvas turns this into that and clears the field: one name works on
// any node, and a canvas never gets the cruder reflection of its whole box.
//
// # What each target does with it
//
//	htmlout     transform: scale(var(--grmob-inline, 1), 1) [rotate(Ndeg)]
//	WASM        the same declaration; --grmob-inline is -1 under dir="rtl"
//	            through core.TranslateDirectionCSS, which either web target
//	            adds when a node mirrors, so a direction change reflects the
//	            node with no patch
//	Compose     a graphics layer with scaleX = -1, placed only when the
//	            node's layoutDirection is Rtl
//	SwiftUI     .flipsForRightToLeftLayoutDirection(true), which SwiftUI
//	            applies only under layoutDirection .rightToLeft
//
// On the web the reflection is a transform function inside Rotate's own
// `transform` declaration rather than the individual `scale` property. That
// keeps it out of the way of CanvasMirrorsRTL, which owns `scale` on an
// <svg>, and the function order in the list is the composition order above.
// A CSS transform does not apply to an inline box; every GrMob container is a
// flex or grid container, so a Text is always laid out as one of its items,
// which is a block box, exactly as it is for Rotate.
//
// Merges one way under UseStyle, like AccessibilityHidden: a role style can
// make a node mirror and cannot make it stop.
func MirrorsRTL() StyleProp {
	return styleFunc(func(s *Style) {
		s.MirrorRTL = true
	})
}
