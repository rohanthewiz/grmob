# N-047: Compose BOM to the 1.10 line, the secure-field wrapper gone

Session: `e0bfb0c9-c676-419a-b3a5-8c69b582badc`

One next-list item, N-047. It said the secure-field wrapper in
`Renderer.kt` could go once the Compose BOM reached foundation 1.10, and
listed four Compose defects to re-check at that point. Earlier sessions
called the BOM bump "not planned", so the item was contingent. This session
measured what the bump would cost, the user chose to do it, and the item
closed. Commit `8911921`.

## 1. Probing the precondition

The bump was tried first in a throwaway git worktree under the scratchpad,
leaving the shared tree alone.

- **BOMs.** Google's maven metadata lists BOMs up to `2026.11.01`.
  - `2025.12.00`/`.01` resolve foundation and ui to 1.10.0 and material3
    to 1.4.0.
  - `2026.11.01` resolves to 1.13.0 and material3 1.5.0.
- **compileSdk.**
  - `2025.12.01` fails `checkDebugAarMetadata` on compileSdk 34. Every
    Compose 1.10 artifact and material3 1.4.0 declare minCompileSdk 35.
  - `2026.11.01` needs **37.1**, plus core 1.19 and navigationevent 1.1.
    This machine has platforms only up to 36.1, so 1.10 is the highest line
    within reach.
- **Compile.** With `2025.12.01` and compileSdk 35, `compileDebugKotlin`
  passed with no source change.
- **Breakage.** Only `TestTheComposeCensusClaimsAreWhatTheSourceSays`
  failed, on five quoted lines of foundation-layout's
  `RowColumnMeasurePolicy.kt` and `Size.kt`.
  - 1.10 rewrote them as formatting only: `coerceAtLeast` became
    `fastCoerceAtLeast`, and ktfmt moved some line breaks.
  - The arithmetic, as read in the 1.10.0 sources jar, is unchanged.
- **The wrapper's premise held.** In foundation 1.10.0's
  `BasicSecureTextField.kt`, `DisableCutCopy` is only a
  `CompositionLocalProvider` for the toolbar. The cut/copy
  `onPreviewKeyEvent` sits on `secureTextFieldModifier`. 1.7.6 hung that
  filter on a `Box` of its own.

The user picked "bump to 1.10 and do N-047" from three options. The others
were a bump only, or leaving the item contingent with the findings noted.

## 2. N-047's four checks, read in 1.10.0's source

The checks used ui-android and foundation sources jars for 1.7.6 and 1.10.0,
fetched from Google's maven into the scratchpad. All four defects are still
there, so every workaround stays. Each comment now names both versions.

| Check | 1.10.0 | Workaround kept |
|---|---|---|
| read-only field reported editable | the delegate still sets `info.isEditable = unmergedConfig.contains(IsEditable)`, and `TextFieldDecoratorModifier` still writes `isEditable = editable` | `GrMobCodeEditor.kt`'s `clearAndSetSemantics` |
| focus cleared when the focused node leaves | `FocusInvalidationManager.invalidateOwnerFocusState` → `clearOwnerFocus()` → `View.clearFocus()` (1.7.6 went through `onClearFocusForOwner`) | `MainActivity.restoreFocusForNavigation` |
| merged label split into a fake child | `SemanticsNode.emitFakeNodes` and the `contentDescription` rule are identical apart from formatting | `LocalGrMobNamedControl` |
| stated `collectionItemInfo` overwritten under `selectableGroup` | `setCollectionItemInfo` is unchanged, and it is identical in 1.7.6, so N-077's "Compose 1.10" named the wrong version | radiogroup writes no `selectableGroup` |

Other comments that name a version were re-read the same way:

- **GrMobFocusAnnouncer.** `sendSemanticsPropertyChangeEvents` still returns
  on a node with no previous copy (`?: return@forEachKey`). The maps still
  come from `getAllUncoveredSemanticsNodes…`, and `performActionHelper`
  still needs the node in `currentSemanticsNodes`. The gap stands.
- **Placeable.** `coerceIn` plus a half-surplus `apparentToRealOffset`, the
  same in both.
- **WindowRecomposer / SelectableGroup.** The motion scale is still
  installed, and SelectableGroup's only consumer is still `CollectionInfo`.
- **material3 1.4.0's `MaterialTheme`.**
  - `LocalRippleTheme` is gone.
  - It now provides `_localMotionScheme`, at the ambient value.
  - `GrMobSurface.kt`'s table was updated, and `ShellMaterialTheme` needed
    no change.
- **FlowRow.**
  - 1.7.6 had no alignment slot, and 1.10.0 has `itemVerticalAlignment`.
  - A child's own align still wins (`FlowLayout.kt`:
    `rowColumnParentData?.crossAxisAlignment ?: crossAxisAlignment`).
  - So the per-child form stays, and the comment says why.

## 3. The change

- **`android/app/build.gradle`**
  - `composeBomCoord` is now `2025.12.01`, with a comment saying why it is
    not the newest.
  - `compileSdk = 35`. targetSdk stays 34 on purpose: 35 would opt the app
    into enforced edge-to-edge, which is N-141's work.
  - lifecycle-process 2.6.2 → 2.9.4 and window 1.4.0 → 1.5.0. Both are
    declared at the versions the BOM already lifted them to, so resolution
    is unchanged.
  - The media3 and printVerifyClasspath comments were updated.
- **`Renderer.kt`.** The `BoxWithConstraints(extra,
  propagateMinConstraints = true)` and its `fillMaxWidth` are gone.
  `BasicSecureTextField(modifier = modifier)` now matches the plain branch.
- **`.github/workflows/ci.yml`.** It installs `platforms;android-35`.
  Nothing else pins the SDK: `grmob doctor` only checks that `platforms/`
  exists.
- **Census.**
  - `composelayout_test.go` follows 1.10's spelling:
    - `fastCoerceAtLeast`, and one `min(arrangementSpacingInt, …)` string
      in place of two.
    - The zero-weight window went from 1900 to 2000. The last claim ends
      at 1929, and the loop at 2040.
    - `Size.kt` is anchored on `targetConstraints.let { targetConstraints
      ->`, which is unique, with window 1850 (the report ends at 1770).
    - The byte counts in the comments were redone: 91 in, 39 refused,
      129 slack.
  - `pinfixture.go`'s quote block and two lines of `native.md` were
    updated to match.
- **Comments elsewhere.** `MainActivity.kt`, `GrMobCodeEditor.kt`,
  `GrMobFocusAnnouncer.kt`, `GrMobStyle.kt` and `GrMobSurface.kt` now name
  both versions, as in §2.

## 4. Verification

- **Tests.**
  - `go test ./mobile/... ./internal/... ./android/... ./cmd/...
    ./wasm/verify/` is green. The census tests ran against the
    foundation-layout 1.10.0 sources jar (receipt
    `bom=…2025.12.01`) and did not skip.
  - `android/verify`: `sources.sh` OK and `run.sh` (JUnit) OK.
  - `lint.sh`: 0 errors, but 61 warnings against 25 before. The 36 new ones
    are Compose's bundled `ModifierParameter`, `ModifierFactoryExtension
    Function` and `ModifierNodeInspectableProperties` checks, and one
    `GradleDependency` warning went away. Lint skipped offline until an
    online `assembleDebug` had cached lifecycle 2.9.4's jars.
- **The A/B rig.** Both APKs share one tutorial AAR (`android/build.sh
  ./examples/tutorial`).
  - "Before" is HEAD, built in a scratch worktree; "after" is the working
    tree.
  - The debug APK grew from 38 MB to 57 MB.
- **Screens.** The emulator was GrMob_Foldable, opened, 1768×2208.
  - Every lesson (87) was cold-deep-linked and screenshotted at the top
    and after two 1320px drags, on each build: 261 frames each. ImageMagick
    did the diffing at a 3% fuzz, with the status bar cropped off.
  - First frames: 84 of 87 identical. The other 3 are live content: 4.19's
    clock, 3.1's counter and 4.34's typing dots.
  - Scrolled frames: 101 differed raw, because the same `input swipe`
    flings further on 1.10 (737px further on 4.13). `align.py` lines each
    pair up by the best shift of its per-row mean profile, then diffs the
    overlap. After that, 93 are identical.
  - Of the rest, 3.1, 4.19 and 8.4 are live content, and 4.9 is
    sub-pixel antialiasing on the event dots.
  - 6.8's slider: material3 1.4 puts the thumb on its tick, where 1.3.1
    drew it about 6px short. Same value (16 pt), same tick positions.
  - 4.27's first frame is pixel-identical, so the unwrapped password field
    fills its slot as the wrapped one did.
- **Heard.** TalkBack Tab walks ran over 4.18, 4.27, 4.13, 4.15, 4.9, 4.16,
  5.9 and 1.1 on both builds. Apart from a one-Tab phase shift (whether the
  first Tab after launch is silent), they speak the same words.
  - 4.18: Copy → "Open navigation" → ‹ Prev → Next ›.
  - 4.15: "1 of 5, Button" … "5 of 5, Button".
  - 4.9: "Not selected, Monday, March 2, 2026, Button".
  - 5.9: "Selected, blue, Radio button, 1 of 8, In list, 8 items", then
    "orange … 2 of 8".
  - Tab worked after every cold deep link.
  - 4.27's field reads "password, Edit box, Password". One after-build run
    added "See more features", which two reruns did not repeat, so it was a
    TalkBack tip.
- **Read-only code.** uiautomator on 4.13 shows the read-only snippet as
  `ScrollView`/`HorizontalScrollView` on both builds. The only `EditText` is
  the editable "Try me" buffer.
- **Found.** 4.16's RadioGroup is never a Tab stop under TalkBack, on
  either build. Raised as N-156.

## Pitfalls

- **logcat tag filter.** `adb logcat -s talkback:*`, and `talkback` or
  `talkback:V`, matched nothing on this emulator, although the lines carry
  that tag. Filtering by level (`*:E`, where TalkBack logs its utterances)
  works. The first walk came back silent for this reason, not because of
  the app.
- **`adb shell` in a loop.** Inside `while read …; done < file`, `adb shell`
  reads stdin and eats the rest of the list, so the first pass shot one
  lesson. Read the list on another fd (`read -u 3 … done 3< file`).
- **Scroll distance.** A screenshot diff of scrolled pages across Compose
  versions measures fling distance, not rendering. Line the frames up
  first, or scroll with an UP that comes after a pause.
- **uiautomator.** It turns TalkBack off and on (as the memory note says),
  so dumps came after the walks.
- **Sources jars.** The Gradle cache held only 1.10.0 jars after the probe.
  1.7.6 sources (foundation-layout, ui, foundation, material3 1.3.1) were
  fetched straight from `dl.google.com/android/maven2/…-sources.jar`.

## Housekeeping

- No other grmob session was running (ListAgents showed only other
  projects), and the tree was clean at the start.
- **Emulator state at the end:**
  - The after APK is installed, TalkBack is off and Google TTS is enabled.
  - Window and transition animation scales are back to 1, and
    `stay_on_while_plugged_in` was left at 1.
- The scratch worktrees (`bom-probe`, `before`) were removed and pruned.
- Scratchpad tools, kept for reuse while the scratchpad lasts: `shoot.sh`
  (per-lesson screenshots), `diff.sh`, `align.py` (shift-aligned diff),
  `tb.py` and `walks.sh` (TalkBack walks), and `listlessons/` (prints the
  lesson IDs).

## Next

Closed: N-047. Declined: None. Raised: N-156. Deferred: None.
Promoted: None. Moved: None. Updated: N-141 (the C3 doctor check names
`platforms/android-35`). Full list: `ai_docs/todo/next-list.md`.
