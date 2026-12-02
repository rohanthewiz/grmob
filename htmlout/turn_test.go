package htmlout

import (
	"strings"
	"testing"

	"github.com/rohanthewiz/grmob/core"
)

// core.RotateY, core.BackfaceHidden and core.Scale in a static export: the two
// ends of Rotate's transform list, in the order core's turn.go fixes for every
// target, and the direction rule the turn's angle reads.

func exportBoxes(styles ...*core.Style) string {
	n := &core.Node{Type: "Column"}
	for _, s := range styles {
		n.Children = append(n.Children, &core.Node{Type: "Box", Style: s})
	}
	return ExportHTML(n)
}

func TestTurnExportsAPerspectiveTurnWithItsDirectionRule(t *testing.T) {
	out := exportBoxes(&core.Style{RotateY: 30})
	want := "transform:perspective(1000px) rotateY(calc(var(--grmob-inline, 1) * 30deg))"
	if !strings.Contains(out, want) {
		t.Errorf("no %q in:\n%s", want, out)
	}
	if !strings.Contains(out, core.TranslateDirectionCSS) {
		t.Errorf("a turn without the direction rule is physical under RTL:\n%s", out)
	}
}

// Outermost to innermost, as CSS reads a transform list left to right: the
// perspective has to project the rest, and the scale is applied first.
func TestTheWholeTransformListKeepsCoresOrder(t *testing.T) {
	out := exportBoxes(&core.Style{RotateY: 180, MirrorRTL: true, Rotate: 90, Scale: 1.5})
	want := "transform:" + TurnTransform(180) + " " + MirrorTransform + " rotate(90deg) scale(1.5)"
	if !strings.Contains(out, want) {
		t.Errorf("no %q in:\n%s", want, out)
	}
}

// A face that hides its back writes its turn at zero too, so a turn to or
// from zero interpolates at one perspective on the live page; the export
// writes the same declaration so the two web targets stay one string.
func TestABackfaceHiddenFaceWritesItsTurnAtZero(t *testing.T) {
	out := exportBoxes(&core.Style{BackfaceHidden: true})
	if !strings.Contains(out, "transform:"+TurnTransform(0)) {
		t.Errorf("a hidden-back face at zero wrote no turn:\n%s", out)
	}
	if !strings.Contains(out, "backface-visibility:hidden") {
		t.Errorf("no backface-visibility:hidden:\n%s", out)
	}
}

func TestScaleExportsItsFactorIncludingZero(t *testing.T) {
	var none, half core.Style
	core.Scale(0).Apply(&none)
	core.Scale(0.5).Apply(&half)
	out := exportBoxes(&none, &half)
	for _, want := range []string{"transform:scale(0)", "transform:scale(0.5)"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in:\n%s", want, out)
		}
	}
}

// Opt-in: a tree that neither turns, hides a back nor scales writes none of
// it, and gains no direction rule on their account.
func TestAnUnturnedUnscaledExportIsUnchanged(t *testing.T) {
	out := exportBoxes(&core.Style{Rotate: 45})
	for _, absent := range []string{"perspective(", "rotateY(", "backface-visibility", "scale(", core.TranslateDirectionCSS} {
		if strings.Contains(out, absent) {
			t.Errorf("%q in an export that asked for none of it:\n%s", absent, out)
		}
	}
	if !strings.Contains(out, "transform:rotate(45deg)") {
		t.Errorf("Rotate's declaration changed:\n%s", out)
	}
}
