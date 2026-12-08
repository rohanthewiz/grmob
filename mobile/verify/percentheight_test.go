package verify

import (
	"strings"
	"testing"
)

// On iOS a Column resolves every percentage Height its child states against
// its own extent, as CSS resolves a percentage height against the parent's
// definite height (N-165 for "100%", N-170 for the rest).
//
// SwiftUI has no "percentage of the parent". grMobDimension's own answer for a
// percentage other than "100%" is containerRelativeFrame, a fraction of the
// nearest container (a ScrollView's viewport, or the window): measured on the
// iPhone 17 Pro simulator in a scratch app rendering a Go tree through a copy
// of the runtime, a Box(Height("50%")) in a 120 × 60 Box was 375pt tall, a
// 25% one 188pt. With the floor they are 30 and 15, two 50% halves share the
// 60pt, a "100%" is 60, and a 50% child in a Column of no definite height takes
// its content's height (CSS's auto for a percentage of an indefinite height).
//
// The pins, one per link of the route:
//
//   - FlexChildren turns any percentage Height in a vertical stack into the
//     percentage floor the layout resolves (GrMobFlexSolver.percentFloors), not
//     only "100%";
//   - fill marks such a child percentHeightResolved, and GrMobGrow.union keeps
//     the mark;
//   - grMobBox then draws that Height as "100%", a fill that takes the floored
//     slot, rather than its own containerRelativeFrame.
func TestAColumnResolvesEveryPercentageHeightOfItsChild(t *testing.T) {
	// valuesIn, not codeIn: the anchors hold string literals.
	renderer := valuesIn(t, swiftRenderer)
	for _, want := range []string{
		"let percentHeight: CGFloat = axis == .vertical\n                ? GrMobMinSize.fraction(child.style?.height ?? \"\") ?? 0 : 0",
		"percentHeight: percentHeight > 0,",
		"g.percentHeightResolved = percentHeight",
	} {
		if !strings.Contains(renderer, want) {
			t.Errorf("%s: %q not found; a Column child's percentage Height other than 100%% "+
				"would go back to a fraction of the nearest container", swiftRenderer, want)
		}
	}
	if strings.Contains(renderer, `child.style?.height == "100%" ? 1 : 0`) {
		t.Errorf("%s: FlexChildren floors only a 100%% Height again", swiftRenderer)
	}
	style := valuesIn(t, swiftStyle)
	for _, want := range []string{
		`.grMobDimension(grow.percentHeightResolved ? "100%" : (s?.height ?? ""),`,
		"percentHeightResolved: percentHeightResolved || other.percentHeightResolved",
	} {
		if !strings.Contains(style, want) {
			t.Errorf("%s: %q not found; a percentage Height its Column resolved would still "+
				"draw its own containerRelativeFrame", swiftStyle, want)
		}
	}
}

// On iOS a Column resolves a percentage Width its child states against its own
// width, as CSS resolves a percentage width against the container's content
// width (N-170). It was containerRelativeFrame, a fraction of the nearest
// container: half the window for a 50% child in a 300pt Column.
//
// Measured on the iOS 26.5 simulator and in Chrome 158 (the web runtime,
// with its hosting page's border-box rule), in a 300-wide Column with 16
// padding (268 across): 50% and 25% bars drew 134 and 67 on both, a 50%
// paragraph 134 wide (wrapping at it), "100%" 268, and a 50% bar in a
// centring Column (236 across) 118 wide at x 107 on both.
//
// The pins, one per link:
//
//   - FlexChildren hands a vertical stack's child its percentage Width as
//     GrMobFlexPercentCross, and fill marks it percentWidthResolved, which
//     GrMobGrow.union keeps;
//   - the layout proposes that fraction of its cross extent (childCross), in
//     the base measure and at placement, and places the child at that size;
//   - a percentage child asks for the whole definite bound when the layout
//     sizes itself. Its fraction would shrink the Column to it, and a
//     centring Column drew a 50% bar at 59 instead of 118;
//   - grMobBox draws that Width as "100%", a fill of what was proposed.
func TestAColumnResolvesEveryPercentageWidthOfItsChild(t *testing.T) {
	renderer := valuesIn(t, swiftRenderer)
	for _, c := range []struct{ want, why string }{
		{"let percentWidth: CGFloat = axis == .vertical\n                ? GrMobMinSize.fraction(child.style?.width ?? \"\") ?? 0 : 0",
			"FlexChildren must read a Column child's percentage Width"},
		{".layoutValue(key: GrMobFlexPercentCross.self, value: percentWidth)",
			"the fraction must reach the layout"},
		{"g.percentWidthResolved = percentWidth",
			"the child must be marked to draw its Width as a fill"},
		{"return bound * fraction",
			"the layout must propose the fraction of its own cross extent"},
		{"max(mainOf(subview.sizeThatFits(proposed(main: nil, cross: childCross(subview, bound: crossBound)))),",
			"the base must be measured at the child's own width, or a wrapping Text reports too few lines"},
		{"let across = childCross(subview, bound: containerCross) ?? containerCross",
			"placement must propose the fraction"},
		{"if subview[GrMobFlexPercentCross.self] > 0, let crossBound, crossBound.isFinite {\n                    return crossBound",
			"a percentage child must not shrink its Column to its fraction"},
	} {
		if !strings.Contains(renderer, c.want) {
			t.Errorf("%s: %q not found; %s", swiftRenderer, c.want, c.why)
		}
	}
	style := valuesIn(t, swiftStyle)
	for _, want := range []string{
		`.grMobDimension(grow.percentWidthResolved ? "100%" : (s?.width ?? ""),`,
		"percentWidthResolved: percentWidthResolved || other.percentWidthResolved",
	} {
		if !strings.Contains(style, want) {
			t.Errorf("%s: %q not found; a percentage Width its Column resolved would still "+
				"draw its own containerRelativeFrame", swiftStyle, want)
		}
	}
}

// A Row resolves a percentage Width of its child as CSS's percentage flex
// base (N-170): fraction × the Row's definite extent, which then grows and
// shrinks like any base. It was containerRelativeFrame, a fraction of the
// window. A probe on the iOS 26.5 simulator, in 300-wide Rows with 16 of
// theme padding (268 across), drew 50% + 25% as 178.7 + 100.7 before and
// 134 + 67 after, and two 75% boxes as 134 + 204 before and 134 + 134
// after, which is what Chrome drew. "100%" stays the fill it was.
func TestARowResolvesAPercentageWidthAsItsBase(t *testing.T) {
	renderer := valuesIn(t, swiftRenderer)
	for _, c := range []struct{ want, why string }{
		{"let percentMain: CGFloat = axis == .horizontal && (child.style?.width ?? \"\") != \"100%\"",
			"FlexChildren must read a Row child's percentage Width, \"100%\" excepted"},
		{".layoutValue(key: GrMobFlexPercentMain.self, value: percentMain)",
			"the fraction must reach the layout"},
		{"percentWidth: percentWidth > 0 || percentMain > 0",
			"the child must draw its Width as a fill that takes its slot"},
		{"if fraction > 0, let extent = GrMobFlexSolver.definite(extent) {\n                return max(fraction * extent, floors[i])",
			"the base must be the fraction of a definite extent"},
		{"percentCapped: caps.contains { $0 != nil } || percentBased",
			"a hugging Row would shrink the length the percentage is taken of"},
	} {
		if !strings.Contains(renderer, c.want) {
			t.Errorf("%s: %q not found; %s", swiftRenderer, c.want, c.why)
		}
	}
}
