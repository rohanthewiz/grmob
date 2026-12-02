package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/rohanthewiz/grmob/core"
	"github.com/rohanthewiz/grmob/htmlout"
)

// Shared machinery for the tests that pin the WASM runtime's lookup tables to
// their Go authorities (inputtype_test.go, tagtype_test.go).
//
// Two tables live twice by necessity — once in Go, once in JavaScript, because
// the runtime builds elements in the browser and cannot call into Go to ask.
// Two copies of one rule drift silently, which is exactly how the Checkbox gap
// survived, so these tests read the runtime's copies out of its source and
// compare them with Go's.
//
// They parse rather than execute. A Go test that needed Node to run would stop
// running for anyone who has only Go, and both tables are flat object literals
// with no computation in them, so text is enough. That is the whole point:
// `go test ./...` reaches these checks, unlike run.sh, which a human has to
// remember.

// The shape all three runtime lookups are written in, and which the parse
// below requires:
//
//	function <name>(<param>) {
//	    return {
//	        Key: "value",
//	        ...
//	    }[<param>] || "<fallback>";
//	}
//
// The subscript is checked against the function's own parameter name, read off
// the signature, rather than against a fixed "type" — objectFitFor calls its
// argument "mode", and forcing all three to agree on one name would be making
// the runtime read worse to suit its test. Checking it at all is what proves
// the braces the parse found are the lookup table and not some later object
// literal in the same function.
//
// This is a constraint on how those functions may be rewritten, and it is
// written down in grmob-runtime.js beside each of them. Every violation of it
// is a named fatal below rather than a short map, so a rewrite lands as a
// failure that says what happened.
var jsPair = regexp.MustCompile(`(\w+)\s*:\s*"([^"]*)"`)

// runtimeSource reads the real runtime the browser loads, from the path
// load.mjs uses. A missing or unreadable file fails loudly rather than
// yielding an empty string that every assertion would then "pass" against.
func runtimeSource(t *testing.T) string {
	t.Helper()
	path := filepath.Join("..", "grmob-runtime.js")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(src)
}

// The runtime's SPIN_KEYFRAMES is core.SpinKeyframes, restated. It is the one
// string both web targets must agree on for a spin to move at all: a name that
// differs by a character leaves every spinning node on the page standing still
// with valid CSS, and a rule on `transform` instead of `rotate` would make a
// spin overwrite core.Rotate on the live page only.
func TestRuntimeSpinKeyframesMatchCore(t *testing.T) {
	want := `const SPIN_KEYFRAMES = "` + core.SpinKeyframes + `";`
	if !strings.Contains(runtimeSource(t), want) {
		t.Errorf("grmob-runtime.js: no %s — the live page's spin rule has drifted "+
			"from core.SpinKeyframes, which htmlout writes into exports", want)
	}
}

// The runtime's GLIDE_KEYFRAMES is core.GlideKeyframes, restated. The same
// stakes as the spin rule — a name off by a character leaves a tape standing
// still with valid CSS — plus the reduced-motion twin inside it: a runtime that
// dropped the second declaration would glide for a reader who asked it not to,
// while the export stood still.
func TestRuntimeGlideKeyframesMatchCore(t *testing.T) {
	want := `const GLIDE_KEYFRAMES = "` + core.GlideKeyframes + `";`
	if !strings.Contains(runtimeSource(t), want) {
		t.Errorf("grmob-runtime.js: no %s — the live page's glide rule has drifted "+
			"from core.GlideKeyframes, which htmlout writes into exports", want)
	}
}

// The runtime's REDUCED_MOTION_CSS is core.ReducedMotionCSS, restated. A drift
// here fails silently in the other direction from a spin: nothing stops moving,
// the rule just never matches, and a reader who asked for reduced motion gets
// every slide and resize anyway on the live page while the export honours it.
func TestRuntimeReducedMotionRuleMatchesCore(t *testing.T) {
	want := "const REDUCED_MOTION_CSS = `" + core.ReducedMotionCSS + "`;"
	if !strings.Contains(runtimeSource(t), want) {
		t.Errorf("grmob-runtime.js: no %s — the live page's reduced-motion rule has "+
			"drifted from core.ReducedMotionCSS, which htmlout writes into exports", want)
	}
}

// The runtime's TRANSLATE_DIRECTION_CSS is core.TranslateDirectionCSS, restated.
// A drift turns core.Translate physical on the live page only: a leading
// drawer in an RTL document would hide off the wrong edge and slide across the
// screen to open.
func TestRuntimeTranslateDirectionRuleMatchesCore(t *testing.T) {
	want := `const TRANSLATE_DIRECTION_CSS = "` + core.TranslateDirectionCSS + `";`
	if !strings.Contains(runtimeSource(t), want) {
		t.Errorf("grmob-runtime.js: no %s — the live page's direction rule has "+
			"drifted from core.TranslateDirectionCSS, which htmlout writes into exports", want)
	}
}

// The runtime's MIRROR_TRANSFORM is htmlout.MirrorTransform, restated. A drift
// turns core.MirrorsRTL into something else on the live page only: a
// disclosure chevron that points right in an exported Arabic document and
// left, or nowhere, in the same page served live.
func TestRuntimeMirrorTransformMatchesHTMLOut(t *testing.T) {
	want := `const MIRROR_TRANSFORM = "` + htmlout.MirrorTransform + `";`
	if !strings.Contains(runtimeSource(t), want) {
		t.Errorf("grmob-runtime.js: no %s — the live page's reflection has "+
			"drifted from htmlout.MirrorTransform, which the exporter writes", want)
	}
}

// The runtime's TURN_HEAD is htmlout.TurnTransform up to its angle, restated:
// the perspective and the opening of the turn. A drift flattens or deepens
// core.RotateY on the live page only, or turns it physical under RTL, while
// an export of the same tree draws it as the natives do.
func TestRuntimeTurnTransformMatchesHTMLOut(t *testing.T) {
	head, ok := strings.CutSuffix(htmlout.TurnTransform(7), "7deg))")
	if !ok {
		t.Fatalf("htmlout.TurnTransform(7) = %q no longer ends in the angle; "+
			"update this pin with it", htmlout.TurnTransform(7))
	}
	want := `const TURN_HEAD = "` + head + `";`
	if !strings.Contains(runtimeSource(t), want) {
		t.Errorf("grmob-runtime.js: no %s — the live page's turn has drifted "+
			"from htmlout.TurnTransform, which the exporter writes", want)
	}
}

// parseRuntimeTable lifts the object literal out of the named runtime lookup
// and returns it as a map, having first proved that it found the right braces:
// the literal must be followed by the `[type] || "<fallback>"` that makes it a
// lookup, with the fallback the caller expects.
//
// Every step fails the test rather than returning a short map, for the reason
// the replay harness grew a control mutant: a check that reads nothing must not
// be able to read as a pass. A rename or a rewrite of one of these functions is
// meant to land here as a failure that names it, not as an empty comparison
// that agrees with everything.
//
// Folding the fallback check in here rather than leaving it to a separate test
// is what makes the parse total: the fallback carries the half of each contract
// that lives outside the table — "" is what leaves a <textarea> with no type
// attribute at all, "div" is what an unknown node type becomes — and a table
// comparison alone would pass a runtime whose default had drifted.
func parseRuntimeTable(t *testing.T, src, funcName, fallback string) map[string]string {
	t.Helper()

	start := regexp.MustCompile(`function\s+` + regexp.QuoteMeta(funcName) + `\s*\(\s*(\w+)\s*\)\s*\{`)
	loc := start.FindStringSubmatchIndex(src)
	if loc == nil {
		t.Fatalf("grmob-runtime.js: no %s function taking a single named argument found — "+
			"if it was renamed or its signature changed, update this test", funcName)
	}
	param := src[loc[2]:loc[3]] // the argument the lookup must be subscripted by
	body := src[loc[1]:]

	open := strings.Index(body, "{")
	if open < 0 {
		t.Fatalf("grmob-runtime.js: %s has no object literal", funcName)
	}
	// The literals are flat (no nested braces), so the first closing brace ends
	// the table. The lookup that must follow is what proves this brace pair is
	// the table and not some later construct.
	end := strings.Index(body[open:], "}")
	if end < 0 {
		t.Fatalf("grmob-runtime.js: %s's object literal is unterminated", funcName)
	}
	end += open

	wantTail := "[" + param + `] || "` + fallback + `";`
	if got := strings.TrimSpace(body[end+1:]); !strings.HasPrefix(got, wantTail) {
		t.Fatalf("grmob-runtime.js: %s's table is not followed by %s\n  found: %.40s...",
			funcName, wantTail, got)
	}

	table := map[string]string{}
	for _, m := range jsPair.FindAllStringSubmatch(body[open:end], -1) {
		table[m[1]] = m[2]
	}
	if len(table) == 0 {
		t.Fatalf("grmob-runtime.js: %s's table parsed as empty", funcName)
	}
	return table
}
