# N-114, N-179, N-153: the share fallback, a toast screen readers hear, and the grid cell TalkBack skips

Session: `06677576-d109-4209-9151-4df9de996cd3`
**Date:** 2026-12-02 19:10 → 19:51 · **Branch:** master (564318d → ad89fac, 6a3ef2c, 1beaffd, this doc)

## Ask

`/work-next-list` over the whole list: do every Open and Validate item that
does not need the user, commit and push after each, and wrap every two or
three items.

## Triage

Doable here: N-114 (medium), N-153, N-170, N-177, N-178. N-179 was raised
during N-114 and done next.

Skipped as needing the user:
- N-051 and N-049 need the Mi Max 3, or an API 29 emulator image that is not installed.
- N-139 is only P8b, a decision deferred until a 10,000-row table exists.
- N-142, N-149 and N-175 are the user's decisions.
- N-172 is a new pinch and pan API that nobody has asked for.
- N-152 needs TalkBack heard with speech on.
- N-002, N-004, N-005, N-028, N-030, N-040, N-043, N-044, N-062, N-064,
  N-065, N-066, N-068, N-070, N-072, N-097, N-111, N-123, N-126 and N-148
  need VoiceOver, a real iPad keyboard, real hardware or an iOS 17 runtime.

## 1. N-114: the last two share checks (closed)

- **Firefox's case, without Firefox.** A scratch CDP probe served the
  tutorial's wasm build (`GOOS=js GOARCH=wasm go build ./wasm`) behind a page
  that deletes `Navigator.prototype.share` and `canShare` before any script
  runs, booted as `wasm/verify/browser.mjs`'s LIVE_PAGE does, and routed it
  to 4.41. Headless Chrome 158 then had `typeof navigator.share` "undefined".
  A real mouse click on the first card's Share gave:
  - `share` answered `{ok:false}`;
  - the clipboard held "River valley https://picsum.photos/id/1015/900/600";
  - "Copied to clipboard" was drawn at the window's foot (screenshot).
  The result was the same with no clipboard permission granted before the
  click. Chrome grants a page clipboard-write anyway, so Firefox's need for
  the tap's transient activation is the one part Chrome cannot stand in
  for. As a control, with the API left in, the click wrote nothing while
  the sheet was pending.
- **A messenger.** On the GrMob_Foldable emulator, 4.41's Share opened the
  chooser and Messages took it: its share screen held "River valley" and
  the link on two lines of one compose field. It was backed out unsent.

## 2. N-179: a toast is read out (raised, landed, moved to Validate)

N-114's probe found the toast with no role and no live region. On iOS,
`showToast` adds a UILabel and posts nothing. Android's own `Toast` is read
by TalkBack.

- **Web** (`wasm/grmob-runtime.js`): `ensureToastLayer` sets
  `aria-live="polite"`. It is not `role="status"`, which is atomic and would
  read a second stacked toast together with the first. A toast that arrives
  as the layer is created lands after `TOAST_REGION_SETTLE_MS` (100 ms), so
  the region is already in the accessibility tree when the first message
  appears. That covers the page's first toast, and the first after a
  re-mount detached the layer. The duration counts from when the toast lands.
- **iOS** (`ios/GrMob/App/SystemEvents.swift`): `UIAccessibility.post(notification:
  .announcement)` with an `NSAttributedString` carrying
  `.accessibilitySpeechQueueAnnouncement: true`. It waits for speech already
  under way, which is the web's "polite".
- **Seen** in headless Chrome 158's `Accessibility.getFullAXTree`. 4.41's
  "Copied to clipboard" sits under a `generic` node with live=polite, both
  first and second. A toast shown with 6.6's Dialog open (`aria-modal`) is
  not ignored either.
- **Pinned** by `TestAToastIsReadOutOnEveryHost` (mobile/verify,
  `liveregion_test.go`, so no new Go file) and by "a toast lands in a live
  region that was in the document before it" (`runtime_test.mjs`). The
  existing styled-toast test now drains the 100 ms timer. Each pin failed on
  its mutation: no delay, no aria-live, `.layoutChanged` instead of
  `.announcement`.
- **Checks.** `wasm/verify/run.sh` (browser checks included), `go test
  ./...`, `go vet` and a simulator build of GrMobApp all passed. A screen
  reader saying the toast is the Validate part.

## 3. N-153: why TalkBack skips row 2's Category cell (cause found, left Open)

A temporary probe was added to the app, triggered by broadcast and reverted
afterwards:
- `N153Probe.kt` walked the AndroidComposeView's node provider.
- Reflection read Compose 1.10's private `idToBeforeMap` and `idToAfterMap`,
  `getCurrentSemanticsNodes`, and each node's `boundsInWindow`.
- A wrapper around the view's AccessibilityDelegate logged every
  `performAction`.

Child ids came from the hidden `getChildId` under `settings put global
hidden_api_policy 1`, deleted afterwards. The walks used the emulator
harness: TTS disabled, a HID boot keyboard through a FIFO (`hidkb.py` in the
scratchpad), and Alt+Right and Alt+Left.

- Compose populates `contentDescription` and the traversal maps only while
  a service is bound, so dumps taken with TalkBack off showed `desc=null`
  and `before=-1`.
- **Forwards from the top**, TalkBack's first stop in the list was row 2's
  Category cell, voiced only as "In list, 4 items". It then went to Row 1,
  and later stepped from Item, row 2 straight to Amount. Walking backwards
  from below the grid, the cell was read in place.
- **Compose's order** at that scroll position was header "Row" → "Category,
  row 2" → "Row 1" → … → "Item, row 2" → "Amount, row 2".
- **Why.** The grid sits at the window's foot, and row 2's cell boxes reach
  15 px into the window (`boundsInWindow` 2109–2124). The Category cell's
  labelled node is the inner `core.Select`, inset by the cell's padding and
  wholly below the window. Its `boundsInWindow` is `Rect.Zero`, which
  Compose's geometric sort puts first in its traversal group. Its
  accessibility bounds are the 48dp touch target, which starts 14 px above
  its box and still reaches the window, so TalkBack counts it as visible.
- The "only Food" pattern was likely where each walk began scrolling, not
  the value. Row 4 is never at the edge when TalkBack enters the list.
- **The fix**, written into the item: the picker takes the cell's box. The
  cell's padding, including any `CellStyle` padding, resolved, moves onto the
  Select, which stretches. Compose's `GrMobSelect` centres its text
  vertically (`Alignment.CenterStart`). It was not built this round, because
  it changes the picker's tap area on three hosts and needs a look on each.
- **Restored afterwards:** probe files gone, MainActivity reverted, TalkBack
  off, Google TTS enabled, `hidden_api_policy` deleted, the FIFO's `sleep`
  killed and the keyboard gone from `dumpsys input`. The app was rebuilt and
  reinstalled from HEAD. The emulator's install now carries a fresh tutorial
  AAR.

## Next

Closed: N-114. Declined: None. Raised: N-179. Deferred: None. Promoted:
None. Moved: N-179 → Validate. Updated: N-153. Full list:
`ai_docs/todo/next-list.md`.
