package comps

import (
	"slices"
	"strconv"
	"time"

	"github.com/rohanthewiz/grmob/core"
	"github.com/rohanthewiz/grmob/hooks"
	"github.com/rohanthewiz/grmob/permission"
	"github.com/rohanthewiz/grmob/timer"
)

// ConcernTimerInert is raised, in debug builds only, when a Timer has no
// OnChange. Start is then a button that does nothing, and every other control
// with it.
const ConcernTimerInert = "timer-inert"

// timerPresets are the one-tap lengths offered when Presets is nil: the ones
// kitchen timers and phone timers agree on.
var timerPresets = []time.Duration{
	time.Minute, 5 * time.Minute, 10 * time.Minute, 15 * time.Minute, 30 * time.Minute, time.Hour,
}

// Timer sets, runs and controls one timer, with an option to keep the phone in
// Do Not Disturb for as long as it runs.
//
//	t := core.NewState(ctx, timer.Timer{ID: "tea", Label: "Tea", Length: 4 * time.Minute})
//	ringer := hooks.UseTimer(ctx, t.Get(), hooks.TimerOptions{
//	    Haptics: true, Notify: true,
//	    OnDone:  func(timer.Timer) { t.Set(t.Get().Reset()) },
//	})
//	comps.Timer{Timer: t.Get(), OnChange: t.Set, DoNotDisturbAccess: ringer.DoNotDisturbAccess()}
//
//	idle                                  running / paused
//	┌───────────────────────────────┐     ┌───────────────────────────────┐
//	│              Tea              │     │              Tea              │
//	│ [0 hr ▾] [4 min ▾] [0 sec ▾]  │     │             3:42              │
//	│ (1 min)(5 min)(10 min) …      │     │ [ Pause ][ +1 min ][ Cancel ] │
//	│ [           Start           ] │     │                               │
//	│ Do Not Disturb         ( ●─)  │     │ Do Not Disturb         ( ●─)  │
//	│ …                             │     │ …                             │
//	└───────────────────────────────┘     └───────────────────────────────┘
//
// It is AlarmRow's counterpart for a length instead of a time of day, and it
// divides the work the same way: package timer is the arithmetic,
// hooks.UseTimer rings and drives Do Not Disturb, and this widget draws the
// value and reports the next one. TimerRinging is the panel for when it is up.
//
// # Every control is one assignment
//
// The caller holds a timer.Timer, and each control calls OnChange with the
// timer that should replace it: Start's is Timer.Start(now), a preset's is the
// same timer with another Length. So OnChange is a setter, the app can save
// what it is given, and a timer started from somewhere else shows here.
//
// # It holds a hook, so it is not conditional-safe
//
// A running timer has to be redrawn each second, so the widget owns a tick, as
// Countdown does, and the same rule follows: render it on every pass, in a
// stable position. The tick runs only while the timer does. Ringing is not
// this widget's job and does not depend on it being on screen.
//
// # Do Not Disturb
//
// The section is a DoNotDisturbSettings over the timer's own DoNotDisturb, and
// its doc covers the contact groups and the access it needs. It stays usable
// while the timer runs; hooks.UseTimer applies a change at once. It is left out
// where the platform has no such thing (DoNotDisturbAccess is Unavailable: iOS
// and browsers), because a switch no one can ever turn on is clutter in a
// timer. Set HideDoNotDisturb to leave it out everywhere.
//
// # Accessibility
//
// The digits are one element that says the time in words ("3 minutes 42
// seconds remaining"), for the reason Countdown gives, and are not a live
// region. The three length pickers are named Hours, Minutes and Seconds and
// sit in a group named "Timer length" that says the whole of it.
//
// # Theme roles read
//
//	Label      Typography.Subtitle, Colors.TextSecondary
//	Digits     Colors.TextPrimary
//	Pickers    Components.Input, through core.Select
//	Presets    Chip's
//	Gaps       Spacing.SM and MD
type Timer struct {
	// Timer is the timer shown.
	Timer timer.Timer

	// OnChange receives the timer that should replace it. Nil reports
	// ConcernTimerInert.
	OnChange func(timer.Timer)

	// Presets are the one-tap lengths. Nil offers 1, 5, 10, 15 and 30 minutes
	// and an hour; an empty, non-nil slice offers none.
	Presets []time.Duration

	// AddTime is what the middle button adds to a timer under way. Zero is one
	// minute; negative leaves the button out.
	AddTime time.Duration

	// DoNotDisturbAccess is the platform's answer about
	// permission.DoNotDisturb; hooks.TimerRinger.DoNotDisturbAccess has it.
	DoNotDisturbAccess permission.Status

	// HideDoNotDisturb leaves the Do Not Disturb section out.
	HideDoNotDisturb bool

	// Size is the digits' font size in px; 0 means 56, as in AlarmRinging.
	Size float64

	// Style is applied to the outer column after its defaults.
	Style []core.StyleProp
}

func (w Timer) Render(ctx *core.Context) *core.Node {
	t := ctx.Theme()
	// One clock read for the whole pass, before the hook whose argument
	// depends on it; see Countdown.Render.
	now := time.Now()
	hooks.UseIntervalWhile(ctx, w.Timer.Running() && !w.Timer.Done(now), timerTick, time.Second)

	if core.IsDebugMode() && w.OnChange == nil {
		core.ReportConcern(ConcernTimerInert,
			"Timer has no OnChange, so Start and every other control report to nobody and the timer can never run")
	}

	items := make([]core.PropsAndChildren, 0, len(w.Style)+10)
	items = append(items,
		core.Padding(0),
		core.Gap(float64(t.Spacing.MD)),
		core.AlignItemsProp(core.AlignItemsCenter),
		core.Width("100%"),
	)
	items = append(items, asProps(w.Style)...)
	if w.Timer.Label != "" {
		items = append(items, core.Keyed("label", core.Text(w.Timer.Label,
			core.UseStyle(t.Typography.Subtitle),
			core.TextColor(t.Colors.TextSecondary),
		)))
	}
	// Keyed by what they are, so moving between idle and running replaces the
	// pickers with the digits instead of patching one into the other.
	if w.Timer.Idle() {
		items = append(items, core.Keyed("length", w.lengthPicker(t)))
		if strip, ok := w.presets(); ok {
			items = append(items, core.Keyed("presets", strip))
		}
	} else {
		items = append(items, core.Keyed("digits", w.digits(t, now)))
	}
	items = append(items, core.Keyed("controls", w.controls(t)))
	if !w.HideDoNotDisturb && w.DoNotDisturbAccess != permission.Unavailable {
		items = append(items, core.Keyed("dnd", DoNotDisturbSettings{
			Value:  w.Timer.DoNotDisturb,
			Access: w.DoNotDisturbAccess,
			OnChange: func(d core.DoNotDisturb) {
				next := w.Timer
				next.DoNotDisturb = d
				w.change(next)
			},
		}))
	}
	return core.Column(items...).Render(ctx)
}

// change reports the timer to replace this one, if it is a different one: a
// platform picker may report the option it already had, and a tap can land
// after the state it was for has gone.
func (w Timer) change(next timer.Timer) {
	if w.OnChange != nil && next != w.Timer {
		w.OnChange(next)
	}
}

// digits is the face of a timer under way. Rounded up like Countdown's, so it
// never says there is less time than there is, and so it opens on the length
// that was set.
func (w Timer) digits(t *core.Theme, now time.Time) core.View {
	left := ceilSecond(w.Timer.Remaining(now))
	label := spokenDuration(left) + " remaining"
	switch {
	case left == 0:
		label = "Time is up"
	case w.Timer.Paused():
		label += ", paused"
	}
	size := w.Size
	if size <= 0 {
		size = timerFaceSize
	}
	return timerText(t, timerDigits(left), label, size, "", false, nil)
}

// timerFaceSize is the digits' size here and in TimerRinging: AlarmRinging's,
// since a running timer and a ringing alarm are both read across a room.
const timerFaceSize = 56

// controls is the row of buttons for the state the timer is in.
//
// The handlers read the clock when they are tapped, not when they are built: a
// pause belongs to the moment of the tap, which can be most of a second after
// the last render.
func (w Timer) controls(t *core.Theme) core.View {
	if w.Timer.Idle() {
		return Button{
			Label:     "Start",
			FullWidth: true,
			// A timer of no length would be done as it started.
			Disabled: w.Timer.Length <= 0,
			OnTap:    func() { w.change(w.Timer.Start(time.Now())) },
		}
	}

	first := Button{Label: "Pause", OnTap: func() { w.change(w.Timer.Pause(time.Now())) }}
	if w.Timer.Paused() {
		first = Button{Label: "Resume", OnTap: func() { w.change(w.Timer.Start(time.Now())) }}
	}
	row := []core.PropsAndChildren{
		core.Padding(0),
		core.Gap(float64(t.Spacing.SM)),
		core.Justify(core.JustifyCenter),
		// Large text makes the three wider than a phone.
		core.FlexWrap(true),
		core.Keyed("first", first),
	}
	if add := w.addTime(); add > 0 {
		length := timer.ShortLabel(add)
		row = append(row, core.Keyed("add", Button{
			Label:              "+" + length,
			AccessibilityLabel: "Add " + spokenDuration(add),
			Emphasis:           EmphasisOutlined,
			OnTap:              func() { w.change(w.Timer.Extend(add, time.Now())) },
		}))
	}
	row = append(row, core.Keyed("cancel", Button{
		Label:    "Cancel",
		Emphasis: EmphasisOutlined,
		OnTap:    func() { w.change(w.Timer.Reset()) },
	}))
	return core.Row(row...)
}

func (w Timer) addTime() time.Duration {
	if w.AddTime == 0 {
		return time.Minute
	}
	return w.AddTime
}

// presets is the strip of one-tap lengths, and false when there are none.
func (w Timer) presets() (ChipStrip, bool) {
	lengths := w.Presets
	if lengths == nil {
		lengths = timerPresets
	}
	if len(lengths) == 0 {
		return ChipStrip{}, false
	}
	chips := make([]Chip, len(lengths))
	for i, d := range lengths {
		chips[i] = Chip{
			Label:              timer.ShortLabel(d),
			AccessibilityLabel: spokenDuration(d),
			Selected:           w.Timer.Length == d,
			OnTap:              func() { w.setLength(d) },
		}
	}
	return ChipStrip{Chips: chips, Style: []core.StyleProp{core.Justify(core.JustifyCenter)}}, true
}

func (w Timer) setLength(d time.Duration) {
	next := w.Timer
	next.Length = d
	w.change(next)
}

// lengthPicker is three platform pickers in a row, one for each unit. Selects
// rather than Steppers for TimePicker's reason: 45 minutes is two taps, not
// forty-five.
//
// Each option carries its unit ("4 min"), so the closed picker says what it is
// without a caption over it.
func (w Timer) lengthPicker(t *core.Theme) core.View {
	total := int(w.Timer.Length / time.Second)
	h, m, s := total/3600, total%3600/60, total%60
	pick := func(name, unit string, value, limit int, set func(int) int) core.View {
		return core.Select(strconv.Itoa(value), unitOptions(value, limit, unit), func(v string) {
			// Every option value is written by unitOptions, so one that does
			// not parse is not from this picker.
			if n, err := strconv.Atoi(v); err == nil {
				w.setLength(time.Duration(set(n)) * time.Second)
			}
		},
			core.AccessibilityLabel(name),
			// Equal thirds, whatever each one says.
			core.FlexGrow(1), core.FlexBasis("0"),
		)
	}
	return core.Row(
		core.Padding(0),
		core.Gap(float64(t.Spacing.SM)),
		core.Width("100%"),
		core.AccessibilityRole(core.RoleGroup),
		core.AccessibilityLabel("Timer length"),
		core.AccessibilityValue(core.ValueRange{Text: spokenDuration(w.Timer.Length)}),
		pick("Hours", "hr", h, 24, func(n int) int { return n*3600 + m*60 + s }),
		pick("Minutes", "min", m, 60, func(n int) int { return h*3600 + n*60 + s }),
		pick("Seconds", "sec", s, 60, func(n int) int { return h*3600 + m*60 + n }),
	)
}

// unitOptions lists 0 up to limit, and current as well when it is past the end
// (a 30-hour timer from somewhere else): TimePicker's rule that a value is
// shown as it is and never rounded to fit the list.
func unitOptions(current, limit int, unit string) []core.SelectOption {
	opts := make([]core.SelectOption, 0, limit+1)
	for n := range limit {
		opts = append(opts, core.Option(strconv.Itoa(n), strconv.Itoa(n)+" "+unit))
	}
	if current >= limit {
		opts = append(opts, core.Option(strconv.Itoa(current), strconv.Itoa(current)+" "+unit))
	}
	return slices.Clip(opts)
}

// TimerRinging is the panel a timer puts up when it is done.
//
//	ringer := hooks.UseTimer(ctx, t.Get(), opts)
//	done, ringing := ringer.Ringing()
//	core.If(ringing, comps.TimerRinging{Timer: done, OnStop: ringer.Dismiss})
//
//	          ┌───────────────────────┐
//	          │       Time's up       │   display size
//	          │      Tea · 4 min      │   label and length
//	          │                       │
//	          │ [        Stop       ] │   filled
//	          │ [       Repeat      ] │   outlined, with OnRepeat
//	          └───────────────────────┘
//
// It has no hooks, so unlike Timer it may be rendered conditionally, and is
// meant to be.
//
// # Why Stop is the big button
//
// AlarmRinging makes Snooze the easy target because dismissing an alarm by
// mistake costs the morning. A timer has done its job when it rings, the
// person is awake, and what they want is quiet.
//
// # Accessibility
//
// The panel is an alert (core.RoleAlert) named by a sentence, "Time's up, Tea,
// 4 minutes", so a reader announces it as it appears. The words inside are
// hidden so they are not read twice.
type TimerRinging struct {
	// Timer is the one that finished, from TimerRinger.Ringing.
	Timer timer.Timer

	OnStop func()

	// OnRepeat runs the timer again. Nil leaves the button out. The caller
	// answers the ring as well as restarting: ringer.Dismiss, then
	// t.Set(t.Get().Reset().Start(time.Now())).
	OnRepeat func()

	// Style is applied last, to the panel.
	Style []core.StyleProp
}

func (r TimerRinging) Render(ctx *core.Context) *core.Node {
	t := ctx.Theme()
	label, detail := "Time's up", r.Timer.LengthLabel()
	if r.Timer.Label != "" {
		label += ", " + r.Timer.Label
		detail = r.Timer.Label + " · " + detail
	}
	label += ", " + spokenDuration(r.Timer.Length)

	items := []core.PropsAndChildren{
		core.Padding(t.Spacing.LG),
		core.Gap(float64(t.Spacing.MD)),
		core.AlignItemsProp(core.AlignItemsCenter),
		core.Width("100%"),
		core.AccessibilityRole(core.RoleAlert),
		core.AccessibilityLabel(label),
	}
	items = append(items, asProps(r.Style)...)
	items = append(items,
		core.Text("Time's up",
			// Smaller than the digits it replaces: words this size would wrap
			// on a phone.
			core.FontSize(timerDigitSize),
			core.FontWeight(core.Light),
			core.TextColor(t.Colors.TextPrimary),
			core.AccessibilityHidden(),
		),
		core.Text(detail,
			core.UseStyle(t.Typography.Subtitle),
			core.TextColor(t.Colors.TextSecondary),
			core.AccessibilityHidden(),
		),
	)
	if r.OnStop != nil {
		items = append(items, Button{Label: "Stop", OnTap: r.OnStop, FullWidth: true})
	}
	if r.OnRepeat != nil {
		items = append(items, Button{Label: "Repeat", OnTap: r.OnRepeat, FullWidth: true, Emphasis: EmphasisOutlined})
	}
	return core.Column(items...).Render(ctx)
}
