# N-114, N-122, N-123, N-126: phone browsers, the iPad share popover, the cart and BibleStudy on both natives

Session: `1dae9841-941a-435c-9794-efe296257628`
**Date:** 2026-12-02 00:11 → 00:27 · **Branch:** master (1ec2190 → bb3bfa0, 08fb55e, this doc)

## Ask

`/work-next-list`, third batch: the medium-value Validate items whose
checks can run on this Mac's emulator and simulator.

## 1. Phone browsers without a phone

The tutorial's wasm build (`GOOS=js GOARCH=wasm go build ./wasm`) was put
behind a static server on the Mac, with a page booted the way
`wasm/verify/browser.mjs`'s LIVE_PAGE boots it, routed to 4.41.

- **Chrome 156 on the Android emulator** loaded it through `adb reverse
  tcp:8765 tcp:8765` (Chrome's notification prompt was dismissed once).
  `adb input` touches went to a real phone browser. A swipe steps once
  each way, a vertical drag on the stage scrolls the page (the readout
  moved from y 1858 to 1294), and a tap flips. Share opened Android's
  chooser as "Sharing text: High peaks https://picsum.photos/id/1018/900/600".
- **Safari on the iOS simulator** loaded it at localhost directly. A
  temporary XCUITest (deleted, project regenerated) drove
  `XCUIApplication(bundleIdentifier: "com.apple.mobilesafari")` after
  `simctl openurl`. Swipes stepped both ways, a vertical drag on the stage
  scrolled 110pt, and Share opened the system sheet with the picsum.photos
  preview.

That finished **N-122** (closed) and N-114's phone-browser bullet.

## 2. N-114: the iPad popover

`TutorialShareSheetUITests` on the iPad Pro 11-inch (M5) simulator passes.
The sheet is a popover in the middle of the window with no arrow, as
`ios/GrMob/App/Share.swift` anchors it, and nothing raises. xcodebuild
booted the iPad and shut it down again. What remains of N-114: a messenger
receiving the shared text on Android, and Firefox's clipboard fallback
(Firefox is not installed here).

## 3. N-123 and N-126 on both natives

- **A temporary build** of 4.43 (reverted, both devices rebuilt from HEAD
  after) gave the kettle an `ImageURL`, put CartButton in
  `comps.AppBar{Actions}`, and opened the store with
  `cartdb.Open(filepath.Join(mobile.DataDir(), "probe-cart.bytdb"))`,
  seeding only when empty. On both natives the 64pt thumbnail is filled and
  rounded, the Stepper and Remove share a row, the badge sits at the bar's
  trailing edge, and the promo field fills its row up to Apply. A kettle
  bumped to 2 survived `am force-stop` (Android, under `files/`) and
  `terminate` (iOS, under `Library/Application Support`). The probe
  databases were deleted afterwards, via `run-as` and the simulator's data
  container.
- **One ANR**: the first cold launch of the probe build after install went
  "isn't responding" while a uiautomator dump ran. Later launches did not.
  The same store sequence on the Mac (two mounts, each opening the database)
  takes 12ms, and btypedb takes no file lock. It was not chased further.
- **SwipeToRemove**: on the emulator a vertical drag over a line scrolled
  and a leftward swipe removed the line (4 → 2 items).
  `ios/GrMobUITests/TutorialCartAndStudyUITests.swift` (new) does it on
  the simulator (3 → 1). The vertical drag is N-168's case on a second
  widget.
- **BibleStudy**: at 360dp on the emulator the verse numbers hang and the
  sheet opens over the card. Cross-references opened Chrome at
  `…/kjv/psa/23/2/t_corr_501002`, which landed on the Cross-Refs tab (the
  Treasury of Scripture Knowledge). The new UI test taps verse 2, finds the
  sheet "Psalms 23:2 (KJV)", and taps Cross-references into Safari, which
  it then terminates.

Both items stay in Validate for VoiceOver. N-123 also has TalkBack's
refusal alert left.

## Lessons

- The iOS tutorial's bundle id is `com.grmob.demo`, not `com.grmob.app`
  (that is Android's). `simctl get_app_container <udid> com.grmob.demo
  data` finds its files.
- `XCUIApplication(bundleIdentifier: "com.apple.mobilesafari")` can be
  driven by elements and coordinates once `simctl openurl` has opened the
  page. Only `open(url)` from the test failed before.

## State left as found

Emulator: window size reset, Chrome stopped, `adb reverse` removed, the
tutorial at HEAD. Simulator: Safari terminated, the tutorial at HEAD, the
iPad shut down. The static server was stopped.

## Files

- `ios/GrMobUITests/TutorialCartAndStudyUITests.swift` (new)
- `ai_docs/todo/next-list.md`

## Next

Closed: N-122. Declined: None. Raised: None. Deferred: None. Promoted:
None. Moved: None. Updated: N-114, N-123, N-126. Full list:
`ai_docs/todo/next-list.md`.
