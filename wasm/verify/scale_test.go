package main

import (
	"os"
	"regexp"
	"strconv"
	"testing"

	"github.com/rohanthewiz/grmob/core"
)

// core.ScaleNone, held to the three places outside Go that spell it.
//
// Scale is the third core.Style number whose CSS initial value is not zero,
// after FlexShrink and Opacity, so a scale of zero crosses the wire as -1 and
// each runtime needs one rule to read it (opacity_test.go argues the shape of
// this test):
//
//	wasm/grmob-runtime.js     styleFromGrMob, which writes scale(0)
//	android/.../GrMobStyle.kt scaleOf, resolved at parse
//	ios/.../GrMobStyle.swift  scaleFactor, read by grMobBox into GrMobTurn
//
// Each native pattern spans the unset arm too: an unset Scale must read as 1,
// and a runtime that defaulted it to the zero it is stored as would shrink
// every node in every tree to nothing.

var runtimeScaleSentinel = regexp.MustCompile(`style\.Scale === (-?\d+)\) transforms\.push\("scale\(0\)"\)`)

var kotlinScaleSentinel = regexp.MustCompile(
	`(?s)fun scaleOf\(scale: Float\): Float = when \{\s*scale == 0f \|\| !scale\.isFinite\(\) -> 1f\s*scale < (-?\d+)f -> 0f`)

var swiftScaleSentinel = regexp.MustCompile(
	`(?s)if scale == 0 \|\| !scale\.isFinite \{ return 1 \}\s*if scale < (-?\d+) \{ return 0 \}`)

func TestTheScaleSentinelIsReadEverywhere(t *testing.T) {
	for _, c := range []struct {
		file, want string
		re         *regexp.Regexp
		what       string
	}{
		// The runtime compares with the sentinel itself.
		{"../grmob-runtime.js", strconv.Itoa(core.ScaleNone), runtimeScaleSentinel,
			"this is the only place the live runtime knows that a scale of zero is " +
				"not a zero; the wrong number writes scale(-1), a box turned half round"},
		// The natives read every negative as zero, ScaleFactor's rule, so the
		// boundary they compare against is 0, below which the sentinel lies.
		{"../../android/app/src/main/java/com/grmob/runtime/GrMobStyle.kt", "0", kotlinScaleSentinel,
			"scaleOf is the whole of what the Compose runtime knows about the sentinel"},
		{"../../ios/GrMob/Runtime/GrMobStyle.swift", "0", swiftScaleSentinel,
			"scaleFactor is what grMobBox hands GrMobTurn, and its unset arm keeps " +
				"every node that never mentioned Scale drawn at its size"},
	} {
		raw, err := os.ReadFile(c.file)
		if err != nil {
			t.Fatalf("reading %s: %v", c.file, err)
		}
		m := c.re.FindStringSubmatch(string(raw))
		if m == nil {
			t.Errorf("%s no longer reads the scale sentinel where this test looks for "+
				"it (%s).\n\n%s", c.file, c.re, c.what)
			continue
		}
		if m[1] != c.want {
			t.Errorf("%s compares the scale against %s; want %s.\n\n%s", c.file, m[1], c.want, c.what)
		}
	}
	if core.ScaleNone >= 0 {
		t.Errorf("core.ScaleNone is %d; the natives read it as zero only because it is "+
			"negative", core.ScaleNone)
	}
}
