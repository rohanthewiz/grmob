package main

import (
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The create path may skip a style's empty values only while no empty value
// in styleFromGrMob's output can remove another one (N-139, plan P6a).
//
// applyStyle assigns styleFromGrMob's whole output on an update, because an
// update-style patch carries the whole new Style and a field back at zero
// must remove its declaration. On the one call createElement makes, the
// element has no inline declarations yet, so it assigns only the non-empty
// values: an empty string there can only remove what is not there. That is
// true of every key except a CSS shorthand and its longhands in the same
// object. An empty longhand after a non-empty shorthand removes that part of
// it (`overflow: hidden` then `overflow-x: ""` leaves overflow-y alone), and
// an empty shorthand after a non-empty longhand removes the longhand. On the
// total path those removals happen; on the skipping path they would not, and
// a node would be styled one way when built and another after its first
// update.
//
// Today the only shorthand family among the keys styleFromGrMob writes is
// overflow with overflowX and overflowY, and those two are written only by
// the TextGrid and Modal branches, each with a non-empty fallback. Checked in
// Chrome 158 over the 585 distinct styles the tutorial's 87 lessons create:
// both paths give the same cssText for every one. These pins keep the
// condition true as the function grows:
//
//   - no two keys it writes are a shorthand and one of its longhands, except
//     overflow's own pair;
//   - every assignment to overflowX or overflowY has a non-empty fallback;
//   - createElement asks for the skipping path, and applyStyle's skipping
//     path skips exactly the empty values.
//
// The shorthand table covers the families a style function plausibly writes;
// a key outside it is not checked, so a new shorthand belongs in it.
func TestTheCreatePathSkipsOnlyEmptiesThatRemoveNothing(t *testing.T) {
	src := runtimeSource(t)
	body := jsFunctionBody(t, src, "function styleFromGrMob(")

	keys := map[string]bool{}
	for _, m := range regexp.MustCompile(`\bout\.(\w+)\s*=[^=]`).FindAllStringSubmatch(body, -1) {
		keys[m[1]] = true
	}
	// edgeLogicalCSS's keys, merged in with Object.assign.
	for _, m := range regexp.MustCompile(`edgeLogicalCSS\("(\w+)"`).FindAllStringSubmatch(body, -1) {
		keys[m[1]+"Block"] = true
		keys[m[1]+"Inline"] = true
	}
	if !keys["overflow"] || !keys["fontSize"] || !keys["paddingBlock"] {
		t.Fatalf("styleFromGrMob's keys were not read (got %d); the census below would pass vacuously", len(keys))
	}

	sides := []string{"Top", "Right", "Bottom", "Left"}
	withSides := func(prefix, suffix string) []string {
		var out []string
		for _, s := range sides {
			out = append(out, prefix+s+suffix)
		}
		return out
	}
	shorthands := map[string][]string{
		"overflow":      {"overflowX", "overflowY", "overflowBlock", "overflowInline"},
		"padding":       append(withSides("padding", ""), "paddingBlock", "paddingInline"),
		"margin":        append(withSides("margin", ""), "marginBlock", "marginInline"),
		"paddingBlock":  {"paddingTop", "paddingBottom", "paddingBlockStart", "paddingBlockEnd"},
		"paddingInline": {"paddingLeft", "paddingRight", "paddingInlineStart", "paddingInlineEnd"},
		"marginBlock":   {"marginTop", "marginBottom", "marginBlockStart", "marginBlockEnd"},
		"marginInline":  {"marginLeft", "marginRight", "marginInlineStart", "marginInlineEnd"},
		"border": append(append(append([]string{"borderWidth", "borderStyle", "borderColor"},
			withSides("border", "")...), withSides("border", "Width")...), withSides("border", "Color")...),
		"borderWidth":    withSides("border", "Width"),
		"borderStyle":    withSides("border", "Style"),
		"borderColor":    withSides("border", "Color"),
		"borderRadius":   {"borderTopLeftRadius", "borderTopRightRadius", "borderBottomLeftRadius", "borderBottomRightRadius"},
		"flex":           {"flexGrow", "flexShrink", "flexBasis"},
		"flexFlow":       {"flexDirection", "flexWrap"},
		"gap":            {"rowGap", "columnGap"},
		"inset":          {"top", "right", "bottom", "left"},
		"background":     {"backgroundColor", "backgroundImage", "backgroundSize", "backgroundPosition", "backgroundRepeat", "backgroundClip"},
		"font":           {"fontSize", "fontWeight", "fontFamily", "fontStyle", "lineHeight"},
		"transition":     {"transitionProperty", "transitionDuration", "transitionTimingFunction", "transitionDelay"},
		"animation":      {"animationName", "animationDuration", "animationTimingFunction", "animationIterationCount", "animationDelay"},
		"outline":        {"outlineWidth", "outlineStyle", "outlineColor"},
		"textDecoration": {"textDecorationLine", "textDecorationColor", "textDecorationStyle"},
		"placeItems":     {"alignItems", "justifyItems"},
		"placeContent":   {"alignContent", "justifyContent"},
		"placeSelf":      {"alignSelf", "justifySelf"},
	}
	allowed := map[string]bool{"overflow>overflowX": true, "overflow>overflowY": true}
	var clashes []string
	for s, longs := range shorthands {
		if !keys[s] {
			continue
		}
		for _, l := range longs {
			if keys[l] && !allowed[s+">"+l] {
				clashes = append(clashes, s+" and "+l)
			}
		}
	}
	sort.Strings(clashes)
	if len(clashes) > 0 {
		t.Errorf("styleFromGrMob writes a shorthand and its longhand: %s. An empty one of the pair "+
			"removes part of the other on the total path, and the create path skips empties, so a "+
			"new node would be styled differently from an updated one. Write the empty one "+
			"non-empty, or assign the pair in full in applyStyle's created branch", strings.Join(clashes, ", "))
	}

	// overflow's own pair: every assignment has a non-empty fallback.
	for _, m := range regexp.MustCompile(`\bout\.(overflow[XY])\s*=[^=][^;]*;`).FindAllStringSubmatch(body, -1) {
		if !regexp.MustCompile(`\|\|\s*"[^"]+"\s*;$`).MatchString(m[0]) {
			t.Errorf("styleFromGrMob assigns %s without a non-empty fallback (%q). Empty after a "+
				"non-empty overflow, it removes that axis on the total path and not on the create "+
				"path, which skips empties", m[1], strings.TrimSpace(m[0]))
		}
	}

	// The two ends of the path.
	if !strings.Contains(src, "applyStyle(el, node.Style || {}, node.Type, true);") {
		t.Errorf("createElement no longer asks applyStyle for the create path")
	}
	apply := jsFunctionBody(t, src, "function applyStyle(")
	if !strings.Contains(apply, "if (css[k]) el.style[k] = css[k];") ||
		!strings.Contains(apply, "Object.assign(el.style, css);") {
		t.Errorf("applyStyle no longer skips exactly the empty values when created and assigns " +
			"everything otherwise")
	}
}

// jsFunctionBody returns the text of the runtime function declared at decl,
// up to the next function declared at the same four-space indent. The
// runtime's functions all sit at that indent inside its one closure, so the
// next one ends this one.
func jsFunctionBody(t *testing.T, src, decl string) string {
	t.Helper()
	i := strings.Index(src, "    "+decl)
	if i < 0 {
		t.Fatalf("%q is not declared in the runtime", decl)
	}
	body, _, _ := strings.Cut(src[i+len(decl)+4:], "\n    function ")
	return body
}

// The five ancestor passes at the end of a patch batch share one climb
// (N-139, plan P6b).
//
// Tab views, overlays, end reached, start reached and maps each act on
// elements at or above the ones a batch touched. Each used to climb from
// every touched element to the root with a done set of its own, so a theme
// flip, which touches every element, paid five root walks per element.
// touchedAncestry climbs once and stops at the first element already met,
// since everything above it was met by the climb that found it, and lists the
// elements in first-discovery order, which is the order each pass acted in.
// Measured in Chrome 158 on a 4,180-element tree with every element touched:
// the same 1,651 elements acted on in the same order, 20.0 ms of walking per
// batch before and 1.5 ms after.
//
// The pins: the climb stops at a met element, the five passes take its list,
// and syncTouchedComposites keeps its own walk (it also walks down from each
// touched element, interleaved with the climb).
func TestTheAncestorPassesShareOneClimb(t *testing.T) {
	src := runtimeSource(t)
	climb := jsFunctionBody(t, src, "function touchedAncestry(")
	if !strings.Contains(climb, "for (let el = start; el && !seen.has(el); el = el.parentNode) {") {
		t.Errorf("touchedAncestry no longer stops at an element already met; every touched element " +
			"would climb to the root again")
	}
	if !strings.Contains(src, "const ancestry = touchedAncestry(touched);") {
		t.Errorf("the patch path no longer computes the shared climb")
	}
	for _, pass := range []string{
		"syncTouchedTabViews", "syncTouchedOverlays", "syncTouchedEndReached",
		"syncTouchedStartReached", "syncTouchedMaps",
	} {
		if !strings.Contains(src, pass+"(ancestry);") {
			t.Errorf("%s is no longer handed the shared climb", pass)
		}
		if body := jsFunctionBody(t, src, "function "+pass+"("); strings.Contains(body, "parentNode") {
			t.Errorf("%s climbs on its own again", pass)
		}
	}
	if !strings.Contains(src, "syncTouchedComposites(touched);") {
		t.Errorf("syncTouchedComposites must keep the touched list: it walks down from each element too")
	}
}
