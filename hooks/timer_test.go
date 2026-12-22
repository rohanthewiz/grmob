package hooks

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/rohanthewiz/grmob/core"
	"github.com/rohanthewiz/grmob/grmobtest"
	"github.com/rohanthewiz/grmob/permission"
	"github.com/rohanthewiz/grmob/timer"
)

// timerHost stands in for the Android shell: it answers permission checks for
// Do Not Disturb and writes down every other command as one short line, in
// order, stamped with the seconds since the test began.
//
//	0s dnd start grmob.timer.tea until 60s vibrate/silent
//	60s dnd stop grmob.timer.tea
type timerHost struct {
	mu     sync.Mutex
	began  time.Time
	access permission.Status
	log    []string
}

func newTimerHost(t *testing.T, access permission.Status) *timerHost {
	h := &timerHost{began: time.Now(), access: access}
	core.SetSystemEventHandler(h.handle)
	t.Cleanup(func() { core.SetSystemEventHandler(nil) })
	return h
}

func (h *timerHost) handle(name string, data map[string]any) {
	at := func(v any) time.Duration {
		ms, _ := v.(int64)
		return time.UnixMilli(ms).Sub(h.began).Round(time.Second)
	}
	line := ""
	switch name {
	case "permission":
		if data["kind"] == string(permission.DoNotDisturb) {
			h.mu.Lock()
			access := h.access
			h.mu.Unlock()
			if access != permission.Unknown {
				permission.Receive(permission.DoNotDisturb, access)
			}
		}
		return
	case "do_not_disturb":
		line = fmt.Sprintf("dnd %v %v", data["command"], data["id"])
		if data["command"] == "start" {
			line += fmt.Sprintf(" until %v %v/%v", at(data["until"]), data["priority"], data["others"])
		}
	case "notification":
		switch data["command"] {
		case "post":
			_, rings := data["alarm"]
			line = fmt.Sprintf("post %q %q at %v alarm=%v", data["title"], data["body"], at(data["at"]), rings)
		case "sweep":
			return // every mount sweeps; it has its own test
		default:
			line = fmt.Sprint(data["command"])
		}
	case "haptic":
		line = "pulse"
	default:
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.log = append(h.log, fmt.Sprintf("%v %s", time.Since(h.began).Round(time.Second), line))
}

// take returns the lines so far containing any of the words, and clears the
// log.
func (h *timerHost) take(words ...string) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	for _, l := range h.log {
		if slices.ContainsFunc(words, func(w string) bool { return strings.Contains(l, w) }) {
			out = append(out, l)
		}
	}
	h.log = nil
	return out
}

// timerApp is an app with one timer, as UseTimer's doc writes it.
type timerApp struct {
	*grmobtest.Driver
	t      core.State[timer.Timer]
	ringer TimerRinger
	mu     sync.Mutex
	done   []timer.Timer
}

func newTimerApp(t *testing.T, start timer.Timer, opts TimerOptions) *timerApp {
	a := &timerApp{}
	a.Driver = grmobtest.New(t, func(ctx *core.Context) core.View {
		// Locals, because OnDone runs on the hook's goroutine: the State is
		// safe to use from there, and a field written each pass is not.
		st := core.NewState(ctx, start)
		opts := opts
		opts.OnDone = func(d timer.Timer) {
			a.mu.Lock()
			a.done = append(a.done, d)
			a.mu.Unlock()
			st.Set(st.Get().Reset())
		}
		ringer := UseTimer(ctx, st.Get(), opts)
		a.mu.Lock()
		a.t, a.ringer = st, ringer
		a.mu.Unlock()
		return core.Text("timer")
	})
	a.render()
	return a
}

// render runs a pass and lets the hook's goroutine act on it.
func (a *timerApp) render() {
	a.Tree()
	synctest.Wait()
	a.Tree()
}

// set is the app changing its timer; pass lets the clock run.
func (a *timerApp) set(next timer.Timer) {
	a.t.Set(next)
	a.render()
}

func (a *timerApp) pass(d time.Duration) {
	time.Sleep(d)
	a.render()
}

func (a *timerApp) finished() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.done)
}

func (a *timerApp) ringing() bool {
	_, ok := a.ringer.Ringing()
	return ok
}

func want(t *testing.T, what string, got []string, lines ...string) {
	t.Helper()
	if !slices.Equal(got, lines) {
		t.Errorf("%s:\n got %q\nwant %q", what, got, lines)
	}
}

var quietTea = timer.Timer{
	ID: "tea", Label: "Tea", Length: time.Minute,
	DoNotDisturb: core.DoNotDisturb{On: true, Priority: core.DoNotDisturbVibrate},
}

// Do Not Disturb follows the timer through every move it can make, and each
// move costs one message.
func TestDoNotDisturbLastsExactlyAsLongAsTheTimerRuns(t *testing.T) {
	grmobtest.WithFakeClock(t, func(t *testing.T) {
		grmobtest.Reset()
		h := newTimerHost(t, permission.Granted)
		a := newTimerApp(t, quietTea, TimerOptions{})
		want(t, "mount ends whatever a dead process left", h.take("dnd"), "0s dnd stop grmob.timer.tea")

		a.set(a.t.Get().Start(time.Now()))
		want(t, "start", h.take("dnd"), "0s dnd start grmob.timer.tea until 1m0s vibrate/silent")

		a.pass(10 * time.Second)
		want(t, "ten quiet seconds", h.take("dnd"))

		a.set(a.t.Get().Extend(time.Minute, time.Now()))
		want(t, "extend", h.take("dnd"), "10s dnd start grmob.timer.tea until 2m0s vibrate/silent")

		next := a.t.Get()
		next.DoNotDisturb = next.DoNotDisturb.WithOthers(core.DoNotDisturbVibrate)
		a.set(next)
		want(t, "edit a group", h.take("dnd"), "10s dnd start grmob.timer.tea until 2m0s vibrate/vibrate")

		a.set(a.t.Get().Pause(time.Now()))
		want(t, "pause", h.take("dnd"), "10s dnd stop grmob.timer.tea")

		a.pass(time.Hour)
		a.set(a.t.Get().Start(time.Now()))
		want(t, "resume", h.take("dnd"), "1h0m10s dnd start grmob.timer.tea until 1h2m0s vibrate/vibrate")

		a.pass(110 * time.Second)
		want(t, "done", h.take("dnd"), "1h2m0s dnd stop grmob.timer.tea")
		if !a.ringing() || a.finished() != 1 {
			t.Errorf("ringing=%v, OnDone called %d times", a.ringing(), a.finished())
		}
	})
}

// A timer that does not ask for Do Not Disturb never starts it, and neither
// does one on a platform that has none.
func TestDoNotDisturbIsLeftAloneUnlessAskedForAndAllowed(t *testing.T) {
	plain := quietTea
	plain.DoNotDisturb.On = false
	for _, c := range []struct {
		name   string
		timer  timer.Timer
		access permission.Status
		want   []string
	}{
		{"not asked for", plain, permission.Granted, []string{"0s dnd stop grmob.timer.tea"}},
		{"refused", quietTea, permission.Denied, []string{"0s dnd stop grmob.timer.tea"}},
		{"no such platform", quietTea, permission.Unavailable, nil},
		{"no answer yet", quietTea, permission.Unknown, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			grmobtest.WithFakeClock(t, func(t *testing.T) {
				grmobtest.Reset()
				h := newTimerHost(t, c.access)
				a := newTimerApp(t, c.timer, TimerOptions{})
				a.set(a.t.Get().Start(time.Now()))
				a.pass(2 * time.Minute)
				want(t, "sent", h.take("dnd"), c.want...)
				if a.finished() != 1 {
					t.Errorf("the timer itself finished %d times, want 1", a.finished())
				}
			})
		})
	}
}

// Access granted in Settings half way through takes effect on the way back.
func TestAccessGrantedMidRunTurnsDoNotDisturbOn(t *testing.T) {
	grmobtest.WithFakeClock(t, func(t *testing.T) {
		grmobtest.Reset()
		h := newTimerHost(t, permission.Denied)
		a := newTimerApp(t, quietTea, TimerOptions{})
		a.set(a.t.Get().Start(time.Now()))
		h.take()

		core.ReceiveLifecycle(core.LifecycleBackground)
		a.pass(20 * time.Second)
		h.mu.Lock()
		h.access = permission.Granted
		h.mu.Unlock()
		core.ReceiveLifecycle(core.LifecycleActive)
		a.render()
		want(t, "after the grant", h.take("dnd"), "20s dnd start grmob.timer.tea until 1m0s vibrate/silent")
		if a.ringer.DoNotDisturbAccess() != permission.Granted {
			t.Errorf("access = %q", a.ringer.DoNotDisturbAccess())
		}
	})
}

// A timer restored from disk while still running keeps the session the last
// process started: nothing is sent until access is known, and then a start,
// never a stop first.
func TestARestoredRunningTimerIsNotSwitchedOffAndOnAgain(t *testing.T) {
	grmobtest.WithFakeClock(t, func(t *testing.T) {
		grmobtest.Reset()
		h := newTimerHost(t, permission.Unknown)
		a := newTimerApp(t, quietTea.Start(time.Now()), TimerOptions{})
		a.pass(3 * time.Second)
		want(t, "before the check answers", h.take("dnd"))
		permission.Receive(permission.DoNotDisturb, permission.Granted)
		a.render()
		want(t, "after it", h.take("dnd"), "3s dnd start grmob.timer.tea until 1m0s vibrate/silent")
	})
}

// Closing the hook with the timer still running ends the session, and nothing
// after it starts another.
func TestClosingEndsDoNotDisturb(t *testing.T) {
	grmobtest.WithFakeClock(t, func(t *testing.T) {
		grmobtest.Reset()
		h := newTimerHost(t, permission.Granted)
		a := newTimerApp(t, quietTea, TimerOptions{Haptics: true})
		a.set(a.t.Get().Start(time.Now()))
		h.take()
		a.Context().Close()
		time.Sleep(5 * time.Minute)
		synctest.Wait()
		want(t, "after Close", h.take("dnd", "pulse"), "0s dnd stop grmob.timer.tea")
	})
}

// The ring starts at the deadline and not at the next whole second, pulses
// every other second, and Dismiss ends it.
func TestTheTimerRingsOnTimeAndIsDismissed(t *testing.T) {
	grmobtest.WithFakeClock(t, func(t *testing.T) {
		grmobtest.Reset()
		h := newTimerHost(t, permission.Unavailable)
		a := newTimerApp(t, timer.Timer{Label: "Eggs", Length: 1300 * time.Millisecond}, TimerOptions{Haptics: true})
		a.set(a.t.Get().Start(time.Now()))
		a.pass(1299 * time.Millisecond)
		if a.ringing() {
			t.Fatal("rang early")
		}
		a.pass(time.Millisecond)
		got, ok := a.ringer.Ringing()
		if !ok || got.Label != "Eggs" {
			t.Fatalf("at the deadline: ringing=%v %+v", ok, got)
		}
		if !a.t.Get().Idle() {
			t.Error("OnDone did not reach the app's state")
		}
		a.pass(4500 * time.Millisecond)
		if n := len(h.take("pulse")); n != 3 {
			t.Errorf("%d pulses in the first 4.5 s, want 3 (at 0, 2 and 4)", n)
		}
		a.ringer.Dismiss()
		a.pass(time.Minute)
		if a.ringing() || len(h.take("pulse")) != 0 {
			t.Error("still ringing after Dismiss")
		}
		if a.finished() != 1 {
			t.Errorf("OnDone called %d times", a.finished())
		}
	})
}

func TestAnUnansweredRingTimesOut(t *testing.T) {
	grmobtest.WithFakeClock(t, func(t *testing.T) {
		grmobtest.Reset()
		newTimerHost(t, permission.Unavailable)
		a := newTimerApp(t, timer.Timer{Length: time.Second}, TimerOptions{RingFor: 5 * time.Second})
		a.set(a.t.Get().Start(time.Now()))
		a.pass(5 * time.Second)
		if !a.ringing() {
			t.Fatal("stopped before RingFor")
		}
		a.pass(time.Second)
		if a.ringing() {
			t.Error("still ringing after RingFor")
		}
	})
}

// With Notify the OS has the timer while the app is away: it is posted on the
// way out, and taken back if the user returns before it ends.
func TestNotifyHandsTheTimerToTheOSAndBack(t *testing.T) {
	grmobtest.WithFakeClock(t, func(t *testing.T) {
		grmobtest.Reset()
		h := newTimerHost(t, permission.Unavailable)
		a := newTimerApp(t, quietTea, TimerOptions{Notify: true, Haptics: true})
		a.set(a.t.Get().Start(time.Now()))

		core.ReceiveLifecycle(core.LifecycleBackground)
		a.render()
		want(t, "leaving", h.take("post", "cancel"), `0s post "Tea" "Time's up" at 1m0s alarm=true`)
		a.pass(10 * time.Second)
		core.ReceiveLifecycle(core.LifecycleActive)
		a.render()
		want(t, "back early", h.take("post", "cancel"), "10s cancel")

		core.ReceiveLifecycle(core.LifecycleBackground)
		a.pass(2 * time.Minute)
		if a.ringing() || a.finished() != 0 {
			t.Error("rang in the app as well as in the OS")
		}
		h.take()
		core.ReceiveLifecycle(core.LifecycleActive)
		a.render()
		want(t, "back after it rang: the banner stays", h.take("post", "cancel", "pulse"))
		if a.ringing() || a.finished() != 1 || !a.t.Get().Idle() {
			t.Errorf("ringing=%v, OnDone called %d times, timer %+v", a.ringing(), a.finished(), a.t.Get())
		}
	})
}

// A paused or idle timer leaves nothing with the OS.
func TestNotifyPostsNothingForATimerThatIsNotRunning(t *testing.T) {
	grmobtest.WithFakeClock(t, func(t *testing.T) {
		grmobtest.Reset()
		h := newTimerHost(t, permission.Unavailable)
		a := newTimerApp(t, quietTea, TimerOptions{Notify: true})
		a.set(a.t.Get().Start(time.Now()))
		a.pass(time.Second)
		a.set(a.t.Get().Pause(time.Now()))
		core.ReceiveLifecycle(core.LifecycleBackground)
		a.pass(time.Hour)
		want(t, "sent", h.take("post", "cancel"))
	})
}

// Opening the app from the ringing notification moves the ring into the app,
// and answering it there tells the host so.
func TestARingingNotificationIsTakenOver(t *testing.T) {
	grmobtest.WithFakeClock(t, func(t *testing.T) {
		grmobtest.Reset()
		h := newTimerHost(t, permission.Unavailable)
		a := newTimerApp(t, quietTea, TimerOptions{Notify: true})
		a.set(a.t.Get().Start(time.Now()))
		core.ReceiveLifecycle(core.LifecycleBackground)
		a.pass(time.Minute)
		h.take()

		tap := func(id string) {
			core.ReceiveHostEvent("notification_tap", map[string]any{"id": id, "ringing": true})
		}
		core.ReceiveLifecycle(core.LifecycleActive)
		tap("grmob.timer.tea%2Eice.1") // another timer's
		a.render()
		if a.ringing() {
			t.Fatal("took over another timer's ring")
		}
		tap("grmob.timer.tea.1")
		a.render()
		if got, ok := a.ringer.Ringing(); !ok || got.Label != "Tea" {
			t.Fatalf("not taken over: %v %+v", ok, got)
		}
		want(t, "the OS's ring stops", h.take("cancel", "answered"), "1m0s cancel")
		a.ringer.Dismiss()
		want(t, "answered", h.take("cancel", "answered"), "1m0s answered")
		if a.finished() != 1 {
			t.Errorf("OnDone called %d times", a.finished())
		}
	})
}

// A saved timer whose end passed while the app was closed is reported and does
// not ring.
func TestATimerThatEndedWhileClosedIsReportedQuietly(t *testing.T) {
	grmobtest.WithFakeClock(t, func(t *testing.T) {
		grmobtest.Reset()
		h := newTimerHost(t, permission.Granted)
		a := newTimerApp(t, quietTea.Start(time.Now().Add(-time.Hour)), TimerOptions{Haptics: true})
		a.pass(time.Minute)
		if a.ringing() || a.finished() != 1 || !a.t.Get().Idle() {
			t.Errorf("ringing=%v, OnDone called %d times, timer %+v", a.ringing(), a.finished(), a.t.Get())
		}
		want(t, "sent", h.take("dnd", "pulse"), "0s dnd stop grmob.timer.tea")
	})
}

// An idle timer costs nothing: the goroutine asks for no wake at all, and a
// paused one likewise.
func TestAnIdleTimerDoesNotTick(t *testing.T) {
	now := time.Now()
	running := timer.Timer{Length: time.Hour}.Start(now)
	for name, c := range map[string]struct {
		t     timer.Timer
		ticks bool
	}{
		"idle":    {timer.Timer{Length: time.Hour}, false},
		"paused":  {running.Pause(now.Add(time.Minute)), false},
		"running": {running, true},
	} {
		r := &timerRecord{started: true, t: c.t}
		if wait, ok := r.nextCheck(now); ok != c.ticks || wait > time.Second {
			t.Errorf("%s: nextCheck = %v, %v", name, wait, ok)
		}
	}
}

// The mount sweep covers this timer's notifications and no other hook's.
func TestTheMountSweepIsThisTimersOwn(t *testing.T) {
	var prefixes []string
	core.SetSystemEventHandler(func(name string, data map[string]any) {
		if name == "notification" && data["command"] == "sweep" {
			prefixes = append(prefixes, data["prefix"].(string))
		}
	})
	t.Cleanup(func() { core.SetSystemEventHandler(nil) })
	for _, id := range []string{"tea", "tea.ice", ""} {
		(&timerRecord{t: timer.Timer{ID: id}}).sweepPrevious()
	}
	want(t, "prefixes", prefixes, "grmob.timer.tea.", "grmob.timer.tea%2Eice.", "grmob.timer..")
	for i, p := range prefixes {
		for j, q := range append(slices.Clone(prefixes), alarmNotifyPrefix, alarmGroupPrefix) {
			if i != j && strings.HasPrefix(q, p) {
				t.Errorf("a sweep of %q takes %q", p, q)
			}
		}
	}
}
