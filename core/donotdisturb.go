package core

import "time"

// Do Not Disturb: asking the phone to hold its calls and notifications until a
// given moment.
//
//	app ──SendSystemEvent("do_not_disturb", {command: "start", id, until, priority, others})──▶ host
//	app ──SendSystemEvent("do_not_disturb", {command: "stop", id})─────────────────────────────▶ host
//
// A system event in PostNotification's mould: one way, no Context, callable
// from any goroutine. hooks.UseTimer sends both for a timer whose
// DoNotDisturb is on, which is how most apps reach this file.
//
// # Two groups, two answers
//
// People are sorted into two groups, and each group gets one of two answers
// when somebody in it calls or texts:
//
//	group      who is in it                               answer
//	─────────  ─────────────────────────────────────────  ─────────────────
//	Priority   the contacts the user starred (Favorites   Vibrate or Silent
//	           in the Contacts app), and conversations
//	           they marked as priority
//	Others     everyone else, unknown numbers included    Vibrate or Silent
//
// Nothing rings aloud under either answer. The groups are the phone's own, so
// the app never reads the address book and needs no contacts permission.
//
// Two settings of the user's own still apply. A phone already switched to
// silent stays silent, whatever the groups say. And a second call from the same
// number within 15 minutes gets by both groups, vibrating, unless they turned
// "repeat callers" off in the phone's Do Not Disturb settings: it is there so
// that someone can reach them in an emergency.
//
// Everything that is not a person — other apps' notifications, reminders,
// events — is silent in every combination, and alarms and media are always
// let through: the alarm that ends a timer has to be heard.
//
// # Priority is never the quieter group
//
// Of the four combinations, three can be asked for:
//
//	                     Others silent     Others vibrate
//	Priority silent      nobody gets by    (not expressible)
//	Priority vibrate     starred only      everybody vibrates
//
// The missing one would vibrate for strangers and stay silent for the people
// the user starred. The platform cannot express it: Android describes who may
// interrupt as nested sets (nobody ⊂ starred ⊂ anyone), so letting everyone
// through lets the starred through too. Normalize resolves it towards Vibrate,
// because a call that buzzes when it should not have is a smaller mistake than
// a priority call nobody hears. WithPriority and WithOthers keep a value out of
// the missing corner as it is edited, by moving the other group along; a
// control built on them never shows a choice the phone is not honouring.
//
// # Who can do it
//
//	Android   A Do Not Disturb rule this app owns (AutomaticZenRule, API 29+;
//	          the global filter below that), with a loud ringer turned to
//	          vibrate meanwhile. Needs permission.DoNotDisturb, which the user
//	          grants on a Settings page.
//	iOS       No. Focus belongs to the user; no API lets an app turn it on.
//	Browser   No.
//	Headless  Nothing (no handler registered — see SendSystemEvent).
//
// Where it cannot be done the event is dropped and permission.DoNotDisturb
// answers Unavailable, which is what a screen should read before offering it.
//
// # It ends by itself
//
// until is required and is held by the OS, not by this process: a phone left
// silent by an app that was killed is a phone whose owner misses calls and
// cannot tell why. The Android shell sets an alarm for it, keeps the session
// on disk, re-arms after a reboot, and puts back the ringer mode it found. The
// one thing that outruns it is a force stop, which cancels the app's alarms;
// Do Not Disturb then lasts until the app is next opened or the user turns the
// mode off in quick settings.
//
// Stop it from Go as well when the time comes, as hooks.UseTimer does. With the
// app closed the alarm is to the second only where permission.ExactAlarms is
// granted; otherwise Android may hold it back 10 minutes, and longer in Doze.
//
// # The user's own Do Not Disturb wins
//
// If it is already on, the two combine and the stricter of them applies, and
// ending ours leaves theirs on. If the user switches ours off from quick
// settings, extending the same session does not switch it back on.

// DoNotDisturbAlert is what a call or message does while Do Not Disturb is on.
type DoNotDisturbAlert string

const (
	// DoNotDisturbSilent makes no sound and no vibration. The zero value of
	// the type means the same thing; see DoNotDisturb.Normalize.
	DoNotDisturbSilent DoNotDisturbAlert = "silent"

	// DoNotDisturbVibrate vibrates without a sound.
	DoNotDisturbVibrate DoNotDisturbAlert = "vibrate"
)

// DoNotDisturbAlerts lists every alert, in declaration order. For pickers, and
// for the shell coverage test in mobile/verify.
func DoNotDisturbAlerts() []DoNotDisturbAlert {
	return []DoNotDisturbAlert{DoNotDisturbSilent, DoNotDisturbVibrate}
}

// DoNotDisturb is a Do Not Disturb setting: whether it is wanted, and what
// each contact group does while it is on. The zero value is off, and silent
// for both groups once turned on.
//
// It is a comparable value with no behaviour of its own, so an app can keep it
// in a State, save it with the rest of its settings, and hand it to
// comps.DoNotDisturbSettings to edit.
type DoNotDisturb struct {
	// On is whether Do Not Disturb is wanted. The two groups are kept while it
	// is off, so switching it off and on again does not forget them.
	On bool

	// Priority is the answer for starred contacts and priority conversations.
	Priority DoNotDisturbAlert

	// Others is the answer for everybody else.
	Others DoNotDisturbAlert
}

// Normalize returns d with both groups spelled out and the combination the
// platform cannot express resolved: an unset or unknown alert becomes Silent,
// and Others vibrating makes Priority vibrate too (see "Priority is never the
// quieter group").
func (d DoNotDisturb) Normalize() DoNotDisturb {
	if d.Others != DoNotDisturbVibrate {
		d.Others = DoNotDisturbSilent
	}
	if d.Priority == DoNotDisturbVibrate || d.Others == DoNotDisturbVibrate {
		d.Priority = DoNotDisturbVibrate
	} else {
		d.Priority = DoNotDisturbSilent
	}
	return d
}

// WithPriority returns d with the Priority group set to a. Silencing Priority
// silences Others as well, since Others may not be the louder group.
func (d DoNotDisturb) WithPriority(a DoNotDisturbAlert) DoNotDisturb {
	d.Priority = a
	if a != DoNotDisturbVibrate {
		// Moved here rather than left to Normalize, which would resolve the
		// clash the other way and undo the choice just made.
		d.Others = DoNotDisturbSilent
	}
	return d.Normalize()
}

// WithOthers returns d with the Others group set to a. Vibrating for Others
// makes Priority vibrate as well.
func (d DoNotDisturb) WithOthers(a DoNotDisturbAlert) DoNotDisturb {
	d.Others = a
	return d.Normalize()
}

// The event and its payload, which are the whole wire contract. Held to the
// Android shell by mobile/verify's TestDoNotDisturbSpellingsAgree.
//
//	command   "start" | "stop"
//	id        whose session this is
//	until     Unix milliseconds           (start only)
//	priority  a DoNotDisturbAlert         (start only)
//	others    a DoNotDisturbAlert         (start only)
const (
	systemEventDoNotDisturb = "do_not_disturb"
	doNotDisturbStart       = "start"
	doNotDisturbStop        = "stop"
	doNotDisturbUntil       = "until"
	doNotDisturbPriority    = "priority"
	doNotDisturbOthers      = "others"
)

// SetDoNotDisturb makes the phone's Do Not Disturb match d until the given
// time. With d.On it starts, or updates the session already running under id
// (a new end time, a changed group); without it, or with an until that is not
// in the future, it is StopDoNotDisturb(id).
//
// id names whose session it is, so that whoever ends one ends their own. The
// phone holds one session at a time: starting under a second id replaces the
// first, and a later stop for the first is ignored. An empty id is dropped,
// for the reason PostNotification drops one.
//
// Nothing is reported back. Whether it can work is permission.DoNotDisturb's
// answer, and an app reads that before offering the switch.
func SetDoNotDisturb(id string, until time.Time, d DoNotDisturb) {
	if id == "" {
		return
	}
	if !d.On || !until.After(time.Now()) {
		StopDoNotDisturb(id)
		return
	}
	d = d.Normalize()
	SendSystemEvent(systemEventDoNotDisturb, map[string]any{
		"command": doNotDisturbStart,
		"id":      id,
		// Milliseconds since the epoch, as LocalNotification.At travels.
		doNotDisturbUntil:    until.UnixMilli(),
		doNotDisturbPriority: string(d.Priority),
		doNotDisturbOthers:   string(d.Others),
	})
}

// StopDoNotDisturb ends the session started under id and puts back what it
// changed. It does nothing when that session is not the one running — already
// over, replaced by another id's, or never started — so calling it to be sure
// is harmless.
func StopDoNotDisturb(id string) {
	if id == "" {
		return
	}
	SendSystemEvent(systemEventDoNotDisturb, map[string]any{
		"command": doNotDisturbStop,
		"id":      id,
	})
}
