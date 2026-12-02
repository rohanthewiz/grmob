# /work-next-list, first batch: N-066's iOS corner, N-174's SwiftUI fold, N-002 on Compose

Session: `2cab1c94-519c-4541-a7db-fff5983732fe`
**Date:** 2026-12-02 → 13:46 · **Branch:** master (e76724d → this commit)

## Ask

`/work-next-list` over the whole list: do every Open and Validate item that
needs no input from the user, commit and push after each, and wrap every
2–3 items. This doc covers the first batch.

## Triage

No grmob peer sessions were running. emulator-5554 (GrMob_Foldable, API 36)
and the iPhone 17 Pro simulator (iOS 26.5) were up.

Doable: N-066, N-174, N-002, N-153, N-173, N-170, N-139 (P6a/P6b).
Skipped, needing the user:
- N-142, N-149, N-175: the user's decision.
- N-172: a new gesture API that nobody has asked for.
- N-051, N-049: the Mi Max 3 or an API 29 image.
- N-004, N-028, N-040, N-043, N-065, N-097, N-148, N-006, N-030: a real
  iPad, iPhone or Fold6, or a person.
- N-044: no iOS 17 runtime.
- N-062, N-064, N-068, N-070, N-072, N-111, N-123, N-126: only VoiceOver, a
  browser screen reader or a phone measurement remains.
- N-114: no Firefox, no messenger.
- N-152: needs TTS on.
- N-005: maybe later.

## 1. N-066: NumberPad's blank corner on iOS (`e6fce5c`)

The N-171 session's scratch app (`grprobe`: renders a Go tree through a copy
of `ios/GrMob/Runtime`, plus an in-app walk of UIKit's accessibility
containers shown in a tiny Text) was copied into this session's scratchpad
and pointed at `comps.NumberPad`.

- HEAD: the walk reads 1–9, 0, Delete. No corner.
- With the runtime files from before N-171 (`git show 42e0b62^:`), it reads
  `' '` at (16, 314) between 9 and 0.
- XCUITest lists the corner both ways, since the pad is a labelled
  `.contain` group.

So VoiceOver skips it on iOS 18+. The bullet in N-066 is updated. The item
stays in Validate for the haptic, the swatches under VoiceOver and a real
finger on RangeSlider.

## 2. N-174: the fold, explained; a fix parked; pins landed (`f91b319`)

### The mechanism (plain SwiftUI, iOS 26.5, UIKit `accessibilityFrame`)

SwiftUI folds a view that is not an accessibility element, and states *any*
accessibility modifier, into its one visible element when it has exactly
one. That element's frame becomes the union of the whole view, hidden Text
and Images included. Here an HStack holds an 80pt labelled cell and a
hidden Text:

| the HStack states | the cell's frame |
|---|---|
| nothing | 31pt (its text) |
| `accessibilityAddTraits([])` | 117pt |
| `accessibilityHidden(true, isEnabled: false)` | 117pt |
| traits, with a second visible cell | ~33pt each, no fold |
| `.accessibilityElement(children: .contain)`, then traits | 29pt |

Nothing on the hidden side stopped it: ignore inside or outside the hidden
(outside it makes a new visible empty element), an empty label, a
representation of nothing, a drawingGroup, a hidden `.contain`.

Every GrMob node states `GrMobHidden`'s `isEnabled:` form and `grMobRole`'s
empty traits and heading. The bisection in the runtime copy used EXP
launch-env switches and AnyView. Swapping a Row's FlexChildren for
PlainChildren seemed to fix it, but that branch also dropped the Row's
`grMobBox`. The Row's own modifiers were the cause: dropping either kind
alone did nothing, dropping both fixed it.

### The candidate fix, and why it did not land

"Quiet" containers: a Row (both arms), Column/Card/Box or ZStack with no
label, hint, role, selection, current state, value text or tap states
neither modifier (`GrMobRoleModifier`; `GrMobHidden` with a `quiet` arm).
Hiding reaches the elements below through `\.grMobAccessibilityHidden`,
and every other node states `accessibilityHidden(true, isEnabled: hidden ||
inherited)`. Quietness reads no hidden flag (N-106). The iOS 17 arm is
unchanged.

- Probe walk: the same members in the same order as HEAD, only folded
  frames changed (Gallery card 724 → 354, the h-groups 279 → 160).
- ios/verify passed, Release build included. mobile/verify pins were written.
- `TutorialHiddenSubtreeUITests` (the Drawer) passed, and so did the
  StockTicker suite, with a new frame assertion (2194 → about one copy's
  width).
- But `TutorialGallerySwipeUITests.testTheTurnFlipShowsOneFaceAtATime` fails
  every run: XCUITest computes no hit point (`{-1, -1}`) for the back's Show
  picture after a live Turn flip. On HEAD it passes.

Chased it with a temporary in-app hook (`ZZProbeAXHit.swift`, a timer
behind `GRMOB_AXHIT`, since deleted). On both runtimes the button's object
is stable, and its frame, activation point and `_accessibilityVisibleFrame`
are equal. `accessibilityHitTest(_:event:)` (iOS 18) and the window's
private `_accessibilityHitTest:withEvent:` both return it. XCUITest's tree
differs in shape only: the Button gains a StaticText "⟲" child, Details rows
turn from Other into StaticText, and empty 0×0 Others go. Bisected: the
`inherited` arm is the trigger. A static Turn-flipped Gallery in the probe
is hittable both ways, so it needs the live flip.

Since VoiceOver's touch exploration can't be checked on the simulator, the
fix was reverted, not shipped. It is kept as
`ai_docs/plans/n174-quiet-containers.patch` (runtime plus mobile/verify; it
applies to HEAD).

### What landed

Two `XCTExpectFailure` pins that record the defect on HEAD, both seen as
"Expected failure":

- `TutorialHiddenSubtreeUITests.testTheCurrentCardsFrameTakesInTheHiddenCards`
  measures the card against its own picture (734 vs 426), not the stage. A
  filled picture's frame is its scaled bitmap, so the stage was the wrong
  yardstick.
- The frame check in StockTicker's glide test (2194 vs about 1080).

## 3. N-002: Compose screen readers (`d57efda`)

The tutorial was rebuilt and reinstalled on GrMob_Foldable (the install was
10:22). The TalkBack harness from the N-153 session (`tb.sh`: TTS disabled,
a `hid` boot keyboard through a FIFO, Alt+Right/Left, Tab, Enter) was copied
into this scratchpad.

- 4.15: the Stepper is "2, Guests", then Decrease and Increase, with no
  separate "2". The Rating reads "1 of 5, Button", then the group "0 of 5,
  Your rating", then stars 2–5. Raised as **N-176**.
- 4.18: Alt+Enter on the ☰ opens the drawer; "Notebook" once, Close
  Notebook, "Selected, Inbox", Starred, Archive, Trash; content behind
  skipped.
- 4.17: "Sort: Newest, Button", "Actions for … , Button" (no popup word,
  as GrMobStyle.kt documents). With "an" typed (TalkBack off for the
  typing): "Clear Country, Button", "Country suggestions", "Not selected,
  Canada. North America" … "Japan. Asia", "5 of 6 matches".
- 4.13: the toolbar is "Editing", then its three buttons (no toolbar role
  word on Compose, by design).

Restored afterwards: services null, `accessibility_enabled` 0, TTS enabled,
the keyboard gone from `dumpsys input`.

## Gotchas worth keeping

- The Gallery tests' screenshot env var is `GRMOB_SHOT_DIR` (no S);
  StockTicker's is `GRMOB_SHOTS_DIR`.
- `UIWindow.accessibilityHitTest(_:event:)` is iOS 18 API; wrap it in
  `#available`.
- `TEST_RUNNER_<NAME>` passes env to the XCUITest runner, which can pass it
  on through `launchEnvironment`.

## Next

Closed: None. Declined: None. Raised: N-176. Deferred: None. Promoted: None.
Moved: None. Updated: N-066, N-174, N-002. Full list: `ai_docs/todo/next-list.md`.
