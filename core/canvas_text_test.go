package core

import (
	"math"
	"reflect"
	"testing"
)

// Gap and Fallback reach the wire as flat keys beside the text's own, each
// only when set, and a span whose ends round to one point is not written.
func TestCanvasTextFallbackWire(t *testing.T) {
	n := renderCanvas(Canvas(100, 50, []Shape{
		{Fill: "#111", Text: &CanvasText{X: 80, Y: 10, Content: "1200", Gap: 4,
			Fallback: &CanvasTextFallback{X: 80, Align: CanvasAlignEnd, Fill: "#fff", From: 0, To: 80}}},
		// A start-aligned fallback, no fill of its own, and no span.
		{Fill: "#222", Text: &CanvasText{X: 10, Y: 20, Content: "a",
			Fallback: &CanvasTextFallback{X: 33.333333}}},
		// A middle fallback whose span collapses on rounding; NaN and
		// infinite gaps are dropped.
		{Fill: "#333", Text: &CanvasText{X: 1, Y: 1, Content: "b", Gap: math.NaN(),
			Fallback: &CanvasTextFallback{X: 2, Align: CanvasAlignMiddle, From: 5.001, To: 5.004}}},
		{Fill: "#444", Text: &CanvasText{X: 1, Y: 1, Content: "c", Gap: math.Inf(1)}},
	}))
	want := []map[string]any{
		{"text": "1200", "at": []float64{80, 10}, "size": 12.0, "fill": "#111", "gap": 4.0,
			"fallbackAt": 80.0, "fallbackAlign": "end", "fallbackFill": "#fff", "fallbackSpan": []float64{0, 80}},
		{"text": "a", "at": []float64{10, 20}, "size": 12.0, "fill": "#222", "fallbackAt": 33.33},
		{"text": "b", "at": []float64{1, 1}, "size": 12.0, "fill": "#333",
			"fallbackAt": 2.0, "fallbackAlign": "middle"},
		{"text": "c", "at": []float64{1, 1}, "size": 12.0, "fill": "#444"},
	}
	for i, c := range n.Children {
		if !reflect.DeepEqual(c.Props, want[i]) {
			t.Errorf("child %d props =\n %#v\nwant\n %#v", i, c.Props, want[i])
		}
	}
}

// CanvasTextPlacement: the bar-value case at three bar lengths, the span
// that refuses an inside place too short for the label, the gap's direction
// for each alignment, and the same verdicts under a mirror.
func TestCanvasTextPlacement(t *testing.T) {
	// A 200-unit box over a 100-unit viewBox, stretched: sx = 2. A 40-unit
	// label, 4 units of gap.
	const boxW, w = 200.0, 40.0
	bar := func(tip float64) CanvasText {
		return CanvasText{X: tip, Align: CanvasAlignStart, Gap: 4,
			Fallback: &CanvasTextFallback{X: tip, Align: CanvasAlignEnd, From: 0, To: tip}}
	}
	for _, tc := range []struct {
		name     string
		text     CanvasText
		left     float64
		fallback bool
	}{
		// Tip at 120: 76 units past it, the label needs 44.
		{"room past the tip", bar(60), 124, false},
		// Tip at 180: 20 past it, so inside, ending 4 short of the tip.
		{"no room past, room inside", bar(90), 180 - 4 - 40, true},
		// Exactly fits past: 156 + 4 + 40 = 200.
		{"fits exactly past the tip", bar(78), 160, false},
		// Within the grace: overruns by 0.4.
		{"overruns by under the grace", bar(78.2), 160.4, false},
		// Tip at 160 leaves 40 past it: room for the label, not for the
		// gap too. The bar is 160 long, so inside.
		{"short by the gap alone", bar(80), 160 - 4 - 40, true},
	} {
		left, fb := CanvasTextPlacement(tc.text, w, boxW, 2, 0, false)
		if math.Abs(left-tc.left) > 1e-9 || fb != tc.fallback {
			t.Errorf("%s: (%v, %v), want (%v, %v)", tc.name, left, fb, tc.left, tc.fallback)
		}
	}

	// A label wider than both the room past the tip and the bar: the span
	// refuses the inside place, so it stays past the tip (and is cut there).
	// Without the span, the inside place would have been taken: the box
	// alone has room for it, from zero at 100.
	wide := CanvasText{X: 80, Gap: 4, Fallback: &CanvasTextFallback{X: 80, Align: CanvasAlignEnd, From: 50, To: 80}}
	if left, fb := CanvasTextPlacement(wide, 70, boxW, 2, 0, false); fb || left != 164 {
		t.Errorf("too wide for both: (%v, %v), want (164, false)", left, fb)
	}
	wide.Fallback.From, wide.Fallback.To = 0, 0
	if _, fb := CanvasTextPlacement(wide, 70, boxW, 2, 0, false); !fb {
		t.Error("with no span, the box alone should admit the inside place")
	}

	// No fallback: always the first place, however far it overruns.
	if left, fb := CanvasTextPlacement(CanvasText{X: 99, Gap: 4}, w, boxW, 2, 0, false); fb || left != 202 {
		t.Errorf("no fallback: (%v, %v), want (202, false)", left, fb)
	}

	// The gap pushes away from the anchor in the direction the text runs,
	// and a middle text ignores it.
	for _, tc := range []struct {
		align CanvasAlign
		left  float64
	}{
		{CanvasAlignStart, 100 + 4},
		{CanvasAlignMiddle, 100 - 20},
		{CanvasAlignEnd, 100 - 4 - 40},
	} {
		if left, _ := CanvasTextPlacement(CanvasText{X: 50, Align: tc.align, Gap: 4}, w, boxW, 2, 0, false); left != tc.left {
			t.Errorf("%s: left %v, want %v", tc.align, left, tc.left)
		}
	}

	// Under a mirror the verdict is the same and the left edge is the
	// unmirrored extent reflected: left' = boxW − (left + w).
	for _, tip := range []float64{60, 78, 80, 90} {
		sx, ox := MirrorCanvasMapping(2, 0, boxW)
		l0, f0 := CanvasTextPlacement(bar(tip), w, boxW, 2, 0, false)
		l1, f1 := CanvasTextPlacement(bar(tip), w, boxW, sx, ox, true)
		if f0 != f1 || math.Abs(l1-(boxW-(l0+w))) > 1e-9 {
			t.Errorf("tip %v mirrored: (%v, %v), want (%v, %v)", tip, l1, f1, boxW-(l0+w), f0)
		}
	}

	// A fit mapping's offset moves the anchor, and the box is the whole box,
	// letterbox included: a 100-wide viewBox centred in a 300 box at sx = 2
	// has 50 units of slack each side for a label to use.
	edge := CanvasText{X: 100, Fallback: &CanvasTextFallback{X: 100, Align: CanvasAlignEnd}}
	if left, fb := CanvasTextPlacement(edge, w, 300, 2, 50, false); fb || left != 250 {
		t.Errorf("letterbox: (%v, %v), want (250, false)", left, fb)
	}
}
