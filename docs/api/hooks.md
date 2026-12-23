# Package hooks

```go
import "github.com/rohanthewiz/grmob/hooks"
```

Package hooks is the layer of conveniences built on core's state slots: effects, timers, memoisation, a reducer, and read-only views of the things the host reports asynchronously (audio status, location, lifecycle, permission decisions).

Everything here is built from [core.NewState](core-views.md#func-newstate) and [core.Context.OnClose](core-views.md#func-context-onclose) and could be written by an app instead. What the package adds is the part that is easy to get wrong — deciding when to re-run, and cleaning up when the context closes.

## Slots, and therefore order

Every hook here occupies one or more of the calling context's slots, and slots are positional (see [core.NewState](core-views.md#func-newstate)). So the rules of hooks apply to this package exactly as they do to core's: call them unconditionally, in the same order, on every pass. A hook behind an \`if\` does not merely skip itself; it shifts every hook after it onto the wrong slot.

## Dependencies

	UseEffect(ctx, fn)             once, when the slot first mounts
	UseEffect(ctx, fn, a, b)       on mount, and when a or b changes from the
	                               last pass
	UseAsync(ctx, fetch, a, b)     the same schedule, with the run before it
	                               cancelled and its answer dropped

Comparison is by value equality on the dependency list. A dependency that is a function value or a freshly built slice compares unequal every pass, which turns a conditional effect into an unconditional one — silently, since the effect still does the right thing, just far more often than intended.

## Timers hold the latest closure

[UseInterval](#func-useinterval) and [UseTimeout](#func-usetimeout) re-bind their function on every pass, so the callback that eventually fires is the one from the most recent render and sees current state rather than the state of the pass that started the timer. Both stop themselves when the context closes, which is what makes a ticker inside a screen safe to leave to the navigator.

## Async work

[UseEffect](#func-useeffect) runs its function on a goroutine and forgets it: nothing cancels a fetch whose deps have moved on, and a slow answer for the old deps can land after a fast one for the new. [UseAsync](#func-useasync) is the fetch shape with both handled. It hands fn a context that is cancelled when the deps change, on Reload and on close, keeps only the latest run's answer, and returns Data, Err and Loading for the screen to branch on.

## Index

- [Variables](#variables) — `ErrAsyncPanicked`
- [`func UseAudio`](#func-useaudio)
- [`func UseCart`](#func-usecart)
- [`func UseEffect`](#func-useeffect)
- [`func UseHeading`](#func-useheading)
- [`func UseInterval`](#func-useinterval)
- [`func UseIntervalWhile`](#func-useintervalwhile)
- [`func UseLifecycle`](#func-uselifecycle)
- [`func UseLocation`](#func-uselocation)
- [`func UseLocationWhen`](#func-uselocationwhen)
- [`func UseMemo`](#func-usememo)
- [`func UseNow`](#func-usenow)
- [`func UsePermission`](#func-usepermission)
- [`func UsePermissionLive`](#func-usepermissionlive)
- [`func UseReducer`](#func-usereducer)
- [`func UseTimeout`](#func-usetimeout)
- [`func UseTimeoutWhile`](#func-usetimeoutwhile)
- [`func UseWindow`](#func-usewindow)
- [`type AlarmOptions`](#type-alarmoptions)
- [`type AlarmRinger`](#type-alarmringer)
    - [`func UseAlarms`](#func-usealarms)
    - [`func (AlarmRinger) Dismiss`](#func-alarmringer-dismiss)
    - [`func (AlarmRinger) Ringing`](#func-alarmringer-ringing)
    - [`func (AlarmRinger) Snooze`](#func-alarmringer-snooze)
    - [`func (AlarmRinger) Snoozed`](#func-alarmringer-snoozed)
- [`type Async`](#type-async)
    - [`func UseAsync`](#func-useasync)
- [`type Debouncer`](#type-debouncer)
    - [`func UseDebounce`](#func-usedebounce)
    - [`func (*Debouncer) Call`](#func-debouncer-call)
    - [`func (*Debouncer) Cancel`](#func-debouncer-cancel)
    - [`func (*Debouncer) Pending`](#func-debouncer-pending)
- [`type TimerOptions`](#type-timeroptions)
- [`type TimerRinger`](#type-timerringer)
    - [`func UseTimer`](#func-usetimer)
    - [`func (TimerRinger) Dismiss`](#func-timerringer-dismiss)
    - [`func (TimerRinger) DoNotDisturbAccess`](#func-timerringer-donotdisturbaccess)
    - [`func (TimerRinger) Ringing`](#func-timerringer-ringing)

## Variables

ErrAsyncPanicked is the Err of a run whose function panicked. The panic itself is recovered and logged with its stack (and reported as a handler-panic concern under debug mode), as core.Safely does for every hook goroutine; the screen gets an error it can show and a Reload it can offer.

```go
var ErrAsyncPanicked = errors.New("hooks.UseAsync: the function panicked (the panic and its stack are in the log)")
```

<small>[hooks/async.go:46](https://github.com/rohanthewiz/grmob/blob/master/hooks/async.go#L46)</small>

## Functions

### func UseAudio

```go
func UseAudio(ctx *core.Context) core.AudioStatus
```

UseAudio returns the player's current status and re-renders the app on every change to it — a position tick, a pause, an error. It is how a screen with transport controls stays live:

	status := hooks.UseAudio(ctx)
	label := "Play"
	if status.State == core.AudioPlaying { label = "Pause" }
	core.Button(label, core.AudioToggle)

The subscription is taken on the hook's first render and released when the context tree is closed (ctx.Close, normally via render.Manager.Close), not when the component leaves the view tree — hooks have no unmount signal today, the same limit UseInterval carries. The cost of a stale subscription is one redundant RequestRender per status tick, coalesced by the manager into a pass that diffs to nothing; it is not a leak of anything the user can see.

The status itself is not copied into a hook slot: core keeps one record for the process (core.CurrentAudioStatus), and reading it at render time is what makes every subscriber see the same tick. The slot only remembers that this component already subscribed, so re-renders do not stack subscriptions.

<small>[hooks/audio.go:42](https://github.com/rohanthewiz/grmob/blob/master/hooks/audio.go#L42)</small>

### func UseCart

```go
func UseCart(ctx *core.Context, s *cart.Store) cart.Quote
```

UseCart returns the store's cart, priced, and re-renders the calling component whenever the cart changes, from this screen or any other:

	q := hooks.UseCart(ctx, store)
	return core.Column(
	    comps.CartList{Items: q.Cart.Items, Currency: q.Currency,
	        OnQuantity: store.SetQuantity, OnRemove: store.Remove},
	    comps.CartSummary{Quote: q},
	)

It is the bridge cart.Store's doc describes: the cart outlives every screen, so it lives in the store, and each screen that shows it calls this once per pass. A product page and an app bar badge each calling UseCart on the same store stay in step without passing anything between them.

#### One slot, every pass

The hook takes one slot, so the hook rules apply: call it unconditionally. The store may change between passes (a sign-in swaps the account's cart); the slot moves its subscription to the new one. A nil store returns an empty Quote and subscribes to nothing.

#### When the subscription ends

As with every hook here, on the context's Close, not when the component leaves the tree: a screen pushed on the navigation stack lets go when its frame is popped. A subscription costs a map entry and a RequestRender per change, so one outliving its screen is harmless.

<small>[hooks/cart.go:95](https://github.com/rohanthewiz/grmob/blob/master/hooks/cart.go#L95)</small>

### func UseEffect

```go
func UseEffect(ctx *core.Context, effect func(), deps ...any)
```

UseEffect runs effect when the hook first mounts and again whenever deps change between renders (compared with reflect.DeepEqual). With no deps it runs exactly once for the lifetime of the slot.

The effect runs on its own goroutine so a slow effect cannot stall the render pass; anything it changes via State.Set reaches the screen through the normal RequestRender → push-channel path.

Nothing stops a running effect: not a deps change, not the tree closing. For a fetch, where a superseded request should be cancelled and its late answer ignored, use UseAsync, which does both.

<small>[hooks/effect.go:41](https://github.com/rohanthewiz/grmob/blob/master/hooks/effect.go#L41)</small>

### func UseHeading

```go
func UseHeading(ctx *core.Context) core.Heading
```

UseHeading turns the compass on for as long as this component is mounted, and re-renders on every meaningful change to the reading:

	h := hooks.UseHeading(ctx)
	if !h.Available && h.Received {
	    return comps.EmptyState{Hint: "This device has no compass"}
	}
	return comps.Compass{Heading: h.Magnetic, ShowDegrees: true}

#### What it owns

Two things, taken together on the first render and released together on close: a core.OnHeading subscription, and one reference on the sensor (core.StartHeading). The reference is the half that matters — the sensor costs battery while it runs, so a screen that shows a compass must be the thing that turns it off, and "while this component is mounted" is the only scope that reliably describes when nobody is looking at it any more.

Because core refcounts Start/Stop, two components may each call UseHeading and each release independently; the magnetometer stops when the second one lets go, not the first.

#### The mount/unmount limit, and why it is worse here

The subscription is taken on the hook's first render and released when the context tree is closed (ctx.Close, normally via render.Manager.Close), not when the component leaves the view tree — hooks have no unmount signal today, the same limit UseAudio and UseInterval carry.

For those two the cost is a redundant render that diffs to nothing. Here it is a sensor left running, which is a battery cost a user can measure, so it is worth saying plainly what the workaround is: put a compass on its own navigation route. A route's frame has its own cleanup registry (see core/cleanup.go) and popping it closes that registry, which releases the reference for real.

#### One redundant render at mount

The subscription is taken \*before\* core.StartHeading, so the hook hears the sensor coming on and asks for a render it does not strictly need: the pass that mounted it already read the post-Start value. That extra pass diffs to nothing, and the ordering it buys is worth more than it costs.

The alternative — start, then subscribe — drops any reading that lands in the gap, and the reading most likely to land there is the one that matters most: a host with no compass answers \`available: false\` immediately and then never speaks again. Missing that single event leaves a screen waiting on a reading that is never coming, with nothing in any log. Missing a heading tick costs 66 milliseconds of staleness that the next tick repairs.

#### Why the reading is not stored in the slot

core keeps one record for the process (core.CurrentHeading) and reading it at render time is what makes every subscriber see the same tick. The slot only remembers that this component already started the sensor, so re-renders do not stack references — which, with refcounting, would be a leak that never reaches zero.

<small>[hooks/heading.go:78](https://github.com/rohanthewiz/grmob/blob/master/hooks/heading.go#L78)</small>

### func UseInterval

```go
func UseInterval(ctx *core.Context, fn func(), interval time.Duration)
```

UseInterval invokes fn every interval for as long as the app lives. The ticker starts on the hook's first render; later renders only refresh the callback closure, so ticks always run the latest one (with the current render's state captures) rather than the closure from the mount render. The interval duration itself is fixed by the first render — a changed duration on a re-render is ignored, matching the original behavior.

The ticker is owned by the context tree: it stops when the tree is closed (ctx.Close, normally reached via render.Manager.Close), not when the component leaves the view tree — hooks have no unmount signal today.

<small>[hooks/interval.go:51](https://github.com/rohanthewiz/grmob/blob/master/hooks/interval.go#L51)</small>

### func UseIntervalWhile

```go
func UseIntervalWhile(ctx *core.Context, active bool, fn func(), interval time.Duration)
```

UseIntervalWhile is UseInterval with an off switch the render controls: a tick calls fn and requests a render only while the most recent render passed active = true. A paused tick does nothing at all — no fn, no render pass.

	hooks.UseIntervalWhile(ctx, loading, func() { angle.Set(angle.Get() + 30) }, 80*time.Millisecond)

#### Why a second hook rather than a no-op fn

UseInterval requests a render after every tick, because it cannot know whether fn changed anything. That is right for a clock and wrong for a widget that is only sometimes animating: a spinner written on UseInterval with an \`if !active { return }\` inside fn still costs the whole app a render pass every tick for as long as the process lives (hooks have no unmount signal, so the ticker outlives the spinner's visibility). Here the pause is read on the ticker goroutine before either call, so an idle widget costs one goroutine wake per interval and nothing else.

#### What it does not change

The hook still occupies one slot and must be called unconditionally in a stable position; the ticker still starts on the first render (even a paused one) and stops only on ctx.Close. The duration is fixed by the first render, as with UseInterval. Resuming is not immediate: the first effective tick arrives on the ticker's next beat after a render passes active = true.

<small>[hooks/interval.go:79](https://github.com/rohanthewiz/grmob/blob/master/hooks/interval.go#L79)</small>

### func UseLifecycle

```go
func UseLifecycle(ctx *core.Context) core.LifecycleState
```

UseLifecycle returns whether the app is on screen and re-renders the app on every transition. It is how a screen reacts to being foregrounded — the reconnect-on-resume case that put the event on the roadmap:

	state := hooks.UseLifecycle(ctx)
	hooks.UseEffect(ctx, func() { if state == core.LifecycleActive { conn.Resume() } }, state)

A component that only needs to \*act\* on the transition, not re-render for it, can subscribe with core.OnLifecycle from wherever it owns the connection instead; this hook is for the tree.

The subscription is taken on the hook's first render and released when the context tree is closed (ctx.Close, normally via render.Manager.Close), not when the component leaves the view tree — hooks have no unmount signal today, the same limit UseInterval and UseAudio carry. The cost of a stale subscription is one redundant RequestRender per transition, coalesced by the manager into a pass that diffs to nothing.

The state itself is not copied into a hook slot: core keeps one record for the process (core.CurrentLifecycle), and reading it at render time is what makes every subscriber see the same transition. The slot only remembers that this component already subscribed.

<small>[hooks/lifecycle.go:41](https://github.com/rohanthewiz/grmob/blob/master/hooks/lifecycle.go#L41)</small>

### func UseLocation

```go
func UseLocation(ctx *core.Context) core.Location
```

UseLocation turns the device's positioning on for as long as this component is mounted, and re-renders when the fix meaningfully changes:

	loc := hooks.UseLocation(ctx)
	switch {
	case !loc.Received:  return comps.Skeleton{}          // acquiring
	case !loc.Available: return comps.EmptyState{Hint: loc.Error}
	default:             return comps.StaticMap{Lat: loc.Lat, Lng: loc.Lng}
	}

It is UseHeading with a different sensor, and every argument in that hook's doc applies here — the refcounted Start/Stop, the subscribe-before-start ordering, why the reading is not kept in the slot. What follows is only what differs, and the two differences are the two expensive things about location.

#### Ask for the permission first

Every platform gates location, and the dialog is the expected path rather than an exception. This hook does not ask: it starts the sensor, the host asks the OS if it must, and a refusal comes back as Available: false with a reason. Which means that on an \*undecided\* permission, mounting a component that calls this hook is what puts the system dialog on screen — a side effect of a screen appearing, which is the surest way to spend an app's one chance at a yes.

So a screen that can be reached cold draws the permission's state beside the fix, and asks from a gesture:

	status := hooks.UsePermissionLive(ctx, permission.Location)
	loc := UseLocation(ctx)          // unconditionally — see below

	switch status {
	case permission.Granted:     return readout(loc)
	case permission.Prompt:      return askButton()      // permission.Request
	case permission.Denied:      return settingsHint()
	case permission.Unavailable: return nil
	default:                     return comps.Skeleton{}
	}

#### Both hooks run on every pass, and the branch is about drawing

This example used to read \`case permission.Granted: return mapScreen(ctx)\` with the hook inside mapScreen, which is a hook inside a conditional. Hook slots are handed out by call position (core.NewState), so an arm turning on or off moves every slot after it and the component starts reading somebody else's state. core/debug.go's cursor audit names that failure, and examples/tutorial's TestMain turns the audit on — which is how the shape got corrected: lesson 4.12 could not be written the way this doc described it.

The consequence is that mounting the screen starts the sensor. What gates that is the \*route\*: this hook's reference is released when the route frame is popped, so a screen the user navigated to is a screen the user asked for. A feature that must not ask until a tap goes behind a button that navigates.

A screen that cannot be its own route — a settings pane with a map preview beside the permission toggle — wants UseLocationWhen instead: the same one slot on every pass, with the sensor following a flag the caller owns.

The hook is deliberately not the thing that enforces a permission check. A hook that refused to start until a permission was granted would be a second authorization policy living in the wrong package, and it would be wrong for the app that genuinely wants the OS to ask at that moment — a "find my nearest branch" button, where the dialog \*is\* the response to the tap.

#### A refusal is not the end of it

The grant usually arrives after this hook has already run, because the tap that asks for it is on this screen. Both native hosts keep a refused start open and re-arm it when the permission answer changes, so no remount is needed — see LocationSensor.kt's awaitingPermission. The re-armed start says \`acquiring: true\` before any fix exists (core.LocationAcquiring), so the record goes back to Active-with-nothing-received rather than carrying the old reason through the whole acquisition window: the example above draws its Skeleton arm, which is what it always meant to.

#### Leaving the screen has to actually release it

The mount/unmount limit UseHeading describes is the same here and the cost is higher: a hook's subscription is released when the context tree is closed rather than when the component leaves the view tree, so a GPS left running is a battery cost a user can measure and attribute to this app.

The workaround is the same and the reason to take it seriously is not: put a location-reading screen on its own navigation route. A route's frame has its own cleanup registry (core/cleanup.go), and popping it releases the reference for real.

<small>[hooks/location.go:162](https://github.com/rohanthewiz/grmob/blob/master/hooks/location.go#L162)</small>

### func UseLocationWhen

```go
func UseLocationWhen(ctx *core.Context, want bool) core.Location
```

UseLocationWhen is UseLocation with a switch: the sensor runs while \`want\` is true and is released when it goes false, and the hook occupies ONE slot either way.

	status := hooks.UsePermissionLive(ctx, permission.Location)
	loc := hooks.UseLocationWhen(ctx, status == permission.Granted)

#### What it is for, which is not saving a Start call

UseLocation's own doc has a paragraph about mounting a screen being what puts the system dialog on screen, and an instruction: put such a screen behind a navigation route, because the route frame is what releases the reference. That is honest and it costs a screen — a settings pane that shows a map \*preview\* beside a permission toggle cannot be its own route, and today it either prompts on mount or does not use the hook.

The alternative a caller reaches for is the one thing the hook rules forbid:

	if granted {                       // WRONG
	    loc = hooks.UseLocation(ctx)
	}

Hook slots are handed out by call position (core.NewState), so an arm turning on or off moves every slot after it and the component starts reading somebody else's state — core/debug.go's cursor audit reports exactly this. The flag is the same intent with the call site held still: one NewState, every pass, whatever the answer.

#### It is still not an authorization policy

The flag is the caller's, and it does not have to be a permission — "the map tab is the visible one", "the user asked to be followed", "the app is in the foreground" are all it. This hook has no opinion about what makes \`want\` true, which is the same refusal UseLocation makes for the same reason: a hook that read a permission itself would be a second authorization policy living in the wrong package, and wrong for the app that wants the OS to ask at that moment.

#### Flipping it is cheap, and stopping is real

A false flag releases this slot's reference through the same path a Close takes, so the GPS goes off when the last holder lets go — which is the release UseLocation's own doc says a mounted component cannot do without a route change. A true flag re-subscribes and starts again; core.StartLocation is reference-counted, so a sibling still holding it keeps the sensor up and this slot merely rejoins.

What does not come back is anything the sensor said while the flag was false: core keeps the last fix, so the record a re-enabled hook reads is the last position the device reported, which may be old. Location.Received and Location.Active are what say whether it is being refreshed.

<small>[hooks/location.go:217](https://github.com/rohanthewiz/grmob/blob/master/hooks/location.go#L217)</small>

### func UseMemo

```go
func UseMemo[T any](ctx *core.Context, compute func() T, deps ...any) T
```

UseMemo returns the result of compute, recomputing it only when deps change between renders (compared with reflect.DeepEqual). With no deps it computes exactly once for the lifetime of the slot — the same mount-once rule UseEffect follows for a depless effect.

It exists for work that is expensive relative to a render pass — parsing, sorting or filtering a large slice, building a derived index — since a render function is re-run in full on every pass:

	visible := hooks.UseMemo(ctx, func() []Todo {
	    return filterAndSort(todos.Get(), filter.Get())
	}, todos.Get(), filter.Get())

Two things it deliberately is not:

  - It is not a correctness tool. compute must be pure, and callers must treat the returned value as read-only — the same value is handed back on every cache hit, so mutating it corrupts later renders.
  - There is no UseCallback counterpart. Memoizing a closure only pays off in a framework that skips subtrees on unchanged prop identity; here the reconciler diffs the rendered tree instead, so a stable closure buys nothing.

compute runs inline on the render goroutine (not on its own goroutine like UseEffect) because its result is needed to build this pass's view.

<small>[hooks/memo.go:51](https://github.com/rohanthewiz/grmob/blob/master/hooks/memo.go#L51)</small>

### func UseNow

```go
func UseNow(ctx *core.Context, every time.Duration) time.Time
```

UseNow returns the current time and re-renders every time it crosses a boundary of every — each second for time.Second, the top of each minute for time.Minute:

	now := hooks.UseNow(ctx, time.Second)
	comps.AnalogClock{Time: now, ShowSeconds: true}

#### Why the clock widgets do not call this themselves

comps.DigitalClock and comps.AnalogClock take a time.Time and hold no hooks, the same split as comps.Compass and UseHeading. A widget that ticked itself would be a hook caller (render it unconditionally, or its slots shift), could not be tested at a fixed instant, and could not show anything but "now here" — a world clock, a stopwatch or a replay all want to hand over a different time. The app also gets to decide the render rate: a clock without a second hand needs one pass a minute, not sixty.

#### Why not UseInterval

UseInterval's ticker starts at mount, so a one-second ticker is some fixed fraction of a second out of phase with the wall clock for the life of the app. A clock driven that way changes its seconds digit up to 999 ms after the phone's status bar does, which is visible when both are on screen. UseNow instead sleeps until the next boundary every time:

	wall clock   ──|────────|────────|────────|──   boundaries of every
	mount           ▲
	UseInterval     ·────────·────────·────────·    fixed phase from mount
	UseNow                  ·────────·────────·    re-aimed at each boundary

Recomputing the delay on every tick (rather than one ticker started at the first boundary) also absorbs timer lateness and wall-clock adjustments, so the phase cannot drift over a long-running session.

Boundaries are those of time.Truncate, i.e. multiples of every since the zero time in UTC. Seconds and minutes are therefore aligned in every time zone; an hour is aligned only in zones whose offset is a whole number of hours.

#### Limits shared with UseInterval

every \<= 0 means one second. The duration is fixed by the first render. The goroutine stops when the context tree is closed, not when the component leaves the view (hooks have no unmount signal), and restarts on a re-mount over the same context.

<small>[hooks/now.go:68](https://github.com/rohanthewiz/grmob/blob/master/hooks/now.go#L68)</small>

### func UsePermission

```go
func UsePermission(ctx *core.Context, p permission.Permission) permission.Status
```

UsePermission reports what the platform currently says about p, checking it once on mount and re-rendering whenever the answer changes:

	switch hooks.UsePermission(ctx, permission.Location) {
	case permission.Granted:
	    return mapView(ctx)
	case permission.Prompt:
	    return comps.Button{Label: "Use my location",
	        OnClick: func() { permission.Request(permission.Location) }}
	case permission.Denied:
	    return comps.EmptyState{Hint: "Location is off — turn it on in Settings"}
	default: // Unknown while the check is in flight, Unavailable on a device
	         // that cannot do it at all
	    return comps.Skeleton{}
	}

#### It checks and does not ask

The opening call is permission.Check, never permission.Request, and the difference is the whole reason the two are separate functions. A Check prompts nothing, so it is safe in a render pass; a Request run from one would put the OS dialog on screen as a side effect of drawing, at a moment the user did nothing to cause. That is the surest way to a permanent refusal, and a permanent refusal is much harder to undo than a permission never asked for. Requesting stays the caller's, from a gesture.

#### What the branches may not contain

Hooks. The switch above returns different subtrees per status, and a hook called inside one of those arms is a hook inside a conditional: slots are handed out by call position (core.NewState), so the arm turning on or off moves every slot after it and the component reads state that belongs to something else. core/debug.go's cursor audit reports it by name.

\`mapView(ctx)\` above is therefore only safe if mapView draws and does not hook. A branch that needs a sensor calls the sensor's hook \*beside\* this one, unconditionally, and uses the status to decide what to draw with it — see hooks.UseLocation, whose own doc used to get this wrong, and lesson 4.12 in examples/tutorial, which is the pair written out.

#### Unknown is a state the caller has to draw

The check is asynchronous, so the first pass returns permission.Unknown and a later one returns the platform's answer. That is not a wart to hide: on a slow shell the gap is visible, and a screen that treats Unknown as Denied flashes an error state before the permission it already has arrives. Draw a placeholder for it, as the example does.

A headless run — a Go test, a static export, any host that registered no system-event sink — resolves to Unavailable immediately rather than sitting on Unknown, so an app under test takes the "cannot do this" branch instead of the spinner. See permission.send for why that is the honest answer.

#### Coming back from Settings

A user can grant or revoke a permission in the system settings and return to the app, and no platform tells the app that happened. This hook does not re-check on foreground: it reports what the record says and asks once, on mount. UsePermissionLive is this hook plus the re-check, and its doc carries the argument for why the re-check is owned by the permission rather than by the screen — which is the objection that used to be written here, and the reason it no longer stands.

#### The mount/unmount limit

The subscription is taken on the hook's first render and released when the context tree is closed (ctx.Close, normally via render.Manager.Close), not when the component leaves the view tree — hooks have no unmount signal today, the same limit UseAudio, UseInterval and UseHeading carry. The cost here is the mild one: a subscription that outlives its screen asks for a render that diffs to nothing. Nothing is left running, because a permission query is a question and not a sensor.

<small>[hooks/permission.go:94](https://github.com/rohanthewiz/grmob/blob/master/hooks/permission.go#L94)</small>

### func UsePermissionLive

```go
func UsePermissionLive(ctx *core.Context, p permission.Permission) permission.Status
```

UsePermissionLive is UsePermission that also re-checks p every time the app returns to the foreground.

	switch hooks.UsePermissionLive(ctx, permission.Camera) {
	case permission.Granted:
	    return scanner(ctx)
	case permission.Denied:
	    return comps.EmptyState{
	        Hint:   "Camera is off",
	        Action: comps.Button{Label: "Open Settings", OnTap: openSettings},
	    }
	...
	}

That Denied branch is the whole reason this exists. It sends the user to the system settings, they flip the switch, and they come back — and with UsePermission the screen still says the camera is off, because nothing on any of the three platforms announces a permission change and the hook's one check already happened on mount. The screen is wrong until something else re-renders it, and the button that fixed the problem is the thing still telling the user it is broken.

#### What it costs, and why it is not per-screen

The re-check is permission.WatchForeground, which reference-counts by permission rather than by caller: five screens watching the camera produce one check per resume between them, and an app with no live watcher takes no lifecycle subscription at all. See that function's file for the argument — it is the one that used to keep this hook from existing.

A resume that changed nothing costs one system event out and one host event back, and stops there: permission.set notifies only on a change, so no subscriber runs and no render is requested. Only the resume that actually changed something reaches the screen.

#### The same rule about branches applies

\`scanner(ctx)\` above must not call hooks, for the reason UsePermission's "What the branches may not contain" gives: a hook in a status arm shifts every slot after it. A sensor's hook goes beside this call, not inside a branch of it.

#### Use this one by default

UsePermission is the narrower tool and stays for the screens that want it — a debug readout, a settings row rendered inside a sheet that cannot be left without unmounting it — but a screen that draws a Denied state and offers a way out of it wants this. The extra cost over UsePermission is one lifecycle subscription per process and one round trip per resume per kind.

The watch is released when the context tree is closed, the same mount/unmount limit UsePermission carries and for the same reason: hooks have no unmount signal. A watch that outlives its screen costs a check per resume that diffs to nothing.

<small>[hooks/permission.go:192](https://github.com/rohanthewiz/grmob/blob/master/hooks/permission.go#L192)</small>

### func UseReducer

```go
func UseReducer[S any, A any](ctx *core.Context, reducer func(S, A) S, initial S) (S, func(A))
```

UseReducer holds state that evolves through named actions instead of raw writes. It returns the current state for this render and a dispatch function; dispatch applies reducer to the live state and requests a render, exactly as State.Set does.

	type action int
	const (increment action = iota; reset)

	count, dispatch := hooks.UseReducer(ctx, func(s int, a action) int {
	    switch a {
	    case increment:
	        return s + 1
	    case reset:
	        return 0
	    }
	    return s
	}, 0)

	core.Button("+1", func() { dispatch(increment) })

Rules the implementation depends on:

  - reducer must be pure and must return a \*new\* state value rather than mutating the one it is given — earlier renders still hold the old value, and the reconciler diffs against the tree they produced.
  - reducer must not dispatch. It runs while the record's mutex is held, so a re-entrant dispatch deadlocks. Chain actions from an event handler or a hooks.UseEffect instead.
  - initial is evaluated on every render but only the first render's value is kept, the same as core.NewState.

dispatch is safe to call from any goroutine — timers, network handlers, a native event thread — and is stable enough to hand to child views for the life of the app: every render returns a fresh closure, but all of them write through the same record.

<small>[hooks/reducer.go:65](https://github.com/rohanthewiz/grmob/blob/master/hooks/reducer.go#L65)</small>

### func UseTimeout

```go
func UseTimeout(ctx *core.Context, fn func(), delay time.Duration)
```

UseTimeout invokes fn once, delay after the hook's first render. Renders while the timer is pending only refresh the closure (the fire runs the latest one); renders after it has fired do nothing. That last part is a deliberate change from the store-keyed version, which forgot a fired timeout and therefore re-armed it on whichever render happened to come next — a repeat schedule driven by unrelated render timing.

A pending timer is cancelled when the context tree is closed, so a Manager shutdown cannot leak a late fn call into a dead app.

<small>[hooks/interval.go:177](https://github.com/rohanthewiz/grmob/blob/master/hooks/interval.go#L177)</small>

### func UseTimeoutWhile

```go
func UseTimeoutWhile(ctx *core.Context, active bool, fn func(), delay time.Duration, deps ...any)
```

UseTimeoutWhile calls fn once, delay after a render first passes active = true. A render that passes active = false cancels a pending call, and the next render that passes true arms a fresh one. While active, a change in deps (compared with reflect.DeepEqual, as UseEffect does) restarts the delay.

	hooks.UseTimeoutWhile(ctx, visible, onTimeout, 4*time.Second, message)

	render:  active=false   true ──── true ──── true(deps changed) ── false
	timer:        ·         arm ───────────────  re-arm ───────────── cancel
	fn:           ·                  (fires once)          (fires once)

#### Why UseTimeout could not do this

UseTimeout arms on the first render and never again, which suits a splash screen and not a widget that is shown, hidden and shown again: a snackbar built on it would time out once for the life of the app. This hook is to UseTimeout what UseIntervalWhile is to UseInterval, with deps added because a snackbar whose message is replaced while it is up should get its full delay for the new message.

#### What it shares with the other timer hooks

It takes one slot and must be called unconditionally in a stable position. fn is refreshed every render and the fire runs the latest closure, then requests a render so the change reaches the screen with no native event in flight. A pending timer is cancelled when the context tree is closed.

<small>[hooks/interval.go:282](https://github.com/rohanthewiz/grmob/blob/master/hooks/interval.go#L282)</small>

### func UseWindow

```go
func UseWindow(ctx *core.Context) core.Window
```

UseWindow returns the app window's size and fold, and re-renders the app whenever either changes — a foldable unfolding, the hinge bending into tabletop, an iPad window resized in Split View, a browser window dragged wider:

	win := hooks.UseWindow(ctx)
	if win.WidthClass() == core.SizeCompact {
	    return listScreen
	}
	return comps.TwoPane{First: list, Second: detail}

Branch on WidthClass or Posture rather than on raw Width wherever a bucket will do: the report changes on every pixel of a window drag, but the tree only needs to change when a bucket does, and a component that renders from the bucket diffs to nothing in between.

The subscription is taken on the hook's first render and released when the context tree closes, with the same no-unmount-signal limit and the same harmless cost as UseLifecycle: a stale subscription asks for one render that diffs to nothing.

Like UseLifecycle the value is not copied into the slot; core keeps one record for the process (core.CurrentWindow) and reading it at render time is what makes every subscriber see the same report.

<small>[hooks/window.go:40](https://github.com/rohanthewiz/grmob/blob/master/hooks/window.go#L40)</small>

## Types

### type AlarmOptions

```go
type AlarmOptions struct {
	// OnRing is called once when an alarm starts ringing, including a snoozed
	// one coming back. With Notify, an alarm the OS rang while the app was in
	// the background is reported here when the app returns to the foreground,
	// and one it rang while the app was closed shortly after the app next
	// starts (see "Off screen" on UseAlarms). It runs on the alarm goroutine
	// or the host-event goroutine, never in a render: write
	// state with State.Set (which is goroutine-safe) rather than touching
	// anything a render owns. A one-time alarm (alarm.Alarm.Once) is the
	// app's to switch off here — the hook reports rings and never edits the
	// app's list.
	OnRing func(alarm.Alarm)

	// Sound is played through core's audio player while an alarm rings, and
	// restarted each time it reaches its end. An empty URL rings silently.
	//
	// core has one player (see core.AudioLoad), so a ringing alarm replaces
	// whatever the app was playing; it is not resumed afterwards.
	Sound core.AudioTrack

	// Haptics pulses the device every other second while an alarm rings.
	Haptics bool

	// Snooze is how long Snooze silences an alarm for; 0 means 9 minutes, the
	// length alarm clocks settled on when snooze was a mechanical cam.
	Snooze time.Duration

	// RingFor is how long an alarm rings unanswered before it stops by itself;
	// 0 means 10 minutes. An alarm that stops this way is dismissed, not
	// snoozed.
	RingFor time.Duration

	// Notify hands alarms to the OS while the app is off screen, so they ring
	// as notifications with the app suspended or closed. See "Off screen"
	// on UseAlarms. The app asks for permission.Notifications itself; without
	// it the OS drops the notifications silently.
	//
	// Each one is posted as an alarm (core.LocalNotification.Alarm, with this
	// Snooze and RingFor), so in an app built with `"alarms": true` that also
	// holds permission.Alarms it rings as a ringing screen rather than a
	// banner; see "A ringing screen" on UseAlarms.
	Notify bool

	// NotifyText writes a scheduled notification's title and body. Nil uses
	// the alarm's Label (or "Alarm") and its 12-hour time.
	NotifyText func(a alarm.Alarm) (title, body string)

	// NotifyGroup names this UseAlarms's notifications, so an app can run
	// more than one with Notify: each sweeps and cancels only its own group.
	// Empty is the default group. See "Off screen" on UseAlarms.
	//
	// A group is part of every notification id it schedules, so renaming one
	// strands what the old name scheduled until the OS fires it; pick a
	// constant.
	NotifyGroup string
}
```

AlarmOptions configures UseAlarms. Every field has a usable zero value.

<small>[hooks/alarms.go:16](https://github.com/rohanthewiz/grmob/blob/master/hooks/alarms.go#L16)</small>

### type AlarmRinger

```go
type AlarmRinger struct {
	// contains filtered or unexported fields
}
```

AlarmRinger is what UseAlarms returns: the ringing alarm, if any, and the two things a person can do about it.

<small>[hooks/alarms.go:122](https://github.com/rohanthewiz/grmob/blob/master/hooks/alarms.go#L122)</small>

#### func UseAlarms

```go
func UseAlarms(ctx *core.Context, alarms []alarm.Alarm, opts AlarmOptions) AlarmRinger
```

UseAlarms checks alarms every second while the app runs, and rings the ones that come due:

	alarms := core.NewState(ctx, []alarm.Alarm{...})
	ringer := hooks.UseAlarms(ctx, alarms.Get(), hooks.AlarmOptions{
	    Sound: core.AudioTrack{URL: "alarm.mp3", Title: "Alarm"},
	    Haptics: true,
	})
	if a, ok := ringer.Ringing(); ok {
	    return comps.AlarmRinging{Alarm: a, OnSnooze: ringer.Snooze, OnDismiss: ringer.Dismiss}
	}

##### Off screen

Without Notify this rings while the app is running and in the foreground, and not otherwise: iOS suspends a backgrounded app within seconds and Android may stop it (see core/notifications.go).

With Notify the OS takes over while the app is away:

	host reports     the hook
	───────────────  ─────────────────────────────────────────────────────
	background       schedules a core.LocalNotification{At} for every
	                 enabled alarm's occurrences in the next week, and for
	                 each pending snooze; the in-app ringer stands down
	active           cancels the ones still to come, and skips whatever came
	                 due while away — the OS already rang it, and ringing it
	                 again on return would wake the user for an alarm they
	                 answered

What the OS already rang is left on screen. Its banner is the one record the user has of an alarm that went off while they were elsewhere — a missed-alarm notice — and it is theirs to dismiss, not the app's to take down the moment it opens (which, after a force stop, is moments after the host posted it late; see core.SweepNotifications).

Standing down while away matters on Android, where the process (and this goroutine) keeps running in the background: without it the alarm would ring twice at once, as a notification and as a sound from a hidden app.

OnRing hears about each alarm the OS rang when the app returns, so a one-time alarm is switched off the same way as one rung in the app.

##### A ringing screen

What the OS shows depends on the build and the platform (see "Alarms" in core/notifications.go). Every notification this hook schedules is posted as an alarm, and a host that cannot ring one posts the banner instead:

	                     opted in + permission.Alarms      otherwise
	Android              rings until answered; opens the   banner, one chime
	                     app over the lock screen; Snooze
	                     and Stop on the notification
	iOS 26+              AlarmKit's alarm screen, with     banner, one chime
	                     Stop and Snooze
	iOS < 26, browser    banner, one chime

When the user opens the app from an alarm that is still ringing — a tap, or Android's full-screen launch on a locked phone — the hook takes the ring over: Ringing() reports the alarm, Sound and Haptics start, and the OS's notification is cancelled so its sound stops. The app's own ringing screen is then the one on display, with this hook's Snooze and Dismiss. OnRing is not called again for it; the return to the foreground (or the sweep, after a cold launch) already reported it. A tap on a banner that has stopped chiming opens the app without ringing, as before.

A Snooze pressed on the system's screen belongs to the OS, which rings the same notification again later; the hook does not see it, so Snoozed() does not report it, and a sweep after a relaunch cancels it along with the rest of the old process's notifications.

An app that was closed rather than backgrounded lost that record with its process, so the hook asks the host instead: when it mounts (or, if it mounts in the background, when the app first comes forward) it sweeps every "grmob.alarm." notification with core.SweepNotifications. That cancels what the dead process left scheduled — an alarm switched off after a relaunch must not still ring — and the host's reply names the ones that already fired, which reach OnRing for every alarm still in the list, soonest first, once each. The reply is asynchronous, so those calls arrive shortly after the first render rather than during it. The sweep covers this call's NotifyGroup only, so an app with two UseAlarms with Notify gives them different groups; two in one group would sweep each other's notifications. Occurrences are scheduled a week ahead and capped at 60 in all (iOS's pending limit is 64); an app away for longer is rescheduled the next time it runs and leaves the screen.

##### What a check does

Once a second, aligned to the wall clock as UseNow is, the goroutine asks every enabled alarm and every snooze whether it fell due since the last check. The first due one starts ringing: OnRing is called, the sound starts, and a render is requested so Ringing() reports it. While one rings, others that come due wait their turn. A ringing alarm times out after RingFor.

A render is requested only when the ringing state changes, so an app with alarms set and none ringing costs one goroutine wake a second and no render passes.

The alarm list is re-read from each render, so editing, adding or disabling an alarm takes effect at the next check. Like the other timer hooks, the goroutine stops when the context tree closes, not when the component leaves the view.

<small>[hooks/alarms.go:355](https://github.com/rohanthewiz/grmob/blob/master/hooks/alarms.go#L355)</small>

#### func (AlarmRinger) Dismiss

```go
func (r AlarmRinger) Dismiss()
```

Dismiss silences the ringing alarm until its next scheduled time. Nothing happens if no alarm is ringing.

<small>[hooks/alarms.go:168](https://github.com/rohanthewiz/grmob/blob/master/hooks/alarms.go#L168)</small>

#### func (AlarmRinger) Ringing

```go
func (r AlarmRinger) Ringing() (alarm.Alarm, bool)
```

Ringing returns the alarm that is ringing now, and whether one is.

<small>[hooks/alarms.go:128](https://github.com/rohanthewiz/grmob/blob/master/hooks/alarms.go#L128)</small>

#### func (AlarmRinger) Snooze

```go
func (r AlarmRinger) Snooze()
```

Snooze silences the ringing alarm and rings it again after the snooze length. Nothing happens if no alarm is ringing.

<small>[hooks/alarms.go:156](https://github.com/rohanthewiz/grmob/blob/master/hooks/alarms.go#L156)</small>

#### func (AlarmRinger) Snoozed

```go
func (r AlarmRinger) Snoozed() (alarm.Alarm, time.Time, bool)
```

Snoozed returns the soonest snoozed alarm and when it will ring again, and whether there is one — for a "Snoozed until 6:39" line.

<small>[hooks/alarms.go:139](https://github.com/rohanthewiz/grmob/blob/master/hooks/alarms.go#L139)</small>

### type Async

```go
type Async[T any] struct {
	Data    T
	Err     error
	Loading bool

	// Reload starts the work again with the same deps, cancelling a run in
	// flight. It is safe to call from any goroutine (a handler, a timer, a
	// pull-to-refresh) and does nothing once the hook's tree has closed. It
	// clears Err at once, so a Retry button's tap shows Loading rather than
	// the error it is retrying.
	Reload func()
}
```

Async is what UseAsync returns on each render: the state of the async work for the current deps.

Data and Err describe the last run that finished for these deps; Loading says a newer run is in flight. They change together, so a screen picks one branch per render:

	switch {
	case a.Err != nil:  // the last run failed (Reload clears it)
	case a.Loading:     // nothing finished yet, or a reload is running
	default:            // a.Data is the answer
	}

Data is kept through a Reload, so a list can stay on screen under a refresh indicator, and dropped when the deps change, because it was the answer to a different question.

<small>[hooks/async.go:28](https://github.com/rohanthewiz/grmob/blob/master/hooks/async.go#L28)</small>

#### func UseAsync

```go
func UseAsync[T any](ctx *core.Context, fn func(context.Context) (T, error), deps ...any) Async[T]
```

UseAsync runs fn on its own goroutine when the hook first mounts and again whenever deps change between renders (compared with reflect.DeepEqual, as UseEffect does), and returns where that work stands.

	verse := hooks.UseAsync(ctx, func(c context.Context) (blb.Passage, error) {
		return client.Passage(c, ref)
	}, ref)

	comps.BibleVerse{
		Passage: verse.Data,
		Loading: verse.Loading,
		Error:   errText(verse.Err),
		OnRetry: verse.Reload,
	}

It is the fetch pattern UseEffect leaves to the caller, done once:

  - fn's context is cancelled when the deps change, on Reload, and when the tree closes (render.Manager.Close, a popped route), so a fetch built on it stops;
  - only the latest run's outcome is kept: a run that finishes after a newer one started is dropped, whatever order the network answers in;
  - the outcome reaches the screen with a render request, like any state written off the render pass;
  - a panic in fn is recovered and logged, and becomes ErrAsyncPanicked.

The first render of a mount already reports Loading, with no extra render.

Capture what fn needs at render time, as with UseEffect: the closure runs later, on another goroutine. A dep is anything fn's answer depends on; a value fn reads but the deps omit will not trigger a new run when it changes.

<small>[hooks/async.go:124](https://github.com/rohanthewiz/grmob/blob/master/hooks/async.go#L124)</small>

### type Debouncer

```go
type Debouncer struct {
	// contains filtered or unexported fields
}
```

Debouncer collapses a burst of calls into one: each Call cancels the previous pending call and re-arms the delay, so only the last one in a run actually fires. It is what a search box, an autosave, or a recompute-on-resize wants — an expensive reaction driven by an input that changes far faster than the reaction is worth running.

#### Why this is not UseTimeout

UseTimeout arms exactly once per mount and then stays fired: a render after it has fired does nothing, deliberately, because the store-keyed version it replaced used to re-arm itself on whichever unrelated render came next. That is the right contract for "do X once, shortly after this appears", and it is the wrong one here — a debounce is defined by re-arming. So the two hooks are separate rather than one hook with a flag; they differ in the one thing the type is about.

	                Call    Call  Call            (a burst of keystrokes)
	                  │       │     │
	timer  ───────────x───────x─────┬──── delay ──▶ fn()
	               (stopped)      (armed)

#### Threading

Call may arrive from any goroutine — it normally arrives from a native event callback — and the timer fires on its own. mu guards the whole record; fn itself runs outside the lock so a slow callback cannot block the next Call, and so an fn that re-enters Call (a debounced action that schedules another) does not deadlock.

<small>[hooks/debounce.go:38](https://github.com/rohanthewiz/grmob/blob/master/hooks/debounce.go#L38)</small>

#### func UseDebounce

```go
func UseDebounce(ctx *core.Context, delay time.Duration) *Debouncer
```

UseDebounce returns the Debouncer stored in this component's hook slot, refreshing its delay from the current render.

Like every hook it must be called unconditionally, in a stable order, on every pass: it consumes a cursor slot through core.NewState (see UseInterval for why a hook reserves its slot that way rather than by bumping the cursor).

	d := hooks.UseDebounce(ctx, 300*time.Millisecond)
	...
	comps.SearchField{
	    Value: query.Get(),
	    OnChange: func(s string) {
	        query.Set(s)                       // the field is controlled: now
	        d.Call(func() { runSearch(s) })    // the query is not: in 300ms
	    },
	    OnSubmit: func() { d.Cancel(); runSearch(query.Get()) },
	}

Unlike UseInterval, whose period is fixed by the first render, the delay is re-read every pass: it is held on the record rather than baked into a running ticker, so a delay driven by state (a "search as I type" preference) takes effect on the next Call.

A pending call is dropped when the context tree is closed, so a Manager shutdown cannot land a late callback in a dead app.

<small>[hooks/debounce.go:79](https://github.com/rohanthewiz/grmob/blob/master/hooks/debounce.go#L79)</small>

#### func (*Debouncer) Call

```go
func (d *Debouncer) Call(fn func())
```

Call schedules fn to run once the delay has passed with no further Call, replacing whatever was pending.

With a delay of zero or less fn runs synchronously, right here. That is the honest reading of "debounce by nothing", and it means a caller can turn the debounce off from state without a second code path. No render is requested in that case: the call is indistinguishable from the caller having invoked fn itself, and it is already inside whatever event handling led here. The delayed path does request one, because a timer firing with no native event in flight has no other way to reach the screen (the same reason UseTimeout and UseInterval do it).

A nil fn is a no-op and does \*not\* cancel a pending call — cancelling is Cancel's job, and reading "schedule nothing" as "unschedule everything" would make a guard like \`d.Call(handlerFor(mode))\` silently destructive when the handler happens to be nil.

<small>[hooks/debounce.go:120](https://github.com/rohanthewiz/grmob/blob/master/hooks/debounce.go#L120)</small>

#### func (*Debouncer) Cancel

```go
func (d *Debouncer) Cancel()
```

Cancel drops a pending call. Use it when something has superseded the debounced work outright — a submit that runs the search now, a screen leaving, a field cleared.

It makes no promise about a call already in flight: time.Timer.Stop reports false once the timer has fired, and by then fn may already be running on the timer goroutine. Cancel is therefore "no \*further\* call", not "undo". Work that must not run twice needs its own guard, as it would with any timer.

<small>[hooks/debounce.go:169](https://github.com/rohanthewiz/grmob/blob/master/hooks/debounce.go#L169)</small>

#### func (*Debouncer) Pending

```go
func (d *Debouncer) Pending() bool
```

Pending reports whether a call is scheduled and has not fired yet. It is for the UI that wants to say so — a "searching…" hint that appears the moment typing stops rather than when the request goes out.

It goes false as the call starts to run, so the render the call's own state change requests already sees it false.

It is a snapshot, not a lock: the timer can fire in the instant after it returns true.

<small>[hooks/debounce.go:187](https://github.com/rohanthewiz/grmob/blob/master/hooks/debounce.go#L187)</small>

### type TimerOptions

```go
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
```

TimerOptions configures UseTimer. Every field has a usable zero value.

<small>[hooks/timer.go:15](https://github.com/rohanthewiz/grmob/blob/master/hooks/timer.go#L15)</small>

### type TimerRinger

```go
type TimerRinger struct {
	// contains filtered or unexported fields
}
```

TimerRinger is what UseTimer returns: whether the timer is ringing, the way to answer it, and what the platform says about Do Not Disturb.

<small>[hooks/timer.go:69](https://github.com/rohanthewiz/grmob/blob/master/hooks/timer.go#L69)</small>

#### func UseTimer

```go
func UseTimer(ctx *core.Context, t timer.Timer, opts TimerOptions) TimerRinger
```

UseTimer watches a timer while the app runs, rings when it is done, and keeps the phone's Do Not Disturb on for as long as it runs when the timer asks for that:

	t := core.NewState(ctx, timer.Timer{ID: "tea", Length: 4 * time.Minute})
	ringer := hooks.UseTimer(ctx, t.Get(), hooks.TimerOptions{
	    Haptics: true, Notify: true,
	    OnDone:  func(timer.Timer) { t.Set(t.Get().Reset()) },
	})
	done, ringing := ringer.Ringing()
	return core.Column(
	    core.If(ringing, comps.TimerRinging{Timer: done, OnStop: ringer.Dismiss}),
	    comps.Timer{Timer: t.Get(), OnChange: t.Set,
	        DoNotDisturbAccess: ringer.DoNotDisturbAccess()},
	)

The timer belongs to the app: it is a value (package timer) that says when it ends, so starting, pausing and extending are the app setting a new one, and saving it is saving a struct. The hook only watches.

Call it where it outlives the screen that shows the timer, usually the app's root. When its context closes it stops watching, silences a ring and ends Do Not Disturb.

##### Do Not Disturb for the length of the timer

Whenever the timer is running with DoNotDisturb.On, and the platform allows it, the phone is in Do Not Disturb until the timer's end:

	timer            Do Not Disturb
	───────────────  ──────────────────────────────────────────────
	started          on, until EndsAt
	extended         on, until the new EndsAt
	paused           off: there is no end to give the OS, and a timer
	                 forgotten while paused must not keep a phone silent
	resumed          on again
	done, or reset   off
	setting edited   follows at once, the timer still running

The OS holds the end time (core/donotdisturb.go, "It ends by itself"), so it also ends on time if the app is closed. On mount the hook tells the host what it wants even when that is "off", which ends a session left by a process that died with its timer.

Access is permission.DoNotDisturb, which the hook watches and never asks for. A timer started without it simply runs; if the user grants it while the timer is running, Do Not Disturb comes on when they return to the app. On iOS and in a browser it is Unavailable and nothing is sent.

The ring itself is not held back: the session ends with the timer, and lets alarms and media through besides.

##### Off screen

With Notify, moving to the background hands a running timer to the OS as a core.LocalNotification at EndsAt, posted as an alarm so that it rings rather than chimes where the app may ring (UseAlarms, "A ringing screen", describes both and applies here). The app stands down while the OS has it. On the way back a notification still to come is cancelled, one that rang is left for the user, and OnDone is told. Opening the app from a notification that is still ringing moves the ring into the app: Ringing() reports it and the notification is cancelled.

Without Notify the app rings by itself or not at all: on iOS, which suspends a backgrounded app, a timer that ends off screen rings when the app returns.

##### A timer that ended while the app was closed

An app that saves its timer can mount one whose end has passed. OnDone is told and nothing rings: the user has either heard it from the OS or is looking at the app now.

<small>[hooks/timer.go:249](https://github.com/rohanthewiz/grmob/blob/master/hooks/timer.go#L249)</small>

#### func (TimerRinger) Dismiss

```go
func (r TimerRinger) Dismiss()
```

Dismiss silences the ringing timer. Nothing happens if it is not ringing.

<small>[hooks/timer.go:87](https://github.com/rohanthewiz/grmob/blob/master/hooks/timer.go#L87)</small>

#### func (TimerRinger) DoNotDisturbAccess

```go
func (r TimerRinger) DoNotDisturbAccess() permission.Status
```

DoNotDisturbAccess is permission.DoNotDisturb's status, kept current across a trip to Settings, for comps.Timer's field of the same name.

<small>[hooks/timer.go:96](https://github.com/rohanthewiz/grmob/blob/master/hooks/timer.go#L96)</small>

#### func (TimerRinger) Ringing

```go
func (r TimerRinger) Ringing() (timer.Timer, bool)
```

Ringing returns the timer that is ringing now, as it was when it finished, and whether one is.

<small>[hooks/timer.go:77](https://github.com/rohanthewiz/grmob/blob/master/hooks/timer.go#L77)</small>

