package htmlout

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/rohanthewiz/grmob/core"
)

// Nodes are built directly rather than through core views: the exporter's
// contract is Node-in/HTML-out, and going through views would drag a Context
// into tests that exercise none of its behavior.

func textNode(content string) *core.Node {
	return &core.Node{Type: "Text", Props: map[string]any{"content": content}}
}

// --- Escaping ---------------------------------------------------------------
//
// The exporter emits user-originated strings (text content, input values,
// labels, srcs) into markup. Anything that arrives from state or a data source
// must not be interpretable as markup on the way out.

func TestTextContentIsEscaped(t *testing.T) {
	out := ExportHTML(textNode(`<script>alert(1)</script>`))
	if strings.Contains(out, "<script>") {
		t.Fatalf("text content rendered as live markup:\n%s", out)
	}
	if !strings.Contains(out, "&lt;script&gt;") {
		t.Fatalf("expected entity-escaped content, got:\n%s", out)
	}
}

func TestButtonLabelIsEscaped(t *testing.T) {
	n := &core.Node{Type: "Button", Props: map[string]any{"label": `<b>bold</b>`}}
	out := ExportHTML(n)
	if strings.Contains(out, "<b>") {
		t.Fatalf("button label rendered as live markup:\n%s", out)
	}
}

func TestTextAreaValueCannotCloseTheElement(t *testing.T) {
	n := &core.Node{Type: "TextArea", Props: map[string]any{"value": `</textarea><script>x()</script>`}}
	out := ExportHTML(n)
	if strings.Contains(out, "<script>") {
		t.Fatalf("textarea value broke out of the element:\n%s", out)
	}
}

// A double quote in an attribute value is the breakout character: unescaped,
// everything after it parses as further attributes on the element.
func TestInputValueCannotInjectAttributes(t *testing.T) {
	n := &core.Node{Type: "Input", Props: map[string]any{
		"value":       `" onfocus="steal()`,
		"placeholder": "name",
	}}
	out := ExportHTML(n)
	if strings.Contains(out, `" onfocus="`) {
		t.Fatalf("input value broke out of its attribute:\n%s", out)
	}
}

func TestPlaceholderCannotInjectAttributes(t *testing.T) {
	n := &core.Node{Type: "Input", Props: map[string]any{
		"value":       "",
		"placeholder": `" onmouseover="pwn()`,
	}}
	out := ExportHTML(n)
	if strings.Contains(out, `" onmouseover="`) {
		t.Fatalf("placeholder broke out of its attribute:\n%s", out)
	}
}

func TestImageSrcCannotInjectAttributes(t *testing.T) {
	n := &core.Node{Type: "Image", Props: map[string]any{"src": `x" onerror="pwn()`}}
	out := ExportHTML(n)
	if strings.Contains(out, `" onerror="`) {
		t.Fatalf("img src broke out of its attribute:\n%s", out)
	}
}

// --- Structure --------------------------------------------------------------

func TestDocumentWrapper(t *testing.T) {
	out := ExportHTML(textNode("hi"))
	if !strings.HasPrefix(out, "<!DOCTYPE html>") {
		t.Fatalf("missing doctype:\n%s", out)
	}
	// The body carries bodyStyle: a long word breaks rather than spilling,
	// as it does on both natives.
	for _, want := range []string{`<html lang="en">`, `<body style="overflow-wrap:break-word">`, "</body>", "</html>"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
}

func TestContainerWrapsChildren(t *testing.T) {
	n := &core.Node{Type: "Column", Children: []*core.Node{textNode("a"), textNode("b")}}
	out := ExportHTML(n)
	if got := strings.Count(out, "<span"); got != 2 {
		t.Fatalf("expected 2 spans, got %d:\n%s", got, out)
	}
	if !strings.Contains(out, "<div") || !strings.Contains(out, "</div>") {
		t.Fatalf("column did not render as a div:\n%s", out)
	}
}

// A Spacer is a square void on both natives (Compose Spacer(Modifier.size),
// SwiftUI Color.clear.frame(width:height:)), so both axes have to be sized
// here. Height alone — what this emitted for the whole life of the exporter —
// made a Spacer inside a Row a zero-width box, invisible on the web and n
// points wide on device.
func TestSpacerSizesBothAxes(t *testing.T) {
	n := &core.Node{Type: "Spacer", Props: map[string]any{"size": 20}}
	out := ExportHTML(n)
	for _, want := range []string{"width:20px", "height:20px", "flex-shrink:0"} {
		if !strings.Contains(out, want) {
			t.Fatalf("spacer missing %q:\n%s", want, out)
		}
	}
}

func TestCheckboxChecked(t *testing.T) {
	n := &core.Node{Type: "Checkbox", Props: map[string]any{"checked": true}}
	out := ExportHTML(n)
	if !strings.Contains(out, `type="checkbox"`) || !strings.Contains(out, "checked") {
		t.Fatalf("checkbox not rendered checked:\n%s", out)
	}
}

// A Slider is a range input whose bounds ride as attributes, in the shortest
// form that round-trips (no "30.000000").
func TestSliderExportsRangeAttributes(t *testing.T) {
	n := &core.Node{Type: "Slider", Props: map[string]any{"value": 12.5, "min": 0.0, "max": 30.0}}
	out := ExportHTML(n)
	for _, want := range []string{`type="range"`, `min="0"`, `max="30"`, `value="12.5"`} {
		if !strings.Contains(out, want) {
			t.Errorf("slider export lacks %s:\n%s", want, out)
		}
	}
	if strings.Contains(out, "step=") {
		t.Errorf("unset step was exported:\n%s", out)
	}
	n.Props["step"] = 0.5
	if out := ExportHTML(n); !strings.Contains(out, `step="0.5"`) {
		t.Errorf("step not exported:\n%s", out)
	}
}

// Callback IDs ride out as data attributes; the WASM runtime dispatches on
// them, so their names are a contract.
func TestCallbackAttrsEmitted(t *testing.T) {
	n := &core.Node{
		Type:     "Button",
		Props:    map[string]any{"label": "Go", "onClick": "cb_0"},
		Children: nil,
	}
	out := ExportHTML(n)
	if !strings.Contains(out, `data-onclick="cb_0"`) {
		t.Fatalf("missing data-onclick attribute:\n%s", out)
	}
}

// The focus edges ride out the same way. They matter more than the others
// here because they are the only events the export can carry that the native
// renderers wire on one node type only — a browser focuses far more than a
// phone does, and the export must not second-guess that.
func TestFocusCallbackAttrsEmitted(t *testing.T) {
	n := &core.Node{
		Type: "Input",
		Props: map[string]any{
			"value":   "",
			"onFocus": "cb_3",
			"onBlur":  "cb_4",
		},
	}
	out := ExportHTML(n)
	if !strings.Contains(out, `data-onfocus="cb_3"`) {
		t.Fatalf("missing data-onfocus attribute:\n%s", out)
	}
	if !strings.Contains(out, `data-onblur="cb_4"`) {
		t.Fatalf("missing data-onblur attribute:\n%s", out)
	}
}

// A focus command exports as autofocus, and only as autofocus. The epoch is a
// runtime coordination number — it says *when*, which a snapshot cannot ask —
// so it never reaches the document; what survives is the standing instruction
// the last command left behind, and HTML already spells that.
func TestFocusCommandExportsAsAutofocus(t *testing.T) {
	n := &core.Node{
		Type: "Input",
		Props: map[string]any{
			"value":       "",
			"focusEpoch":  4,
			"focusAction": "focus",
		},
	}
	out := ExportHTML(n)
	if !strings.Contains(out, `autofocus="autofocus"`) {
		t.Fatalf("missing autofocus attribute:\n%s", out)
	}
	if strings.Contains(out, "focusEpoch") || strings.Contains(out, "focusAction") {
		t.Fatalf("the raw command props leaked into the document:\n%s", out)
	}
}

// The two actions that are not an instruction to a freshly loaded page. A
// blur in particular must not export as anything: there is no focus to
// release before the user has touched the document.
func TestNonFocusCommandsExportNothing(t *testing.T) {
	for _, action := range []string{"blur", ""} {
		n := &core.Node{
			Type: "Input",
			Props: map[string]any{
				"value":       "",
				"focusEpoch":  4,
				"focusAction": action,
			},
		}
		if out := ExportHTML(n); strings.Contains(out, "autofocus") {
			t.Errorf("action %q exported autofocus:\n%s", action, out)
		}
	}
}

// Attribute order is part of the contract: the mapping is a slice rather than
// a map precisely so a re-run produces a byte-identical document.
func TestCallbackAttrOrderIsStable(t *testing.T) {
	n := &core.Node{
		Type: "Input",
		Props: map[string]any{
			"onChange": "txt_cb_0",
			"onFocus":  "cb_1",
			"onBlur":   "cb_2",
		},
	}
	first := ExportHTML(n)
	for i := 0; i < 5; i++ {
		if got := ExportHTML(n); got != first {
			t.Fatalf("export is not deterministic:\n%s\nvs\n%s", first, got)
		}
	}
}

func TestStyleAttrSerialized(t *testing.T) {
	n := &core.Node{
		Type:  "Text",
		Props: map[string]any{"content": "styled"},
		Style: &core.Style{TextColor: "#333333", FontSize: 15},
	}
	out := ExportHTML(n)
	if !strings.Contains(out, "color:#333333") || !strings.Contains(out, "font-size:15px") {
		t.Fatalf("style attribute not serialized:\n%s", out)
	}
}

// FontWeight went unemitted on both DOM targets for the whole life of this
// exporter — core.Bold rendered as regular text on the web while both natives
// honored it — and no snapshot happened to carry the field, which is how the
// gap survived. This test pins the emission (the Weight constants are literal
// CSS font-weight numbers) and the zero-value silence in one place.
func TestFontWeightSerialized(t *testing.T) {
	bold := &core.Node{
		Type:  "Text",
		Props: map[string]any{"content": "styled"},
		Style: &core.Style{FontWeight: core.Bold},
	}
	if out := ExportHTML(bold); !strings.Contains(out, "font-weight:700") {
		t.Fatalf("FontWeight not serialized:\n%s", out)
	}
	unset := &core.Node{
		Type:  "Text",
		Props: map[string]any{"content": "styled"},
		Style: &core.Style{FontSize: 15},
	}
	if out := ExportHTML(unset); strings.Contains(out, "font-weight") {
		t.Fatalf("zero FontWeight must emit nothing:\n%s", out)
	}
}

// Border needs both halves, matching the native renderers: Compose draws its
// Modifier.border only when width > 0 and color != null, so a half-specified
// border must draw nothing here too rather than falling back to CSS's default
// medium/currentColor.
func TestBorderNeedsBothWidthAndColor(t *testing.T) {
	cases := []struct {
		name  string
		style core.Style
		want  string // "" means no border declaration at all
	}{
		{"both", core.Style{BorderWidth: 1, BorderColor: "#FF3B30"}, "border:1px solid #FF3B30"},
		{"fractional", core.Style{BorderWidth: 0.5, BorderColor: "#000"}, "border:0.5px solid #000"},
		{"width only", core.Style{BorderWidth: 2}, ""},
		{"color only", core.Style{BorderColor: "#FF3B30"}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := c.style
			out := ExportHTML(&core.Node{Type: "Box", Style: &s})
			if c.want == "" {
				if strings.Contains(out, "border:") {
					t.Fatalf("half-specified border was emitted: %s", out)
				}
				return
			}
			if !strings.Contains(out, c.want) {
				t.Fatalf("want %q in output, got: %s", c.want, out)
			}
		})
	}
}

// --- Grouping nodes ---------------------------------------------------------
//
// Fragment (what core.For wraps its generated children in) and Theme (what
// core.WithTheme wraps a subtree in) carry no Style and have no visual box.
// Both native renderers already inline them into the parent's layout scope,
// so the exporter has to as well or the HTML disagrees with what ships.

func TestFragmentEmitsNoWrapperElement(t *testing.T) {
	n := &core.Node{Type: "Fragment", Children: []*core.Node{
		textNode("first"), textNode("second"),
	}}

	out := ExportHTML(n)
	if strings.Contains(out, "<div>") {
		t.Fatalf("Fragment emitted a wrapper element:\n%s", out)
	}
	if !strings.Contains(out, "first") || !strings.Contains(out, "second") {
		t.Fatalf("Fragment dropped a child:\n%s", out)
	}
}

func TestThemeEmitsNoWrapperElement(t *testing.T) {
	n := &core.Node{Type: "Theme", Props: map[string]any{}, Children: []*core.Node{
		textNode("themed"),
	}}

	out := ExportHTML(n)
	if strings.Contains(out, "<div>") {
		t.Fatalf("Theme emitted a wrapper element:\n%s", out)
	}
	if !strings.Contains(out, "themed") {
		t.Fatalf("Theme dropped its child:\n%s", out)
	}
}

// The bug this fixes, stated as the behavior a user can see. A wrapper around
// the generated children becomes the container's single flex item, so the
// container's gap has nothing to space and the children it was meant to
// separate sit flush against each other. Pinning it on child *count* rather
// than on the absence of a div is what makes it a layout test: it is the
// number of things the flex container can see that was wrong.
func TestFragmentChildrenBecomeSiblingsOfTheFlexContainer(t *testing.T) {
	row := &core.Node{
		Type:  "Row",
		Style: &core.Style{Gap: 8, Display: core.DisplayFlex},
		Children: []*core.Node{
			{Type: "Fragment", Children: []*core.Node{
				{Type: "Button", Props: map[string]any{"label": "All"}},
				{Type: "Button", Props: map[string]any{"label": "Active"}},
				{Type: "Button", Props: map[string]any{"label": "Done"}},
			}},
		},
	}

	out := ExportHTML(row)
	if n := strings.Count(out, "<button"); n != 3 {
		t.Fatalf("want 3 buttons, got %d:\n%s", n, out)
	}
	// The three buttons must be direct children of the gapped row: nothing
	// may sit between the row's opening tag and the first button.
	i := strings.Index(out, "gap:8px")
	if i < 0 {
		t.Fatalf("row lost its gap:\n%s", out)
	}
	between := out[strings.Index(out[i:], ">")+i : strings.Index(out, "<button")]
	if strings.Contains(between, "<") {
		t.Fatalf("an element sits between the gapped row and its first button (%q):\n%s", between, out)
	}
}

// Nested grouping nodes flatten all the way down — a For inside a For, or a
// For inside a WithTheme, must not reintroduce a box at any level.
func TestNestedGroupingNodesFlattenCompletely(t *testing.T) {
	n := &core.Node{Type: "Theme", Children: []*core.Node{
		{Type: "Fragment", Children: []*core.Node{
			{Type: "Fragment", Children: []*core.Node{textNode("deep")}},
		}},
	}}

	out := ExportHTML(n)
	if strings.Contains(out, "<div>") {
		t.Fatalf("nested grouping nodes still emitted a wrapper:\n%s", out)
	}
	if !strings.Contains(out, "deep") {
		t.Fatalf("nested grouping nodes dropped the child:\n%s", out)
	}
}

// --- ContentMode and the disabled state -------------------------------------
//
// Both are renderer-level concepts that the export has to reproduce for the
// HTML target to agree with what ships on device: an Image scales the same
// way, and a disabled control is inert and announced as such.

func TestImageContentModeBecomesObjectFit(t *testing.T) {
	for _, tc := range []struct {
		mode core.ContentMode
		want string
	}{
		{core.ContentModeFit, "object-fit:contain"},
		{core.ContentModeFill, "object-fit:cover"},
		{core.ContentModeStretch, "object-fit:fill"},
		{core.ContentModeCenter, "object-fit:none"},
	} {
		t.Run(string(tc.mode), func(t *testing.T) {
			n := &core.Node{Type: "Image", Props: map[string]any{
				"src": "a.png", "contentMode": string(tc.mode),
			}}
			if out := ExportHTML(n); !strings.Contains(out, tc.want) {
				t.Fatalf("mode %q did not export %q:\n%s", tc.mode, tc.want, out)
			}
		})
	}
}

// A mode-less Image is ContentModeFit, core.Image's documented default and
// what both natives draw for it (N-181). Leaving the declaration out let the
// browser's own default, `fill`, stretch the bitmap in a sized box.
func TestImageWithoutContentModeIsFit(t *testing.T) {
	n := &core.Node{Type: "Image", Props: map[string]any{"src": "a.png"}}
	if out := ExportHTML(n); !strings.Contains(out, "object-fit:contain") {
		t.Fatalf("a mode-less image did not export object-fit:contain:\n%s", out)
	}
}

// An unrecognized mode must not leak an invalid declaration into the style
// attribute — a malformed declaration can invalidate the ones around it. It
// is drawn as Fit instead, as the natives' else arms draw it.
func TestUnknownContentModeIsFit(t *testing.T) {
	n := &core.Node{Type: "Image", Props: map[string]any{
		"src": "a.png", "contentMode": "sideways",
	}}
	out := ExportHTML(n)
	if strings.Contains(out, "sideways") {
		t.Fatalf("unknown mode reached the output:\n%s", out)
	}
	if !strings.Contains(out, "object-fit:contain") {
		t.Fatalf("unknown mode was not drawn as Fit:\n%s", out)
	}
}

// The object-fit declaration has to join the node's existing style attribute.
// An element carries exactly one; a second would be dropped by the parser,
// silently taking the box styling with it.
func TestContentModeJoinsTheExistingStyleAttribute(t *testing.T) {
	n := &core.Node{
		Type:  "Image",
		Props: map[string]any{"src": "a.png", "contentMode": string(core.ContentModeFill)},
		Style: &core.Style{Width: "80px", Height: "80px"},
	}
	out := ExportHTML(n)
	// Counted on the <img> tag alone: the <body> carries a style attribute of
	// its own (bodyStyle), which is not the element under test.
	start := strings.Index(out, "<img")
	if start < 0 {
		t.Fatalf("no <img> in:\n%s", out)
	}
	img := out[start : start+strings.Index(out[start:], ">")+1]
	if strings.Count(img, `style=`) != 1 {
		t.Fatalf("expected exactly one style attribute:\n%s", out)
	}
	for _, want := range []string{"width:80px", "height:80px", "object-fit:cover"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q:\n%s", want, out)
		}
	}
}

func TestDisabledFormControlsGetTheAttribute(t *testing.T) {
	for _, nodeType := range []string{"Button", "Input", "InputPassword", "NumericInput", "TextArea", "Checkbox", "Slider"} {
		t.Run(nodeType, func(t *testing.T) {
			n := &core.Node{
				Type:  nodeType,
				Props: map[string]any{"label": "Send", "value": ""},
				Style: &core.Style{Disabled: true},
			}
			out := ExportHTML(n)
			if !strings.Contains(out, `disabled="disabled"`) {
				t.Fatalf("%s did not export the disabled attribute:\n%s", nodeType, out)
			}
		})
	}
}

func TestEnabledControlHasNoDisabledAttribute(t *testing.T) {
	n := &core.Node{Type: "Button", Props: map[string]any{"label": "Send"}, Style: &core.Style{}}
	if out := ExportHTML(n); strings.Contains(out, "disabled") {
		t.Fatalf("an enabled button exported a disabled state:\n%s", out)
	}
}

// A container is a div, where `disabled` is not a valid attribute and would be
// ignored. The pair below is what actually reproduces the native behavior: the
// ARIA state for the screen reader, and pointer-events for the taps that
// Compose and SwiftUI stop dispatching.
func TestDisabledContainerGetsAriaAndPointerEvents(t *testing.T) {
	n := &core.Node{
		Type:  "Row",
		Props: map[string]any{"onClick": "cb-1"},
		Style: &core.Style{Disabled: true},
	}
	out := ExportHTML(n)
	if !strings.Contains(out, `aria-disabled="true"`) {
		t.Fatalf("no aria-disabled on a disabled container:\n%s", out)
	}
	if !strings.Contains(out, "pointer-events:none") {
		t.Fatalf("a disabled container still accepts pointer events:\n%s", out)
	}
	if strings.Contains(out, `disabled="disabled"`) {
		t.Fatalf("a div got the form-control disabled attribute:\n%s", out)
	}
	// The callback ID stays: Go keeps the handler registered, and the
	// platform — here the browser — is what refuses to dispatch.
	if !strings.Contains(out, "cb-1") {
		t.Fatalf("the disabled node dropped its callback ID:\n%s", out)
	}
}

// The stretch value needs no special casing — AlignItems is emitted verbatim
// and "stretch" is valid CSS — but the flex block it rides in is conditional,
// so a node that sets *only* AlignItems must still become a flex container.
func TestAlignItemsStretchMakesTheContainerFlex(t *testing.T) {
	n := &core.Node{Type: "Row", Style: &core.Style{AlignItems: core.AlignItemsStretch}}
	out := ExportHTML(n)
	for _, want := range []string{"display:flex", "flex-direction:row", "align-items:stretch"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q:\n%s", want, out)
		}
	}
}

// --- Display against the flex container --------------------------------------
//
// Style.Display used to be emitted after the flex declarations so that an
// "explicit" Display would win the browser's last-declaration-wins parse. But
// the style merge erases who set what, and DefaultTheme's Card carries
// Display: block — so a themed Card's own theme killed the align-items its
// author asked for, on this exporter alone (the natives read Display only to
// honor "none"; the WASM runtime emits no Display at all). These pin the
// resolution: a flex container stays one, "none" alone still wins.

// The bug as a user saw it. The theme premise is asserted rather than assumed,
// because the test's story — "the Card's OWN theme style fights its
// alignment" — is only true while the theme actually sets block.
func TestThemedCardDisplayBlockDoesNotKillItsAlignItems(t *testing.T) {
	if core.DefaultTheme.Components.Card.Display != core.DisplayBlock {
		t.Fatalf("premise gone: DefaultTheme's Card no longer sets Display: block; " +
			"rewrite or retire this test")
	}
	// The merged style a core.Card(core.AlignItemsProp(...)) produces:
	// containerNode starts from the theme's Card style, the prop lands on top.
	merged := core.DefaultTheme.Components.Card
	merged.AlignItems = core.AlignItemsCenter
	n := &core.Node{Type: "Card", Style: &merged}

	out := ExportHTML(n)
	for _, want := range []string{"display:flex", "align-items:center"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "display:block") {
		t.Fatalf("the theme's Display: block was emitted after the flex container and kills it:\n%s", out)
	}
}

// The same conflict through the Align fallback — the themed Card was the case
// that surfaced it, and the fallback path computes align-items later than the
// explicit prop does, so it gets its own pin.
func TestAlignFallbackSurvivesDisplayBlock(t *testing.T) {
	n := &core.Node{Type: "Card", Style: &core.Style{
		Display: core.DisplayBlock,
		Align:   core.AlignCenter,
	}}
	out := ExportHTML(n)
	for _, want := range []string{"display:flex", "align-items:center"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "display:block") {
		t.Fatalf("Display: block beat the Align fallback's flex container:\n%s", out)
	}
}

// "none" is the one mode that still beats the container: it is the only
// Display value either native reads (both bail out before layout), so hiding
// must win over flex here too. Order matters — the browser honors whichever
// valid declaration comes last — so the test pins the order, not just the
// presence.
func TestDisplayNoneStillHidesAFlexContainer(t *testing.T) {
	n := &core.Node{Type: "Column", Style: &core.Style{
		Display: core.DisplayNone,
		Gap:     8,
	}}
	out := ExportHTML(n)
	flex := strings.Index(out, "display:flex")
	none := strings.Index(out, "display:none")
	if flex < 0 || none < 0 {
		t.Fatalf("want both display:flex and display:none, got:\n%s", out)
	}
	if none < flex {
		t.Fatalf("display:none precedes display:flex, so the node is not hidden:\n%s", out)
	}
}

// Display: inline on a flex container folds into inline-flex — the one CSS
// spelling that keeps both the inline level and the flex layout — rather than
// either declaration overwriting the other.
func TestDisplayInlineBecomesInlineFlexOnAFlexContainer(t *testing.T) {
	n := &core.Node{Type: "Row", Style: &core.Style{
		Display: core.DisplayInline,
		Gap:     8,
	}}
	out := ExportHTML(n)
	if !strings.Contains(out, "display:inline-flex") {
		t.Fatalf("missing display:inline-flex:\n%s", out)
	}
	// Exactly one display declaration: the fold replaces both candidates, and
	// a stray second one would reopen the last-declaration-wins fight.
	if n := strings.Count(out, "display:"); n != 1 {
		t.Fatalf("want exactly 1 display declaration, got %d:\n%s", n, out)
	}
}

// A node the flex block never triggers on keeps the verbatim emission the
// exporter has always produced — the resolution above is strictly about the
// conflict, not a new opinion on Display.
//
// A Text and not a Column, as this used to be: every stack container is a
// flex container now whether or not its Style asks (stackAxes), so a Column
// can no longer be a non-flex node. Which makes the type the case needs one
// outside that table — and Text is the honest choice anyway, since a node
// carrying nothing but Display is not a container in spirit either.
func TestDisplayStaysVerbatimOnNonFlexNodes(t *testing.T) {
	n := &core.Node{Type: "Text", Props: map[string]any{"content": "hi"},
		Style: &core.Style{Display: core.DisplayBlock}}
	out := ExportHTML(n)
	if !strings.Contains(out, "display:block") {
		t.Fatalf("missing display:block:\n%s", out)
	}
	if strings.Contains(out, "display:flex") {
		t.Fatalf("a Display alone must not create a flex container:\n%s", out)
	}
}

// core.UseFocusOrder's keyboard action survives the export where the focus
// *command* does not, and for a reason worth stating: the hint is a standing
// property of the field ("this key means next"), not a moment in time, and a
// static document can carry standing properties perfectly well.
func TestImeActionExportsAsEnterKeyHint(t *testing.T) {
	n := &core.Node{
		Type: "Input",
		Props: map[string]any{
			"value":     "",
			"imeAction": "next",
			"onSubmit":  "cb_7",
		},
	}
	out := ExportHTML(n)
	if !strings.Contains(out, `enterkeyhint="next"`) {
		t.Fatalf("missing enterkeyhint attribute:\n%s", out)
	}
	// The behavior travels as the callback ID, because a soft keyboard's hint
	// only relabels the key — a hardware keyboard ignores it entirely.
	if !strings.Contains(out, `data-onsubmit="cb_7"`) {
		t.Fatalf("missing data-onsubmit attribute:\n%s", out)
	}
	if strings.Contains(out, "imeAction") {
		t.Fatalf("the raw imeAction prop leaked into the document:\n%s", out)
	}
}

// A field that acts on return but does not advance says so as "done",
// mirroring Android's ImeAction.Done and SwiftUI's .done. This is the shape
// InputWithSubmit has always had, and the last field of a focus order.
func TestSubmitWithoutTraversalExportsDone(t *testing.T) {
	n := &core.Node{
		Type: "Input",
		Props: map[string]any{
			"value":     "",
			"imeAction": "",
			"onSubmit":  "cb_2",
		},
	}
	if out := ExportHTML(n); !strings.Contains(out, `enterkeyhint="done"`) {
		t.Fatalf("a submitting field did not export enterkeyhint=done:\n%s", out)
	}
}

// A field with neither exports no hint at all. enterkeyhint has no empty
// value: the attribute's absence is how HTML spells "the browser's default
// return key", and writing enterkeyhint="" would be an invalid document.
func TestNoActionExportsNoEnterKeyHint(t *testing.T) {
	n := &core.Node{
		Type:  "Input",
		Props: map[string]any{"value": "", "imeAction": ""},
	}
	if out := ExportHTML(n); strings.Contains(out, "enterkeyhint") {
		t.Fatalf("a field with no submit action exported a hint:\n%s", out)
	}
}

// InputTypes hands out a copy, which matters because the table it copies is a
// package-level map: an importer that mutated the returned map would
// otherwise be rewriting what every export renders. The conformance test in
// wasm/verify is the caller this contract exists for — it deletes entries as
// it matches them.
func TestInputTypesReturnsACopy(t *testing.T) {
	table := InputTypes()
	if table["Checkbox"] != "checkbox" {
		t.Fatalf("Checkbox = %q, want checkbox", table["Checkbox"])
	}
	delete(table, "Checkbox")
	table["Input"] = "mutated"

	if got := InputTypeFor("Checkbox"); got != "checkbox" {
		t.Errorf("after deleting from the copy, InputTypeFor(Checkbox) = %q", got)
	}
	if got := InputTypeFor("Input"); got != "text" {
		t.Errorf("after writing to the copy, InputTypeFor(Input) = %q", got)
	}
}

// --- Phase 3 parity: Style fields the natives read and the web pair did not ---
//
// Every test below covers a field that was declared in Go, honored by Compose
// and SwiftUI, and silently dropped by this exporter. They are grouped rather
// than scattered because they share one failure mode: the field applies
// cleanly, the export succeeds, and the only symptom is that the web target
// disagrees with the device.

// The shorthand rule, stated once here from the contract rather than read off
// EdgeCSS: an explicit side wins, an unset (zero) side takes its axis's
// shorthand. Both natives resolve it this way (parseEdges in GrMobStyle.swift
// and GrMobStyle.kt); until EdgeCSS existed this exporter read the four
// per-side fields only, so core.PaddingHorizontal(16) rendered as 16px of
// padding on device and as nothing in the browser.
func TestEdgeShorthandFillsUnsetSides(t *testing.T) {
	cases := []struct {
		name string
		in   core.EdgeInsets
		want string
	}{
		{"per-side only", core.EdgeInsets{Top: 1, Right: 2, Bottom: 3, Left: 4}, "1px 2px 3px 4px"},
		{"horizontal only", core.EdgeInsets{Horizontal: 8}, "0px 8px 0px 8px"},
		{"vertical only", core.EdgeInsets{Vertical: 6}, "6px 0px 6px 0px"},
		{"both shorthands", core.EdgeInsets{Horizontal: 8, Vertical: 6}, "6px 8px 6px 8px"},
		// The explicit side wins over the shorthand for its own axis and
		// leaves the opposite side on the shorthand.
		{"explicit beats shorthand", core.EdgeInsets{Horizontal: 8, Left: 20}, "0px 8px 0px 20px"},
		{"empty", core.EdgeInsets{}, "0px 0px 0px 0px"},
	}
	for _, c := range cases {
		if got := EdgeCSS(c.in); got != c.want {
			t.Errorf("%s: EdgeCSS(%+v) = %q, want %q", c.name, c.in, got, c.want)
		}
	}
}

func TestPaddingAndMarginShorthandReachTheStyleAttribute(t *testing.T) {
	n := &core.Node{
		Type: "Box",
		Style: &core.Style{
			Padding: core.EdgeInsets{Horizontal: 16},
			Margin:  core.EdgeInsets{Vertical: 8},
		},
	}
	out := ExportHTML(n)
	if !strings.Contains(out, "padding-block:0px 0px; padding-inline:16px 16px") {
		t.Fatalf("PaddingHorizontal not resolved:\n%s", out)
	}
	if !strings.Contains(out, "margin-block:8px 8px; margin-inline:0px 0px") {
		t.Fatalf("MarginVertical not resolved:\n%s", out)
	}
}

// core.EdgeInsets' Left is the leading side, as on both natives, so the
// export writes the inline pair and never a physical side: in an RTL page a
// PaddingLeft indent lands on the right, as it does in the phone app.
func TestInsetsAreWrittenLeadingAndTrailing(t *testing.T) {
	n := &core.Node{Type: "Box", Style: &core.Style{
		Padding: core.EdgeInsets{Left: 24, Top: 2},
		Margin:  core.EdgeInsets{Right: 5},
	}}
	out := ExportHTML(n)
	for _, want := range []string{"padding-inline:24px 0px", "padding-block:2px 0px", "margin-inline:0px 5px"} {
		if !strings.Contains(out, want) {
			t.Errorf("export lacks %q:\n%s", want, out)
		}
	}
	for _, physical := range []string{"padding:", "padding-left", "padding-right", "margin:", "margin-left", "margin-right"} {
		if strings.Contains(out, physical) {
			t.Errorf("export wrote the physical %q:\n%s", physical, out)
		}
	}
}

// The elevation-to-box-shadow arithmetic is SwiftUI's mapping restated (blur =
// elevation/2, y offset = elevation/3), so one core.Shadow(6) draws a
// comparable shadow on the three targets that draw one at all.
func TestShadowBecomesBoxShadow(t *testing.T) {
	n := &core.Node{Type: "Card", Style: &core.Style{Shadow: 6}}
	if out := ExportHTML(n); !strings.Contains(out, "box-shadow:0 2px 3px rgba(0,0,0,0.33)") {
		t.Fatalf("Shadow not serialized:\n%s", out)
	}
	// An elevation that does not divide evenly is rounded to the precision a
	// device pixel is meaningful at, not printed at full float width
	// (4/3 = 1.3333333333333333). The WASM runtime rounds identically.
	odd := &core.Node{Type: "Card", Style: &core.Style{Shadow: 4}}
	if out := ExportHTML(odd); !strings.Contains(out, "box-shadow:0 1.33px 2px rgba(0,0,0,0.33)") {
		t.Fatalf("Shadow not rounded:\n%s", out)
	}
	if out := ExportHTML(&core.Node{Type: "Card", Style: &core.Style{}}); strings.Contains(out, "box-shadow") {
		t.Fatalf("zero Shadow must emit nothing:\n%s", out)
	}
}

// px, not CSS's unitless multiplier: the field is an absolute line box height
// on both natives (Compose lineHeight = n.sp, SwiftUI a lineSpacing derived
// from n), and a bare number here would mean "n times the font size" instead.
func TestLineHeightIsAbsolute(t *testing.T) {
	n := &core.Node{Type: "Text", Style: &core.Style{LineHeight: 24}}
	if out := ExportHTML(n); !strings.Contains(out, "line-height:24px") {
		t.Fatalf("LineHeight not serialized as px:\n%s", out)
	}
}

// "hidden" and "visible" are not CSS display keywords. Emitting them there —
// which is what this did — produced a declaration the browser discarded, so
// the mode was stated in Go, written into the document, and had no effect
// anywhere. visibility keeps the node's space and drops its pixels, which is
// what the natives do with the same mode (SwiftUI .opacity(0), Compose alpha 0).
func TestDisplayHiddenBecomesVisibility(t *testing.T) {
	hidden := &core.Node{Type: "Box", Style: &core.Style{Display: core.DisplayHidden}}
	out := ExportHTML(hidden)
	if !strings.Contains(out, "visibility:hidden") {
		t.Fatalf("DisplayHidden must become visibility:hidden:\n%s", out)
	}
	if strings.Contains(out, "display:hidden") {
		t.Fatalf("display:hidden is not valid CSS and must not be emitted:\n%s", out)
	}

	visible := &core.Node{Type: "Box", Style: &core.Style{Display: core.DisplayVisible}}
	out = ExportHTML(visible)
	if !strings.Contains(out, "visibility:visible") {
		t.Fatalf("DisplayVisible must become visibility:visible:\n%s", out)
	}
	if strings.Contains(out, "display:visible") {
		t.Fatalf("display:visible is not valid CSS and must not be emitted:\n%s", out)
	}
}

// The three semantics fields both natives have always read. aria-hidden wins
// alone, matching Compose's clearAndSetSemantics and SwiftUI's
// accessibilityHidden: a name on a pruned subtree is contradictory, not
// additive.
func TestAccessibilityFieldsBecomeAria(t *testing.T) {
	labelled := &core.Node{
		Type:  "Box",
		Style: &core.Style{AccessibilityLabel: "Close", AccessibilityHint: "Dismisses the sheet"},
	}
	out := ExportHTML(labelled)
	if !strings.Contains(out, `aria-label="Close"`) {
		t.Fatalf("AccessibilityLabel not exported:\n%s", out)
	}
	if !strings.Contains(out, `aria-description="Dismisses the sheet"`) {
		t.Fatalf("AccessibilityHint not exported:\n%s", out)
	}

	hidden := &core.Node{
		Type:  "Box",
		Style: &core.Style{AccessibilityHidden: true, AccessibilityLabel: "Close"},
	}
	out = ExportHTML(hidden)
	if !strings.Contains(out, `aria-hidden="true"`) {
		t.Fatalf("AccessibilityHidden not exported:\n%s", out)
	}
	if strings.Contains(out, "aria-label") {
		t.Fatalf("aria-hidden prunes the subtree; a name alongside it is contradictory:\n%s", out)
	}
}

// The fourth semantics field. core.Role's values are ARIA's own spellings, so
// the export is the value verbatim — that is the whole reason the vocabulary
// is spelled the way it is (see core/role.go).
//
// Every declared Role is exercised rather than a sample of them: this is the
// target where a role costs nothing to support, so "supported except for the
// two nobody tried" is a failure mode worth closing by construction.
func TestEveryRoleBecomesTheRoleAttribute(t *testing.T) {
	for _, role := range core.Roles() {
		n := &core.Node{Type: "Box", Style: &core.Style{AccessibilityRole: role}}
		want := `role="` + string(role) + `"`
		if out := ExportHTML(n); !strings.Contains(out, want) {
			t.Errorf("%s not exported as %s:\n%s", role, want, out)
		}
	}

	// The zero value writes nothing at all — an unset role is the state every
	// node in every existing golden is in. Nameless, because a name is the one
	// thing that makes the exporter supply a role of its own; see
	// TestANamedContainerIsGivenTheGroupRole.
	bare := &core.Node{Type: "Box", Style: &core.Style{BorderRadius: 4}}
	if out := ExportHTML(bare); strings.Contains(out, "role=") {
		t.Errorf("RoleNone wrote a role attribute:\n%s", out)
	}
}

// ariaRole's fallback: a container that names itself and says nothing about
// what it is gets `group`, because ARIA prohibits a name on the `generic` role
// a <div> and a <span> carry, and browsers enforce the prohibition by dropping
// the name. Both natives announce such a name already, so this was a silence
// on the two web targets alone. See core.RoleGroup.
func TestANamedContainerIsGivenTheGroupRole(t *testing.T) {
	named := &core.Node{Type: "Box", Style: &core.Style{AccessibilityLabel: "Unread messages"}}
	out := ExportHTML(named)
	if !strings.Contains(out, `role="group"`) {
		t.Errorf("a named Box exported no role, so its aria-label is dropped by every "+
			"browser:\n%s", out)
	}
	if strings.Count(out, "role=") != 1 {
		t.Errorf("expected exactly one role attribute:\n%s", out)
	}

	// A <span> is `generic` too, so core.Text is rescued on the same terms.
	text := &core.Node{Type: "Text", Props: map[string]any{"text": "*"},
		Style: &core.Style{AccessibilityLabel: "required"}}
	if out := ExportHTML(text); !strings.Contains(out, `role="group"`) {
		t.Errorf("a named Text exported no role:\n%s", out)
	}
}

// The three guards. Each one is a case where supplying a role would take
// something away rather than add it.
func TestTheGroupFallbackIsWithheldWhereItWouldCost(t *testing.T) {
	// A tag whose implicit role is not `generic` can already carry a name, and
	// writing a role onto it would replace the browser's.
	for _, nodeType := range []string{"Button", "Image", "Input"} {
		n := &core.Node{Type: nodeType, Style: &core.Style{AccessibilityLabel: "Close"}}
		if out := ExportHTML(n); strings.Contains(out, `role="group"`) {
			t.Errorf("%s was given a group role, replacing the one its tag implies:\n%s",
				nodeType, out)
		}
	}

	// A Modal is a dialog by virtue of being a Modal, and a dialog is
	// nameable. The fallback must not turn one into a group.
	modal := &core.Node{Type: "Modal", Style: &core.Style{AccessibilityLabel: "Confirm"}}
	out := ExportHTML(modal)
	if !strings.Contains(out, `role="dialog"`) || strings.Contains(out, `role="group"`) {
		t.Errorf("a named Modal should stay a dialog:\n%s", out)
	}

	// An author who said what the node is keeps their word.
	authored := &core.Node{Type: "Box", Style: &core.Style{
		AccessibilityRole: core.RoleImg, AccessibilityLabel: "Compass, north"}}
	if out := ExportHTML(authored); strings.Contains(out, `role="group"`) {
		t.Errorf("an authored role was overwritten by the fallback:\n%s", out)
	}

	// aria-hidden still wins alone: there is no element in the accessibility
	// tree for either the name or the role to describe.
	hidden := &core.Node{Type: "Box", Style: &core.Style{
		AccessibilityHidden: true, AccessibilityLabel: "Close"}}
	if out := ExportHTML(hidden); strings.Contains(out, "role=") {
		t.Errorf("a hidden node was given a role:\n%s", out)
	}
}

// core.Style.AccessibilityID and core.Style.AccessibilityControls, the
// vocabulary's only two references. Both are written verbatim, in both
// directions, and nothing checks that the target exists — see
// accessibilityAttrs.
func TestTheIDRefPairExportsVerbatim(t *testing.T) {
	tab := &core.Node{Type: "Box", Style: &core.Style{
		AccessibilityRole:     core.RoleTab,
		AccessibilityID:       "home-tab",
		AccessibilityControls: "app-panel",
	}}
	out := ExportHTML(tab)
	for _, want := range []string{`id="home-tab"`, `aria-controls="app-panel"`, `role="tab"`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s:\n%s", want, out)
		}
	}

	// A reference to nothing is inert rather than an error: one export is one
	// tree, and the document it lands in is not this package's to index.
	dangling := &core.Node{Type: "Box", Style: &core.Style{AccessibilityControls: "elsewhere"}}
	if out := ExportHTML(dangling); !strings.Contains(out, `aria-controls="elsewhere"`) {
		t.Errorf("a dangling aria-controls should still be written:\n%s", out)
	}
}

// aria-hidden prunes the subtree, so a role on the same node is contradictory
// for the same reason a name is — the element the role describes is not in the
// tree to describe.
func TestHiddenBeatsRole(t *testing.T) {
	n := &core.Node{
		Type:  "Box",
		Style: &core.Style{AccessibilityHidden: true, AccessibilityRole: core.RoleTable},
	}
	if out := ExportHTML(n); strings.Contains(out, `role="table"`) {
		t.Errorf("aria-hidden should win alone:\n%s", out)
	}
}

// The selected state, and the switch that turns one Go field into whichever
// of ARIA's two attributes the role calls for.
//
// Every role is exercised rather than the three that are expected to write
// something, for the reason TestEveryRoleBecomesTheRoleAttribute walks the
// whole vocabulary: what is being pinned is the *scoping*, and a scoping
// checked only at the values it admits is not checked at all. A role that
// starts writing a state it should not is exactly as wrong as one that stops
// writing a state it should — aria-selected on a listitem is invalid ARIA,
// which a reader drops, so the announcement is silently lost either way. That
// pair is the sharpest case in the vocabulary: `option` admits the attribute
// and `listitem`, the role that looks like its synonym, does not.
func TestSelectedStateBecomesTheAttributeTheRoleCallsFor(t *testing.T) {
	// ARIA's own scoping, restated here rather than read out of the exporter:
	// a test that derived the answer from ariaSelected would agree with any
	// mistake it made.
	want := map[core.Role]string{
		core.RoleOption:       "aria-selected",
		core.RoleTab:          "aria-selected",
		core.RoleRow:          "aria-selected",
		core.RoleColumnHeader: "aria-selected",
		core.RoleGridCell:     "aria-selected",
		core.RoleButton:       "aria-pressed",
	}

	for _, role := range core.Roles() {
		for _, state := range core.SelectedStates() {
			n := &core.Node{Type: "Box", Style: &core.Style{
				AccessibilityRole:     role,
				AccessibilitySelected: state,
			}}
			out := ExportHTML(n)
			attr, wanted := want[role]

			if wanted {
				pair := attr + `="` + string(state) + `"`
				if !strings.Contains(out, pair) {
					t.Errorf("role %q + %q: want %s\n%s", role, state, pair, out)
				}
				continue
			}
			for _, other := range []string{"aria-selected", "aria-pressed"} {
				if strings.Contains(out, other) {
					t.Errorf("role %q + %q wrote %s — ARIA does not define it for this "+
						"role, so a reader drops it\n%s", role, state, other, out)
				}
			}
		}
	}
}

// The one node type that needs no role, because it already is one.
//
// comps.Chip renders as a core.Button and sets no AccessibilityRole — the
// node type carries it, which is the rule core/role.go states for RoleButton
// and RoleDialog. Without this arm the widget that most wants aria-pressed
// would be the single node that could not have it, and nothing would say so:
// the state would merge, cross the bridge, reach both natives, and vanish on
// the web alone.
func TestAButtonNodeCarriesAPressedStateWithoutARole(t *testing.T) {
	n := &core.Node{
		Type:  "Button",
		Props: map[string]any{"label": "Active"},
		Style: &core.Style{AccessibilitySelected: core.SelectedOn},
	}
	if out := ExportHTML(n); !strings.Contains(out, `aria-pressed="true"`) {
		t.Errorf("a core.Button with no role should still take a pressed state:\n%s", out)
	}

	// The node type does not extend to anything else. A Box is a div, and a
	// pressed div is invalid ARIA whatever it does on tap — the case
	// core.RoleButton exists for.
	box := &core.Node{Type: "Box", Style: &core.Style{AccessibilitySelected: core.SelectedOn}}
	if out := ExportHTML(box); strings.Contains(out, "aria-pressed") {
		t.Errorf("a roleless Box is not a button:\n%s", out)
	}
}

// The zero value writes nothing, which is the state every node in every
// existing golden is in.
func TestUnstatedSelectionWritesNoAttribute(t *testing.T) {
	n := &core.Node{Type: "Box", Style: &core.Style{AccessibilityRole: core.RoleTab}}
	out := ExportHTML(n)
	if strings.Contains(out, "aria-selected") || strings.Contains(out, "aria-pressed") {
		t.Errorf("SelectedUnset wrote an attribute:\n%s", out)
	}
	// The role itself is unaffected: a tab that does not say whether it is
	// showing is still a tab.
	if !strings.Contains(out, `role="tab"`) {
		t.Errorf("the role went missing with the state:\n%s", out)
	}
}

// aria-hidden prunes the subtree, so a state on the same node describes an
// element the reader cannot reach — the same exclusion the role and the level
// are already held to.
func TestHiddenBeatsTheSelectedState(t *testing.T) {
	n := &core.Node{Type: "Box", Style: &core.Style{
		AccessibilityHidden:   true,
		AccessibilityRole:     core.RoleTab,
		AccessibilitySelected: core.SelectedOn,
	}}
	if out := ExportHTML(n); strings.Contains(out, "aria-selected") {
		t.Errorf("aria-hidden should win alone:\n%s", out)
	}
}

// aria-expanded is written for the roles ARIA defines it for and no others,
// and the list is not the selection's.
//
// Restated here rather than read out of ariaExpanded, for the reason the
// selection census gives: a test that derived the answer from the exporter
// would agree with any mistake it made. The value of restating is higher here
// than usual, because the two guards look interchangeable and are wrong at
// four roles in the two directions the loop below covers — option takes a
// selection and not a disclosure, link and listbox the reverse.
func TestExpandedStateIsScopedToItsOwnRoles(t *testing.T) {
	want := map[core.Role]bool{
		core.RoleButton:       true,
		core.RoleLink:         true,
		core.RoleListBox:      true,
		core.RoleRow:          true,
		core.RoleColumnHeader: true,
		core.RoleGridCell:     true,
		core.RoleTab:          true,
		core.RoleComboBox:     true,
	}

	for _, role := range core.Roles() {
		for _, state := range core.ExpandedStates() {
			n := &core.Node{Type: "Box", Style: &core.Style{
				AccessibilityRole:     role,
				AccessibilityExpanded: state,
			}}
			out := ExportHTML(n)
			pair := `aria-expanded="` + string(state) + `"`

			if want[role] {
				if !strings.Contains(out, pair) {
					t.Errorf("role %q + %q: want %s\n%s", role, state, pair, out)
				}
				continue
			}
			if strings.Contains(out, "aria-expanded") {
				t.Errorf("role %q + %q wrote aria-expanded — ARIA does not define it for "+
					"this role, so a reader drops it\n%s", role, state, out)
			}
		}
	}

	// The half that a shared guard would get wrong, asserted as a pair so the
	// divergence is stated rather than implied by two absences elsewhere.
	if want[core.RoleOption] {
		t.Error("option takes aria-selected and not aria-expanded: an option is a leaf " +
			"choice, and the thing that expands is the listbox around it")
	}
	if !want[core.RoleLink] || !want[core.RoleListBox] {
		t.Error("link and listbox take aria-expanded and neither selection attribute")
	}
}

// The disclosure pattern is a button, so the node type has to carry it.
//
// core.Button sets no AccessibilityRole and is the element ARIA's own
// disclosure and accordion patterns are built out of — so without this arm the
// attribute would be defined for exactly the node that could not have it.
// Same rule that gives a Chip its aria-pressed and a Modal its dialog role.
func TestAButtonNodeCarriesAnExpandedStateWithoutARole(t *testing.T) {
	n := &core.Node{
		Type:  "Button",
		Props: map[string]any{"label": "What is a hook"},
		Style: &core.Style{AccessibilityExpanded: core.ExpandedClosed},
	}
	if out := ExportHTML(n); !strings.Contains(out, `aria-expanded="false"`) {
		t.Errorf("a core.Button with no role should still take a disclosure state:\n%s", out)
	}

	// And it does not extend past the one type. A named Box is given
	// core.RoleGroup so its name is legal, and `group` is *not* one of the
	// roles above — which is the asymmetry with the name worth pinning: the
	// exporter can supply a role that makes a name announceable and there is
	// no role it could supply that makes a disclosure one.
	box := &core.Node{Type: "Box", Style: &core.Style{
		AccessibilityLabel:    "What is a hook",
		AccessibilityExpanded: core.ExpandedClosed,
	}}
	out := ExportHTML(box)
	if !strings.Contains(out, `role="group"`) {
		t.Errorf("the supplied group went missing:\n%s", out)
	}
	if strings.Contains(out, "aria-expanded") {
		t.Errorf("a group is not a disclosure; the state must be dropped:\n%s", out)
	}
}

// The zero value writes nothing, which is the state every node in every
// existing golden is in — and the role survives it, because a button that does
// not say whether it is open is still a button.
func TestUnstatedDisclosureWritesNoAttribute(t *testing.T) {
	n := &core.Node{Type: "Box", Style: &core.Style{AccessibilityRole: core.RoleButton}}
	out := ExportHTML(n)
	if strings.Contains(out, "aria-expanded") {
		t.Errorf("ExpandedUnset wrote an attribute:\n%s", out)
	}
	if !strings.Contains(out, `role="button"`) {
		t.Errorf("the role went missing with the state:\n%s", out)
	}
}

// aria-hidden prunes the subtree, so a disclosure state on the same node
// describes an element no reader can reach — the exclusion the role, the level
// and the selection are all already held to.
func TestHiddenBeatsTheExpandedState(t *testing.T) {
	n := &core.Node{Type: "Box", Style: &core.Style{
		AccessibilityHidden:   true,
		AccessibilityRole:     core.RoleButton,
		AccessibilityExpanded: core.ExpandedOpen,
	}}
	if out := ExportHTML(n); strings.Contains(out, "aria-expanded") {
		t.Errorf("aria-hidden should win alone:\n%s", out)
	}
}

// The three state attributes coexist on one element without colliding.
//
// A menu button that is both the current tab and showing its submenu is the
// shape core.ExpandedState's doc names as the reason the two states are two
// fields rather than one. Nothing in the framework builds it, which is exactly
// why it is asserted: the two guards are separate switches over the same role,
// and a "simplification" that merged them would still pass every test above.
func TestASelectionAndADisclosureCoexistOnOneNode(t *testing.T) {
	n := &core.Node{Type: "Box", Style: &core.Style{
		AccessibilityRole:     core.RoleTab,
		AccessibilitySelected: core.SelectedOn,
		AccessibilityExpanded: core.ExpandedOpen,
	}}
	out := ExportHTML(n)
	for _, want := range []string{`aria-selected="true"`, `aria-expanded="true"`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s — the two states are independent facts:\n%s", want, out)
		}
	}
}

// A label is user-originated (it reaches the DSL from app state like any other
// string), so it goes out through the same escaping every other attribute value
// does. A raw double quote is the attribute-breakout character.
func TestAccessibilityLabelCannotInjectAttributes(t *testing.T) {
	n := &core.Node{
		Type:  "Box",
		Style: &core.Style{AccessibilityLabel: `" onclick="steal()`},
	}
	if out := ExportHTML(n); strings.Contains(out, `onclick="steal()"`) {
		t.Fatalf("accessibility label broke out of its attribute:\n%s", out)
	}
}

// The fields that had a StyleProp constructor in Go and no reader on any of
// the four targets. They are one CSS property each here; the native gap is
// documented rather than faked.
func TestPreviouslyUnreadStyleFieldsAreEmitted(t *testing.T) {
	n := &core.Node{
		Type: "Box",
		Style: &core.Style{
			MinWidth: "10px", MinHeight: "11px",
			MaxWidth: "12px", MaxHeight: "13px",
			Overflow: "hidden", WhiteSpace: "nowrap",
			Position: core.PositionAbsolute,
			Top:      "1px", Right: "2px", Bottom: "3px", Left: "4px",
			ZIndex:   5,
			FlexWrap: "wrap", RowGap: 6, ColumnGap: 7,
			AlignSelf: core.AlignItemsEnd, FlexBasis: "50%", FlexShrink: 2,
			Animation: "bounce 2s infinite",
		},
	}
	out := ExportHTML(n)
	for _, want := range []string{
		"min-width:10px", "min-height:11px", "max-width:12px", "max-height:13px",
		"overflow:hidden", "white-space:nowrap",
		"position:absolute", "top:1px", "right:2px", "bottom:3px", "left:4px",
		"z-index:5",
		"flex-wrap:wrap", "row-gap:6px", "column-gap:7px",
		"align-self:flex-end", "flex-basis:50%", "flex-shrink:2",
		"animation:bounce 2s infinite",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
}

// FlexWrap does not turn a block-flow box into a flex container on its own —
// it means nothing until the box already is one — so promoting a box for it
// alone would change that box's layout to no purpose.
//
// A Text and not a Box: a Box is a stack container and so is flex before this
// Style is read at all (stackAxes). The runtime's twin of this test uses a
// Text for the same reason.
func TestFlexWrapAloneDoesNotCreateAFlexContainer(t *testing.T) {
	n := &core.Node{Type: "Text", Props: map[string]any{"content": "hi"},
		Style: &core.Style{FlexWrap: "wrap"}}
	if out := ExportHTML(n); strings.Contains(out, "display:flex") {
		t.Fatalf("flex-wrap alone must not promote a box:\n%s", out)
	}
}

// The two axis gaps do promote, because `gap` IS `row-gap` plus `column-gap`:
// a node that sets one of them has asked for the same spacing Gap asks for,
// by another name, and needs the same flex container to get it.
//
// This used to be grouped with FlexWrap above and pinned the other way. What
// changed is not the CSS but the other targets: both natives now read the
// longhands as their stacks' spacing (GrMobStyle's verticalGap/horizontalGap),
// so a Column carrying RowGap alone spaced its children on a phone while this
// exporter emitted an inert `row-gap` into a block-flow div.
func TestAxisGapsCreateAFlexContainer(t *testing.T) {
	for _, tc := range []struct {
		name string
		s    core.Style
		want string
	}{
		{"row-gap", core.Style{RowGap: 4}, "row-gap:4px"},
		{"column-gap", core.Style{ColumnGap: 4}, "column-gap:4px"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			style := tc.s
			out := ExportHTML(&core.Node{Type: "Column", Style: &style})
			if !strings.Contains(out, "display:flex") {
				t.Errorf("%s alone must promote the box, or the declaration is inert:\n%s", tc.name, out)
			}
			if !strings.Contains(out, tc.want) {
				t.Errorf("missing %q:\n%s", tc.want, out)
			}
		})
	}
}

// An axis gap set alongside Gap wins, which the cascade delivers as long as
// the longhands are written after the shorthand. Order is the whole content
// of this check — both declarations are present either way.
func TestAxisGapIsWrittenAfterTheGapShorthand(t *testing.T) {
	n := &core.Node{Type: "Column", Style: &core.Style{Gap: 10, RowGap: 4}}
	out := ExportHTML(n)
	gap, row := strings.Index(out, "gap:10px"), strings.Index(out, "row-gap:4px")
	if gap < 0 || row < 0 {
		t.Fatalf("expected both gap:10px and row-gap:4px:\n%s", out)
	}
	if row < gap {
		t.Errorf("row-gap is declared before gap, so the shorthand overrides it:\n%s", out)
	}
}

// --- Modal ------------------------------------------------------------------

// Every other target honors Visible — Renderer.swift and Renderer.kt bail out
// before laying the node out, the WASM runtime toggles display — and this one
// rendered the content inline regardless, so the export showed a screen with a
// closed dialog's body spliced into the middle of it.
func TestModalHonorsVisible(t *testing.T) {
	closed := &core.Node{
		Type:     "Modal",
		Props:    map[string]any{"visible": false, "backdrop": "#00000088"},
		Children: []*core.Node{textNode("dialog body")},
	}
	out := ExportHTML(closed)
	if !strings.Contains(out, "display:none") {
		t.Fatalf("a closed modal must not be laid out:\n%s", out)
	}
	// The content stays in the document: a Modal hides, it does not unmount
	// (see core.ModalContent), which is what lets its state survive a close.
	if !strings.Contains(out, "dialog body") {
		t.Fatalf("modal content must stay mounted:\n%s", out)
	}

	open := &core.Node{
		Type:     "Modal",
		Props:    map[string]any{"visible": true, "backdrop": "#00000088"},
		Children: []*core.Node{textNode("dialog body")},
	}
	out = ExportHTML(open)
	if !strings.Contains(out, "display:flex") {
		t.Fatalf("an open modal must be laid out:\n%s", out)
	}
	if !strings.Contains(out, "background:#00000088") {
		t.Fatalf("the backdrop is the scrim; it must be emitted:\n%s", out)
	}
	// The chassis: a fixed inset-0 overlay above the app and below the toast
	// layer, the same rules the WASM runtime assigns in createElement. safe
	// center and overflow-y:auto are the pair that lets content taller than
	// the window scroll from its top instead of spilling past both edges.
	for _, want := range []string{"position:fixed", "z-index:1000",
		"justify-content:safe center", "overflow-y:auto"} {
		if !strings.Contains(out, want) {
			t.Errorf("modal chassis missing %q:\n%s", want, out)
		}
	}
}

// --- Heading level ----------------------------------------------------------

// aria-level, and the two guards that decide whether it is written at all.
//
// The role guard is ARIA's own scoping and the range guard drops rather than
// clamps — see core.Style.AccessibilityHeadingLevel for why an out-of-range
// value is not quietly rewritten into the nearest legal one.
func TestHeadingLevelBecomesAriaLevel(t *testing.T) {
	for level := 1; level <= 6; level++ {
		n := &core.Node{Type: "Box", Style: &core.Style{
			AccessibilityRole:         core.RoleHeading,
			AccessibilityHeadingLevel: level,
		}}
		want := `aria-level="` + strconv.Itoa(level) + `"`
		if out := ExportHTML(n); !strings.Contains(out, want) {
			t.Errorf("level %d not exported as %s:\n%s", level, want, out)
		}
	}

	for _, tc := range []struct {
		name  string
		style core.Style
	}{
		{"unset", core.Style{AccessibilityRole: core.RoleHeading}},
		{"below range", core.Style{AccessibilityRole: core.RoleHeading, AccessibilityHeadingLevel: -1}},
		{"above range", core.Style{AccessibilityRole: core.RoleHeading, AccessibilityHeadingLevel: 7}},
		// aria-level is not defined for columnheader, which is why DataTable's
		// column headers take the role and no tier.
		{"columnheader", core.Style{AccessibilityRole: core.RoleColumnHeader, AccessibilityHeadingLevel: 2}},
		{"no role at all", core.Style{AccessibilityHeadingLevel: 2}},
	} {
		s := tc.style
		if out := ExportHTML(&core.Node{Type: "Box", Style: &s}); strings.Contains(out, "aria-level") {
			t.Errorf("%s: wrote an aria-level it should have dropped:\n%s", tc.name, out)
		}
	}
}

// aria-hidden prunes the subtree, so a level on the same node describes the
// depth of a heading no reader can reach — the same reason a name and a role
// are dropped there.
func TestHiddenBeatsHeadingLevel(t *testing.T) {
	n := &core.Node{Type: "Box", Style: &core.Style{
		AccessibilityHidden:       true,
		AccessibilityRole:         core.RoleHeading,
		AccessibilityHeadingLevel: 2,
	}}
	if out := ExportHTML(n); strings.Contains(out, "aria-level") {
		t.Errorf("aria-hidden should win alone:\n%s", out)
	}
}

// --- Modal semantics --------------------------------------------------------

// A Modal is a dialog by virtue of being a Modal. core.ModalNode carries no
// Style, so there is nothing for a core.Role to ride on — which is exactly why
// the two DOM renderers were the only targets where an overlay announced as an
// unnamed group while both natives got it from their platform dialog.
func TestModalIsADialog(t *testing.T) {
	open := &core.Node{
		Type:     "Modal",
		Props:    map[string]any{"visible": true, "backdrop": "#00000088"},
		Children: []*core.Node{textNode("dialog body")},
	}
	out := ExportHTML(open)
	if !strings.Contains(out, `role="dialog"`) {
		t.Errorf("a Modal must announce as a dialog:\n%s", out)
	}
	if !strings.Contains(out, `aria-modal="true"`) {
		t.Errorf("a Modal must say the rest of the screen is inert behind it:\n%s", out)
	}

	// A closed one keeps both, and needs no special case: modalChassis gives
	// it display:none, which takes the element and its subtree out of the
	// accessibility tree, so there is no reader for the claim to mislead.
	closed := &core.Node{
		Type:  "Modal",
		Props: map[string]any{"visible": false},
	}
	if out := ExportHTML(closed); !strings.Contains(out, "display:none") {
		t.Errorf("a closed modal must not be laid out:\n%s", out)
	}
}

// The author's word beats the framework's, the same precedent modalChassis
// sets for style: its declarations go first so the node's own style outranks
// them. A hand-built Modal that states its own role means it.
func TestAnAuthoredRoleBeatsTheModalDefault(t *testing.T) {
	n := &core.Node{
		Type:  "Modal",
		Props: map[string]any{"visible": true},
		Style: &core.Style{AccessibilityRole: core.RoleAlert},
	}
	out := ExportHTML(n)
	if strings.Contains(out, `role="dialog"`) {
		t.Errorf("the widget's default overrode the author's role:\n%s", out)
	}
	if !strings.Contains(out, `role="alert"`) {
		t.Errorf("the authored role was dropped:\n%s", out)
	}
	// aria-modal is not expressible through core.Role at all, so it is not the
	// author's to replace — it survives whatever role they chose.
	if !strings.Contains(out, `aria-modal="true"`) {
		t.Errorf("aria-modal should not depend on the role:\n%s", out)
	}
}

// Hidden wins over the node type too. An overlay pruned from the accessibility
// tree has no element for role="dialog" to describe, and aria-modal on it would
// claim the document behind it is inert for something a reader cannot reach.
func TestHiddenBeatsTheModalSemantics(t *testing.T) {
	n := &core.Node{
		Type:  "Modal",
		Props: map[string]any{"visible": true},
		Style: &core.Style{AccessibilityHidden: true},
	}
	out := ExportHTML(n)
	if strings.Contains(out, "role=") || strings.Contains(out, "aria-modal") {
		t.Errorf("aria-hidden should win alone:\n%s", out)
	}
}

// CarriesOwnRole is the TabView wiring's view of the same fact the exporter
// acts on, and the two live in different files. Pinned by construction rather
// than by listing "Modal" twice: for every node type the tag table knows, a
// bare node of that type either exports a role attribute or does not, and
// CarriesOwnRole has to agree.
//
// The failure this closes is a duplicate role attribute — a self-roling page
// inside a TabView getting role="tabpanel" written on top of the role its type
// already gave it.
func TestCarriesOwnRoleAgreesWithTheExport(t *testing.T) {
	for nodeType := range tags {
		n := &core.Node{Type: nodeType, Props: map[string]any{"visible": true}}
		exported := strings.Contains(ExportHTML(n), "role=")
		if got := CarriesOwnRole(nodeType); got != exported {
			t.Errorf("%s: CarriesOwnRole = %v but a bare node exports a role = %v — the "+
				"TabView wiring and the exporter disagree about who owns the attribute",
				nodeType, got, exported)
		}
	}
}

// --- The user-agent border reset -------------------------------------------
//
// Three of the four renderers draw a border only when the style asks for one.
// The fourth pair — the DOM targets — used the same guard and got the negative
// case wrong: emitting nothing leaves the user-agent stylesheet in charge, and
// for a <button> that stylesheet draws a 2px outset rule. See borderResetTypes
// in tag.go, and comps.Button's EmphasisGhost, which is documented as
// "EmphasisOutlined without the rule" and had one on the web.

func TestButtonWithNoBorderIsTalkedOutOfTheBrowsers(t *testing.T) {
	// EmphasisGhost's shape: a transparent fill and a colored label, with
	// nothing said about a border.
	n := &core.Node{
		Type:  "Button",
		Props: map[string]any{"label": "Skip"},
		Style: &core.Style{Background: "#00000000", TextColor: "#007AFF"},
	}
	if out := ExportHTML(n); !strings.Contains(out, "border:none") {
		t.Errorf("a borderless <button> did not reset the user agent's border:\n%s", out)
	}
}

func TestBorderResetDoesNotSwallowARealBorder(t *testing.T) {
	// EmphasisOutlined's shape. The reset is the *else* of the emission, so a
	// button that states a border must still get exactly that one and no
	// second declaration to argue with it.
	n := &core.Node{
		Type:  "Button",
		Props: map[string]any{"label": "Cancel"},
		Style: &core.Style{BorderWidth: 1, BorderColor: "#007AFF"},
	}
	out := ExportHTML(n)
	if !strings.Contains(out, "border:1px solid #007AFF") {
		t.Errorf("the authored border is missing:\n%s", out)
	}
	if strings.Contains(out, "border:none") {
		t.Errorf("the reset was written alongside a real border:\n%s", out)
	}
}

func TestHalfABorderStillResets(t *testing.T) {
	// Both halves are required on every target — Compose skips its
	// Modifier.border unless width and color are both set, and SwiftUI's
	// grMobBorder guards the same way — so a half-stated border is no border,
	// and no border on a <button> is "none".
	for _, s := range []*core.Style{
		{BorderWidth: 1},
		{BorderColor: "#007AFF"},
	} {
		n := &core.Node{Type: "Button", Props: map[string]any{"label": "x"}, Style: s}
		out := ExportHTML(n)
		if !strings.Contains(out, "border:none") {
			t.Errorf("half a border (%+v) did not reach the reset:\n%s", s, out)
		}
		if strings.Contains(out, "solid") {
			t.Errorf("half a border (%+v) emitted a declaration:\n%s", s, out)
		}
	}
}

func TestOnlyTheNodeTypesTheBrowserDrawsOnAreReset(t *testing.T) {
	// The reset is scoped by node type, not applied to everything with no
	// border. A <div> has no user-agent border, so "none" there would be a
	// declaration that says nothing and that an author's own stylesheet would
	// have to fight. This walks the whole tag table so a new node type joins
	// the set deliberately rather than by being forgotten.
	for nodeType, tag := range tags {
		n := &core.Node{Type: nodeType, Props: map[string]any{"visible": true}}
		reset := strings.Contains(ExportHTML(n), "border:none")
		if want := ResetsUABorder(nodeType); reset != want {
			t.Errorf("%s (<%s>): exported a border reset = %v, ResetsUABorder = %v",
				nodeType, tag, reset, want)
		}
	}
}

// The membership itself, spelled out.
//
// The walk above compares the exporter against ResetsUABorder and so agrees
// with the set whatever the set says — drop a node type from borderResetTypes
// and both sides move together in silence. This is the other assertion: which
// node types the browser actually draws a frame on, written as a list, so that
// removing one is a visible edit to a claim rather than an invisible edit to a
// lookup.
func TestTheBorderResetSetIsExactly(t *testing.T) {
	want := []string{"Button", "Input", "InputPassword", "NumericInput", "Select", "TextArea"}
	got := BorderResetTypes()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("borderResetTypes = %v, want %v — <button>, <input>, <textarea> and <select> "+
			"are the four tags whose user-agent stylesheet draws a frame the Go style is meant "+
			"to own, and Checkbox, Switch and Slider share <input> without sharing that", got, want)
	}
}

// The node types that share <input> with a text field and are pointedly not
// reset.
//
// This is the case that made the set node-type-keyed. A Checkbox, a Switch and
// a Slider are <input> elements whose user agent draws the *whole control*, so
// the border the browser puts on a checkbox is the box itself rather than
// chrome the Go style is meant to own — and a tag-keyed set would have swept
// all three in the moment text fields joined.
func TestTheUserAgentKeepsItsCheckboxAndSlider(t *testing.T) {
	for _, nodeType := range []string{"Checkbox", "Switch", "Slider"} {
		n := &core.Node{Type: nodeType}
		if out := ExportHTML(n); strings.Contains(out, "border:none") {
			t.Errorf("%s was reset — the browser draws that control itself:\n%s", nodeType, out)
		}
	}
}

// A text field's frame now comes from the theme on all four targets, which is
// what let the two field tags into the set at all: resetting a border nothing
// replaces would have left every web field an unmarked rectangle.
//
// The style here is what core.Input hands the exporter under either bundled
// theme — the reset is the *else* arm, so a stated border must reach the
// document and the reset must not be written beside it.
func TestAThemedFieldKeepsItsOwnFrame(t *testing.T) {
	for _, nodeType := range []string{"Input", "TextArea"} {
		n := &core.Node{
			Type:  nodeType,
			Style: &core.Style{Background: "#FFFFFF", BorderColor: "#8E8E93", BorderWidth: 1},
		}
		out := ExportHTML(n)
		if !strings.Contains(out, "border:1px solid #8E8E93") {
			t.Errorf("%s: the theme's frame is missing:\n%s", nodeType, out)
		}
		if strings.Contains(out, "border:none") {
			t.Errorf("%s: the reset was written alongside a real border:\n%s", nodeType, out)
		}
	}
}

// --- The nesting level, aria-level's other two roles -------------------------
//
// ARIA defines aria-level for heading, listitem and row. core carries the
// heading tier and the collection depth as two fields, because their ranges
// differ (see core.Style.AccessibilityNestingLevel), and ariaLevel is where
// they meet at the single attribute both become.

func TestNestingLevelBecomesAriaLevel(t *testing.T) {
	// No ceiling: ARIA asks only for an integer of 1 or more, so a deep tree
	// is exported as deep as it is. 7 is the value the heading arm drops, and
	// it is here to prove the two arms really do have different ranges rather
	// than one rule applied twice.
	for _, role := range []core.Role{core.RoleListItem, core.RoleRow} {
		for _, level := range []int{1, 2, 7, 42} {
			n := &core.Node{Type: "Box", Style: &core.Style{
				AccessibilityRole:         role,
				AccessibilityNestingLevel: level,
			}}
			want := `aria-level="` + strconv.Itoa(level) + `"`
			if out := ExportHTML(n); !strings.Contains(out, want) {
				t.Errorf("%s depth %d not exported as %s:\n%s", role, level, want, out)
			}
		}
	}

	for _, tc := range []struct {
		name  string
		style core.Style
	}{
		{"unset", core.Style{AccessibilityRole: core.RoleListItem}},
		{"below range", core.Style{AccessibilityRole: core.RoleListItem, AccessibilityNestingLevel: -1}},
		// The roles aria-level is *not* defined for, including the two nearest
		// misses: a list is not a listitem, and a cell is not a row.
		{"list", core.Style{AccessibilityRole: core.RoleList, AccessibilityNestingLevel: 2}},
		{"cell", core.Style{AccessibilityRole: core.RoleCell, AccessibilityNestingLevel: 2}},
		{"columnheader", core.Style{AccessibilityRole: core.RoleColumnHeader, AccessibilityNestingLevel: 2}},
		{"no role at all", core.Style{AccessibilityNestingLevel: 2}},
	} {
		s := tc.style
		if out := ExportHTML(&core.Node{Type: "Box", Style: &s}); strings.Contains(out, "aria-level") {
			t.Errorf("%s: wrote an aria-level it should have dropped:\n%s", tc.name, out)
		}
	}
}

// The two fields cannot contend for the one attribute, because the role picks
// the arm and a node has one role. Set both and state a heading: the tier is
// written and the depth is simply not read — no second attribute, and no
// argument about which wins.
func TestTheRoleDecidesWhichLevelIsRead(t *testing.T) {
	for _, tc := range []struct {
		role core.Role
		want string
	}{
		{core.RoleHeading, `aria-level="2"`},
		{core.RoleListItem, `aria-level="5"`},
		{core.RoleRow, `aria-level="5"`},
	} {
		n := &core.Node{Type: "Box", Style: &core.Style{
			AccessibilityRole:         tc.role,
			AccessibilityHeadingLevel: 2,
			AccessibilityNestingLevel: 5,
		}}
		out := ExportHTML(n)
		if !strings.Contains(out, tc.want) {
			t.Errorf("%s: want %s:\n%s", tc.role, tc.want, out)
		}
		if n := strings.Count(out, "aria-level"); n != 1 {
			t.Errorf("%s: wrote aria-level %d times; one attribute has one slot:\n%s",
				tc.role, n, out)
		}
	}
}

// aria-hidden prunes the subtree, so a depth on the same node describes the
// position of an item no reader can reach — the same reason it beats the
// heading tier, the name and the role.
func TestHiddenBeatsNestingLevel(t *testing.T) {
	n := &core.Node{Type: "Box", Style: &core.Style{
		AccessibilityHidden:       true,
		AccessibilityRole:         core.RoleListItem,
		AccessibilityNestingLevel: 2,
	}}
	if out := ExportHTML(n); strings.Contains(out, "aria-level") {
		t.Errorf("aria-hidden should win alone:\n%s", out)
	}
}

// --- Rotate -----------------------------------------------------------------

func TestRotateExportsATransform(t *testing.T) {
	out := ExportHTML(&core.Node{
		Type:  "Box",
		Props: map[string]any{},
		Style: &core.Style{Rotate: 123.4},
	})
	if !strings.Contains(out, "transform:rotate(123.4deg)") {
		t.Fatalf("expected a rotate transform, got:\n%s", out)
	}
}

// Zero means "not turned", and an identity transform in the declaration would
// still create a containing block for any absolutely-positioned descendant —
// a real behavioral difference, not just noise.
func TestZeroRotateEmitsNoTransform(t *testing.T) {
	out := ExportHTML(&core.Node{
		Type:  "Box",
		Props: map[string]any{},
		Style: &core.Style{Rotate: 0},
	})
	if strings.Contains(out, "transform") {
		t.Fatalf("a zero angle emitted a transform:\n%s", out)
	}
}

// The winding survives the export, matching what the field promises: an
// unwrapped angle is not folded onto the circle on its way to CSS.
func TestNegativeAndUnwrappedRotateSurviveTheExport(t *testing.T) {
	for _, c := range []struct {
		deg  float64
		want string
	}{
		{-90, "transform:rotate(-90deg)"},
		{370, "transform:rotate(370deg)"},
	} {
		out := ExportHTML(&core.Node{
			Type:  "Box",
			Props: map[string]any{},
			Style: &core.Style{Rotate: c.deg},
		})
		if !strings.Contains(out, c.want) {
			t.Errorf("Rotate(%g): want %q in:\n%s", c.deg, c.want, out)
		}
	}
}

// --- Spin -------------------------------------------------------------------

// A spin is an animation list entry plus the keyframes it names. The rule is
// the half that is easy to lose: without it the declaration is valid CSS that
// never moves, which no assertion on the style attribute alone would notice.
func TestSpinExportsAnAnimationAndItsKeyframes(t *testing.T) {
	out := ExportHTML(&core.Node{
		Type: "Column",
		Children: []*core.Node{{
			Type:  "Box",
			Props: map[string]any{},
			Style: &core.Style{Spin: 800, Rotate: 45},
		}},
	})
	if !strings.Contains(out, "animation:grmob-spin 800ms linear infinite") {
		t.Errorf("no spin animation on the node:\n%s", out)
	}
	if !strings.Contains(out, core.SpinKeyframes) {
		t.Errorf("the export names grmob-spin without defining it:\n%s", out)
	}
	// Composition, not replacement: the fixed angle stays on transform while
	// the keyframes turn the separate rotate property.
	if !strings.Contains(out, "transform:rotate(45deg)") {
		t.Errorf("Spin displaced Rotate's transform:\n%s", out)
	}
}

// A Transition brings the reduced-motion rule, and only that rule: an inline
// transition can be switched off from a sheet alone, so an export without it
// would slide and resize for a reader who asked the system not to.
func TestTransitionExportsTheReducedMotionRule(t *testing.T) {
	out := ExportHTML(&core.Node{
		Type:  "Box",
		Props: map[string]any{},
		Style: &core.Style{Transition: "250ms ease"},
	})
	if !strings.Contains(out, core.ReducedMotionCSS) {
		t.Errorf("a transitioning export has no reduced-motion rule:\n%s", out)
	}
	if strings.Contains(out, core.SpinKeyframes) {
		t.Errorf("nothing spins, yet the export carries the spin keyframes:\n%s", out)
	}
	// Inside the head, not before it: the builder writes tags as they are
	// called, so a rule built ahead of Head() lands outside it.
	head, rule := strings.Index(out, "<head>"), strings.Index(out, core.ReducedMotionCSS)
	if head < 0 || rule < head || rule > strings.Index(out, "</head>") {
		t.Errorf("the reduced-motion rule is not inside <head>:\n%s", out)
	}
}

// Translate is the runtime's declaration, character for character, beside
// Rotate's transform rather than in it, and only an x that moves brings the
// direction rule. Zero and an unread unit write nothing, as on the natives.
func TestTranslateExportsLeadingRelativeWithItsDirectionRule(t *testing.T) {
	out := ExportHTML(&core.Node{
		Type: "Column",
		Children: []*core.Node{
			{Type: "Box", Props: map[string]any{}, Style: &core.Style{TranslateX: "-100%", Rotate: 30}},
			{Type: "Box", Props: map[string]any{}, Style: &core.Style{TranslateX: "0", TranslateY: "2em"}},
		},
	})
	if !strings.Contains(out, "translate:calc(var(--grmob-inline, 1) * -100%) 0px") {
		t.Errorf("no leading-relative translate on the first box:\n%s", out)
	}
	if !strings.Contains(out, "transform:rotate(30deg)") {
		t.Errorf("Translate displaced Rotate's transform:\n%s", out)
	}
	if n := strings.Count(out, "translate:"); n != 1 {
		t.Errorf("%d translate declarations, want 1 (zero and 2em write none):\n%s", n, out)
	}
	if !strings.Contains(out, core.TranslateDirectionCSS) {
		t.Errorf("an x translate without the direction rule is physical, not leading:\n%s", out)
	}

	vertical := ExportHTML(&core.Node{Type: "Box", Props: map[string]any{}, Style: &core.Style{TranslateY: "8px"}})
	if strings.Contains(vertical, core.TranslateDirectionCSS) {
		t.Errorf("a y-only translate has no direction to flip, yet carries the rule:\n%s", vertical)
	}
}

// --- MirrorsRTL ---------------------------------------------------------------

// core.MirrorsRTL is a function in Rotate's own transform, written before the
// turn so the list reflects the turned node, and it brings the direction rule
// its --grmob-inline needs. Alone it is the reflection and nothing else.
func TestMirrorExportsAReflectionBeforeTheTurnWithItsDirectionRule(t *testing.T) {
	out := ExportHTML(&core.Node{
		Type: "Row",
		Children: []*core.Node{
			{Type: "Text", Props: map[string]any{"content": "▸"}, Style: &core.Style{MirrorRTL: true}},
			{Type: "Text", Props: map[string]any{"content": "▸"}, Style: &core.Style{MirrorRTL: true, Rotate: 90}},
		},
	})
	if !strings.Contains(out, `<span style="transform:`+MirrorTransform+`">`) {
		t.Errorf("no bare reflection on the first Text:\n%s", out)
	}
	// Right to left: rotate first, then reflect. The other order would point
	// an open chevron up under RTL.
	if !strings.Contains(out, "transform:"+MirrorTransform+" rotate(90deg)") {
		t.Errorf("the reflection and the turn are not one list in reflect-then-turn order:\n%s", out)
	}
	if !strings.Contains(out, core.TranslateDirectionCSS) {
		t.Errorf("a mirroring node without the direction rule never reflects:\n%s", out)
	}
}

// Opt-in: a node that did not ask keeps exactly the declaration it had, and a
// tree with no mirroring and no other reader of --grmob-inline gets no rule.
func TestUnmirroredExportIsUnchanged(t *testing.T) {
	out := ExportHTML(&core.Node{
		Type:     "Column",
		Children: []*core.Node{{Type: "Text", Props: map[string]any{"content": "▸"}, Style: &core.Style{Rotate: 45}}},
	})
	if strings.Contains(out, "scale(") {
		t.Errorf("an unmirrored node carries a reflection:\n%s", out)
	}
	if !strings.Contains(out, "transform:rotate(45deg)") {
		t.Errorf("Rotate's declaration changed for a node that does not mirror:\n%s", out)
	}
	if strings.Contains(out, core.TranslateDirectionCSS) {
		t.Errorf("an unmirrored, untranslated tree gained the direction rule:\n%s", out)
	}
}

// A tree with no motion writes no stylesheet, the shape every such export had
// before the motion rules existed. The head itself is unconditional since
// N-096 (it carries the charset and viewport metas), so the check is on the
// <style>, which is what the motion rules add.
func TestStillExportWritesNoHead(t *testing.T) {
	out := ExportHTML(&core.Node{
		Type:     "Column",
		Children: []*core.Node{{Type: "Box", Props: map[string]any{}, Style: &core.Style{Rotate: 10}}},
	})
	if strings.Contains(out, "<style") {
		t.Errorf("a still export gained a stylesheet:\n%s", out)
	}
}

// Anticlockwise is the same rule reversed, and an author's Animation rides in
// the same list after the spin rather than in a second declaration that would
// replace it.
func TestNegativeSpinReversesAndSharesTheListWithAnimation(t *testing.T) {
	out := ExportHTML(&core.Node{
		Type:  "Box",
		Props: map[string]any{},
		Style: &core.Style{Spin: -500, Animation: "pulse 2s infinite"},
	})
	want := "animation:grmob-spin 500ms linear infinite reverse, pulse 2s infinite"
	if !strings.Contains(out, want) {
		t.Errorf("want %q in:\n%s", want, out)
	}
}

// A document with no spinning node is what it was before Spin existed: no
// stylesheet. (It has a head, which since N-096 every export has.)
func TestStillTreeExportsNoStylesheet(t *testing.T) {
	out := ExportHTML(&core.Node{
		Type:  "Box",
		Props: map[string]any{},
		Style: &core.Style{Rotate: 10, Animation: "pulse 2s infinite"},
	})
	if strings.Contains(out, "<style") || strings.Contains(out, "grmob-spin") {
		t.Errorf("a still tree gained the spin stylesheet:\n%s", out)
	}
}

// aria-orientation on the static export.
//
// The attribute is pure semantics, which is why it is one of the places the
// two web targets have to agree: an export of a vertical tab strip describes
// it exactly as wrongly as the live one did before it existed. The runtime's
// half — including the fact that its keyboard now reads the attribute back
// rather than deriving the axis a second time — is held in wasm/verify.
func TestACompositeAnnouncesTheAxisItIsLaidOutAlong(t *testing.T) {
	for _, tc := range []struct {
		name          string
		node          *core.Node
		wantOrientate string
	}{
		{
			"a tab strip is a Row, which is ARIA's own default",
			&core.Node{Type: "Row", Style: &core.Style{AccessibilityRole: core.RoleTabList}},
			"horizontal",
		},
		{
			// The case the attribute exists for: laid out against the role's
			// ARIA default, so a reader in browse mode was told the opposite
			// of what the widget does.
			"a sidebar tab strip",
			&core.Node{Type: "Column", Style: &core.Style{AccessibilityRole: core.RoleTabList}},
			"vertical",
		},
		{
			"a listbox is usually a Column, which is ARIA's default for it",
			&core.Node{Type: "Column", Style: &core.Style{AccessibilityRole: core.RoleListBox}},
			"vertical",
		},
		{
			"and the mirror of the tablist case",
			&core.Node{Type: "Row", Style: &core.Style{AccessibilityRole: core.RoleListBox}},
			"horizontal",
		},
		{
			"an explicit direction beats the node type's own axis",
			&core.Node{Type: "Row", Style: &core.Style{
				AccessibilityRole: core.RoleTabList,
				FlexDirection:     core.FlexColumn,
			}},
			"vertical",
		},
		{
			"a toolbar takes the announcement, though no target gives it a keyboard",
			&core.Node{Type: "Column", Style: &core.Style{AccessibilityRole: core.RoleToolbar}},
			"vertical",
		},
		{
			// The one shape with no axis to read: a role on a node type that
			// is not a stack container.
			"a role on a Text falls back to ARIA's default",
			&core.Node{Type: "Text", Props: map[string]any{"content": "x"},
				Style: &core.Style{AccessibilityRole: core.RoleListBox}},
			"vertical",
		},
	} {
		out := ExportHTML(tc.node)
		want := `aria-orientation="` + tc.wantOrientate + `"`
		if !strings.Contains(out, want) {
			t.Errorf("%s: %s missing:\n%s", tc.name, want, out)
		}
	}
}

// ARIA scopes the attribute, and this is the other half of the scoping. A
// `list` or a supplied `group` claiming an axis would be describing a shape
// that has none, which is the same standard every other guard in
// accessibilityAttrs is held to.
func TestAnUnorientedRoleAnnouncesNoAxis(t *testing.T) {
	oriented := AriaOrientationDefaults()
	for _, role := range append(core.Roles(), core.RoleNone) {
		if _, ok := oriented[string(role)]; ok {
			continue
		}
		n := &core.Node{Type: "Column", Style: &core.Style{
			AccessibilityRole:  role,
			AccessibilityLabel: "Filters",
		}}
		if out := ExportHTML(n); strings.Contains(out, "aria-orientation") {
			t.Errorf("role %q wrote an aria-orientation:\n%s\n\nARIA defines the "+
				"attribute for %d roles and this is not one of them", role, out, len(oriented))
		}
	}
}

// aria-hidden wins, as it does over every other attribute in the set: an
// element pruned from the accessibility tree has no axis for a reader to run
// along.
func TestHiddenBeatsTheOrientation(t *testing.T) {
	n := &core.Node{Type: "Column", Style: &core.Style{
		AccessibilityRole:   core.RoleListBox,
		AccessibilityHidden: true,
	}}
	out := ExportHTML(n)
	if strings.Contains(out, "aria-orientation") {
		t.Errorf("a hidden listbox announced an axis:\n%s", out)
	}
	if !strings.Contains(out, `aria-hidden="true"`) {
		t.Errorf("aria-hidden missing:\n%s", out)
	}
}

// The value family, which is the fourth accessibility state mapping and the
// narrowest-guarded of the four. See ariaValue.
func TestTheValueRangeBecomesTheAriaValueFamily(t *testing.T) {
	n := &core.Node{Type: "Row", Style: &core.Style{
		AccessibilityRole:  core.RoleProgressBar,
		AccessibilityLabel: "Upload",
		AccessibilityValue: core.ValueOf(45, 0, 100).WithText("45 percent"),
	}}
	out := ExportHTML(n)
	for _, want := range []string{
		`role="progressbar"`,
		`aria-valuenow="45"`,
		`aria-valuemin="0"`,
		`aria-valuemax="100"`,
		`aria-valuetext="45 percent"`,
		`aria-label="Upload"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("%s missing:\n%s", want, out)
		}
	}
}

// A Slider takes aria-valuetext and nothing else: <input type="range"> states
// its own value, min and max, and has no attribute for the words.
func TestASliderTakesTheWordsAlone(t *testing.T) {
	n := &core.Node{Type: "Slider", Props: map[string]any{"value": 20.0, "min": 0.0, "max": 200.0},
		Style: &core.Style{
			AccessibilityLabel: "Minimum",
			AccessibilityValue: core.ValueOf(20, 0, 200).WithText("$20"),
		}}
	out := ExportHTML(n)
	if !strings.Contains(out, `aria-valuetext="$20"`) {
		t.Errorf("aria-valuetext missing:\n%s", out)
	}
	for _, not := range []string{"aria-valuenow", "aria-valuemin", "aria-valuemax"} {
		if strings.Contains(out, not) {
			t.Errorf("%s written onto a Slider, which states it natively:\n%s", not, out)
		}
	}
}

// ARIA spells an *indeterminate* progress bar by leaving aria-valuenow off, so
// a stated role with an unstated range is a real state rather than an omission
// — and defaulting a 0 in would pin every one of them at the start.
func TestAnUnstatedRangeIsAnIndeterminateBar(t *testing.T) {
	n := &core.Node{Type: "Row", Style: &core.Style{
		AccessibilityRole:  core.RoleProgressBar,
		AccessibilityLabel: "Upload",
	}}
	out := ExportHTML(n)
	if !strings.Contains(out, `role="progressbar"`) {
		t.Errorf("the role is the whole of an indeterminate bar and it is missing:\n%s", out)
	}
	if strings.Contains(out, "aria-value") {
		t.Errorf("an unstated range wrote a value:\n%s", out)
	}

	// Each member is written only when stated, so a bare position reads as a
	// percentage over ARIA's own implicit 0..100.
	bare := &core.Node{Type: "Row", Style: &core.Style{
		AccessibilityRole:  core.RoleProgressBar,
		AccessibilityValue: core.ValueRange{Now: "45"},
	}}
	out = ExportHTML(bare)
	if !strings.Contains(out, `aria-valuenow="45"`) {
		t.Errorf("aria-valuenow missing:\n%s", out)
	}
	if strings.Contains(out, "aria-valuemin") || strings.Contains(out, "aria-valuemax") {
		t.Errorf("an unstated bound was supplied:\n%s", out)
	}

	// And the shape the indeterminate case actually takes in the wild: a bar
	// that knows its range and not its position. This is the one the
	// "unstated" test above cannot reach — a range with *nothing* stated
	// returns before the per-member writes, so a position defaulted to 0
	// inside them would pass everything else here and pin every running
	// spinner at the start of its track.
	ranged := &core.Node{Type: "Row", Style: &core.Style{
		AccessibilityRole:  core.RoleProgressBar,
		AccessibilityValue: core.ValueRange{Min: "0", Max: "100"},
	}}
	out = ExportHTML(ranged)
	if !strings.Contains(out, `aria-valuemax="100"`) {
		t.Errorf("aria-valuemax missing:\n%s", out)
	}
	if strings.Contains(out, "aria-valuenow") {
		t.Errorf("a bar with bounds and no position was given one:\n%s\n\n"+
			"ARIA spells an indeterminate bar by leaving aria-valuenow off", out)
	}
}

// The guard is ARIA's own scoping, and it is the shortest of the four state
// guards: aria-valuenow is defined for meter, progressbar, scrollbar, slider,
// spinbutton and a focusable separator, and core.Role carries one of them.
func TestAValueOnARoleThatCannotCarryOneIsDropped(t *testing.T) {
	for _, role := range append(core.Roles(), core.RoleNone) {
		if role == core.RoleProgressBar {
			continue
		}
		n := &core.Node{Type: "Box", Style: &core.Style{
			AccessibilityRole:  role,
			AccessibilityValue: core.ValueOf(45, 0, 100).WithText("45 percent"),
		}}
		if out := ExportHTML(n); strings.Contains(out, "aria-value") {
			t.Errorf("role %q carried a value:\n%s\n\nARIA does not define the "+
				"family there, so a browser drops it and the document is wrong "+
				"about what the node is", role, out)
		}
	}

	// core.Slider is the near miss, and it is outside deliberately: it exports
	// as <input type="range">, which states value/min/max as real attributes,
	// so an ARIA range on top would be a second claim free to contradict the
	// first.
	slider := &core.Node{Type: "Slider", Style: &core.Style{
		AccessibilityValue: core.ValueOf(45, 0, 100),
	}}
	if out := ExportHTML(slider); strings.Contains(out, "aria-value") {
		t.Errorf("a Slider was given an ARIA range beside its native one:\n%s", out)
	}
}

func TestHiddenBeatsTheValue(t *testing.T) {
	n := &core.Node{Type: "Row", Style: &core.Style{
		AccessibilityRole:   core.RoleProgressBar,
		AccessibilityValue:  core.ValueOf(45, 0, 100),
		AccessibilityHidden: true,
	}}
	if out := ExportHTML(n); strings.Contains(out, "aria-value") {
		t.Errorf("a hidden bar stated a range:\n%s", out)
	}
}

// The author's word beats the framework's, for a Spacer as for a Modal.
//
// The three declarations used to be written by a branch that returned before
// the shared attribute assembly, so a Spacer's own Style was dropped whole —
// by the size prop, which is the one place in this exporter where a type
// default outranked an author. core.Spacer(n) builds no Style, so this shape
// only arrives by hand; that is the same position core.ModalNode is in, and
// modalChassis already resolved it the other way.
func TestASpacersOwnStyleOutranksItsChassis(t *testing.T) {
	n := &core.Node{
		Type:  "Spacer",
		Props: map[string]any{"size": 20},
		Style: &core.Style{Width: "80px"},
	}
	out := ExportHTML(n)
	// CSS is last-wins within a declaration list, so "the author wins" is a
	// statement about order: the chassis has to come first.
	w, a := strings.Index(out, "width:20px"), strings.Index(out, "width:80px")
	if w < 0 || a < 0 {
		t.Fatalf("expected both widths in order, chassis then author:\n%s", out)
	}
	if a < w {
		t.Errorf("the author's width is written before the chassis's, so the chassis "+
			"wins — modalChassis states the opposite rule:\n%s", out)
	}
	// The two the author said nothing about are still the chassis's.
	if !strings.Contains(out, "height:20px") || !strings.Contains(out, "flex-shrink:0") {
		t.Errorf("a named width should not cost the other two declarations:\n%s", out)
	}
}

// And the four things a Spacer was the only node type not to get, each of
// which the WASM runtime has always given the same node. Asserted together
// because they were lost together, to one early return.
func TestASpacerReachesTheSharedAssembly(t *testing.T) {
	n := &core.Node{
		Type:  "Spacer",
		Props: map[string]any{"size": 20, "onClick": "cb-7"},
		Style: &core.Style{AccessibilityLabel: "gap"},
		Children: []*core.Node{
			{Type: "Text", Props: map[string]any{"content": "inside"}},
		},
	}
	out := ExportHTML(n)
	for _, want := range []string{
		`aria-label="gap"`,    // accessibility attributes
		`data-onclick="cb-7"`, // the callback ID
		"inside",              // the children
		"width:20px",          // and still a Spacer
	} {
		if !strings.Contains(out, want) {
			t.Errorf("a Spacer no longer emits %q:\n%s", want, out)
		}
	}
}

// core.Inert is a boolean attribute, written even on an AccessibilityHidden
// node, whose ARIA attributes stop at aria-hidden. That pairing is the one
// comps.Drawer puts on the screen behind it, so it is the one pinned.
func TestInertIsWrittenBesideAriaHidden(t *testing.T) {
	hidden := ExportHTML(&core.Node{Type: "Box", Style: &core.Style{AccessibilityHidden: true, Inert: true}})
	if !strings.Contains(hidden, `inert=""`) || !strings.Contains(hidden, `aria-hidden="true"`) {
		t.Errorf("want inert and aria-hidden together:\n%s", hidden)
	}
	if plain := ExportHTML(&core.Node{Type: "Box", Style: &core.Style{}}); strings.Contains(plain, "inert") {
		t.Errorf("a node that is not inert must not carry the attribute:\n%s", plain)
	}
}

// --- MaxLines ---------------------------------------------------------------

// The declarations match the WASM runtime's: nowrap + ellipsis for one line,
// the -webkit-box clamp for more, overflow and white-space only where the
// author set none, and a display only where nothing else decided one.
func TestMaxLinesExportsTruncation(t *testing.T) {
	for _, c := range []struct {
		name  string
		style core.Style
		want  []string
		never []string
	}{
		{"one line", core.Style{MaxLines: 1},
			[]string{"overflow:hidden", "white-space:nowrap", "text-overflow:ellipsis", "display:block"},
			[]string{"line-clamp"}},
		{"three lines", core.Style{MaxLines: 3},
			[]string{"overflow:hidden", "-webkit-box-orient:vertical", "-webkit-line-clamp:3", "display:-webkit-box"},
			[]string{"text-overflow"}},
		{"author's overflow", core.Style{MaxLines: 1, Overflow: "clip", WhiteSpace: "pre"},
			[]string{"overflow:clip", "white-space:pre"},
			[]string{"overflow:hidden", "white-space:nowrap"}},
		{"hidden stays hidden", core.Style{MaxLines: 1, Display: core.DisplayNone},
			[]string{"display:none"},
			[]string{"display:block"}},
		{"no cap", core.Style{},
			nil,
			[]string{"text-overflow", "line-clamp", "overflow:hidden"}},
	} {
		style := c.style
		out := ExportHTML(&core.Node{Type: "Text", Props: map[string]any{"content": "x"}, Style: &style})
		for _, w := range c.want {
			if !strings.Contains(out, w) {
				t.Errorf("%s: missing %q in:\n%s", c.name, w, out)
			}
		}
		for _, n := range c.never {
			if strings.Contains(out, n) {
				t.Errorf("%s: unexpected %q in:\n%s", c.name, n, out)
			}
		}
	}
}

// A declared size with padding inside it is where box-sizing changes the
// answer, so that tree gets the border-box rule in its head: Width("100%")
// plus Padding is the parent's width, as it is on the other three targets,
// not the parent's width plus the padding.
func TestSizedPaddedBoxGetsBorderBox(t *testing.T) {
	cases := map[string]*core.Style{
		"padded":   {Width: "100%", Padding: core.EdgeInsets{Left: 12, Right: 12}},
		"bordered": {MaxWidth: "480px", BorderWidth: 1},
	}
	for name, st := range cases {
		out := ExportHTML(&core.Node{
			Type:     "Column",
			Children: []*core.Node{{Type: "Box", Props: map[string]any{}, Style: st}},
		})
		head, rule := strings.Index(out, "<head>"), strings.Index(out, borderBoxCSS)
		if head < 0 || rule < head {
			t.Errorf("%s: the border-box rule is not inside <head>:\n%s", name, out)
		}
	}
}

// A sized form control counts even with no padding of its own: an <input>
// brings user-agent padding and a border that content-box adds to its width.
func TestSizedInputGetsBorderBox(t *testing.T) {
	out := ExportHTML(&core.Node{Type: "Input", Props: map[string]any{}, Style: &core.Style{Width: "100%"}})
	if !strings.Contains(out, borderBoxCSS) {
		t.Errorf("a full-width input exported without the border-box rule:\n%s", out)
	}
}

// Padding with no declared size, or a size with nothing inside it, lays out
// the same under either model, so the export carries no stylesheet.
func TestUnsizedOrUnpaddedExportWritesNoBorderBox(t *testing.T) {
	for name, st := range map[string]*core.Style{
		"padding only": {Padding: core.EdgeInsets{Top: 8}},
		"size only":    {Width: "100%"},
	} {
		out := ExportHTML(&core.Node{Type: "Box", Props: map[string]any{}, Style: st})
		if strings.Contains(out, "<style") {
			t.Errorf("%s: gained a stylesheet:\n%s", name, out)
		}
	}
}

// --- Accent ----------------------------------------------------------------
//
// core.Style.AccentColor is CSS accent-color, the one tint a browser lets a
// page give a control it draws itself. Without it the exported Switch was the
// browser's blue whatever the theme said.

func TestAccentColorBecomesCSSAccentColor(t *testing.T) {
	n := core.Switch(true, nil).Render(core.NewContext())
	out := ExportHTML(n)
	want := "accent-color:" + n.Style.AccentColor
	if n.Style.AccentColor == "" || !strings.Contains(out, want) {
		t.Fatalf("export of a Switch carries no %q:\n%s", want, out)
	}
}

// core.CornerRadii exports as border-radius with four values in CSS's order,
// in place of the one radius.
func TestCornerRadiiExportAsFourValues(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	html := ExportHTML(core.Box(core.BorderRadius(8), core.CornerRadii(12, 0, 3, 12)).Render(ctx))
	if !strings.Contains(html, "border-radius:12px 0px 3px 12px") {
		t.Errorf("four corners did not export as four values: %s", html)
	}
	if strings.Contains(html, "border-radius:8px") {
		t.Error("the one radius was exported beside the corners that replace it")
	}
}

// core.Paragraph exports its runs as spans on one line, in their marks, with
// a link run carrying the link role, and user text escaped.
func TestParagraphExportsItsRuns(t *testing.T) {
	ctx := core.NewContext().WithTheme(core.DefaultTheme)
	ctx.BeginRenderPass()
	html := ExportHTML(core.Paragraph([]core.Span{
		{Text: "accept the "},
		{Text: "terms", Underline: true, OnTap: func() {}},
		{Text: " <b>", Italic: true},
	}).Render(ctx))
	for _, want := range []string{
		`<span>accept the </span><span style="color:` + core.DefaultTheme.Colors.Primary +
			`; text-decoration:underline" role="link">terms</span>`,
		`<span style="font-style:italic"> &lt;b&gt;</span>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("export lacks %s:\n%s", want, html)
		}
	}
}

// core.Keyboard exports as inputmode; the text keyboard exports nothing.
func TestKeyboardExportsAsInputMode(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	html := ExportHTML(core.Input("", "", func(string) {}, core.Keyboard(core.KeyboardDigits)).Render(ctx))
	if !strings.Contains(html, `inputmode="numeric"`) {
		t.Errorf("a digits field should export inputmode=numeric:\n%s", html)
	}
	for kind, want := range map[string]string{"digits": "numeric", "decimal": "decimal", "phone": "tel", "email": "email", "url": "url", "": ""} {
		if got := InputModeFor(kind); got != want {
			t.Errorf("InputModeFor(%q) = %q, want %q", kind, got, want)
		}
	}
}

// core.Autocapitalize and core.Autocorrect export as the attributes the web
// runtime writes for them, and a field that asks for neither exports none.
func TestTextTraitsExportAsAttributes(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	html := ExportHTML(core.Input("", "", func(string) {},
		core.Autocapitalize(core.CapitalizeNone), core.Autocorrect(false)).Render(ctx))
	for _, want := range []string{`autocapitalize="none"`, `autocorrect="off"`, `spellcheck="false"`} {
		if !strings.Contains(html, want) {
			t.Errorf("a literal field should export %s:\n%s", want, html)
		}
	}
	words := ExportHTML(core.TextArea("", func(string) {}, 3,
		core.Autocapitalize(core.CapitalizeWords)).Render(ctx))
	if !strings.Contains(words, `autocapitalize="words"`) || strings.Contains(words, "spellcheck") {
		t.Errorf("a words field should export autocapitalize=words and no spellcheck:\n%s", words)
	}
	plain := ExportHTML(core.Input("", "", func(string) {}).Render(ctx))
	for _, attr := range []string{"autocapitalize", "autocorrect", "spellcheck"} {
		if strings.Contains(plain, attr) {
			t.Errorf("a plain field should export no %s:\n%s", attr, plain)
		}
	}
}

// --- Opacity ----------------------------------------------------------------

// The three states the field has, against the one declaration each should
// produce. Zero is the case a plain number could not express: it arrives as
// core.OpacityClear and must leave as opacity:0, not as a negative alpha and
// not as nothing.
func TestOpacityExportsItsAlphaIncludingZero(t *testing.T) {
	for _, c := range []struct {
		alpha float64
		want  string
	}{
		{0.4, "opacity:0.4"},
		{1, "opacity:1"},
		{0, "opacity:0"},
	} {
		s := &core.Style{}
		core.Opacity(c.alpha).Apply(s)
		out := ExportHTML(&core.Node{Type: "Box", Props: map[string]any{}, Style: s})
		if !strings.Contains(out, c.want+";") && !strings.Contains(out, c.want+`"`) {
			t.Errorf("Opacity(%g): want the declaration %q in:\n%s", c.alpha, c.want, out)
		}
		if strings.Contains(out, "opacity:-1") {
			t.Errorf("Opacity(%g): the sentinel reached the page as an alpha:\n%s", c.alpha, out)
		}
	}
}

// An undeclared opacity writes nothing, which keeps every existing export
// byte-identical: CSS's initial value is already 1. The node carries another
// style field so that a style attribute is written at all.
func TestAnUnsetOpacityEmitsNoDeclaration(t *testing.T) {
	out := ExportHTML(&core.Node{
		Type:  "Box",
		Props: map[string]any{},
		Style: &core.Style{Rotate: 10},
	})
	if strings.Contains(out, "opacity") {
		t.Fatalf("a Style with no Opacity emitted one:\n%s", out)
	}
}

// A slider starts from no margin, as it does on both natives, rather than the
// 2px a side a browser gives <input type="range">. That margin made a slider
// stated at Width("100%") wider than its row. An author's margin is written
// after the chassis, so it still wins.
func TestASliderDropsTheUserAgentMargin(t *testing.T) {
	bare := ExportHTML(&core.Node{Type: "Slider", Props: map[string]any{"value": 1.0, "min": 0.0, "max": 2.0},
		Style: &core.Style{Width: "100%"}})
	if !strings.Contains(bare, `style="margin-block:0; margin-inline:0; width:100%`) {
		t.Errorf("a Slider with no Margin should lead with the zero-margin chassis:\n%s", bare)
	}

	set := ExportHTML(&core.Node{Type: "Slider", Props: map[string]any{"value": 1.0, "min": 0.0, "max": 2.0},
		Style: &core.Style{Margin: core.EdgeInsets{Left: 6, Right: 6}}})
	chassis := strings.Index(set, "margin-inline:0")
	author := strings.Index(set, "margin-inline:6px 6px")
	if chassis < 0 || author < 0 || author < chassis {
		t.Errorf("the author's margin must follow the chassis so it wins:\n%s", set)
	}
}

// A text field's intrinsic width is not a floor: min-width:0 unless the style
// states one, so a growing field in a crowded row shrinks rather than pushing
// its neighbour past the edge. A checkbox keeps the user agent's size.
func TestATextFieldGivesUpItsIntrinsicWidth(t *testing.T) {
	for _, typ := range []string{"Input", "InputPassword", "NumericInput", "TextArea"} {
		out := ExportHTML(&core.Node{Type: typ, Props: map[string]any{"value": ""}, Style: &core.Style{FlexGrow: 1}})
		if !strings.Contains(out, "min-width:0") {
			t.Errorf("%s exports without min-width:0:\n%s", typ, out)
		}
	}
	stated := ExportHTML(&core.Node{Type: "Input", Props: map[string]any{"value": ""}, Style: &core.Style{MinWidth: "120px"}})
	if !strings.Contains(stated, "min-width:120px") || strings.Contains(stated, "min-width:0") {
		t.Errorf("a stated MinWidth should be the only floor:\n%s", stated)
	}
	if box := ExportHTML(&core.Node{Type: "Checkbox", Props: map[string]any{"checked": false}}); strings.Contains(box, "min-width") {
		t.Errorf("a checkbox's size is the control; no floor should be taken away:\n%s", box)
	}
}

// A grower's content is not a floor either (N-109): a growing Text or Column
// gets min-width:0, so a long word breaks inside its share of the Row instead
// of spilling out. A text field keeps its own floor without growing (the case
// above states FlexGrow, so it alone could not tell the two arms apart), a
// stated MinWidth still wins, and a node that does not grow is left alone.
func TestAGrowerGivesUpItsLongestWord(t *testing.T) {
	for _, typ := range []string{"Text", "Column", "Row", "Box"} {
		out := ExportHTML(&core.Node{Type: typ, Props: map[string]any{"content": "x"}, Style: &core.Style{FlexGrow: 1}})
		if !strings.Contains(out, "min-width:0") {
			t.Errorf("a growing %s exports without min-width:0:\n%s", typ, out)
		}
	}
	if field := ExportHTML(&core.Node{Type: "Input", Props: map[string]any{"value": ""}, Style: &core.Style{}}); !strings.Contains(field, "min-width:0") {
		t.Errorf("a text field that does not grow lost its floor rule:\n%s", field)
	}
	stated := ExportHTML(&core.Node{Type: "Text", Props: map[string]any{"content": "x"}, Style: &core.Style{FlexGrow: 1, MinWidth: "40px"}})
	if !strings.Contains(stated, "min-width:40px") || strings.Contains(stated, "min-width:0") {
		t.Errorf("a stated MinWidth should be the only floor:\n%s", stated)
	}
	if still := ExportHTML(&core.Node{Type: "Text", Props: map[string]any{"content": "x"}, Style: &core.Style{FlexShrink: 1}}); strings.Contains(still, "min-width") {
		t.Errorf("a Text that does not grow keeps the automatic minimum:\n%s", still)
	}
}

// --- The document head (N-096) ----------------------------------------------

// Every export carries the charset and viewport metas, a still tree included,
// and in that order at the top of the head: a browser honours the charset only
// inside the first 1024 bytes, and without the viewport a phone lays the page
// out at its 980px desktop fallback and zooms it out (innerWidth 980 for an
// export against 420 for the scaffold's page, measured under CDP emulation).
// The motion rules still follow the metas inside the same head.
func TestEveryExportCarriesCharsetAndViewport(t *testing.T) {
	trees := map[string]*core.Node{
		"still":  {Type: "Column", Children: []*core.Node{{Type: "Text", Props: map[string]any{"content": "‹ Contents"}}}},
		"moving": {Type: "Box", Props: map[string]any{}, Style: &core.Style{Transition: "250ms ease"}},
	}
	for name, tree := range trees {
		out := ExportHTML(tree)
		head, end := strings.Index(out, "<head>"), strings.Index(out, "</head>")
		charset := strings.Index(out, `<meta charset="utf-8">`)
		viewport := strings.Index(out, `<meta name="viewport" content="`+exportViewport+`">`)
		if head < 0 || end < head {
			t.Fatalf("%s: no head:\n%s", name, out)
		}
		if charset < head || charset > end || charset > 1024 {
			t.Errorf("%s: the charset meta is not early in the head:\n%s", name, out)
		}
		if viewport < charset || viewport > end {
			t.Errorf("%s: the viewport meta is not after the charset inside the head:\n%s", name, out)
		}
		if rule := strings.Index(out, core.ReducedMotionCSS); name == "moving" && (rule < viewport || rule > end) {
			t.Errorf("%s: the motion rule is not after the metas inside the head:\n%s", name, out)
		}
	}
}

// The export pads nothing by env(safe-area-inset-*), so its viewport must not
// opt into viewport-fit=cover: that would let content run under the notch and
// the Dynamic Island in landscape. The scaffold's page can, because it pads
// itself (wasm/index.html's body).
func TestExportViewportStaysInsideTheSafeArea(t *testing.T) {
	if strings.Contains(exportViewport, "viewport-fit") {
		t.Errorf("exportViewport = %q; an export has no safe-area padding to pair with viewport-fit", exportViewport)
	}
	if !strings.Contains(exportViewport, "width=device-width") || !strings.Contains(exportViewport, "initial-scale=1") {
		t.Errorf("exportViewport = %q; want the device's width at 1:1", exportViewport)
	}
}

// --- Glide ------------------------------------------------------------------

// A glide is the second looping entry of the animation list plus two rules:
// its own keyframes, and the direction rule those keyframes read. The direction
// rule is the half that is easy to lose, because an export without it still
// glides — leftward, in an RTL document whose tape should be sliding right.
func TestGlideExportsAnAnimationItsKeyframesAndTheDirectionRule(t *testing.T) {
	out := ExportHTML(&core.Node{
		Type: "Column",
		Children: []*core.Node{{
			Type:  "Box",
			Props: map[string]any{},
			Style: &core.Style{Glide: 12000, Spin: 800},
		}},
	})
	if !strings.Contains(out, "animation:grmob-spin 800ms linear infinite, grmob-glide 12000ms linear infinite") {
		t.Errorf("no spin-then-glide animation list on the node:\n%s", out)
	}
	if !strings.Contains(out, core.GlideKeyframes) {
		t.Errorf("the export names grmob-glide without defining it:\n%s", out)
	}
	if !strings.Contains(out, core.TranslateDirectionCSS) {
		t.Errorf("a gliding export has no direction rule, so it cannot mirror under RTL:\n%s", out)
	}
}

// A negative period is the same rule played in reverse, toward the trailing
// edge, and a gliding node's fixed Translate is not written: Glide replaces it
// on every target, and the natives are held to the same rule by mobile/verify.
func TestGlideReversesAndReplacesTranslate(t *testing.T) {
	out := ExportHTML(&core.Node{
		Type:  "Box",
		Props: map[string]any{},
		Style: &core.Style{Glide: -500, TranslateX: "-100%", TranslateY: "3px"},
	})
	if !strings.Contains(out, "animation:grmob-glide 500ms linear infinite reverse") {
		t.Errorf("a negative period should play the glide in reverse:\n%s", out)
	}
	// translateDecl's spelling, with the space after the comma that the
	// keyframes rule in the head does not have.
	if strings.Contains(out, "translate:calc(var(--grmob-inline, 1)") {
		t.Errorf("a gliding node wrote its fixed translate, which the animation overrides on the web and the natives would apply:\n%s", out)
	}
}

// Nothing glides, so the export carries neither the glide keyframes nor, for
// a node that only spins, the direction rule.
func TestSpinAloneExportsNoGlideRules(t *testing.T) {
	out := ExportHTML(&core.Node{
		Type:  "Box",
		Props: map[string]any{},
		Style: &core.Style{Spin: 800},
	})
	if strings.Contains(out, core.GlideKeyframes) {
		t.Errorf("nothing glides, yet the export carries the glide keyframes:\n%s", out)
	}
	if strings.Contains(out, core.TranslateDirectionCSS) {
		t.Errorf("nothing translates, yet the export carries the direction rule:\n%s", out)
	}
}
