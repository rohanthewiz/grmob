package verify

import (
	"strings"
	"testing"
)

// A live-region Text is heard when its text changes on Compose (N-108).
//
// core.RoleStatus, RoleAlert and RoleLog map to Compose's liveRegion. TalkBack
// announced a live region whose content description changed, and said nothing
// when only a Text's text did. On the emulator a RoleStatus Text counting
// every 5s was silent for 32s, while the same Text with its words as its
// label announced every change. comps.Wizard's "Step N of M" line is such a
// Text, and on Android it is the only announcement of a step change (Compose
// cannot move TalkBack's focus to the new title). GrMobText now gives a
// live-region Text with no label of its own its content as its description.
// With that, the Wizard's line was heard at every step ("Step 3 of 3",
// "Step 1 of 3", "Step 2 of 3, optional").
func TestComposeLiveRegionTextAnnouncesItsChanges(t *testing.T) {
	code := codeIn(t, kotlinRenderer)
	for _, pin := range []struct{ code, why string }{
		{"node.style?.accessibilityRole in grMobLiveRoles &&",
			"a Text's live role must be read before its semantics are built"},
		{".then(if (live) Modifier.semantics { contentDescription = content } else Modifier)",
			"a live-region Text must carry its words as its description, or TalkBack does not hear them change"},
	} {
		if !strings.Contains(code, pin.code) {
			t.Errorf("%s: lacks %q — %s", kotlinRenderer, pin.code, pin.why)
		}
	}
	values := valuesIn(t, kotlinRenderer)
	if !strings.Contains(values, `internal val grMobLiveRoles = setOf("status", "alert", "log")`) {
		t.Errorf("%s: grMobLiveRoles no longer names the three live roles roleSemantics maps", kotlinRenderer)
	}
}

// A toast is read out as it appears, on every host (N-179).
//
// core.ShowToast crosses as a system event, and each host draws its own
// toast. Android's is an android.widget.Toast, which TalkBack reads by
// itself. The web's and iOS's are views the host draws, and nothing read
// them: N-114's probe found comps.Gallery's "Copied to clipboard" drawn in
// headless Chrome with no role and no live region, and iOS's UILabel was
// added to the window with no announcement. The web's layer is now a polite
// live region (and not role="status", which is atomic and would read a
// stacked toast with the one before it); its first toast waits for the
// region, pinned in wasm/verify's runtime_test.mjs. iOS posts a queued
// announcement, the web's "polite".
func TestAToastIsReadOutOnEveryHost(t *testing.T) {
	for _, pin := range []struct{ file, code, why string }{
		{nativeFile("android", "app", "src", "main", "java", "com", "grmob", "app", "SystemEvents.kt"),
			"Toast.makeText(context, message, duration).show()",
			"Android's own Toast is what TalkBack reads; a drawn view would need an announcement"},
		{nativeFile("wasm", "grmob-runtime.js"),
			`toastLayer.setAttribute("aria-live", "polite");`,
			"the toast layer must be a polite live region, or a screen reader never hears a toast"},
		{nativeFile("ios", "GrMob", "App", "SystemEvents.swift"),
			"notification: .announcement",
			"iOS draws the toast itself, so only an announcement makes VoiceOver say it"},
		{nativeFile("ios", "GrMob", "App", "SystemEvents.swift"),
			"[.accessibilitySpeechQueueAnnouncement: true]",
			"the announcement must queue behind the control's own speech, as the web's polite region does"},
	} {
		if !strings.Contains(valuesIn(t, pin.file), pin.code) {
			t.Errorf("%s: lacks %q — %s", pin.file, pin.code, pin.why)
		}
	}
	// role="status" is atomic: the layer must not carry it.
	if strings.Contains(valuesIn(t, nativeFile("wasm", "grmob-runtime.js")), `toastLayer.setAttribute("role"`) {
		t.Errorf("the web's toast layer has a role; a status role reads every stacked toast together")
	}
}

// A fade or a spin inside a named live region is not news (N-152). Compose
// reports a layer change on the nearest merging ancestor while a screen reader
// is on, and TalkBack answers a change in a live region by saying it again:
// "Loading the demo" came before every stop on lesson 4.15 while its Spinner
// turned, and "Ana is typing" on 4.34. The renderer clears the contents'
// semantics instead of merging them when all of them are hidden, so there is
// nothing for the report to land on. Measured on the API 36 emulator, both
// widgets, with the change and without.
func TestComposeLiveRegionIsNotRestatedByWhatMovesInsideIt(t *testing.T) {
	pinExprs(t, kotlinStyle, []struct{ expr, why string }{
		{`contentsHidden && gestures === Modifier`,
			"a tappable live region would lose its click action, which sits further in on the same node"},
		{`accessibilityLabel.isNotEmpty() && kind in grMobLiveRoles`,
			"clearing an unnamed node would silence what it holds, and only a live region is re-spoken"},
		{`m = if (sealed) m.clearAndSetSemantics(said)`,
			"merging makes this node the one every fade inside it is reported on"},
		{`else m.semantics(mergeDescendants = accessibilityLabel.isNotEmpty(), properties = said)`,
			"every other named node still gathers its contents"},
	})
	pinExprs(t, kotlinRenderer, []struct{ expr, why string }{
		{`children.all { it.style?.accessibilityHidden == true }`,
			"one visible child is something to read, and clearing would drop it"},
	})
	// Each container that can be a named status hands the fact over.
	for _, fun := range []string{"private fun GrMobRow(", "private fun GrMobColumn(", "private fun GrMobZStack("} {
		if !strings.Contains(valuesOf(t, kotlinRenderer, fun), "contentsHidden = node.contentsHidden()") {
			t.Errorf("%s: %s does not say whether its contents are hidden, so an animation "+
				"inside it is announced over and over", kotlinRenderer, fun)
		}
	}
}
