# Package timer

```go
import "github.com/rohanthewiz/grmob/timer"
```

Package timer is the arithmetic of a kitchen timer: a length that is started, paused, extended and finished, as a value that changes only when asked to.

	t := timer.Timer{ID: "tea", Label: "Tea", Length: 4 * time.Minute}
	t = t.Start(now)          // running, ends at now + 4m
	t = t.Pause(later)        // paused, with what was left
	t = t.Start(evenLater)    // running again, ends at evenLater + what was left
	t.Done(muchLater)         // true

It holds no clock and no goroutine. hooks.UseTimer watches one, rings when it is done and turns Do Not Disturb on while it runs; comps.Timer draws one and edits it. This package is the part of that which can be tested with a few time.Time values and nothing else, as package alarm is for alarms.

## Three states, told apart by two fields

	            EndsAt     Left      Remaining(now)
	idle        zero       zero      Length
	running     set        zero      EndsAt − now, never below zero
	paused      zero       set       Left

	          Start               Pause
	   idle ─────────▶ running ◀─────────▶ paused
	     ▲                │       Start       │
	     └──── Reset ─────┴────── Reset ──────┘

A running timer is stored as the moment it ends rather than as a number that counts down, so nothing has to be written each second, a missed tick loses nothing, and a timer saved to disk is still right when it is read back.

Every method returns a new Timer. An app holds one in a core.State and sets what it gets back, which is all comps.Timer's OnChange is.

## Wall-clock time, on purpose

EndsAt has its monotonic clock reading removed. The monotonic clock stops while a phone sleeps, on Android and iOS both, so a ten-minute timer measured by it would still have minutes to go when the owner picks the phone up. It is also the clock the OS schedules a notification by, so the ring in the app and the ring from the system agree. The cost is that changing the phone's clock moves a running timer, as it does on the platforms' own.

## Index

- [`func ShortLabel`](#func-shortlabel)
- [`type Timer`](#type-timer)
    - [`func (Timer) Done`](#func-timer-done)
    - [`func (Timer) Extend`](#func-timer-extend)
    - [`func (Timer) Idle`](#func-timer-idle)
    - [`func (Timer) LengthLabel`](#func-timer-lengthlabel)
    - [`func (Timer) Pause`](#func-timer-pause)
    - [`func (Timer) Paused`](#func-timer-paused)
    - [`func (Timer) Remaining`](#func-timer-remaining)
    - [`func (Timer) Reset`](#func-timer-reset)
    - [`func (Timer) Running`](#func-timer-running)
    - [`func (Timer) Start`](#func-timer-start)

## Functions

### func ShortLabel

```go
func ShortLabel(d time.Duration) string
```

ShortLabel writes a duration in the units a timer is set in, leaving out the ones that are zero. Anything under a second is dropped.

<small>[timer/timer.go:166](https://github.com/rohanthewiz/grmob/blob/master/timer/timer.go#L166)</small>

## Types

### type Timer

```go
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
```

Timer is one timer: what the user set, and where it has got to.

<small>[timer/timer.go:54](https://github.com/rohanthewiz/grmob/blob/master/timer/timer.go#L54)</small>

#### func (Timer) Done

```go
func (t Timer) Done(now time.Time) bool
```

Done reports whether a running timer has reached its end.

<small>[timer/timer.go:107](https://github.com/rohanthewiz/grmob/blob/master/timer/timer.go#L107)</small>

#### func (Timer) Extend

```go
func (t Timer) Extend(d time.Duration, now time.Time) Timer
```

Extend adds d to the time to go of a running or paused timer: the "+1 min" button. Length is not touched, so the next run is the one the user set. An idle timer, and one that has just finished, are returned unchanged.

<small>[timer/timer.go:149](https://github.com/rohanthewiz/grmob/blob/master/timer/timer.go#L149)</small>

#### func (Timer) Idle

```go
func (t Timer) Idle() bool
```

Idle reports whether the timer is waiting to be started.

<small>[timer/timer.go:89](https://github.com/rohanthewiz/grmob/blob/master/timer/timer.go#L89)</small>

#### func (Timer) LengthLabel

```go
func (t Timer) LengthLabel() string
```

LengthLabel is Length in short words, for a button or a line under the label: "10 min", "1 hr 30 min", "45 sec". Zero is "0 sec".

<small>[timer/timer.go:162](https://github.com/rohanthewiz/grmob/blob/master/timer/timer.go#L162)</small>

#### func (Timer) Pause

```go
func (t Timer) Pause(now time.Time) Timer
```

Pause stops a running timer and keeps what was left. A timer that has just finished is returned unchanged: its end has already happened, and pausing at zero would be read back as idle with the ring lost.

<small>[timer/timer.go:130](https://github.com/rohanthewiz/grmob/blob/master/timer/timer.go#L130)</small>

#### func (Timer) Paused

```go
func (t Timer) Paused() bool
```

Paused reports whether the timer was stopped part way.

<small>[timer/timer.go:86](https://github.com/rohanthewiz/grmob/blob/master/timer/timer.go#L86)</small>

#### func (Timer) Remaining

```go
func (t Timer) Remaining(now time.Time) time.Duration
```

Remaining is the time to go at now, never negative. An idle timer's is its whole Length.

<small>[timer/timer.go:93](https://github.com/rohanthewiz/grmob/blob/master/timer/timer.go#L93)</small>

#### func (Timer) Reset

```go
func (t Timer) Reset() Timer
```

Reset puts the timer back to idle at its full Length, keeping everything the user set.

<small>[timer/timer.go:141](https://github.com/rohanthewiz/grmob/blob/master/timer/timer.go#L141)</small>

#### func (Timer) Running

```go
func (t Timer) Running() bool
```

Running reports whether the timer is counting. It stays true at zero: a finished timer is running and Done until something resets it.

<small>[timer/timer.go:83](https://github.com/rohanthewiz/grmob/blob/master/timer/timer.go#L83)</small>

#### func (Timer) Start

```go
func (t Timer) Start(now time.Time) Timer
```

Start runs the timer from now: from the top when idle, from where it stopped when paused. A timer already running, or one with no length, is returned unchanged; starting nothing would finish at once.

<small>[timer/timer.go:114](https://github.com/rohanthewiz/grmob/blob/master/timer/timer.go#L114)</small>

