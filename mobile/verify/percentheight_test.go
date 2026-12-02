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
		"percentHeight: percentHeight > 0))",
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
