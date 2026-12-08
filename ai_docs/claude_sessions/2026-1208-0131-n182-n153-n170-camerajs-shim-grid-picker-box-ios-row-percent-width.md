# N-182, N-153, N-170: camera.js as a shim, the grid picker as its cell's box, a Row's percentage Width on iOS

Session: `5bfa2c80-4b78-4988-9c70-67b3faf69ef3`
**Date:** 2026-12-08 ~00:55 → 01:31 · **Branch:** master (7078615 → this commit)

## Ask

The second and last part of the `/work-next-list` run. Part 1 is
`2026-1208-0055-n181-n180-n183-image-fit-compose-dp-camera-unavailable`,
which also holds the triage.

## N-182: camera.js (5b40262)

The item offered two options: remove the file everywhere, or keep an empty
shim. Both were taken, each for its own audience.

- Removed from everything that loads or copies it:
  - wasm/index.html and the `grmob new` host page template
  - build.sh.tmpl's `sync` line and its header
  - dot-gitignore
  - the site workflow's stage step
  - browser.mjs's `/site/camera.js` route
  - docs/platforms/wasm.md, and comments in cmd/grmob/main.go and new.go
- `wasm/camera.js` stays in the module, emptied down to a comment that says
  why. Apps scaffolded earlier keep their rendered build.sh, which runs
  `sync "$grmob/wasm/camera.js" …` under `set -eu`, so a module without the
  file breaks their build on the next upgrade. Checked with a scratch
  scaffold: with the old line appended, the build passes against the shim,
  and with the file moved away it fails at
  `cp: …/wasm/camera.js: No such file or directory`.
- Their host page still loads it, but `grmob web` only warns about a page
  that differs, so nothing is forced.
- `TestNewScaffoldsAnAppThatBuildsAndPasses` now asserts a new scaffold
  neither copies nor loads camera.js.

## N-153: EditableGrid's choice picker is its cell's whole box (1dc6393)

- **Go.** The choice cell sets `Padding(0)`. Its Select takes the cell's
  resolved padding (`gridSession.cellPadding`: cellBase's padding, then
  CellStyle's, side by side, with an axis shorthand standing in for an
  unset side) and `AlignSelf(stretch)`.
- **Compose.** GrMobSelect's Box has `contentAlignment = Alignment.CenterStart`.
- **iOS.** The item assumed the Menu already centred its label. It did not:
  the stretched label sat at the top ("Home" above "Rent" in the UI test's
  start shot). grMobBox gained a `contentAlignment: Alignment?` override,
  used ahead of grMobFrameAlignment, and GrMobSelect passes `.leading`.
  - Side effect: a Select with a stated Height now centres its label on
    every host.
- **Reproduction on the old build.**
  - Setup: GrMob_Camera with `wm size 1768x2208`, TalkBack off.
  - The page was nudged with `input motionevent` DOWN/MOVE/MOVE, a 0.6 s
    hold, then UP. That gets past touch slop at once, without a long press
    or a fling; slow `input swipe` calls became a text selection in the
    code block.
  - At the right offset, row 2's cells reached 5 px into the window
    (2140–2145), and uiautomator gave "Category, row 2" `[0,0][0,0]`.
  - A TalkBack walk from the top, at that position, said a bare "In list,
    4 items" before Row 1, then went Item, row 2 → Amount, row 2.
  - The walks before that were at phone size and at 1768×2208 straight
    from load. Neither reproduced the skip: it depends on where the page
    sits.
- **The fixed build at the same position.**
  - The node is `[757,2140]–[1164,2145]`, like its row.
  - The walk reads "Row 1 … In list, 4 items", then "Category, row 2" in
    place.
  - Its value "Food" was not spoken while the text was still below the
    window. Raised as N-186.
- **Look on three hosts.**
  - Android: emulator screenshot.
  - iOS: `testGridEditRoundTripAndDiscard`'s start shot.
  - Web: headless Chrome through wasm/shots with a scratch script that taps
    "The Widget Library", then the lesson. The text rows are
    pixel-identical to HEAD's.
- **Pins.** `TestEditableGridChoicePickerIsTheWholeCell` (CellStyle
  `PaddingLeft(20)` included) and `TestNativeSelectCentresItsLabelAcross`.
  Each fails on its mutation.
- **Harness notes.**
  - The Android Accessibility Suite notification prompt came back once.
    Tapping "Don't allow" with TalkBack off worked on the second try, and
    the permission is now USER_FIXED denied on GrMob_Camera.
  - `adb logcat -s talkback:V -v raw` captured nothing; parse the full
    logcat instead.
  - Scratch scripts (kb.py, walk.sh, parse.py, dumprows.sh) are in the
    session scratchpad, not the repo.
  - Restored afterwards: TalkBack off, TTS enabled, the HID FIFO's `sleep`
    killed, `wm size reset`.

## N-170: a Row's percentage Width on iOS (e168d1a), the item left Open

- **The change.** A Row child's percentage Width other than "100%" is
  CSS's percentage flex base:
  - FlexChildren sets `GrMobFlexPercentMain` and marks
    `percentWidthResolved`, so the child draws a fill.
  - With a definite extent, baseMains uses `max(fraction × extent, floor)`.
    A zero basis still wins. Without one, the base is the content.
  - The Row claims its offer through `containerMain`'s `percentCapped`
    argument, as a percentage MaxWidth does. Without that, the Row hugs
    and the fraction is taken of the fraction.
- **"100%" is excluded.** It stays the fill it was, because comps use it.
- **Probe.** In 300-wide Rows (268 across), the simulator and Chrome drew
  the same: 134 + 67; two 75% boxes at 134 + 134; 134 beside a grower; 140
  inside Padding(10). An unsized Row gives half of itself on each host.
  HEAD drew 178.7 + 100.7 and 134 + 204.
- **comps.ProgressBar.** Its fill is a percentage Width built with Sprintf,
  which a grep for literal widths misses. Its iOS caveat is gone: a 0.4 bar
  in a padded card drew 104.7 of a 262 track. Its doc, docs/components.md
  and docs/api were updated.
- **Checks.** `TestARowResolvesAPercentageWidthAsItsBase`, ios/verify, and
  four UI suites: NativeFloors, ZeroBasisAndGradients, RoundFour and Next
  (17 tests, 1 skipped for the hardware keyboard).
- **Remaining.** A percentage under a ZStack, a Scroll or a List.

## Run summary (both parts)

- Done:
  - N-181 `a0faa16`
  - N-180 `fd98220`
  - N-183 `a03c6ec`
  - N-182 `5b40262`
  - N-153 `1dc6393`
  - N-170's Row half `e168d1a`
- Raised: N-186.
- Skipped because they need the user: see part 1's triage.

## State left behind

- GrMob_Camera was shut down (`adb emu kill`), and so was the iPhone 17 Pro
  simulator. Both were off when the run began.
- The simulator's installed tutorial still carries the ProgressBar probe in
  lesson 1.1. The emulator's has none of the probes, since its last install
  was the N-153 build. Rebuild both from HEAD before judging a screen.

## Next

Closed: N-182, N-153. Declined: None. Raised: N-186.
Deferred: None. Promoted: None. Moved: None.
Updated: N-170. Full list: `ai_docs/todo/next-list.md`.
