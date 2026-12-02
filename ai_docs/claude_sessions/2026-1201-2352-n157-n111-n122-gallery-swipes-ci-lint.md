# N-157, N-111, N-122: CI lint seen strict; Gallery's swipes, zones and motion on the natives

Session: `1dae9841-941a-435c-9794-efe296257628`
**Date:** 2026-12-01 23:13 → 23:52 · **Branch:** master (9abf09d → 320adb8, 9a1967c, this doc)

## Ask

`/work-next-list`: do every Open and Validate item that does not need the
user, commit and push after each, and wrap every two or three items. This
doc covers the first batch. The triage (printed at the start of the run)
kept N-157, N-111, N-114, N-122, N-123, N-126, N-139 (P6), N-147, N-149,
N-153, N-158, N-160, N-161, N-162, N-163 and N-165 as doable here, and
skipped the rest for hardware (Fold6, Mi Max 3, a real iPad keyboard,
VoiceOver), the user's call (N-142) or a missing consumer (N-113, N-129).

## 1. N-157: CI's Android lint, seen strict (closed)

CI run 46787604462 (commit `4798870`), job "Android AAR and Compose
renderer". The "Run android/verify against the built AAR" step runs with
`GRMOB_VERIFY_STRICT=1`. It printed `OK: Android lint found no errors (0
errors, 60 warnings, 4 hints)` with no SKIP. The job's one SKIP is
`sources.sh`'s com.grmob.app, which runs before the AAR exists. The drill
step printed `OK: all three of android/verify's gradle-cache skips name a
command that clears them`. Read with `gh run view --log --job`.

## 2. N-111 and N-122: lesson 4.41's Gallery, checked by hand and by test

### Compose (GrMob_Foldable emulator, fresh `android/build.sh` + installDebug)

- **Watching a transition.** `settings put global animator_duration_scale
  10` slows Compose's animations tenfold, so `screencap` between frames
  catches the middle of a 320ms move. A small Go tool in the scratchpad
  tiled the frames into one sheet. The scale was put back to 1.
- **Slide**: the outgoing card moves off left as it fades, and the next
  one comes in from the right. **Deck**: the current card flies off left,
  tilted and fading. Previous brings it back over the fan, and the current
  card draws over the fanned ones with child order alone.
- **Zoom in place** ends right: edge to edge, square, no shadow. On the
  way in, the card is drawn displaced. At `animator_duration_scale` 50,
  uiautomator bounds mid-zoom put the gallery's top at y 902, the card
  group at 1068 and the picture at 1452 (bottom 1800). The stage shows a
  blank band over a strip of the picture's top. Four nested nodes carry
  `r.motion.zoom`, and on Compose each is its own `animateContentSize`.
  **Raised N-167.**
- **Rise flip**: there is none to see. The back snaps in and out under Rise,
  and the back's half of Fade snaps too. `GrMobScroll` builds its modifier
  from `node.style` without `animatedStyle` (every container composable
  runs it first), and Gallery's back face is a `core.Scroll`. The Image,
  CameraView, TabView and RichText arms do the same. **Raised N-166.**
- **The back face's Scroll** at a pinned height: with `font_scale` 2.0 and
  `wm size 945x2208`, River valley's back overflows. A swipe up inside it
  brings the Details rows into view, and the page stays put. With a back
  that fits, the same swipe scrolls the page. Both settings were put back.
- **Tap zones**: both edge quarters step, and a long press in the middle
  zooms.
- **WithTheme**: in night mode (put back), Polaroid stays a white print
  with dark ink and a legible Details list, and Cinema stays dark.
- **Swipes**: read from the "OnChange saw" readout. A swipe from the middle
  zone stepped without flipping, one from the trailing zone stepped once
  (not twice), a swipe right from the leading zone stepped back, and a
  vertical drag over the card scrolled the page without stepping.
- **RTL** (per-app Arabic, cleared after): a finger moving right is the
  next card, the right quarter steps back and the left one forward.

### SwiftUI (iOS 26.5 simulator, iPhone 17 Pro)

`ios/GrMobUITests/TutorialGallerySwipeUITests.swift` (new, five tests, all
green):

- a swipe from the middle or trailing zone steps once and fires no tap.
  SwiftUI's tap does fail once the finger travels, which GrMobSwipe's doc
  had only expected;
- a swipe that starts on the back face's ⟲ Button steps, and the Button
  still takes a plain tap;
- a long press in the middle zone zooms;
- under forced RTL a finger moving right is the next card, and the zones
  mirror;
- **a vertical drag that starts on the stage scrolls the page by 0pt**
  (up or down, middle or edge zone). The same 100pt drag on the prose
  scrolls it 90pt. With GrMobSwipe's `simultaneousGesture(DragGesture…)`
  switched off by a temporary environment switch (reverted), the stage
  scrolls like the prose. The test holds it as an `XCTExpectFailure`
  naming N-168. **Raised N-168.**

GrMobSwipe's doc (Renderer.swift) now records what was measured: the tap
failing, the Button, RTL, and the scroll the gesture holds.

Two things in the test's geometry, found the hard way:

- A filled image's accessibility frame is the **scaled bitmap**: 426pt
  wide at x −12 on a 402pt phone, not the box that clips it. Taps "10% into
  the picture" landed in the page margin, which first looked like the zones
  not mirroring under RTL. The stage's sides now come from the Previous and
  Next buttons at the ends of the nav row.
- Scrolling to the gallery with `app.swipeUp` starts at the window's
  centre, which is where the stage settles, and so stalls on N-168. The
  test drags from 30% of the height instead. A swipe from an element under
  the status bar scrolled the page to the top, which spoiled one control
  run.

### The web, under CDP touch (scratch probe)

Headless Chrome at 390 × 844, `mobile` and touch emulation on, with
`Input.dispatchTouchEvent` drags over the tutorial's wasm build (a scratch
`touch.mjs`, not committed). In LTR and RTL a horizontal swipe steps the
right way, once. A vertical drag on the stage scrolls the page as far as
one on the prose (249 vs 243px), so `touch-action: pan-y pinch-zoom` hands
the pan over. A tap in the middle still flips. A phone browser is still
unswiped.

## 3. State left as found

Emulator: `animator_duration_scale` 1, `font_scale` 1.0, `wm size reset`,
night mode off, the app's locale cleared. The tutorial on it is this
session's build. The simulator stays booted.

## Files

- `ios/GrMobUITests/TutorialGallerySwipeUITests.swift` (new)
- `ios/GrMob/Runtime/Renderer.swift` (GrMobSwipe's doc only)
- `ai_docs/todo/next-list.md`

## Next

Closed: N-157. Declined: None. Raised: N-166, N-167, N-168. Deferred: None.
Promoted: None. Moved: None. Updated: N-111, N-122. Full list:
`ai_docs/todo/next-list.md`.
