package timer

import (
	"testing"
	"time"

	"github.com/rohanthewiz/grmob/core"
)

var noon = time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)

func after(d time.Duration) time.Time { return noon.Add(d) }

// A run with a pause and an extension in it takes its length, plus the pause,
// plus the extension, and Length is still what the user set.
func TestStartPauseResumeExtendAndFinish(t *testing.T) {
	tm := Timer{ID: "tea", Length: 4 * time.Minute}
	if !tm.Idle() || tm.Remaining(noon) != 4*time.Minute {
		t.Fatalf("new timer: %+v", tm)
	}

	tm = tm.Start(noon)
	if !tm.Running() || !tm.EndsAt.Equal(after(4*time.Minute)) {
		t.Fatalf("started: %+v", tm)
	}
	if got := tm.Remaining(after(time.Minute)); got != 3*time.Minute {
		t.Errorf("a minute in, %v left", got)
	}

	tm = tm.Pause(after(time.Minute))
	if !tm.Paused() || tm.Running() || tm.Left != 3*time.Minute {
		t.Fatalf("paused: %+v", tm)
	}
	if got := tm.Remaining(after(time.Hour)); got != 3*time.Minute {
		t.Errorf("a paused timer went on counting: %v left", got)
	}

	tm = tm.Extend(time.Minute, after(time.Hour)).Start(after(time.Hour))
	if !tm.EndsAt.Equal(after(time.Hour + 4*time.Minute)) {
		t.Errorf("resumed: ends at %v", tm.EndsAt)
	}
	tm = tm.Extend(time.Minute, after(time.Hour))
	end := after(time.Hour + 5*time.Minute)
	if tm.Done(end.Add(-time.Nanosecond)) || !tm.Done(end) {
		t.Error("done at the wrong moment")
	}
	if tm.Remaining(end.Add(time.Hour)) != 0 {
		t.Error("remaining went below zero")
	}
	if tm = tm.Reset(); !tm.Idle() || tm.Length != 4*time.Minute {
		t.Errorf("reset: %+v", tm)
	}
}

// The moves that would make a state the package has no name for do nothing.
func TestMovesThatDoNotApplyChangeNothing(t *testing.T) {
	running := Timer{Length: time.Minute}.Start(noon)
	end := after(time.Minute)
	for name, c := range map[string]struct{ got, want Timer }{
		"starting no length":           {Timer{}.Start(noon), Timer{}},
		"starting twice":               {running.Start(after(30 * time.Second)), running},
		"pausing idle":                 {Timer{Length: time.Minute}.Pause(noon), Timer{Length: time.Minute}},
		"pausing at the end":           {running.Pause(end), running},
		"extending idle":               {Timer{Length: time.Minute}.Extend(time.Minute, noon), Timer{Length: time.Minute}},
		"extending after it has ended": {running.Extend(time.Minute, end), running},
	} {
		if c.got != c.want {
			t.Errorf("%s: got %+v, want %+v", name, c.got, c.want)
		}
	}
	// Taking more off a paused timer than it has leaves it paused, not idle.
	paused := running.Pause(after(30 * time.Second))
	if got := paused.Extend(-time.Hour, noon); !got.Paused() {
		t.Errorf("a negative extension made a paused timer %+v", got)
	}
}

// EndsAt must not carry a monotonic reading: a phone asleep stops that clock,
// and a timer measured by it finishes late. time.Now is the one source of such
// a reading, so this is the one test here that uses it.
func TestEndsAtIsWallClockTime(t *testing.T) {
	tm := Timer{Length: time.Minute}.Start(time.Now())
	if tm.EndsAt != tm.EndsAt.Round(0) {
		t.Errorf("EndsAt carries a monotonic reading: %v", tm.EndsAt)
	}
}

// The user's choices survive every move.
func TestDoNotDisturbIsKeptAcrossARun(t *testing.T) {
	quiet := core.DoNotDisturb{On: true, Priority: core.DoNotDisturbVibrate}
	tm := Timer{Length: time.Minute, DoNotDisturb: quiet}
	tm = tm.Start(noon).Pause(after(time.Second)).Start(after(time.Minute)).Reset()
	if tm.DoNotDisturb != quiet {
		t.Errorf("DoNotDisturb became %+v", tm.DoNotDisturb)
	}
}

func TestShortLabel(t *testing.T) {
	for d, want := range map[time.Duration]string{
		0:                                     "0 sec",
		-time.Minute:                          "0 sec",
		45 * time.Second:                      "45 sec",
		10 * time.Minute:                      "10 min",
		time.Hour + 30*time.Minute:            "1 hr 30 min",
		2*time.Hour + 5*time.Second:           "2 hr 5 sec",
		90*time.Second + 400*time.Microsecond: "1 min 30 sec",
	} {
		if got := ShortLabel(d); got != want {
			t.Errorf("ShortLabel(%v) = %q, want %q", d, got, want)
		}
	}
}
