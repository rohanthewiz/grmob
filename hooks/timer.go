package hooks

import (
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rohanthewiz/grmob/core"
	"github.com/rohanthewiz/grmob/permission"
	"github.com/rohanthewiz/grmob/timer"
)

// TimerOptions configures UseTimer. Every field has a usable zero value.
type TimerOptions struct {
	// OnDone is called once each time the timer reaches its end, however that
	// was noticed: it rang here, the OS rang it while the app was away, or it
	// had already ended when a timer read back from disk was mounted. The
	// usual body puts the timer back to idle:
	//
	//	OnDone: func(timer.Timer) { t.Set(t.Get().Reset()) }
	//
	// The hook never changes the app's timer itself, as UseAlarms never edits
	// the app's list. It runs on the hook's goroutine or the host-event
	// goroutine, never in a render, so write state with State.Set.
	OnDone func(timer.Timer)

	// Sound is played through core's audio player while the timer rings, and
	// restarted each time it reaches its end. An empty URL rings silently. It
	// replaces whatever the app was playing (core has one player).
	Sound core.AudioTrack

	// Haptics pulses the device every other second while the timer rings.
	Haptics bool

	// RingFor is how long the timer rings unanswered before it stops by
	// itself; 0 means 10 minutes.
	RingFor time.Duration

	// Notify hands the timer to the OS while the app is off screen, so it
	// rings as a notification with the app suspended or closed. See "Off
	// screen" on UseTimer. The app asks for permission.Notifications itself.
	//
	// On Android, ask for permission.ExactAlarms as well: without it the OS
	// may ring a timer 10 minutes after its end while the app is closed, or
	// later in Doze.
	Notify bool

	// NotifyText writes the notification's title and body. Nil uses the
	// timer's Label (or "Timer") and "Time's up".
	NotifyText func(t timer.Timer) (title, body string)
}

func (o TimerOptions) ring() ring { return ring{sound: o.Sound, haptics: o.Haptics} }

func (o TimerOptions) notifyText(t timer.Timer) (title, body string) {
	if o.NotifyText != nil {
		return o.NotifyText(t)
	}
	title = t.Label
	if title == "" {
		title = "Timer"
	}
	return title, "Time's up"
}

// TimerRinger is what UseTimer returns: whether the timer is ringing, the way
// to answer it, and what the platform says about Do Not Disturb.
type TimerRinger struct {
	rec    *timerRecord
	ctx    *core.Context
	access permission.Status
}

// Ringing returns the timer that is ringing now, as it was when it finished,
// and whether one is.
func (r TimerRinger) Ringing() (timer.Timer, bool) {
	r.rec.mu.Lock()
	defer r.rec.mu.Unlock()
	if r.rec.ringing == nil {
		return timer.Timer{}, false
	}
	return *r.rec.ringing, true
}

// Dismiss silences the ringing timer. Nothing happens if it is not ringing.
func (r TimerRinger) Dismiss() {
	r.rec.mu.Lock()
	r.rec.silence()
	r.rec.mu.Unlock()
	r.ctx.RequestRender()
}

// DoNotDisturbAccess is permission.DoNotDisturb's status, kept current across
// a trip to Settings, for comps.Timer's field of the same name.
func (r TimerRinger) DoNotDisturbAccess() permission.Status { return r.access }

// timerNotifyPrefix begins every notification id UseTimer schedules, and every
// Do Not Disturb session id:
//
//	notification   grmob.timer.<timer id>.<unix milliseconds>
//	session        grmob.timer.<timer id>
//
// UseAlarms' prefixes are "grmob.alarm." and "grmob.alarms.", so neither
// hook's sweep can take the other's. Dots in the timer's id are escaped for
// the reason AlarmOptions.notifyPrefix gives: timer "a" must not sweep "a.b".
const timerNotifyPrefix = "grmob.timer."

func timerHostID(id string) string {
	return timerNotifyPrefix + strings.NewReplacer("%", "%25", ".", "%2E").Replace(id)
}

// quietSession is one Do Not Disturb session as the host was told of it. The
// zero value is "off". Comparable, so telling the host is one inequality.
type quietSession struct {
	id    string
	until int64 // Unix milliseconds
	set   core.DoNotDisturb
}

// timerRecord is the per-slot state of one UseTimer. It lives in the hook-slot
// array for the reasons intervalRecord documents.
//
//	render pass                 timer goroutine
//	   │ t, opts, access ─[mu]─▶   │ check(now):  done? ring, or leave it to the OS
//	   │        └── wake ───────▶  │ sync(now):   notification, Do Not Disturb
//	   │ Ringing() ◀──[mu]──────   │ OnDone, RequestRender
//	lifecycle: setAway ──[mu]──▶   sync(now), from its own goroutine
//
// The goroutine sleeps until something can happen. Counting, it wakes on each
// second and at the deadline itself; ringing, once a second; idle or paused, it
// waits for a render to wake it and costs nothing.
type timerRecord struct {
	mu      sync.Mutex
	started bool
	// wake tells the goroutine that a render changed something it acts on.
	// Buffered by one and sent without blocking: one pending wake covers any
	// number of changes, since a wake reads everything afresh.
	wake chan struct{}

	t      timer.Timer
	opts   TimerOptions
	access permission.Status

	// reported is the deadline that has been handled, rung or not. It is what
	// makes a finished timer finish once: Done stays true until the app resets
	// the timer, and a restart has a different deadline.
	reported time.Time

	ringing   *timer.Timer
	ringSince time.Time
	// ringBeat is the last whole second of ringing that had its upkeep.
	ringBeat time.Duration
	// takeover is the id of the OS notification whose ring moved into the app,
	// until it is answered here (core.AlarmAnswered).
	takeover string

	away bool
	// sweepOnReturn is set when the hook mounted in the background; see the
	// field of the same name on alarmsRecord.
	sweepOnReturn bool
	// posted and postedFor are the notification the OS holds, and the deadline
	// it is for. Empty and zero when it holds none.
	posted    string
	postedFor time.Time

	// syncMu orders what is sent to the host. sync runs on the goroutine and
	// on the lifecycle callback; each reads the state it sends while holding
	// this, so the last message sent always describes the latest state. Taken
	// before mu, never while holding it.
	syncMu sync.Mutex
	// quiet is the last Do Not Disturb session sent, and quietSent whether any
	// has been. Guarded by syncMu.
	quiet     quietSession
	quietSent bool
}

// UseTimer watches a timer while the app runs, rings when it is done, and
// keeps the phone's Do Not Disturb on for as long as it runs when the timer
// asks for that:
//
//	t := core.NewState(ctx, timer.Timer{ID: "tea", Length: 4 * time.Minute})
//	ringer := hooks.UseTimer(ctx, t.Get(), hooks.TimerOptions{
//	    Haptics: true, Notify: true,
//	    OnDone:  func(timer.Timer) { t.Set(t.Get().Reset()) },
//	})
//	done, ringing := ringer.Ringing()
//	return core.Column(
//	    core.If(ringing, comps.TimerRinging{Timer: done, OnStop: ringer.Dismiss}),
//	    comps.Timer{Timer: t.Get(), OnChange: t.Set,
//	        DoNotDisturbAccess: ringer.DoNotDisturbAccess()},
//	)
//
// The timer belongs to the app: it is a value (package timer) that says when
// it ends, so starting, pausing and extending are the app setting a new one,
// and saving it is saving a struct. The hook only watches.
//
// Call it where it outlives the screen that shows the timer, usually the app's
// root. When its context closes it stops watching, silences a ring and ends
// Do Not Disturb.
//
// # Do Not Disturb for the length of the timer
//
// Whenever the timer is running with DoNotDisturb.On, and the platform allows
// it, the phone is in Do Not Disturb until the timer's end:
//
//	timer            Do Not Disturb
//	───────────────  ──────────────────────────────────────────────
//	started          on, until EndsAt
//	extended         on, until the new EndsAt
//	paused           off: there is no end to give the OS, and a timer
//	                 forgotten while paused must not keep a phone silent
//	resumed          on again
//	done, or reset   off
//	setting edited   follows at once, the timer still running
//
// The OS holds the end time (core/donotdisturb.go, "It ends by itself"), so it
// also ends on time if the app is closed. On mount the hook tells the host what
// it wants even when that is "off", which ends a session left by a process
// that died with its timer.
//
// Access is permission.DoNotDisturb, which the hook watches and never asks
// for. A timer started without it simply runs; if the user grants it while the
// timer is running, Do Not Disturb comes on when they return to the app. On iOS
// and in a browser it is Unavailable and nothing is sent.
//
// The ring itself is not held back: the session ends with the timer, and lets
// alarms and media through besides.
//
// # Off screen
//
// With Notify, moving to the background hands a running timer to the OS as a
// core.LocalNotification at EndsAt, posted as an alarm so that it rings rather
// than chimes where the app may ring (UseAlarms, "A ringing screen", describes
// both and applies here). The app stands down while the OS has it. On the way
// back a notification still to come is cancelled, one that rang is left for
// the user, and OnDone is told. Opening the app from a notification that is
// still ringing moves the ring into the app: Ringing() reports it and the
// notification is cancelled.
//
// Without Notify the app rings by itself or not at all: on iOS, which suspends
// a backgrounded app, a timer that ends off screen rings when the app returns.
//
// # A timer that ended while the app was closed
//
// An app that saves its timer can mount one whose end has passed. OnDone is
// told and nothing rings: the user has either heard it from the OS or is
// looking at the app now.
func UseTimer(ctx *core.Context, t timer.Timer, opts TimerOptions) TimerRinger {
	// Beside the record's slot, unconditionally: the status is needed to
	// decide what to send, and a hook may not depend on what the timer asks.
	access := UsePermissionLive(ctx, permission.DoNotDisturb)

	slot := core.NewState(ctx, &timerRecord{wake: make(chan struct{}, 1)})
	rec := slot.Get()
	ringer := TimerRinger{rec: rec, ctx: ctx, access: access}

	rec.mu.Lock()
	changed := rec.t != t || rec.access != access || rec.opts.Notify != opts.Notify
	rec.t, rec.opts, rec.access = t, opts, access
	alreadyRunning := rec.started
	rec.started = true
	var missed *timer.Timer
	if !alreadyRunning {
		rec.away = core.CurrentLifecycle() == core.LifecycleBackground
		rec.sweepOnReturn = rec.away
		if t.Done(time.Now()) && !rec.reported.Equal(t.EndsAt) {
			rec.reported = t.EndsAt
			missed = &t
		}
	}
	sweepNow := !rec.away
	rec.mu.Unlock()

	if alreadyRunning {
		if changed {
			rec.nudge()
		}
		return ringer
	}

	// Ahead of the lifecycle subscription, so the sweep reaches the host
	// before anything this record posts; see UseAlarms.
	if sweepNow {
		rec.sweepPrevious()
	}
	stopLifecycle := core.OnLifecycle(func(state core.LifecycleState) {
		if done := rec.setAway(state == core.LifecycleBackground, time.Now()); done != nil {
			rec.report(*done)
			ctx.RequestRender()
		}
	})
	stopRingingTaps := core.OnRingingAlarmTap(func(id string) {
		if rec.takeOver(id, time.Now()) {
			ctx.RequestRender()
			rec.nudge()
		}
	})

	closed := make(chan struct{})
	ctx.OnClose(func() {
		close(closed)
		stopLifecycle()
		stopRingingTaps()
		rec.mu.Lock()
		rec.started = false
		rec.silence()
		rec.mu.Unlock()
		rec.stopQuiet()
	})

	go rec.watch(ctx, closed, missed)
	return ringer
}

// nudge wakes the goroutine, or does nothing if a wake is already waiting.
func (r *timerRecord) nudge() {
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

// watch is the hook's goroutine; see timerRecord for what it waits on.
func (r *timerRecord) watch(ctx *core.Context, closed <-chan struct{}, missed *timer.Timer) {
	if missed != nil {
		r.report(*missed)
		ctx.RequestRender()
	}
	for {
		now := time.Now()
		done, changed := r.check(now)
		// Before OnDone, so Do Not Disturb is off by the time the app hears
		// that the timer it was for is over.
		r.sync(now)
		if done != nil {
			r.report(*done)
		}
		if changed {
			ctx.RequestRender()
		}

		// A nil channel never delivers: with nothing to wait for but a
		// render, the select below sleeps on wake and closed alone.
		var beat <-chan time.Time
		var clock *time.Timer
		if wait, ok := r.nextCheck(now); ok {
			clock = time.NewTimer(wait)
			beat = clock.C
		}
		select {
		case <-closed:
		case <-r.wake:
		case <-beat:
		}
		if clock != nil {
			clock.Stop()
		}
		// Asked separately because select picks at random among ready cases,
		// and a closed hook must not run another check.
		select {
		case <-closed:
			return
		default:
		}
	}
}

// report calls the latest OnDone. It is app code on a goroutine of this
// hook's or the host's, where a panic would end the process; see core.Safely.
func (r *timerRecord) report(t timer.Timer) {
	r.mu.Lock()
	onDone := r.opts.OnDone
	r.mu.Unlock()
	if onDone != nil {
		core.Safely("UseTimer OnDone", func() { onDone(t) })
	}
}

// check advances the record to now. It returns the timer if it finished on
// this check, and whether anything a render shows changed. Separated from the
// goroutine so tests can drive it with chosen instants.
//
// A level is tested, not an edge: "at or past the deadline, and that deadline
// not handled yet". So a late check cannot miss the end, however late it is.
func (r *timerRecord) check(now time.Time) (done *timer.Timer, changed bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.started {
		// Closed while the goroutine was between waking and here.
		return nil, false
	}
	if r.ringing != nil {
		if now.Sub(r.ringSince) >= ringForOrDefault(r.opts.RingFor) {
			r.silence()
			changed = true
		} else if beat := now.Sub(r.ringSince) / time.Second; beat > r.ringBeat {
			// Once per second of ringing, not once per check: a render wakes
			// this goroutine too, and the one OnDone causes comes right after
			// the first pulse.
			r.ringBeat = beat
			r.opts.ring().keep(r.ringSince, now)
		}
	}
	if !r.t.Done(now) || r.reported.Equal(r.t.EndsAt) {
		return nil, changed
	}
	if r.osHasIt() {
		// Ringing as a notification; setAway reports it on the way back.
		return nil, changed
	}
	r.reported = r.t.EndsAt
	finished := r.t
	// A timer restarted while its last run still rings can finish again: the
	// new ring replaces the old one.
	r.silence()
	r.startRing(finished, now)
	return &finished, true
}

// osHasIt reports whether the OS holds a notification for the timer's current
// deadline. Called with mu held.
func (r *timerRecord) osHasIt() bool {
	return r.posted != "" && r.postedFor.Equal(r.t.EndsAt)
}

// nextCheck is how long the goroutine may sleep, and false for "until a render
// wakes it".
//
// Counting, that is the deadline or the next whole second, whichever is first.
// The deadline alone would do on a phone that never sleeps; a Go timer runs on
// the monotonic clock, which stops with the device, so one set ten minutes out
// would fire late by however long the phone slept. A second is the most a wait
// here can be wrong by.
func (r *timerRecord) nextCheck(now time.Time) (time.Duration, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case r.ringing != nil:
		// Whole seconds since the ring began, the phase ring.keep counts in.
		return time.Second - now.Sub(r.ringSince)%time.Second, true
	case r.t.Running() && !r.reported.Equal(r.t.EndsAt):
		second := untilNextBoundary(now, time.Second)
		if left := r.t.Remaining(now); left > 0 && left < second {
			return left, true
		}
		return second, true
	}
	return 0, false
}

// startRing begins ringing for t. Called with mu held.
func (r *timerRecord) startRing(t timer.Timer, now time.Time) {
	r.ringing, r.ringSince, r.ringBeat = &t, now, 0
	r.opts.ring().start()
}

// silence stops the ring, if there is one, and tells the host that a ring the
// app took over is answered. Called with mu held.
func (r *timerRecord) silence() {
	if r.takeover != "" {
		core.AlarmAnswered(r.takeover)
		r.takeover = ""
	}
	if r.ringing == nil {
		return
	}
	r.ringing = nil
	r.opts.ring().stop()
}

// setAway records a move into or out of the background and gives the timer to
// the OS or takes it back; see "Off screen" on UseTimer. It returns the timer
// if the OS rang it while the app was away.
//
// The host is told from here rather than by waking the goroutine: iOS suspends
// the process moments after this callback returns, and a notification not
// posted by then is a ring that never happens.
func (r *timerRecord) setAway(away bool, now time.Time) (done *timer.Timer) {
	r.mu.Lock()
	if r.away == away {
		r.mu.Unlock()
		return nil
	}
	r.away = away
	sweep := !away && r.sweepOnReturn
	if away {
		// The app was on screen, so the ring has been seen; its sound would
		// otherwise play on from a hidden app, or freeze.
		r.silence()
	} else {
		r.sweepOnReturn = false
		if r.t.Done(now) && r.osHasIt() && !r.reported.Equal(r.t.EndsAt) {
			r.reported = r.t.EndsAt
			finished := r.t
			done = &finished
		}
	}
	r.mu.Unlock()

	if sweep {
		r.sweepPrevious()
	}
	r.sync(now)
	r.nudge()
	return done
}

// takeOver moves a ring the OS is making into the app, when id is this
// timer's. It reports whether there is anything new to render. See
// UseAlarms' takeOver, which this follows.
//
// Only the ID has to match, not the deadline: by now OnDone may have reset the
// timer, and the ring is for its label and length.
func (r *timerRecord) takeOver(id string, now time.Time) bool {
	r.mu.Lock()
	if !strings.HasPrefix(id, timerHostID(r.t.ID)+".") {
		r.mu.Unlock()
		return false
	}
	r.takeover = id
	started := r.ringing == nil
	if started {
		r.startRing(r.t, now)
	}
	r.mu.Unlock()
	core.CancelNotification(id)
	return started
}

// sweepPrevious cancels a notification a previous process left with the OS.
// The reply is not needed: a timer that ended while the app was closed says so
// itself, by its EndsAt.
func (r *timerRecord) sweepPrevious() {
	r.mu.Lock()
	prefix := timerHostID(r.t.ID) + "."
	r.mu.Unlock()
	core.SweepNotifications(prefix, nil)
}

// sync brings what the host holds — one notification, one Do Not Disturb
// session — into line with the timer. It works out what each should be now and
// sends the difference, so any caller may run it at any time.
func (r *timerRecord) sync(now time.Time) {
	r.syncMu.Lock()
	defer r.syncMu.Unlock()

	r.mu.Lock()
	if !r.started {
		// The hook has closed. Sending now would turn Do Not Disturb back on
		// after stopQuiet turned it off, with nobody left to end it. A sync
		// that got past this line before the close is no trouble: stopQuiet
		// waits for syncMu, so it has the last word.
		r.mu.Unlock()
		return
	}
	cancel, post := r.planNotification(now)
	quiet, known := r.wantQuiet(now)
	id := timerHostID(r.t.ID)
	r.mu.Unlock()

	// Outside mu: nothing about the host should be able to wait on a lock a
	// render takes.
	if cancel != "" {
		core.CancelNotification(cancel)
	}
	if post != nil {
		core.PostNotification(*post)
	}

	if !known || (r.quietSent && quiet == r.quiet) {
		return
	}
	if quiet == (quietSession{}) {
		// The first message may be a stop for a session this process never
		// started; see "Do Not Disturb for the length of the timer".
		if r.quiet.id != "" {
			id = r.quiet.id
		}
		core.StopDoNotDisturb(id)
	} else {
		core.SetDoNotDisturb(quiet.id, time.UnixMilli(quiet.until), quiet.set)
	}
	r.quiet, r.quietSent = quiet, true
}

// planNotification decides what the OS should hold, records it, and returns
// what to cancel and post to get there. Called with mu held.
func (r *timerRecord) planNotification(now time.Time) (cancel string, post *core.LocalNotification) {
	var want time.Time
	if r.away && r.opts.Notify && r.t.Running() {
		want = r.t.EndsAt
	}
	if want.Equal(r.postedFor) {
		return "", nil
	}
	if r.posted != "" && r.postedFor.After(now) {
		// Still to come. One whose time has passed is on screen, and is the
		// user's to dismiss.
		cancel = r.posted
	}
	r.posted, r.postedFor = "", time.Time{}
	if !want.After(now) {
		return cancel, nil
	}
	title, body := r.opts.notifyText(r.t)
	r.posted = timerHostID(r.t.ID) + "." + strconv.FormatInt(want.UnixMilli(), 10)
	r.postedFor = want
	return cancel, &core.LocalNotification{
		ID: r.posted, Title: title, Body: body, At: want,
		// No Snooze: a timer's ring is stopped, not put off.
		Alarm: &core.NotificationAlarm{RingFor: ringForOrDefault(r.opts.RingFor)},
	}
}

// wantQuiet is the Do Not Disturb session the timer calls for now, or the zero
// session for none. known is false while there is nothing to tell the host: the
// permission check has not come back, or the platform cannot do it. Called with
// mu held.
//
// Waiting out Unknown matters at launch. A timer read back from disk may be
// running with Do Not Disturb still on from the last process, and "off, then
// on" in the time a check takes would let through whatever arrived between.
func (r *timerRecord) wantQuiet(now time.Time) (want quietSession, known bool) {
	if r.access == permission.Unknown || r.access == permission.Unavailable {
		return quietSession{}, false
	}
	if r.access == permission.Granted && r.t.DoNotDisturb.On && r.t.Running() && !r.t.Done(now) {
		want = quietSession{
			id:    timerHostID(r.t.ID),
			until: r.t.EndsAt.UnixMilli(),
			set:   r.t.DoNotDisturb.Normalize(),
		}
	}
	return want, true
}

// stopQuiet ends a session this record started, for a hook that is closing:
// with nothing left to watch the timer, nothing should be keeping the phone
// silent for it.
func (r *timerRecord) stopQuiet() {
	r.syncMu.Lock()
	defer r.syncMu.Unlock()
	if r.quiet.id != "" {
		core.StopDoNotDisturb(r.quiet.id)
	}
	// Forgotten, so a re-mount over the same context sends its state again.
	r.quiet, r.quietSent = quietSession{}, false
}
