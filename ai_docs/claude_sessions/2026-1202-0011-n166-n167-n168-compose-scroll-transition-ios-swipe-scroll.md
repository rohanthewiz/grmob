# N-166, N-167, N-168: Compose's Scroll eases its style, the zoom question, iOS swipes let the page scroll

Session: `1dae9841-941a-435c-9794-efe296257628`
**Date:** 2026-12-01 23:55 → 2026-12-02 00:11 · **Branch:** master (a49a445 → 583726a, 89af3aa, 77a0ba6, this doc)

## Ask

`/work-next-list`, second batch. The three defects the first batch raised
from lesson 4.41's Gallery (`2026-1201-2352-n157-n111-n122-gallery-swipes-ci-lint`)
are value medium, the highest in Open, so they went first.

## 1. N-166: Compose's Scroll ignored a Transition (closed)

`GrMobScroll` built its box from the raw `node.style`. Every container
composable runs `animatedStyle` first, which eases Translate, Opacity and
the fill by hand. The size half, `animateContentSize`, lives in
`boxModifier`, so a Scroll's size eased but nothing else did. Gallery's back
face is a Scroll, so on Compose its Rise flip and the back half of its Fade
flip jumped.

- Now through `animatedStyle(node.style)`: GrMobScroll (both arms),
  GrMobGrowStrip, the Image, CameraView and unknown-node arms of the
  dispatch, GrMobTabView, and the rich text editor. `animatedStyle` became
  `internal` so GrMobRichText.kt can reach it, and the anchor in
  `opacity_test.go` moved with it.
- `TestComposeBoxesReadTheAnimatedStyle` (mobile/verify/opacity_test.go)
  forbids `node.style.boxModifier(` in Renderer.kt and GrMobRichText.kt and
  pins every arm. Break-tested on the vertical Scroll.
- Seen on the emulator at `animator_duration_scale` 10: the back rises over
  the picture, and on the way down the frame's Overflow cuts it at the
  card's bottom edge.
- Buttons, text fields and the code editor still read the raw style. They
  hand it to material3's container or to a View, and nothing asks them to
  fade. The test's doc says so.
- android/verify passed with lint. The four extra lint warnings over CI's
  60 are not from this change: the one on GrMobRichText.kt is the existing
  `extra` parameter name.

## 2. N-167: Compose's in-place zoom (left Open as a decision)

- The web is fine. In headless Chrome with CDP `Animation.setPlaybackRate`
  0.05 at stage heights 305, 373 and 430px, the picture stays at the
  stage's top and the caption at its bottom.
- Why Compose differs: `animateContentSize` animates any change in a
  node's measured size, a parent-driven one included, and restarts the
  full tween whenever the target moves. Each nested node with a Transition
  chases the one above it. The card layer is 100% × 100% under the 320ms
  card Transition, and the frame is a px height coerced under the layer.
  core.ZStack centres the smaller child, so a blank band opens above it.
  CSS transitions only a declared value, and a percentage follows its
  parent per frame.
- No narrow fix exists in comps or in GrMobZStack. ZStack centres children
  on every target; that is core's contract. The real fix changes what
  every Compose size animation does, so the item now carries the question:
  (a) animate declared sizes CSS-style (recommended), (b) lookahead-based
  `animateBounds`, (c) leave it.

## 3. N-168: on iOS 18+ a vertical drag on a swipeable view did not scroll (closed)

- `GrMobSwipe` on iOS 18+ is now `GrMobSwipePan`, a
  `UIGestureRecognizerRepresentable` wrapping a UIPanGestureRecognizer. Its
  delegate answers true to `shouldRecognizeSimultaneouslyWith`, and it has
  `cancelsTouchesInView = false`. It reports at `.ended` with
  `translation(in: nil)`. iOS 17 keeps the simultaneous DragGesture, and
  both call one `report`.
- The pan is attached only to a node that claims a swipe. A disabled
  recognizer on every node would keep one view type (GrMobEscapeClaim's
  argument), but at a UIKit recognizer for every Text and Box on every
  screen. The doc records the trade: a node whose claim flips is rebuilt,
  and neither Gallery nor CartLine flips it.
- The vertical drag test first failed as "expected failure but none
  recorded", which is the fix showing. It then lost its `XCTExpectFailure`.
  All five tests in the class pass. ios/verify passed (including the macOS
  typecheck, where `#if canImport(UIKit)` keeps the DragGesture), the
  Release build for the simulator succeeded, and TutorialScrollUITests and
  TutorialShareSheetUITests still pass.

## Lessons

- **Compose honours `animator_duration_scale`**, so 10 or 50 plus
  screencaps or `uiautomator dump` between frames shows the middle of a
  200–300ms transition. Chrome's equivalent is CDP `Animation.enable` with
  `Animation.setPlaybackRate`.
- **XCTExpectFailure as a defect pin** works well: the fix shows up as
  "expected failure but none recorded", which proves the test measures the
  defect, and the next step deletes one line.

## Files

- `android/app/src/main/java/com/grmob/runtime/Renderer.kt`,
  `GrMobRichText.kt`
- `mobile/verify/opacity_test.go`
- `ios/GrMob/Runtime/Renderer.swift`
- `ios/GrMobUITests/TutorialGallerySwipeUITests.swift`
- `ai_docs/todo/next-list.md`

## Next

Closed: N-166, N-168. Declined: None. Raised: None. Deferred: None.
Promoted: None. Moved: None. Updated: N-111, N-122, N-167. Full list:
`ai_docs/todo/next-list.md`.
