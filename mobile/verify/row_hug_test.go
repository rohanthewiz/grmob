package verify

import (
	"strings"
	"testing"
)

// A Compose Row measures an unweighted child against everything its earlier
// siblings left, as a maximum, and a stretched Column fills that maximum: the
// first demoBox of lesson 1.3 took the whole Row on the emulator and B and C
// were measured against nothing. CSS sizes the same flex item by its content.
// RowChildren hands such a child rowChildWidth, which measures it within
// min(offer, maxIntrinsicWidth), with a percentage MinWidth resolved against
// the Row rather than the content.
//
// Held in source because the measure itself runs only on a device; the
// before/after screenshots live in the session doc that introduced it.
func TestComposeUnweightedRowChildHugsItsContent(t *testing.T) {
	for _, c := range []struct{ decl, expr, why string }{
		{"private fun RowScope.RowChildren(",
			"if (grow <= 0f && !unboundedWidth && child.style?.shrinkPinned != true && sizedByRow(child))",
			"an unweighted, unpinned child in a bounded Row is the one CSS sizes by its content"},
		{"private fun Modifier.rowChildWidth(", "val content = measurable.maxIntrinsicWidth(constraints.maxHeight)",
			"the content width is asked without measuring, so the child is measured once"},
		{"private fun Modifier.rowChildWidth(", "maxW = minOf(offer, content)",
			"content width, shrunk to the offer"},
		{"private fun Modifier.rowChildWidth(",
			"if (it.isFraction) (offer * it.amount).roundToInt() else it.amount.dp.roundToPx()",
			"a percentage floor resolves against the Row's offer; widthModifier further in only sees the content"},
		{"private fun sizedByRow(", "return answersIntrinsicWidth(child)",
			"a List or vertical Scroll inside would throw on the intrinsic query"},
		{"private fun sizedByRow(", "if (s != null && s.width.isNotEmpty()) return false",
			"a Width is already the item's size"},
	} {
		if !strings.Contains(codeOf(t, kotlinRenderer, c.decl), c.expr) {
			t.Errorf("%s: %s has no %q — %s", kotlinRenderer, c.decl, c.expr, c.why)
		}
	}

	// The filler set, with its string literals intact. A horizontal Scroll
	// must stay out of the SET: a strip with a grower captures its viewport
	// width during measure, and an intrinsic query would capture an unbounded
	// one. isPlainStrip is the narrower door it comes in by; see
	// TestAPlainScrollingStripInARowHugsItsContent.
	fillers := valuesOf(t, kotlinRenderer, "private val RowOfferFillers =")
	for _, want := range []string{`"Column"`, `"Card"`, `"Box"`, `"Row"`} {
		if !strings.Contains(fillers, want) {
			t.Errorf("%s: RowOfferFillers has no %s, so that container would still fill a Row", kotlinRenderer, want)
		}
	}
	if strings.Contains(fillers, `"Scroll"`) {
		t.Errorf("%s: RowOfferFillers holds \"Scroll\"; a grow strip's viewport capture would run unbounded", kotlinRenderer)
	}
}

// CSS's `min-width: auto`: a flex item is never measured below its min-content
// width, and the line overflows instead.
//
// # What it is for
//
// Compose's Row hands a child whatever its predecessors left and treats that
// as binding, so a Text there breaks INSIDE a word — lesson 1.1's third stat
// read "Fo llo wi ng" on the emulator, and 8.2's "Repair (set B = A)" button
// the same way. No browser does that: min-content is the width of the longest
// unbreakable run, and a browser overflows at the word rather than through it.
//
// # The three parts, and why each fails silently alone
//
//	minIntrinsicWidth   asked of EVERY unweighted child, not only the
//	                    containers the cap applies to. 8.2's button is a leaf;
//	                    a floor that skipped leaves would leave half the
//	                    reported defect exactly as it was, and the lesson that
//	                    still broke would look like a second unrelated bug.
//
//	report the slot     the measured width clamped into the offer. This used
//	                    to be refused, on pinMainAxis's old theory that an
//	                    unclamped report lets the Row's running total overflow.
//	                    It never reached the Row: Compose coerces a reported
//	                    width into the constraints it was measured with (ui's
//	                    Placeable.kt) and centres the surplus, so all the
//	                    unclamped spelling did was draw a floored child half its
//	                    overflow off the leading edge of its slot. In lesson 8.2
//	                    at 360dp, "Repair (set B = A)" was drawn ~83px left of
//	                    its slot, over "Advance both counters", and mirrored
//	                    under Arabic (N-154; pinMainAxis is N-130).
//
//	draw from the start placeRelative(0, 0): the overflow runs toward the end,
//	                    right in LTR and left under RTL. place(0, 0) would run
//	                    it right under RTL too, off the slot's START.
//
// The bare unclamped report is refused by name, because it compiles, reads as
// the more faithful of the two, and is the one this test used to require.
func TestComposeFloorsARowChildAtItsMinContentWidth(t *testing.T) {
	body := codeOf(t, kotlinRenderer, "private fun Modifier.rowChildWidth(")
	for _, c := range []struct{ expr, why string }{
		{"val minContent = if (scrollContainer) 0 else measurable.minIntrinsicWidth(constraints.maxHeight)",
			"min-content is asked of the subtree, not derived from a measurement (a scroll container's is zero)"},
		{"val minW = maxOf(constraints.minWidth, declared, minContent)",
			"the floor is the widest of the incoming minimum, a declared MinWidth and min-content"},
		{"val reported = placeable.width.coerceIn(constraints.minWidth, constraints.maxWidth)",
			"the report is the slot, so Compose has no surplus to centre on it"},
		{"layout(reported, placeable.height) { placeable.placeRelative(0, 0) }",
			"the floored child is drawn from its slot's leading edge, overflowing toward the end"},
	} {
		if !strings.Contains(body, c.expr) {
			t.Errorf("%s: rowChildWidth has no %q — %s.\n\nWithout it a Row whose "+
				"children together exceed it either breaks a word in half where "+
				"every browser overflows at the word, or draws the word centred on "+
				"its slot, over the sibling before it.", kotlinRenderer, c.expr, c.why)
		}
	}
	if strings.Contains(body, "maxOf(placeable.width, constraints.minWidth)") {
		t.Errorf("%s: rowChildWidth reports the width it measured, unclamped. "+
			"Compose coerces that into the offer before the Row reads it and "+
			"centres the surplus, so the Row's arithmetic is unchanged and a child "+
			"held at its min-content floor is drawn half its overflow off the "+
			"leading edge of its slot, over the sibling before it (N-154).",
			kotlinRenderer)
	}
	// The gate, which is what makes the floor reach a Button at all.
	gate := codeOf(t, kotlinRenderer, "private fun sizedByRow(")
	if strings.Contains(gate, "RowOfferFillers") {
		t.Errorf("%s: sizedByRow consults RowOfferFillers, so only containers are "+
			"floored. The floor is a rule about flex items and 8.2's button is a "+
			"leaf; RowOfferFillers decides the CAP (hugsRowOffer), not the floor.",
			kotlinRenderer)
	}
}

// A scroll container in a Row is not floored at its min-content width.
//
// CSS computes `min-width: auto` to 0 for a flex item whose overflow is not
// visible, so a core.Scroll takes the room its row has and scrolls the rest.
// On Compose, horizontalScroll forwards intrinsic queries to its content, so
// the min-content floor of a horizontal strip is the whole strip: comps.
// Gallery's thumbnails were measured at all nine thumbnails' width and drawn
// over both arrows on a Fold6's cover screen instead of scrolling between
// them. The device is where that was seen; these pins hold the wiring.
func TestComposeDoesNotFloorAScrollContainerInARow(t *testing.T) {
	// valuesOf, not codeOf: the check needs the "Scroll" literal, which
	// codeOf masks out along with the comments.
	children := valuesOf(t, kotlinRenderer, "private fun RowScope.RowChildren(")
	if !strings.Contains(children, `scrollContainer = child.type == "Scroll" ||`) {
		t.Errorf("%s: RowChildren does not tell rowChildWidth that a Scroll child "+
			"is a scroll container. Its min-content floor is then the whole strip, "+
			"and a strip in a row overflows its siblings instead of scrolling.",
			kotlinRenderer)
	}
	// Every scroll container CSS knows, not only core.Scroll: a box whose
	// Overflow is not visible (N-163). Without it an Overflow("hidden") box in
	// a squeezed Row is held open at its content where a browser and iOS
	// (GrMobMinContent.flexItemWidth) shrink it and clip.
	if !strings.Contains(children, `(child.style?.overflow ?: "").let { it.isNotEmpty() && it != "visible" }`) {
		t.Errorf("%s: RowChildren does not count a box with a non-visible Overflow "+
			"as a scroll container, so its min-content floor holds a squeezed row open.",
			kotlinRenderer)
	}
	body := codeOf(t, kotlinRenderer, "private fun Modifier.rowChildWidth(")
	if !strings.Contains(body, "if (scrollContainer) 0 else") {
		t.Errorf("%s: rowChildWidth does not drop the min-content floor for a "+
			"scroll container, which CSS gives an automatic minimum of zero.",
			kotlinRenderer)
	}
}

// A percentage MaxWidth is a share of the ROW, and widthModifier resolves it
// against whatever maximum rowChildWidth passes down.
//
// This is why such a child used to be skipped outright: capping here as well
// would apply the share twice, and handing down min(offer, content) makes
// widthModifier compute a share of the CONTENT. The fix is neither — the
// maximum handed down is `content ÷ N%`, chosen so that widthModifier's own
// arithmetic lands on `min(content, N% × offer)`.
//
//	M = offer          → N% × offer          when content ≥ N% × offer
//	M = content ÷ N%   → N% × content ÷ N%   when content < N% × offer
//	M = min(the two)   → both, in one line
func TestAPercentageMaxWidthInARowIsAShareOfTheRow(t *testing.T) {
	body := codeOf(t, kotlinRenderer, "private fun Modifier.rowChildWidth(")
	if !strings.Contains(body, "maxW = minOf(offer, ceil(content / cap.amount).toInt())") {
		t.Errorf("%s: rowChildWidth does not divide the content width by a "+
			"percentage MaxWidth.\n\nWithout it the child is either skipped (and "+
			"fills the Row) or handed a content-width maximum that widthModifier "+
			"takes its percentage of, which is a share of the content rather than "+
			"of the Row.", kotlinRenderer)
	}
	if !strings.Contains(body, "cap.amount > 0f") {
		t.Errorf("%s: rowChildWidth divides by a percentage MaxWidth without "+
			"checking it is positive. `MaxWidth(\"0%%\")` is a division by zero.",
			kotlinRenderer)
	}
	// And the gate no longer turns such a child away.
	if strings.Contains(codeOf(t, kotlinRenderer, "private fun sizedByRow("), "maxWidth.endsWith(") {
		t.Errorf("%s: sizedByRow still refuses a percentage MaxWidth, so the "+
			"division above is unreachable and the child fills the Row as before.",
			kotlinRenderer)
	}
}

// A horizontal Scroll in a Row hugs its content when — and only when — it
// holds no grower.
//
// With a grower it renders through GrMobGrowStrip, whose measure policy reads
// a viewport width that a layout modifier records during the same pass; an
// intrinsic query runs that capture with an unbounded width and the strip
// sizes itself to infinity. Without one it is a plain Row under
// horizontalScrollWhenBounded, which forwards intrinsics to its own content.
func TestAPlainScrollingStripInARowHugsItsContent(t *testing.T) {
	body := valuesOf(t, kotlinRenderer, "private fun isPlainStrip(")
	for _, c := range []struct{ expr, why string }{
		{`child.type == "Scroll"`, "only a Scroll takes this door"},
		{`child.style?.flexDirection == "row"`, "a vertical Scroll cannot answer intrinsics at all"},
		{"children.none { (it.style?.flexGrow ?: 0f) > 0f }",
			"a grower means GrMobGrowStrip, whose viewport capture an intrinsic query would run unbounded"},
	} {
		if !strings.Contains(body, c.expr) {
			t.Errorf("%s: isPlainStrip has no %q — %s", kotlinRenderer, c.expr, c.why)
		}
	}
	if !strings.Contains(codeOf(t, kotlinRenderer, "private fun hugsRowOffer("), "isPlainStrip(child)") {
		t.Errorf("%s: hugsRowOffer does not admit a plain strip, so a horizontal "+
			"Scroll in a Row still fills the offer.", kotlinRenderer)
	}
}
