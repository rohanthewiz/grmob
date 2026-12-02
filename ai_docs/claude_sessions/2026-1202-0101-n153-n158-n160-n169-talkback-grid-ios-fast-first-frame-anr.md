# N-153, N-158, N-160, N-169: TalkBack's grid skip narrowed, `grmob ios -fast` seen, the held first frame's ANR fixed

Session: `1dae9841-941a-435c-9794-efe296257628`
**Date:** 2026-12-02 00:33 → 01:01 · **Branch:** master (5bbaac3 → 094b8f4, db28a35, d291919, this doc)

## Ask

`/work-next-list`, fifth batch: the low-value items that need the
emulator's TalkBack, the simulator, or the Android shell.

## 1. The TalkBack harness, rebuilt (N-153, N-111, N-123)

The scratch helpers from 2026-11 were gone, so `tb.sh` was rebuilt from
the memory notes:

- `pm disable-user` Google TTS, so each utterance logs as
  `SpeechControllerImpl: TTS is not ready … {text:…}`.
- TalkBack enabled through the secure settings.
- A boot-keyboard descriptor registered with `adb shell hid - < kfifo`, the
  FIFO held open by `sleep 36000`. Each press and its release go in one
  write. Alt+Right (modifier 4, usage 79) is next, Alt+Left previous, Tab
  43, Enter 40.
- **Android Accessibility Suite asks for notification permission** the
  first time TalkBack comes up. Alt+Enter did not press its button, so
  TalkBack was turned off, "Don't allow" tapped through uiautomator, and
  TalkBack turned back on.
- Restored after: services null, `accessibility_enabled` 0, TTS enabled,
  the FIFO's `sleep` (one pid) killed, and the keyboard gone from `dumpsys
  input`.

**N-153** (left Open, narrowed):

- At 1768px the grid never scrolls sideways, and row 2's Category is still
  skipped, forwards and backwards, so the scroll is not the cause.
- A Tab walk reaches it ("Category, row 2, Food"), so only TalkBack's
  reading order drops it.
- It follows the value. Picked to Home it is read; picked back to Food it
  is skipped again. Row 4's Food is read every time.
- uiautomator shows rows 2–4 with the same node shape.
- Next: log the AccessibilityNodeInfo TalkBack is handed, and try Travel
  and Fun in row 2.

**N-111** TalkBack: over 4.41 the current card is one stop (label, alt,
subtitle, description), then "Gallery", the controls and the readout. No
other card is reached. A first pass that visited the controls twice was
the scroll artifact the memory warns about; two later walks did not
repeat it.

**N-123** TalkBack: with "NOPE5" in the promo field, Tab gave "Apply,
Button" and Enter gave "That code isn't valid".

## 2. N-158: `grmob ios -fast -run` (closed)

`go run ./cmd/grmob new <scratch> -replace <checkout> -no-build`, then
`go tool grmob ios -fast -run`: gomobile built, `-target=iossimulator/arm64`,
`ARCHS=arm64`, installed and launched in 19.6 s, and the counter drew. A
temporary XCUITest on `com.example.n158app` tapped + + − and read "Count:
1". `go tool grmob ios -run` then rebound with `-target=ios,iossimulator`,
built without `ARCHS=`, and the same taps answered. The scratch app was
uninstalled afterwards.

## 3. N-160: the shell's undriven paths (closed), and N-169 (raised, fixed, closed)

- **Permission across a rotation**: 4.10's "Use my location", rotation
  locked, `user_rotation 1` while the dialog was up, then "Only this time".
  The rotated Activity read "permission.Location — granted". Rotation was
  put back. Location was revoked and its user-set flag cleared, but the
  ONE_TIME flag stays, which is harmless.
- **Killed in the background, restored by a link**: Home, `am kill`, the
  pid gone, then a VIEW intent for 4.9 gave a COLD launch with a new pid,
  and Go opened 4.9.
- **No empty first frame**: `screenrecord` of cold launches, with frames
  every 100 ms pulled out by a small AVFoundation tool
  (`AVAssetImageGenerator` at zero tolerance, since there is no ffmpeg
  here). The splash fades straight into the tree after 3.6–3.9 s.
- **N-169**: a window whose draws are cancelled has no input focus. With
  the first render slowed to 7 s (a temporary `time.Sleep` in the
  tutorial's `App`, reverted), Back or Tab during the hold raised the
  system ANR "Application does not have a focused window". Taps did not.
  This also explains the one unprovoked ANR in the run, on the first launch
  after an install. Fixed in `MainActivity.holdFirstFrame`: the hold also
  ends at `FIRST_FRAME_HOLD_MAX_MS` = 4 s, under the 5 s key-dispatch
  timeout. With the 7 s probe there is no ANR for either key, and normal
  launches still show no blank frame.
  `mobile/verify/firstframe_test.go` pins the deadline in `onPreDraw`
  (break-tested) and the cap below 5 s. android/verify passed.
- The emulator's first render (3.6–3.9 s) sits close to the cap. A slower
  device will show a brief blank frame before the tree, which is the trade
  the doc records.

## Files

- `android/app/src/main/java/com/grmob/app/MainActivity.kt`
- `mobile/verify/firstframe_test.go` (new)
- `ai_docs/todo/next-list.md`

## Next

Closed: N-158, N-160, N-169. Declined: None. Raised: N-169. Deferred:
None. Promoted: None. Moved: None. Updated: N-111, N-123, N-153. Full
list: `ai_docs/todo/next-list.md`.
