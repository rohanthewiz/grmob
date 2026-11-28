# N-154: a floored Row child draws from its slot, not centred on it

Session: `7c297d07-4233-448c-bceb-b8bcc87941ee`

One next-list item, N-154, raised by N-130's session. It is the same Compose
coercion N-130 fixed for `pinMainAxis`, here in `rowChildWidth`'s min-content
floor.

## 1. The defect

- `rowChildWidth` (android/…/runtime/Renderer.kt) floors an unweighted Row
  child at its min-content width (CSS's `min-width: auto`). Where the floor
  binds, the child is measured wider than its offer.
- It reported `maxOf(placeable.width, constraints.minWidth)`, unclamped. The
  aim was to tell the Row the child's real width, so the Row would overflow.
- That report never reached the Row. Compose coerces a node's reported size
  into the constraints it was measured with (`Placeable.width`) and offsets
  the content by half the surplus (`apparentToRealOffset`). The result was
  that a floored child was drawn centred on its slot, with half its overflow
  over the sibling before it.

## 2. The fix

- `val reported = placeable.width.coerceIn(constraints.minWidth,
  constraints.maxWidth)`. The draw already used `placeRelative(0, 0)`, so that
  one line was the whole code change. The content is the measured width,
  unclipped, starting at the slot's leading edge. It overflows toward the
  end: right in LTR, left from the slot's right edge under RTL.
- The Row's arithmetic is unchanged, since Compose clamped the report anyway.
  The sibling after a floored child still follows the slot, not the real
  width. N-130 recorded the same remainder for `pinMainAxis`.
- Renderer.kt: the "# Reporting" section is rewritten with 8.2's numbers
  (unclamped: drawn −83…134 on the slot, over "Advance"; clamped: 0…217,
  past the Row's end). The "What it does" table and an inline comment were
  also updated.
- `docs/platforms/native.md`: the floor paragraphs no longer say the floor
  reports unclamped and is centred. They note that 1.1 no longer binds and
  point to N-155.

## 3. Seen on the emulator (GrMob_Foldable, API 36)

- **How:** the AVD's `adb emu fold` sets device state CLOSED, but the
  display stays 1768×2208 (it has no separate cover display). So the width
  was narrowed with `adb shell wm size`, then put back with
  `wm size reset`. Arabic used
  `cmd locale set-app-locales com.grmob.app --locales ar`, cleared afterwards
  with `--locales '""'`.
- **Where it binds:** not at 1768px, and not at 411dp (1080px), where
  Repair's slot (~220px) still fits "Repair" alone and the label just wraps
  at its spaces. It does bind at 360dp (945px).
- **8.2 before:** "Repair (set B = A)" has a min-content of ~217px in a
  ~51px slot.
  - LTR: drawn from x≈643, over "Advance both counters", which ends at 705.
  - Arabic: drawn at 86…302, mirrored, under the Advance button.
- **8.2 after:**
  - LTR: starts at its slot, x≈727, and runs right.
  - Arabic: runs left from x≈218.
  - No overlap in either direction.
- **Lesson 1.1's premise was stale.** Its stats row has had
  `FlexWrap(true)` since `1f37d2f` (2026-09-18), three days after the floor
  was added (`954021f`). It renders as a FlowRow, so a stat wraps to a new
  line long before its floor is reached. That would need a card under
  ~55dp. Stat bounds were identical before and after, in LTR and Arabic.
- Screenshots were left in the session scratchpad (`before-`/`after-` ×
  `8.2`/`1.1` × `ltr`/`ar`). They are not kept in the repo.

## 4. What the fix uncovered: N-155

- After the fix, the overflowing Repair button is cut at the demo panel's
  border on Android, in both directions. The panel is a Column with
  `BorderRadius(12)`.
- `GrMobStyle.kt`'s box modifier clips to the shape whenever there is a
  corner radius. It clips a square box only for `Overflow("hidden")`.
- CSS's `border-radius` clips nothing on its own. `htmlout/export.go` writes
  `overflow` only when it is declared (or for `MaxLines`), so a browser
  draws the button past the border.
- Before the fix, the centred button barely reached the edge, which hid
  this.
- Raised as N-155 rather than fixed here. The implicit clip is probably what
  keeps images and fills inside a rounded Card's corners on Android, so
  which target moves is a decision for the user. iOS not checked.

## 5. Guard

- `TestComposeFloorsARowChildAtItsMinContentWidth`
  (`mobile/verify/row_hug_test.go`) is flipped, the same way N-130 flipped
  `TestTheComposePinMeasuresUnboundedAndDrawsFromItsSlot`:
  - it requires the `coerceIn` report and
    `layout(reported, placeable.height) { placeable.placeRelative(0, 0) }`;
  - it refuses `maxOf(placeable.width, constraints.minWidth)` by name.
- Its doc comment now lists three parts (floor every child, report the
  slot, draw from the start).
- **Break-tested:** with the old line restored, the test failed twice (once
  for the missing clamp, once for the refused spelling). It passes with the
  fix.
- `go vet ./mobile/verify/` is clean. `go test` passes for
  `./mobile/verify/`, `./internal/pinfixture/` and `./wasm/verify/`.
  `compileDebugKotlin` is clean.

## 6. Housekeeping

- The list's **Next ID** read N-154 even though N-154 existed, because
  N-130's session had not bumped it. It now reads N-156.
- No other session was working in grmob (ListAgents), and the tree was
  clean at the start.

## Next

Closed: N-154. Declined: None. Raised: N-155. Deferred: None.
Promoted: None. Moved: None. Updated: None.
Full list: `ai_docs/todo/next-list.md`.
