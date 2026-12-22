package comps

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rohanthewiz/grmob/core"
	"github.com/rohanthewiz/grmob/grmobtest"
	"github.com/rohanthewiz/grmob/permission"
	"github.com/rohanthewiz/grmob/timer"
)

func buttonLabelled(label string) func(*core.Node) bool {
	return func(n *core.Node) bool { return n.Type == "Button" && n.Props["label"] == label }
}

// buttonLabels lists the drawn buttons in order. The Do Not Disturb choices are
// buttons too, so its callers hide that section.
func buttonLabels(n *core.Node) []string {
	var out []string
	var walk func(*core.Node)
	walk = func(n *core.Node) {
		if n.Type == "Button" {
			out = append(out, n.Props["label"].(string))
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(n)
	return out
}

// A whole run by its buttons, in one app: each tap reports the timer that
// replaces this one, and the screen follows.
func TestTimerRunsFromItsButtons(t *testing.T) {
	core.SetDebugMode(true)
	t.Cleanup(func() { core.SetDebugMode(false) })
	grmobtest.WithFakeClock(t, func(t *testing.T) {
		var last timer.Timer
		app := grmobtest.New(t, func(ctx *core.Context) core.View {
			st := core.NewState(ctx, timer.Timer{Label: "Tea", Length: 4 * time.Minute})
			last = st.Get()
			return Timer{Timer: st.Get(), OnChange: st.Set, HideDoNotDisturb: true}
		})
		shows := func(when, digits string, buttons ...string) {
			t.Helper()
			tree := app.Tree()
			if digits != "" && !app.HasText(digits) {
				t.Errorf("%s: no %q on screen:\n%s", when, digits, dumpText(tree))
			}
			if got := buttonLabels(tree); !slices.Equal(got, buttons) {
				t.Errorf("%s: buttons %q, want %q", when, got, buttons)
			}
		}
		presets := []string{"1 min", "5 min", "10 min", "15 min", "30 min", "1 hr", "Start"}
		shows("idle", "Tea", presets...)

		app.Tap("5 min")
		app.Tap("Start")
		shows("started", "5:00", "Pause", "+1 min", "Cancel")
		time.Sleep(61 * time.Second)
		shows("a minute in", "3:59", "Pause", "+1 min", "Cancel")

		app.Tap("Pause")
		time.Sleep(time.Hour)
		shows("paused an hour", "3:59", "Resume", "+1 min", "Cancel")

		app.Tap("+1 min")
		app.Tap("Resume")
		time.Sleep(time.Second)
		shows("resumed", "4:58", "Pause", "+1 min", "Cancel")
		if last.Length != 5*time.Minute {
			t.Errorf("+1 min changed the length to %v", last.Length)
		}

		app.Tap("Cancel")
		shows("cancelled", "", presets...)
		if !last.Idle() {
			t.Errorf("after Cancel: %+v", last)
		}
		app.NoConcerns()
	})
}

// The three pickers set one unit each and leave the other two.
func TestTimerLengthPickers(t *testing.T) {
	start := time.Hour + 30*time.Minute + 15*time.Second
	for name, c := range map[string]struct {
		pick string
		want time.Duration
	}{
		"Hours":   {"0", 30*time.Minute + 15*time.Second},
		"Minutes": {"5", time.Hour + 5*time.Minute + 15*time.Second},
		"Seconds": {"59", time.Hour + 30*time.Minute + 59*time.Second},
	} {
		var got []timer.Timer
		ctx, n := renderDebug(t, Timer{Timer: timer.Timer{Length: start}, OnChange: func(t timer.Timer) { got = append(got, t) }})
		sel := findFirst(n, named(name))
		id, _ := sel.Props["onChange"].(string)
		ctx.TriggerTextCallback(id, sel.Props["value"].(string)) // what it already shows
		if len(got) != 0 {
			t.Errorf("%s: re-picking the current option reported %+v", name, got)
		}
		ctx.TriggerTextCallback(id, c.pick)
		if len(got) != 1 || got[0].Length != c.want {
			t.Errorf("%s = %s: got %+v, want a length of %v", name, c.pick, got, c.want)
		}
	}
}

// A length past the end of the hour list is offered as it is.
func TestTimerShowsALengthItsListDoesNotReach(t *testing.T) {
	opts := unitOptions(30, 24, "hr")
	if len(opts) != 25 || opts[24] != core.Option("30", "30 hr") {
		t.Errorf("options end %+v of %d", opts[len(opts)-1], len(opts))
	}
	if got := len(unitOptions(23, 24, "hr")); got != 24 {
		t.Errorf("%d options for a value on the list", got)
	}
}

func TestTimerConfiguration(t *testing.T) {
	noop := func(timer.Timer) {}
	idle := timer.Timer{Length: time.Minute}
	running := idle.Start(time.Now())

	_, n := renderDebug(t, Timer{OnChange: noop, HideDoNotDisturb: true, Presets: []time.Duration{}})
	if got := buttonLabels(n); !slices.Equal(got, []string{"Start"}) {
		t.Errorf("no presets: %q", got)
	}
	if !findFirst(n, buttonLabelled("Start")).Style.Disabled {
		t.Error("Start is enabled for a timer of no length")
	}
	_, n = renderDebug(t, Timer{Timer: idle, OnChange: noop, HideDoNotDisturb: true, Presets: []time.Duration{90 * time.Second}})
	if got := buttonLabels(n); !slices.Equal(got, []string{"1 min 30 sec", "Start"}) {
		t.Errorf("own presets: %q", got)
	}
	_, n = renderDebug(t, Timer{Timer: running, OnChange: noop, HideDoNotDisturb: true, AddTime: -1})
	if got := buttonLabels(n); !slices.Equal(got, []string{"Pause", "Cancel"}) {
		t.Errorf("no add button: %q", got)
	}
	_, n = renderDebug(t, Timer{Timer: running, OnChange: noop, AddTime: 5 * time.Minute,
		Style: []core.StyleProp{core.Gap(3), core.PaddingLeft(7)}})
	if findFirst(n, buttonLabelled("+5 min")) == nil || n.Style.Gap != 3 || n.Style.Padding.Left != 7 {
		t.Errorf("AddTime or Style ignored: gap %v padding %+v", n.Style.Gap, n.Style.Padding)
	}
}

// The Do Not Disturb section edits the timer's own setting, in every state the
// timer can be in, and is left out where it can do nothing.
func TestTimerDoNotDisturbSection(t *testing.T) {
	now := time.Now()
	idle := timer.Timer{Length: time.Hour}
	for name, tm := range map[string]timer.Timer{
		"idle": idle, "running": idle.Start(now), "paused": idle.Start(now).Pause(now.Add(time.Minute)),
	} {
		var got timer.Timer
		ctx, n := renderDebug(t, Timer{Timer: tm, OnChange: func(t timer.Timer) { got = t }, DoNotDisturbAccess: permission.Granted})
		sw := findFirst(n, func(n *core.Node) bool { return n.Type == "Switch" })
		if sw == nil {
			t.Fatalf("%s: no switch", name)
		}
		ctx.TriggerBoolCallback(sw.Props["onToggle"].(string), true)
		want := tm
		want.DoNotDisturb = core.DoNotDisturb{On: true, Priority: dndSilent, Others: dndSilent}
		if got != want {
			t.Errorf("%s: got %+v\nwant %+v", name, got, want)
		}
	}
	for name, w := range map[string]Timer{
		"unavailable": {DoNotDisturbAccess: permission.Unavailable},
		"hidden":      {DoNotDisturbAccess: permission.Granted, HideDoNotDisturb: true},
	} {
		w.OnChange = func(timer.Timer) {}
		if _, n := renderDebug(t, w); findFirst(n, func(n *core.Node) bool { return n.Type == "Switch" }) != nil {
			t.Errorf("%s: the section is drawn", name)
		}
	}
}

func TestTimerIsReadInWords(t *testing.T) {
	tm := timer.Timer{Length: time.Hour, Left: 2*time.Minute + 5*time.Second}
	_, n := renderDebug(t, Timer{Timer: tm, OnChange: func(timer.Timer) {}})
	face := findText(n, "2:05")
	if face == nil || face.Style.AccessibilityLabel != "2 minutes 5 seconds remaining, paused" {
		t.Errorf("face: %+v", face)
	}
	if findFirst(n, named("Add 1 minute")) == nil {
		t.Error("+1 min has no spoken name")
	}
}

func TestTimerWithNoOnChangeIsReportedAndHarmless(t *testing.T) {
	core.SetDebugMode(true)
	core.ClearConcerns()
	t.Cleanup(func() { core.SetDebugMode(false); core.ClearConcerns() })
	ctx := core.NewContext()
	n := Timer{Timer: timer.Timer{Length: time.Minute}}.Render(ctx)
	if !strings.Contains(core.DumpConcerns(), ConcernTimerInert) {
		t.Error("no concern raised")
	}
	ctx.TriggerCallback(findFirst(n, buttonLabelled("Start")).Props["onClick"].(string))
}

func TestTimerRingingAnnouncesAndOffersItsActions(t *testing.T) {
	stopped, repeated := 0, 0
	ctx, n := renderDebug(t, TimerRinging{
		Timer:    timer.Timer{Label: "Tea", Length: 4 * time.Minute},
		OnStop:   func() { stopped++ },
		OnRepeat: func() { repeated++ },
	})
	if n.Style.AccessibilityRole != core.RoleAlert || n.Style.AccessibilityLabel != "Time's up, Tea, 4 minutes" {
		t.Errorf("role %q label %q", n.Style.AccessibilityRole, n.Style.AccessibilityLabel)
	}
	if findText(n, "Tea · 4 min") == nil {
		t.Errorf("text:\n%s", dumpText(n))
	}
	for _, label := range []string{"Stop", "Repeat"} {
		ctx.TriggerCallback(findFirst(n, buttonLabelled(label)).Props["onClick"].(string))
	}
	if stopped != 1 || repeated != 1 {
		t.Errorf("Stop ran %d times, Repeat %d", stopped, repeated)
	}
	if _, n := renderDebug(t, TimerRinging{OnStop: func() {}}); findFirst(n, buttonLabelled("Repeat")) != nil {
		t.Error("Repeat drawn with no OnRepeat")
	}
}

// Both widgets under every bundled theme, since each draws in theme colours.
func TestTimerWidgetsUnderEveryTheme(t *testing.T) {
	core.SetDebugMode(true)
	t.Cleanup(func() { core.SetDebugMode(false); core.ClearConcerns() })
	for _, th := range core.BundledThemes() {
		core.ClearConcerns()
		ctx := core.NewContext().WithTheme(th)
		core.AuditTree(core.Column(
			Timer{Timer: timer.Timer{Label: "Tea", Length: time.Minute, DoNotDisturb: core.DoNotDisturb{On: true}},
				OnChange: func(timer.Timer) {}, DoNotDisturbAccess: permission.Denied},
			TimerRinging{Timer: timer.Timer{Length: time.Minute}, OnStop: func() {}},
		).Render(ctx))
		if dump := core.DumpConcerns(); dump != "" {
			t.Errorf("%v:\n%s", th, dump)
		}
	}
}
