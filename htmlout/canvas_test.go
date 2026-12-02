package htmlout

import (
	"encoding/xml"
	"io"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/rohanthewiz/grmob/core"
)

func TestPathDataSpellsEachOpcode(t *testing.T) {
	got := PathData([]float64{0, 0, 1.5, 1, 10, 20, 2, 1, 2, 3, 4, 5, 6, 3})
	if want := "M0 1.5L10 20C1 2 3 4 5 6Z"; got != want {
		t.Errorf("PathData = %q, want %q", got, want)
	}
	// A truncated operation ends the path rather than failing it.
	if got := PathData([]float64{0, 1, 2, 1, 3}); got != "M1 2" {
		t.Errorf("truncated PathData = %q", got)
	}
	if got := PathData([]float64{0, 1, 2, 9, 1, 1}); got != "M1 2" {
		t.Errorf("unknown opcode PathData = %q", got)
	}
}

// The JSON-decoded form of the props ([]any, not []float64) draws the same.
func TestCanvasShapeAttrsAcceptDecodedProps(t *testing.T) {
	typed := CanvasShapeAttrs(map[string]any{"d": []float64{0, 1, 2}, "stroke": "#000", "strokeWidth": 2.0, "dash": []float64{4, 2}}, "g", "s", "c")
	decoded := CanvasShapeAttrs(map[string]any{"d": []any{0.0, 1.0, 2.0}, "stroke": "#000", "strokeWidth": 2.0, "dash": []any{4.0, 2.0}}, "g", "s", "c")
	if strings.Join(typed, "|") != strings.Join(decoded, "|") {
		t.Errorf("typed %v != decoded %v", typed, decoded)
	}
}

func TestCanvasExport(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	node := core.Canvas(100, 50, []core.Shape{
		{Path: core.Rect(0, 0, 100, 50), Fill: "#eee"},
		{Path: core.Line(0, 50, 100, 0), Stroke: "#123456", StrokeWidth: 2, Cap: core.CapRound},
	}, core.CanvasStretch, core.Height("120px"), core.AccessibilityLabel("Rising")).Render(ctx)

	html := ExportHTML(node)
	for _, want := range []string{
		`<svg`,
		`viewBox="0 0 100 50"`,
		`preserveAspectRatio="none"`,
		`display:block; width:100%; overflow:visible; aspect-ratio:100 / 50; height:120px`,
		`role="img"`,
		`aria-label="Rising"`,
		`<path d="M0 0L100 0L100 50L0 50Z" fill="#eee"`,
		`<path d="M0 50L100 0" fill="none" stroke="#123456" stroke-width="2" vector-effect="non-scaling-stroke" stroke-linecap="round"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("export missing %s\n%s", want, html)
		}
	}
}

func TestUnlabelledCanvasExportsHidden(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	html := ExportHTML(core.Canvas(10, 10, nil).Render(ctx))
	if !strings.Contains(html, `aria-hidden="true"`) || !strings.Contains(html, `preserveAspectRatio="xMidYMid meet"`) {
		t.Errorf("unlabelled canvas export:\n%s", html)
	}
}

// A gradient shape exports a leading <defs> chrome element holding a
// userSpaceOnUse paint server, and its <path> fills by reference; the JSON-
// decoded prop forms export the same; a flat canvas gets no <defs>.
func TestCanvasGradientExport(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	node := core.Canvas(100, 50, []core.Shape{
		{Path: core.Rect(0, 0, 100, 50), Fill: "#eee"},
		{Path: core.Rect(0, 0, 100, 50), FillGradient: core.LinearGradientFill(0, 0, 0, 50, core.Stop(0, "#2A78D666"), core.Stop(1, "#2A78D600"))},
		{Path: core.Circle(50, 25, 20), FillRule: core.FillEvenOdd, FillGradient: core.RadialGradientFill(50, 25, 20, core.Stop(0, "#ffffff"), core.Stop(1, "#000000"))},
	}).Render(ctx)

	// Compared with the pretty-printer's whitespace between tags removed, and
	// case-sensitively: SVG's camelCase tag names must survive the export for
	// an XML reader, which matches them exactly.
	html := regexp.MustCompile(`>\s+<`).ReplaceAllString(ExportHTML(node), "><")
	for _, want := range []string{
		`<defs data-grmob-chrome="gradients"><linearGradient id="grmob-root-fill-1" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="0" y2="50"><stop offset="0" stop-color="#2A78D666"></stop><stop offset="1" stop-color="#2A78D600"></stop></linearGradient><radialGradient id="grmob-root-fill-2" gradientUnits="userSpaceOnUse" cx="50" cy="25" r="20">`,
		`fill="#eee"`,
		`fill="url(#grmob-root-fill-1)"`,
		`fill="url(#grmob-root-fill-2)" fill-rule="evenodd"`,
		`</linearGradient>`,
		`</radialGradient>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("export missing %s\n%s", want, html)
		}
	}
	if strings.Index(html, "<defs") > strings.Index(html, "<path") {
		t.Error("the <defs> must lead the shapes, where chromeOffset expects chrome")
	}

	decoded := map[string]any{"gradient": "linear", "gradientAt": []any{0.0, 0.0, 0.0, 50.0},
		"gradientStops": []any{0.0, 1.0}, "gradientColors": []any{"#2A78D666", "#2A78D600"}}
	tagT, attrsT, stopsT := CanvasGradient(node.Children[1].Props, "g")
	tagD, attrsD, stopsD := CanvasGradient(decoded, "g")
	if tagT != tagD || strings.Join(attrsT, "|") != strings.Join(attrsD, "|") || len(stopsT) != len(stopsD) {
		t.Errorf("typed %s %v %v != decoded %s %v %v", tagT, attrsT, stopsT, tagD, attrsD, stopsD)
	}
	if tag, _, _ := CanvasGradient(map[string]any{"gradient": "linear", "gradientAt": []float64{0, 0, 1, 1},
		"gradientStops": []float64{0, 1}, "gradientColors": []string{"#000"}}, "g"); tag != "" {
		t.Error("mismatched stops and colours produced a gradient")
	}

	flat := ExportHTML(core.Canvas(10, 10, []core.Shape{{Path: core.Rect(0, 0, 10, 10), Fill: "#000"}}).Render(ctx))
	if strings.Contains(flat, "<defs") {
		t.Errorf("a canvas with no gradient wrote a <defs>: %s", flat)
	}
}

// A stroke gradient gets its own server, after the same shape's fill one and
// under a "-stroke-i" id, and the <path> strokes by reference with its width
// and non-scaling rule intact. A degenerate stroke gradient is the flat stroke
// Go reduced it to.
func TestCanvasStrokeGradientExport(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	node := core.Canvas(100, 50, []core.Shape{
		{Path: core.Rect(0, 0, 100, 50),
			FillGradient:   core.LinearGradientFill(0, 0, 0, 50, core.Stop(0, "#ffffff"), core.Stop(1, "#000000")),
			StrokeGradient: core.LinearGradientFill(0, 0, 100, 0, core.Stop(0, "#2A78D6"), core.Stop(1, "#EB6834")),
			StrokeWidth:    3, Cap: core.CapRound},
		{Path: core.Line(0, 0, 10, 10), StrokeGradient: core.RadialGradientFill(5, 5, 0, core.Stop(0, "#000000"), core.Stop(1, "#123456"))},
	}).Render(ctx)

	html := regexp.MustCompile(`>\s+<`).ReplaceAllString(ExportHTML(node), "><")
	for _, want := range []string{
		`<linearGradient id="grmob-root-fill-0"`,
		`</linearGradient><linearGradient id="grmob-root-stroke-0" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="100" y2="0">`,
		`fill="url(#grmob-root-fill-0)" stroke="url(#grmob-root-stroke-0)" stroke-width="3" vector-effect="non-scaling-stroke" stroke-linecap="round"`,
		`fill="none" stroke="#123456" stroke-width="1"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("export missing %s\n%s", want, html)
		}
	}
	if strings.Contains(html, "grmob-root-stroke-1") {
		t.Error("a degenerate stroke gradient wrote a server")
	}

	// Malformed stroke keys draw no stroke, not a reference to nothing.
	bad := CanvasShapeAttrs(map[string]any{"d": []float64{0, 0, 0}, "strokeGradient": "linear",
		"strokeGradientAt": []float64{0, 0, 1}, "strokeGradientStops": []float64{0, 1},
		"strokeGradientColors": []string{"#000", "#fff"}, "strokeWidth": 1.0}, "g", "s", "c")
	if strings.Contains(strings.Join(bad, " "), "stroke") {
		t.Errorf("malformed stroke gradient still stroked: %v", bad)
	}
}

// The <svg> of an export parses as XML with its gradient servers under their
// exact SVG names, which is what a non-HTML consumer of the export sees.
func TestCanvasGradientExportIsXMLCased(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	out := ExportHTML(core.Canvas(10, 10, []core.Shape{
		{Path: core.Rect(0, 0, 10, 10), FillGradient: core.LinearGradientFill(0, 0, 10, 0, core.Stop(0, "#000000"), core.Stop(1, "#ffffff"))},
		{Path: core.Circle(5, 5, 4), StrokeGradient: core.RadialGradientFill(5, 5, 4, core.Stop(0, "#000000"), core.Stop(1, "#ffffff"))},
	}).Render(ctx))
	start, end := strings.Index(out, "<svg"), strings.LastIndex(out, "</svg>")
	if start < 0 || end < 0 {
		t.Fatalf("no <svg> in export:\n%s", out)
	}
	dec := xml.NewDecoder(strings.NewReader(out[start : end+len("</svg>")]))
	seen := map[string]bool{}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("the exported <svg> is not well-formed XML: %v", err)
		}
		if se, ok := tok.(xml.StartElement); ok {
			seen[se.Name.Local] = true
		}
	}
	for _, name := range []string{"linearGradient", "radialGradient", "stop", "path"} {
		if !seen[name] {
			t.Errorf("an XML reader found no <%s>; saw %v", name, seen)
		}
	}
}

// Clips go in the leading <defs> as <clipPath>s, in their exact SVG case, and
// a shape refers to its own by slot; a text shape is a <g> carrying its clip
// around a <text> carrying the counter-scale, with its content escaped.
func TestCanvasClipAndTextExport(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	out := ExportHTML(core.Canvas(100, 50, []core.Shape{
		{Path: core.Rect(0, 0, 100, 50), Fill: "#eee", Clip: core.Rect(0, 0, 50, 50)},
		{Fill: "#111", Clip: core.Rect(0, 0, 50, 50), Text: &core.CanvasText{
			X: 25, Y: 10, Content: "<b>&", Bold: true, Align: core.CanvasAlignMiddle, VAlign: core.CanvasVAlignTop,
		}},
		{Fill: "#222", Text: &core.CanvasText{X: 100, Y: 50, Content: "Dec", Size: 9, Align: core.CanvasAlignEnd}},
	}).Render(ctx))
	for _, want := range []string{
		`<clipPath id="grmob-root-clip-0" clipPathUnits="userSpaceOnUse">`,
		`<clipPath id="grmob-root-clip-1" clipPathUnits="userSpaceOnUse">`,
		`<path d="M0 0L50 0L50 50L0 50Z"`,
		`<path d="M0 0L100 0L100 50L0 50Z" clip-path="url(#grmob-root-clip-0)" fill="#eee"`,
		`<g clip-path="url(#grmob-root-clip-1)">`,
		`<text x="25" y="10" font-size="12" text-anchor="middle" dominant-baseline="text-before-edge" font-weight="700" fill="#111" direction="ltr" style="transform-box:view-box; transform-origin:25px 10px; scale:var(--grmob-canvas-ix, 1) var(--grmob-canvas-iy, 1)">`,
		`&lt;b&gt;&amp;`,
		`<text x="100" y="50" font-size="9" text-anchor="end" dominant-baseline="central" fill="#222" direction="ltr"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("export missing %s\n%s", want, out)
		}
	}
	if strings.Contains(out, "grmob-root-clip-2") {
		t.Error("an unclipped text wrote a clip")
	}
	start, end := strings.Index(out, "<svg"), strings.LastIndex(out, "</svg>")
	dec := xml.NewDecoder(strings.NewReader(out[start : end+len("</svg>")]))
	seen := map[string]bool{}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("the exported <svg> is not well-formed XML: %v", err)
		}
		if se, ok := tok.(xml.StartElement); ok {
			seen[se.Name.Local] = true
		}
	}
	for _, name := range []string{"clipPath", "g", "text"} {
		if !seen[name] {
			t.Errorf("an XML reader found no <%s>; saw %v", name, seen)
		}
	}
}

// In a mirroring canvas a text inherits the document's direction and folds
// --grmob-inline into its x scale, so its glyphs reflect back about the anchor.
func TestCanvasTextExportInAMirroredCanvas(t *testing.T) {
	_, text := CanvasTextAttrs(map[string]any{"text": "a", "at": []float64{10, 5}, "size": 12.0}, "", true)
	got := strings.Join(text, " ")
	if strings.Contains(got, "direction") {
		t.Errorf("a mirrored canvas's text pins its direction: %s", got)
	}
	if !strings.Contains(got, "scale:calc(var(--grmob-inline, 1) * var(--grmob-canvas-ix, 1)) var(--grmob-canvas-iy, 1)") {
		t.Errorf("a mirrored canvas's text does not reflect back: %s", got)
	}
}

// A canvas holding text is a size container, and its text's counter-scale
// is stated in container query units, because a static export has no script
// to measure the box with: vw/W and vh/H when stretched, the larger of the
// two when fitted. Both come after the fixed chassis (the mirror's scale
// included) and ahead of the author's style. A canvas without text carries
// neither, which TestCanvasExport pins by its exact chassis.
func TestATextCanvasExportsAsASizeContainer(t *testing.T) {
	const w, h = "tan(atan2(100cqw, 1px))", "tan(atan2(100cqh, 1px))"
	const contained = "container-type:size; contain-intrinsic-size:300px 150px; "
	label := core.Shape{Fill: "#000", Text: &core.CanvasText{X: 10, Y: 5, Content: "a"}}
	for _, c := range []struct {
		what string
		v    core.View
		want string
	}{
		{"stretched, with a stated Height",
			core.Canvas(100, 20, []core.Shape{label}, core.CanvasStretch, core.Height("60px")),
			`style="display:block; width:100%; overflow:visible; aspect-ratio:100 / 20; ` + contained +
				`--grmob-canvas-ix:calc(100 / ` + w + `); --grmob-canvas-iy:calc(20 / ` + h + `); height:60px"`},
		{"fitted",
			core.Canvas(120, 64, []core.Shape{{Path: core.Line(0, 0, 1, 1), Stroke: "#000"}, label}),
			`style="display:block; width:100%; overflow:visible; aspect-ratio:120 / 64; ` + contained +
				`--grmob-canvas-ix:max(120 / ` + w + `, 64 / ` + h + `); --grmob-canvas-iy:max(120 / ` + w + `, 64 / ` + h + `)"`},
		{"mirrored",
			core.Canvas(100, 50, []core.Shape{label}, core.CanvasStretch, core.CanvasMirrorsRTL),
			`aspect-ratio:100 / 50; scale:var(--grmob-inline, 1) 1; ` + contained + `--grmob-canvas-ix:calc(100 / ` + w + `)`},
	} {
		ctx := core.NewContext()
		ctx.BeginRenderPass()
		node := c.v.Render(ctx)
		if out := ExportHTML(node); !strings.Contains(out, c.want) {
			t.Errorf("%s: export missing\n  %s\n%s", c.what, c.want, out)
		}
		// The pairs the runtime is held to (wasm/verify) are the ones written.
		if got := CanvasTextContainment(node); !reflect.DeepEqual(got, []string{
			"container-type", "size", "contain-intrinsic-size", "300px 150px"}) {
			t.Errorf("%s: CanvasTextContainment = %q", c.what, got)
		}
	}
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	if got := CanvasTextContainment(core.Canvas(10, 10, []core.Shape{{Path: core.Line(0, 0, 1, 1)}}).Render(ctx)); got != nil {
		t.Errorf("a canvas without text is a container: %q", got)
	}
	// A non-positive side reads as 100, core.CanvasMapping's rule. Canvas
	// never writes one, but decoded props are not Canvas's to vouch for.
	if got := canvasTextScaleVars(map[string]any{"vw": 0.0, "vh": -2.0, "scale": "stretch"}); got !=
		"--grmob-canvas-ix:calc(100 / "+w+"); --grmob-canvas-iy:calc(100 / "+h+")" {
		t.Errorf("non-positive viewBox sides: %s", got)
	}
}

// A gap is a translate of G·ix user units, signed by the anchor: +G for
// start, −G for end, none for middle (which ignores it) or for no gap.
func TestCanvasTextGapIsASignedTranslate(t *testing.T) {
	style := func(align string, gap any) string {
		props := map[string]any{"text": "a", "at": []float64{10, 5}, "size": 12.0}
		if align != "" {
			props["align"] = align
		}
		if gap != nil {
			props["gap"] = gap
		}
		_, text := CanvasTextAttrs(props, "", false)
		return text[len(text)-1]
	}
	for _, tc := range []struct {
		align string
		gap   any
		want  string
	}{
		{"", 4.0, "; translate:calc(4 * var(--grmob-canvas-ix, 1) * 1px) 0"},
		{"end", 4.0, "; translate:calc(-4 * var(--grmob-canvas-ix, 1) * 1px) 0"},
		{"middle", 4.0, ""},
		{"", nil, ""},
	} {
		got := style(tc.align, tc.gap)
		if tc.want == "" {
			if strings.Contains(got, "translate") {
				t.Errorf("align %q gap %v: unexpected translate in %s", tc.align, tc.gap, got)
			}
			continue
		}
		if !strings.HasSuffix(got, tc.want) {
			t.Errorf("align %q gap %v: style %s, want it to end %s", tc.align, tc.gap, got, tc.want)
		}
	}
}

// The fallback props put the second place in for the first and drop the
// fallback keys, keeping everything else; a text without one has none.
func TestCanvasTextFallbackProps(t *testing.T) {
	props := map[string]any{"text": "1200", "at": []float64{80, 10}, "size": 12.0, "fill": "#111",
		"gap": 4.0, "clip": []float64{0, 0, 0}, "fallbackAt": 80.0, "fallbackAlign": "end",
		"fallbackFill": "#fff", "fallbackSpan": []float64{0, 80}}
	got, ok := CanvasTextFallbackProps(props)
	want := map[string]any{"text": "1200", "at": []float64{80, 10}, "size": 12.0, "fill": "#fff",
		"gap": 4.0, "clip": []float64{0, 0, 0}, "align": "end"}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("fallback props =\n %#v\nwant\n %#v", got, want)
	}
	// A start fallback under a middle text drops the align; no fill of its
	// own keeps the text's.
	got, _ = CanvasTextFallbackProps(map[string]any{"text": "a", "at": []float64{1, 2}, "size": 12.0,
		"fill": "#111", "align": "middle", "fallbackAt": 9.0})
	if _, has := got["align"]; has || got["fill"] != "#111" || !reflect.DeepEqual(got["at"], []float64{9, 2}) {
		t.Errorf("start fallback = %#v", got)
	}
	if _, ok := CanvasTextFallbackProps(map[string]any{"text": "a"}); ok {
		t.Error("a text without a fallback reported one")
	}
}
