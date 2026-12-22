package core

import (
	"reflect"
	"testing"
	"time"
)

func TestSetDoNotDisturbSendsTheWireShape(t *testing.T) {
	sent := recordSystemEvents(t)
	until := time.Now().Add(10 * time.Minute)

	SetDoNotDisturb("tea", until, DoNotDisturb{On: true, Priority: DoNotDisturbVibrate})
	StopDoNotDisturb("tea")

	want := []struct {
		Name string
		Data map[string]any
	}{
		{"do_not_disturb", map[string]any{"command": "start", "id": "tea",
			"until": until.UnixMilli(), "priority": "vibrate", "others": "silent"}},
		{"do_not_disturb", map[string]any{"command": "stop", "id": "tea"}},
	}
	if !reflect.DeepEqual(*sent, want) {
		t.Errorf("sent %v\nwant %v", *sent, want)
	}
}

// Off, and an end that has already passed, both mean "not now": the session
// under the id is stopped rather than left from before.
func TestSetDoNotDisturbStopsWhenThereIsNothingToHold(t *testing.T) {
	on := DoNotDisturb{On: true}
	for name, set := range map[string]func(){
		"off":         func() { SetDoNotDisturb("tea", time.Now().Add(time.Hour), DoNotDisturb{}) },
		"in the past": func() { SetDoNotDisturb("tea", time.Now().Add(-time.Second), on) },
		"no end":      func() { SetDoNotDisturb("tea", time.Time{}, on) },
	} {
		sent := recordSystemEvents(t)
		set()
		if len(*sent) != 1 || (*sent)[0].Data["command"] != "stop" {
			t.Errorf("%s: sent %v, want one stop", name, *sent)
		}
	}
}

func TestDoNotDisturbNeedsAnID(t *testing.T) {
	sent := recordSystemEvents(t)
	SetDoNotDisturb("", time.Now().Add(time.Hour), DoNotDisturb{On: true})
	StopDoNotDisturb("")
	if len(*sent) != 0 {
		t.Errorf("sent %v for an empty id", *sent)
	}
}

// Normalize over every spelling a caller can hold, the unset and the misspelt
// included: the answer is always one of the three a phone can do.
func TestNormalizeNeverLeavesPriorityQuieterThanOthers(t *testing.T) {
	const s, v = DoNotDisturbSilent, DoNotDisturbVibrate
	for _, c := range []struct{ priority, others, wantPriority, wantOthers DoNotDisturbAlert }{
		{"", "", s, s},
		{s, s, s, s},
		{v, "", v, s},
		{v, s, v, s},
		{v, v, v, v},
		{s, v, v, v}, // the combination no platform can express
		{"", v, v, v},
		{"loud", "loud", s, s},
	} {
		got := DoNotDisturb{On: true, Priority: c.priority, Others: c.others}.Normalize()
		want := DoNotDisturb{On: true, Priority: c.wantPriority, Others: c.wantOthers}
		if got != want {
			t.Errorf("Normalize(%q, %q) = %+v, want %+v", c.priority, c.others, got, want)
		}
	}
}

// Editing one group always leaves that group as chosen, and moves the other
// only when the pair would otherwise be the inexpressible one.
func TestEditingAGroupKeepsTheChoiceJustMade(t *testing.T) {
	for _, start := range []DoNotDisturb{
		{},
		{Priority: DoNotDisturbVibrate},
		{Priority: DoNotDisturbVibrate, Others: DoNotDisturbVibrate},
	} {
		for _, a := range DoNotDisturbAlerts() {
			if got := start.WithPriority(a); got.Priority != a || got != got.Normalize() {
				t.Errorf("%+v.WithPriority(%s) = %+v", start, a, got)
			}
			if got := start.WithOthers(a); got.Others != a || got != got.Normalize() {
				t.Errorf("%+v.WithOthers(%s) = %+v", start, a, got)
			}
		}
	}
	starred := DoNotDisturb{Priority: DoNotDisturbVibrate, Others: DoNotDisturbSilent}
	if got := starred.WithOthers(DoNotDisturbSilent); got != starred {
		t.Errorf("silencing Others moved Priority: %+v", got)
	}
}

func TestDoNotDisturbAlertsMatchesTheDeclaredConstants(t *testing.T) {
	declared := declaredConstants(t, "donotdisturb.go", "DoNotDisturbAlert")
	listed := map[string]bool{}
	for _, a := range DoNotDisturbAlerts() {
		listed[string(a)] = true
	}
	if len(listed) != len(declared) {
		t.Errorf("DoNotDisturbAlerts lists %d of %d constants", len(listed), len(declared))
	}
	for name, value := range declared {
		if !listed[value] {
			t.Errorf("%s (%q) is not in DoNotDisturbAlerts", name, value)
		}
	}
}
