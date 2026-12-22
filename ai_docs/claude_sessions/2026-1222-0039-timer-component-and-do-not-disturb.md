# Timer, and Do Not Disturb for as long as it runs

Session: `13d79c20-8b64-46dd-a190-b276d2319785`
**Date:** 2026-12-21 23:56 → 2026-12-22 00:39 CST · **Branch:** master (1c7c9ed → this commit)

## Ask

> Similar to the Alarm component, add a Timer component. Add an option to the
> timer to turn on "Do not disturb" for the length of the timer. Do Not
> Disturb itself should have the option of Vibrate or Silent, for two contact
> groups: Priority, and Others

## What landed

The same split as the alarm, one layer deeper:

| Layer | Piece |
|---|---|
| `core/donotdisturb.go` | `DoNotDisturb{On, Priority, Others}`, `SetDoNotDisturb(id, until, d)`, `StopDoNotDisturb(id)`; the `"do_not_disturb"` system event |
| `permission` | `permission.DoNotDisturb` |
| `timer` | `timer.Timer`: Start, Pause, Extend, Reset, Remaining, as a comparable value |
| `hooks/timer.go` | `UseTimer`: rings, hands the timer to the OS while away, keeps Do Not Disturb in step |
| `hooks/ring.go` | the sound and haptic loop, taken out of `UseAlarms` and shared; alarms behave as before |
| `comps` | `Timer`, `TimerRinging`, `DoNotDisturbSettings` |
| Android | `DoNotDisturb.kt`: a rule the app owns, a session on disk, an alarm that ends it |
| iOS, browser | answer Unavailable: neither has an API for it. `comps.Timer` leaves the option out there |

Also tutorial lesson 4.47 (the count goes 89 → 90, contents screenshot
retaken), sections in `docs/components.md` and `docs/platforms/native.md`, and
the generated API pages.

## Decisions

- **Three of the four combinations exist.** Android describes who may
  interrupt as nested sets (nobody, starred, anyone), so "Priority silent,
  Others vibrate" cannot be asked for. Choosing one group's answer moves the
  other out of that corner, and the rows always show what the phone will do.
- **Priority is the phone's starred contacts** and the conversations marked as
  priority. The app never reads the address book.
- **Paused means off.** Do Not Disturb follows the running timer, not the set
  one.
- **Repeat callers still get through, vibrating.** Android lets a second call
  from one number within 15 minutes past Do Not Disturb unless the user turned
  that off. It is an emergency route and theirs to close, so it is kept, even
  with both groups on Silent.
- **Declared for every app.** `ACCESS_NOTIFICATION_POLICY` grants nothing by
  itself, so there is no `grmob.json` key as there is for ringing alarms.

## What the emulator found

All of this passed every Go test first. Each was a defect on the phone:

1. **The ringer was sometimes left on vibrate.** After our rule goes off, the
   filter reads "off" about 2 ms before the ringer stops reading "silent".
   Reading the ringer in that gap looked like a change the user had made. It
   now waits for the ringer itself (`settle`). 100 of 100 transitions were
   right afterwards.
2. **A repeat caller rang aloud** with both groups on Silent, because the
   ringer was only turned down when a group vibrated. A loud ringer now goes to
   vibrate for every session.
3. **A phone found on silent was left in the user's own Do Not Disturb**, for
   good. An app that sets the ringer to silent switches it on. A silent ringer
   is now left alone, so a group set to Vibrate does not vibrate on a phone
   already on silent.
4. **The end could be 19 minutes late** with the app closed and exact alarms
   not granted. A second alarm with a 10-minute window now bounds it. The same
   lateness applies to scheduled notifications: N-192.

A misleading probe cost some time: `settings get global mode_ringer` is written
about half a second late. `dumpsys audio` is the live value.

## Checked

- `go vet`, `gofmt`, and all 50 packages; hooks, timer and core also under
  `-race`. Kotlin builds, the iOS shell type-checks, the browser permission
  tests pass.
- Android 16 emulator: the grant from Settings; every group combination, with
  simulated calls from a starred contact and from strangers; pause, resume,
  extend, cancel; the app killed; a reboot with the app never opened; the mode
  switched off by hand; the user's own Do Not Disturb already on; access
  revoked mid-run.
- Browser: lesson 4.47 runs, with a line saying why the option is missing.

Not run: Android 7–9 (a separate code path, compiled only), a physical phone,
and the widgets on an iOS simulator. All are in N-191.

## State left behind

Nothing running. The work was done in a separate git worktree, since another
session was editing this checkout; it has been removed. The `GrMob_Camera` AVD
has this build of the tutorial installed, with its grants, test contact and
ringer put back.

## Next

Closed: None. Declined: None. Raised: N-191, N-192.
Deferred: None. Promoted: None. Moved: None.
Updated: None. Full list: `ai_docs/todo/next-list.md`.
