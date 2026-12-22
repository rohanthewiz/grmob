// Package timer is the arithmetic of a kitchen timer: a length that is
// started, paused, extended and finished, as a value that changes only when
// asked to.
//
//	t := timer.Timer{ID: "tea", Label: "Tea", Length: 4 * time.Minute}
//	t = t.Start(now)          // running, ends at now + 4m
//	t = t.Pause(later)        // paused, with what was left
//	t = t.Start(evenLater)    // running again, ends at evenLater + what was left
//	t.Done(muchLater)         // true
//
// It holds no clock and no goroutine. hooks.UseTimer watches one, rings when
// it is done and turns Do Not Disturb on while it runs; comps.Timer draws one
// and edits it. This package is the part of that which can be tested with a
// few time.Time values and nothing else, as package alarm is for alarms.
//
// # Three states, told apart by two fields
//
//	            EndsAt     Left      Remaining(now)
//	idle        zero       zero      Length
//	running     set        zero      EndsAt − now, never below zero
//	paused      zero       set       Left
//
//	          Start               Pause
//	   idle ─────────▶ running ◀─────────▶ paused
//	     ▲                │       Start       │
//	     └──── Reset ─────┴────── Reset ──────┘
//
// A running timer is stored as the moment it ends rather than as a number that
// counts down, so nothing has to be written each second, a missed tick loses
// nothing, and a timer saved to disk is still right when it is read back.
//
// Every method returns a new Timer. An app holds one in a core.State and sets
// what it gets back, which is all comps.Timer's OnChange is.
//
// # Wall-clock time, on purpose
//
// EndsAt has its monotonic clock reading removed. The monotonic clock stops
// while a phone sleeps, on Android and iOS both, so a ten-minute timer measured
// by it would still have minutes to go when the owner picks the phone up. It is
// also the clock the OS schedules a notification by, so the ring in the app and
// the ring from the system agree. The cost is that changing the phone's clock
// moves a running timer, as it does on the platforms' own.
package timer

import (
	"fmt"
	"strings"
	"time"

	"github.com/rohanthewiz/grmob/core"
)

// Timer is one timer: what the user set, and where it has got to.
type Timer struct {
	// ID identifies the timer to hooks.UseTimer, which names its notification
	// and its Do Not Disturb session after it. Two timers in one app need two
	// IDs; an app with one may leave it empty.
	ID string

	// Label is what the timer is for ("Tea"), and may be empty.
	Label string

	// Length is how long it runs for from idle.
	Length time.Duration

	// EndsAt is when a running timer finishes, and zero otherwise. Written by
	// Start and Extend.
	EndsAt time.Time

	// Left is what a paused timer had to go, and zero otherwise. Written by
	// Pause and Extend.
	Left time.Duration

	// DoNotDisturb is the phone's Do Not Disturb setting for as long as the
	// timer runs. The zero value leaves the phone alone. It is applied by
	// hooks.UseTimer, where the platform allows it (see
	// core/donotdisturb.go).
	DoNotDisturb core.DoNotDisturb
}

// Running reports whether the timer is counting. It stays true at zero: a
// finished timer is running and Done until something resets it.
func (t Timer) Running() bool { return !t.EndsAt.IsZero() }

// Paused reports whether the timer was stopped part way.
func (t Timer) Paused() bool { return !t.Running() && t.Left > 0 }

// Idle reports whether the timer is waiting to be started.
func (t Timer) Idle() bool { return !t.Running() && t.Left <= 0 }

// Remaining is the time to go at now, never negative. An idle timer's is its
// whole Length.
func (t Timer) Remaining(now time.Time) time.Duration {
	left := t.Length
	switch {
	case t.Running():
		// Round(0) strips now's monotonic reading. EndsAt has none, so Sub
		// would use the wall clock anyway; this says so.
		left = t.EndsAt.Sub(now.Round(0))
	case t.Paused():
		left = t.Left
	}
	return max(left, 0)
}

// Done reports whether a running timer has reached its end.
func (t Timer) Done(now time.Time) bool {
	return t.Running() && t.Remaining(now) == 0
}

// Start runs the timer from now: from the top when idle, from where it stopped
// when paused. A timer already running, or one with no length, is returned
// unchanged; starting nothing would finish at once.
func (t Timer) Start(now time.Time) Timer {
	if t.Running() {
		return t
	}
	left := t.Remaining(now)
	if left <= 0 {
		return t
	}
	t.EndsAt = now.Round(0).Add(left)
	t.Left = 0
	return t
}

// Pause stops a running timer and keeps what was left. A timer that has just
// finished is returned unchanged: its end has already happened, and pausing at
// zero would be read back as idle with the ring lost.
func (t Timer) Pause(now time.Time) Timer {
	if !t.Running() || t.Done(now) {
		return t
	}
	t.Left = t.Remaining(now)
	t.EndsAt = time.Time{}
	return t
}

// Reset puts the timer back to idle at its full Length, keeping everything the
// user set.
func (t Timer) Reset() Timer {
	t.EndsAt, t.Left = time.Time{}, 0
	return t
}

// Extend adds d to the time to go of a running or paused timer: the "+1 min"
// button. Length is not touched, so the next run is the one the user set. An
// idle timer, and one that has just finished, are returned unchanged.
func (t Timer) Extend(d time.Duration, now time.Time) Timer {
	switch {
	case t.Running() && !t.Done(now):
		t.EndsAt = t.EndsAt.Add(d)
	case t.Paused():
		// Held just above zero, because a Left of zero means idle.
		t.Left = max(t.Left+d, time.Nanosecond)
	}
	return t
}

// LengthLabel is Length in short words, for a button or a line under the
// label: "10 min", "1 hr 30 min", "45 sec". Zero is "0 sec".
func (t Timer) LengthLabel() string { return ShortLabel(t.Length) }

// ShortLabel writes a duration in the units a timer is set in, leaving out the
// ones that are zero. Anything under a second is dropped.
func ShortLabel(d time.Duration) string {
	total := int64(max(d, 0) / time.Second)
	parts := make([]string, 0, 3)
	for _, unit := range []struct {
		n    int64
		name string
	}{{total / 3600, "hr"}, {total % 3600 / 60, "min"}, {total % 60, "sec"}} {
		if unit.n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", unit.n, unit.name))
		}
	}
	if len(parts) == 0 {
		return "0 sec"
	}
	return strings.Join(parts, " ")
}
