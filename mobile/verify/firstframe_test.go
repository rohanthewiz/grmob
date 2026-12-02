package verify

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Android's held first frame, and the cap on it (N-169).
//
// MainActivity.holdFirstFrame keeps the starting window up on a cold launch
// until the runtime's first tree has landed, so the window never draws an
// empty frame between the starting window and the app. A window that has
// not drawn has no input focus, though, and Android answers a key that
// waits 5 s for a focused window with an ANR:
//
//	launch ── onCreate ── hold … ─────────────── tree lands ── draw, focus
//	                 Back pressed here ┘ waits ────── 5 s ──► ANR dialog
//
// Reproduced on the API 36 emulator with the first render slowed to 7 s:
// Back or Tab 1.5 s into the launch raised "Input dispatching timed out
// (Application does not have a focused window)". So the hold also ends at a
// deadline, below the 5 s timeout, and these pins keep both halves: the
// deadline is read in onPreDraw, and the cap is short enough to matter.
func TestAndroidFirstFrameHoldEndsBeforeTheKeyDispatchTimeout(t *testing.T) {
	activity := nativeFile("android", "app", "src", "main", "java", "com", "grmob",
		"app", "MainActivity.kt")

	hold := codeOf(t, activity, "private fun holdFirstFrame(")
	for _, pin := range []struct{ expr, why string }{
		{"if (runtime.mounted) return",
			"a recreation finds the tree mounted and must hold nothing"},
		{"val until = SystemClock.uptimeMillis() + FIRST_FRAME_HOLD_MAX_MS",
			"the deadline is taken when the hold starts, on the uptime clock"},
	} {
		if !strings.Contains(hold, pin.expr) {
			t.Errorf("%s: holdFirstFrame has lost %q — %s", activity, pin.expr, pin.why)
		}
	}
	// The listener's own body: the declaration cut above stops at its fun.
	preDraw := codeOf(t, activity, "override fun onPreDraw(): Boolean {")
	for _, pin := range []struct{ expr, why string }{
		{"if (!runtime.mounted && SystemClock.uptimeMillis() < until) return false",
			"a draw is cancelled only while the tree is missing AND the deadline is ahead; " +
				"without the deadline a slow first render plus one key press is an ANR"},
		{"content.viewTreeObserver.removeOnPreDrawListener(this)",
			"once the hold ends it must stop being asked"},
	} {
		if !strings.Contains(preDraw, pin.expr) {
			t.Errorf("%s: holdFirstFrame's onPreDraw has lost %q — %s", activity, pin.expr, pin.why)
		}
	}

	// The cap itself, read as a number: at or above 5 s it no longer
	// prevents anything, since the key that arrived first would already
	// have timed out.
	src := valuesIn(t, activity)
	m := regexp.MustCompile(`const val FIRST_FRAME_HOLD_MAX_MS = ([0-9_]+)L`).FindStringSubmatch(src)
	if m == nil {
		t.Fatalf("%s: no `const val FIRST_FRAME_HOLD_MAX_MS = …L`", activity)
	}
	ms, err := strconv.Atoi(strings.ReplaceAll(m[1], "_", ""))
	if err != nil {
		t.Fatalf("%s: FIRST_FRAME_HOLD_MAX_MS %q: %v", activity, m[1], err)
	}
	const keyDispatchTimeoutMs = 5000
	if ms <= 0 || ms >= keyDispatchTimeoutMs {
		t.Errorf("%s: FIRST_FRAME_HOLD_MAX_MS is %d ms; it must be above 0 and below Android's "+
			"%d ms key-dispatch timeout, or a key pressed at launch can still ANR",
			activity, ms, keyDispatchTimeoutMs)
	}
}
