# iOS percentages, a phone browser's camera, and late alarms

Session: `2fdb9259-6088-4204-a8bb-775c5b85cb88`
**Date:** 2026-12-23 14:27 → 15:12 CST · **Branch:** master (2791703 → this commit)

First wrap of a `/work-next-list` run. The second covers N-186, N-187, N-188,
N-152 and N-191.

## N-170: a percentage on iOS is of the parent

The item said a ZStack, a Scroll and a List were left. Measuring found the
first right, the other two wrong in a different way, and two cases nobody had
listed that were worse than any of them:

| Child of a 200 × 60 container | iOS before | Chrome |
|---|---|---|
| Row, Height 50% | 269 tall, squeezing the page | 30 |
| wrapping Row, Width 50%, only a fill | 0 wide, not drawn | 100 |
| Scroll or List, Width 50% | 200, the stretch | 100 |
| sideways Scroll, Height 50% | 15, of its tallest child | 30 |
| ZStack, 50% × 50% | of the window | 100 × 30 |

The wrapping Row was this list's own doing: the Row change of 2026-12-08 marked
a percentage child as "resolved by the layout", and the wrap layout is a
different layout that never read the fraction.

- **`containerRelativeFrame` is only right along a ScrollView's axis.** Across
  it a ScrollView is as big as its content, so "half the container" is half of
  the child itself. A lone 50% box came out a third of a point wide.
- **A Row has to be told whether its height is known.** Its proposal holds
  whatever height its parent had to spare. `FlexChildren.crossKnown` says it,
  and a percentage Height is auto when it is not, as in CSS.
- The ZStack's rule went into `GrMobStackSolver.offer`, which `ios/verify`
  runs. The rest is wiring, pinned from source.

**How it was measured.** A scratch app over the real `ios/GrMob/Runtime` files
with a stub bridge, rendering one Go tree with a colour per box, beside
headless Chrome drawing the same tree through htmlout. ImageMagick reads each
colour's box off the two screenshots. Both hosts take 8 seconds together, so
each change was measured rather than argued. 17 of 18 boxes agree; the last is
N-193.

## N-184: the camera in a phone browser

Chrome 158 on the emulator, the tutorial's wasm build, lesson 4.45. Everything
on the item's phone-browser and Chrome lines ran: the capture input, the cancel
event, the size cap, the viewfinder, and the real `BarcodeDetector` on a QR code
hung in the emulator's virtual room. Two comments were wrong and are corrected:

- "rear" and "front" both open the camera app on its last choice;
- Chrome asks for the camera permission the first time, and a refusal reaches
  the page as a cancel.

The item stays in Validate for the iPhone, the Fold6 and a recreated Activity.

## N-192: a scheduled notification sets two alarms

Without the exact-alarm grant, one inexact call fires in Doze but may be three
quarters of the remaining time late, and the other is held to 10 minutes but not
in Doze. `DueAlarm.kt` sets both, for notifications and for the end of Do Not
Disturb, which had the remedy already and now shares it. The store's claim is
what keeps the second to arrive from posting again.

Measured with the process killed and no grant (API 36 emulator):

| Timer | Window before | Window now | Rang |
|---|---|---|---|
| 25 min | 18m44s | 10m | 4m38s late |
| 1 min | 45s | 45s | 44s late |

Each posted once and left no alarm set. A Do Not Disturb session was taken
through Start, Pause, Resume and the app's death on the same build.

The comments, the docs and two lines of lessons 4.19 and 4.47 said "a minute" or
"minutes" late. They say 10 minutes, or more.

## Checked

- Every commit: `go test ./...`, vet, gofmt, `ios/verify`, `android/verify`, the
  browser suites. The N-192 commit was staged by hunk, so it was also built and
  tested alone in a scratch worktree.
- N-170: nine tutorial UI suites on the iOS 26.5 simulator, 23 tests.
- The browser suites fail beside two compilers: headless Chrome misses its
  15 s answer limit. Alone they pass. Two parallel simulator clones took the
  load average past 100 with no test finished, so UI suites run serially.

## State left behind

The `GrMob_Camera` emulator is running for the next batch. Its Chrome has its
camera permission and command line back as they were, and the virtual room its
default posters. The tutorial there holds the notification grant and Do Not
Disturb access until the run ends.

## Next

Closed: N-170, N-192. Declined: None. Raised: N-193.
Deferred: None. Promoted: None. Moved: None.
Updated: N-184. Full list: `ai_docs/todo/next-list.md`.
