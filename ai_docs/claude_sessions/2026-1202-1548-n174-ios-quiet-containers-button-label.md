# N-174 closed: quiet containers on iOS, and the Button label they exposed

Session: `10e2e2a0-4c0d-4cd8-9b93-614f8b0d5720` (continues `690da6fc-f8e3-49cd-b592-e6c724109ff4`, cleared mid-item)
**Date:** 2026-12-02 → 15:48 · **Branch:** master (3e51b15 → f408410, then this commit)

## Ask

Work Next-list item N-174: on iOS a labelled element beside hidden text
reports an accessibility frame that takes the hidden text in. A candidate
patch (`ai_docs/plans/n174-quiet-containers.patch`) existed but broke
XCUITest's hit point for the Gallery back face's Show picture after a Turn
flip. Then `/sess-wrap`.

## 1. The hit point, found and fixed (before the /clear)

The earlier context of this session applied the quiet-containers patch and
asked XCTest's own hit test what sits at Show picture. That query is
`XCAXClient_iOS hitTestElement:withPoint:error:`, which goes through the
app's accessibility runtime, not SwiftUI's view hit testing (recipe in the
`xctest-ax-hit-test-probe` memory). It answered with a "⟲" StaticText.

A plain-SwiftUI probe app (HBProbe) reproduced it. A Button that has been
hidden and shown, by its own `accessibilityHidden` or an ancestor's, exposes
its label Text as an element of its own, and the hit test returns the Text.
The modifier forms tried all did it: the one-argument form, `isEnabled:`, an
HStack around the Button with or without combine, a label, and empty traits.
The one exception: the label Text stating the same
`accessibilityHidden(true, isEnabled:)` as the Button. Bisected in the
runtime, the trigger is the inherited arm: the turned-away face, now quiet,
leaves its hiding to its leaves, so the Button itself toggled.

Fix: `GrMobControlLabelHidden` (GrMobStyle.swift) reads
`\.grMobAccessibilityHidden` and states the two-argument form. It is applied
inside `GrMobButton`'s label closure. Menu items open in a popup and both
Toggles use `EmptyView` labels, so GrMobButton is the only control that
needs it. On the fix, the Gallery, HiddenSubtree and StockTicker suites passed,
`testTheTurnFlipShowsOneFaceAtATime` included, and both XCTExpectFailure
pins reported "none recorded". Those pins became plain assertions. Go pins
added: `TestAQuietContainerStatesNoAccessibilityModifier` and
`TestAButtonsLabelHidesInStepWithTheButton` (mobile/verify).

## 2. The full UI suite, and two tests that read the old fold

The full run (78 tests) left three tutorial failures beyond the five that
need other example apps built in (Audio, GrMobUITests, TodoApp). All three
passed on HEAD when run alone, from a scratch `git worktree` with the
Frameworks dir symlinked and `xcodegen generate`.

- **NativeFloors 1.4** (`testAPercentageMinWidthFloorsTheBox`): the test
  read each unlabelled demo box off its letter, because the letter's frame
  used to be the whole box's. That was the fold itself. A quiet box no
  longer folds, so "A" is its own 12pt. The rewrite derives the box from
  the letter: demoBox's fixed padding (A 10pt, B 18pt) and the centred
  letter. B's position one gap later also checks the centring.
- **DevicePass 4.25** (`testRangeBandAndTodayCell`): it read today's numeral
  as a StaticText child of its cell. On HEAD a cell listed its numeral and a
  5×5 dot "Other"; on the fix a cell lists no children. The rewrite compares
  today's cell with the 12th's inside the 10→16 band. Both are painted to
  their edges and report 44×43.3pt, so a ring that made today taller would
  show as a taller frame. Not checked against a reverted calendar, since
  that needs a framework rebuild. The cells also now report Disabled on the
  cell itself; HEAD marked only the children.
- **AlarmNotify** relaunch sweep: passes alone on both runtimes, and fails
  the same way on HEAD when run after `testAlarmRingsAsANotificationWithTheAppClosed`.
  That test ends on its own "Try it" banner, which the sweep test's query
  probably finds. This predates N-174, so it was raised as N-177.

Final checks on the current tree: HiddenSubtree, StockTicker, GallerySwipe,
KeyShortcuts, NativeFloors and DevicePass, 48 tests, 0 failures. ios/verify
passed, Release build included, as did `go test ./...`. One doc paragraph from
before the /clear claimed why HEAD's Scroll face spared the Button. That
was not measured, so it now says so.

Committed as `f408410` (only this session's paths) and pushed. The scratch
`ZZHitProbeUITests.swift` was deleted and the worktree removed.
`ai_docs/plans/n174-quiet-containers.patch` stays as history. What landed is
that patch plus GrMobControlLabelHidden.

## Not checked

VoiceOver itself, since the simulator cannot run it. The frame and hit test
measured are the ones it reads, but the ring and touch exploration on a
device remain unheard.

## Next

Closed: N-174. Declined: None. Raised: N-177. Deferred: None. Promoted:
None. Moved: None. Updated: None. Full list: `ai_docs/todo/next-list.md`.
