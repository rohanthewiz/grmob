# N-139 P6c, N-147, N-149: applySwipe's early return, Discussion's tree, a snooze decision

Session: `1dae9841-941a-435c-9794-efe296257628`
**Date:** 2026-12-02 00:27 → 00:33 · **Branch:** master (4473138 → b5e41e0, 4dd33f7, 1b14b24, this doc)

## Ask

`/work-next-list`, fourth batch: the low-value Open and Validate items, in
ID order.

## 1. N-139 P6c: applySwipe returns early (landed; P6a and P6b remain)

- `wasm/grmob-runtime.js`: `applySwipe` returns at once when the node
  claims neither swipe axis and its element carries none of the
  function's marks (`listener_onSwipe`, `listener_onVerticalSwipe`,
  `swipeTouchAction`). The create path calls it for every node with
  props, and the plan's profile put 16–19 ms of 603 on it. An element
  losing a claim still has its marks, so it takes the full path and is
  cleared.
- `wasm/verify/swipe_test.mjs`: a node that never swipes gains no marks
  and no `touch-action`, and a vertical-only claim still clears when it is
  dropped. Break-tested: an early return without the mark checks fails this
  test and "the swipe follows its prop through patches". `wasm/verify/run.sh`
  and `go test ./wasm/...` pass. (The shim answers `undefined` for a style
  property nobody set, where a browser says `""`.)
- **P6a is not what the plan says.** `styleFromGrMob` writes `overflow`
  before `overflowX` and `overflowY`. The total update path's empty
  longhand after a non-empty shorthand clears that axis of the clip, so a
  create path that skipped empty values would style an element differently
  from an update. It is equivalent only if those two are written whenever
  `overflow` is non-empty, and that needs a browser to prove (dom.mjs has
  no shorthands). Recorded in N-139. P6b is untouched.

## 2. N-147: Discussion's header rows in XCUITest's tree (closed)

A temporary XCUITest (deleted) dumped 4.40's tree on the iOS 26.5
simulator. Each header row is one StaticText named for the row ("Ben,
reply to Ana, 1h"). "Ben" (the avatar, 28 × 28), "Ben" (the name) and "1h"
are its children in that tree. The avatar is `AccessibilityHidden` in Go,
so the subtree is SwiftUI's automation view of a combined element, not
stops VoiceOver makes. The 2026-10-10 reading had listed the children
without their parent. VoiceOver itself is unheard.

## 3. N-149: left for a decision

The item offers two designs without a preference, which the run treats as
the user's call. The item now carries a recommendation for the first:
report OS snoozes in the sweep's reply and fold them into the hook's
snoozes, which makes `Snoozed()` truthful. It is marked (user's decision).

## Files

- `wasm/grmob-runtime.js`, `wasm/verify/swipe_test.mjs`
- `ai_docs/todo/next-list.md`

## Next

Closed: N-147. Declined: None. Raised: None. Deferred: None. Promoted:
None. Moved: None. Updated: N-139, N-149. Full list:
`ai_docs/todo/next-list.md`.
