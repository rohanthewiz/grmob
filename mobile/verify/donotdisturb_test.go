package verify

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/rohanthewiz/grmob/core"
)

// core.SetDoNotDisturb's one real implementation is Kotlin, and nothing
// compiles the two together. The failures here are quiet in the worst
// direction: a misspelled "stop" is a phone that stays silent after the timer,
// and a misspelled "vibrate" is one that holds a call the user asked to hear.

var (
	kotlinDoNotDisturb = nativeFile("android", "app", "src", "main", "java", "com",
		"grmob", "app", "DoNotDisturb.kt")
	kotlinNotifications = nativeFile("android", "app", "src", "main", "java", "com",
		"grmob", "app", "Notifications.kt")
)

// The words on the wire, read from what Go sends rather than listed here, so a
// key added to the payload is one this test asks the shell about.
func TestDoNotDisturbSpellingsAgree(t *testing.T) {
	src := valuesIn(t, kotlinDoNotDisturb)

	words := map[string]bool{}
	core.SetSystemEventHandler(func(name string, data map[string]any) {
		words[name] = true
		for k, v := range data {
			words[k] = true
			if s, ok := v.(string); ok && k == "command" {
				words[s] = true
			}
		}
	})
	t.Cleanup(func() { core.SetSystemEventHandler(nil) })
	core.SetDoNotDisturb("any", time.Now().Add(time.Hour), core.DoNotDisturb{On: true})
	core.StopDoNotDisturb("any")

	for word := range words {
		in, file := src, kotlinDoNotDisturb
		if word == "do_not_disturb" {
			in, file = valuesIn(t, kotlinSystemEvents), kotlinSystemEvents
		}
		if !strings.Contains(in, `"`+word+`"`) {
			t.Errorf("%s never spells %q", file, word)
		}
	}
	if len(words) < 7 {
		t.Errorf("only %d words were sent: %v", len(words), words)
	}

	// The shell tests for the loud answer and treats anything else as the
	// quiet one, so there must be exactly the two, and it must spell the
	// right one of them.
	if got := core.DoNotDisturbAlerts(); len(got) != 2 {
		t.Errorf("core has %d alerts %q; DoNotDisturb.kt decides between two", len(got), got)
	}
	if want := `private const val VIBRATE = "` + string(core.DoNotDisturbVibrate) + `"`; !strings.Contains(src, want) {
		t.Errorf("%s: %s not found", kotlinDoNotDisturb, want)
	}
}

// What has to be wired for a session to start, to end on time with the app
// gone, and to survive a reboot. Each of these is one line whose absence no
// other test and no compiler would notice.
func TestDoNotDisturbIsWiredInAndEnds(t *testing.T) {
	for _, c := range []struct{ file, want, why string }{
		{kotlinSystemEvents, `"do_not_disturb" -> DoNotDisturb.handle(data)`,
			"the dispatch arm; without it Go's start and stop are dropped"},
		{kotlinSystemEvents, "DoNotDisturb.attach(appContext)",
			"without the context every command is ignored, and a session a force stop orphaned is never ended"},
		{kotlinPermissions, `if (app != null && kind == "do_not_disturb") return DoNotDisturb.accessStatus(app)`,
			"the status; an empty permission list with no arm reads as granted"},
		{kotlinPermissions, "openDoNotDisturbSettings(host)",
			"the request; there is no dialog for this one, only a Settings page"},
	} {
		if !strings.Contains(valuesIn(t, c.file), c.want) {
			t.Errorf("%s: %q not found — %s", c.file, c.want, c.why)
		}
	}

	raw, err := os.ReadFile(androidManifest)
	if err != nil {
		t.Fatal(err)
	}
	// Comments out, since the manifest explains each of these by name.
	manifest := regexp.MustCompile(`(?s)<!--.*?-->`).ReplaceAllString(string(raw), "")
	if !strings.Contains(manifest, `android:name="android.permission.ACCESS_NOTIFICATION_POLICY"`) {
		t.Error("the manifest does not declare ACCESS_NOTIFICATION_POLICY, so the app is not " +
			"on the Settings page where access is granted and permission.DoNotDisturb is unavailable")
	}
	if !regexp.MustCompile(`android:name="\.DoNotDisturbReceiver"\s+android:exported="false"`).MatchString(manifest) {
		t.Error("the manifest has no unexported .DoNotDisturbReceiver: undeclared, the alarm that " +
			"ends a session reaches nothing; exported, any app could send it")
	}

	// A notification due at the end of a session must find it over, and a
	// reboot must put it back or end it. Order matters in the first two.
	src := codeIn(t, kotlinNotifications)
	for _, order := range []struct{ first, then, why string }{
		{"DoNotDisturb.endIfDue(", "Notifications.postScheduled(context, intent)",
			"a timer's own banner would be posted while its Do Not Disturb still holds it silent"},
		{"DoNotDisturb.rearm(", "Notifications.rearm(context)",
			"after a reboot, a banner that came due would be posted before the session that also ran out had ended"},
	} {
		first, then := strings.Index(src, order.first), strings.Index(src, order.then)
		if first < 0 || then < 0 || first > then {
			t.Errorf("%s: %q must come before %q (found at %d and %d) — %s",
				kotlinNotifications, order.first, order.then, first, then, order.why)
		}
	}
}
