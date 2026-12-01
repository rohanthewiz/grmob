# N-099: core.Inert's keyboard gate on iOS

Session: `647fdea0-e6ba-48d5-a905-674b492109a8`
**Date:** 2026-12-01 13:14 · **Branch:** master (73d0ab0 → one commit with this doc)

## Ask

Work N-099: "SwiftUI does not read `Inert`." Compose reads Inert's keyboard
half (2026-0919-1254 §5). On iOS a hardware keyboard could still Tab into a
Drawer's shut panel. The item was only the focus gate: N-001 declines
composing the shut panel differently. The user then ran `/sw`.

## 1. What a keyboard reaches on iPadOS (the probe)

Before touching the runtime, a throwaway xcodegen app (a SwiftUI host and a
UI-testing target, `CODE_SIGNING_ALLOWED NO`) put UIKit text fields and
SwiftUI Buttons above, inside and below a "region". XCUITest's `typeKey`
pressed Tab and Shift-Tab on the iPad Pro 11-inch (M5) simulator, iOS 26.5.
A readout recorded every `editingDidBegin`/`editingDidEnd` and
`@FocusState` change. Full Keyboard Access was off, as it is by default.

| What the region carried | Tab / Shift-Tab reached a field inside | a tap took it |
| --- | --- | --- |
| nothing | yes | yes |
| `.accessibilityHidden(true)` | yes | yes |
| `canBecomeFocused` refused | yes, in a later trial (Shift-Tab) | yes |
| `.focusable(false)` on the container | yes, later in the walk | — |
| `canBecomeFocused` and `canBecomeFirstResponder` refused | **never** | **no** |

Other findings:

- A plain SwiftUI Button was never a Tab stop. A Button with
  `.focusable(true)` was, so `.focusable(true)` is not a neutral "on" state.
- `.focusable(true)` on the container took Tab away from the field above
  it, and no field got the responder again.
- `canBecomeFocused` alone leaked. The first Tab skipped the region, but a
  later Shift-Tab landed in it. UIKit has a text-field traversal outside the
  focus system, and that traversal asks only for the responder.

So without Full Keyboard Access, the iOS gap was the text controls, and
AccessibilityHidden does not close it. A shut Drawer whose Body held a
field gave that field to Tab. An open Drawer gave Tab every field of the
screen behind it.

## 2. What landed

- **`ios/GrMob/Runtime/GrMobInert.swift`** (new):
  - The `\.grMobInert` environment value.
  - `GrMobInertScope`, a ViewModifier that sets the value one way at an
    Inert node with `transformEnvironment`.
  - `GrMobGatedTextField` (UITextField) and `GrMobGatedTextView`
    (UITextView). While `inert`, each refuses `canBecomeFocused` and
    `canBecomeFirstResponder`.
  - Turning inert resigns the responder one runloop turn later, via
    `grMobResignWhenInert`. The flag is set inside SwiftUI's update, and
    resigning dispatches `core.OnBlur` to Go.
  - The file's doc carries the probe's table, and says why the gate is not a
    SwiftUI modifier and what is not gated.
- **`RenderNode`** applies `GrMobInertScope` to every node, with no
  condition, the same shape as GrMobBringIntoView, GrMobEscapeClaim and
  GrMobSwipe. comps.Drawer flips Inert on both layers at every open and
  close, and a branch would re-identify both (N-106's lesson on Compose).
- **`GrMobStyle.inert`** is parsed from `Inert`.
- **The four controls** set `inert` from the environment in `updateUIView`,
  before the focus command:
  - the line field (now a `GrMobGatedTextField`);
  - `GrMobTextAreaView` (now a subclass of `GrMobGatedTextView`);
  - the code editor's `GrMobUnwrappedTextView`, the same;
  - the rich-text document (a `GrMobGatedTextView`).
- **`GrMobGatedTextView` declares no initialiser.** GrMobUnwrappedTextView is
  built with `init(usingTextLayoutManager:)`, a convenience initialiser,
  which a subclass keeps only while it inherits every designated one.
- **Docs:**
  - `core.Style.Inert`, `core.Inert` and both paragraphs in
    `comps/drawer.go` now describe the iOS gate.
  - The stale "neither native reads Inert" beside the Drawer's scrim now
    reads "Inert's pointer half". It is the pointer half that makes the
    open-only scrim load-bearing.
  - `docs/api` regenerated.

Why not a SwiftUI modifier on the Inert node:

- `.focusable(false)` leaked.
- `.focusable(true)` is not neutral, so flipping it needs an `if`, and the
  branch re-identifies the subtree.
- `.disabled` dims controls, greys a field, and makes VoiceOver say
  "dimmed".

An environment value keeps the same view type whatever its value.

## 3. Seen in the real runtime

A scratch package, `examples/zzinertprobe`, bound with
`ios/build.sh ./examples/zzinertprobe`, held fields A, then X1 and X2 in a
`core.Column(core.Inert(...))`, then C. Buttons toggled Inert and called
`core.Focus` on X1, and a caption logged OnFocus/OnBlur. A temporary
`ZZInertProbeUITests` drove it on the iPad simulator:

- **Inert on:**
  - A tap on X1 did nothing.
  - Tab from A went to C. Later trials and Shift-Tab from C logged no X
    field.
  - Typed keys reached no X field.
  - `core.Focus(x1Ref)` was refused.
- **Inert off:**
  - A tap on X1 focused it, and typing landed (`X1=K`).
  - `core.Focus(x1Ref)` focused it, after several flips, so identity held.
- **X1 focused, then Inert on:** the log shows `-X1`, and a typed `w` did
  not reach it. Tapping a SwiftUI Button never blurred a field elsewhere in
  the run, so the blur is the gate's resign.

The scratch package and test were deleted, the project was regenerated, and
the framework was rebuilt from `./examples/tutorial`.

## 4. Verification

- `ios/verify/run.sh`: all OK, including the view layer's type-check, the
  whole-module optimisation (Release) build, and the app layer against the
  iOS SDK.
- `go test ./core/ ./comps/ ./internal/apidoc/...`: ok.
- UI tests on the iPhone 17 Pro simulator, run as a regression check on
  every typed path: `TutorialDevicePassUITests`,
  `TutorialNativeFloorsUITests` and `TutorialRoundFourUITests`. 38 tests, 0
  failures, 1 skipped (already skipped before this change).

## 5. Not covered

- **SwiftUI's own controls** (Button, Toggle, Slider, the select Menu) are
  not gated. Without Full Keyboard Access, Tab never reaches them.
- **Full Keyboard Access is unverified.** With FKA on through
  `simctl spawn … defaults write com.apple.Accessibility FullKeyboardAccessEnabled`,
  Tab moved no text field and `@FocusState` reported no Button, so the
  probe could not see where focus went. FKA works from the accessibility
  tree, so AccessibilityHidden (which Drawer sets beside Inert) is expected
  to keep the controls out. This is now a line in N-004, which already
  waits on a real iPad keyboard.

## Pitfalls

- **The simulator's Tab walk drifts.** After a few presses focus parks on
  nothing, and later presses move nothing, differently on each run. Short
  trials are steady enough to judge: tap a field, press one key, read the
  log. Even then a press is sometimes lost, so a negative ("never reached")
  needs a positive control: the same press reaching the field with the gate
  off.
- **The first hardware key after launch is lost**, as
  TutorialKeyShortcutsUITests records. Prime with an unused chord.
- **AccessibilityHidden hides a subtree from XCUITest queries too.** The
  Drawer lesson's layers cannot be queried, so the real-runtime check used a
  scratch app with Inert alone and readouts outside the inert column.
- **`xcodebuild test` boots the destination simulator and shuts it down
  afterwards.** `simctl spawn` against it then fails with "device is not
  booted". Boot it first, and shut it down after.
- **`gomobile bind` needs the app package inside the module**, hence the
  temporary `examples/zzinertprobe`. It was never staged.
- **The FKA preference was removed afterwards** (`defaults delete`) and the
  iPad was shut down. The iPhone 17 Pro stays booted, as found.

## Files

- `ios/GrMob/Runtime/GrMobInert.swift` (new)
- `ios/GrMob/Runtime/Renderer.swift`, `GrMobStyle.swift`,
  `GrMobTextInput.swift`, `GrMobRichText.swift`, `GrMobCodeEditor.swift`
- `core/style.go`, `core/style_props.go`, `comps/drawer.go`
- `docs/api/core-style.md`, `docs/api/core-style-props.md`,
  `docs/api/comps-structure.md`
- `ai_docs/todo/next-list.md`

## Next

Closed: N-099. Declined: None. Raised: None. Deferred: None. Promoted: None.
Moved: None. Updated: N-004. Full list: `ai_docs/todo/next-list.md`.
