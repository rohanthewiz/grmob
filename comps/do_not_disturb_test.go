package comps

import (
	"strings"
	"testing"

	"github.com/rohanthewiz/grmob/core"
	"github.com/rohanthewiz/grmob/permission"
)

const (
	dndVibrate = core.DoNotDisturbVibrate
	dndSilent  = core.DoNotDisturbSilent
)

func named(name string) func(*core.Node) bool {
	return func(n *core.Node) bool { return n.Style != nil && n.Style.AccessibilityLabel == name }
}

func TestDoNotDisturbShowsTheGroupsOnlyWhileOn(t *testing.T) {
	_, off := renderDebug(t, DoNotDisturbSettings{OnChange: func(core.DoNotDisturb) {}})
	if findText(off, "Priority") != nil {
		t.Error("the groups are drawn while it is off")
	}
	_, on := renderDebug(t, DoNotDisturbSettings{
		Value:    core.DoNotDisturb{On: true, Priority: dndVibrate},
		OnChange: func(core.DoNotDisturb) {},
	})
	for name, selected := range map[string]core.SelectedState{
		"Priority, Vibrate": core.SelectedOn,
		"Priority, Silent":  core.SelectedOff,
		"Others, Vibrate":   core.SelectedOff,
		"Others, Silent":    core.SelectedOn,
	} {
		n := findFirst(on, named(name))
		if n == nil {
			t.Fatalf("no choice named %q\n%s", name, dumpText(on))
		}
		if n.Style.AccessibilitySelected != selected {
			t.Errorf("%s: selected = %v, want %v", name, n.Style.AccessibilitySelected, selected)
		}
	}
}

// Every tap on every reachable setting, including the ones that move the other
// group along. Driven from the screen rather than from core's methods, since
// what is being checked is which method each button is wired to.
func TestDoNotDisturbChoices(t *testing.T) {
	set := func(p, o core.DoNotDisturbAlert) core.DoNotDisturb {
		return core.DoNotDisturb{On: true, Priority: p, Others: o}
	}
	for _, c := range []struct {
		from core.DoNotDisturb
		tap  string
		want core.DoNotDisturb
	}{
		{set(dndSilent, dndSilent), "Priority, Vibrate", set(dndVibrate, dndSilent)},
		{set(dndSilent, dndSilent), "Others, Vibrate", set(dndVibrate, dndVibrate)},
		{set(dndVibrate, dndSilent), "Priority, Silent", set(dndSilent, dndSilent)},
		{set(dndVibrate, dndSilent), "Others, Vibrate", set(dndVibrate, dndVibrate)},
		{set(dndVibrate, dndVibrate), "Others, Silent", set(dndVibrate, dndSilent)},
		{set(dndVibrate, dndVibrate), "Priority, Silent", set(dndSilent, dndSilent)},
	} {
		var got []core.DoNotDisturb
		ctx, n := renderDebug(t, DoNotDisturbSettings{Value: c.from, OnChange: func(d core.DoNotDisturb) { got = append(got, d) }})
		ctx.TriggerCallback(findFirst(n, named(c.tap)).Props["onClick"].(string))
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("%+v, tap %q: got %+v, want %+v", c.from, c.tap, got, c.want)
		}
	}

	// The choice already made is not a change.
	ctx, n := renderDebug(t, DoNotDisturbSettings{Value: set(dndVibrate, dndSilent),
		OnChange: func(d core.DoNotDisturb) { t.Errorf("a repeat reported %+v", d) }})
	ctx.TriggerCallback(findFirst(n, named("Others, Silent")).Props["onClick"].(string))
}

func TestDoNotDisturbSaysWhatAccessIsMissing(t *testing.T) {
	asked := 0
	view := func(access permission.Status, on bool) DoNotDisturbSettings {
		return DoNotDisturbSettings{
			Value: core.DoNotDisturb{On: on}, Access: access,
			OnChange: func(core.DoNotDisturb) {}, OnRequestAccess: func() { asked++ },
		}
	}
	button := func(n *core.Node) *core.Node {
		return findFirst(n, func(n *core.Node) bool { return n.Props["label"] == "Allow in Settings" })
	}

	ctx, n := renderDebug(t, view(permission.Denied, true))
	if button(n) == nil {
		t.Fatal("refused, and no way to Settings")
	}
	ctx.TriggerCallback(button(n).Props["onClick"].(string))
	if asked != 1 {
		t.Errorf("OnRequestAccess called %d times", asked)
	}
	for name, v := range map[string]DoNotDisturbSettings{
		"refused but off": view(permission.Denied, false),
		"granted":         view(permission.Granted, true),
		"not known":       view(permission.Unknown, true),
	} {
		if _, n := renderDebug(t, v); button(n) != nil {
			t.Errorf("%s: asks for access", name)
		}
	}

	// Where it cannot be done the switch is off and disabled whatever the
	// value says, and says why.
	_, n = renderDebug(t, view(permission.Unavailable, true))
	sw := findFirst(n, func(n *core.Node) bool { return n.Type == "Switch" })
	if sw.Props["checked"] != false || !sw.Style.Disabled {
		t.Errorf("unavailable: checked=%v disabled=%v", sw.Props["checked"], sw.Style.Disabled)
	}
	if !strings.Contains(dumpText(n), "doesn't let apps") || findText(n, "Others") != nil {
		t.Errorf("unavailable:\n%s", dumpText(n))
	}
}

func TestDoNotDisturbWithNoOnChangeIsReportedAndHarmless(t *testing.T) {
	core.SetDebugMode(true)
	core.ClearConcerns()
	t.Cleanup(func() { core.SetDebugMode(false); core.ClearConcerns() })
	ctx := core.NewContext()
	n := DoNotDisturbSettings{Value: core.DoNotDisturb{On: true}}.Render(ctx)
	if !strings.Contains(core.DumpConcerns(), ConcernDoNotDisturbInert) {
		t.Error("no concern raised")
	}
	ctx.TriggerCallback(findFirst(n, named("Others, Vibrate")).Props["onClick"].(string))
}
