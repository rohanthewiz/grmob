package core

import "math"

// This file holds the two paint transforms that came after Rotate and
// Translate: a uniform Scale, and RotateY, a turn about the vertical axis seen
// in perspective, with BackfaceHidden, the companion that makes a two-faced
// card out of two nodes. All three are paint-time on all four targets: the
// box keeps the size and place it laid out with, and nothing around it
// reflows.
//
// # Where they sit among the other transforms
//
// Every target applies the paint transforms in one order, CSS's. Read from
// the outside in (the last applied first):
//
//	translate     core.Translate / core.Glide    the screen's axes
//	rotate        core.Spin
//	perspective   TurnPerspective, then core.RotateY
//	reflection    core.MirrorsRTL
//	rotate        core.Rotate
//	scale         core.Scale                     the innermost
//
// So a node is scaled, turned in its plane, reflected, turned over, spun and
// slid, in that order. Scale commutes with the in-plane turn and the
// reflection, so only its place inside RotateY matters: a scaled card turns
// over as a bigger card, its far edge receding by its scaled width. On the web
// the middle four are one `transform` list (htmlout's transformDecl and the
// WASM runtime's styleFromGrMob build it identically); on Compose they are
// graphics layers in that order down boxModifier's chain; on SwiftUI the turn
// and the scale are one GeometryEffect (GrMobTurn) inside GrMobMotion.

// ScaleNone is what core.Scale(0) stores, and what every renderer must read
// as a scale of zero: the node shrunk to nothing at its centre.
//
// It is OpacityClear's argument again, for the same reason: Scale's initial
// value is 1, so a plain zero would mean "unset" to `omitzero`, to applyTo's
// "non-zero wins" merge and to every renderer's guard, and the zero a pop-in
// starts from would compile and do nothing. -1 because core.Scale clamps a
// negative factor to zero (a reflection is MirrorsRTL's job, and a scale of
// -1 is Rotate(180)), so no stored factor can mean it. The same number as
// OpacityClear and ShrinkNone on purpose: one rule, "-1 is this property's
// zero", in each runtime.
//
//	htmlout        writes scale(0) in the transform list
//	WASM runtime   writes scale(0)
//	Compose        Modifier.scale(0f), eased under a Transition
//	SwiftUI        a zero scale inside GrMobTurn, eased under a Transition
const ScaleNone = -1

// Scale magnifies the node's painted box by factor about its own centre, on
// both axes alike: 2 draws it twice the size, 0.5 half, 1 as it was.
//
//	core.Scale(1.6), core.Transition(300, core.EaseOut) // zooms in place
//	core.Scale(0), core.Transition(200, core.EaseIn)    // shrinks away
//
// # Paint, not layout
//
// The box keeps the size and place it laid out with, so a scaled node never
// reflows its siblings: it draws over them when it grows, and a parent with
// Overflow("hidden") clips what spills, which is how a zoom stays inside its
// frame. The touch target scales with the pixels on every target, and so does
// everything the box paints: its shadow, border, corner radius and text.
//
//	CSS       scale(N), last in the transform list
//	Compose   Modifier.scale(N), a graphics layer about the layout centre
//	SwiftUI   the scale part of GrMobTurn's projection, about the centre
//
// # One factor
//
// Uniform, because a zoom is what it was added for and the one case a
// per-axis scale serves that nothing else does (squashing a box flat to fake
// a card flip) is RotateY's job now. A second axis would be a second field on
// every renderer for no consumer.
//
// # The values at the edges
//
// Negative factors and zero are stored as ScaleNone, a box shrunk to nothing;
// 1 is stored as 1, so a later Scale(1) or a merged style carrying one brings
// a zoomed node back. NaN and the infinities are stored as unset, which draws
// at 1. There is no upper clamp: a factor that blows the box past the screen
// is the caller's to choose, and the parent's Overflow is what bounds it.
func Scale(factor float64) StyleProp {
	return styleFunc(func(s *Style) {
		switch {
		case math.IsNaN(factor) || math.IsInf(factor, 0):
			s.Scale = 0
		case factor <= 0:
			s.Scale = ScaleNone
		default:
			s.Scale = factor
		}
	})
}

// ScaleFactor returns the effective scale and whether one was declared, the
// pair OpacityFactor answers for Opacity:
//
//	declared == false   nothing was set. Write no declaration; the factor is 1.
//	declared == true    write factor, which may be 0.
//
// It is the Go-side statement of the ScaleNone rule (htmlout reads it), and
// the reference the three other runtimes transliterate. A stored value the
// door would not have stored (another negative, from a hand-built Style) reads
// as zero, the way any negative did on its way in.
func (s Style) ScaleFactor() (factor float64, declared bool) {
	switch {
	case s.Scale == 0 || math.IsNaN(s.Scale) || math.IsInf(s.Scale, 0):
		return 1, false
	case s.Scale < 0: // ScaleNone, and any other negative a literal held
		return 0, true
	default:
		return s.Scale, true
	}
}

// TurnPerspective is the distance, in px (dp on Compose, points on SwiftUI),
// from the viewer to the plane a RotateY turns in: CSS's perspective(1000px),
// the same number on every target.
//
// # Why a constant and not a second argument
//
// A perspective is a viewing distance, and one screen has one viewer. The
// only use so far is a card turning over in comps.Gallery, where 1000 reads
// as a card held at arm's length: at 45 degrees a 340px card's near edge
// draws about 14% taller than its far one. CSS cannot make the distance
// relative to the box (perspective() takes a length, not a percentage), so a
// per-node distance would have to be a pixel count every caller chose by eye.
// A caller that needs a different one is the trigger for an argument.
//
// # What each target makes of it
//
//	CSS       perspective(1000px) before rotateY() in the transform list
//	Compose   graphicsLayer cameraDistance = 1000 × density / 72. The layer's
//	          camera distance is in Skia's inches at 72 points an inch, so
//	          the platform's own default (8) is a perspective of 576 device
//	          pixels whatever the density; dividing out the 72 and
//	          multiplying in the density is what makes 1000 the same 1000dp
//	          that CSS's 1000px is on the web.
//	SwiftUI   GrMobTurn's ProjectionTransform carries -1/1000 in its
//	          perspective row: CSS's own matrix, built by hand rather than
//	          through rotation3DEffect, whose perspective parameter is a
//	          fraction of the view's size.
const TurnPerspective = 1000

// RotateY turns the node by deg degrees about its own vertical centre line,
// in perspective: at 0 it faces the viewer, at 90 it is edge-on and draws
// nothing, at 180 it shows its back. A positive angle sends the trailing
// edge away from the viewer and brings the leading edge toward them.
//
//	core.RotateY(180), core.BackfaceHidden(), core.Transition(450, core.EaseOut)
//
// # Leading, not left
//
// The direction follows the layout, as Translate's x does: under RTL a
// positive angle sends the left edge away, so a card that turns "forward"
// turns toward the reading direction in either language. On the web the
// angle is multiplied by --grmob-inline (core.TranslateDirectionCSS); SwiftUI
// mirrors a GeometryEffect under RTL by itself; Compose negates the layer's
// angle where the MeasureScope says the layout is right to left.
//
// # Paint, not layout
//
// Like Rotate: the box keeps its size and place, its siblings never reflow,
// and a parent's Overflow("hidden") clips the near edge where it grows past
// the box. The turn is about the box's own centre, through TurnPerspective,
// and composes with the other transforms in the order turn.go's header
// gives (inside Spin and Translate, outside MirrorsRTL, Rotate and Scale).
//
//	CSS       perspective(1000px) rotateY(calc(var(--grmob-inline, 1) * Ndeg))
//	Compose   a graphics layer's rotationY, in a layout modifier node that
//	          reads the layout direction (TurnNode)
//	SwiftUI   a GeometryEffect whose ProjectionTransform is CSS's matrix
//
// All three hit-test the turned box where it is drawn.
//
// # Under a Transition
//
// The angle is eased, not the matrix, on every target: CSS interpolates
// rotateY() functions pairwise, Compose's animatedStyle eases the float, and
// GrMobTurn's animatableData is the angle. So 0 → 180 sweeps through 90, and
// 350 → 10 sweeps 340 degrees back, Rotate's winding rule. Under reduced
// motion it snaps, with everything core.Transition eases.
//
// # Zero, and why a turning face should also hide its back
//
// RotateY(0) writes no turn on the web, so an unturned node is not made a
// containing block for its fixed-position descendants. That costs a turn to
// or from zero its constant perspective there: CSS interpolates
// "perspective(1000px) rotateY(180deg)" to `none` through an identity
// perspective, so the visible half of the turn flattens. BackfaceHidden keeps
// the 3-D form written at every angle, zero included, which is one more
// reason a card's faces carry it. A single node that turns to or from zero
// with its back showing (a coin) should rest at 360 instead.
//
// Unlike UseStyle, this setter can force zero: RotateY(0) writes the field.
func RotateY(deg float64) StyleProp {
	return styleFunc(func(s *Style) {
		s.RotateY = deg
	})
}

// BackfaceHidden stops the node drawing while its RotateY has turned it away
// from the viewer, which is CSS's backface-visibility: hidden. Two nodes laid
// on one another (a ZStack's layers) make a card with two faces:
//
//	front := core.Box(core.RotateY(angle), core.BackfaceHidden(), turn, ...)
//	back  := core.Box(core.RotateY(angle-180), core.BackfaceHidden(), turn, ...)
//
// Moving angle from 0 to 180 under a Transition turns the front away as the
// back comes round, and each face disappears at the instant it is edge-on.
//
// # Its own angle alone
//
// Facing is decided by the node's own RotateY: it is turned away when the
// cosine of that angle is negative (TurnedAway), so between 90 and 270
// degrees, and every 360 after. An ancestor's turn does not count, which is
// CSS's rule for an element in a flat parent and the only rule the natives
// can follow, since neither composes 3-D transforms down a tree. Rotate,
// Scale and MirrorsRTL never change which way a node faces.
//
// # What a hidden face still does
//
// It is not drawn, and that is all the flag promises. Whether it still takes
// taps differs (Compose's layer alpha keeps hit-testing, the web's hidden
// backface and SwiftUI's collapsed projection do not), and every target still
// reads it to a screen reader. A face that is turned away should say so as
// well: Inert and AccessibilityHidden, which is what comps.Gallery puts on
// the face that is not showing.
//
//	CSS       backface-visibility: hidden, with the 3-D transform always
//	          written (see RotateY, "Zero")
//	Compose   the turn layer's alpha is 0 while TurnedAway
//	SwiftUI   GrMobTurn collapses its projection to the centre while turned
//	          away
func BackfaceHidden() StyleProp {
	return styleFunc(func(s *Style) {
		s.BackfaceHidden = true
	})
}

// TurnedAway reports whether a node with this style shows its back to the
// viewer: its RotateY's cosine is negative. It ignores BackfaceHidden, which
// decides what to do about it. The natives transliterate it (TurnNode on
// Compose, GrMobTurn on SwiftUI); the web leaves the question to the browser.
func (s Style) TurnedAway() bool {
	return math.Cos(s.RotateY*math.Pi/180) < 0
}
