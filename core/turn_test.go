package core

import (
	"math"
	"testing"
)

func TestScaleStoresZeroAsTheSentinelAndOneAsOne(t *testing.T) {
	for _, c := range []struct {
		in, stored, factor float64
		declared           bool
	}{
		{2, 2, 2, true},
		{1, 1, 1, true},
		{0.25, 0.25, 0.25, true},
		{0, ScaleNone, 0, true},
		{-3, ScaleNone, 0, true}, // a reflection is not Scale's to make
		{math.NaN(), 0, 1, false},
		{math.Inf(1), 0, 1, false},
	} {
		var s Style
		Scale(c.in).Apply(&s)
		if s.Scale != c.stored && !(math.IsNaN(s.Scale) && math.IsNaN(c.stored)) {
			t.Errorf("Scale(%v) stored %v, want %v", c.in, s.Scale, c.stored)
		}
		factor, declared := s.ScaleFactor()
		if factor != c.factor || declared != c.declared {
			t.Errorf("Scale(%v).ScaleFactor() = %v, %v; want %v, %v",
				c.in, factor, declared, c.factor, c.declared)
		}
	}
}

// Both ends of the range survive the merge, as Opacity's do, so a role style
// can zoom a node in and back out.
func TestUseStyleMergesScaleBothWays(t *testing.T) {
	var zoomed, back Style
	Scale(2).Apply(&zoomed)
	Scale(1).Apply(&back)
	target := zoomed
	back.applyTo(&target)
	if target.Scale != 1 {
		t.Errorf("merging Scale(1) over Scale(2) left %v", target.Scale)
	}
	var gone Style
	Scale(0).Apply(&gone)
	gone.applyTo(&target)
	if f, ok := target.ScaleFactor(); f != 0 || !ok {
		t.Errorf("merging Scale(0) left %v, %v", f, ok)
	}
}

func TestRotateYSetsTheAngleIncludingZero(t *testing.T) {
	s := Style{RotateY: 180}
	RotateY(0).Apply(&s)
	if s.RotateY != 0 {
		t.Errorf("RotateY(0) left %v", s.RotateY)
	}
	RotateY(-540).Apply(&s)
	if s.RotateY != -540 {
		t.Errorf("the winding was not kept: %v", s.RotateY)
	}
}

// The merge is "non-zero wins" for the angle, Rotate's rule, and one-way for
// the flag, MirrorRTL's rule.
func TestUseStyleMergesTheTurnAndCannotUnhideABack(t *testing.T) {
	target := Style{RotateY: 180, BackfaceHidden: true}
	Style{}.applyTo(&target)
	if target.RotateY != 180 || !target.BackfaceHidden {
		t.Errorf("an empty style cleared the turn: %+v", target)
	}
	Style{RotateY: 45}.applyTo(&target)
	if target.RotateY != 45 {
		t.Errorf("a turn did not merge over another: %v", target.RotateY)
	}
}

// The facing rule the natives transliterate: turned away exactly while the
// angle's cosine is negative, so (90, 270) and every 360 after, either way.
func TestTurnedAwayIsTheCosineRule(t *testing.T) {
	for deg, away := range map[float64]bool{
		0: false, 89: false, 91: true, 180: true, -180: true, 269: true,
		271: false, 360: false, 450 + 1: true, -91: true, -89: false,
	} {
		if got := (Style{RotateY: deg}).TurnedAway(); got != away {
			t.Errorf("RotateY %v: TurnedAway = %v, want %v", deg, got, away)
		}
	}
}

func TestBackfaceHiddenSetsTheFlag(t *testing.T) {
	var s Style
	BackfaceHidden().Apply(&s)
	if !s.BackfaceHidden {
		t.Error("BackfaceHidden() did not set the flag")
	}
}
