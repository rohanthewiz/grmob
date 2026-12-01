package core

import (
	"encoding/json"
	"strings"
	"testing"
)

// renderOne builds a view's node the way a render pass would.
func renderOne(v View) *Node {
	ctx := NewContext()
	ctx.BeginRenderPass()
	return v.Render(ctx)
}

// The prop sets the field on a Text, which takes StyleProps only and so is
// the node type this prop exists for.
func TestMirrorsRTLSetsTheFieldOnAText(t *testing.T) {
	n := renderOne(Text("▸", MirrorsRTL()))
	if n.Style == nil || !n.Style.MirrorRTL {
		t.Fatalf("Text(\"▸\", MirrorsRTL()) did not carry MirrorRTL: %+v", n.Style)
	}
	// Not on a plain Text: opt-in, like CanvasMirrorsRTL.
	if n := renderOne(Text("▸")); n.Style != nil && n.Style.MirrorRTL {
		t.Error("a Text that did not ask to mirror carries MirrorRTL")
	}
}

// Written to the wire only when set, so every existing node's patch is
// byte-identical to what it was before the field existed.
func TestMirrorRTLIsOmittedFromTheWireUnlessSet(t *testing.T) {
	plain, err := json.Marshal(Style{FontSize: 12})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(plain), "MirrorRTL") {
		t.Errorf("an unmirrored Style wrote MirrorRTL: %s", plain)
	}
	mirrored, err := json.Marshal(Style{MirrorRTL: true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mirrored), `"MirrorRTL":true`) {
		t.Errorf("a mirrored Style did not write MirrorRTL:true: %s", mirrored)
	}
}

// One-way merge: a role style can turn mirroring on and its silence cannot
// turn it off.
func TestUseStyleMergesMirrorRTLOneWay(t *testing.T) {
	base := Style{}
	UseStyle(Style{MirrorRTL: true}).Apply(&base)
	if !base.MirrorRTL {
		t.Fatal("UseStyle(Style{MirrorRTL: true}) did not set the field")
	}
	UseStyle(Style{FontSize: 14}).Apply(&base)
	if !base.MirrorRTL {
		t.Error("a merge that said nothing about mirroring cleared it")
	}
}

// On a Canvas the Style form becomes the canvas's own reflection. Both halves
// matter: the prop has to appear, or the drawing stays put under RTL, and the
// field has to go, or a renderer that reads both reflects the canvas twice
// (which is no reflection at all) and the web runtime writes a transform on
// the <svg> that CanvasMirrorsRTL's `scale` would then undo.
func TestMirrorsRTLOnACanvasIsTheCanvasMirror(t *testing.T) {
	shapes := []Shape{{Path: Line(0, 0, 10, 10), Stroke: "#000"}}
	n := renderOne(Canvas(10, 10, shapes, MirrorsRTL()))
	if got := n.Props["mirror"]; got != true {
		t.Errorf("Canvas(…, MirrorsRTL()) wrote mirror = %v, want true", got)
	}
	if n.Style.MirrorRTL {
		t.Error("Canvas(…, MirrorsRTL()) kept MirrorRTL in its Style as well as the prop")
	}
	// The same wire as the canvas's own prop, so a reader of either spelling
	// sees one thing.
	viaProp := renderOne(Canvas(10, 10, shapes, CanvasMirrorsRTL))
	if !n.Style.Equal(viaProp.Style) {
		t.Errorf("the two spellings left different Styles:\n %+v\n %+v", n.Style, viaProp.Style)
	}
}
