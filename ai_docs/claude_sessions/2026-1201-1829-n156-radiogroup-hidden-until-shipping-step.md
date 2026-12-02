# N-156: 4.16's RadioGroup is hidden until the Shipping step

Session: `70e9c82b-2542-4c7d-ac63-aa48148bfc38`
**Date:** 2026-12-01 18:29 · **Branch:** master (c836d49 → one commit with this doc)

## Ask

Work N-156: "Under TalkBack, Tab never reaches lesson 4.16's RadioGroup."
N-047's walk heard ‹ Contents → Copy → Copy → Next → Copy → "Advance the
order" → ‹ Prev → Next › on both Compose builds and no radio. The item asked
to start with where Compose's focus goes on each Tab with TalkBack off
(uiautomator's `focused="true"`), then with it on. The user then ran `/sw`.

## 1. Finding: the group was not on the page

`lessonChoicesAndProgress` (`examples/tutorial/chapter4.go`) draws the group
only on the checkout's Shipping step:

```go
core.If(steps[step.Get()] == "Shipping", comps.RadioGroup{ ... })
```

`step` starts at 0 (Account). A walk that only presses Tab never presses
Next, so the group never appears. The cycle N-047 heard is exactly the
Account page's stops:

- Back is disabled on the first step, so it is not a stop.
- StepIndicator makes only done steps tappable, and none is done yet.
- The Timeline holds no control.

5.9's swatches are always drawn, which is why they were reached and these
radios were not. The tests already press Next to reach the group
(`TestChoicesLessonRadioGroupPicksByRow`), so opening on Account is the
lesson's design.

## 2. Seen on GrMob_Foldable, at c836d49

The tutorial was rebuilt (`android/build.sh ./examples/tutorial`,
`./gradlew installDebug --offline`) and cold deep-linked to
`grmob://lesson/4.16`. A small script pressed `KEYCODE_TAB`, dumped with
uiautomator and printed the `focused="true"` node's bounds. A second script
pressed Tab under TalkBack, waited 3.5s and joined the
`SpeechControllerImpl` lines from logcat (Google TTS disabled) without
dumping.

- **On Account, TalkBack off:** ‹ Contents → Copy → Copy → Next → Copy →
  "Advance the order" → ‹ Prev → Next ›, the order N-047 heard.
- **After one tap on Next, TalkBack off:** Copy → "Step 1: Account, done" →
  Standard → Express → Back → Next → Copy → "Advance the order" → ‹ Prev →
  Next › → ‹ Contents → Copy. The disabled "Pick up in store" is skipped.
- **The same with TalkBack on, stop for stop:**
  - "Selected, Standard. 3–5 days · free, Radio button, 1 of 3, In list,
    3 items"
  - "Not selected, Express. Next day · $9, Radio button, 2 of 3"
  - "Back, Button, Out of list"
  - Shift+Tab walks Express ("2 of 3, In list, 3 items") → Standard →
    "Step 1: Account, done, Button, Out of list".

Every radio is its own Tab stop on Android, where the browser makes the
group one stop and arrows move the check. That matches N-077's design and
was not changed.

## 3. Not changed

No code. The demo could open on Shipping so the group shows as soon as the
lesson loads. That would also show all three step states at once (done,
current, upcoming). It changes the lesson's content and its tests, so it was
offered to the user rather than made.

## Pitfalls

- **The emulator came up with an old app.** GrMob_Foldable boots the
  `default_boot` quickboot snapshot (saved 2026-11-06), which restores
  /data. `dumpsys package com.grmob.app` gave `lastUpdateTime=2026-09-17`, a
  build from before read-only code blocks left the Tab order. On it, Tab
  reached the first snippet (an `EditText`) and stayed there for 12
  presses. Rebuilding and reinstalling fixed it. Check `lastUpdateTime`
  before any walk; now in memory (`android-tutorial-install`).
- **TalkBack's own permission prompt.** Turning TalkBack on raised "Allow
  Android Accessibility Suite to send you notifications?" over the app. The
  first walk heard only Allow / Don't allow. Answered "Don't allow" with
  Tab + Enter.
- **A stray read on the wrap.** One wrap from Next › to ‹ Contents was
  heard as "Copy code. Copies to the clipboard". The next lap, with 4s
  waited, said "‹ Contents". This is the known stray read during a long
  scroll (`emulator-talkback-harness` memory). Count the stops before
  calling one missing: the page has only three Copy buttons, and a lap
  heard four "Copy" stops.
- **`adb logcat -s talkback:*` in zsh.** The unquoted glob fails with
  "no matches found". Grep `SpeechControllerImpl` from `adb logcat -d`
  instead.

## Restored

TalkBack off (`enabled_accessibility_services` null,
`accessibility_enabled` 0), `com.google.android.tts` enabled again. The app
on the emulator is now the c836d49 build. It will revert to the
2026-09-17 install the next time the emulator boots from its snapshot.

## Files

- `ai_docs/todo/next-list.md`: N-156 moved from Open to Closed.
- This doc.

## Next

Closed: N-156. Declined: None. Raised: None. Deferred: None.
Promoted: None. Moved: None. Updated: None.
Full list: `ai_docs/todo/next-list.md`.
