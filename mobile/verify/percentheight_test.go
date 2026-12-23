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
		"percentHeight: percentHeight > 0 || crossHeight != nil,",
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
		{"?? percentWidth",
			"a Column child has no crossHeight, so its percentage Width is the cross fraction"},
		{".layoutValue(key: GrMobFlexPercentCross.self, value: percentCross)",
			"the fraction must reach the layout"},
		{"g.percentWidthResolved = percentWidth",
			"the child must be marked to draw its Width as a fill"},
		{"return bound * fraction",
			"the layout must propose the fraction of its own cross extent"},
		{"max(mainOf(subview.sizeThatFits(proposed(main: nil, cross: childCross(subview, bound: crossBound)))),",
			"the base must be measured at the child's own width, or a wrapping Text reports too few lines"},
		{"let across = childCross(subview, bound: containerCross)",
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

// A ZStack resolves its layers' percentage Width and Height against its own
// box (N-170), where each layer was drawn at a fraction of the nearest
// ScrollView or the window. The arithmetic is GrMobStackSolver.offer and is
// run by ios/verify; what is read here is the wiring around it, which only a
// simulator would otherwise miss: the fraction reaching the layout, and the
// layer drawing a fill of its offer rather than its own containerRelativeFrame.
func TestAZStackResolvesItsLayersPercentageSizes(t *testing.T) {
	stack := valuesOf(t, swiftRenderer, "private struct GrMobZStack: View {")
	for _, c := range []struct{ src, want, why string }{
		{stack, "GrMobGrow(percentHeightResolved: share.height > 0,",
			"the layer would draw its Height as a fraction of the window"},
		{stack, "percentWidthResolved: share.width > 0)",
			"the layer would draw its Width as a fraction of the window"},
		{stack, ".layoutValue(key: GrMobStackShareKey.self, value: share)",
			"the fraction never reaches the layout, so the layer fills the stack"},
		{valuesIn(t, swiftRenderer), "var share: GrMobStackShare { subview[GrMobStackShareKey.self] }",
			"the solver would take the protocol's default, no percentage, for every layer"},
		{valuesIn(t, swiftRenderer), `value == "100%" ? 0 : GrMobMinSize.fraction(value) ?? 0`,
			"\"100%\" is a fill of the stack's offer, and an unsized stack would stop filling round one"},
	} {
		if !strings.Contains(c.src, c.want) {
			t.Errorf("%s: %q not found; %s", swiftRenderer, c.want, c.why)
		}
	}
}

// The other containers that a percentage child has to be resolved by (N-170).
// Each line below was a box drawn wrong on the iOS 26.5 simulator, beside
// Chrome drawing the same tree:
//
//	Row, 60 tall, a 50% tall child        269pt tall, squeezing the page
//	wrapping Row, two Width("50%") cards  0 wide, so not drawn
//	Scroll or List, a 50% wide row        the whole width, by the stretch
//	sideways Scroll, a 50% tall child     half its tallest sibling, not of 60
func TestEveryIOSContainerResolvesItsChildrensPercentageSizes(t *testing.T) {
	flex := valuesOf(t, swiftRenderer, "private struct FlexChildren: View {")
	// swiftTypeBody: the struct's functions are declarations of their own, and
	// valuesOf would stop at the first of them.
	wrap := swiftTypeBody(t, swiftRenderer, "private struct GrMobWrapLayout: Layout {")
	whole := valuesIn(t, swiftRenderer)
	for _, c := range []struct{ src, want, why string }{
		{flex, `axis == .horizontal && (child.style?.height ?? "") != "100%"`,
			"a Row child's percentage Height is not read, and is a fraction of the window"},
		{flex, "crossKnown ? $0 : GrMobFlexPercentCross.indefinite",
			"in a Row that hugs its children a percentage Height is auto; as a fraction of the " +
				"offer it takes that much of the page"},
		{whole, "crossKnown: grow.fillHeight || grMobStatesExtent(s?.height))",
			"the Row never says its height is stated, so every percentage in it is auto"},
		{whole, "if fraction == GrMobFlexPercentCross.indefinite { return nil }",
			"the layout would propose a negative height"},
		{wrap, "let fraction = subview[GrMobFlexPercentMain.self]",
			"the child draws a fill of what the wrap layout gives it, which would be its ideal width: 0"},
		{wrap, "lines.count > 1 || percentBased",
			"a wrapping Row of one line would hug, and placement take the fraction of the hugged width"},
		{valuesOf(t, swiftRenderer, "private var vertical: some View {"), "if statesShare(child.style?.width) {",
			"the stretch covers a Scroll child's percentage Width"},
		{valuesOf(t, swiftRenderer, "private func rowView("), "!statesShare(child.style?.width)",
			"the stretch covers a List row's percentage Width"},
		{valuesOf(t, swiftRenderer, "@ViewBuilder private func stripItem("), "crossShare(child,",
			"a strip child's percentage Height is of its tallest sibling"},
	} {
		if !strings.Contains(c.src, c.want) {
			t.Errorf("%s: %q not found; %s", swiftRenderer, c.want, c.why)
		}
	}
}
