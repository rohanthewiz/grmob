# What a keyboard and a screen reader are told

Session: `2fdb9259-6088-4204-a8bb-775c5b85cb88`
**Date:** 2026-12-23 15:12 → 15:50 CST · **Branch:** master (11dcba2 → this commit)

Second wrap of the `/work-next-list` run that began with
`2026-1223-1520-n170-n184-n192-ios-percentages-phone-browser-camera-late-alarms`.
Most of these were checks. Three of them found defects that every test had
passed.

## What the checks found

**A Spinner talked over every screen (N-152).** The item asked whether TalkBack
really says "Ana is typing" before every stop, or whether muting the speech
engine made it look so. It does, and it was not only the chat: with a Spinner
turning, "Loading the demo" came before every stop on the page. Compose reports
a layer change on the nearest *merging* ancestor while a screen reader is on.
In both widgets that ancestor is the named live region, and TalkBack says one of
those again when it changes. The fix is in the renderer and not in the widgets:
a named live region whose contents are all hidden clears their semantics rather
than merging them.

**Autocorrect(false) did not stop Gboard (N-188 → N-194).** Compose's option
leaves out a flag, which is not a request to stop. The request is
`TYPE_TEXT_FLAG_NO_SUGGESTIONS`, which Compose has no option for, so
`GrMobLiteralKeyboard.kt` adds it to the call that opens the keyboard. The code
editor had the same gap.

**A named picker had no value on iOS (N-186).** The item was about Compose and a
picker at the window's edge. Looking at `comps.Timer` on iOS for N-191 showed
"Hours" with nothing after it. An accessibility label replaces the Menu's name,
and the name was the value.

## Checked, and right

- N-187: `KeyboardUp` on the iPhone and iPad simulators and on Gboard, floating
  too. Lesson 4.21 shows it.
- N-188 elsewhere: iOS's drawn keyboard, Gboard's shift for every kind, and
  Safari with the attributes the runtime writes. Lesson 2.3 has the field.
- N-191: the Timer and its Do Not Disturb choices by TalkBack, and the Timer's
  four states on iOS.
- N-184: lesson 4.46 paired by scanning 4.23's own QR code, and counted a
  product barcode once a showing.

## How

- **Typing is tested on drawn keys.** `typeText` and `adb input text` go past
  the shift state and the corrections, which are the things in question. The UI
  test taps the keyboard's keys and reads its shift off their labels.
- **TalkBack is read two ways.** With its speech engine disabled every
  utterance is logged. With "Display speech output" on, the words are drawn on
  screen, which is how speech was confirmed with the engine running.
- **The emulator's camera can be shown things.** A picture hung in the virtual
  room and a scripted walk to it make a scanner testable without a person.

## Checked at the end

`go test ./...`, vet, gofmt, `ios/verify`, `android/verify` and the browser
suites. Four commits were split by hunk, and each was tested by itself in a
scratch worktree.

## State left behind

Nothing running: the emulator, both simulators and the local server are shut
down. The emulator's TalkBack, keyboard, permissions and camera room are back as
they were, and so is the Simulator's keyboard setting. Gboard on the
`GrMob_Camera` AVD has learned the word "teg".

## Next

Closed: N-152, N-186, N-188, N-194 (raised and fixed here). Declined: None.
Raised: N-194, N-195. Deferred: None. Promoted: None. Moved: None.
Updated: N-184, N-187, N-191. Full list: `ai_docs/todo/next-list.md`.
