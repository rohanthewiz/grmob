package main

import (
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/rohanthewiz/grmob/htmlout"
)

// The set of node types whose children are drawn on top of one another.
//
// Go is the authority (overlayTypes in htmlout/stack.go) and the runtime
// restates it, so the two are compared here rather than remembered — the same
// treatment the tag, input-type, generic-tag, stack-axis and border-reset
// tables get. Drift in either direction is silent and total: the layers of one
// overlay stack down the page on one web target and lie on top of each other
// on the other, and nothing errors on either side.
//
// Parsed with a regexp rather than through parseRuntimeTable, which reads
// key/value object literals; this one is a flat array of strings, as
// BORDER_RESET_TYPES is.
func TestRuntimeOverlayTypesMatchGo(t *testing.T) {
	src := runtimeSource(t)

	m := regexp.MustCompile(`const OVERLAY_TYPES = new Set\(\[([^\]]*)\]\);`).FindStringSubmatch(src)
	if m == nil {
		t.Fatalf("grmob-runtime.js: no `const OVERLAY_TYPES = new Set([...])` found — if it was " +
			"renamed or spread over several lines, update this test rather than deleting it")
	}
	var got []string
	for _, q := range regexp.MustCompile(`"([^"]*)"`).FindAllStringSubmatch(m[1], -1) {
		got = append(got, q[1])
	}
	sort.Strings(got)

	want := htmlout.OverlayTypes()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("OVERLAY_TYPES is %v; htmlout.OverlayTypes() is %v — a node type overlays its "+
			"children on one web target and stacks them on the other", got, want)
	}
}

// The cell itself, which is the other half of the same contract and lives in a
// second constant because the two renderers write it in different places: an
// inline declaration list here, a CSSOM property there.
//
// Compared as the *value* rather than the whole declaration, since Go writes
// "grid-area:1/1" into a style attribute and the runtime assigns "1/1" to
// element.style.gridArea. A mismatch would put the layers of one stack in
// different cells on the two targets, which is a grid of layers on one and a
// pile on the other.
func TestRuntimeOverlayChildAreaMatchesGo(t *testing.T) {
	src := runtimeSource(t)

	m := regexp.MustCompile(`const OVERLAY_CHILD_AREA = "([^"]*)";`).FindStringSubmatch(src)
	if m == nil {
		t.Fatal("grmob-runtime.js: no `const OVERLAY_CHILD_AREA = \"...\"` found")
	}
	want := strings.TrimPrefix(htmlout.OverlayChildDecl, "grid-area:")
	if want == htmlout.OverlayChildDecl {
		t.Fatalf("htmlout.OverlayChildDecl is %q, which no longer names grid-area; this "+
			"comparison cannot strip a property it cannot find", htmlout.OverlayChildDecl)
	}
	if m[1] != want {
		t.Errorf("OVERLAY_CHILD_AREA is %q; htmlout places layers in %q", m[1], want)
	}
}

// Where each layer sits inside that cell: core.StackAlignment -> the CSS
// placement pair.
//
// Go states it once (stackPlacements in htmlout/stack.go) as a declaration
// list, and the runtime restates it as a [justify-self, align-self] pair
// because the two write CSS through different doors — a style attribute there,
// two CSSOM properties here. So the comparison normalises Go's side into the
// same pair rather than comparing strings, which is the same shape
// TestRuntimeOverlayChildAreaMatchesGo's TrimPrefix has and for the same
// reason.
//
// Drift here is silent and one-sided: a placement missing from the runtime's
// table falls back to the centre, so a layer asking for the top-left corner
// sits in the middle in the live app and in the corner in an exported page,
// with nothing failing on either.
func TestRuntimeStackPlacementsMatchGo(t *testing.T) {
	src := runtimeSource(t)

	m := regexp.MustCompile(`(?s)const STACK_PLACEMENTS = \{(.*?)\};`).FindStringSubmatch(src)
	if m == nil {
		t.Fatal("grmob-runtime.js: no `const STACK_PLACEMENTS = { ... };` found — if it was " +
			"renamed or reshaped, update this test rather than deleting it")
	}
	got := map[string]string{}
	entry := regexp.MustCompile(`"([^"]*)":\s*\["([^"]*)",\s*"([^"]*)"\]`)
	for _, e := range entry.FindAllStringSubmatch(m[1], -1) {
		got[e[1]] = "justify-self:" + e[2] + "; align-self:" + e[3]
	}

	want := htmlout.StackPlacements()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("STACK_PLACEMENTS is\n  %v\nhtmlout.StackPlacements() is\n  %v", got, want)
	}
}

// The pair is written on every layer of every overlay, centre included.
//
// Totality is the load-bearing half and it is not visible from the table
// comparison: a pass that wrote a placement only when the layer asked for one
// would leave a layer that *lost* its StackAlign wherever it last was, and
// would leave an unplaced layer at the mercy of its own Style.AlignSelf —
// which is a flexbox property a grid item honours, and which core.ZStack's
// alignment contract says nothing may move a layer by.
func TestRuntimePlacesEveryLayerIncludingTheUnaligned(t *testing.T) {
	src := runtimeSource(t)
	for _, expr := range []string{
		// The read: off the dataset, so the *stack* imposes the placement and
		// no node writes justify-self/align-self for itself.
		`STACK_PLACEMENTS[child.dataset.stackAlign || ""]`,
		// The fallback, which is what makes the lookup total.
		`|| STACK_PLACEMENTS[""];`,
		// Both properties, unconditionally.
		"child.style.justifySelf = place[0];",
		"child.style.alignSelf = place[1];",
		// And the other end: the field reaching the element at all.
		"el.dataset.stackAlign = style.StackAlign;",
		"delete el.dataset.stackAlign;",
	} {
		if !strings.Contains(src, expr) {
			t.Errorf("grmob-runtime.js: missing %q — a core.StackAlign does not survive to "+
				"the live DOM the way it does to an exported page", expr)
		}
	}
}

// The runtime must consult the set in styleFromGrMob's *first* branch, ahead
// of the flex test.
//
// Both facts matter and neither is visible from the table comparison above.
// Placing the overlay arm after the flex test would let a stack carrying a Gap
// or an AlignItems be promoted to a flex container and stop overlaying
// altogether — the loss of the whole node type, caused by a prop that is
// merely inert on an overlay. And an overlay branch that did not also clear
// flexDirection would break the function's totality rule, leaving the
// direction the box last had.
func TestRuntimeResolvesTheOverlayBeforeTheFlexTest(t *testing.T) {
	src := runtimeSource(t)

	overlay := strings.Index(src, `const overlay = OVERLAY_TYPES.has(nodeType);`)
	if overlay < 0 {
		t.Fatal("grmob-runtime.js: styleFromGrMob does not read OVERLAY_TYPES at all — a ZStack " +
			"renders as an ordinary block-flow div in the live app")
	}
	flex := strings.Index(src, `} else if (style.Gap || style.RowGap`)
	if flex < 0 {
		t.Fatal("grmob-runtime.js: the flex promotion test is no longer the arm after the " +
			"overlay one; update this test rather than deleting it")
	}
	if overlay > flex {
		t.Error("grmob-runtime.js: the overlay is resolved after the flex test, so a ZStack " +
			"carrying a Gap becomes a flex container and stops overlaying")
	}
	// The centring, which is the alignment contract core.ZStack documents, and
	// the two totality clears beside it.
	for _, expr := range []string{
		`out.alignItems = overlay ? "center" : (alignItems || "");`,
		`out.justifyItems = overlay ? "center" : "";`,
	} {
		if !strings.Contains(src, expr) {
			t.Errorf("grmob-runtime.js: styleFromGrMob is missing %q", expr)
		}
	}
}

// The layers are stamped by a pass over the container's children, and the pass
// has to run on the patch path too.
//
// The initial render is the easy half. An "add" patch lands a brand new layer
// under a ZStack that was not itself touched, so a runtime that stamped only
// at creation would place every layer of a stack except the ones that appeared
// later — and a layer with no cell is auto-placed into its own implicit grid
// row, i.e. below the stack instead of on it.
func TestRuntimeStampsOverlayLayersOnBothPaths(t *testing.T) {
	src := runtimeSource(t)
	for _, expr := range []string{
		"child.style.gridArea = OVERLAY_CHILD_AREA;", // the pass itself
		"syncOverlay(el);",                           // the initial render
		"syncTouchedOverlays(ancestry);",             // the patch path (P6b's shared climb)
	} {
		if !strings.Contains(src, expr) {
			t.Errorf("grmob-runtime.js: missing %q — an overlay's layers are not all placed "+
				"in its cell", expr)
		}
	}
}

// The set of grouping node types the runtime draws with no box.
//
// Go is the authority (transparentTypes in htmlout/tag.go): htmlout emits no
// element for these, and both natives inline their children. The runtime has
// to keep an element for each (positional patch addressing), so it marks them
// `display: contents` instead, and this set is what it keys that on. A type
// missing here would box its children on the live web page alone, which is
// how a comps.Screen{Fill: true} under core.WithTheme collapsed to its content
// height in the browser while it filled the window everywhere else.
//
// Here beside the overlay test because both read a flat Set literal the same
// way.
func TestRuntimeTransparentTypesMatchGo(t *testing.T) {
	src := runtimeSource(t)

	m := regexp.MustCompile(`const TRANSPARENT_TYPES = new Set\(\[([^\]]*)\]\);`).FindStringSubmatch(src)
	if m == nil {
		t.Fatalf("grmob-runtime.js: no `const TRANSPARENT_TYPES = new Set([...])` found — if it was " +
			"renamed or spread over several lines, update this test rather than deleting it")
	}
	var got []string
	for _, q := range regexp.MustCompile(`"([^"]*)"`).FindAllStringSubmatch(m[1], -1) {
		got = append(got, q[1])
	}
	sort.Strings(got)

	want := htmlout.TransparentTypes()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TRANSPARENT_TYPES is %v; htmlout.TransparentTypes() is %v — a grouping node draws "+
			"a box on the live page and none in the export", got, want)
	}
	if !strings.Contains(src, `if (TRANSPARENT_TYPES.has(nodeType) && out.display !== "none") {`) {
		t.Error("grmob-runtime.js: styleFromGrMob no longer reads TRANSPARENT_TYPES — the set is " +
			"stated but nothing gives those nodes display: contents")
	}
}
