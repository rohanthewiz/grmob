# Next list

The project's open follow-ups, kept in one place. Sessions edit this file in
place (see `/sess-save`) instead of copying a list forward from doc to doc, so
an item that leaves Open or Validate without a line in Closed or Non-goals
shows up as a deletion in git history. Seeded 2026-09-19 by
`/next-list seed` from the `## Next` of `2026-0919-1254-fold6-talkback-hid-harness-focus-after-navigation-inert-named-controls`,
with each item's `raised` traced back through all session docs.

## Conventions

- **IDs** (`N-001`…) are permanent and never reused. The old per-doc numbers
  are kept as `(was #n)` for the seed only.
- **`raised`** is the session-doc stem the item first appeared in, traced past
  any window.
- **Age** is computed (session docs since `raised`), never stored.
- **Value** is the payoff, not the effort:
  - `high`: worked around today, or a second consumer has arrived.
  - `medium`: blocks one named thing, or is a visible defect.
  - `low`: nobody has hit the gap yet, or contingent on something that
    does not exist.
  - A qualifier in parentheses (`API decision`, `user's decision`, `blocked`,
    `delete?`, `non-goal?`) says what the item waits on.
- **Open** is the next build work (code, a defect, a decision). **Validate**
  is the next testing: run, look, hear, measure, or write or repair a test,
  with no product change planned unless the check finds a defect. An Open
  item whose fix has landed but is unseen moves to Validate. An item that
  mixes a fix with a check stays in Open until the fix lands.
- **Nothing leaves Open or Validate** without a line in Closed (done or
  merged) or Non-goals (declined, with the reason). A move between them is
  not a lapse.
- **Open and Validate stay in ID order.** New items are appended to
  whichever fits with **Next ID**, which is then bumped.
- `lapsed@<doc>` marks an item that once fell off a hand-carried list without
  being done; kept as history.
- In the seed, a non-goal's `declined` stem is where the item was first
  raised; the decision itself may have come in a later doc.

**Next ID:** N-196

## Open

- **N-051** · raised `2026-0918-2310-mi-max-3-android-10-force-dark-theme-sweep` · value low
  **Why the decor-view force-dark flag stopped holding after an AndroidView
  attached is undiagnosed.** Moot for this app. (was #68)
- **N-142** · raised `2026-1111-0120-reliability-performance-convenience-plan` · value low (user's decision)
  **Release builds, a web `dist`, dev conveniences and the larger bets (plan
  C6-C10, P4).** Signed AAB and iOS archive, with `targetSdk` raised from 34;
  `grmob web -dist` with hashed, precompressed assets; LAN URL and QR, panic
  overlay, state across a hot swap; concerns and a patch log visible on the
  device. Bets needing a design note first: a `RemoteBridge` for live reload
  on a real device, a hidden-scope signal so tickers in undrawn scopes
  pause, pull-to-refresh, `UsePersisted`, and the `core.Style` size
  experiment (1,024 bytes a node; keep only for a 30% gain). Which of these
  are wanted is the user's call.

- **N-149** · raised `2026-1114-0017-n009-ringing-alarms-alarmkit-full-screen-intent` · value low (user's decision)
  **A snooze pressed on the OS's alarm is invisible to UseAlarms.** Android's
  notification Snooze and AlarmKit's Snooze re-ring the same id by
  themselves. `AlarmRinger.Snoozed()` does not report it, and a relaunch's
  sweep cancels it with the dead process's other notifications, so a snooze
  pending across a relaunch is lost. Options: report snoozes in the sweep's
  reply (`snoozed: [{id, at}]`) and fold them into the hook's snoozes, or
  have the sweep leave snoozed entries alone.
  - Left for a decision (2026-12-02, `/work-next-list`): the two options
    differ in what the app can see. Recommended: the first. It makes
    `Snoozed()` true to what will ring, and a relaunch reschedules the
    snooze as the hook's own. It costs a store mark on Android (the
    Snooze action's re-post marked `snoozed`, with its time) and, on iOS,
    reading AlarmKit's `alarms` for the ones in a countdown. The second is
    smaller (skip snoozed entries in both hosts' sweep) and stops the snooze
    being lost, but the hook still cannot show or cancel it.
- **N-172** · raised `2026-1202-0231-n113-scale-rotatey-backface-gallery-turn` · value low
  **core has no pinch or pan gesture, so `core.Scale` cannot make a
  magnifying zoom.** N-113 added the scale; Gallery's in-place zoom is still
  a taller stage because a fixed magnification of the picture's centre
  would hide its edges with no way to reach them. A pinch (scale and focal
  point) and a pan on one node, mapped on all four targets, is the missing
  half. Nobody has asked for a magnifying zoom.
- **N-175** · raised `2026-1202-1145-n171-ios-accessibility-hidden-outer-false` · value low (user's decision)
  **On iOS 17 AccessibilityHidden still hides nothing.** N-171's fix needs
  iOS 18's `accessibilityHidden(_:isEnabled:)`; iOS 17 has no accessibility
  modifier with a true identity value, so it keeps `accessibilityHidden(hidden)`
  and every shown node's `false` re-exposes hidden subtrees. The choices: a
  branch on iOS 17 only (N-106's rebuild: a Drawer that does not slide, the
  screen behind losing its scroll position and focus on each open), or
  raising the deployment floor to iOS 18. No iOS 17 simulator runtime is
  installed to measure either.
- **N-193** · raised `2026-1223-1520-n170-n184-n192-ios-percentages-phone-browser-camera-late-alarms` · value low
  **On iOS a percentage size in a Row or a Column is drawn less its margin.**
  A Box(Width("50%"), Margin(5)) in a 200 wide Column is 90 wide on the iOS
  26.5 simulator, where Chrome draws 100 with the margin outside it. The
  layout proposes fraction × extent to the child, and grMobBox takes the
  margin out of that. A ZStack's layer and a Scroll's child already get the
  margin added back (`GrMobStackShare.marginWidth`); a Column's
  (`GrMobFlexPercentCross`, and the Height floors) and a Row's
  (`GrMobFlexPercentMain`, `GrMobWrapLayout`) do not. Nothing in comps puts a
  margin on a percentage box.

- **N-195** · raised `2026-1223-1550-n152-n186-n187-n188-n191-what-a-keyboard-and-a-screen-reader-are-told` · value low (API decision)
  **A SwitchRow or a CheckboxRow is two stops that say the same thing on
  TalkBack.** Lesson 4.47: "Do Not Disturb, Starred contacts vibrate, others
  are silent", then "On, Do Not Disturb. Starred contacts vibrate, others are
  silent, Switch". The row is tappable and holds the title and subtitle, and the
  control inside it carries them again as its name and hint (`controlProps`,
  comps/settings_row.go). Both platforms' own settings lists make the row the
  one control. The choices: hide the row's texts from a screen reader and leave
  the control as the stop, or give the row the switch's role and state and hide
  the control. The second needs a checked state on a Box, which core.Style does
  not have.

## Validate

Items whose remaining work is purely testing: run, look, hear, measure, or
write or repair a test. No product change is planned unless a check finds a
defect, which then becomes its own Open item.

- **N-002** · raised `2026-0912-1821-tier-a-comps-landed` · value medium
  **Lessons on hardware, and checks still open.**
  - Done on Compose (2026-0919-1254): radio, StepIndicator and aria-current
    heard; AccessibilityHidden behind a Drawer heard; `core.Focus` on a Button
    and a keyboard reaching a shut panel fixed.
  - Screen readers: combobox active option, "pop-up" triggers, CodeEditor
    toolbar role on Compose, SearchableSelect on the natives.
    Compose done 2026-12-02 (emulator TalkBack, Alt+Right on a virtual HID
    keyboard, a fresh install). What is heard is what core documents for
    Compose, which has no popup property and no combobox or toolbar role:
    - 4.17's triggers: "Sort: Newest, Button", "Actions for Trip ideas,
      Button", with no "pop-up". `core.PopupKind` is deliberately unread
      there (GrMobStyle.kt's grMobRole doc).
    - SearchableSelect with "an" typed: the field is "Edit box, Country,
      Search countries", then "Clear Country, Button", "Country
      suggestions", one stop per option ("Not selected, Canada. North
      America" … "Japan. Asia"), and "5 of 6 matches". There is no active
      option on Compose: the arrows-and-Enter pattern is the web's, and the
      list is reached by swiping (RoleComboBox's doc).
    - 4.13's CodeEditor toolbar: its name, "Editing", as one stop, then
      Indent, Outdent and Toggle comment. `toolbar` adds no role word on
      Compose.
    Still open: the combobox's active option in a browser's screen reader,
    and SearchableSelect under VoiceOver.
  - Fixed but unheard (2026-0919-2146): the Stepper group's and the Drawer
    panel's utterances on Compose. The duplicate is gone from the
    accessibility tree, measured on the emulator; a group node is not
    reachable by Tab and TalkBack's reading-order keys ignore `adb input`, so
    hearing the line needs the Fold6's HID keyboard (Meta+Right).
    Heard 2026-12-02 on the emulator with its own virtual HID keyboard. 4.15's
    Stepper is one stop, "2, Guests", then Decrease and Increase, with no
    separate "2". Opening 4.18's drawer from its ☰ (Alt+Enter) said
    "Notebook" once, then Close Notebook, "Selected, Inbox", Starred,
    Archive, Trash. The drawer's content behind it was skipped. The same
    4.15 walk read the Rating group's line between its stars (N-176).
  - iOS: sheet Dialog and ActionSheet filler, Drawer under Reduce Motion, RTL
    for Drawer and CodeEditor, the sideways editor, 4.6's list; `core.Focus`
    on a Button. Inert is not a check there: SwiftUI does not read it
    (`core.Style.Inert`'s doc), so an iPad keyboard reaching a shut panel is
    a known gap, split out as N-099 (2026-10-10).
  - iOS looks done 2026-10-10 on the 26.5 simulator, with a scratch XCUITest
    in LTR and in forced RTL.
    - The sheet Dialog (6.6) and the ActionSheet (6.7) draw as GrMobModal
      documents: a medium-detent sheet with the card at its top, and the
      filler zero-height.
    - RTL: the Drawer's panel comes from the right, with its title and rows
      mirrored. CodeEditor keeps its code left to right with the gutter on
      the left, and only the toolbar mirrors.
    - The sideways editor pans its long lines under a fixed gutter.
    - 4.6's banded list draws its month band and rows.
    - Drawer under Reduce Motion snaps (a simctl screen recording, one jump).
      But it also snapped without Reduce Motion, on both natives: N-106,
      fixed. It now slides with motion on and still snaps under the setting.
    `core.Focus` on a Button is still open. Tried 2026-10-10: XCUITest
    reports `hasFocus` false for every element on the iPhone simulator,
    before and after 4.18's drawer hands focus to its ✕ and back, so the
    simulator cannot answer it. It needs a real iPad keyboard (N-004's
    route).
  - Pinning: `Screen.Footer`, 100% layers in a pinned ZStack.
  - Android: predictive back, MaxWidth where it binds on a tablet, RTL capped
    child. All three done 2026-10-10 on the API 36 emulator.
    - Predictive back: a slow edge swipe from Contents shrinks the window to
      preview what is behind it. From a lesson, and with 4.18's drawer open,
      it shows only the back arrow and goes back inside the app.
    - MaxWidth where it binds, in landscape (914dp) rather than on a tablet:
      the 520px cap on 6.7's ActionSheet and 4.17's Menu held, but the panels
      sat at the window's start. That is N-107, now fixed: both are centred.
      4.9's DatePicker card (360) is centred and scrolls.
    - RTL capped child: 5.7's PIN row (320px cap) sits at the start of its
      line, left in LTR and right in Arabic.
  - Devices: the Mi Max 3 (Android 10, input locked without a SIM). (was #1;
    lapsed@0917-1659)
- **N-004** · raised `2026-0913-2250-next-list-hook-blame-cell-elements-f-keys-and-a-row-that-fills` · value low
  **F-keys through GameController have never reached the app from XCUITest.**
  Needs a real iPad keyboard. (was #3)
  - 2026-09-29: bare Escape joins it (N-057): XCUITest's Escape reaches no
    SwiftUI keyboardShortcut on the simulator, so core.OnEscape on iOS, and
    whether a Modal closes on it there, wait on the same keyboard.
  - 2026-10-10: `testEscapeClosesTheDrawerAndTheDialog` checks the drawer
    only and never opens 6.6's dialog, despite its name. An iOS Modal still
    has no Escape claim of its own (`core.OnEscape`'s doc), so for a Modal
    the check is whether SwiftUI's own dismissal answers a real Escape.
  - Renamed 2026-10-10 to `testEscapeClosesTheDrawer`, with a doc that says
    why the Dialog is this item's check and not the test's (`421ff1b`). It
    still passes with its expected failure.
  - 2026-12-01: core.Inert under Full Keyboard Access joins it (N-099).
    SwiftUI's own controls (Button, Toggle, Slider, the select Menu) are not
    gated by Inert on iOS. Without Full Keyboard Access, Tab never reaches
    them. With it on through simctl's preference, the probe could not see
    where focus went. The check: on a real iPad with Full Keyboard Access
    on, a shut Drawer's ✕ and rows, and the screen behind an open one, are
    not reached. AccessibilityHidden is expected to keep them out.
  - 2026-12-02: it could not have before N-171: AccessibilityHidden hid
    nothing on iOS from N-106 until then. It does now on iOS 18 and later.
- **N-005** · raised `2026-0914-2319-next-list-row-hug-box-chords-and-a-strip-that-divides` · value low
  **iOS chords.** Page-global chords were verified once, and the chord gate
  (behind a modal, inside a shut Drawer panel) is unheard. (was #6;
  lapsed@0917-1659)
- **N-006** · raised `2026-0916-1032-clocks-canvas-alarm` · value low
  **Alarm sound and haptics are unheard,** and so is the Notify banner's
  default sound. Needs a person holding a phone. (was #9; lapsed@0917-1659)
- **N-028** · raised `2026-0917-0227-foldables-window-record-and-two-pane` · value low
  **iOS `AppWindowReader` is unrun in Split View or Stage Manager.** (was
  #37; lapsed@0917-1659)
  - Corrected 2026-10-10: it was "type-checked only", which is stale. It is
    mounted on every launch (`GrMobApp.swift`'s `.background`), the
    tutorial's theme reads its scheme, and that report was seen live on the
    26.5 simulator (N-050, N-085). Still unseen: the size and insets it
    reports changing under Split View, Stage Manager or rotation. No UI test
    asserts on them.
  - Rotation done 2026-10-10. Lesson 4.21 now prints the insets beside the
    size, and `TutorialWindowUITests.testTheWindowRecordFollowsARotation`
    rotates the iOS 26.5 simulator. The size follows (402 × 874 to 874 ×
    402 and back). The insets did not: every iOS report was zero, which is
    N-103, now fixed. They now read top 62, bottom 34 in portrait, and top 0,
    bottom 20, left 62, right 62 in landscape. On the API 36 emulator the
    same readouts go 411 × 914 to 914 × 411, with top 24 and bottom 24 both
    ways (no cutout). Still unseen: Split View and Stage Manager, which need
    an iPad window a script cannot resize.
- **N-030** · raised `2026-0917-0227-foldables-window-record-and-two-pane` · value low
  **Folding shut onto the outer display** needs Samsung's "Continue apps on
  cover screen". Unseen. (was #39; lapsed@0917-1659)
- **N-040** · raised `2026-0918-0910-next-list-copy-strip-edit-epochs-accent-and-the-lost-first-key` · value medium
  **The first hardware key after launch is lost on the iOS 26.5 simulator.**
  Worked around by `primeKeyboard`. Unchecked on a real iPad. (was #50)
- **N-043** · raised `2026-0918-1310-next-list-paragraph-corners-scroll-to-one-field-pin` · value low
  **iOS UIKit field: a queued key during the caret correction.** Not observed.
  Candidate fix: drain through `input.inputDelegate` before `replace`. (was
  #53)
  - Re-checked 2026-10-10: `write()` in GrMobTextInput.swift still calls
    `input.replace(range, withText:)` and then `setCaret`, and nothing under
    ios/ uses `inputDelegate`. Since `carryPlan` (N-065) the common case
    (caret at or after the change) needs no correction, so the window is
    narrower than when this was raised.
  - Stress-tested 2026-10-10 on the iOS 26.5 simulator, and moved to
    Validate: nothing to fix there. 2.3's capitalize-words field reaches both
    correction arms (the span holding the caret, and the span after it). The
    first key typed is the one Go rewrites around, and every key after it
    waits in the keyboard's queue during the write and the correction. Six
    launches, three per seed, typed a 12-key burst ("xyzabcdefghi"), leaving
    11 keys queued behind the rewrite. All six read "Helloxyzabcdefghi World",
    so no key was lost. `testCapitalizedWordsKeepTheCaretWithTheTyping` now
    types that burst instead of three keys (`e23a8b1`). The `inputDelegate`
    candidate fix was not applied. What remains is a real device: a hardware
    keyboard typed fast, and an IME that composes.
- **N-044** · raised `2026-0918-2002-next-list-thread-widget-caret-fixes-boot-frame-proof` · value low
  **iOS Paragraph link colours on the iOS 17 floor.** No iOS 17 runtime is
  installed. (was #55)
- **N-049** · raised `2026-0918-2310-mi-max-3-android-10-force-dark-theme-sweep` · value low
  **A below-the-fold sweep on Android 10.** Needs the Mi Max 3 unlocked, or a
  person scrolling (or an API 29 emulator image). The HID keyboard
  (2026-0919-1254 §1) may drive it. (was #65)
- **N-062** · raised `2026-0921-0912-comps-round-four-phase-1-chat-family` · value medium
  **Phase 1's chat widgets, unrun on a device.** Lesson 4.34 and
  `examples/chat` were looked at in headless Chrome only.
  - `TypingIndicator` under Reduce Motion: the hosts drop the `Transition`
    and Go still steps the phase. Seen on Compose (2026-09-23, the emulator
    with all three animation scales at 0): 30 raw screencaps of the three
    dots' centres read exactly two values, one dark dot at a time, so the
    quiet blink the doc claims is what draws. The web, seen 2026-09-28 in
    headless Chrome on 4.34 (a scratch CDP probe, per-frame computed opacity
    for 3s): each dot passed through about 20 values with a 0.3s transition,
    and exactly two, 0.4 and 1.0, with the transition at 0s under an emulated
    `prefers-reduced-motion: reduce`. SwiftUI, seen 2026-09-28 on the iPhone
    17 Pro simulator (a scratch XCUITest taking about 75 screenshots in 6s,
    the dots' centre pixels read offline): 17–18 luminance values between
    rest (145) and full (0) normally, and exactly two, 145 and 0, with
    `com.apple.Accessibility ReduceMotionEnabled` set in the simulator
    (turned back off after). All three hosts now draw the quiet blink.
  - That a `core.Opacity` `Transition` on a 6pt `Box` eases: seen on
    Compose (2026-09-23): at normal scale the dots' centre pixels passed
    through 34, 47, 59, 73, 87, 111… between rest (145) and full (4–9).
    SwiftUI seen too (2026-09-28): the 17–18 values in the bullet above.
    Lesson 4.34's prose still said the fade was the
    background colour because "core.Style has no opacity"; it now names
    `core.Opacity` and the reduced-motion blink.
  - `TypingIndicator`'s `RoleStatus` appearing from `Display none`: heard on
    TalkBack? VoiceOver is expected to say nothing (the known live-region
    gap, core/role.go).
    Heard on the emulator's TalkBack (2026-10-10). A temporary probe flipped
    4.34's indicator every 4s, then alternated the name (reverted). With the
    harness listening, TalkBack said "Ben is typing" and "Ana is typing" as
    the indicator appeared. It did not repeat a name it had just said: with
    one fixed name it spoke once in a minute of flips. That is TalkBack
    suppressing a repeated announcement, not the node's fault. A version of
    the widget whose region stayed in the tree while hidden gave the same
    pattern, and was dropped.
  - `ReactionBar` chips: emoji glyphs drawn in a `Button` label on both
    natives. The selected state is done: heard on the emulator's TalkBack
    (2026-09-22) as "Selected, thumbs up, 3 reactions, Button" and, after a
    tap, "Selected, party popper, 2 reactions, Button"; on the iOS simulator
    the tapped chip reads "party popper, 2 reactions" and isSelected
    (`TutorialRoundFourUITests.testReactionChipReportsItsSelection`).
  - `Poll` results: one stop per option, with the hidden `ProgressBar` and
    texts not reachable by swipe. Not reached by the emulator's Tab sweep of
    4.34 (N-058's gap), so still unheard.
    With N-058 fixed (2026-10-11), Tab speaks each option once on the
    emulator: "Tabs, Button", "Spaces, Button", "Whatever gofmt says,
    Button". Whether a swipe skips the hidden ProgressBar and texts is still
    unheard (Tab visits controls only).
    Heard by swipe order (2026-11-14, emulator TalkBack, Alt+Right on a virtual HID keyboard, HEAD build): the open poll is one stop per option
    ("Tabs, Button"…), and the closed poll's results are one stop each
    ("Tabs, 34 percent, 1 vote"), with no ProgressBar or text stops. Poll is
    done on TalkBack. While the typing indicator was on screen, every step
    began with "Ana is typing"; idle for 12s it said nothing. That is N-152.
- **N-064** · raised `2026-0921-0935-core-opacity-and-typing-indicator-fade` · value medium
  **`core.Opacity` is unrun on a device.** It
  compiles on all four targets and its call sites, layer order and sentinel
  are pinned from source, but nobody has seen it fade.
  - Compose: that `Modifier.alpha` outside `Modifier.shadow` keeps the whole
    shadow mid-fade. An alpha below 1 composites the layer offscreen, and an
    offscreen layer may clip what is drawn outside the node's bounds.
  - Compose: `animatedStyle` easing the alpha, and snapping under "Remove
    animations": both seen on the emulator (2026-09-23) through
    TypingIndicator's dots; see N-062. The offscreen-layer shadow question
    above is still open.
  - SwiftUI: the fade under the node's one `.animation` is seen
    (2026-09-28): TypingIndicator's dots pass through 17–18 values on the
    simulator, and snap under Reduce Motion (see N-062). Whether a view at
    exactly 0 still takes taps and VoiceOver focus is still unmeasured (the
    doc says taps stop; that is from SwiftUI's known behaviour).
  - Measured 2026-10-10 with a temporary demo (reverted). An Opacity(0) Box
    with an OnClick was tapped where it sits.
    - The iOS 26.5 simulator: the tap did not reach it (0 taps), as core's
      doc says, and it is still in XCUITest's accessibility tree. Whether
      VoiceOver itself stops there is unheard.
    - The emulator: the same box is in the tree, clickable, and took the tap
      (1 tap), as core documents for Compose.
  - The shadow question above is answered: an alpha below 1 cut the shadow
    off entirely on Compose (a 0.5 Card cast none). Fixed as N-104, and the
    0.5 Card's shadow now darkens the panel by half of what the opaque one's
    does. iOS's 0.5 Card kept its shadow, with an exact interior.
  - Fixed (2026-09-21): Compose's `DisplayHidden` alpha used to sit at the
    foot of `boxModifier`, inside the background and border, so a hidden node
    with a fill still drew the fill. It now shares the Opacity layer
    (`layerAlpha`), as iOS's `.opacity` already did; pinned from source by
    `TestComposeHidesTheWholePaintedBox`. Compiled, not watched.
    Watched 2026-10-10 on the emulator, with a temporary probe (reverted). A
    DisplayHidden Box with a fill, a 3px border and a shadow, between two
    visible ones, drew nothing and kept its space.
  - Seen once on Compose (2026-09-21, the emulator): `NumberPad`'s unpainted
    corner key is `Opacity(0)` and draws nothing, so the sentinel reaches
    `Modifier.alpha` as 0. A static zero only; no fade has been watched.
  - Its first consumer is `TypingIndicator`'s dots (looked at in headless
    Chrome only), so N-062's device checks are this field's too. No lesson
    teaches the prop itself.
- **N-065** · raised `2026-0921-1019-comps-round-four-phase-2-inputs` · value medium
  **The caret carry and the mask, unrun on iOS and on hardware.**
  - Android: `carryCaret` replaced "keep the raw offset" in `GrMobTextField`.
    Run on the emulator only (the mask at 1s and machine speed, backspace,
    mid-text, and lesson 2.3's UPPERCASE mid-text). Not on the Fold6, and not
    with an IME that composes (Gboard's suggestions, Samsung's keyboard):
    `adb shell input text` commits whole keys.
  - Composing IME done on the emulator (2026-10-10). Gboard's on-screen keys
    were tapped by coordinate into 2.3's field with UPPERCASE on, and
    `show_ime_with_hard_keyboard` was restored to 0 after.
    - "hello world" read "HELLO WORLD", with Gboard composing (its strip
      offering "world" and "would").
    - "abc" typed with the caret at the start of "WORLD" read "HELLO
      ABCWORLD", caret after the C.
    - " wor" then a tap on the "world" suggestion committed "WORLD " (with
      Gboard's space), and a following "x" read "X".
    Still not on the Fold6, nor with Samsung's keyboard.
  - iOS: done on the simulator (2026-09-21). `write`'s arithmetic is
    `carryPlan` in GrMobTextEdits.swift, run by `ios/verify` against
    `CarryCases` (the caret, and that the span ends at the caret when the
    caret follows the change; both mutation-tested). It gained Carry's
    surrogate guard. `testMaskedInputFormatsAsItIsTyped` types 5.9's phone
    mask in one burst ("(555) 123-4567"), refuses a letter, backspaces
    through the group break, and types the card mask a key a second. Not on
    a real iPhone.
  - The known limit (a key typed mid-text at the end of a group leaves the
    caret after the reflow) is the same on all three hosts by construction;
    seen on Android only.
- **N-066** · raised `2026-0921-1019-comps-round-four-phase-2-inputs` · value medium
  **Phase 2's inputs, unrun on a device beyond a look.** Lesson 5.9 was
  looked at in headless Chrome and on the Android emulator (pad and
  swatches drawn right; two pad keys tapped).
  - `NumberPad`: the haptic per key felt on a phone; the unpainted corner
    (`Opacity(0)`, `Disabled`, hidden) skipped by VoiceOver. XCUITest's tree on
    the iOS 26.5 simulator (2026-09-29) lists that corner as a disabled
    Button labelled " " despite Go sending `AccessibilityHidden` (and the
    Button's box keeps the flag through `marginAndSizeOnly`); XCUITest's tree
    is not VoiceOver's order (it also lists the lock screen's hidden dots),
    so whether VoiceOver stops there is still Accessibility Inspector's
    question. 2026-12-02: the likely cause was N-171 (every shown node said
    `accessibilityHidden(false)`, which re-exposed every hidden node below
    it on iOS). Looked at since the fix, the same day: a scratch app
    rendering `comps.NumberPad` through a copy of the runtime walked UIKit's
    accessibility containers (what VoiceOver navigates; the proxy N-171
    used). At HEAD the walk reads 1–9, 0 and Delete and no corner; with the
    runtime files from before N-171 it reads `' '` at (16, 314) between 9
    and 0. XCUITest still lists the corner both ways, since the pad is a
    labelled group (`.contain`). So VoiceOver skips the corner on iOS 18+;
    iOS 17 is N-175's. On Compose it
    is not a Tab stop (2026-09-21) and has no node at all in the
    accessibility tree (2026-09-23, uiautomator: the bottom row holds 0 and
    Delete only), so TalkBack cannot land on it.
  - `ColorSwatchPicker`: the ring and check on SwiftUI, seen 2026-09-28 on
    the simulator (the selected blue swatch ringed with a gap and a white
    check, the other seven plain, the custom well and hex field below);
    VoiceOver still unheard. Done (2026-09-22): TalkBack
    says "Selected, blue, Radio button, 1 of 8" and every position right
    since N-077; the hex field's return commits the short form on both
    natives ("#2a7" leaves Value at #2A78D6 while typed and commits #22AA77
    on return: the emulator, and `testSwatchesHexShortFormAndTheRangeThatCannotCross`
    on the simulator).
  - `RangeSlider`: done on both simulators' input paths (2026-09-22): an
    injected drag of Minimum from $20 to past $80 on the emulator left both
    thumbs and readouts at $115; XCUITest's adjust on the simulator left the
    two sliders' values equal. A real finger is untried. Its values are now
    the readouts (N-079, closed). Its group is a container since N-078
    (closed 2026-09-29): "Price" holds Slider "Minimum" $20 and "Maximum"
    $80 on the simulator.
  - The lock-screen dots' `RoleStatus` line: heard on the emulator's TalkBack
    per key (2026-09-22), "Passcode, 1 of 4 entered", then 2 and 3.
    VoiceOver is expected to say nothing (the known live-region gap,
    core/role.go).
  - Heard on the emulator's TalkBack (2026-09-21, Tab sweep): pad keys as
    "2, Button" … "Delete, Button"; swatches as "Not selected, orange, Radio
    button" (the selected one was not reached). Compose's Tab order goes
    9 → 0 → Delete, so the unpainted corner is not a Tab stop. The swatches'
    positions are wrong: see N-077.
- **N-068** · raised `2026-0921-1035-comps-round-four-phase-3-structure` · value medium
  **Phase 3's structure widgets, unrun on a device.** Lesson 4.35 was looked
  at in headless Chrome only (tree alignment, indents, the wizard's footer).
  - `TreeView`: a branch heard as "docs, collapsed, button" and the chosen
    leaf as selected on TalkBack and VoiceOver; that a `listitem` Box holding
    a button and a nested list is walked in order by swipe; that the level,
    inert on both natives by design, does no harm there. On the web, done
    as far as the browser (2026-09-23): headless Chrome's accessibility tree
    on 4.35 gives guide.md and api `listitem` level 2 inside docs' level 1
    (scratch CDP probe, not a browser check). A screen reader's speech is
    unheard.
  - `TreeView` under RTL: seen mirrored in headless Chrome and on the Compose
    emulator (per-app Arabic locale), 2026-09-21, and on the iOS simulator
    (2026-09-22, `testTreeViewUnderArabic`; `-AppleLanguages (ar)` alone did
    not flip the app, the two forced writing-direction defaults did). On all
    three the collapsed chevron "▸" still points right, against the
    reading direction: split out as N-098 (2026-10-10), since the fix is an
    API decision and it is not TreeView's alone.
  - Heard on the emulator's TalkBack: "expanded. docs. Expands or collapses
    the branch, Button", "Selected, guide.md, Button", "collapsed. api. …".
    TalkBack skipped src, assets and README.md on Tab although Compose's own
    focus visits all six rows (N-058's gap).
    With N-058 fixed (2026-10-11): "collapsed. src. …", "collapsed. assets.
    …" and "README.md, Button" are heard too, then "Collapse all" and
    "Reveal core.md".
  - `Wizard`: the `RoleStatus` line heard on a step change on TalkBack (tried
    on the emulator 2026-09-23 and blocked by N-058; the Fold6's HID harness
    is the route) and in a browser's screen reader; and where TalkBack's
    focus lands when Next replaces the body (the keyed body is a
    replacement, and Compose clears View focus when the focused node leaves:
    2026-0919-1254 §2). On the web and iOS focus now goes to the title
    (N-069); Compose cannot move it.
    The TalkBack half was done 2026-10-10 with a temporary probe (reverted)
    advancing 4.35's wizard every 5s under the emulator's harness. At first
    the line was never spoken, which is N-108: a live-region Text's text
    change went unannounced on Compose. Fixed: "Step 3 of 3", "Step 1 of
    3" and "Step 2 of 3, optional" are now heard at each step. Still open:
    a browser's screen reader, and where TalkBack's focus lands after Next
    when a person presses it.
    From the keyboard (2026-10-11, after N-058): with a name typed, Tab spoke
    "Next, Button", and Enter pressed it. TalkBack said "Step 2 of 3,
    optional", then read "Order, Step 2 of 3, optional, Gift note, Note,
    Optional: …" in one utterance, which looks like a group rather than the
    new title. Tab then went "Step 1: Your name, done" → the note field →
    Back → Skip, and Enter on Skip gave "Step 3 of 3".
  - `Wizard.Footer()` in `Screen.Footer` above the keyboard is N-002's
    pinning check with a consumer now; no bundled screen does it yet.
- **N-070** · raised `2026-0921-1057-comps-round-four-phase-4-charts` · value medium
  **Phase 4's charts, unrun on a device.** Lesson 4.36 was looked at in
  headless Chrome only (all four demos; the look found two defects, fixed).
  - Seen on the emulator and the iOS simulator (2026-09-22,
    `testRoundFourChartsDraw`): `Waveform`'s bars are round-capped and even
    on both (the stroke is unscaled under `CanvasStretch`); the doji draws;
    the funnel draws. The half-px silent bar as a dot was not looked for.
    Looked for 2026-10-10, on both natives: a run of ten zero peaks draws as
    a row of dots (four after bucketing) on the emulator and the iOS 26.5
    simulator.
  - `RadarChart` on SwiftUI was drawn 62pt left of centre. Fixed
    (2026-09-23): the iOS ZStack layout reported its largest layer (the
    180pt canvas) and the `.frame(width: 304)` round it placed that at its
    leading edge, 62pt = (304 − 180) / 2 short. `GrMobStackSolver.containerSize`
    now takes `fills:` and reports the offer on an axis the box is sized on
    (a stated Width/Height or a fill), as Compose and CSS size the box
    first; checked by ios/verify's stack section and pinned by
    `TestNativeZStackOverlaysItsChildren`. On the simulator the chart's
    image is centred on the panel (x 82.8 + 236.7/2 = 201) and "Vision"
    reads whole (`testRoundFourChartsDraw`'s shot). All 48 Tutorial UI
    tests pass with it.
  - `AudioPlayer.Waveform` with a real stream: the strip filling as the
    status ticks, and under the finger while scrubbing.
    Done 2026-10-10 on the emulator and the iOS 26.5 simulator, with a
    temporary `Waveform` on 4.30's player (reverted) and the SoundHelix
    stream.
    - The strip's played part tracks playback (the first bars blue at
      0:09–0:13 of 6:13).
    - Mid-drag it follows the thumb: 2:31 on Android (an adb swipe over 5s),
      3:30 on iOS (`press(forDuration:thenDragTo:…thenHoldForDuration:)`,
      captured from outside with `simctl io screenshot`).
    - After release it resumes from the drop: 3:34 and 3:51.
  - Every chart's one spoken sentence on TalkBack and VoiceOver.
    TalkBack done (2026-11-14, emulator TalkBack, Alt+Right on a virtual HID keyboard, HEAD build): "ACME: 10 periods, from open 102 in 1…; 8 up,
    2 down", "Checkout: Visited 1200; Signed up 744, 62% of the step before;
    …; 8% overall", "Player: Ade, Speed 8, Power 6, Stamina 7, Skill 9,
    Vision 5", "Audio waveform, 30 percent played, Image". VoiceOver remains.
  - 2026-10-03: iOS charts now carry an `AXChartDescriptor` (N-010), which
    type-checks and survives the Release build but has not been opened in
    VoiceOver's chart details or played as an Audio Graph.
- **N-072** · raised `2026-0921-1118-comps-round-four-phase-5-editable-grid` · value medium
  **`EditableGrid`, unrun on a device.** Lesson 4.37 was looked at and driven
  in headless Chrome only (the look found two defects, fixed; the keyboard
  round trip was probed: arrows, Enter into a focused field, Space reaching
  the text, return landing on the cell below with the arrows live).
  - Done on the emulator and the simulator (2026-09-22): a tap opens the
    field with the keyboard up, return commits (Undo (1)), and the ✕ throws
    a typed draft away without the blur committing it first (Undo stays
    (1)). After return the keyboard drops on Compose and stays up on iOS.
    `testGridEditRoundTripAndDiscard` holds the simulator half. The 150ms
    grace, seen in headless Chrome with CDP's real mouse events (2026-09-28):
    a 60ms and a 120ms press on the ✕ discard the draft; a 300ms and a 600ms
    press commit it. That is N-084.
  - The horizontal box was a `core.Box(core.Horizontal())`, which neither
    native scrolls (only a browser reads `overflow: auto`): on the simulator
    the lesson page grew to 490pt on a 402pt screen with every paragraph cut
    at both edges, and on the emulator the grid was squeezed with Amount
    clipped. Now a `core.Scroll`, and Compose's strip gives a grower with a
    points MinWidth a definite width (`GrMobGrowStrip`, pinned by
    `TestComposeStripGrowerWithAFloorIsMeasuredAtAWidth`), so the rows keep
    their weights: seen aligned and scrolling sideways on the emulator, the
    simulator and in headless Chrome.
  - The frameless `core.Select` in a cell keeps the row at the other cells'
    height on both natives. The iOS row in EDIT that drew its Category text
    about 3pt left is fixed (2026-09-23): a zero-basis child's base was its
    padding alone (`zeroBasisPadding`), and the editing cell trades 2pt of
    padding a side for its 2pt ring, so it started 4pt short and the weights
    moved the rest of the row. It now reads `contentInsets` (padding plus a
    drawn border, as CSS counts a basis); pinned in
    `TestIOSFlexHonoursAZeroBasis`, and seen aligned on the simulator.
  - The soft keyboard covering the active cell near the bottom of the grid:
    judged on Compose (2026-09-28, the emulator with
    `show_ime_with_hard_keyboard` 1, restored to 0 after): a tap on row 4's
    Item cell, 1870–1967px on a 2400px screen, brought the editor up to sit
    just above Gboard's suggestion strip, text and ✕ whole. On the iOS
    simulator row 2's editor sits clear of the keyboard. Row 4 (the last) was
    tried 2026-09-28 and opens its editor, but that simulator had a hardware
    keyboard connected, so the soft keyboard was off screen (its frame at y
    952 of 874) and covered nothing: still unjudged on iOS.
  - Judged on iOS 2026-10-10, with the simulator's hardware keyboard turned
    off (and restored after). It was covered: row 4's editor opened at y 756
    under a keyboard whose top was at 583, not hittable. Raised and fixed as
    N-102. Row 4's editor now sits at y 502 above the keyboard, and
    `testTheLastGridRowsEditorIsAboveTheKeyboard` holds it. This bullet is
    done on both natives.
  - On iOS the grid was one static text "Budget" with its text cells out of
    the accessibility tree. N-078 (closed 2026-09-29) made it a container
    whose every cell is a Button ("Amount, row 1, $1200.00"), seen in
    XCUITest's tree; VoiceOver itself is unheard.
  - TalkBack and VoiceOver: a cell heard as "Amount, row 2, $310.50, button",
    the editor's name, the `RoleAlert` message heard on a refused commit
    (TalkBack; VoiceOver is expected to say nothing), and the row menu.
    Heard on the emulator (2026-09-21): "Amount, row 2, $310.50. Edits the
    cell, Button" and "Row 1. Opens the row's menu, Button". A Category cell
    (the frameless `core.Select`) says "Category, row 1, Home" with no role.
    By Tab after N-058's fix (2026-10-11), in Compose's order: "Row 1. Opens
    the row's menu", "Item, row 1, Rent. Edits the cell", "Category, row 1,
    Home", "Amount, row 1, $1200.00…", "Paid, row 1, checked, Button", then
    row 2. Moving to row 2 scrolls the grid back sideways, and TalkBack first
    says "Amount, row 2" before the correction to "Row 2. Opens the row's
    menu". The editor, the RoleAlert and the row menu are still unheard.
    All three heard (2026-11-14, emulator TalkBack, Alt+Right on a virtual HID keyboard, HEAD build). Activating row 2's Amount: "Editing, 310.5,
    Edit box, Amount, row 2". Typing -5 and pressing return: "Amount, row 2.
    An amount cannot be negative." then the alert again on its own.
    Activating "Row 1": a "Row 1" sheet with Insert below, Delete and
    Cancel. Row 2's Category cell was skipped on every walk (N-153).
    VoiceOver and the phone cost remain.
  - The cost on a phone: the doc's "about 5,000 cells" is 4µs a cell measured
    on an M3, times a guess. Type into a 10 × 500 sheet on the Fold6.
- **N-097** · raised `2026-1010-1728-keystore-binding` · value low
  **The keystore is unrun on physical hardware.** Checked with a throwaway
  probe on the API 36 emulator and the iOS 26.5 simulator. Covered: save,
  read, overwrite, a non-ASCII value, an empty value, a double delete, a
  20-call burst, persistence across relaunch, a tampered entry, a simulated
  lost key (a renamed alias), and iOS items outliving uninstall until the
  fresh install's wipe. Unchecked:
  - A hardware-backed key: the Fold6's TEE/StrongBox, and the Mi Max 3 on
    Android 10, the oldest Keystore GCM-with-AAD in reach.
  - A real Auto Backup restore (`bmgr`) instead of the renamed alias. Done
    2026-10-10 on the API 36 emulator, with a throwaway probe app that was
    deleted after.
    - The probe saved "probe". `bmgr backupnow` ran on the local transport,
      then uninstall (which drops the AndroidKeyStore key) and `adb
      install`. The install restored `grmob_keystore.xml` by itself, with
      one entry sealed under the old key.
    - On launch Keystore.kt logged "no key for 1 sealed entries (restored
      from a backup?); discarding them". Get answered found=false with no
      error, and a fresh Save then read back.
    - Afterwards: the local backup wiped, Backup Manager disabled again on
      the GMS transport, the tutorial reinstalled, and POST_NOTIFICATIONS
      and SCHEDULE_EXACT_ALARM granted again.
  - An iOS background launch before first unlock, which should answer
    errSecInteractionNotAllowed (-25308) rather than hang.

  church_mobile's N-004 swap is the natural first real consumer.

- **N-111** · raised `2026-1017-2211-gallery-widget` · value medium
  **`comps.Gallery` has been seen on the web and partly on Compose** (headless
  Chrome shots of lesson 4.41: theme, cinema with deck and thumbnails,
  polaroid flipped, minimal zoomed in place, fullscreen Lightbox). Compose,
  2026-10-19, in the catadopt app on a Galaxy Z Fold6's cover screen
  (`2026-1019-2323-android-image-agent-and-scroll-strip-floor`): theme look
  under AmberTheme, slide transition, the thumbnail strip (it overflowed its
  arrows until N-117) and the fade flip to a Details back were seen, and
  photos loaded once N-116 gave Coil a User-Agent. SwiftUI, 2026-10-19, in
  the same app on the iOS 26.5 simulator (iPhone 17 Pro;
  `2026-1019-2343-ios-filled-image-frame-and-screen-fill-scroll`): the front
  face, the caption and the thumbnail strip render at the screen's width
  once N-118 stopped a filled picture widening its box. Before that the whole
  screen was about 693pt wide. Nothing was tapped there (simctl cannot tap).
  Still to check on Compose unless noted:
  - the card layers' Translate, Opacity and Rotate transitions: seen
    2026-12-01 on the GrMob_Foldable emulator, lesson 4.41 with
    `animator_duration_scale` 10 and screencaps between frames (scale put
    back to 1): the slide moves the outgoing card off left as it fades and
    the next one in from the right; the deck flies the current card off
    left, tilted and fading, and Previous brings it back the same way;
  - deck paint order: seen the same day: the current card draws over the
    fanned ones behind it on Compose, with child order alone;
  - the in-place zoom's height, padding and radius transitions: the end
    state is right (edge to edge, square, no shadow) and so is the way back,
    but on the way in the card is drawn displaced inside the growing stage,
    the top of the stage blank and the picture a strip at its bottom. Raised
    as N-167;
  - the rise flip clipped by the frame's Overflow: on Compose there was no
    rise to clip. The back face snapped in and out, under Rise and Fade
    alike, because the back is a `core.Scroll` and Compose's Scroll never
    ran `animatedStyle`. Raised and fixed as N-166 the same day: the back now
    rises over the picture and, going back down, is cut by the frame's
    Overflow at the card's bottom edge;
  - the back face's Scroll at a pinned height: seen the same day, with
    `font_scale` 2.0 and `wm size 945x2208` so River valley's back overflows
    (both put back): a swipe up inside the back scrolls its Details into
    view and the page stays put. With a back that fits, the same swipe
    scrolls the page;
  - the hidden tap-zone Row taking taps, and long press zooming. On the
    web the zones never took a tap until N-115 (the 4.41 shots never
    tapped the photo). On Compose a tap in the middle zone flipped the card
    (Fold6, 2026-10-19). Done 2026-12-01: on the emulator both edge quarters
    step and a long press in the middle zooms; on the iOS 26.5 simulator a
    tap in the middle flips and a long press zooms
    (`TutorialGallerySwipeUITests`), and under RTL the left quarter steps
    forward and the right one back on both natives;
  - the `core.WithTheme` wrapper around a card: seen the same day with
    the emulator in night mode (put back): Polaroid stays a white print with
    dark ink, its Details list legible; Cinema stays dark on its black
    stage;
  - TalkBack and VoiceOver reaching only the current card. TalkBack done
    2026-12-02 (emulator, Alt+Right both ways over 4.41): the current card
    is one stop, "1 of 5, River valley, A river winding through a green
    valley under cliffs, Morning, late summer, A slow river cuts…", then
    "Gallery", Previous, the five dots as buttons, Next, Details, Zoom,
    Share, Learn more, the readout. No other card is reached. (One first
    pass visited the controls twice while the page scrolled; two later
    walks did not, which is the harness's known scroll artifact.) VoiceOver
    remains.
- **N-123** · raised `2026-1021-1113-shopping-cart-library` · value medium
  **The cart widgets on the natives and with a screen reader.** Checked so
  far: Go tests (cart, cartdb with a relaunch, UseCart, every widget, lesson
  4.43) and screenshots of lesson 4.43 in the browser shots host. Still to
  check:
  - Android and iOS: CartLine's filled 64-pt thumbnail, the Stepper and
    Remove row, CartButton (a Row acting as a button) inside an AppBar's
    Actions, and PromoCodeField's input beside its Apply button. Done
    2026-12-02 on the GrMob_Foldable emulator and the iOS 26.5 simulator.
    4.43 has no picture and no AppBar, so a temporary build (reverted, both
    devices rebuilt from HEAD after) gave the kettle an `ImageURL` and put
    CartButton in `comps.AppBar{Actions}`. On both: the thumbnail is filled
    and rounded at 64pt beside the line's text, the Stepper and Remove share
    a row under it, the cart glyph and its count badge sit at the bar's
    trailing edge, and the promo field fills the row up to Apply;
  - TalkBack and VoiceOver: each line's text as one phrase, the Stepper
    named "Quantity, <item>", "Remove <item>", "Cart, 3 items", and the
    refusal alert;
    TalkBack heard (2026-11-14, emulator TalkBack, Alt+Right on a virtual HID keyboard, HEAD build): "Pour-over kettle, Matte black, $45.00", "1,
    Quantity, Pour-over kettle", "Remove Pour-over kettle, Button", "Cart,
    3 items, Button", and the promo field and summary rows each once. The
    refusal alert was not triggered. VoiceOver remains.
    The refusal alert heard 2026-12-02: with "NOPE5" typed into the promo
    field (TalkBack off for the typing), Tab spoke "Apply, Button" and Enter
    gave "That code isn't valid".
  - SwipeToRemove under real touch, with N-122's checks. Done 2026-12-02:
    on the emulator (`adb input`) a vertical drag over the Filters line
    scrolled the page and removed nothing, and a leftward swipe removed it
    (CartButton "Cart, 4 items" to "Cart, 2 items"); on the simulator
    `TutorialCartAndStudyUITests` (new) does the same from 3 to 1 item. The
    vertical drag is N-168's case on a second widget and passes since that
    fix;
  - `cartdb` on a device: a cart under `mobile.DataDir()` survives killing
    the app. Done 2026-12-02 with the same temporary build, whose store took
    `cartdb.Open(filepath.Join(mobile.DataDir(), "probe-cart.bytdb"))`: a
    kettle bumped to 2 survived `am force-stop` on the emulator (the file
    under the app's `files/`) and `terminate` on the simulator (under
    `Library/Application Support`), the count badge reading 4 after the
    relaunch on both. The probe files were deleted after. A physical phone
    is untried. One cold launch of that build on the emulator raised an
    ANR while a uiautomator dump ran; the next launches did not, and the
    same open, load and save take 12ms on the Mac.

- **N-126** · raised `2026-1023-1428-bible-study-widget` · value medium
  **BibleStudy on the natives and with a screen reader.** Checked so far:
  Go tests (comps, blb, lesson 4.44), browser shots of lesson 4.44 with the
  rows and the open sheet, and the live BLB check that
  `StudyURL(17, ToolCrossRefs)` opens John 3:17's page. Still to check:
  - Android and iOS: verse rows as tap targets inside the card, the hanging
    number on a wrapped verse, the ActionSheet sibling opening over the
    card, and `core.OpenURL` opening the BLB study tab in the browser. Done
    2026-12-02. On the emulator at 360dp (`wm size 945x2208`, reset after):
    verses wrap with the number in the gutter and the wrapped lines under
    the text; a tap on verse 2 opened the sheet over the card; Cross-references
    opened Chrome at `blueletterbible.org/kjv/psa/23/2/t_corr_501002`. On the
    simulator `TutorialCartAndStudyUITests` taps verse 2's row, finds the
    sheet titled "Psalms 23:2 (KJV)" with Cross-references, and taps it into
    Safari; its screenshots show the hanging numbers and the sheet over the
    card;
  - TalkBack and VoiceOver: each row read as "Verse 2, He maketh me…" with
    the hint, the prompt caption skipped, and the sheet named
    "Psalms 23:2 (KJV)";
    TalkBack done (2026-11-14, emulator TalkBack, Alt+Right on a virtual HID keyboard, HEAD build): "Verse 2, He maketh me to lie down… still
    waters.. Opens study tools on Blue Letter Bible, Button". The verse's
    own full stop and the hint's join make the double period, which TalkBack
    does not voice. Activating it opened "Psalms 23:2 (KJV)" with
    Interlinear & Strong's, Cross-references, Commentaries, Dictionaries,
    Compare translations and Cancel. VoiceOver remains.
  - BLB's study page on a phone browser landing on the named tab
    (Cross-Refs, not the default Interlinear). Done 2026-12-02 in Chrome 156
    on the emulator: the page opened on Psa 23:2 with the Cross-Refs tab
    selected and the Treasury of Scripture Knowledge under it.
- **N-148** · raised `2026-1114-0017-n009-ringing-alarms-alarmkit-full-screen-intent` · value medium
  **Ringing alarms on hardware.** Seen on the API 36 emulators and the iOS
  26.5 simulator (see N-009 in Closed). Still to see: the Fold6 behind a PIN
  (a secure keyguard: the app shows over it, and Dismiss puts it back), on
  the cover screen and folded, with a real alarm volume and Do Not Disturb.
  Also a real iPhone on iOS 26.0, the one release that takes the Stop
  button from the app (`Alarms.alert`), and on 17–25, where the build must
  launch (AlarmKit is weak-linked) and post banners.

- **N-179** · raised `2026-1202-1951-n114-n179-n153-share-fallback-toast-live-region-grid-sort` · value medium
  **A toast is silent to screen readers on the web and iOS.** The web's
  toast layer (grmob-runtime.js, `toastLayerHost`) is a plain div with no
  role or live region, and iOS's `showToast` (SystemEvents.swift) adds a
  UILabel and posts no announcement. Android's `android.widget.Toast` is
  read by TalkBack. Seen 2026-12-02 by N-114's probe: Gallery's "Copied to
  clipboard" carries no role and sits in no live region. CopyButton's
  confirmation and every app's `core.ShowToast` are the same. The fix: a
  polite status region on the web that is in the document before the
  message lands, and `UIAccessibility.post(notification: .announcement)`
  on iOS.
  - Landed 2026-12-02 (`/work-next-list`). The web's toast layer carries
    `aria-live="polite"` (not role="status", which is atomic and would read
    a stacked toast with the one before it). A toast that arrives as the
    layer is made, the page's first or the first after a re-mount, lands
    100 ms later so the region is in the accessibility tree before its
    first addition. iOS's showToast posts
    `UIAccessibility.post(notification: .announcement)` with
    `accessibilitySpeechQueueAnnouncement`, so it waits for the speech
    already under way. In headless Chrome 158 over the tutorial's wasm
    build, the AX tree holds "Copied to clipboard" (4.41's Share with the
    Web Share API removed) under a polite live region, first toast and
    second, and a toast shown with 6.6's Dialog open is not ignored
    despite its aria-modal. Pinned by `TestAToastIsReadOutOnEveryHost`
    (mobile/verify) and a runtime_test.mjs case; each failed on its
    mutation. run.sh, `go test ./...` and an iOS simulator build passed.
    Still to hear: a browser's screen reader (VoiceOver with Safari or
    Chrome, NVDA) saying the toast, with and without a Dialog open, and
    VoiceOver on iOS saying it after the control's own name.
- **N-184** · raised `2026-1204-1355-camera-takephoto-and-live-viewfinder` · value medium
  **The camera on hardware.** core.TakePhoto and core.CameraView were run on
  the Android emulator (GrMob_Camera AVD), in headless Chrome with a fake
  camera, and on the iOS Simulator, which has no camera so only
  "unavailable" was seen. Still to run:
  - iOS device: TakePhoto taken/cancelled/denied with MaxSize, and
    CameraView preview, flip, flash, Capture (upright in portrait and
    landscape: RotationCoordinator angles), camera indicator off when the
    viewfinder turns off.
  - Android device (Fold6): the EXIF rotate-and-scale path in
    PhotoCapture.prepare (the emulator's camera writes orientation 1, so
    only the scale ran), whether the front-camera extras reach the vendor
    camera app, and a CameraView capture held sideways.
  - Android: a camera result delivered to a *recreated* MainActivity (a
    rotation behind the portrait-locked camera app did not recreate it,
    and `always_finish_activities` set by `settings put` did not apply).
  - A phone browser: done 2026-12-23 (`2026-1223-1520-n170-n184-n192-ios-percentages-phone-browser-camera-late-alarms`)
    in Chrome 158 on the GrMob_Camera emulator, over the tutorial's wasm
    build, 4.45, with real touches.
    - Take a photo opens the camera app, and Done brings back a 900 × 1200
      JPEG, upright, from a cap of 1200; Selfie gives 480 × 640 from 640.
    - Back out of the camera answers "cancelled" through the input's cancel
      event, and the picture already taken stays.
    - Rear and front both open on whichever camera the app used last. Chrome
      passes the camera app no facing that this one reads. `PhotoOptions.Facing`
      and the runtime's comment now say so.
    - Chrome asks Android for the camera permission the first time. Refusing it
      reaches the page as a cancel, so it is "cancelled" and not "denied".
    - CameraView there: the preview, Shoot (480 × 640), Flip camera, and the
      camera released when the viewfinder goes off (`dumpsys media.camera`).
    Still to see: Safari on an iPhone, and a phone vendor's camera app.
  - core.OnBarcode (`2026-1205-1545-onbarcode-host-detectors`). ML Kit
    through ImageAnalysis passed on the Fold 6 on 2026-12-05: cats-mobile's
    pair screen read a `catctl pair` QR off a laptop screen and paired
    (cats-mobile N-001), and the permission prompt came from the view itself.
    Still to run: AVCaptureMetadataOutput on an iPhone, including a facing
    switch while scanning and UPC-A reported as `upca`. Chrome on Android
    done 2026-12-23: with a QR code hung in the emulator's virtual room and its
    rear camera walked up to it, Chrome 158's own BarcodeDetector read it
    into 4.45 ("Scanned qr: grmob-n184-chrome"). Headless Chrome on macOS has also run the real BarcodeDetector,
    against a fake camera playing a QR.
  - Tutorial 4.46 "Scanning a code" (`2026-1205-1626-tutorial-scanning-lesson`):
    done 2026-12-23
    (`2026-1223-1550-n152-n186-n187-n188-n191-what-a-keyboard-and-a-screen-reader-are-told`)
    on the GrMob_Camera emulator, through ML Kit, with pictures hung in its
    virtual room. 4.23's own QR code, cropped off its screen, gave "Paired with
    studio.local.". An EAN-13 held in view for 18 s stayed at one count, and
    each time the camera left it and came back it counted one more. (The scripted
    walk passes the poster once on the way, so one trip counts two.) Not run on
    an iPhone.

- **N-187** · raised `2026-1220-2335-n033-keyboard-up-on-the-window-record` (a cats-mobile session doc) · value low
  **core.Window.KeyboardUp on the hosts not yet seen.** The window record
  now says whether the software keyboard is up, so a Go layout can tell
  "the field has focus" from "the keyboard is on screen". Android's Back and
  the keyboard's own hide key put the keyboard away and leave focus in the
  field. Android reads `WindowInsetsCompat.isVisible(ime)` with the insets on
  each layout pass (`AppWindow.kt`). iOS uses keyboardWillShow and
  keyboardWillHide (`AppWindow.swift`). The browser always reports false.
  It's a bool, not a height; the reasons are on `core.Window`. Seen on the
  GrMob_Foldable emulator through cats-mobile N-033 (Gboard): focus brought
  it up, Back and Gboard's hide key each brought it down with the caret
  kept, and a tap on the focused field brought it up again. Lesson 4.21 shows
  it since 2026-12-23 (`2026-1223-1550-n152-n186-n187-n188-n191-what-a-keyboard-and-a-screen-reader-are-told`),
  beside a field to bring the keyboard up with. Seen there:
  - iOS 26.5, iPhone 17 Pro and iPad (A16) simulators: a show and a hide each
    reach Go. `TutorialKeyboardUITests.testTheWindowRecordFollowsTheKeyboard`
    holds the iPhone's; it skips when the simulator has a hardware keyboard.
  - The API 36 emulator with Gboard: up on focus, down on Back with the field
    still focused, and up for a floating Gboard.
  Still to run:
  - iOS: a hide while the field keeps focus, if iOS has one; an iPad hardware
    keyboard's shortcut bar reads as up (the iPad simulator, run without
    Simulator.app, drew the full software keyboard instead).
  - Android: a hardware keyboard with the soft one suppressed reads as down.
    The emulator would not suppress it: with a virtual HID keyboard attached
    and `show_ime_with_hard_keyboard` 0, Gboard was still drawn, and the
    readout rightly said up. And the Fold 6 with Samsung's keyboard.
- **N-191** · raised `2026-1222-0039-timer-component-and-do-not-disturb` · value low
  **core.SetDoNotDisturb: the phones it has not run on.** Everything about it
  was run on one Android 16 emulator: the grant, both groups (with simulated
  calls), pause, resume, extend, cancel, the app killed, a reboot, the user
  switching the mode off by hand, their own Do Not Disturb on, access
  revoked, and a ringer found loud, on vibrate and on silent. Still to run:
  - API 24–28, where there is no per-app rule and `legacyOn`/`legacyOff`
    set and restore the phone's one global policy. Compiled only; no such
    system image is installed.
  - A Samsung phone (the Fold6), whose Do Not Disturb screens and ringer
    handling are its own.
  - A conversation marked as priority, under Priority: Vibrate.
  - TalkBack on `comps.Timer` and `comps.DoNotDisturbSettings`: done 2026-12-23
    (`2026-1223-1550-n152-n186-n187-n188-n191-what-a-keyboard-and-a-screen-reader-are-told`,
    the emulator). "25 minutes, Timer length", "0 hr, Hours", "Selected, 25
    minutes, Button", "Start, Button"; then "Priority", "Selected, Priority,
    Vibrate, Button", "Not selected, Priority, Silent, Button", and the same
    for Others. The switch above them reads twice, which is N-195.
  - iOS: `comps.Timer` looked at the same day on the iOS 26.5 simulator: set,
    running, paused and ringing all draw right, with a caption saying why the
    option is missing. Its pickers had no value for a screen reader, fixed
    with N-186.

## Roadmap

- **N-003** · raised `2026-0913-2140-next-list-hooks-shortcuts-strips-bidi-and-floors` · value low
  **`.claude/settings.json` cannot be edited from a session**
  (`[Self-Modification]`). Worth an upstream report. Not re-checked since
  2026-09-15. (was #2; lapsed@0917-1659)
  - Re-rated 2026-10-10 from medium: nothing waits on a settings edit. The
    hook that hit it landed when the user pasted the entry (`bbf5fed`,
    2026-09-15). Claude Code now ships an `update-config` skill as its route
    for settings.json edits; whether the classifier still refuses through it
    is untried. Try that route the next time a hook changes, and file the
    report only if it is still refused.

## Non-goals

- **N-001** · declined `2026-0912-1744-the-widget-library-answers-to-comps` —
  a bundle of small declines, each recorded where it was raised: (was #8;
  lapsed@0917-1659)
  - Rename `docs/components.md` to `comps.md`.
  - Trim the Android shell's permissions; the iOS usage strings.
  - C4 `Carousel` (N-046 declines the scroll offset it needs).
  - Android `onBack` ranking.
  - Forward after browser back.
  - Sticky headers or `OnEndReached` in a List with no viewport on Compose.
  - MaxWidth with a growing sibling.
  - The typed-hash `history.length` fallback; a page's own `pushState` during
    a claim.
  - A Drawer's shut panel is composed on the natives (unfocusable on Compose
    since 2026-0919-1254).
  - A List with no Height is not lazy.
  - Unformatted commits already on a remote.
- **N-008** · declined `2026-0916-1032-clocks-canvas-alarm` — `DigitalClock`
  digits shifting by a pixel; `AnalogClock{Smooth}` spinning back when the
  midnight tick is skipped. (was #11; lapsed@0917-1659)
- **N-011** · declined `2026-0916-1129-charts-on-canvas` — Chart summaries
  are English. Every chart's `AccessibilityLabel` already replaces the
  summary, so an app that needs another language states its own. Declined by
  the user 2026-09-25. (was #13)
- **N-012** · declined `2026-0916-1129-charts-on-canvas` — A 180° `Gauge`
  leaves its bottom half empty. (was #14; lapsed@0917-1659)
- **N-013** · raised `2026-0916-1157-next-list-charts-on-devices-tier-e-alarms-timezone`
  · declined 2026-10-21, `2026-1021-1132-work-next-list-n110-n109` — `mobile.SetTimeZone` runs once at
  startup, and that stays. The item's recommendation (2026-09-29) named this
  default. Holding the zone in core (`core.Local()`, set from a "timezone"
  host event) would leave app code calling `time.Now()` on the launch zone,
  so there would be two clocks that can disagree. A zone change mid-run is
  rare, and a relaunch picks it up. (was #16; lapsed@0917-1659)
  Premise corrected 2026-11-11: on Android it runs on every Activity
  recreation, not once (`GomobileBridge.kt:28-35`), which
  `mobile/timezone.go` calls a data race. N-134 makes it once again; the
  decision stands.
- **N-015** · raised `2026-0916-1229-next-list-exact-alarms-boot-rearm-and-sweeps`
  · declined 2026-11-30 by the user — Compose Rows don't shrink children in
  proportion, and that stays. A Compose Row gives each unweighted child what
  the ones before it left; CSS and iOS's `GrMobFlexSolver` share a shortfall
  in proportion to each child's base. Matching them needs a custom Row
  `MeasurePolicy` that ports the solver's shrink pass, a large change under
  every Row for a look that is not clearly better: the one live case, 4.19's
  permission rows on the Fold6's 369dp cover screen, would wrap the button
  labels as well. Since 2026-09 `rowChildWidth` (shrink to fit, min-content
  floor) and the N-130/N-154 clamps have narrowed the gap to order-dependence.
  4.19's three rows now wrap (`permissionRow` in `chapter4.go`): seen on the
  foldable emulator, each caption drops under its button on one line at
  369dp and sits beside it at 673dp. Comps that must fit pin with
  `FlexShrink(0)` or wrap. (was #18; lapsed@0917-1659)
- **N-017** · declined
  `2026-0916-1331-next-list-sweep-maxlines-chart-types-evenodd` — `MaxLines`
  on the natives applies to Text only; a stacked chart counts NaN as 0. (was
  #21; lapsed@0917-1659)
- **N-020** · declined `2026-0916-1410-chart-palette-and-canvas-gradients` —
  `core.LinearGradient` is unused; kept per the no-removal rule. (was #24;
  lapsed@0917-1659)
- **N-023** · declined
  `2026-0916-1557-small-fixes-stroke-gradients-bar-values-alarm-groups` —
  Renaming a `NotifyGroup` strands its schedules. (was #28; lapsed@0917-1659)
- **N-027** · raised `2026-0917-0227-foldables-window-record-and-two-pane`
  · declined 2026-10-21, `2026-1021-1132-work-next-list-n110-n109` — lesson 4.21's TwoPane sets no `Origin`.
  The item's recommendation (2026-09-29) named this default. The missing
  term is `Origin.X`, the demo panel's own 55px left inset, which is a
  layout constant no host reports. Hard-coding it would teach a guess, and
  the lesson's prose already names the missing term. (was #36;
  lapsed@0917-1659)
- **N-031** · declined 2026-10-04 · raised `2026-0917-0227-foldables-window-record-and-two-pane`
  — **Housekeeping.**
  - The `GrMob_Foldable` AVD is still installed. Delete it? (User's call.)
  - The Mi Max 3 still has `stay_on_while_plugged_in` 7 (was 0) and
    auto-rotate off (was on).
  - The emulator's GrMob app has POST_NOTIFICATIONS and SCHEDULE_EXACT_ALARM
    granted.
  - New: the Fold6's Samsung TalkBack now has READ_PHONE_STATE granted (was
    denied), kept for the harness; "Display speech output" is still on. (was
    #40; lapsed@0917-1659)
- **N-032** · declined `2026-0917-0227-foldables-window-record-and-two-pane` —
  More than one fold; a static HTML export of a TwoPane. (was #41;
  lapsed@0917-1659)
- **N-033** · declined `2026-0917-1659-fab-screen-floating-and-round-two-plan`
  — A native time wheel; a sheet or Done on TimePicker. (was #44)
- **N-035** · declined
  `2026-0917-2336-tier-e-and-f-small-pieces-and-a-scale-for-quantities` —
  Heatmap as a continuous gradient; a Sequential ramp interpolated from
  `Primary`. (was #45)
- **N-037** · declined
  `2026-0918-0130-round-three-eight-widgets-and-what-a-text-node-cannot-do` —
  A year-wide scrolling `CalendarHeatmap`; a caption-flip "Copied ✓"; a
  separate `Alert` widget. (was #47)
- **N-038** · declined `2026-0918-0150-two-pane-tutorial` — A two-pane layout
  on the natives; restructuring lesson bodies into guide and demo halves. (was
  #48)
- **N-039** · declined
  `2026-0918-0713-device-pass-nine-bugs-the-simulators-found` — Making iOS
  keep focus on every submit by default. (was #49)
- **N-041** · declined
  `2026-0918-0910-next-list-copy-strip-edit-epochs-accent-and-the-lost-first-key`
  — A right-padding gutter or a toolbar header for code blocks. (was #51)
- **N-042** · declined
  `2026-0918-1046-next-list-textfieldstate-editor-stamps-button-floor-compact-copy`
  — A smaller minimum for Buttons in general on Android. (was #52)
- **N-045** · raised `2026-0918-2002-next-list-thread-widget-caret-fixes-boot-frame-proof`
  · declined 2026-11-30 by the user — The web keeps a thread's place only
  when the List is its own scroll box, and that stays. Re-checked: every
  `scrollTop` in `captureListAnchors`, `restoreListAnchors` and
  `openListsAtEnd` (`wasm/grmob-runtime.js`) is a no-op on a box that does not
  scroll, so a List scrolled by an outer Scroll or the page opens at its top,
  and each prepend leaves the new first row in view, so `OnStartReached`
  loads every older page in turn. Compose gives the same List neither edge
  (N-001), and `comps.MessageThread`, the one consumer, always sets `Height`
  and `Overflow("auto")`. Finding the nearest scrolling ancestor would scroll
  the page itself to the List's end and support a layout only on the web.
  The requirement is now stated in `OnStartReached`'s and `StartAtEnd`'s doc
  and in `core/list_start.go`'s table. The sharper trap stays: a List with a
  `Height` but no `Overflow` scrolls on the natives and not on the web. (was
  #56)
- **N-046** · declined
  `2026-0918-2002-next-list-thread-widget-caret-fixes-boot-frame-proof` — A
  reported scroll offset from the hosts. (was #64)
- **N-048** · declined
  `2026-0918-2203-android-device-pass-fold6-secure-field-weight` — Continuing
  apps onto the cover screen by default. (was #63)
- **N-052** · declined
  `2026-0918-2310-mi-max-3-android-10-force-dark-theme-sweep` — MIUI's
  `MiuiContrastOverlay` dims screenshots to 75% in dark mode. (was #69)
- **N-053** · declined
  `2026-0919-0443-next-list-no-device-image-fill-fab-fill-tab-stops` — Lint's
  23 warnings. `lint.sh` gates on errors only, on purpose. (was #74)
- **N-054** · declined
  `2026-0919-1118-next-list-readonly-code-tab-stop-button-min-fill-onring-relaunch`
  — 4.19 can't show OnRing after a force-stop. Its alarms live in memory. The
  path works. (was #76)
- **N-061** · raised `2026-0919-2303-safe-insets-record-inert-codeeditor-sse-cleanup`
  · declined 2026-10-03, `2026-1003-1559-n061-n088-safe-area-insets-on-the-web` — the browser reports no safe-area insets, by design.
  Zero is the true answer for a page in a browser window; the one case it is
  wrong (a page drawn behind a notch with `viewport-fit=cover`, typically an
  installed PWA) would cost a probe element and a `getComputedStyle` per
  report, and that page owns its HTML: one CSS padding of
  `env(safe-area-inset-*)` on the element hosting the app keeps the content
  clear with no number reaching Go. Recorded in `core.SafeInsets`' doc
  comment (and docs/api/core-device.md) and in the runtime's windowMetrics
  comment. The tutorial page that does set cover is N-088.

## Closed

- **N-152** · raised `2026-1114-1736-n146-talkback-walks-charts-poll-grid-cart-biblestudy-share` · value low
  · closed 2026-12-23, `2026-1223-1550-n152-n186-n187-n188-n191-what-a-keyboard-and-a-screen-reader-are-told` —
  **A fade or a spin inside a live region is no longer announced on Android.**
  It was real, and wider than the TypingIndicator. With speech on (TalkBack's
  "Display speech output"), "Ana is typing" cut in between a reader's stops on
  4.34, and on 4.15 "Loading the demo" came before every stop while a Spinner
  turned. While a screen reader is on, Compose reports each layer change on the
  nearest merging ancestor, which was the named status itself; TalkBack says a
  live region again when it changes. boxModifier now clears the contents'
  semantics instead of merging them, for a named live region with no gestures
  whose children are all hidden. Eight stops on 4.34 and four on 4.15 then said
  nothing extra, and switching the indicator on still says "Ana is typing"
  once. Idle events on 4.34 went from 71 in 3 s to 9. Pinned by
  `TestComposeLiveRegionIsNotRestatedByWhatMovesInsideIt`.

- **N-194** · raised `2026-1223-1550-n152-n186-n187-n188-n191-what-a-keyboard-and-a-screen-reader-are-told` · value medium
  · closed 2026-12-23, the same session — **core.Autocorrect(false) did not
  stop Gboard, and neither did a code editor.** Compose's
  `autoCorrectEnabled = false` only leaves a flag out of the input type, which
  is what a plain field has, and Gboard corrects those: with the prop set,
  "teh" and a space became "teg", a word it had learned a minute before.
  `GrMobLiteralKeyboard.kt` (new) adds `TYPE_TEXT_FLAG_NO_SUGGESTIONS` to what
  the field asks the keyboard for, through Compose's InterceptPlatformTextInput,
  on such fields and on every CodeEditor. The same keys then leave "teh ab",
  and with Autocorrect on Gboard corrects again. The suggestion strip goes too,
  as it does on iOS. Found by N-188's Android run; pinned in
  `TestBothNativesMapTheTextTraits`. The editor's input type was not itself
  shown to correct: its one trial word touched the next one, which Gboard
  leaves alone.

- **N-188** · raised `2026-1221-0003-n012-autocapitalize-and-autocorrect` (a cats-mobile session doc) · value medium
  · closed 2026-12-23, `2026-1223-1550-n152-n186-n187-n188-n191-what-a-keyboard-and-a-screen-reader-are-told` —
  **core.Autocapitalize and core.Autocorrect, run on every host.** Lesson 2.3
  has a field for them now, with a segment per kind and a switch.
  - iOS 26.5 simulator, on the drawn keyboard's own keys: an empty
    CapitalizeNone field comes up unshifted, "teh -- " is left as typed, and
    dropping both props brings the shift, the underline, the suggestions and
    the em dash back at the next focus. Words, All and Sentences shift as named.
    Held by `TutorialKeyboardUITests` (two tests; they skip when a hardware
    keyboard is connected).
  - Gboard on the API 36 emulator: "teh ab", "Teh ab", "Teh Ab", "TEH AB" for
    None, Sentences, Words, All, and Default is Compose's none. Autocorrect(false)
    did not hold there: N-194, fixed.
  - Safari on the simulator, with the attributes the runtime writes: a plain
    `inputmode="url"` field gives "Teh" and a literal one "teh"; a plain text
    field gives "The " and a literal one "teh ".

- **N-186** · raised `2026-1208-0131-n182-n153-n170-camerajs-shim-grid-picker-box-ios-row-percent-width` · value low
  · closed 2026-12-23, `2026-1223-1550-n152-n186-n187-n188-n191-what-a-keyboard-and-a-screen-reader-are-told` —
  **A Select says its value wherever it is, on both natives.** On Compose the
  chosen label was only in a child Text, which TalkBack leaves out while it is
  off screen. GrMobSelect now states it on the picker itself, as its state when
  the picker is named and as its text when it is not, and clears the Text's.
  Heard on the emulator's TalkBack with 21 px of row 2's cell in the window and
  its text below the edge: "Food, Category, row 2"; in full view "Home,
  Category, row 1", once. TalkBack's own order puts a state before the name.
  - iOS had the gap everywhere, for another reason: an AccessibilityLabel
    replaces the Menu's name, which was the choice, so comps.Timer's pickers
    were "Hours", "Minutes" and "Seconds" with no value in XCUITest's tree. They
    are "0 hr", "25 min" and "0 sec" now. VoiceOver itself is unheard.
  Pinned by `TestTheComposePickerStatesItsChoiceItself` and
  `TestTheIOSPickerStatesItsChoiceWhenItIsNamed`.

- **N-192** · raised `2026-1222-0039-timer-component-and-do-not-disturb` · value medium
  · closed 2026-12-23, `2026-1223-1520-n170-n184-n192-ios-percentages-phone-browser-camera-late-alarms` — **A scheduled
  notification without exact alarms is at most 10 minutes late with the phone
  awake.** It could be three quarters of the time left: 18m44s for a 25-minute
  timer. `DueAlarm.kt` (new) sets two inexact alarms, `setAndAllowWhileIdle`
  for Doze and `setWindow` with 10 minutes, and the first to fire wins.
  Do Not Disturb's end had that remedy and now shares it. The second cannot
  post again: every path goes through the store's claim, and the first to
  arrive cancels the other. Measured on the API 36 emulator with the process
  killed and no grant: a 25-minute timer due at 15:03:16 rang at 15:07:54,
  a 1-minute one 44 s late, each with one `notification_enqueue` and no alarm
  left set. A Do Not Disturb session sets, clears on Pause and re-arms both.
  In Doze the first alarm's window still applies. The comments, the docs and
  lessons 4.19 and 4.47 now say 10 minutes or more. Pinned by
  `TestAnInexactAndroidAlarmIsSetTwiceAndPostsOnce`.

- **N-170** · raised `2026-1202-0121-n162-n163-n165-n170-backglyph-rtl-overflow-floor-ios-percent-height` · value low
  · closed 2026-12-23, `2026-1223-1520-n170-n184-n192-ios-percentages-phone-browser-camera-late-alarms` — **On iOS a
  percentage Width or Height is a fraction of the parent in every
  container.** A Column's landed 2026-12-02 and a Row's Width 2026-12-08; this
  run did the rest, and two of them were worse than the item knew. A probe app
  over the real runtime files drew 18 boxes on the iOS 26.5 simulator beside
  Chrome 158 drawing the same tree. Before, in 200 × 60 containers:
  - a Row child's Height("50%") was 269 tall and squeezed the rest of the
    page's Column. Now it is 30, or its content in a Row with no Height, as
    CSS's auto;
  - in a wrapping Row a Width("50%") box of nothing but a fill was 0 wide, so
    not drawn. That came with the Row change above, which marked such a child
    as resolved by a layout that the wrap layout is not. Now it is the
    fraction of the line, and the line is not hugged;
  - a ZStack's layers, which now also resolve in a stack sized by its content;
  - a Scroll's or a List's 50% wide row was drawn the whole width, by the
    stretch, and a sideways Scroll's 50% tall child was half its tallest
    sibling.
  All 17 boxes without a margin match Chrome to a third of a point. The one
  with a margin is N-193, and older. The ZStack's arithmetic is run by
  ios/verify (`GrMobStackSolver.offer`); the wiring is pinned by
  `TestAZStackResolvesItsLayersPercentageSizes` and
  `TestEveryIOSContainerResolvesItsChildrensPercentageSizes`. Nine tutorial
  UI suites passed (23 tests). "100%" is a fill everywhere, as it always was.

- **N-190** · raised `2026-1222-0010-n009-notifications-in-chrome-on-android` (a cats-mobile session doc) · value low
  · closed 2026-12-22, the same session — **Notifications in Chrome on
  Android.** It throws from `new Notification` and shows a banner only
  through a service worker's registration, so every post there was dropped.
  The runtime still tries the constructor, and on a throw posts through
  `wasm/grmob-sw.js`, a new file served beside `grmob-runtime.js`.
  `build.sh`, the site workflow and the scaffold's `build.sh` ship it; an app
  scaffolded earlier adds one `sync` line (docs/platforms/wasm.md,
  "Notifications on Android"), and until then its posts there stay dropped,
  now with a console warning naming the file. The worker has no fetch
  handler, and its scope covers no page, so an app's own worker is left
  alone. A tap returns to the tab that posted, by client id, then to the tab
  at the same address, then opens the page and waits for the first render.
  cats-mobile N-009 asked for it. Held by
  `wasm/verify/notificationworker_test.mjs`, which runs both real files
  against a model of the browser. Seen on Chrome 153, Android 16 emulator:
  post, replace, cancel (from a later page load too), a first post from a
  hidden page, and a tap with the page open, reloaded, and closed with
  Chrome killed. Not run: a physical phone, and any other browser that
  refuses the constructor.

- **N-189** · raised `2026-1221-0952-n029-peek-the-hidden-sidebar` (a cats-mobile session doc) · value low
  · closed 2026-12-21, the same session — **`comps.Drawer.Actions`**:
  controls in the panel's heading row, between the Title and the ✕. Nil
  entries are skipped, as in `AppBar.Actions`. The ✕ keeps the trailing
  corner. An action does not dismiss. A heading with only Actions (no
  Title, no OnDismiss) is still drawn, and a slice of only nil entries
  draws no row. cats-mobile N-029 asked for it. Its peek slides the
  roster over the pane as a Drawer, and the 📌 that docks the sidebar
  again belongs in the panel's own chrome. Placed at the top of Body
  instead, it was a second row of chrome under the ✕ row. Go only: the
  actions are ordinary Buttons in the heading Row that every host already
  draws, so there is no host mapping to see on a device. Held by
  `TestDrawerActionsSitBeforeTheClose` and
  `TestDrawerActionsAloneDrawTheHeading`.

- **N-139** · raised `2026-1111-0120-reliability-performance-convenience-plan` · value low
  · closed 2026-12-09, `2026-1209-1308-n139-p8b-datatable-kept-sort-order` — every
  part of P6-P9 landed. The last, P8b, took neither option its decision
  named. DataTable keeps its sort order and checks it against the current
  rows and Less before reusing it, so it needs no hook and trusts no key
  (0ffcd75). A warm pass of a 10,000-row table paged by 20 went from 4.4 ms
  to 0.11 ms.
  The item as it stood:
  **Host and library hot spots (plan P6-P9).** The one felt daily is P7:
  the dev watcher runs `go list -deps` on every 250 ms poll, about half a
  core idle and 0.6 s on every save. The rest: `applyStyle` writing all 48
  properties on create, six post-batch ancestor walks, `applySwipe` on every
  node (P6); `CodeEditor` re-tokenising, `DataTable` re-sorting, O(fields²)
  form error reads (P8); iOS min-content re-measurement and uncached,
  full-resolution images (P9).
  - P7 landed 2026-11-14. `serve -dev` caches the package directories from
    `go list -deps` and only lists and stats their files each poll. The graph
    is re-read after a build, and when go.mod or go.sum change. A file added
    to a watched package is still seen on the next poll. Pinned by
    `TestTheWatcherReadsTheBuildGraphOnlyWhenItMayHaveChanged`: five polls
    make one read, a new file makes none, go.mod or a build makes one. P6, P8
    and P9 remain.
  - P8a and P8d landed 2026-11-14. The built-in highlighters (Go, JSON, and
    the table lexers) answer from a 16-entry LRU keyed by lexer, scheme and
    source (`highlight/cache.go`). A hit returns the same rows, so the diff
    also compares an unchanged editor's rows by identity. A caller's own
    Highlighter is not cached. `BenchmarkRows500Lines`: cold 365 µs and
    1.3 MB, warm 0.37 µs and 0 allocs.
    - P8b is a decision: DataTable promises "holds no state and calls no
      hook". Sorting only when the rows or the sort change needs either a hook
      slot or a cache keyed on the Rows slice's identity, and the second goes
      stale if a caller reorders Rows in place. Left until a 10,000-row table
      shows up.
      Landed 2026-12-09, with neither option. A kept order is checked before
      it is reused, so the key only picks which order to check. The check
      looks at each adjacent pair under the current Less, and equal rows
      must rise by index. An order that passes is the stable sort, whatever
      produced it, so an in-place shuffle or edit, a change behind a pointer,
      or a Less that now means something else all fall through to a fresh
      sort. The key is the address of Rows' first element (a uintptr, which
      pins nothing), n, the column and the direction. A 16-entry LRU holds
      the orders (`sortCache`, comps/data_table.go). The check makes n-1 to
      2(n-1) Less calls. A miss sorts indices with pdqsort, breaking ties by
      index. Render windows the order, so only the shown page is copied out.
      `BenchmarkDataTable10000Rows` (10,000 rows, pages of 20, M3): 4.4 ms a
      pass before (the stable sort was 4.37 ms of it), 1.4 ms cold, 0.11 ms
      warm, 0.06 ms unsorted. Pinned by
      `TestTheSortIsKeptAndCheckedBeforeReuse` against the old SliceStable as
      oracle. Four mutations were each seen to fail it: always accept, no
      index tiebreak, never reuse, descending by reversing the result. No
      API change, and DataTable still calls no hook.
    - P8c landed 2026-11-14. `Form.Error` and `Errors` share one rule
      evaluation per dirty generation (every record write, and every
      `core.State` a rule could read, bumps it). `Error` reads its field
      directly, without building the whole map. `Valid` and `Submit` still
      run the rules fresh. `TestErrorReadsRunTheRulesOncePerChange` checks
      40 fields: 41 reads make 40 rule calls, a SetValue is seen, and a
      plain variable read by a rule still reaches `Valid`.
    P6 (web runtime), P8b (the decision above) and P9 (iOS) remain.
  - P6c landed 2026-12-02. `applySwipe` returns at once for a node with no
    swipe prop whose element carries none of its marks (`listener_onSwipe`,
    `listener_onVerticalSwipe`, `swipeTouchAction`), which is nearly every
    node with props. An element losing a claim still has its marks, so it
    takes the full path. New test in `swipe_test.mjs`; an early return
    without the mark checks fails it and the props-through-patches test.
    wasm/verify passed. P6a and P6b remain:
    - P6a is not "assign only non-empty values on create" as the plan says.
      `styleFromGrMob` writes `overflow` before `overflowX` and `overflowY`,
      so the total path's empty longhand after a non-empty shorthand clears
      that axis of the clip. A create path that skipped empties would keep
      it, and an element would style differently on create than after an
      update. Skipping empties is equivalent only if those two are written
      whenever `overflow` is non-empty. Prove that in a browser (dom.mjs has
      no shorthands) before landing it.
      Landed 2026-12-02 (`/work-next-list`). The premise was half stale:
      `overflowX` and `overflowY` are only ever written by the TextGrid and
      Modal branches, always with a non-empty fallback, and dom.mjs does
      model shorthands (cssstyle.mjs). The proof: every lesson's tree (87)
      and both example scenarios were mounted through an instrumented
      runtime. In 9,771 applyStyle calls, no empty longhand followed a
      non-empty shorthand, and no empty shorthand followed a non-empty
      longhand. Of the keys styleFromGrMob can write, overflow's pair is the
      only shorthand family. In Chrome 158, the 585 distinct styles gave the
      same `cssText` on fresh elements both ways, and skipping cut the
      assignment from 5.9 to 2.0 µs an element. applyStyle now takes
      `created`, which createElement passes, and assigns only non-empty
      values then. The update path stays total. Pinned by
      `TestTheCreatePathSkipsOnlyEmptiesThatRemoveNothing` (wasm/verify),
      which fails on an `overflowX` without its fallback and on a new
      shorthand/longhand pair. Fifteen Node assertions of "no declaration"
      on a new node now read through `asRead` (load.mjs), because dom.mjs
      answers `undefined` for a property nothing wrote, where a browser
      answers "". wasm/verify/run.sh passed, browser checks included.
    - P6b (one ancestor walk instead of six) is untouched.
      Landed 2026-12-02 for five of the six. `touchedAncestry` climbs once
      from the touched elements and stops at the first element already met.
      Tab views, overlays, end reached, start reached and maps act on its
      list, in the order their own climbs acted in. Composites keep their own
      walk, which also descends from each touched element, interleaved. In
      Chrome 158, on a 4,180-element tree with every element touched (a theme
      flip's shape), the same 1,651 elements were acted on in the same order,
      and the walk took 1.5 ms instead of 20.0 ms per batch. Pinned by
      `TestTheAncestorPassesShareOneClimb` (wasm/verify/batchcost_test.go,
      which now also holds P6a's pin). run.sh, browser checks included, and
      `go test ./wasm/verify` passed. P6 is done. P8b (the decision above)
      and P9 (iOS) remain.
- P9a and P9b landed 2026-12-02.
  - P9a: the min-content walk measures through `GrMobTextMeasure`
    (GrMobMinContent.swift). It keeps a memo of whole strings over a memo of
    runs, keyed by text, point size and weight trait, and keeps the CTFonts
    it builds. Each memo empties past 4,096 entries. On an M-series Mac, a
    screen of 40 six-word Texts under three nested Rows went from 9.0 ms to
    0.1 ms a pass, with identical widths (the run memo alone gave 0.46 ms;
    most of the rest was re-splitting strings). Pinned by
    `checkTextMeasureMemo` (ios/verify/mincontent.swift), which counts
    typesets: a repeat costs none, a new size or weight one, a phrase only
    its new words, and a second walk of a tree none.
  - P9b: GrMobImage loads through `GrMobImageLoader` (new
    GrMobImageLoader.swift). An NSCache keyed by src keeps the largest
    decode of each, costed in bytes and limited to a sixteenth of memory, at
    most 128 MB. Concurrent asks for one src share one load. ImageIO decodes
    off the main thread at the pixels the box draws: the laid-out size on
    each stated axis (onGeometryChange, rounded up to 64 pt), times the
    display scale, by ContentMode. An unstated axis, `center`, or a box at
    least the image's size decodes whole. A larger box re-decodes after
    holding still for 150 ms, with the smaller bitmap left up. A failed load
    logs why (com.grmob/Image, with the HTTP status and type) and draws
    nothing, as Coil does, instead of spinning forever. No src still shows
    the spinner. A view built again draws the cached bitmap in its first
    body. grMobScaled takes its aspect ratio from the natural size, because
    a downsampled bitmap's short side is rounded. On the iOS 26.5 simulator,
    through a throwaway app over a localhost server: a 3000×2000 photo
    decoded at 384×256 for an 80 pt box and 1152×768 for a 100% × 120 pt
    fill, a 2000×30 banner at 960×14 and drawn 4.5 pt tall, and a 404 logged
    "335 bytes of text/html (HTTP 404)". A remount fetched only the failed
    src. The screen matched HEAD's apart from the 404 box (HEAD: a spinner).
    Lesson 4.41's 900×600 photos decode whole at 3× (the stage needs 2,016
    px), and TutorialGallerySwipeUITests passed (6). Pinned by ios/verify's
    images.swift (real PNG and JPEG bytes over data: URLs: the need table,
    EXIF orientation, DPI, the float rounding, the cache keeping the larger,
    shared loads, failures) and `TestIOSImagesLoadThroughTheSharedLoader`.
    Each pin was seen to fail on its mutation. Seen on the way, on HEAD as
    well: an unsized Image draws at its column's width (N-178).
  P6, P7, P8a, P8c, P8d and P9 are done. Only P8b (the decision above)
  remains.
- P8b landed 2026-12-09 (above). Every part of P6-P9 is done.

- **N-153** · raised `2026-1114-1736-n146-talkback-walks-charts-poll-grid-cart-biblestudy-share` · value low
  · closed 2026-12-08, `2026-1208-0131-n182-n153-n170-camerajs-shim-grid-picker-box-ios-row-percent-width` — the item's fix,
  plus the iOS half it assumed was there. EditableGrid's choice cell gives
  its padding (cellBase's, then CellStyle's, resolved side by side in
  `cellPadding`) to the Select. The Select stretches to the row, so it is
  the cell's whole box.
  - Compose's GrMobSelect centres its label (`Alignment.CenterStart`).
  - iOS did not centre it: the stretched Menu drew "Home" above "Rent" on the
    simulator. grMobBox gained a `contentAlignment` override, which the
    Select passes as `.leading`.
  - Reproduced first on the old build: GrMob_Camera at 1768×2208, TalkBack
    off, and the page nudged with motion events until row 2's cells reached
    5 px into the window (2140–2145). uiautomator gave "Category, row 2"
    [0,0][0,0]. A TalkBack walk from the top then said a bare "In list, 4
    items" before Row 1, and went Item, row 2 → Amount, row 2.
  - The fixed build at the same position: the node spans [757,2140]–[1164,2145]
    like its row. The walk reads "Row 1 … In list, 4 items" first, then
    "Category, row 2" in place. Its value was not spoken while its text was
    still below the window (N-186).
  - Looked at on all three hosts: Android, iOS (the UI test's start shot)
    and headless Chrome. The web's text rows are pixel-identical to HEAD's.
  - Pinned by `TestEditableGridChoicePickerIsTheWholeCell` and
    `TestNativeSelectCentresItsLabelAcross`, each seen to fail on its
    mutation. go test, android/verify, ios/verify, run.sh and
    `testGridEditRoundTripAndDiscard` passed.
  The item as it stood:
  **TalkBack's swipe order skips row 2's Category cell in lesson 4.37's
  EditableGrid.** Seen on every Alt+Right walk on the emulator (2026-11-14):
  rows 1, 3 and 4 read "Category, row N, <choice>", but row 2 goes from Item
  to Amount. uiautomator shows row 2's cell like the others ("Category, row
  2" holding a TextView "Food"). The move to row 2 also scrolls the grid
  sideways (N-072), so the scroll may be what drops it. Find whether it is
  the scroll, and whether a Tab walk skips it too.
  - Both answered 2026-12-02 on GrMob_Foldable unfolded (1768px, where the
    grid fits and never scrolls sideways), with a rebuilt harness (TTS off,
    TalkBack on, a `hid` boot keyboard: Alt+Right, Alt+Left, Tab):
    - Not the scroll: row 2's Category is skipped with no sideways scroll,
      walking forwards (Item → Amount) and backwards (Amount → Item).
    - A Tab walk reaches it: "Category, row 2, Food", in place between Item
      and Amount. So Compose's focus order has the cell and TalkBack's
      reading order drops it.
    - It follows the value. With row 2 picked to Home (TalkBack off for the
      pick), Alt+Right reads "Category, row 2, Home". Picked back to Food,
      it is skipped again. Row 4 also holds Food and is read every time.
    - uiautomator shows rows 2–4 the same shape: a View named "Category, row
      N", neither clickable nor focusable, holding a TextView with the
      choice.
    Next: see what TalkBack is handed for that node (a temporary
    AccessibilityDelegate on the ComposeView logging each
    AccessibilityNodeInfo's traversalBefore/After and visibility), and try
    the other values in row 2 (Travel, Fun) to see which are dropped.
  - Values tried 2026-12-02 (`/work-next-list`, fresh install, unfolded
    GrMob_Foldable). The grid's options are Home, Food and Travel; there is no
    Fun. Picked to Travel with TalkBack off, row 2 reads "Category, row 2,
    Travel", in place between Item and Amount. So in row 2, Home and Travel
    are read and only Food is dropped, while row 4's Food is read. Nothing in
    lesson 4.37's data treats row 2 specially (`chapter4.go`: the rows are
    plain strings). Still skipped after N-176 made every labelled container,
    the Category cell included, a traversal group. The AccessibilityNodeInfo
    logging above is the next step.
  - Found 2026-12-02 (`/work-next-list`), with a temporary probe in the app
    (reverted) that logged each AccessibilityNodeInfo and Compose's
    traversal maps (`idToBeforeMap`/`idToAfterMap`) and every action
    TalkBack performed. Walking forwards from the top, TalkBack's first stop
    in the list is row 2's Category cell: it says only "In list, 4 items"
    there, then goes to Row 1, and later steps from Item, row 2 to Amount.
    Compose's own order, dumped at that scroll position: header "Row" →
    "Category, row 2" → "Row 1" → … → "Item, row 2" → "Amount, row 2".
    The cause is the sort's rectangle. The grid sits at the window's foot,
    row 2's cell boxes reach 15 px into the window, and every row-2 cell
    clips to (2109–2124). But the Category cell's labelled node is the inner
    `core.Select`, which sits inside the cell's padding and lies wholly below
    the window: its `boundsInWindow` is `Rect.Zero`, and Compose's
    geometric sort puts a zero rect first in its traversal group. Its
    accessibility bounds are the touch target (min 48dp, so 14 px above its
    box), which still reaches the window, so TalkBack treats it as visible.
    Every other cell labels the cell box itself. Walking backwards from
    below the grid, with row 2 on screen, it is read in place. The "Food"
    pattern is likely where each walk began scrolling, not the value.
    The fix: the picker takes the cell's box. The choice cell's padding
    (cellBase's, plus any `CellStyle` padding, resolved) moves onto the
    Select, which stretches to the cell's height, and Compose's GrMobSelect
    centres its text vertically (`Alignment.CenterStart`, as a `<select>`
    and the iOS Menu already do), so the text does not rise. Look at 4.37 on
    the three hosts after (the picker's tap area grows to the whole cell),
    and repeat the forward walk. A whole row whose boxes are just off the
    window while its touch targets reach in would still sort first. That is
    Compose's rule, shared by every list.

- **N-182** · raised `2026-1204-1355-camera-takephoto-and-live-viewfinder` · value low (delete?)
  · closed 2026-12-08, `2026-1208-0131-n182-n153-n170-camerajs-shim-grid-picker-box-ios-row-percent-width` — both options, by
  audience. Nothing new loads or copies it: it is gone from both
  index.html files, build.sh.tmpl, dot-gitignore, the site workflow's stage
  step, browser.mjs's site routes, and the docs and comments that named it.
  `wasm/camera.js` itself stays as an empty, commented shim. Apps scaffolded
  earlier keep their rendered build.sh, which syncs it under `set -eu`. A
  fresh scaffold with that line appended builds against the shim, and fails
  ("cp: …/wasm/camera.js: No such file or directory") with the file moved
  away. `TestNewScaffoldsAnAppThatBuildsAndPasses` now asserts that a new
  scaffold neither copies nor loads it. run.sh (the site-page boot included)
  and `go test ./...` passed. The item as it stood:
  **`wasm/camera.js` is dead code.** Its `GrMobCameraView` class was never
  instantiated by the runtime, and the live viewfinder now lives in
  grmob-runtime.js's camera section. It is still loaded by both index.html
  files, copied by `build.sh.tmpl`, ignored by `dot-gitignore`, listed in
  `cmd/grmob/new_test.go` and named in `docs/platforms/wasm.md`. Remove it
  from all of them, or keep it as an empty shim if older generated apps'
  pages must keep loading it.

- **N-183** · raised `2026-1204-1355-camera-takephoto-and-live-viewfinder` · value low
  · closed 2026-12-08, `2026-1208-0055-n181-n180-n183-image-fit-compose-dp-camera-unavailable` — Permissions.swift
  asks `hasCamera` (a default video device) before AVFoundation. With no
  camera, the check answers "unavailable", and so does the request, without
  calling requestAccess. On the iOS 26.5 simulator (iPhone 17 Pro), a
  temporary probe in lesson 1.1 (reverted) ran a Check, reset the record to
  Prompt, then ran a Request. It logged "denied prompt denied" with the old
  file and "unavailable prompt unavailable" with the new one. permission.Camera's
  doc names the case. Pinned by `TestIOSCameraWithNoDeviceIsUnavailable`
  (three misses against the old file). ios/verify and `go test ./...`
  passed. The item as it stood:
  **iOS `permission.Camera` says "denied" on the Simulator.**
  `Permissions.swift` maps `AVCaptureDevice.authorizationStatus(for: .video)`
  alone, and the iOS 26 Simulator (no camera) reads as refused. TakePhoto
  and CameraView were fixed by checking `AVCaptureDevice.default(for: .video)`
  first and answering "unavailable"; the permission package should agree.

- **N-180** · raised `2026-1202-2027-n178-n177-n170-unsized-image-alarm-banner-column-percent-width` · value medium
  · closed 2026-12-08, `2026-1208-0055-n181-n180-n183-image-fit-compose-dp-camera-unavailable` — Compose counts a
  source pixel as one dp. AsyncImage's `transform` swaps a loaded state's
  painter for `GrMobDpPainter`, which reports the bitmap's intrinsic size
  times the density and draws it into whatever size it is given. So the
  unsized measure, the ratio a single stated side uses, ContentScale.None's
  drawn size and Row intrinsics all read dp from that one value. On the
  GrMob_Camera emulator (420 dpi), a temporary probe in lesson 1.1 (reverted)
  drew an unsized 200×100 PNG in a Row at 525×263 px (200×100 dp; N-178 saw
  200×100 px). A Center-mode copy in a 300×150 box drew its bitmap at
  525×263 px, centred (131.5 px each side). Lesson 4.41's Fill pictures drew
  as before. Coil's inexact downsampling keeps a bitmap at least the
  constraint's pixels, so a shrunk decode is still bound by the constraint,
  as on the web. Pinned by `TestComposeMeasuresAnImageInDp` (it fails with
  the transform commented out); android/verify and `go test ./...` passed.
  The item as it stood:
  **Compose draws a downloaded bitmap's own size in physical pixels.** An
  unsized `core.Image` of a 200×100 PNG in a Row drew 200 × 100 px (76 × 38
  dp at 420 dpi) on the emulator, where Chrome drew 200 × 100 CSS px and iOS
  200 × 100 pt (N-178's probe). Coil's painter reports its intrinsic size in
  pixels, and Compose's Image takes that as px. The web and iOS count a
  source pixel as one CSS px or one point, so the same tree draws about 2.6×
  smaller on this phone. `ContentModeCenter` (ContentScale.None) is the same
  case, and so is any natural-size floor Compose reads off the painter. The
  fix is likely a size in dp taken from the bitmap's pixels, through
  `Modifier.size` or a painter wrapper, wherever no side is stated. It must
  match GrMobMinContent's image floor on iOS (a source pixel to a point).

- **N-181** · raised `2026-1202-2027-n178-n177-n170-unsized-image-alarm-banner-column-percent-width` · value medium
  · closed 2026-12-08, `2026-1208-0055-n181-n180-n183-image-fit-compose-dp-camera-unavailable` — both DOM targets
  draw an absent or unknown mode as Fit. htmlout's `objectFitDecl` falls back
  to `object-fit:contain`; the runtime's new `applyImageFit` writes the
  property from the whole prop map on create and on every update-props patch
  (an Image whose mode was removed by a patch had kept the last one, since a
  key absent from the map never reaches the per-key loop). The table and its
  parsed runtime copy keep "" as "no row". `comps.Avatar` now draws its photo
  with ContentModeFill. Headless Chrome over an htmlout export of a 200×100
  two-colour PNG: a mode-less 120×120 Image letterboxes, and a 120 Avatar is
  cropped to the disc. Pinned by `objectfit_test.mjs` (both mutations, no
  update-path call and no fallback, fail it), the htmlout export and decl
  tests, and `TestAvatarImageBranch`. run.sh and `go test ./...` passed. The
  natives already drew Fill as cropped and rounded (N-123's 64pt cart
  thumbnail). The item as it stood:
  **The web stretches a mode-less Image; core and the natives fit it.**
  `core.Image` documents ContentModeFit as its default, and Compose
  (`ContentScale.Fit`) and iOS (`aspectRatio(.fit)`) draw a mode-less image
  that way. The web runtime's `objectFitFor` and htmlout's `objectFitDecl`
  map an absent mode to "", so the browser's default, `object-fit: fill`,
  applies. That is a stretch whenever the box's ratio is not the bitmap's
  (computed `fill` in Chrome 158, N-178's probe). `comps.Avatar` is the
  case that shows: a mode-less Image at a stated square size, so a
  non-square photo is distorted on the web and letterboxed inside the disc
  on the natives. Map an absent mode to `contain` on both DOM targets. The
  runtime comment says "" is deliberate, so a removed mode falls back,
  and `contain` is that fallback now. Separately, Avatar probably wants
  ContentModeFill (a cropped portrait) on every host.

- **N-185** · raised `2026-1204-1355-camera-takephoto-and-live-viewfinder` · value medium
  · closed 2026-12-05, `2026-1205-1545-onbarcode-host-detectors` — passed. CI
  run 47572686876 on `1868149` (CameraX and ML Kit both in the classpath)
  compiled both Kotlin stages ("OK: com.grmob.runtime and com.grmob.app
  compile") and linted strictly ("OK: Android lint found no errors (0
  errors, 62 warnings, 5 hints)"); neither took the cache-miss skip. The
  item as it stood:
  **CI's Android cache and CameraX.** The app now depends on
  `androidx.camera:camera-{camera2,lifecycle,view}:1.4.2`, and since
  `2026-1205-1545-onbarcode-host-detectors` also
  `com.google.mlkit:barcode-scanning:17.3.0`. Locally an `--offline` build
  failed until one online `installDebug` fetched the runtime classpath. The
  same was true for ML Kit: sources.sh and lint.sh both skipped until one
  online `printVerifyClasspath` / `lintDebug` ran. Check that CI's Android job still compiles and lints
  rather than taking the cache-miss skip (lint.sh's remedy line).

- **N-177** · raised `2026-1202-1548-n174-ios-quiet-containers-button-label` · value low
  · closed 2026-12-02, `2026-1202-2027-n178-n177-n170-unsized-image-alarm-banner-column-percent-width` — confirmed and repaired. A temporary log
  of springboard's "Try it" elements showed the first test's banner,
  "GrMobApp, Try it, Snooze, Stop" (374×88 at the top of the screen), when
  the sweep test began and still 33 s later at its query. An alarm's banner
  waits for Snooze or Stop instead of timing out. The first test now clears
  its banner once seen, and the sweep test clears any leftover before its
  tap and asserts none remains (`clearTryItBanners`: a swipe up, Stop as the
  fallback, bounded). Run as a class on the iOS 26.5 simulator, both pass
  (93 s and 68 s; the sweep test now waits out its window). The item as it
  stood:
  **TutorialAlarmNotifyUITests' relaunch sweep fails when it runs after its
  class-mate.** Run as a class (or in the full suite),
  `testRelaunchSweepsWhatTheDeadProcessScheduled` fails in 34s with "the
  dead process's alarm still rang after a relaunch swept it", on HEAD
  (`3e51b15`) as well as with N-174's fix; run alone it passes on both
  (111–122s). `testAlarmRingsAsANotificationWithTheAppClosed` runs first and
  ends with its own "Try it" banner, and the sweep test's banner query
  (springboard, label CONTAINS "Try it") likely finds that one, not one
  rung by the dead process. Not confirmed: look at springboard's tree when
  the sweep test starts. A repair is to wait for, or clear, any existing
  banner before the sweep test's tap.
- **N-178** · raised `2026-1202-1906-n139-p9-ios-text-measure-memo-image-loader` · value low
  · closed 2026-12-02, `2026-1202-2027-n178-n177-n170-unsized-image-alarm-banner-column-percent-width` — all three hosts stretch it in a Column,
  and the doc was what disagreed. A 200×100 PNG (a data: URL) with no Width
  or Height, in 16 px padding, was rendered through each host's runtime.
  - Chrome 158 at 402 px (the web runtime mounting the tree Go's render
    manager produced) and the iOS 26.5 simulator at 402 pt (a throwaway app
    package, deleted) both drew 338 × 169 in a Column and 200 × 100 in a
    Row.
  - The emulator filled the Column too (609.5 × 304.8 dp at 674 dp). In a
    Row it drew 200 × 100 *physical* pixels, 76 × 38 dp: N-180.
  A Column's default stretch (CSS's align-items: stretch, FlexChildren's
  fillWidth) widens the image, and its height follows its ratio.
  GrMobImage's doc now says so, with a diagram ("its own size" is the
  view's answer, not the drawn size), and so does `core.Image`'s, including
  how to keep the own size: a Width, or `core.AlignSelf`. Seen on the way:
  the web gives a mode-less Image no object-fit, so it stretches (N-181).
  `go test` over core, mobile/verify, wasm/verify and htmlout and the Swift
  typecheck passed. The item as it stood:
  **Does an unsized core.Image draw at its own size or at its column's
  width?** On the iOS 26.5 simulator a 200×100 PNG with no Width or Height,
  in a Column with 16 pt padding, drew about 363 × 180 pt, filling the
  column's width and blurred by the upscale. HEAD's runtime drew it the same
  (a throwaway app built both). GrMobImage's doc says the opposite: "an
  unsized image is still exactly its bitmap". The fit arm is
  `resizable()` plus an aspect ratio, which takes the proposal. Chrome may
  agree (an `<img>` stretched across a column flex container), and Compose
  may not. Render the same tree in Chrome and on the emulator, then fix
  whichever side disagrees, or the doc.
- **N-114** · raised `2026-1017-2211-gallery-widget` · value medium
  · closed 2026-12-02, `2026-1202-1951-n114-n179-n153-share-fallback-toast-live-region-grid-sort` — the last two bullets checked. Firefox's
  case, in headless Chrome 158 with `share` and `canShare` deleted from
  Navigator.prototype before any script ran (a scratch CDP probe over the
  tutorial's wasm build, routed to 4.41): a real click on the first card's
  Share answered ok:false, the clipboard held "River valley
  https://picsum.photos/id/1015/900/600", and "Copied to clipboard" showed at
  the window's foot. The same with no clipboard permission granted before
  the click (Chrome grants a page clipboard-write anyway, so Firefox's need
  for the tap's activation is the one thing Chrome cannot stand in for).
  With the API left in, the click wrote nothing while the sheet was
  pending. On the GrMob_Foldable emulator, Share → Messages opened Messages'
  share screen with "River valley" and the link on two lines of one
  compose field (backed out unsent). Found on the way: the toast is silent
  to screen readers on the web and iOS (N-179). The item as it stood:
  **`core.Share`, the system share sheet, seen on iOS only.** Added
  2026-10-21 (`2026-1021-1132-work-next-list-n110-n109`): `core.Share(text,
  url, done)` sends a "share" system event with an id; each host answers
  `{id, ok}`, where ok means a sheet was shown (a dismissal still counts).
  The web uses `navigator.share` (ok:false without it, when canShare says
  no, or on any rejection except AbortError). Android sends ACTION_SEND
  through `Intent.createChooser` (`Share.kt`). iOS presents a
  UIActivityViewController over the top presented controller, anchored
  centre on iPad (`Share.swift`). `comps.Gallery`'s default Share now calls
  it, and falls back to the clipboard and a toast on ok:false. Checked so
  far: core and Gallery Go tests; share_test.mjs; mobile/verify's spelling
  and dispatch tests; a Kotlin compile (`:app:compileDebugKotlin`) and an
  iOS simulator build. On the iOS 26.5 simulator,
  `TutorialShareSheetUITests` taps 4.41's Share and the sheet comes up,
  with the picsum.photos link preview, Copy and Add to Reading List. Still
  to check:
  - Android: the chooser opening from 4.41 on the emulator or the Fold6,
    and the text and link arriving joined in a messenger;
    the chooser half done 2026-11-14 on the API 36 emulator. The card's
    Share opened `com.android.intentresolver` as "Sharing text", previewing
    "River valley" and the picsum link together. No messenger was tried;
    the emulator has none signed in.
  - the web in a phone browser (Chrome on Android, Safari on iOS), where
    the tap's user activation must reach `navigator.share` through the
    wasm callback. Done 2026-12-02 with the tutorial's wasm build served
    from the Mac and routed to 4.41: in Chrome 156 on the GrMob_Foldable
    emulator (`adb reverse`, a real tap) Share opened the system chooser as
    "Sharing text", "High peaks https://picsum.photos/id/1018/900/600"; in
    Safari on the iOS 26.5 simulator (a temporary XCUITest driving
    `com.apple.mobilesafari`, deleted) it opened the share sheet with the
    picsum.photos preview, Copy and Add to Reading List;
  - a desktop browser without the Web Share API (Firefox) falling back to
    the clipboard toast. Firefox is not installed on this Mac;
  - the iPad popover anchor. Done 2026-12-02: `TutorialShareSheetUITests`
    on the iPad Pro 11-inch (M5) simulator passes, and the sheet is a
    popover in the middle of the window with no arrow, as Share.swift
    anchors it (core.Share does not say which control asked). No exception.
- **N-174** · raised `2026-1202-1145-n171-ios-accessibility-hidden-outer-false` · value medium
  · closed 2026-12-02, `2026-1202-1548-n174-ios-quiet-containers-button-label` — the quiet-containers
  patch landed, plus a fix for the hit point it broke. A Row, Column, Card,
  Box or ZStack with no label, hint, role, selection, current state, value
  or tap (`grMobStatesNoSemantics`) states neither GrMobHidden's nor
  grMobRole's modifier on iOS 18+. Its hiding reaches the elements below
  through `\.grMobAccessibilityHidden`, and every other node states
  `accessibilityHidden(true, isEnabled: hidden || inherited)`. Quietness
  reads no hidden flag (N-106); iOS 17's arm is unchanged (N-175). The lost
  hit point: XCTest's own hit test (`XCAXClient_iOS
  hitTestElement:withPoint:error:`, which asks the app's accessibility
  runtime, not SwiftUI's view hit testing) answered at Show picture with a
  "⟲" Text. In plain SwiftUI a Button that has been hidden and shown, by its
  own modifier or an ancestor's, exposes its label Text as an element of its
  own, and the quiet face now left the hiding to the Button. Of every
  arrangement tried, only the label stating the same `accessibilityHidden(true,
  isEnabled:)` kept the Button one element: `GrMobControlLabelHidden`, inside
  GrMobButton's label (Menu items and the Toggles have no label Text). On the
  iPhone 17 Pro simulator (iOS 26.5) both XCTExpectFailure pins reported
  "none recorded" and are plain assertions now (the Gallery's current card
  no wider than its picture, the StockTicker tape one copy's width), and
  `testTheTurnFlipShowsOneFaceAtATime` passes. Two tests measured through
  the old fold and were rewritten. NativeFloors' lesson 1.4 row read each
  unlabelled box off its letter, whose frame had been the whole box's (A is
  12pt now); it now derives the box from the letter (demoBox's fixed
  padding, the centred letter). DevicePass' 4.25 read today's numeral as a
  StaticText child of its cell, and a cell now lists no children (no
  numeral, no dot Other); it now compares today's cell with the 12th's
  inside the band, both painted to their edges (44×43.3pt). Those cells also
  report Disabled on the cell itself now, where HEAD marked only their
  children. Full UI suite on the fix: every tutorial test passed but those
  two (before the rewrite) and AlarmNotify's relaunch sweep, which fails the
  same way on HEAD when run after its class-mate (N-177). The six affected
  suites (48 tests), ios/verify (Release included) and `go test ./...`
  passed. Pinned by `TestAQuietContainerStatesNoAccessibilityModifier` and
  `TestAButtonsLabelHidesInStepWithTheButton`. VoiceOver itself was not
  heard (the simulator cannot run it); the frame and hit test measured are
  the ones it reads. The item as it stood:
  **On iOS a labelled element beside hidden text reports a frame that takes
  the text in.** With AccessibilityHidden working (N-171), StockTicker's
  gliding tape group spans both copies (2194pt in XCUITest for 1085pt of
  quotes) and the Gallery's current card spans the off-stage cards (724pt on
  a 354pt stage, UIKit's `accessibilityFrame` too), which is where
  VoiceOver draws its focus ring. What is read is right. Narrowed in a
  scratch app over a copy of the runtime: hidden Text merges into the
  adjacent labelled element (a group or a single labelled cell, before or
  after it); hidden boxes with no text do not; a plain `if hidden` branch
  merges the same, so it is not `isEnabled:`; dropping the box styling, the
  text styling or RenderNode's wrappers did not stop it; removing GrMobLoop's
  TimelineView fixed the Gallery card only. No plain SwiftUI arrangement
  tried (HStack, a custom Layout, ForEach in a Layout, TimelineView)
  reproduces it.
  - Explained 2026-12-02 (`/work-next-list`), in plain SwiftUI on the iOS
    26.5 simulator, read through UIKit's accessibilityFrame. SwiftUI folds a
    view that is not an accessibility element, and states any accessibility
    modifier, into its one visible element when it has exactly one, and
    that element's frame becomes the union of the whole view, hidden Text
    and Images included. An HStack of an 80pt labelled cell and a hidden
    Text: stating nothing, the cell is 31pt (its text); with
    `accessibilityAddTraits([])` or `accessibilityHidden(true, isEnabled:
    false)`, 117pt; with a second visible cell, no fold. Nothing on the hidden
    side stops it. Every GrMob node states both of those modifiers
    (GrMobHidden, grMobRole) whatever it has to say. Bisected in a runtime
    copy: only the parent's own modifiers matter, and dropping both fixes it.
  - A candidate fix is in `ai_docs/plans/n174-quiet-containers.patch` (applies
    to `e6fce5c`'s runtime). A Row, Column, Card, Box or ZStack with no label,
    hint, role, selection, current state, value or tap is "quiet" and states
    neither modifier. Its hiding reaches the elements below through
    `\.grMobAccessibilityHidden`, and every other node states
    `accessibilityHidden(true, isEnabled: hidden || inherited)`. Quietness
    reads no hidden flag, so N-106's identity holds. iOS 17's arm is
    unchanged. With it, a walk of UIKit's accessibility containers over the
    old probe tree had the same members in the same order as HEAD, and only
    folded frames changed: the Gallery card 724 → 354, StockTicker-like
    groups 279 → 160. The shut Drawer test still passed, and ios/verify,
    including the Release build, passed.
  - Not landed. With it, XCUITest finds no hit point (`{-1, -1}`) for the back
    face's Show picture after a live Turn flip
    (`testTheTurnFlipShowsOneFaceAtATime` fails every run, passes on HEAD).
    Inside the app nothing differs from HEAD. The button's object is stable,
    its frame, activation point and `_accessibilityVisibleFrame` are the
    same, and both `accessibilityHitTest(_:event:)` and the window's
    `_accessibilityHitTest:withEvent:` at its centre return it. XCUITest's
    tree differs only in shape: the Button gains a StaticText "⟲" child,
    Details rows become StaticText, and empty 0×0 Others go. Bisected: the
    inherited arm is the trigger (the turned-away front's leaves hiding
    themselves rather than the face container). A static Turn-flipped Gallery
    in the probe app is hittable both ways. Whether VoiceOver's touch
    exploration is affected is the open question, and the simulator cannot
    run VoiceOver.
  - Pinned meanwhile with XCTExpectFailure:
    `TutorialHiddenSubtreeUITests.testTheCurrentCardsFrameTakesInTheHiddenCards`
    (card 734pt against its 426pt picture) and the frame check in
    `TutorialStockTickerUITests`' glide test (2194pt against about 1080pt of
    quotes). A fix shows as "Expected failure … but none recorded".
  Next: find what XCUITest's hit-point computation reads that the app's hit
  tests do not (an AX-server-side query, perhaps from a scratch XCUITest that
  logs the snapshot's attributes for Show picture on both runtimes), or try
  hiding a quiet container's leaves only when the container is a face that
  turns. VoiceOver on a device would settle the real question.
- **N-176** · raised `2026-1202-1346-n066-n174-n002-numberpad-corner-swiftui-fold-talkback-compose` · value low
  · closed 2026-12-02, `2026-1202-1425-n176-n153-n139-p6b-traversal-group-food-cell-shared-climb` — a labelled container
  is a traversal group on Compose (`isTraversalGroup` in GrMobStyle.kt's
  boxModifier semantics). Heard on the emulator, TalkBack next-item over a
  fresh install: "0 of 5, Your rating", then "1 of 5" … "5 of 5". The same
  walks of 4.13 and 4.17 matched this session's earlier ones line for line,
  and 4.37's grid read as before (row 2's Category still skipped: N-153 is
  not this). Pinned by `TestALabelledContainerIsATraversalGroupOnCompose`;
  android/verify and mobile/verify passed. The item as it stood:
  **TalkBack reads the interactive Rating's group line between its first and
  second star.** Lesson 4.15 on the emulator, Alt+Right (2026-12-02): "1 of
  5, Button", then "0 of 5, Your rating", then "2 of 5, Button" … "5 of 5,
  Button". The Stepper beside it reads its group first ("2, Guests", then
  Decrease). The group and its first star probably share a top-left corner,
  and TalkBack orders by position. N-153's skipped cell is another
  reading-order quirk of the same kind. Check the group's bounds against
  star 1's in uiautomator, and whether `traversalIndex` or
  `isTraversalGroup` on the group fixes the order.
  - Bounds checked the same day (uiautomator, TalkBack off, unfolded
    GrMob_Foldable): the group "Your rating" is [123,406][1645,484], and star
    1 "1 of 5" is [123,406][174,484], the same top-left corner. The
    Stepper's group "Guests" ([1232,227][1603,353]) does not share its corner
    with its Decrease button, and reads first. So it is positional ordering
    breaking a tie. `isTraversalGroup` on a labelled group's semantics
    (GrMobStyle.kt's boxModifier) is the first thing to try.
- **N-173** · raised `2026-1202-1024-n129-move-children-keyed-reorder` · value low
  · closed 2026-12-02, `2026-1202-1410-n139-p6a-n173-n170-create-path-styles-key-replace-ios-percent-height` — React's rule: `diff`
  replaces a node whenever its key differs, a key on one side only
  included, so the replace carries the node with its new key. Before, only
  two different non-empty keys did. No host changed: hosts already take a
  key from whole nodes. The cost, written at the check in reconcile/patch.go,
  is a view that toggles core.Keyed on a node in place: that node's host
  state is rebuilt on the pass. Checked by
  `TestDiffAKeyGainedOrLostInPlaceIsAReplace` (both directions, and the root)
  and by N-129's randomised `TestApplyingTheDiffGivesTheNewTree`, which now
  compares keys (`canon` no longer strips them) and fails on the old rule.
  `go test ./...`, ios/verify and android/verify passed. The item as it
  stood:
  **A node that gains or loses a key in place is diffed as if nothing
  changed, so the host keeps its old key.** `diff` replaces a slot only when
  both sides are keyed and the keys differ; keyed on one side and unkeyed on
  the other, under the same type and with nothing moving, it is diffed in
  place, and no patch carries a key, so the host's node keeps the key it had
  (or lacks the one it now has). Found by N-129's randomised check
  (reconcile/move_test.go strips keys from its tree comparison for this
  reason). Hosts read the key: SwiftUI's ForEach id (`viewID`), Compose's
  `key(child.key)`, the web's `data-key` (captureListAnchors). A later pass
  that adds a sibling with the stale key could give a host two children
  with one id. The likely fix is React's rule, any key difference is a
  replace, which changes behaviour for a view that toggles core.Keyed on a
  node in place. Nobody has hit it.
- **N-161** · raised `2026-1201-1054-n024-canvas-text-fallback-host-placed-bar-values` · value low
  · closed 2026-12-02, `2026-1202-1236-n161-static-export-canvas-text-container-units` — the scale half landed
  with no wrapper: the `<svg>` itself is the size container. A canvas
  holding text carries `htmlout.CanvasTextContainment`
  (`container-type:size; contain-intrinsic-size:300px 150px`) on both web
  targets, and the export writes `--grmob-canvas-ix/-iy` as container-unit
  expressions (`calc(vw / tan(atan2(100cqw, 1px)))`, the larger of the two
  axes when fitted), which the browser resolves at the `<text>`. The
  runtime writes the containment while a canvas holds text and keeps its
  measured numbers. Asked (export only, both targets, or decline), the user
  chose both targets, so the two web layouts stay alike. The cost: size
  containment makes the `<svg>`'s automatic flex minimum 0, so a squeezed
  text canvas now shrinks where it overflowed (300 → 241 beside a label in
  a 300px Row; 150 → 70 tall in a 100px Column). Shrink-to-fit parents are
  unchanged thanks to `contain-intrinsic-size` (checked at four ratios).
  comps.BarChart's plot and the tutorial's week chart lay out the same.
  **Declined:** the inside-the-bar place in a static export, since it needs
  the label's width and CSS cannot measure text. Pinned by browser check 26
  (fails on the old export: labels about 146 × 42 against 42.69 × 14; and
  without `contain-intrinsic-size`: the placed canvas is 0 × 0),
  `canvas_test.mjs`'s containment parity, and htmlout's chassis test. Seen
  in Chrome only. The item as it stood:
  **A static htmlout export draws horizontal bar values at the drawing's
  scale, and always past the tip.** Since N-024 they are `core.CanvasText`,
  and a static export has no script to set `--grmob-canvas-ix/-iy` or to
  measure. Its glyphs stretch with the 100-unit viewBox (about 2× wide on a
  phone-width plot), and a label that would fall back inside its bar is
  drawn past the tip and cut by the clip. This was already true of every
  canvas text (N-007). Bar values are the first comps widget to draw one.
  The live runtime is unaffected. A CSS-only counter-scale needs the
  `<svg>`'s width as a number, which a container query unit could give
  inside a wrapper element. That wrapper would change the DOM both web
  targets share.
- **N-171** · raised `2026-1202-0231-n113-scale-rotatey-backface-gallery-turn` · value medium
  · closed 2026-12-02, `2026-1202-1145-n171-ios-accessibility-hidden-outer-false` — not the Gallery's: AccessibilityHidden hid
  nothing on iOS at all since N-106 (2026-10-10). SwiftUI settles
  `accessibilityHidden` by the OUTERMOST value stated, so every shown node's
  `accessibilityHidden(false)` (the root's first) re-exposed every hidden
  subtree below it; measured in a plain SwiftUI app (outer `false` over inner
  `true`: found; `accessibilityHidden(true, isEnabled: false)` outside: not
  found). Fixed by `GrMobHidden` (GrMobStyle.swift): iOS 18+ takes
  `accessibilityHidden(true, isEnabled: hidden)`, which states nothing when
  shown and keeps N-106's identity; iOS 17 keeps the old form (N-175).
  Before the fix a walk of UIKit's accessibility containers (what VoiceOver
  navigates), in a scratch app rendering a Go tree through a copy of the
  runtime, read a flipped card's back and then its front's title,
  description and picture, under the crossfade and the turn, plus the
  off-stage cards and the tap zones; after it, the back alone. XCUITest
  cannot show this for the Gallery: it lists every view under a labelled
  (`accessibilityElement(children:)`) container, hidden or not, so the
  front's picture is found with or without the fix. Web and TalkBack were
  never affected: Chrome's AX tree (CDP, lesson 4.41) drops the front
  picture on Details and never shows an off-stage card; the emulator's
  uiautomator tree shows the back alone under the crossfade and the turn.
  Pinned by `TutorialHiddenSubtreeUITests` (a shut and an open Drawer; fails
  on the old modifier with "a shut drawer's ✕ is in the accessibility
  tree") and `TestAShownNodeStatesNothingAboutHiding`. The fix took the
  StockTicker's hidden copy out of the tree, so its glide tests now take
  their width from the quotes (N-174). Found on the way: N-174, N-175. The
  item as it stood:
  **On iOS a flipped Gallery card's front picture is still in the
  accessibility tree.** The hidden face carries `AccessibilityHidden` and
  `Inert` (facePose), yet XCUITest still finds the front's image by its Alt
  after Details flips the card, under the default crossfade and under the
  new turn alike (a probe in TutorialGallerySwipeUITests, 2026-12-02,
  removed after). So VoiceOver may read the picture's description over the
  back. Unchecked: whether a hidden container's labelled Image is re-exposed
  by its own accessibility modifiers in Renderer.swift, and whether the web
  and TalkBack hide it (the Go tree does).
- **N-129** · raised `2026-1031-2336-n121-stock-ticker-natives` · value low
  · closed 2026-12-02, `2026-1202-1024-n129-move-children-keyed-reorder` — the reconciler has a
  move patch, and node IDs were not needed. `move-children` targets the
  parent and carries its whole new child list as `reconcile.Slot`s, a bare
  number (keep the child now at that index) or a node object (build it
  there); a child no slot names is removed. One patch for the whole list
  means no path ever names a list half rearranged, and every later patch
  inside the children uses the new index. `arrangeByKey` takes it only when
  a key present on both sides changed index, so every pass without a reorder
  emits exactly what it did; it declines on a repeated key or a nil slot.
  Unkeyed children pair off in order (a heading and a footer around a moved
  list stay themselves), a pair whose type changed is built anew. No cost
  to an unchanged diff (one key compare per child, no allocation;
  `BenchmarkDiffRotated` added). Hosts: GrMobPatches.kt and TreeStore.swift
  check the slots whole and assign the list in one step; the web runtime
  keeps the elements, moves only those outside the longest increasing run
  (a ticker step moves one), uses `Node.moveBefore` where present and puts
  focus back where not, renames each moved subtree's `data-node-path`, and
  re-syncs the TabViews and Canvases whose ids derive from a path. Found on
  the way and fixed: `canBeTabPanel` accepted only the present slot's panel
  id, so a page moved inside a TabView lost its wiring for a sync, and a
  page of a moved TabView for good (`mintedPanelId`). Measured: in headless
  Chrome 152 on lesson 4.42, paused, Step kept all five quote elements and
  focus on the moving quote, with no blur; with `moveBefore` deleted, focus
  was still kept, and with the refocus also disabled it went to the body. On
  the GrMob_Foldable emulator the ticking tape rotates with no drift in
  logcat. Pinned by reconcile/move_test.go (exact patches, and 4,000
  randomised passes applied as a host applies them, every keyed item kept as
  itself), the structural transcript (a move step every host replays:
  android/verify, ios/verify, and now wasm/verify's move_test.mjs, compared
  after every step), `TestStockTickerStepIsAMoveOfEveryQuote`, and
  move_test.mjs's identity, focus, chrome and bad-slot cases. Found on the
  way: N-173. The StockTicker doc, `docs/components.md` and lesson 4.42 now
  say a step moves the quotes on screen. The item as it stood:
  **The reconciler has no move patch, so a keyed reorder is a replace of
  every slot whose key changed.** `reconcile/doc.go` says so ("What it does
  not do yet"); identity-based node IDs are named as the prerequisite.
  Found by N-121's "a step arrives as moves" check: on the web, after a
  Step of `comps.StockTicker` with the interval paused, none of the five
  quote elements was reused (a scratch CDP probe compared element identity
  before and after). The widget's doc, lesson 4.42 and `docs/components.md`
  claimed a step reorders the nodes on screen; all three now say a step
  never patches one quote's figures into another's slot and name the
  replace. Visually identical on every target. The cost is transient native
  state: on the web, focus on a quote would go with its element at each
  step; Compose's `key(child.key)` in RowChildren keeps the keyed
  composable, so TalkBack re-read a focused quote's new price at a tick
  without losing it (2026-10-31, emulator). Low until a consumer needs a
  reorder to keep focus or a scroll offset.

- **N-113** · raised `2026-1017-2211-gallery-widget` · value low
  · closed 2026-12-02, `2026-1202-0231-n113-scale-rotatey-backface-gallery-turn` — core has three new paint transforms on all four
  targets: `core.Scale` (uniform, its zero stored as `core.ScaleNone`, -1,
  Opacity's sentinel rule), `core.RotateY` (a turn about the vertical centre
  line through a fixed `core.TurnPerspective` of 1000, leading-relative) and
  `core.BackfaceHidden` (not drawn while its own angle's cosine is
  negative). They are in core/turn.go, with one composition order for every
  target: translate, spin, turn, reflection, rotate, scale. The web writes
  them in the `transform` list (`htmlout.TurnTransform`, the runtime's
  TURN_HEAD) plus `backface-visibility`. A BackfaceHidden node writes its turn
  even at zero, so a turn to or from 0 keeps one perspective instead of
  interpolating against `none`. Compose uses `Modifier.scale` and a TurnNode
  layer (rotationY, `cameraDistance = 1000 × density / 72`, since the
  layer's distance is in Skia inches, read from the 1.10 bytecode; alpha 0
  while turned away). `animatedStyle` now eases Rotate, RotateY and Scale;
  Rotate used to snap on Compose. SwiftUI uses `GrMobTurn`, a GeometryEffect
  building CSS's matrix by hand inside GrMobMotion. Measured: a 200 × 100
  probe at 40° drew 281/247 px edges and a 404 px width on the emulator,
  CSS's 280.5/246.6/403.8 at density 2.625, mirrored under `ar`.
  ImageRenderer gave the same 106/94 pt on macOS, and found that SwiftUI
  draws a singular projection as the identity, so the vanish is a 1e-6
  factor. `ios/verify/turn.swift` holds the matrix, the RTL direction and
  the vanish (break-tested). The consumer is `comps.GalleryFlipTurn`: each
  face in its own turning layer with a whole frame, so corners and shadow
  turn too; lesson 4.41 has a "Turn" segment. Seen mid-turn in headless
  Chrome (transitions frozen via `getAnimations()`) and on the emulator at
  animator scale 30, and the three end states on the iOS simulator
  (`testTheTurnFlipShowsOneFaceAtATime`). At the turn's widest the near edge
  is clipped by the stage for a few frames. Pinch is not done: raised as
  N-172. Found on the way: N-171. Pinned by core, htmlout, wasm/verify
  (rotate_test.mjs, totality, scale_test.go, jstable),
  mobile/verify/turn_test.go and comps. The item as it stood:
  **core's paint transforms stop at Rotate and Translate.** A 3-D card flip
  needs rotation about the vertical axis with perspective, and a real zoom
  needs a scale transform (plus pinch). `comps.Gallery` uses a crossfade or a
  rise for the flip, and a taller stage or a Lightbox for the zoom. Nobody
  has asked for more than that yet.

- **N-165** · raised `2026-1201-1928-n164-border-under-content-natives` · value low
  · closed 2026-12-02, `2026-1202-0121-n162-n163-n165-n170-backglyph-rtl-overflow-floor-ios-percent-height` — the guess was right: the flex layout measures a
  child's base with no main-axis proposal, and "100%" is
  `frame(maxHeight: .infinity)`, which answers with its content's ideal
  height. FlexChildren now treats a Column child's `Height("100%")` as a
  percentage floor of 1, which GrMobFlexSolver.percentFloors resolves
  against the container's definite extent (and leaves at nothing in a
  ScrollView, as CSS's percentage of an indefinite height). On the iPhone 17
  Pro simulator, a temporary probe atop 4.41 (reverted): in a 120 × 60 gray
  Box, an empty red `Box(Width 100%, Height 100%)` drew nothing before and
  fills it after, and one holding "hi" was only the text's height before and
  fills it after, so content did not save the 100% case after all. Only
  "100%", which is a fill: other percentages are containerRelativeFrame, a
  fraction of the nearest container (grMobDimension's documented
  approximation), and a `Height("50%")` box drew far past its 60pt parent
  both before and after. A Row's `Width("100%")` is left alone (as a floor it
  could not shrink where CSS's flex base can). 25 UI tests in eight layout
  classes pass, as does ios/verify with the Release build. The item as it
  stood:
  **On iOS a child sized `Width("100%")`/`Height("100%")` with no content
  of its own draws nothing inside a fixed-size Box.** Found by N-164's probe:
  an empty `Box(Background, Width("100%"), Height("100%"))` in a 120×60 Box
  with `Padding(0)` filled the box in headless Chrome and on the emulator,
  and drew nothing on the iPhone 17 Pro simulator, with or without the
  parent's border. A child sized in px drew. `grMobDimension` maps "100%" to
  `frame(maxWidth/maxHeight: .infinity)`; the guess, unchecked, is that
  GrMobFlexLayout sizes the child from its ideal size, which is zero for an
  empty view, where CSS resolves the percentage against the parent's
  definite size. The 100% uses seen in comps (Drawer, Screen) have content
  and are not known to be affected.

- **N-167** · raised `2026-1201-2352-n157-n111-n122-gallery-swipes-ci-lint` · value medium (API decision)
  **Compose: Gallery's in-place zoom draws the card displaced while it
  grows.** Mid-zoom on 4.41 (`animator_duration_scale` 50, uiautomator
  bounds): the gallery's top is at y 902, the card group at 1068 and the
  picture at 1452 of a 1800 bottom, so the stage shows a blank band over a
  strip of the picture's top. The stage, the frame, the image's box and the
  image each carry `r.motion.zoom`, and on Compose each is its own
  `animateContentSize` whose content measures at the target height while its
  own size animates. The way back and the end state are right. SwiftUI is
  unwatched mid-zoom.
  - The web is fine (2026-12-01, headless Chrome at 390px with CDP
    `Animation.setPlaybackRate` 0.05): at stage heights 305, 373 and 430px
    the picture's top stays at the stage's top and the caption at its bottom.
    CSS transitions a declared px height, and a `100%` child follows its
    parent each frame.
  - Why Compose differs: `boxModifier` puts `animateContentSize` on every
    node with a Transition, and it animates any change in the node's
    *measured* size, a parent's included. When the target moves mid-flight
    it restarts the full tween from where it is. So the card layer (100% ×
    100%, the 320ms card Transition) and the frame (a px height, but coerced
    under the layer) each chase the node above them, and core.ZStack centres
    the smaller child, which is the blank band.
  - **The decision**, since it changes what every Compose size animation
    does: (a) animate a node's *declared* sizes, as CSS does. A px Width or
    Height eases its dp value, a percentage follows its parent per frame, and
    a content-driven change (children added, text rewrapped) snaps on
    Compose as it does on the web. Recommended: it is the rule the DOM
    targets already follow, and in comps only Clock, Drawer, Gallery and
    TypingIndicator declare a Transition. (b) A coherent bounds animation
    from a lookahead pass (`LookaheadScope` with `animateBounds`), closer to
    SwiftUI's transaction model, at the cost of an experimental API and a
    scope around every screen. (c) Leave the 240ms glitch.
- **N-163** · raised `2026-1201-1910-n155-rounded-box-clips-nothing-natives-follow-css` · value low
  · closed 2026-12-02, `2026-1202-0121-n162-n163-n165-n170-backglyph-rtl-overflow-floor-ios-percent-height` — both natives' Row floor reads Overflow. Android:
  RowChildren's `scrollContainer` is a Scroll *or* a child whose Overflow is
  not "" or "visible", so rowChildWidth floors it at 0 (a declared MinWidth
  still floors it). iOS: `GrMobMinContent.flexItemWidth` returns 0 for such
  a child and `width(of:)` otherwise, and the Row's GrMobFlexMin reads it.
  The zero is the item's own floor only: a Row holding the box still floors
  at its content, as CSS's min-content contribution does. Seen with a
  temporary probe at the top of 4.41 (reverted, both devices reinstalled
  from HEAD): a 220px Row of "Label" and a box holding
  "Supercalifragilisticexpialidocious". With `Overflow("hidden")` the box
  ends at the row's edge on the emulator, the simulator and in headless
  Chrome (measured: box 76.4 + 175.6 = row 32 + 220), the word wrapping
  inside it on all three. With `Overflow("visible")` it holds open at its
  word and runs past the row on all three. ios/verify (new row-axis checks
  in mincontent.swift, break-tested), mobile/verify (the
  `TestComposeDoesNotFloorAScrollContainerInARow` pin now names the Overflow
  read), android/verify and core pass. Nothing in comps or the tutorial
  puts a non-visible Overflow box directly in a Row, so no screen moves.
  `core.Overflow`'s doc no longer says Android ignores it. The item as it
  stood:
  **Neither native's flex floor reads `Overflow`.** CSS gives a flex item
  whose overflow is not `visible` no automatic minimum (`min-width: auto`
  computes to 0), so a squeezed Row can shrink an `Overflow("hidden")` child
  below its content. iOS honours that only for a height in a column
  (`GrMobMinContent.floorsHeightAtContent`); its width floor and Android's
  (`scrollContainer` is `child.type == "Scroll"` alone) hold such a child at
  its min-content. Found while documenting core.Overflow for N-155; nobody
  has hit it. Matters as soon as an `Overflow("hidden")` box sits in a Row
  that is too narrow for it: comps.StockTicker's tape is one (it pins its
  width, so not today).
- **N-162** · raised `2026-1201-1130-n098-mirrors-rtl-disclosure-chevron` · value low
  · closed 2026-12-02, `2026-1202-0121-n162-n163-n165-n170-backglyph-rtl-overflow-floor-ios-percent-height` — the comps check, the item's second option, chosen
  over a `BackGlyphMirrors` field because a caller who picks an arrow wants it
  to point back. `backGlyphMirrors` gives the back control `core.MirrorsRTL()`
  when its label is one rune from Unicode's arrow and geometric-shape blocks
  (← ⇐ ◂ ➜ ⟵ ⬅ 🠈 and kin), leaving out U+2BFE, the one Bidi_Mirrored
  character among them (Unicode 15.1, checked with Python's
  `unicodedata.mirrored`; Go's unicode package has no such table and the
  module does not take x/text for it). "‹", "<", "«", "❮", letters and words
  are never reflected. `TestAppBarBackGlyphPointsBackUnderRTL` covers each
  case; comps, core and the tutorial pass. The reflection itself is
  MirrorsRTL's, already seen on every host under N-098. The item as it
  stood:
  **An AppBar `BackGlyph` of "←" points the wrong way under RTL.** The
  default "‹" is Bidi_Mirrored and every host's text engine flips it, but
  `BackGlyph`'s doc offers "←" (U+2190, not Bidi_Mirrored) as the usual
  swap, and the field is a string, so a caller cannot add
  `core.MirrorsRTL()` to it. AppBar cannot add it blindly either: on "‹" a
  second reflection turns the flipped glyph back. A `BackGlyphMirrors bool`,
  or a Bidi_Mirrored check in comps, would close it. Nobody has hit it.
- **N-169** · raised `2026-1202-0101-n153-n158-n160-n169-talkback-grid-ios-fast-first-frame-anr` · value medium
  · closed 2026-12-02, `2026-1202-0101-n153-n158-n160-n169-talkback-grid-ios-fast-first-frame-anr` — **A key pressed during a slow cold
  launch raised an ANR on Android.** `holdFirstFrame` cancels the window's
  draws until the first tree lands, and a window that has not drawn has no
  input focus. With the tutorial's first render slowed to 7 s (a temporary
  `time.Sleep`, reverted), Back or Tab 1.5 s into the launch gave "ANR in
  com.grmob.app … Input dispatching timed out (Application does not have a
  focused window)" and the ANR dialog. Touches did not, since they go to the
  starting window. One unprovoked ANR earlier in the run (a first launch
  after install, during a uiautomator dump) fits the same cause. Fixed: the
  hold also ends at `FIRST_FRAME_HOLD_MAX_MS` (4 s, under Android's 5 s
  key-dispatch timeout), after which the window draws and takes focus, so
  a launch slower than that shows a moment of blank instead of an ANR.
  Re-run with the 7 s probe: no ANR for Tab (the app focused) or Back (the
  app closed, as Back does). Normal cold launches still show no blank frame.
  `TestAndroidFirstFrameHoldEndsBeforeTheKeyDispatchTimeout` (mobile/verify)
  pins the deadline in onPreDraw and the cap below 5 s; break-tested.
  android/verify passed with lint.
- **N-160** · raised `2026-1130-1429-n134-process-runtime-off-main-decode-patch-replay` · value low
  · closed 2026-12-02, `2026-1202-0101-n153-n158-n160-n169-talkback-grid-ios-fast-first-frame-anr` — all three driven on GrMob_Foldable (API 36):
  (1) lesson 4.10's "Use my location" with rotation locked, then
  `user_rotation 1` while the system dialog was up, then "Only this time":
  the rotated Activity's readout went to "permission.Location — granted",
  so the answer reached Go through `Permissions.detach` and the new
  Activity's launcher (rotation and the grant put back after). (2) 4.41
  open, Home, `am kill com.grmob.app` (pid gone), then a VIEW intent for
  4.9: a COLD launch in a new process, and Go opened 4.9. (3) `screenrecord`
  of cold launches, frames pulled every 100 ms by a small AVFoundation tool:
  the system splash fades straight into the tree with no empty frame
  between (3.6–3.9 s of splash here). Check (3) also found N-169: with the
  first render slowed to 7 s, one key during the hold raised an ANR. The
  item as it stood:
  **N-134's shell, the paths not driven on the emulator.** Seen there:
  cold launch, deep link then back then rotation (stays put; the old shell
  went back to the link), typing across a rotation (Go's echo matches the
  field), a dark-mode recreation, one render and two `grmob-` threads
  throughout. Not seen: (1) a permission dialog answered after a rotation,
  through `Permissions.detach` and the new Activity's launcher; (2) a
  process killed in the background and restored with a deep link
  (`recreated` is false there, so the link is reported to a fresh Go);
  (3) that a cold launch draws no empty frame before the tree, which
  `holdFirstFrame` is for (capture frames, e.g. `screenrecord`, on a slow
  launch).
- **N-158** · raised `2026-1130-1349-n141-go-tool-grmob-dev-doctor-fast-bind-shell-upgrade` · value low
  · closed 2026-12-02, `2026-1202-0101-n153-n158-n160-n169-talkback-grid-ios-fast-first-frame-anr` — both checks done on the iOS 26.5 simulator (iPhone
  17 Pro, booted). An app from `go run ./cmd/grmob new <scratch> -replace
  <this checkout> -no-build`: `go tool grmob ios -fast -run` copied the
  shell, built gomobile, bound `-target=iossimulator/arm64`, ran xcodebuild
  with `ARCHS=arm64`, installed and launched in 19.6 s, and the screen drew
  "N158app", "Count: 0", − and +. A temporary XCUITest (deleted) on
  `com.example.n158app` tapped +, +, − and read "Count: 1". Then
  `go tool grmob ios -run` rebound with `-target=ios,iossimulator`, built
  without `ARCHS=`, launched in 17.7 s, and the same taps answered again.
  The scratch app was uninstalled after. The item as it stood:
  **`grmob ios -fast -run`, seen on a simulator.** `-fast` binds only
  `iossimulator/<this Mac's arch>` and passes `ARCHS=` to xcodebuild. The
  build linked on an M3 (18 s with a bind, 2 s skipped), but nothing was
  launched. Check: in an app made by `grmob new`, boot a simulator,
  `go tool grmob ios -fast -run`, and see the counter draw and respond. Then
  run `go tool grmob ios -run` without `-fast` and check it rebinds (the
  target changed) and still runs.
- **N-147** · raised 2026-11-13 (split from N-101) · value low
  · closed 2026-12-02, `2026-1202-0033-n139-n147-n149-applyswipe-early-return-discussion-tree` — the item's second route, done. On the iOS 26.5
  simulator a temporary XCUITest (deleted) dumped 4.40's tree. Each header
  row is one StaticText named for the row ("Ben, reply to Ana, 1h", "Chen,
  reply to Ben, 45m", "Ana, 2h"), and "Ben", "Ben" and "1h" are its
  *children* in that tree: the avatar (28 × 28), the name and the time. The
  avatar is AccessibilityHidden in Go, so the subtree is SwiftUI's
  automation view of a combined element, not stops VoiceOver makes. That is
  a `.combine`'s shape and fits the reasoning; the 2026-10-10 reading listed
  the children without their parent. VoiceOver itself is still unheard
  (no device here), which N-002's iOS screen-reader checks carry. The item
  as it stood:
  **VoiceOver on Discussion's header rows.** Android is heard and fixed
  (N-101). On iOS a header row holds no controls, so grMobChildMode gives it
  `.combine`, and its explicit label should replace the children: one stop,
  "Ben, reply to Ana, 1h". That is reasoned, not heard. The simulator has no
  VoiceOver, and the 2026-10-10 XCUITest tree listed "Ben" and "1h" as
  nodes of their own, which does not fit a combine. Hear it on a device, or
  check what that XCUITest tree really showed.
- **N-122** · raised `2026-1020-1933-core-swipe-gesture` · value medium
  · closed 2026-12-02, `2026-1202-0027-n114-n122-n123-n126-phone-browsers-cart-biblestudy-natives` — every check it lists is done. Compose and SwiftUI:
  a swipe from a tap zone steps once and fires no tap, a vertical drag over
  the card scrolls the page (SwiftUI only after N-168), a long press zooms,
  a swipe from a child Button steps and the Button still taps, and a finger
  moving right is the next card under RTL; `TutorialGallerySwipeUITests`
  holds the SwiftUI half. The web: CDP touch emulation, then Chrome on the
  emulator and Safari on the simulator. The record as it stood:
  **`core.OnSwipe` / `OnVerticalSwipe` on the natives and under real touch.**
  Checked so far: the Go tests and the DOM shim's tests. In headless Chrome
  with CDP mouse input, a drag across Gallery's middle zone stepped both ways
  without flipping the card, and a 5px press still flipped it. The Kotlin
  (`GrMobSwipe.kt`) passed kotlinc's type check against the cached Compose
  1.7.6 jars, but not a gradle build: there was no NDK for the gomobile AAR.
  The Swift passed `ios/verify` (typecheck plus whole-module optimisation),
  with no simulator run. Still to check:
  - Compose: a swipe that starts on a clickable tap zone steps and does
    not also tap; a vertical drag over a swipeable card still scrolls the
    page; a long press in the middle zone still zooms: done 2026-12-01 on
    the GrMob_Foldable emulator (`adb input swipe` over 4.41, read from the
    "OnChange saw" readout): a swipe from the middle zone stepped without
    flipping, one from the trailing zone stepped once, a vertical drag over
    the card scrolled the page without stepping, and a long press zoomed;
  - SwiftUI, done the same day on the iOS 26.5 simulator by
    `TutorialGallerySwipeUITests` (new): a swipe from a tap zone steps once
    and fires no tap (the tap child does fail once the finger travels); a
    swipe that starts on the back face's ⟲ Button steps, and the Button
    still takes a plain tap; a long press zooms. **A vertical drag that
    starts on the stage did not scroll the page** (0pt, against 90pt for
    the same drag on the prose); with GrMobSwipe's DragGesture switched off
    it scrolled. Raised and fixed as N-168 (a UIKit pan that recognizes
    simultaneously, on iOS 18 and later); the test now passes;
  - RTL on both natives: done the same day: a finger moving right is
    the next card on the emulator (per-app Arabic) and on the simulator
    (forced RTL), so iOS's global-space reading is physical;
  - the web under real touch. Done in emulation the same day: headless
    Chrome at 390 × 844, `mobile` and touch emulation on, CDP
    `Input.dispatchTouchEvent` drags over 4.41 (a scratch probe). In LTR
    and RTL a horizontal swipe steps the right way, once, and a vertical
    drag on the stage scrolls the page as far as one on the prose (249 and
    243px), so `touch-action: pan-y pinch-zoom` hands the pan over; a tap
    in the middle still flips. Phone browsers done 2026-12-02 (served from
    the Mac, routed to 4.41): Chrome 156 on the emulator, with `adb input`
    touches, stepped once each way, scrolled the page from a vertical drag
    on the stage (the readout moved from y 1858 to 1294) and flipped on a
    tap; Safari on the iOS 26.5 simulator, driven by a temporary XCUITest,
    stepped both ways and scrolled 110pt from a drag on the stage.
- **N-168** · raised `2026-1201-2352-n157-n111-n122-gallery-swipes-ci-lint` · value medium
  · closed 2026-12-02, `2026-1202-0011-n166-n167-n168-compose-scroll-transition-ios-swipe-scroll` — on iOS 18 and later GrMobSwipe watches the press
  with a UIPanGestureRecognizer (`GrMobSwipePan`, a
  UIGestureRecognizerRepresentable) whose delegate recognizes
  simultaneously with every other recognizer, the ScrollView's pan
  included, and does not cancel touches in view. iOS 17 keeps the
  simultaneous DragGesture, and both hand their travel to one `report`, so
  core's rule cannot drift between them. The pan is attached only to a node
  that claims a swipe (Gallery's stage, CartLine), not as a disabled
  recognizer on every node, at the cost of a rebuild if a claim flips; the
  doc records the trade. `testAVerticalDragOverTheCardScrollsThePage` went
  from an expected failure to "expected failure but none recorded", lost its
  `XCTExpectFailure`, and the whole class passes: swipes still step once
  with no tap, the Button still taps, RTL, long press. ios/verify passed,
  the Release build for the simulator succeeded, and TutorialScrollUITests
  and TutorialShareSheetUITests still pass.
- **N-166** · raised `2026-1201-2352-n157-n111-n122-gallery-swipes-ci-lint` · value medium
  · closed 2026-12-01, `2026-1202-0011-n166-n167-n168-compose-scroll-transition-ios-swipe-scroll` — `GrMobScroll` (both arms), `GrMobGrowStrip`, the
  Image, CameraView and unknown-node arms, `GrMobTabView` and the rich text
  editor now build their boxes from `animatedStyle(node.style)`, as every
  container composable did; `animatedStyle` is `internal` so GrMobRichText.kt
  can reach it. Seen on the GrMob_Foldable emulator at
  `animator_duration_scale` 10: 4.41's Rise flip slides the back up over the
  picture and back down, cut by the frame's Overflow on the way out, where it
  snapped before. `TestComposeBoxesReadTheAnimatedStyle` (mobile/verify)
  forbids a box built from the raw `node.style` and pins each arm
  (break-tested on the Scroll). Buttons, text fields and the code editor
  still read the raw style, which their doc records; none has been asked to
  fade or move. android/verify passed, lint included.
- **N-157** · raised `2026-1130-1223-ci-check-ios-runner-not-acquired-lint-never-runs-in-ci` · value medium
  · closed 2026-12-01, `2026-1201-2352-n157-n111-n122-gallery-swipes-ci-lint` — seen in CI. Run 46787604462 (`4798870`,
  2026-12-02 UTC), job "Android AAR and Compose renderer": the "Run
  android/verify against the built AAR" step, under `GRMOB_VERIFY_STRICT=1`,
  printed `OK: Android lint found no errors (0 errors, 60 warnings, 4 hints)`
  and no SKIP (the one SKIP in the job is `sources.sh`'s com.grmob.app, which
  runs before the AAR exists, as designed). The drill printed `OK: all three
  of android/verify's gradle-cache skips name a command that clears them`.
  The job was green.
- **N-159** · raised `2026-1130-1429-n134-process-runtime-off-main-decode-patch-replay` · value medium
  · closed 2026-12-01, `2026-1201-2310-n159-ios-verify-structural-replay` — `ios/verify/gen.go` writes
  `transcriptfixture.Structural` (initial, steps, after, final) beside the
  recording, refusing a transcript without one tree per step. `main.swift`'s
  `checkStructural` replays it through `TreeStore.swift`, compares Go's tree
  after every step, stops at the first divergent step, and fails on any
  drift; `checkAdd` holds the `add` arm by hand, as Android does. `diff` now
  reads an absent style as `GrMobStyle.parse([:])`, the `{}` wireStyle sends
  for a lost style (Android's PlainCodec makes the same equation).
  Break-tested on copies of TreeStore.swift: add-child a slot off fails at
  step 0, a no-op replace and remove-child a slot early at step 1, and
  dropping the style equation at step 2. A final-only comparison passed the
  early remove-child (and checkResync), which is why the comparison runs
  every step.
- **N-164** · raised `2026-1201-1910-n155-rounded-box-clips-nothing-natives-follow-css` · value low
  · closed 2026-12-01, `2026-1201-1928-n164-border-under-content-natives` — both natives draw a box's border between its
  fill and its content, CSS's paint order. Compose: `borderUnder` (a
  `drawWithCache` / `onDrawBehind` fill of the ring between the outline and
  `insetOutline`) replaces `Modifier.border`. SwiftUI: `GrMobBorderUnder`,
  the same `strokeBorder` as a background of the content inside `GrMobFill`,
  replaces the `grMobBorder` overlay in `grMobBox` (the Button keeps
  `grMobBorder`, since its label never reaches the line). The second half:
  with the border underneath, a bordered box that clips (Overflow not
  visible, or `clipContent`) also cuts its content at the padding edge, the
  outline inset by the width with each radius less the width, as CSS clips
  `overflow` (`PaddingEdgeShape` after the gestures on Compose,
  `GrMobPaddingEdge` on SwiftUI). A box that clips only for Android's
  ripple does not take it. Probe screen seen on the emulator, the simulator
  and headless Chrome, all three agreeing except the tappable case (Android
  cuts at the outer edge, as documented); iOS Release built.
  `mobile/verify/border_under_test.go` pins both natives (break-tested).
- **N-155** · raised `2026-1127-1938-n154-row-child-floor-draws-from-its-slot` · value low (API decision)
  · closed 2026-12-01, `2026-1201-1910-n155-rounded-box-clips-nothing-natives-follow-css` — the natives follow CSS,
  the option chosen by the user over the web clipping too (`overflow: clip`
  on every rounded box) or recording the divergence. A radius rounds a
  box's own fill, border and shadow and clips nothing it holds;
  `Overflow("hidden")` is the one way to ask, and clips to the curve.
  - Compose: `clipsToShape` decides the clip (Overflow not ""/visible,
    `clipContent`, or a tap/long-press); the fill takes the shape
    (`background(it, shape ?: RectangleShape)`); both shadow arms and the
    API < 28 layer pass `clip = false`, since `Modifier.shadow` defaults to
    `clip = elevation > 0` and so cut every shadowed box, square ones too.
  - SwiftUI: `grMobClipsToShape`, the outline and the clip as two shapes,
    and `GrMobFill`. Its rounded arm is a shape view, not
    `background(_:in:)`: that overload also sets the content's container
    shape, and the probe drew a square bar as a pill and a square child with
    round corners until it was replaced.
  - `clipContent`/`clipsContent` on the node types a browser cuts whatever
    their Overflow: Image, CodeEditor, TextGrid on both, and MapView on iOS
    (Android's `mapClip` already did it).
  - Left, recorded in native.md's "A rounded box clips nothing": a tappable
    rounded box still clips on Android (Compose bounds its ripple by the clip
    alone), iOS's composited shadow is cast by overflowing content too, and
    a Button clips its label on both natives.
  - `comps.SearchableSelect`'s list gained `Overflow("hidden")`: a selected
    first or last row's tint showed square corners past the list's in a
    browser. Nothing else in comps, the tutorial's first renders (a scratch
    scan of every lesson) or the example apps leaned on the clip.
  - Seen. Lesson 8.2 on GrMob_Foldable at 360dp (`wm size 945x2208`, put
    back after): "Repair (set B = A)" is drawn whole past the demo panel's
    edge, right in LTR and left under Arabic (per-app locale, cleared
    after), where it was cut at x≈858 and x≈86. 2.2's tappable Card still
    ripples inside its rounded corners. 4.17's list with Canada selected is
    tinted to its corners and cut to the curve. A scratch probe screen
    (deleted) on the emulator, the iPhone 17 Pro simulator and headless
    Chrome: a bar translated past a rounded box runs past on all three; with
    Overflow("hidden") it is cut at the curve; past a square shadowed box it
    runs past (Android cut it before); a rounded Image is round; a dark child
    filling a rounded box shows square corners. iOS Release builds (the
    whole-module compile GrMobBoxModifier exists for).
  - `mobile/verify/corner_clip_test.go` pins both natives and renders the
    web half; six census anchors moved to the new spellings.
- **N-156** · raised `2026-1130-1157-n047-compose-bom-1-10-secure-field-wrapper-gone` · value medium
  · closed 2026-12-01, `2026-1201-1829-n156-radiogroup-hidden-until-shipping-step` — not a bug: the RadioGroup
  was not on the page. 4.16's demo draws it only while the checkout is on
  its Shipping step (`core.If(steps[step.Get()] == "Shipping", …)`), and the
  lesson opens on Account. N-047's walk pressed Tab and never Next, so the
  group never appeared. The cycle it heard is exactly the Account page's
  stops: Back is disabled on the first step, no step is done yet so none is
  tappable, and the Timeline holds no control. 5.9's swatches are always
  drawn, which is why they were reached. Seen on GrMob_Foldable at
  `c836d49`:
  - On Account, TalkBack off, Compose's focus (uiautomator's
    `focused="true"`) cycles ‹ Contents → Copy → Copy → Next → Copy →
    "Advance the order" → ‹ Prev → Next ›, the order N-047 heard.
  - After one tap on Next, TalkBack off: Copy → "Step 1: Account, done" →
    Standard → Express → Back → Next → Copy → "Advance the order" →
    ‹ Prev → Next › → ‹ Contents → Copy. The disabled "Pick up in store"
    is skipped.
  - The same with TalkBack on, stop for stop: "Selected, Standard. 3–5
    days · free, Radio button, 1 of 3, In list, 3 items", then "Not
    selected, Express. Next day · $9, Radio button, 2 of 3", then "Back,
    Button, Out of list". Shift+Tab walks Express → Standard → "Step 1:
    Account, done".
  Two things in the harness, not the app. First, the emulator came up with
  a 2026-09-17 install of the app: it boots the `default_boot` quickboot
  snapshot, saved 2026-11-06, which restores /data. That install predates
  read-only code blocks leaving the Tab order, so Tab stuck in the first
  snippet until the app was rebuilt and reinstalled. Second, one wrap from
  Next › to ‹ Contents was heard as "Copy code" and the next lap said
  "‹ Contents". That is the stray read during a long scroll, already known.
  No code changed.
- **N-099** · raised `2026-0919-1254-fold6-talkback-hid-harness-focus-after-navigation-inert-named-controls` · value low
  · closed 2026-12-01, `2026-1201-1314-n099-ios-inert-keyboard-gate` — the iOS text controls now refuse focus and
  the keyboard under an Inert node. A scratch probe on the iPad simulator
  showed that, with Full Keyboard Access off, Tab reaches only UIKit text
  fields and text views, never a plain SwiftUI Button, and that
  AccessibilityHidden does not stop it. `\.grMobInert` is opened at every
  Inert node by an unconditional `GrMobInertScope` in `RenderNode`, so a flip
  keeps identity. The line field, text area, code buffer and rich-text
  document are `GrMobGatedTextField` / `GrMobGatedTextView`
  (`ios/GrMob/Runtime/GrMobInert.swift`). Each refuses `canBecomeFocused`
  and `canBecomeFirstResponder` while inert, and resigns one runloop turn
  after turning inert. Refusing focus alone leaked through UIKit's
  text-field traversal. Seen in a scratch GrMob app on the iPad simulator:
  with the column inert, Tab went from the field above to the field below,
  and a tap, a typed key and `core.Focus` all missed the inert fields. With
  it off, all of them reached the fields, and a focused field gave up the
  keyboard when Inert turned on. The Full Keyboard Access check went to
  N-004.
- **N-098** · raised `2026-0922-0204-n076-logical-insets-hidden-fill-ios-carry-talkback-sweep` · value medium (API decision)
  · closed 2026-12-01, `2026-1201-1130-n098-mirrors-rtl-disclosure-chevron` — new API, the option the item named, chosen by
  the user over a bidi-mirrored "›" or a Canvas chevron. `core.MirrorsRTL()`
  (`Style.MirrorRTL`, `core/mirror.go`) reflects any node about its own
  centre under a right-to-left layout and is the identity in a left-to-right
  one. Opt-in, one-way under UseStyle. Order, outside in: Translate, Spin,
  the reflection, Rotate, so a chevron turned to point down still points
  down. htmlout and the runtime write it as `scale(var(--grmob-inline, 1), 1)`
  at the head of Rotate's own `transform` list (not the `scale` property,
  which `CanvasMirrorsRTL` owns on the very `<svg>` the style pass writes),
  plus `core.TranslateDirectionCSS`. Compose places a `scaleX = -1` layer
  from a layout node only when its direction is Rtl, between the spin (moved
  above the fixed rotation) and the rotation. SwiftUI applies
  `.flipsForRightToLeftLayoutDirection` between `grMobRotate` and
  `GrMobMotion`. On a Canvas, core turns it into `CanvasMirrorsRTL`.
  `disclosure` mirrors its glyph, and gained `ChevronWidth` for TreeView: a
  20pt glyph box would have carried the reflected "◂" to the column's far
  end, so the column is a start-aligned Box and the glyph keeps its own
  width. Seen: lesson 4.35 under Arabic on the iPhone 17 Pro simulator
  (`testTreeViewUnderArabic`) and the foldable emulator, "◂" on collapsed
  branches at the outer edge, and a tap on the mirrored glyph opened its
  branch. Browser check 21 measures a mirrored Text's glyph moving under
  `dir="rtl"` and a plain one staying put. AppBar's "←" `BackGlyph`: N-162.
- **N-024** · raised `2026-0916-1557-small-fixes-stroke-gradients-bar-values-alarm-groups` · value low
  · closed 2026-12-01, `2026-1201-1054-n024-canvas-text-fallback-host-placed-bar-values` — the host decides now, with the user's choice of API
  (host-decided over a better estimate or a non-goal). `core.CanvasText`
  gained `Gap` (layout units, pushed in the direction the text runs) and
  `Fallback` (`CanvasTextFallback`: a second x, align and fill, plus an
  optional `From`/`To` span it must also fit in). The rule is
  `core.CanvasTextPlacement`: the first place if the text lies inside the
  box, else the fallback if it lies inside the box and the span, else the
  first. Half a layout unit of grace. The verdict is mirror-invariant, so
  the web decides in the unreflected frame. Wire: `gap`, `fallbackAt`,
  `fallbackAlign`, `fallbackFill` and `fallbackSpan`, all flat. Kotlin
  (`canvasTextPlace`), Swift (`grMobCanvasTextPlace`) and the runtime
  (`canvasTextPlace`) restate it. `internal/canvasfixture`'s new text table
  (13 cases, mirrored ones included) holds android/verify, ios/verify and
  canvas_test.mjs to Go. The web measures with `getComputedTextLength`
  after each canvas sync and resize, reading everything before writing
  anything, and draws the fallback from `htmlout.CanvasTextFallbackProps`.
  The gap is a CSS `translate` in the drawing's frame. `comps.BarChart`'s
  horizontal values moved into the canvas (`bandValueShapes`): the first
  place is past the tip, the fallback is inside the bar in `contrastInk`,
  spanned from zero to the tip, and the label is clipped to the plot's
  width. `barValueRoom` and the Text overlay are gone. Seen in headless
  Chrome on lesson 4.20: narrowing the phone from 414 to 300 px moved
  `$1.2k` inside its bar, and widening it moved the label back out. Seen in
  a throwaway app on the foldable emulator and the iPhone 17 Pro simulator,
  LTR and RTL: values outside, inside, negative, and grouped. The two
  devices made different calls on the same data, as their widths require.
  Cost, accepted: canvas text has a fixed size, so on Android these values
  no longer follow the system font size. Static htmlout export: N-161.

- **N-134** · raised `2026-1111-0120-reliability-performance-convenience-plan` · value medium
  · closed 2026-11-30, `2026-1130-1429-n134-process-runtime-off-main-decode-patch-replay` — plan R5, R6, P5 and R9m
  landed. **R5**: `GrMobProcess` builds the bridge, runtime and store once
  per process, with SystemEvents and AppLifecycle; the Activity attaches
  Permissions (released in `onDestroy` now) and AppWindow, and calls
  `setContent`. `setTimeZone` runs once again (N-013). **R6**: the launch
  link is not reported on a recreation in a live process (`savedInstanceState
  != null && GrMobProcess.started`). **P5**: `GrMobJson.kt`, a reader of the
  runtime's own instead of `android.util.JsonReader` (which a plain JVM
  cannot run), decodes every payload once on a `grmob-decode` thread;
  `start()` renders on the events thread, and MainActivity holds the first
  frame until the tree lands. System events go through the same FIFO
  (`runtime.inOrder`). **R9m**: the protocol is `GrMobPatches.kt`, generic
  and import-free; TreeStore is its Compose leaf, and
  `android/verify/Replay.kt` replays the shared transcript
  (`internal/transcriptfixture`, now ios/verify's source too), a structural
  one, a JSON table checked against encoding/json, and N-133's resync. Seen
  on the foldable emulator against the old shell built from HEAD: the old
  one replayed a link on rotation, rendered per recreation and leaked an
  events thread each time; the new one does none of these. Measured: the
  main thread no longer decodes, but decode CPU is not lower and first frame
  is unchanged within noise (figures in `Startup.kt`'s "Since P5"). iOS's
  replay of structure is N-159; unseen device paths are N-160.
- **N-141** · raised `2026-1111-0120-reliability-performance-convenience-plan` · value medium
  · closed 2026-11-30, `2026-1130-1349-n141-go-tool-grmob-dev-doctor-fast-bind-shell-upgrade` — plan C3-C5 landed in `cmd/grmob`. **C3**: `grmob dev`
  runs the dev server from anywhere in the app, after the dev-server and
  host-page checks, so dev.sh is optional (build.sh, the app's own recipe,
  still runs under `sh`). Doctor adds the compileSdk platform (read from the
  app's shell, else go.mod's grmob, else 35: a note when the licences let
  Gradle download it, a blocker when they do not), the licences, a connected
  device and a booted simulator, and inside an app the `go tool grmob` line,
  `go.work`, host-page and shell drift. **C4**: `-fast` binds one ABI (the
  `-install` device's, else arm64), or this Mac's simulator slice with
  `ARCHS` set. A bind is skipped when its inputs match the `.inputs` file
  beside the output: args, Go and x/mobile versions, NDK or Xcode, module
  versions, and file hashes of local packages. `-rebind` forces one. The
  gomobile `go get -tool`/`go build` steps are skipped when current, and
  `-install` settles the device first and takes `-s`. Measured on an M3, a
  scaffolded app, warm: Android 9 s → 5 s (4 s `-fast`, <1 s skipped), iOS
  39 s → 32 s (18 s `-fast`, 2 s skipped). **C5**: `com/grmob/runtime/` and
  `GrMob/Runtime/` are mirrored on every build, so a renamed runtime file no
  longer lingers. The record is the version plus a content hash of the
  app-owned files, and `.grmob-base/` keeps the pristine copy. `grmob upgrade
  [-diff]` applies the three-way rule, using `git merge-file` where both
  sides changed, and rebuilds a missing base from the recorded release.
  `-refresh` deletes what grmob dropped. Checked end to end: install on the
  emulator, a renamed runtime file synced, a clean merge and a marked
  conflict, base rebuilt from v0.8.1. The iOS `-fast` build linked; seeing
  it launch is N-158.
- **N-143** · raised `2026-1111-0120-reliability-performance-convenience-plan` · value low (user's decision)
  · closed 2026-11-30, `2026-1130-1313-n143-d2-session-docs-out-of-the-module-zip` — D2, the user's decision: the session
  record leaves the module zip and everything else in `ai_docs/` stays.
  `ai_docs/claude_sessions/go.mod` makes that directory a module of its
  own, which x/mod/zip leaves out, as it already did for `cmd/docs/`. At
  add25c5 the zip went from 8.78 MB (1450 files) to 6.87 MB (1111). The
  sessions were 21.3% of it; what is left of `ai_docs/` is 4.0%.
  `export-ignore` was never an option: cmd/go sets
  `* -export-subst -export-ignore` before `git archive`.
  `internal/trackedfiles` checks that every tracked session file is out
  and that both skills are in. The saving starts with the next tag.
  **Housekeeping (plan Part D).** ~~`chat` (a 3.9 MB Mach-O at the repo root,
  21% of every module download) and `cmd/docs/docs` (9.6 MB) are tracked:
  untrack, ignore, and add a census check.~~ Publish tag notes as GitHub
  Releases and run apidiff in CI. Dead fields in `core/context.go`. Docs and
  ROADMAP drift (README's 84 lessons, `hooks/doc.go:22`, deep links and
  Packaging listed as planned). Whether `ai_docs/` (19% of the zip) stays in
  the module is the user's decision.
  - D1 landed 2026-11-11 (`2026-1111-1142-n137-d-e-lazy-keys-and-web-teardown`).
    Both binaries are untracked with `git rm --cached` (still on disk) and
    listed in `.gitignore`. Nothing consumed them: the docs image builds its
    server from source. The new `internal/trackedfiles` test fails on any
    tracked compiled program, by content (ELF, Mach-O in both byte orders,
    PE; not the fat header, which a Java class file shares). It named
    exactly these two before the untrack. History still carries their bytes
    unless rewritten, which is not proposed.
  - One drift line fixed 2026-11-11 (`2026-1111-1851-n140-n144-n138-grmobtest-useasync-shuffle-fake-clocks-p0`):
    `hooks/doc.go`'s dependency table said a dep-less `UseEffect` runs every
    pass (it runs once), and `ai_docs/SKILL.md`'s hooks list said the same;
    both corrected with N-140's UseAsync docs. The rest of D6 (README's 84
    lessons, `docs/index.md`'s five hooks, `build.sh`'s 40%,
    `wasm/index.html`'s 51) and D3, D5, D7 remain.
  - D3, D5, D6 and D7 landed 2026-11-14.
    - D3: `.github/workflows/release.yml` runs on a pushed `v*` tag. It runs
      apidiff (pinned) against the previous tag into the job summary, and
      fails a patch release with incompatible changes. Then it publishes the
      tag's annotation as a GitHub Release (`--notes-from-tag
      --verify-tag`). The apidiff commands were run locally from v0.8.1 to
      HEAD (compatible additions only). The workflow itself first runs on the
      next tag. No release was backfilled for past tags.
    - D5: `Context.idGen`, `children` and `childrenCursor` are gone. Nothing
      wrote them, so the two loops over `children` ran over nil. The
      runtime's unused `const DEBUG` is gone too. `AppConfig.Locale` is
      exported, so it stays, documented as unread.
    - D6: README says 87 lessons, and `wasm/index.html`'s description says
      87. `docs/index.md` names the twenty hooks and links the reference.
      `build.sh`'s saving was re-measured at 3.6% (13.78 MB to 13.28 MB).
    - D7: ROADMAP marks deep links and the `grmob` CLI done, and points
      release outputs at N-142.
    What remains is the user's decision on whether `ai_docs/` stays in the
    module (D2). README's "Upgrading to v0.3.0?" callout was left in place:
    it still helps someone upgrading from before 0.3.
- **N-047** · raised `2026-0918-2203-android-device-pass-fold6-secure-field-weight` · value low
  · closed 2026-11-30, `2026-1130-1157-n047-compose-bom-1-10-secure-field-wrapper-gone` — the precondition was built rather than waited for:
  the Compose BOM is `2025.12.01` (foundation, ui 1.10.0; material3 1.4.0),
  which needs `compileSdk = 35` (targetSdk stays 34; CI installs
  `platforms;android-35`). Later BOMs want compileSdk 37.1. The
  secure-field wrapper is gone: in 1.10.0, `DisableCutCopy` is only a
  `CompositionLocalProvider`, and the cut/copy filter is on the field's own
  modifier, so `BasicSecureTextField` takes `modifier` like the plain field.
  4.27's password field fills its slot beside "Show" pixel for pixel as it
  did with the wrapper. All four checks still fail on 1.10.0 when read in
  its source, so their workarounds stay, and each comment now says so:
  - a field's `isEditable` comes from whether `IsEditable` is present, not
    its value;
  - removing the focused node clears the View's focus (now through
    `FocusInvalidationManager` → `clearOwnerFocus`);
  - `emitFakeNodes` still splits a merged label into a fake child;
  - `setCollectionItemInfo` still overwrites a stated item info under a
    `selectableGroup`. 1.7.6 did the same, so "Compose 1.10" in N-077 was
    the wrong version.
  GrMobFocusAnnouncer's gap and the `Placeable` centring are unchanged too.
  Heard on GrMob_Foldable, the same TalkBack Tab walks on both builds
  (4.18, 4.27, 4.13, 4.15, 4.9, 4.16, 5.9, 1.1) speak the same words. Stars
  read "1 of 5, Button", days "Not selected, Monday, March 2, 2026, Button",
  swatches "blue, Radio button, 1 of 8", Tab works after every cold deep
  link, and 4.18's ☰ and ‹ Prev are announced. uiautomator shows the
  read-only snippet as a scroll view, not an EditText, on both. Screens:
  all 87 lessons, the top and two drags down on each build. Every first
  frame matched except live content (a clock, a counter, a typing dot). The
  same `input swipe` flings further on 1.10, so scrolled frames were lined
  up by their best vertical shift before diffing, and all match except live
  content and 6.8's slider: material3 1.4 puts the thumb on its tick, where
  1.3.1 drew it ~6px short. The census quotes (`composelayout_test.go`,
  pinfixture, native.md) follow 1.10's spelling, with the same arithmetic.
  The BOM lifts lifecycle-process to 2.9.4 and window to 1.5.0, now declared
  at those versions. Lint gives 0 errors but 36 more warnings, all from
  Compose's own Modifier-convention checks. The debug APK grew from 38 to
  57 MB. Raised N-156 (4.16's RadioGroup is not a Tab stop under TalkBack,
  on either build).

- **N-154** · raised N-130's session (2026-11-15) · value low
  · closed 2026-11-27, `2026-1127-1938-n154-row-child-floor-draws-from-its-slot` — `rowChildWidth` reports
  `placeable.width.coerceIn(constraints.minWidth, constraints.maxWidth)` and
  keeps its `placeRelative(0, 0)`, as `pinMainAxis` does since N-130. Seen
  on GrMob_Foldable with `wm size 945x2208` (360dp); at 411dp the floor
  does not bind. Lesson 8.2 before: "Repair (set B = A)" (min-content
  ~217px in a ~51px slot) drawn centred, from x≈643 over "Advance both
  counters" (ends 705) in LTR, and mirrored at 86…302 over it under Arabic.
  After: from its slot, 727 onward in LTR and leftward from 218 under
  Arabic, with no overlap. It is then cut at the demo panel's rounded edge
  where a browser draws past it: N-155. Lesson 1.1's premise was stale: its
  stats row has had `FlexWrap(true)` since `1f37d2f` (2026-09-18), so a stat
  wraps to a new line long before its floor binds; its bounds were
  identical before and after in both directions.
  `TestComposeFloorsARowChildAtItsMinContentWidth` flipped: it requires the
  clamp and `placeRelative`, and refuses the bare
  `maxOf(placeable.width, constraints.minWidth)` (break-tested). Renderer.kt's
  "Reporting" section and native.md's floor paragraphs corrected.
- **N-130** · raised `2026-1031-2336-n121-stock-ticker-natives` · value low
  · closed 2026-11-15 (session doc not yet saved) — `pinMainAxis` reports
  its main axis clamped into the offer and draws with `placeRelative(0, 0)`.
  Compose clamped the old unclamped report anyway (Placeable.width) and
  centred the surplus, so the clamp changes nothing in the Row's arithmetic.
  It only stops the centring: a pinned child among unpinned siblings is
  drawn from its slot's leading edge, overflowing toward the end. Seen on
  the GrMob_Foldable emulator with a scratch app (deleted): a 400dp pin in a
  240dp Row, first and between siblings. START sat at the slot's leading
  edge in LTR and at its right edge under Arabic. The sibling after it
  still follows the slot (offered 0, drawn at the Row's end, over the
  overflow) and not the real width as CSS places it. That part stays,
  documented in Renderer.kt and native.md. `overflowsAtContentWidth` is
  still needed for the glide: a clamped first copy would put the second
  834px into it. `internal/pinfixture`'s transcription sums slots now, so
  `RowMain` is the offer in every case rather than 200/260/300/268/320; its
  header, `pin.swift` (now an equality), the census `why` strings and
  native.md's census prose were corrected. The guard is now
  `TestTheComposePinMeasuresUnboundedAndDrawsFromItsSlot`, which refuses
  the unclamped spelling it used to require. Same shape left in
  `rowChildWidth`: N-154.
- **N-150** · raised `2026-1114-0017-n009-ringing-alarms-alarmkit-full-screen-intent` · value low
  · closed 2026-11-14, `2026-1114-1744-n150-missed-alarm-banner-and-run-summary` — the ringing notification now has a delete intent.
  The system sends it when `setTimeoutAfter` removes the alarm, but not for
  this app's own cancels (Snooze, Stop, Go's takeover) or a tap.
  `Notifications.onRangOut` then posts a silent banner under the same id:
  the title, and "Missed alarm · <body>". It skips a swipe that came before
  ring_for passed (Android 14+ lets ongoing alarms be swiped). Seen on the
  API 36 foldable emulator with a temporary 25s RingFor on 4.19 (reverted).
  "Try it" rang at 17:43:00 on `grmob.alarms`, and at 17:43:25 the shade
  held "Try it / Missed alarm · 5:43 PM" on `grmob`, flags AUTO_CANCEL|SILENT.
  Android lint is clean. core's alarm table says so.
  **An Android alarm that rings out leaves no missed-alarm record.**
  `setTimeoutAfter(ring_for)` removes the notification, so unlike a banner
  nothing stays in the shade. OnRing still hears about it on return. A
  quiet "Missed alarm" banner posted on timeout would restore the record.
- **N-146** · raised 2026-11-13 (N-101's walk) · value medium
  · closed 2026-11-14, `2026-1114-1736-n146-talkback-walks-charts-poll-grid-cart-biblestudy-share` — the premise was the harness's, not
  the app's. TalkBack does read the code block at that stop: the whole
  snippet, as one utterance whose text holds newlines. The harness matched
  `text:…, earcons:` one logcat line at a time, so a multi-line utterance
  matched nothing and looked silent. Checked by reinstalling the unchanged
  build and reading the raw log at the stop. A split of the scroll and text
  semantics was tried first and reverted. The walk script now joins
  `SpeechControllerImpl` lines, and also reads TalkBack's
  `LogUtils: Bad formatting string` lines, where a text holding '%' lands.
  Memory `emulator-talkback-harness` says so.
  **A silent TalkBack stop after a code block's "Copy code".** Walking lesson
  4.40 with Alt+Right on the emulator, the stop after "Copy code. Copies to
  the clipboard, Button" spoke nothing, then "TRY IT" followed. Seen in every
  walk, before and after N-101's change. Likely the code block's own node (a
  scroll container, perhaps) taking focus with no text. Check other lessons
  with a code block, find the node, and give it a name or take it out of
  the walk.
- **N-144** · raised `2026-1111-0120-reliability-performance-convenience-plan` · value medium
  · closed 2026-11-14, `2026-1114-1650-n151-n138-n144-group-echo-pins-one-pass-per-event-generated-style-equal` — CI watched. The Android remedy drill passed in all seven
  runs since R9o (43070809214 through 43649142856). The only two red runs,
  762584b and fdb0a2b, were N-151's stale pins in the Go job, fixed in
  5ba0f27. The split race/census steps and `-shuffle=on` are green on every
  run since. The site's `workflow_run` deploys of f53119e, 5ba0f27 and
  ccae046 succeeded, and the deploy log checks out exactly the `head_sha` CI
  verified (`git checkout --force f53119e…`).
  **Test order, a CI flake, and CI time (plan R9n, R9o, P10).** Repairs to
  tests and CI scripts only. `go test -shuffle` fails on seeds 2 and 3
  (`hooks/location_test.go:48`, `examples/todoapp/app_test.go:128`) through
  process-wide singletons; fix both and add `-shuffle=on` to CI (the reset
  helper comes with N-140). The Android remedy drill failed run 40020908087
  in its cleanup trap after printing its own `OK:`
  (`android/verify/remedy.sh:67`; `ios/verify/remedy.sh:42` has the same
  shape). CI runs the race detector over source-census packages
  (`wasm/verify` 5.7 s plain, 54.9 s under `-race`); timer tests sleep real
  time where `testing/synctest` ran 10 fake seconds in 0.57 ms; the site
  workflow repeats CI's verify.
  - R9o landed 2026-11-11 (`2026-1111-1142-n137-d-e-lazy-keys-and-web-teardown`).
    Under `set -e`, a command that fails in an EXIT trap becomes the
    script's status (shown in sh, bash and dash), and the Android drill's
    `rm -rf` raced the gradle daemon that `sources.sh` leaves writing into
    the drill's `GRADLE_USER_HOME`. Both drills' cleanup now cannot fail:
    Android stops that daemon first (only if one ran) and then removes
    `"${cold:?}"`, with `|| true` on each step. INT and TERM `exit`, so the
    cleanup runs once from EXIT instead of deleting the directory and
    carrying on. `ios/verify/remedy.sh` passed end to end. The Android
    drill was not run here (it fills a cold gradle cache from the network),
    so whether CI stays green is this item's check. R9n and P10 remain.
  - R9n and P10 a–c landed 2026-11-11 (`2026-1111-1851-n140-n144-n138-grmobtest-useasync-shuffle-fake-clocks-p0`),
    and the item moved here from Open: what is left is watching CI.
    - R9n: hooks tests that feed a device or permission record start with
      `freshProcessState` (`grmobtest.Reset` in and out); todoapp's two
      journeys start with `freshApp`. CI runs `-shuffle=on`. The full suite
      passed under eight seeds and once with `-race -shuffle=on`.
    - P10a: the race step covers product packages only; the source
      censuses (`CENSUS_PKGS` in ci.yml) run in their own step without
      `-race` (about 32 s against 127 s over that set, locally).
    - P10b: timer tests run on `grmobtest.WithFakeClock` (synctest plus a
      30 s watchdog): hooks 5.3 s to 0.3 s, the tutorial 9.4 s to 1.6 s.
    - P10c: site.yml deploys on a green CI `workflow_run` of a push to
      master, checking out `head_sha`; a manual dispatch keeps the old gate.
    - P10d (serving a compressed module) is a product change, split out as
      N-145.
    - The R9o check so far: run 43070809214 (2026-11-11, `15f2b4c`) ran
      `android/verify/remedy.sh` and its Android job passed. The flake was
      intermittent, so one green run is not yet the answer.
  Checks left: the Android remedy drill stays green across CI runs; the
  split test steps and `-shuffle=on` run green in CI; the site workflow's
  first `workflow_run` deploy succeeds after CI and publishes the commit CI
  verified.
- **N-138** · raised `2026-1111-0120-reliability-performance-convenience-plan` · value medium
  · closed 2026-11-14, `2026-1114-1650-n151-n138-n144-group-echo-pins-one-pass-per-event-generated-style-equal` — P0–P3 all landed. P3: the callback registry deletes
  unmarked entries in place and `clear`s its marks instead of allocating five
  maps a pass; `BenchmarkManagerNoopPass` at 250 rows is now about 0.58 ms and
  8,314 allocs, from 1.59 ms and 9,501 before P1–P3. Go suite and
  `wasm/verify/run.sh` pass.
  **The engine's per-pass cost (plan P0-P3).** Every event renders the whole
  app twice (20 taps ran the root 40 times), and the diff is 10x slower than
  a generated `Style.Equal` with lazy child paths (975 µs against 97 µs at
  1,001 nodes). First commit the benchmarks and debug-mode pass statistics
  (P0; ROADMAP's "Benchmark diff/patch engine"). Then a generation counter
  so the pump skips a pass the dispatch already rendered, the web host
  dropping its redundant `RenderAgain` and `IsDirty` poll (P1), the
  generated equality (P2), and the registry purging in place (P3).
  - P0 landed 2026-11-11 (`2026-1111-1851-n140-n144-n138-grmobtest-useasync-shuffle-fake-clocks-p0`).
    The benchmarks: `BenchmarkDiffUnchanged` and `BenchmarkDiffOneChange`
    in reconcile (1,001 and 10,001 nodes; 1.06 ms and 1,150 allocs at
    1,001 unchanged on an M3), `BenchmarkManagerNoopPass` and
    `BenchmarkManagerTap` in render (1.40 ms and 1.42 ms at 250 rows, debug
    mode off). P1's pin is `TestATapRendersTheRootTwiceToday` (render): 20
    taps with a listener render the root 40 times; P1 changes its `perTap`
    to 1. Debug mode records a `core.PassStat` per pass (handler, build,
    diff, encode, patches, bytes) in `core.PassStats` (last 512), with
    `core.SetPassLogging` for a line per pass. P1, P2 and P3 remain.
  - P1 landed 2026-11-14. The dirty flag is a generation: a pass reads
    `DirtyGeneration` before it builds and `ClearDirtyThrough` that gen when
    it commits, so a write made during the pass stays dirty. The pump skips
    when `IsDirty` is false under the render lock, and the mount clears too.
    `TriggerRender` calls the handler inline, not on a goroutine. `State.Set`
    of an unchanged built-in scalar requests nothing. The web hosts bind
    `RenderAgain` to `render.Manager.RenderIfDirty`, and the runtime's
    per-frame `IsDirty` poll is gone. Pins: `TestATapRendersTheRootOnce`
    (20 taps, 20 roots), `TestAWriteDuringATapsPassStillGetsItsOwnPass`
    (fails with a plain `ClearDirty`), core's `dirty_test.go`. Go suite and
    `wasm/verify/run.sh` (headless Chrome) pass. P2 and P3 remain.
  - P2 landed 2026-11-14. `core.Style.Equal` is generated
    (`go run ./internal/styleeq/gen`, from core's source, not by reflection,
    so a removed field cannot block its own regeneration). Its test fails on
    a stale file and fuzzes agreement with `reflect.DeepEqual` over 20,000
    pairs. Props compare string, bool, int and float64 without reflection.
    The walk keeps child indices and spells a path only when it emits a
    patch. On an M3: `BenchmarkDiffUnchanged` at 1,001 nodes went from
    1.08 ms and 1,150 allocs to 120 µs and 1; at 10,001, 11.7 ms to 1.27 ms.
    `BenchmarkManagerNoopPass` at 250 rows went from 1.59 ms to about
    0.8 ms. P3 remains.
- **N-151** · raised `2026-1114-0017-n009-ringing-alarms-alarmkit-full-screen-intent` · value medium
  · closed 2026-11-14, `2026-1114-1650-n151-n138-n144-group-echo-pins-one-pass-per-event-generated-style-equal` — `group_echo_test.go` pins the new lines: `ownStop` (its three
  conditions, the gesture names through `valuesOf` since `codeOf` masks string
  literals), the `said`/`says` pair that reads it, and `spokenByLabel`'s folded
  label plus its ", " phrase split. `go test ./mobile/verify` passes.
- **N-009** · raised `2026-0916-1032-clocks-canvas-alarm` · value low
  · closed 2026-11-14, `2026-1114-0017-n009-ringing-alarms-alarmkit-full-screen-intent` — both routes built, opt-in per app; hardware checks split out as N-148.
  - The user chose both platforms, opt-in per app: `"alarms": true` in
    grmob.json keeps `USE_FULL_SCREEN_INTENT` and
    `NSAlarmKitUsageDescription` in the copied shell, and without it both are
    removed (`androidPatches`, `iosPatches`).
  - Go: `core.LocalNotification.Alarm` (snooze, ring_for), which every host
    without the opt-in or the grant posts as the banner. Also
    `core.OnRingingAlarmTap`, `core.AlarmAnswered` and `permission.Alarms`.
    `hooks.UseAlarms` posts every Notify notification as an alarm and takes
    a ringing one over when the app is opened from it.
  - Android: an "Alarms" channel on the alarm stream, FLAG_INSISTENT,
    setTimeoutAfter, Snooze and Stop actions (NotificationActionReceiver),
    and a full-screen intent. MainActivity shows over the lock screen for a
    ringing alarm until Go says it was answered.
  - iOS 26+: AlarmKit (`Alarms.swift`), with ids hashed to UUIDs and every
    call serialized. Snooze uses `.countdown`, which re-rings without a
    widget extension.
  - Seen: the iOS 26.5 simulator, `TutorialAlarmKitUITests` (dialog, alarm
    with Snooze, re-ring after a minute, Stop). The API 36 foldable emulator
    with a swipe keyguard: full-screen launch over the keyguard, takeover
    into the app's ringing screen, Dismiss puts the keyguard back. Unlocked,
    a heads-up with Snooze and Stop; Snooze re-rang a minute later.
- **N-101** · raised `2026-1010-1955-next-list-n043-caret-burst-n091-natives-look-n100-align-self` · value low
  · closed 2026-11-13 (no session doc yet) — heard on Android and fixed; iOS reasoned, split out as N-147.
  - Heard on the API 36 emulator with Google TalkBack, not the Fold6 (it was
    not attached). The HID-keyboard harness works there too: TalkBack's
    next-item shortcut is Alt+Right, the same as a swipe in reading order.
  - Answer: no swipe stops on "Ben" or "1h". Compose merges them into the
    labelled row. But that one stop read them again after the label:
    "Ben, reply to Ana, 1h, Ben, 1h". The echo-drop (LocalGrMobGroupSaid)
    only silenced a Text equal to the *whole* label.
  - Fix, `Renderer.kt` `spokenByLabel`: each ", "-separated phrase of a
    labelled group's label is also "already said", so a Text that is
    exactly one phrase is dropped. Split on ", " so "1,234" stays whole.
    Also, an unlabelled tappable node (combinedClickable merges, so it is
    its own stop) now resets the scope, so its Texts are never silenced by
    an outer label's phrase.
  - Heard after: all six headers once each ("Ana, 2h", "Ben, reply to Ana,
    1h", "Chen, reply to Ben, 45m", "Dev, reply to Ana, 40m" over the deleted
    comment, "Ana, reply to Dev, 30m", "Chen, 20m"). Bodies, Reply, Like and
    the folds are unchanged.
  - Harness note: send the key-down and key-up reports in one write. A
    separate key-up written later let Android's key repeat fire once and
    skipped to the page's end.

- **N-145** · raised `2026-1111-1851-n140-n144-n138-grmobtest-useasync-shuffle-fake-clocks-p0` · value low
  · closed 2026-11-13, `2026-1113-2300-n145-precompressed-wasm-siblings` — `serve` sends precompressed siblings; the site needed nothing.
  - GitHub Pages was checked first (2026-11-13, curl of the live
    `main.wasm`). It gzips `application/wasm` on the fly with
    `Vary: Accept-Encoding` (13,176,265 → 3,131,849 bytes), never offers br,
    and has no sibling negotiation. So `site.yml` sets
    `GRMOB_PRECOMPRESS=0`, and its stage step never copied the siblings.
  - `build.sh` deletes the old `.gz`/`.br`/`.tmp` siblings of `main.wasm`,
    `wasm_exec.js`, `grmob-runtime.js` and `index.html`. It then writes
    `gzip -9 -n` (always) and `brotli -q 9` (when the CLI is on PATH) in
    parallel, each through a `.tmp` and a rename. A cached build grows from
    0.2 s to 1.3 s. Brotli q11 was measured at 2.09 MB but 19.5 s, so q9
    (2.38 MB, 0.85 s) was chosen. `serve -dev` passes
    `GRMOB_PRECOMPRESS=0`, so rebuilds stay fast and no stale copy survives.
  - `serve/encoding.go`: `pickSibling` prefers br, then gzip, and skips a
    sibling older than its original (hand-edited `index.html` or runtime
    JS). `acceptsEncoding` implements RFC 9110 q=0 refusal, `*` and
    `x-gzip`, and treats a malformed weight as not accepted. `serveFile`
    sends `Vary: Accept-Encoding` on every file response, 304s included,
    plus `Content-Encoding`. It keeps the original's Content-Type
    (application/wasm) and Last-Modified, and falls back to the original
    if a sibling read fails.
  - Seen working: curl decodes both codings to `main.wasm`'s exact bytes.
    Headless Chrome 157 boots the tutorial from `serve`. On localhost and
    127.0.0.1 it sent `gzip, deflate, br, zstd` and got br. On the LAN
    address over http it sent `gzip, deflate` and got gzip. Two new tests in
    `serve/main_test.go` each fail when the age check, the q=0 refusal, the
    q parsing or the Vary header is removed.
  - Not done here: the app scaffold's `build.sh` (`grmob new`) makes no
    siblings. That belongs to N-142's `grmob web -dist` (C7), which can
    reuse the same naming, since `serve` already understands it.
- **N-140** · raised `2026-1111-0120-reliability-performance-convenience-plan` · value high
  · closed 2026-11-11, `2026-1111-1851-n140-n144-n138-grmobtest-useasync-shuffle-fake-clocks-p0` — both halves landed.
  - C1 (`5adce9a`): `grmobtest.New(t, App)` returns a Driver over
    render.Manager with `Tree` (a `*core.Node` decoded from the wire),
    `Find`/`FindAll`, `Tap`, `TapWhere`, `Type`, `Toggle`, `HasText` (exact
    Text), `Shows` (any word on screen, never a callback ID), `AwaitText`
    and `NoConcerns` (which also fails with debug mode off). `Reset` runs
    the eleven unexported resets through `internal/testreset` (core,
    keystore and permission register from init; a census test holds every
    `reset…ForTest` to a registration), plus the concern and pass records.
    New resets when it opens the only live Driver and the last close
    resets again, so a host's boot report is sent after New. Migrated: the
    scaffold, counter, signup, social, mobileapp, todoapp and the tutorial
    (its `node` is now `core.Node`). Later (`34cdb34`) `WithFakeClock`:
    synctest plus a real-time watchdog.
  - C2 (`4addc41`): `hooks.UseAsync[T](ctx, fn, deps...)` returns
    `Async{Data, Err, Loading, Reload}`. fn's context is cancelled on a
    deps change, on Reload and on close; a generation check drops any
    superseded answer; a deps change clears Data and Err, and Reload keeps
    Data and clears Err at once; a panic becomes `ErrAsyncPanicked`.
    Mutation-checked on four guarantees. Documented in hooks' package doc,
    state-and-hooks.md, SKILL.md, BibleVerse's doc and the Effects lesson.
- **N-137** · raised `2026-1111-0120-reliability-performance-convenience-plan` · value low
  · closed 2026-11-11, `2026-1111-1142-n137-d-e-lazy-keys-and-web-teardown` — the plan's eleven small
  reliability items (R9 b–l), each landed and pinned on its own; one line
  each below. Sessions: `2026-1111-1116-n137-reliability-letters-b-c-f-through-l`
  (b, c, f–l) and this one (d, e).
  - f landed 2026-11-11: the fire clears `d.timer` when it is still the
    current timer, so `Pending` is false while the call runs and after. A
    fire that lost its race with a newer `Call` leaves that one pending.
    Pinned by two tests in `hooks/debounce_test.go`. The stale-fire test
    holds the debouncer's lock to force the race, and fails on an
    unconditional clear.
  - b landed 2026-11-11: every `mobile` entry point (and `ReportHostEvent`)
    goes through `manager()`. Before `Register`, `RenderInitial` returns a
    one-Text tree saying `mobile.Register was never called`, every other call
    returns `[]`, `SetListener` is a no-op, and the log says it once. The
    plan's `{"error": …}` was not used: hosts refuse that payload (N-133's
    finding), and a tree draws with no host change. Pinned by
    `mobile/unregistered_test.go`, which panics with one entry point
    unguarded. native.md's bridge table says it.
  - c landed 2026-11-11: `renderAll` (every container, Fragment, For,
    Modal, TabView, camera overlays) and `WithTheme`'s loop drop a nil
    child instead of keeping a slot, so Go diffs by the indices every host
    holds. Both natives skipped JSON null while parsing, and the web's
    `renderNode` would have thrown on it. `core.Keyed` over a nil returns nil
    instead of panicking on `n.Key`. The natives' null-skip stays as a
    defence. Pinned by `core/nil_child_test.go`; the old code fails all three
    tests. `go test ./...`, wasm/verify and ios/verify are green.
  - i and j landed 2026-11-11 (`serve/dev.go`). The module root comes from
    `go env GOMOD` (`locateModule`), which names the module containing the
    working directory even under a go.work. `go list -m` printed every
    workspace module, and their joined lines failed the build.sh check.
    `goSources` now skips only `GOMODCACHE` (`watchesPackageDir`, with a
    `filepath.Rel` containment test), so a `replace => ../grmob` checkout is
    watched. Pinned in `serve/dev_test.go` by a real scratch workspace, a
    directory outside any module, and the watch rule's cases. Not run live
    with a browser attached.
  - g, k and l landed 2026-11-11 (`cmd/grmob`).
    - g: `installShell` copies, patches and records in a
      `.<dir>-partial-*` staging directory beside the shell, then renames
      it into place. A refresh merges the staged, already-patched tree over
      the old one (keeping the app's own files) and writes the record last.
      A killed run's staging is cleared by the next one.
    - k: the scaffold's steps moved into `scaffoldApp`. On any failure, or
      a Ctrl-C (caught for the scaffold's length), `removeScaffold` removes
      what the run wrote: the whole directory if the run created it, else
      everything but `.git`. Chosen over the plan's `-force` alternative,
      which would have to decide what to overwrite. A failed first build is
      kept, since the app is complete by then.
    - l: the templates escape the name for each place it lands:
      `[[html .Name]]` in `<title>`, `[[js .Name]]` in the boot error's JS
      string, `[[printf "%q" .Name]]` for app.go's two Go strings. An
      ordinary name renders byte-identically, so `grmob web`'s "differs"
      check stays quiet on existing pages. `validateName` refuses control
      characters (a line break would split app.go's comment and the
      README's heading).
    Pinned by `cmd/grmob/shell_install_test.go` (4) and two tests in
    `new_test.go`. The k and l tests fail with their fix removed. g's tests
    encode the failure the plan names; there was no `installShell` before
    to run them against.
  - h landed 2026-11-11: `GrMob.instantiateWasm(response, importObject)` in
    the runtime, called by all three host pages (the site, the `grmob new`
    template, the shots page). It streams only on exactly `application/wasm`
    and buffers anything else, with no catch-and-retry, so a CompileError or
    LinkError arrives as itself. The test found that engines differ past the
    exact value: the spec ignores case, Node is case-sensitive, and both refuse
    parameters. Pinned by `wasm/verify/instantiate_test.mjs` (real modules
    and Responses), which also shows the old shape reporting the body
    instead of the error. `wasm/verify/run.sh`'s browser pass boots the site
    page through it. wasm.md's host contract says it.
  - d landed 2026-11-11. The premise is confirmed from source: `GrMobList`
    flattens every For group's Fragment into one row list, and Go's
    duplicate-key check reads one sibling list at a time. So two groups
    keyed by the same IDs gave `LazyColumn` a repeated key, and Compose
    throws on that. `grMobLazyKeys` (new, import-free `GrMobLazyKeys.kt`)
    keeps a first occurrence's key as it was, keys a repeat as
    `Pair(key, n)` (Go's `idScope.seen` rule, unable to meet a real key),
    and leaves unkeyed rows positional. Run by android/verify's JVM harness
    (hand-written cases, since Go has no counterpart); returning the raw
    keys fails it. `run.sh` compiles with the Compose plugin and lint is
    clean. The crash itself was not reproduced on a device. SwiftUI's
    list identifies rows by `viewID`, not the Go key, so it has no such
    throw.
  - e landed 2026-11-11: the web runtime keeps a teardown registry
    (`onDetach(el, name, release)`, `disposeDetached` at the outermost exit
    of every mount and batch, releasing each registered element that is no
    longer connected). A map stops its location watch and is removed from
    Leaflet. A list's end/start observer disconnects. A canvas leaves the
    page-long `canvasTextObserver`, which had held every text-drawing canvas
    for good. A map element removed before its creation frame no longer
    retries every frame forever (one frame, then it gives up). `dom.mjs` now
    models `isConnected`, `load.mjs` has an opt-in recording ResizeObserver,
    and the fake Leaflet counts `remove()`. Pinned by
    `wasm/verify/teardown_test.mjs` (7). Six fail with the prune removed;
    with the old retry, the seventh never returns. `wasm/verify/run.sh`
    (browser pass) is green. wasm.md says it.
- **N-136** · raised `2026-1111-0120-reliability-performance-convenience-plan` · value low
  · closed 2026-11-11, `2026-1111-1057-n135-n136-hook-goroutine-panics-and-typed-json` — typed text that is
  valid JSON reaches its handler as typed on the web (plan R8).
  `core.Context.ReceiveEventPayload` now picks the handler by the callback
  ID's kind prefix (`txt_cb_`, `bool_cb_`, `int_cb_`, else void; named once
  as constants that registration also uses) and checks the value against
  it. A text value is never parsed. A value of the wrong type is logged
  ("dropping event for … want a string, got float64") and dropped; before, it
  missed its map silently. A void ID ignores a stray value. No host sent a
  nested envelope, so nothing depended on the unwrap: the web runtime's
  senders (`extractEventPayload`, the code and rich editors, tabs, maps,
  swipes, shape taps) send one plain `{value}` each, and their comments now
  describe routing by the ID.
  - **Pins** (`core/event_test.go`): seven typed values (`{"value":"x"}`,
    `{"value":true}`, `{"value":7}`, `{"value":null}`, a rich document,
    `"quoted"`, `42`) each arrive verbatim. The old `event.go` delivered
    `x` and lost two of the seven. Also: a keyed ID routes by its prefix, a
    void or back ID ignores its value, and mismatches are logged.
    `go test ./...` and `wasm/verify/run.sh` (browser pass) are green. Not
    typed into a live page.
- **N-135** · raised `2026-1111-0120-reliability-performance-convenience-plan` · value medium
  · closed 2026-11-11, `2026-1111-1057-n135-n136-hook-goroutine-panics-and-typed-json` — a panic in a callback a
  hook runs on its own goroutine no longer ends the process (plan R7).
  `core.Safely(where, fn)` (`core/safely.go`, on `core.Guard`) recovers, logs
  as `logRenderPanic` does ("grmob: recovered panic during UseInterval tick:
  …" plus the stack) and, under debug mode, reports `handler-panic` with the
  place in the detail. It wraps `go effect()`, the interval ticker's call,
  the `UseTimeout` and `UseTimeoutWhile` fires, the `Debouncer`'s
  `AfterFunc`, and `UseAlarms`' `OnRing` from its ticker (not in the plan;
  the same shape). `now.go`, which the item named, runs no app code on its
  goroutine, so it has nothing to guard. Each hook still requests the render
  it would have after a normal return. Exported, so app goroutines can use
  it; documented in error-boundaries.md, debug-mode.md's table and
  state-and-hooks.md.
  - **Pins:** `hooks/panic_test.go` (a panicking interval's next tick fires
    and its render is still requested; a panicking effect, timeout,
    timeout-while and debounced call are each recovered and the hook works
    after); `core/safely_test.go`. Mutation-checked: the bare `f()` back in
    the ticker crashes the test binary with "panic: first tick fails".
    Full `go test ./...`, `-race` on core, hooks and render, and the wasm
    build are green.
- **N-133** · raised `2026-1111-0120-reliability-performance-convenience-plan` · value medium
  · closed 2026-11-11, `2026-1111-1035-n133-unencodable-pass-and-resync` — an unencodable pass is
  dropped in Go instead of sent as `{"error":...}`, and every host asks Go
  for its whole tree when its own has drifted (plan R3, R4).
  - **R3** (`render/manager.go`): a pass is encoded before it is committed.
    On failure it is abandoned like a panicking pass (currentTree kept, purge
    skipped, dirty cleared, `[]` returned) and logged with the first
    non-finite number's place (`render/nonfinite.go`: "root/1 (Slider)
    Props.value = NaN"); under debug mode also the new
    `core.ConcernUnencodablePass` (`unencodable-pass`, in
    docs/concepts/debug-mode.md). An unencodable mount stands in the panic
    placeholder, which the first encodable pass replaces. Pinned by
    `render/encode_test.go` (a NaN in a style float and in a prop beside an
    unrelated text change, which arrives with the next good pass; the mount;
    the concern; the push path).
  - **R4**: `render.Manager.Resync` sends currentTree as one replace of
    `root`, delivered like a dispatch (through the listener inside the lock,
    else returned), re-rendering nothing (`render/resync_test.go`). Bridged as
    `mobile.Resync` (stub, both bridges, native.md) and `GrMobWASM.Resync` on
    all three browser hosts (deferred under PushGuard; `webhost.Bindings`).
    Hosts ask once per drift (a path that resolves to nothing, a payload
    that is not a list, a patch that threw) behind a "resync pending" flag a
    root replace clears. The web runtime queues the request through
    dispatchToGo's queue (now of calls), wraps the batch so post-passes run,
    and can answer a root replace with no root on the page. Swift and Kotlin
    TreeStores stopped missing updates silently (`?.props =` was a quiet
    no-op on a miss).
  - **Checked:** resync_test.mjs (each symptom, once per drift, after the
    push, a polling page, a Go without the binding, and a replay that lost a
    batch ends on Go's final tree); the replay suite asserts a faithful
    replay reports no drift; ios/verify's `checkResync` (no false alarm, and a
    node-sized hole asks once and matches Go after the answer; a lost batch or
    patch left nothing dangling on that transcript); a live probe of all 87
    lessons with their buttons pressed (no drift, no Resync); and a live
    induced drift on 2.2 (one Resync, the node back with the new event).
    Android compiles against a rebuilt AAR and `android/verify/run.sh` is
    green, but its drift handling is executed by no test until R9m (noted on
    N-134). Full Go, race, wasm/verify (browser pass) and ios/verify green.
- **N-132** · raised `2026-1111-0120-reliability-performance-convenience-plan` · value medium
  · closed 2026-11-11, `2026-1111-1020-n131-n132-web-push-deadlock-and-dispatch-order` — a
  tap's patches can no longer reach the host after a later pushed pass (plan
  R2). With a listener attached, every `Dispatch*` (and `Dispatch`, the
  host-event path) hands its pass to the listener inside the lock hold
  (`render.Manager.deliverLocked`, sharing the pump's guarded
  `applyLocked`) and returns `[]`; without one it returns the patches as
  before. No host change: both natives apply `[]` as a no-op and their
  listeners already hop to the main thread; their comments,
  `mobile/bridge.go`, `docs/platforms/native.md` and the regenerated API
  pages now say the listener is also called inside a `Trigger*` call.
  - **Pins** (`render/dispatch_order_test.go`): a forced gap (the "host"
    holds the dispatch's return until a goroutine write has been pushed)
    read `[2 1]` before the fix and `[1 2]` after; and 2,000 taps whose
    handlers also write from a goroutine never deliver a lower counter after
    a higher one (it failed before, at arrival 443 of 2,039).
  - `TestConcurrentDispatchAndTimerPushesDoNotRace` now drains its
    16-slot listener while the dispatchers run: a full buffer blocked inside
    the lock, which the listener contract forbids a real host to do.
  - `ios/verify/run.sh` green (9 patch batches, tree matches Go's final
    render); Android's transcript attaches no listener, so it is unchanged.
- **N-131** · raised `2026-1111-0120-reliability-performance-convenience-plan` · value medium
  · closed 2026-11-11, `2026-1111-1020-n131-n132-web-push-deadlock-and-dispatch-order` — editor
  toolbar commands no longer deadlock the Go runtime on the web (plan R1), and
  a program that dies shows a banner (R9a). Reproduced first on HEAD with a
  scratch CDP probe of the live tutorial: Indent on 4.13 printed `fatal
  error: all goroutines are asleep - deadlock!` and every later call threw
  "Go program has already exited".
  - **Layer 1, JS:** every runtime call into Go goes through one
    `dispatchToGo` (the 23 direct `GoInvokeCallback` sites rerouted). A call
    made while a batch is applying, or while Go's push is on the stack
    (`GrMobApplyPatches` now calls `GrMob.applyPushed`, which counts it), is
    queued and sent at the outermost batch's end: at once when no Go frame is
    below, in a microtask when the batch was pushed (the lock is held until
    the push returns). `dispatchFromElement` still drops surgery-caused
    events.
  - **Layer 2, Go:** `webhost.PushGuard` (no build tag, unit-tested): the
    listener delivers under it; `renderAgain` returns `[]` and `receiveEvent`
    defers and logs while it is up. All three browser hosts use it (webhost,
    `wasm/main.go`, the shots host); `TestEveryBrowserHostDeliversUnderThePushGuard`
    holds them to it. Checked alone in the live build (JS queue removed):
    presses held, deferral logged.
  - **R9a:** `GrMob.watchExit(exited)` draws a fixed `role=alert` "The app
    stopped… Reload" banner when go.run's promise settles, unless
    `GrMobWASM.Shutdown` (wrapped) was asked for. Wired in `wasm/index.html`
    and the `grmob new` template. Seen in a headless screenshot.
  - **Pins:** codeeditor_test.mjs (a pushed command reaches Go only after
    the push, a page-path one at the batch's end, a throw does not strand
    the queue, a census of direct calls; each fails with the queue
    disabled), stopped_test.mjs, pushguard_test.go, and browser check 25
    (4.13 Indent and 4.14 Bold on the site page, Go's selection line and
    Markdown as witnesses, no banner). Full `wasm/verify/run.sh` green,
    including the 261-view overflow sweep. The check-tally regex in
    checknumbering_test.go now takes any number of one-off kinds.
- **N-121** · raised `2026-1020-1656-stock-ticker-widget` · value medium
  · closed 2026-10-31, `2026-1031-2336-n121-stock-ticker-natives` — `comps.StockTicker` and lesson 4.42 seen on all four
  targets, stepping and gliding, with three defects found and fixed on the
  way.
  - **Web** (headless Chrome, a scratch CDP probe on the shots host): the
    stepping Scroll is `role=group` with five `button` quotes whose labels are
    the spoken sentences; gliding, two copies with `15s linear infinite
    grmob-glide`, the second `aria-hidden`, both at 73 px/s (1101px / 15s),
    seam 0px, gap 24px within a copy and 24px across the seam; a real mouse
    click on the hidden copy's AAPL read "OnTap got Apple (AAPL)"; under
    `dir="rtl"` `--grmob-inline` is −1 and the tape moves right at 72 px/s;
    `prefers-reduced-motion: reduce` holds both copies at rest and they move
    again when it lifts; Pause gives back the Scroll (overflow-x auto, 1081
    of 296px).
  - **Compose** (API 36 emulator): the stepping tape keeps each quote's width
    (TSLA 499px, AMZN cut at the clip) and pans under a swipe when paused.
    Gliding, the two copies were drawn over each other (N-130's cause); after
    the Row fix the band is one layer, gap 63px (24dp) within and across the
    seam, both copies at 189 px/s (2835px / 15s), a tap past the first copy's
    end read "OnTap got Apple (AAPL)", a zero animator scale holds the tape
    at rest with AAPL one gap inside the clip and the same spot every time
    (so `MotionDurationScale` does reach the node's coroutine context), and
    it moves again at scale 1; under a per-app Arabic locale it glides right
    with the quotes mirrored. TalkBack (the logcat harness): every quote
    heard as "Nvidia, NVDA, 120.43, up 2.86, 2.43 percent, Button" and the
    tape as "Stock prices"; a Tab walk of the stepping tape visited two of
    five quotes before leaving the tape, and a Shift+Tab walk heard all five,
    not diagnosed.
  - **SwiftUI** (iOS 26.5 simulator, new `TutorialStockTickerUITests`, 4
    tests passing): the stepping tape steps within 4s and pans on a swipe
    when paused; gliding, the labelled copy moves left at one quotes-span per
    15s, a tap 119pt past AMZN's end reads "OnTap got Apple (AAPL)" (the
    hidden copy), Pause leaves it still; under forced RTL it moves right at
    the same speed; with the simulator's Reduce Motion on it holds still
    with AAPL 24pt inside the clip. The stepping tape was one combined
    Button named "Stock prices" with no quote inside it: a labelled Scroll
    was not a labelled container type, so it always took `.combine`. Fixed:
    `Scroll` joined `GrMobNode.labelledContainerTypes` and GrMobScroll reads
    `containerStyle`; the tape is now a ScrollView holding one Button per
    quote, and the ios/verify census gained StockTicker (both forms,
    contain) plus Wizard's body Scroll and StepIndicator's strip, which were
    merged elements before and now contain their members. VoiceOver itself
    is still unheard (no VoiceOver on the simulator).
  - **Keys**: a step is not a move anywhere; the reconciler replaces every
    slot whose key changed (N-129, docs corrected).
  - Not done: a real finger on either native; VoiceOver's speech.

- **N-120** · raised `2026-1020-1656-stock-ticker-widget` · value low
  · closed 2026-10-31, `2026-1031-2250-core-glide-looping-translate-n120` — `core.Glide(periodMs)` is the looping translate: a
  node slides its own width toward the leading edge every period and
  restarts from rest, so two copies side by side read as one endless tape
  (the one distance at which a translation's loop closes, which is why it is
  not a parameter). Mapped on all four targets like Spin: an `animation`
  entry plus `core.GlideKeyframes` on the web (both targets, pinned to each
  other by wasm/verify), a `GlideNode` graphics layer on Compose, and a
  `GrMobLoop` TimelineView on SwiftUI that now carries Spin too. It replaces
  Translate on its node, mirrors under RTL, and — the opposite of Spin —
  stops under reduce-motion on every target (a second `@keyframes` under the
  media query; `MotionDurationScale`; `accessibilityReduceMotion`).
  `comps.StockTicker{Glide: ms}` is the consumer: a clipping box with two
  gliding copies, the second hidden from readers but tappable; Glide zero
  is the stepping tape, so a paused glide can be panned. Lesson 4.42 has a
  "Glide the tape" switch. Pinned by core, htmlout, wasm/verify (.mjs and
  the constant), mobile/verify and comps tests; Kotlin compiles
  (`compileDebugKotlin`) and the Swift runtime typechecks. Not yet seen
  moving on a device or in a browser (that check joins N-121).
  **core has no looping translate, so a ticker cannot glide.**
  `comps.StockTicker` steps instead: the caller advances `Start` on a
  `hooks.UseIntervalWhile` counter, and keyed quotes are reordered.
  `core.Spin` is the only looping animation, and its doc names a second
  consumer as the trigger for a general loop. A ticker is a candidate, but
  nobody has asked for a gliding one. `core.ScrollIntoView` is not a
  substitute, because it is one app-wide command and would pull the page
  back to the tape. Related to N-113 (paint transforms).

- **N-128** · raised `pbstudy_mobile 2026-1023-1530-ipad-first-writing-desk` (its N-015) · value high
  · closed 2026-10-23 — the web RichTextEditor now sends its document in Go's
  exact spelling (`richWireJSON` in wasm/grmob-runtime.js), and decides
  "already showing it" over both sides respelled. Pinned from both ends:
  three tests in wasm/verify/richtext_test.mjs and
  `TestJSONMatchesTheWebEditorsSpelling` in richtext. `wasm/verify/run.sh` is
  green. Re-checked in pbstudy_mobile's preview: typing after a template's
  headings, and between them, stays in order.
  **In the browser, typing in a rich document with a heading, a list, a quote
  or a blank line reset the caret on every keystroke.** The echo guard
  compares strings, but the DOM serializer built blocks as `{r, k}` and blank
  lines as `{r: []}`, while richtext marshals `{"k":…,"r":…}` and `{}`, and
  escapes `<`, `>` and `&` (encoding/json's HTML-safe form). So Go's echo never
  matched what was queued, every echo landed as a rewrite, and text typed after
  a heading came out reversed at the top of the document. The natives compare
  parsed documents and were never affected. A plain-paragraph document spells
  the same either way, which is why the existing echo test passed.
- **N-127** · raised `2026-1023-1428-bible-study-widget` · value low
  · closed 2026-10-23, `2026-1023-1438-n127-bible-study-gutter` — every verse row
  now leads with a number gutter sized for the passage's widest number
  (0.62 em a digit at the body size, BulletList's estimate), with the number
  right-aligned; an unnumbered line keeps an empty gutter. Seen in the 4.44
  browser shot.
  **BibleStudy's verse text does not line up across one- and two-digit
  numbers.** Each verse row puts its number and then the text, which starts
  wherever the number ends. So verse 1's text sits a few pixels to the left
  of verse 2's, and in a passage that runs from 9 to 10, verse 10's text
  starts further right again. A printed Bible hangs its numbers in a fixed
  gutter. A fixed width sized to the passage's widest number, or a
  core-level min-width on the number Text, would fix it. Seen in the 4.44
  browser shot; nobody has complained.
- **N-109** · raised `2026-1011-2237-v0.6.0-release-on-red-ci` · value high
  · closed 2026-10-21, `2026-1021-1132-work-next-list-n110-n109` — check 24 failed only on CI's wider Linux
  fonts. Reproduced on macOS by swapping the site page's face for Verdana
  (the same eight findings, plus one). Two causes:
  - A growing Text or Column's flex floor was its longest word
    ("core.AccessibilityKeyShortcuts", "UseStyle(Style{BorderRadius:"), so
    BulletList items and 7.2's CheckboxRow column spilled their Row. Now
    any FlexGrow > 0 with no stated MinWidth gets `min-width: 0` (the
    runtime's `styleFromGrMob` and htmlout's `ZeroesFieldFloor`), which
    matches a Compose weight. The word breaks under `overflow-wrap:
    break-word`.
  - 7.4's title row could not fit "McGrMob" at Title size beside the PRO
    badge. That row now wraps.

  Checked with `wasm/verify/run.sh` passing under Verdana and under the
  system face (258 lesson views). New tests in htmlout
  (`TestAGrowerGivesUpItsLongestWord`) and styleless_test.mjs.
- **N-110** · raised `2026-1011-2237-v0.6.0-release-on-red-ci` · value high
  · closed 2026-10-21, `2026-1021-1132-work-next-list-n110-n109` — `go test -race ./comps` failed on the
  EditableGrid harness, not the grid: the blur grace's commit calls
  `OnChange` from `UseTimeoutWhile`'s timer goroutine, and the test read
  `rows`/`changes` after a `time.Sleep`. `gridHarness` now holds a mutex:
  OnChange writes under it, each pass snapshots `rows` under it, and
  assertions read `reported()`, a locked copy. Checked with `go test -race
  -count=5 -run TestEditableGrid ./comps/` and a clean `go test -race ./...`,
  plus the steps CI was skipping (docs server build, WASM build).
- **N-125** · raised `2026-1021-1113-shopping-cart-library` · value low
  · closed 2026-10-21, `2026-1021-1122-n124-n125-promo-code-async-and-text` — the refusal was drawn as a raw,
  lowercase Go error string. `comps.PromoCodeField` now sentence-cases a
  refusal (first letter only) and takes `ErrorText func(error) string` to
  replace that; `cart.ErrUnknownCode` keeps its lowercase text so it still
  composes and compares with `errors.Is`. Decided: the cart's other English
  defaults stay per-field overrides, the way every comps widget localises,
  with no cart-wide string bundle. Tested in `comps` and lesson 4.43.
- **N-124** · raised `2026-1021-1113-shopping-cart-library` · value low
  · closed 2026-10-21, `2026-1021-1122-n124-n125-promo-code-async-and-text` — a promo code could only be checked
  synchronously. `comps.PromoCodeField.OnApplyAsync(code, done)` returns at
  once; until `done`, the input and Apply are disabled and Apply reads
  `PendingLabel` ("Checking…"). `done` may come from any goroutine and only
  its first call counts. The documented server recipe dispatches
  `cart.ApplyCode` once the server accepts. Race-tested in `comps`.
- **N-112** · raised `2026-1017-2211-gallery-widget`
  · closed 2026-10-20, `2026-1020-1933-core-swipe-gesture` — core had no swipe gesture. Added in 5e93a45:
  `core.OnSwipe` and `core.OnVerticalSwipe`, a text callback reporting
  `SwipeLeading`/`SwipeTrailing` (resolved for RTL on the host) or
  `SwipeUp`/`SwipeDown` once at release, with no stream of deltas. Every
  host applies one rule: at least `core.SwipeMinDistance` (40) along the
  axis and strictly further along it than across. Each prop claims only its
  axis. Wired on the web (pointer capture, touch-action, the trailing click
  swallowed), Compose (a slop-gated drag detector at RenderNode) and
  SwiftUI (a simultaneous DragGesture at RenderNode). `comps.Gallery`'s
  stage steps on it. Pinned by `core/swipe_test.go`,
  `wasm/verify/swipe_test.mjs` and `TestGallerySwipeSteps`. Seen working in
  headless Chrome with real mouse input. The natives are N-122.
- **N-119** · raised `2026-1019-2343-ios-filled-image-frame-and-screen-fill-scroll`
  · closed 2026-10-19, `2026-1019-2343-ios-filled-image-frame-and-screen-fill-scroll` — `Screen{Scroll, Fill}` left a white band
  below a short page on SwiftUI. Fill grew the column inside the Scroll but
  not the Scroll. SwiftUI measures a Scroll in a column at its content
  height and reads its viewport off its own size, so the minimum was the
  content again. The browser (host CSS) and Compose made the Scroll full
  height anyway. Fixed in e5b0e80: with Fill the Scroll gets FlexGrow(1),
  as a Footer already gave it. Trees without Fill are unchanged.
  `TestScreenFillWithScrollGrowsTheScrollRegion` pins it. On the simulator
  the background reached the bottom; unchanged on an Android emulator.
- **N-118** · raised `2026-1019-2343-ios-filled-image-frame-and-screen-fill-scroll`
  · closed 2026-10-19, `2026-1019-2343-ios-filled-image-frame-and-screen-fill-scroll` — A ContentModeFill Image widened its box on
  SwiftUI. GrMobImage's `frame(maxWidth: .infinity)` had no minimum, so it
  reported max(proposal, child), and `scaledToFill` reports the filled size.
  Gallery keeps every card in the tree, so one wide photo (500×306, filled
  to a 424pt stage, about 693pt) laid the whole screen out twice the
  iPhone's width. Fixed in 379ddca: a zero minimum on stated axes, with the
  clip moved onto the frame. On the simulator the screen fit. No contract
  test pins it; it was seen on the device.

- **N-117** · raised `2026-1019-2323-android-image-agent-and-scroll-strip-floor`
  · closed 2026-10-19, `2026-1019-2323-android-image-agent-and-scroll-strip-floor` — On Compose a horizontal Scroll in a Row
  overflowed instead of scrolling. `rowChildWidth` floors an unweighted Row
  child at min-content (CSS `min-width: auto`), but CSS makes that 0 for a
  scroll container, and `horizontalScroll` forwards intrinsics to its
  content, so the floor was the whole strip. `comps.Gallery`'s thumbnails
  were drawn over both arrows. Fixed in 6e820c8: RowChildren passes
  `scrollContainer = child.type == "Scroll"`, which drops the floor.
  `TestComposeDoesNotFloorAScrollContainerInARow` pins it. On the Fold6 the
  strip sat between the arrows and swiped.
- **N-116** · raised `2026-1019-2323-android-image-agent-and-scroll-strip-floor`
  · closed 2026-10-19, `2026-1019-2323-android-image-agent-and-scroll-strip-floor` — Android images 403'd at Wikimedia. Coil
  fetched through OkHttp with its default `okhttp/4.x` User-Agent, which
  Wikimedia refuses ("Please set a user-agent and respect our robot
  policy"), so Commons photos were blank on Android only. Fixed in c2e98ad:
  a new `GrMobApplication` in the shell manifest is Coil's
  ImageLoaderFactory and sets `<label>/<version> (<appId>; Android <rel>)
  grmob` on requests that carry no agent. `mobile/verify/image_agent_test.go`
  pins it. On the Fold6 the photos loaded.

- **N-115** · raised `2026-1019-2246-gallery-tapzone-zindex`
  · closed 2026-10-19, `2026-1019-2246-gallery-tapzone-zindex` — `comps.Gallery`'s tap zones never took
  a tap on the web. Every card layer carries `core.ZIndex` (`zOrder`, up to
  n+2), but the tap-zone Row had none, so the cards painted over it and the
  picture took every click: tapping the photo didn't flip it and tapping
  the edges didn't step. Found building a cat-adoption app on Gallery.
  Fixed in dcf9274: `tapZOrder()` gives the Row n+3, and
  `TestGalleryTapZonesPaintAboveTheCards` covers all four transitions from
  both ends of the deck. Clicking the photo flipped the card in Chrome.

- **N-058** · raised `2026-0919-1254-fold6-talkback-hid-harness-focus-after-navigation-inert-named-controls`
  · closed 2026-10-11, `2026-1011-2105-next-list-n058-talkback-follows-keyboard-focus` — TalkBack did not follow Tab on Compose. Compose's
  focus was right; TalkBack was not told. Compose 1.7.6 sends
  TYPE_VIEW_FOCUSED (the event TalkBack follows) only for a node it already
  had in its previous 100ms batch, and its batches hold only on-screen
  nodes. So a Tab onto a control below the fold was never announced: on the
  emulator, 4.18's ☰ and ‹ Prev, and most Tabs on 4.34 and 4.16. Two more
  ways it was lost:
  - TalkBack ignored a TYPE_VIEW_FOCUSED that came mid-scroll (4.34's poll
    options).
  - TalkBack moved its own focus to visible prose as its node scrolled
    away, which cut Compose's bring-into-view short. On 4.9, ‹ Prev was
    left 745px off screen.
  That was the "Enter pressed a different node from the one just spoken".
  The fix is the new `GrMobFocusAnnouncer.kt`, run for GrMobRoot and for
  every Modal. It acts only with touch exploration on and out of touch
  mode. It holds the newly focused node until TalkBack's own focus is on it
  (asked of Compose's provider). It scrolls an off-screen target on through
  its scroller's ScrollBy action, as ACTION_SHOW_ON_SCREEN would. Then it
  sends the TYPE_VIEW_FOCUSED Compose would have sent, with one retry 1.2s
  later. After (emulator, TalkBack 16):
  - 4.18: Copy → Open navigation → ‹ Prev → Next › → ‹ Contents.
  - 4.34: every Tab spoke its control: the poll's Tabs, Spaces and
    "Whatever gofmt says", then ‹ Prev.
  - 4.9: Copy, ‹ Prev and Next › after the date field.
  - 4.35: TreeView's src, assets and README.md. Enter on the Wizard's Next
    and Skip pressed the control just spoken.
  - The DatePicker's Modal, opened from the keyboard, speaks "Service date"
    then "Clear, Button", where Compose put focus.
  - With TalkBack off the Tab order is unchanged.
  Still heard: when TalkBack's node scrolls away, TalkBack may first read
  what it moved to ("Amount, row 2" on 4.37) before the correction. A long
  scroll's correction can take over 2s. Once in four 4.34 walks, ‹ Prev went
  unspoken. android lint passes; mobile/verify pins it
  (focus_announce_test.go). Not tried: Samsung TalkBack on the Fold6.
  `394bf92`.

- **N-108** · raised `2026-1010-2207-next-list-n068-wizard-status-n108-compose-live-text`
  · closed 2026-10-10, `2026-1010-2207-next-list-n068-wizard-status-n108-compose-live-text` — found by N-068's Wizard check: on
  Compose a live-region Text (RoleStatus, RoleAlert, RoleLog) was silent
  when its text changed. A probe Text counting every 5s went unannounced
  for 32s; the same Text with its words as its label was announced every
  time. TalkBack hears a live region's description change, not a Text's
  text change. GrMobText now gives a live-region Text with no label of its
  own its content as its content description. After: the plain probe was
  heard at every change, and so was the Wizard's step line. android/verify
  passes, and mobile/verify pins it (liveregion_test.go). `f8a4a5f`.

- **N-107** · raised `2026-1010-2154-next-list-n002-android-checks-n107-modal-capped-centre`
  · closed 2026-10-10, `2026-1010-2154-next-list-n002-android-checks-n107-modal-capped-centre` — found by N-002's "MaxWidth where it
  binds" check. On Compose a capped child of a Modal that states its own
  Width was left at the start of a wide window: 6.7's ActionSheet card and
  4.17's Menu panel (Width 100% under a 520px cap) sat at the bottom-left in
  landscape, where the web centres them. `centreCapped`'s `wrapContentWidth`
  centres only inside a minimum forced by the column's `fillMaxWidth`, which
  `hugsContent` withholds from a child with a Width. The column now also
  aligns such a child to the centre, unless it states its own AlignSelf.
  Both panels now span 517–1882 of 2400px. android/verify passes, and
  mobile/verify pins the alignment. `96f6154`.

- **N-106** · raised `2026-1010-2139-next-list-n002-ios-looks-n106-native-view-identity`
  · closed 2026-10-10, `2026-1010-2139-next-list-n002-ios-looks-n106-native-view-identity` — found by N-002's Reduce Motion check:
  comps.Drawer's documented slide never ran on either native. The iOS
  recording went from shut to open in one 60fps frame; the emulator at 10×
  animator scale was fully open in the first frame. Each renderer expressed
  a flipping flag as a branch around the content, so the subtree was built
  again instead of updated. That restarted its animation at the target, and
  on every open and close it also lost any state in the screen behind.
  Three fixes:
  - iOS `grMobAccessibility`: AccessibilityHidden is now an argument, not an
    if/else arm.
  - iOS `GrMobEscapeClaim`: the condition is inside the background.
  - Android RenderNode: one CompositionLocalProvider call site, with an
    empty provider when nothing changes.
  Results:
  - iOS needed both of its fixes. With both, the recording shows the slide
    (seven intermediate positions over about 300ms), and it still snaps
    under Reduce Motion.
  - Android's 10× frames show the panel and scrim moving step by step.
  - All 13 Tutorial UI test classes pass (55 tests), and ios/verify (with
    the WMO guard), android/verify and mobile/verify pass, with new pins in
    viewidentity_test.go.
  `3f9e9c1`.

- **N-104** · raised `2026-1010-2039-next-list-n004-rename-n065-gboard-n064-n104-compose-shadow-alpha`
  · closed 2026-10-10, `2026-1010-2039-next-list-n004-rename-n065-gboard-n064-n104-compose-shadow-alpha` — found by N-064's shadow check: on
  Compose an Opacity below 1 cut a box's shadow off entirely. The alpha's
  offscreen buffer is the node's size, and the shadow was drawn inside it.
  A box with both now takes the alpha inside the shadow.
  - API 28+: the shadow on its own layer, tinted
    `DefaultShadowColor.copy(alpha = layerAlpha)`, with `.alpha` inside it
    (fill, border and content one faded group). At 0.5 the shadow darkens
    the panel by 11 against the opaque card's 23, which is linear, as CSS
    is.
  - Below 28 (no shadow colours): the alpha shares the shadow's layer,
    alpha squared, so a quarter shadow. That still beats none.
  - Left as the platform's: an elevation shadow shows faintly through a
    translucent box (228 inside a 0.5 card where CSS gives 238).
  mobile/verify's opacity pins are updated plus a new one, and android/verify
  passes. `c864d21`.

- **N-103** · raised `2026-1010-2027-next-list-n097-backup-restore-n028-rotation-n103-ios-insets`
  · closed 2026-10-10, `2026-1010-2027-next-list-n097-backup-restore-n028-rotation-n103-ios-insets` — found by N-028's rotation check:
  `core.Window.Insets` was always zero on iOS. Lesson 4.21's new Insets
  line read "top 0, bottom 0, left 0, right 0" in both orientations on an
  iPhone 17 Pro. AppWindowReader read them off the size reader's
  `geo.safeAreaInsets`, but that reader ignores the safe area (to measure the
  whole window), which consumes the insets its proxy reports. They now come
  from UIKit: `GrMobWindowInsetsProbe`, a clear full-window UIView, reads
  `window.safeAreaInsets` on moving to a window, a safe-area change and
  layout. A change of size or insets sends the latest of both. After: top 62
  and bottom 34 in portrait; top 0, bottom 20, left 62 and right 62 in
  landscape (Safari on the same simulator reported 0/62/20/62, N-088).
  `TutorialWindowUITests` passes twice; mobile/verify pins the UIKit read and
  refuses `geo.safeAreaInsets`; core.SafeInsets' doc names the new source.
  `7145cec`.

- **N-102** · raised `2026-1010-2011-next-list-n090-mirrored-canvas-text-n102-ios-keyboard-reveal`
  · closed 2026-10-10, `2026-1010-2011-next-list-n090-mirrored-canvas-text-n102-ios-keyboard-reveal` — found by N-072's iOS keyboard check: a
  GrMob field low on a scrolled page opened under the soft keyboard on iOS
  (4.37's row 4: editor at y 756, keyboard top at 583, not hittable). The
  field is UIKit, and SwiftUI's ScrollView scrolls only its own TextField
  into view, which core.KeyboardAware's doc had counted on.
  `GrMobKeyboardReveal` (GrMobTextInput.swift) remembers the focused field
  (the coordinator's began and ended) and the keyboard's frame. On the
  keyboard's did-show or did-change-frame, or on focus with the keyboard
  already up, it scrolls each ancestor UIScrollView that has height to give.
  Each scroll is the least that puts the field, plus 16pt, above the keyboard
  and inside the insets; a horizontal strip is skipped. After: the editor at
  y 502, whole. `testTheLastGridRowsEditorIsAboveTheKeyboard` checks it with
  the soft keyboard on and skips with the reason under a hardware keyboard
  (the simulator's default). TutorialRoundFourUITests and the 2.3 caret test
  pass both ways. mobile/verify pins the wiring, and KeyboardAware's doc
  names the iOS reveal. GrMobCodeEditor and GrMobRichTextEditor (UITextViews
  with no begin-editing hook) are not wired. `e945bc9`.

- **N-090** · raised `2026-1003-1659-n007-canvas-text-clip-shape-taps`
  · closed 2026-10-10, `2026-1010-2011-next-list-n090-mirrored-canvas-text-n102-ios-keyboard-reveal` — seen on both natives, with a temporary
  canvas at the top of lesson 1.4 (reverted, never committed). It was a
  200×60 `CanvasMirrorsRTL` canvas: ticks at x 20, 100 and 180, a start-corner
  bar, and "start", "mid" and "end" texts aligned start, middle and end on
  them. It was drawn LTR and RTL:
  - on the API 36 emulator (per-app `ar` locale, reset after);
  - on the iOS 26.5 simulator (the forced right-to-left launch arguments);
  - in headless Chrome on its htmlout export (`dir="rtl"`).
  All three agree. Under RTL the bar moves to the top-right, "start" ends at
  its tick (the text's right-hand end, as core's doc says), "mid" stays
  centred, "end" begins at its tick, and the glyphs read normally on every
  target.

- **N-100** · raised `2026-1010-1955-next-list-n043-caret-burst-n091-natives-look-n100-align-self`
  · closed 2026-10-10, `2026-1010-1955-next-list-n043-caret-burst-n091-natives-look-n100-align-self` — found by N-091's look: Compose and
  SwiftUI ignored `core.Style.AlignSelf`. Discussion's thread line (an empty
  2px Box with `AlignSelf(stretch)`) was not drawn on either phone, and
  Link's `AlignSelf(start)` was dropped, so "Read on Blue Letter Bible" took
  taps across the whole card. Both natives now apply CSS's rule (the child's
  value overrides AlignItems, "" defers):
  - SwiftUI uses `GrMobFlexAlignSelf` with `GrMobFlexSolver.selfStretches`
    and `selfAlign`, for both the fill frame and the layout.
  - Compose uses `Modifier.align` or a fill, and pins a Row's height when a
    child stretches itself. That pin is skipped when a child cannot answer
    intrinsics (List, vertical Scroll).
  - A self-placed child (start, center or end) is fit-content across the
    line, as CSS sizes an unstretched item; on Compose that is
    `fitContentWidth`, on SwiftUI `fitCross`. Children with no AlignSelf are
    sized as before.
  After: the thread lines draw on both phones, and the link is 487px on
  Android (708 before) and 191pt on iOS (260 before). 6.7's ActionSheet and
  4.29's links are unchanged on Android. android/verify passes; ios/verify
  has the rule's cases; mobile/verify pins the parse, the arms and the
  bindings; 17 tutorial UI tests pass. The styling reference moves AlignSelf
  to the all-targets row. `99dc23e`.

- **N-091** · raised `2026-1003-1852-stripe-checkout-bible-verse-discussion-widgets`
  · closed 2026-10-10, `2026-1010-1955-next-list-n043-caret-burst-n091-natives-look-n100-align-self` — looked at on the API 36 emulator and the
  iOS 26.5 simulator (lessons 4.38, 4.39 and 4.40, screenshots and both
  accessibility trees).
  - StripeCheckout draws right on both: the summary, the Pay button, and the
    lock glyph sized to and aligned with the first line of its note.
  - BibleVerse draws right on both, loaded and failed; Retry hugs its label.
  - Discussion's header rows carry their labels on both ("Ben, reply to Ana,
    1h", "Chen, reply to Ben, 45m"). The Like chips size alike (a filled
    chip with the red emoji heart on Android, the white SF heart on iOS).
  - The 2px thread line was missing on both: N-100, fixed and seen.
  - Link's tap target spanning the card was the same cause.
  - Whether a reader repeats a header's inner name and time is unheard: N-101.

- **N-096** · raised `2026-1007-0210-n094-headless-window-minimum-not-overflow`
  · closed 2026-10-10, `2026-1010-1919-next-list-n096-export-viewport-n092-blb-proxy-n021-ios-image-floor` — every export now has a `<head>`
  (`documentHead`): `<meta charset="utf-8">` first, then a viewport of
  `width=device-width, initial-scale=1`, then motionStylesheet's conditional
  `<style>`s. The scaffold's `viewport-fit=cover` is left out on purpose: an
  export pads nothing by `env(safe-area-inset-*)`, so cover would run it under
  the notch in landscape. Measured with a scratch CDP probe on
  `examples/layout`'s export, 420px with mobile emulation: innerWidth 980 at
  scale 0.43 before, 420 at scale 1 after. The three "no head" tests now
  assert "no `<style>`", their real point; new tests pin the metas' order and
  keep viewport-fit out. `2c50935`.

- **N-092** · raised `2026-1003-1852-stripe-checkout-bible-verse-discussion-widgets`
  · closed 2026-10-10, `2026-1010-1919-next-list-n096-export-viewport-n092-blb-proxy-n021-ios-image-floor` — `blb.Proxy` (an `http.Handler`) and
  `Proxy.Forward` (the same without net/http) forward `blb.EndpointPath` to
  Blue Letter Bible. It is narrow on purpose, since it fronts a third party:
  fixed upstream and path, GET and HEAD only, only `id`, `style` and `target`
  (each at most 256 bytes), none of the caller's headers, and a reply over
  1 MiB refused rather than cut. `serve` mounts it in both modes, so a
  `./dev.sh` app gets it with no setup; the app sets `Client.BaseURL` to the
  page's origin. rweb's `Server.Proxy` was not used because it forwards
  everything. Checked live: curl through `serve` got John 3:16 (KJV), and a
  scratch wasm build in headless Chrome fetched "Psalms 23:1-2" (2 verses and
  the link). Lesson 4.39 stays canned (GitHub Pages is static); its prose and
  `docs/components.md` name the proxy. `2be6c39`.

- **N-021** · raised `2026-0916-1557-small-fixes-stroke-gradients-bar-values-alarm-groups`
  · closed 2026-10-10, `2026-1010-1919-next-list-n096-export-viewport-n092-blb-proxy-n021-ios-image-floor` — GrMobImage is no longer an AsyncImage. It
  loads with URLSession, decodes a UIImage, and records the natural size in
  `GrMobImageSizes` (@Observable, by src). `GrMobMinContent.imageFloor` is
  CSS's min(declared width, natural width carried through a points Height),
  falling back to the declared width while loading or on failure. A Row marks
  an image child squeezable (`GrMobGrow.squeezesWidth`), so its points Width
  is the flexible frame `relativeCap` uses, clamped by a points MaxWidth.
  Checked on the iOS 26.5 simulator with a temporary demo, not committed:
  three 200px padded Rows, each with an Image (110×40 box, 50×50 PNG) beside
  a pinned box of 180, 130 or 60. iOS drew 40, 40 and 108pt; Chrome's export
  of the same tree gave 40, 40 and 108px; the old runtime kept 110 in all
  three. TutorialNativeFloorsUITests 6/6, and 4.27's receipt loads through
  the new loader. ios/verify has six floor cases (mutation-tested), and
  mobile/verify pins the wiring. Not on a real iPhone. `dfd2ee6`.

- **N-089** · raised `2026-1003-1659-n007-canvas-text-clip-shape-taps`
  · closed 2026-10-10, `2026-1010-1749-next-list-validate-sort-n089-ios-verify-macos-arm` — `GrMobSurface.swift` now takes
  the shape the other UIKit runtime files do. `import UIKit` sits behind
  `canImport(UIKit)`, with AppKit as the macOS import. `GrMobSystemScheme`
  and `GrMobWindowStyle` are UIKit-only, and the `#else` arm is a
  `GrMobWindowStyle` stub that draws nothing (GrMobRoot names the type on
  every platform). `GrMobSystemScheme` has no macOS arm, since only
  App/AppWindow.swift names it and the App layer is checked against the
  iOS SDK alone. `grMobIsDark`'s luminance rule stays shared; only the read
  of the colour's components is per platform (UIColor `getRed` as before,
  NSColor in extended sRGB on macOS), so both passes compile the rule that
  must match Android. The iOS behaviour is unchanged. `ios/verify/run.sh`
  exits 0 with all 16 passes OK, including the view-layer typecheck, the
  `-O -wmo` Release guard and the iOS-SDK typecheck of Runtime and App,
  where it had stopped at `no such module 'UIKit'`. A throwaway macOS probe
  ran `grMobIsDark` on seven colours: #FFFFFF, #F2F2F7 and #BCBCBC (just
  over 0.5) read light; #1C1C1E, #2C2C2E, black and #2A78D6 read dark.
  Not run in the simulator or on a device. The file's header gained a
  "The macOS build" section.

- **N-095** · raised `2026-1003-2008-n093-gallery-lessons-checkout-verse-discussion`
  · closed 2026-10-07, `2026-1007-0216-n095-progress-track-border-role` — confirmed and fixed in `comps.ProgressBar`, not
  the tutorial. The default track was `Colors.Surface`, and DarkTheme's
  Card fill *is* Surface (#2C2C2E), so a stock bar in a stock dark Card had
  a 1:1 track: absent, not faint. The default is now
  `Colors.BorderColor()`, which `comps.Gauge`'s track already used. Measured
  against every `palette.Backdrops` fill of every bundled theme, the old
  default was 1.00:1 on each theme's Surface, on DarkTheme's Card and on
  Amber's Input and TextArea. Border's lowest is 1.13:1 (DefaultTheme on
  Surface). `TestProgressBarDefaultTrackShowsOnEveryBackdrop` holds the
  default to a 1.1:1 floor on every pair; it fails 7 pairs with the old
  default. Seen before and after in headless Chrome at a pinned 420px: the
  tutorial's card shape under DarkTheme, runtime-mounted. At 0% the old
  default drew the caption over nothing, and the new one draws a full-width
  #38383A groove. Light themes' tracks get darker too (DefaultTheme #F2F2F7
  → #E5E5EA), so `docs/images/tutorial-contents.png` is now a shade off; it
  was not retaken. `wasm/verify/run.sh` and `go test ./...` pass.

- **N-094** · raised `2026-1003-1852-stripe-checkout-bible-verse-discussion-widgets`
  · closed 2026-10-07, `2026-1007-0210-n094-headless-window-minimum-not-overflow` — not a bug: the premise was a headless Chrome
  artifact. `--headless=new --window-size=420,900` lays the page out at
  Chrome's minimum window width, 500px (`innerWidth` 500), while
  `--screenshot` saves a 420px-wide PNG of it. That crop cuts off the right
  80px, which is what looked like overflow. Re-run on 2026-10-07 with one
  `comps.Screen{Scroll: true}` holding a stock `comps.Card` and
  `comps.InputRow`. It was rendered both as `htmlout.ExportHTML` and as the
  runtime's JSON mounted by `GrMob.mount` in the `grmob new` host page, then
  measured over CDP with `Emulation.setDeviceMetricsOverride` pinning a true
  420px viewport. Both reported `scrollWidth` 420 and no element past the
  right edge, and the screenshot shows both widgets inside the frame. Real
  differences seen, neither an overflow: the export keeps `<body>`'s
  default 8px margin, and it has no viewport `<meta>` (raised as N-096). A
  check at a phone width should pin the viewport over CDP, as
  `wasm/shots/shot.mjs` does with its clip, not rely on `--window-size`.

- **N-087** · raised `2026-1003-0746-component-defined-readme-docs-skill`
  · closed 2026-10-07, `2026-1007-0204-n087-docsnippets-compile-component-docs` — `internal/docsnippets`. Its test takes the ```go
  fences under a fixed table of headings in the README ("Your own
  components"), `docs/concepts/components.md` (leaf widget, owned state,
  accessibility, testing) and `ai_docs/SKILL-component.md` (§2, §6, §8). It
  writes one package per doc into a scratch module that `replace`s grmob with
  this checkout, then runs `go vet` and `go test -v` there. A fence with no
  package clause gets one plus imports for the qualifiers it uses. The concern
  snippet is pasted into a method body on Tally. The concept page's
  `findFirst`/`findText`, which its prose describes but does not show, are
  supplied as `given_test.go`. `//line` directives make errors name the
  markdown line. The table's fence counts fail a renamed heading, and every
  `func Test…` a fence declares must PASS once per doc. Mutation-checked:
  a renamed symbol failed at `components.md:310`, an inverted reveal at
  `SKILL-component.md:436`, and a renamed README heading failed the count. It
  takes about a second. Not behind `-short`. Both docs now say the check
  exists. Also bumped wasm/verify's tracked-Go-file figure from 688 to 691;
  the N-083 commit's `hbox_test.go` had already left it stale.

- **N-083** · raised `2026-0924-1211-tutorial-overflow-sweep-web-floors-nested-scroll`
  · closed 2026-10-07, `2026-1007-0157-n083-hbox-paddingless-row` — added `core.HBox`, a Row with no theme base,
  as the horizontal twin of `core.Box`. The 2026-09-29 recommendation was to
  decline, on the grounds that a paddingless constructor would double the
  stack API. But `Box` has always been the paddingless Column, so only the Row
  half was missing. `HBox` emits an ordinary `Row` node: the theme base is
  applied in Go by the constructor and no renderer looks one up by type, so no
  target changed. The theme default stays as it is, so no app's layout moves.
  The existing `Padding(0)` sites were not migrated. An AST count found 66
  `core.Row`/`core.Column` calls with a literal `Padding(0)` argument (22 in
  examples/tutorial, 42 in comps) out of about 435, plus slice-built ones it
  does not see. The grep counts are larger (42 lines in examples/tutorial,
  256 in non-test Go) because they include other nodes. Pinned by
  `TestHBoxIsARowNode` and `TestHBoxCarriesNoThemeBase`. Row and Column
  gained doc comments pointing at HBox and Box. `docs/concepts/views.md`,
  `docs/concepts/components.md` and both `ai_docs/SKILL*.md` mention it, and
  `docs/api` is regenerated. Not seen on a device, since no renderer changed.

- **N-022** · raised `2026-0916-1557-small-fixes-stroke-gradients-bar-values-alarm-groups`
  · closed 2026-10-04, `2026-1004-2022-n022-zero-basis-two-pass-measure-ios` — the two-pass measure, in `GrMobFlexLayout`
  (Renderer.swift). The real gap at placement was a zero-basis Column child
  whose `min-height: auto` is the `.infinity` verdict: it kept its measured
  content height as its base, so a weighted Column was content-biased.
  `minMains` now measures that child's content and passes it as the minimum,
  so `baseMains` can start it at its padding. Under an ideal-size query,
  `sizeThatFits` still sizes the container from content (pass 1), then lays
  the children out inside that length from zero bases (pass 2, `zeroBased`),
  so the cross size is measured at the mains placement draws. Seen on the
  iPhone 17 Pro simulator with a throwaway app (deleted): a 300pt Column
  with two weight-1 zero-basis cells, 1 and 4 lines tall, went from 247/384px
  to 315/316px. Pass 2 made no visible difference there, because the outer
  Row measures the inner one again at a definite width; no screen was found
  that shows it. `TestIOSFlexHonoursAZeroBasis` pins both halves.
  `TutorialZeroBasisAndGradientsUITests` (calendar, StatTiles, gradients)
  and `TutorialChartsUITests` pass. Not seen on Android or the web, which
  were not affected. (was #27; lapsed@0917-1659)

- **N-093** · raised `2026-1003-1852-stripe-checkout-bible-verse-discussion-widgets`
  · closed 2026-10-03, `2026-1003-2008-n093-gallery-lessons-checkout-verse-discussion` — lessons 4.38 "Checkout with Stripe", 4.39 "Quoting
  a Bible passage" and 4.40 "Threaded comments", each with a test driving it
  through the app. 4.38 plays Stripe's page and the server's answer with two
  buttons (paid / declined) and shows the same minor units in USD, JPY and
  KWD. 4.39 uses three canned KJV passages in `blb.Passage`'s shape, with
  segments playing the fetch (loaded / loading / failed); the tutorial does
  not import `blb`, which would add net/http to the wasm build. 4.40 is a
  working thread with MaxDepth 2. Counts moved to 83 lessons and 40 in
  chapter 4 (README, `docs/tutorial-interactive.md`, `wasm/index.html`,
  `internal/shotclaims`), and `tutorial-contents.png` was retaken. Two
  fixes the work turned up: `comps.Discussion`'s indented replies column
  now has `MinWidth("0")` (a Composer one level down pushed the whole level
  past a 414px phone's edge on the web), and `wasm/shots/shot.mjs` emulates
  `prefers-color-scheme: light`, since the tutorial follows the system scheme
  and a dark-mode Mac took a dark shot. Seen in headless Chrome at 414px.
  Not seen on Android or iOS.

- **N-007** · raised `2026-0916-1032-clocks-canvas-alarm`
  · closed 2026-10-03, `2026-1003-1659-n007-canvas-text-clip-shape-taps` — all three added to `core.Canvas`:
  `Shape.Text` (`core.CanvasText`: anchor in viewBox units, size in layout
  units, start/middle/end × top/middle/bottom, start following a mirrored
  drawing's reading direction), `Shape.Clip` (a path, nonzero) and
  `Shape.OnClick`. Taps are hit-tested in Go (`core/canvas_hit.go`): hosts
  report "x,y,w,h" in the box to one `onShapeTap` text callback, shapes are
  tried topmost first and only those with a handler take part, a miss runs
  the canvas's own OnClick. Web: `<clipPath>` in the leading `<defs>`, text
  as `<g clip-path><text>` counter-scaled by `--grmob-canvas-ix/-iy` from a
  ResizeObserver (htmlout's static export leaves them at 1). Seen in lesson
  4.19's new week chart on Chrome (headless CDP), the iPhone 17 Pro simulator
  (new `TutorialCanvasTapUITests`) and the Android emulator: the same four
  taps picked Tue, missed on the clipped-off pill end, picked Thu, cleared.
  Not seen on a device: a mirrored canvas's text under RTL on the natives
  (checked on the web only). Text is not hit-testable.

- **N-088** · raised `2026-1003-1559-n061-n088-safe-area-insets-on-the-web`
  · closed 2026-10-03, `2026-1003-1559-n061-n088-safe-area-insets-on-the-web` — kept `viewport-fit=cover` and padded `body` with the
  four `env(safe-area-inset-*)` values (`wasm/index.html`). Measured on the
  iPhone 17 Pro simulator (iOS 26.5, Safari): portrait reports 0/0/0/0, so
  the bottom-edge worry was unfounded there and the rule is a no-op;
  landscape reports 0/62/20/62 (t/r/b/l), and before the fix the Dynamic
  Island hid the header's "Docs" link. After it the header clears the island
  and the page clears the home indicator; portrait screenshots unchanged.
  Dropping cover was rejected: Safari reports the 20px bottom inset without
  cover too, so the padding was needed either way. The cost is that the
  header's panel colour no longer reaches the side edges in landscape (the
  strips are the page background, as Safari's own letterboxing would be).
  Rotation was driven by a throwaway XCUITest setting `XCUIDevice`
  orientation; osascript has no assistive access here. `wasm/verify/run.sh`
  passes.
- **N-086** · raised `2026-1003-0453-n085-shell-surface-follows-go-tree`
  · closed 2026-10-03 — the candidate: a dark MaterialTheme scheme below
  GrMobRoot when the bars' colour is dark. `ShellMaterialTheme`
  (`GrMobSurface.kt`) wraps the tree in `MaterialTheme(darkColorScheme())`
  or `lightColorScheme()` and provides LocalContentColor white or black,
  from the same answer as the bar icons (`barsColor`, now shared with
  ShellSurface); a derivedStateOf, so only crossing the threshold
  recomposes. The light row is exactly the old defaults. MaterialTheme also
  provides a ripple, selection colours and bodyLarge as LocalTextStyle
  (read from the material3 1.3.1 bytecode), which would have changed every
  light app's press feedback and text metrics, so their outer values are
  provided again inside it. A Go accent's ink (Checkbox tick, Switch
  thumb) and a Button label on a Go Background with no TextColor are pinned
  to `OnGoColor` (the light scheme's onPrimary, white): the dark scheme's
  onPrimary drew a deep purple thumb on the demo's blue track
  (`TestAndroidInkOnTheAccentIsNotTheSchemes`). Seen on the emulator, demo
  with Screen painted #1C1C1E on a light system: dark tab row, white header
  and "Hello, stranger." ink, white tick and thumb. The unpainted demo by
  day is pixel-identical to before apart from the status-bar icons; the
  tutorial at night is unchanged except that an unchecked checkbox's
  outline is the dark scheme's (light grey, was near-invisible dark grey).
  `core.ColorScheme`'s doc names the chrome. Not covered: a dark SafeArea
  over an unpainted root composes light for one frame (claims join after
  the first composition), and the window theme (Theme.Material.Light)
  still styles the classic views (the rich-text EditText, Toasts).

- **N-085** · raised `2026-0929-0058-next-list-escape-heading-focus-dark-mode-ios-contain-grid-discard`
  · closed 2026-10-03, `2026-1003-0453-n085-shell-surface-follows-go-tree` — the first
  candidate: the shells take their surface and bar style from the Go tree,
  not the system. One rule on both (`GrMobSurface.kt`, `GrMobSurface.swift`):
  the bars' colour is the innermost painted SafeArea's Background, else the
  root's, else the shell page (#FFFFFF, DefaultTheme's Background); the
  surface is the root's Background or that page; dark bars' colour (WCAG
  luminance ≤ 0.5) means light icons. Android writes the window background
  and both bars' icon appearance from one `ShellSurface` composable composed
  after the tree; a painted SafeArea registers a claim instead of setting the
  icons itself (`SystemBarIcons`, which a root-level writer would have raced
  on a recomposition that skipped the SafeArea). The claim is read inside
  the SideEffect, which runs after the claims' DisposableEffects in the same
  apply, so the first frame is right. iOS paints the surface under the bars
  behind the root, carries the SafeArea's colour up as a preference
  (`transformPreference`, so the innermost wins) and sets the window's
  `overrideUserInterfaceStyle` from it — status bar and native chrome
  together, since an App cannot subclass SwiftUI's hosting controller for
  `preferredStatusBarStyle`. The override hides the system scheme from the
  colorScheme environment, so `AppWindowReader` now reads it from the window
  scene's traits (`GrMobSystemScheme`, watched with
  `registerForTraitChanges`), which overrides do not reach. Seen: the demo
  app (follows no scheme) on a dark iPhone 17 Pro simulator (iOS 26.5) and a
  night-mode emulator draws a white page with dark status-bar text / icons;
  the tutorial on iOS is dark with light status text on a dark system and
  switches live to light and back (so the scene read reaches Go through the
  override); on Android it is dark with light icons at night and light with
  dark icons by day; the demo with its Screen painted #1C1C1E on a light
  system gets light icons on both. `core.ColorScheme`'s doc says the scheme
  is the system's, not the shell's. The Material chrome left light on
  Android is N-086.
  - Note: the iOS half of the Renderer.swift wiring landed inside
    `c43e3bc` (another session's commit swept the working tree); the rest
    lands with this item's commit.

- **N-073** · raised `2026-0921-1118-comps-round-four-phase-5-editable-grid`
  · closed 2026-10-03, `2026-1003-0208-keyed-callback-ids-dark-theme-chart-data` — identity-keyed IDs. `core.Keyed`
  and each Navigator frame open an ID scope while their subtree renders
  (`Context.keyScope`), so its callbacks are numbered under the key path
  (`cb_r2/e0/1`) and the enclosing counters do not move; root IDs keep `cb_N`.
  Keys are escaped (`/`, `~`, `%`) and a key repeated in one scope is told
  apart by occurrence (`0~1`). ErrorBoundary's rollback now walks a trail of
  registrations and key counts. EditableGrid's EDIT transitions re-bind no
  other cell (`TestEditableGridEditMovesNoOtherCellsHandler`, which shows
  `cb_1`→`cb_6` without the scope); a stale ID from a popped frame reaches
  nothing; Navigator's own Pop stays outside the frame so two quick backs pop
  twice. No host parses IDs. Mutation-tested (`core/keyed_ids_test.go`).
- **N-074** · raised `2026-0921-1419-tutorial-light-dark-theme`
  · closed 2026-10-03, `2026-1003-0208-keyed-callback-ids-dark-theme-chart-data` — `core.DarkTheme` (a recoloured copy of
  DefaultTheme, `newDarkTheme`) is in `BundledThemes` and every census passes
  over it; palette.mjs gained its rows and the browser paints them. The four
  `*OnLight` fields are now `PrimaryInk`/`SuccessInk`/`WarningInk`/`ErrorInk`
  with no field alias (a deprecated duplicate would make "clear the tone when
  re-branding" a silent no-op); the resolvers and `OnLight` keep deprecated
  wrappers, and the reverse lookup is `AsInk` (`Variant.Ink` was taken). The
  tutorial's `darkTheme` is `core.DarkTheme`. Census figures replaced the
  hand-computed ones (Border 1.45:1, not 1.5).
- **N-018** · raised `2026-0916-1410-chart-palette-and-canvas-gradients`
  · closed 2026-10-03, `2026-1003-0208-keyed-callback-ids-dark-theme-chart-data` — `core.DarkTheme` spends
  `DefaultDarkChartColors` and `DefaultDarkSequentialColors`.
- **N-010** · raised `2026-0916-1129-charts-on-canvas`
  · closed 2026-10-03, `2026-1003-0208-keyed-callback-ids-dark-theme-chart-data` — per host, as recommended: no
  screen-reader-only primitive. `core.AccessibilityChart(core.ChartData)`
  puts the numbers on the chart's labelled RoleImg node (series of points,
  categorical or numeric x; NaN dropped). Web runtime and htmlout write a
  visually hidden `<table>` as leading chrome and the role as `figure` (an
  img's children are presentational); iOS builds an `AXChartDescriptor`
  (`GrMobChartAccessibility` on Row and Column); Android keeps the sentence.
  Every summarising chart carries it except Sparkline and Gauge. Held across
  languages by gen.go `chartCases` + `chart_test.mjs`; Chrome's own AX tree
  (CDP `getFullAXTree`) shows each figure's table with row headers and cells
  on lessons 4.20 and 4.36. The descriptor is unheard (N-070).
- **N-069** · raised `2026-0921-1035-comps-round-four-phase-3-structure`
  · closed 2026-09-29, `2026-0929-0058-next-list-escape-heading-focus-dark-mode-ios-contain-grid-discard` — `core.Focus` now reaches a node that
  takes no input focus, per host, with no new core API: the web makes it a
  programmatic target (`tabindex="-1"`, out of the Tab order) and focuses it;
  iOS moves VoiceOver's focus to a stamped Text (`AccessibilityFocusState`,
  once per epoch, attached only to Texts that carry a stamp); Compose has no
  way for a node to take TalkBack's focus, so it reads nothing. A Text takes
  style props only, so it is named by applying `FocusTarget` to the node it
  renders. `comps.Wizard` gained `TitleRef` (the caller's ref, as Drawer's
  CloseRef is) and focuses the title after every step change; lesson 4.35
  passes one. Seen in headless Chrome on 4.35: after Next the focused
  element is the "Gift note" heading and after Back "Your name"; without the
  tabindex it is the page body. iOS builds and is unheard (no VoiceOver on
  the simulator). Tests: `TestWizardTitleRefTakesFocusOnEveryChange`, a
  runtime test for the programmatic target.

- **N-057** · raised `2026-0919-1254-fold6-talkback-hid-harness-focus-after-navigation-inert-named-controls`
  · closed 2026-09-29, `2026-0929-0058-next-list-escape-heading-focus-dark-mode-ios-contain-grid-discard` — the layer-only shape: `core.OnEscape`, a
  claim of its own beside OnBack (Escape closes what is open over a screen
  and does not navigate, so a Navigator route and an AppBar's back arrow
  claim back and not Escape), with an open Modal's OnDismiss counting as a
  claim. `comps.Drawer`'s open panel carries `OnEscape(OnDismiss)`, so every
  Modal-based widget and the Drawer close on Escape.
  - Web: one window keydown listener (shared with the page shortcuts, which
    keynav_test pins to one) runs the last claimant in document order; a
    handler that consumed the key first (a combobox clearing its active
    option) wins. Seen in headless Chrome with CDP keys: 4.18's drawer and
    6.6's dialog close; both stay open with the listener removed. Four
    tests in browserback_test.mjs.
  - Android: the Activity walks the tree for the last claimant
    (`GrMobRuntime.lastEscapeClaim`). A Modal's Dialog is its own window and
    did *not* close on Escape (seen on the emulator: the platform maps
    Escape to back only with predictive back off, and this shell opts in),
    so the Dialog's content wraps its window's callback (`DialogEscape`).
    Seen: `input keyevent KEYCODE_ESCAPE` closes 4.18's drawer and 6.6's
    dialog, and back still closes the dialog.
  - iOS: unverified. The claim is an invisible Button with Escape as its
    keyboardShortcut (`GrMobEscapeClaim`). XCUITest's Escape reached neither
    it nor `.cancelAction`, while the same claim bound to Control+Option+E
    closed the drawer; the Mac's own Escape could not be sent (osascript has
    no keystroke permission here). `testEscapeClosesTheDrawerAndTheDialog` is
    a strict XCTExpectFailure, like F6's. A Modal has no Escape claim on iOS
    yet. Carried by N-004's real-iPad-keyboard check.

- **N-050** · raised `2026-0918-2310-mi-max-3-android-10-force-dark-theme-sweep`
  · closed 2026-09-29, `2026-0929-0058-next-list-escape-heading-focus-dark-mode-ios-contain-grid-discard` — the hosts report the system's scheme and
  the app picks. `core.Window` gained `ColorScheme` ("light", "dark", or
  empty when no host said) and `Dark()`, carried as `scheme` on the existing
  "window" report and deduped with it: Android reads the configuration's
  night bit (a switch recreates the Activity, which reports again), iOS the
  reader's `colorScheme` environment (watched, so a switch re-reports), the
  web `prefers-color-scheme` (with a change listener). Core still bundles no
  dark theme (N-074). The tutorial follows the window's scheme until a page
  sends its own "theme" choice, so the web's Light/Dark/System switch still
  wins there; on a native it paints the root in darkTheme's Background and
  ink, the colours the web page's CSS supplies. That exposed a real
  divergence: a container's TextColor was inherited on the web (CSS `color`)
  and not on the natives, so lesson 1.1's plain `core.Text` name and numbers
  drew Compose's black on the dark card. Now Compose provides
  `LocalContentColor` below a container with TextColor and SwiftUI sets the
  container's foreground style (`grMobInk`), documented on `core.TextColor`.
  Seen: the emulator (`cmd uimode night yes`) draws 1.1, 4.37 and 5.9
  readable dark and returns to light on `no`; the iOS simulator
  (`simctl ui appearance dark`) draws 1.1 dark and comes back live to light.
  Tests: `TestWindowHostEventDecodesTheColorScheme`,
  `TestTheSystemSchemeRulesUntilAPageSays` (mutation-tested), two
  window_test.mjs cases, and the four-shell spelling census gained the key.
  The surfaces behind apps that do not follow the scheme are N-085.

- **N-078** · raised `2026-0922-0440-next-list-radio-positions-browser-notify-fold-grid-scroll-ios-round-four`
  · closed 2026-09-29, `2026-0929-0058-next-list-escape-heading-focus-dark-mode-ios-contain-grid-discard` — decided by content, not role. A labelled
  container is `.ignore` when every child is hidden (as before), `.contain`
  when two or more *members* sit below it, and `.combine` otherwise. A member
  is a control type, a pressable node with something to announce (a label or
  a child not hidden), or a nested labelled container, which is Compose's
  merge boundary per clickable and per labelled node; the walk does not
  enter a member and stops at the second (`GrMobNode.holdsControls`,
  `grMobChildMode`). Nested named containers count so that Poll's results
  (named rows, no controls) are one stop per option and Wizard (one Next,
  a step's body) does not merge its step. PINInput's tap-catching row
  (unnamed, all children hidden) is not a member, so it still combines.
  `ios/verify`'s new census renders 21 bundled widgets in Go and holds every
  labelled container's shape to a table (`childmode.go` /
  `childmode.swift`; mutation-tested by removing the contain arm).
  On the simulator (iOS 26.5): "Budget" is a container whose every cell is
  a Button named "Amount, row 1, $1200.00" etc.; "Price" holds Slider
  "Minimum" $20 and "Maximum" $80; "Label colour" is not itself Selected,
  "blue" is. The round-four tests now reach cells, sliders and the ✕ by
  name; the range test drags the thumb, because XCUITest's
  `adjust(toNormalizedSliderPosition:)` reads the value as a percentage and
  did nothing on "$20". All 51 Tutorial UI tests pass (`testAudioPlayer`,
  which streams, failed once in the full run and passed alone). VoiceOver
  itself is still unheard: Accessibility Inspector or a device. Open
  questions left with it: Stepper's value is now read as its visible number
  between the buttons, the web's reading; a SliderRow's title Text and its
  slider both say "Minimum".

- **N-034** · raised `2026-0917-1935-pin-input-and-a-code-with-no-gaps`
  · closed 2026-09-29, `2026-0929-0058-next-list-escape-heading-focus-dark-mode-ios-contain-grid-discard` — half done, half declined on the session's
  recommendation (the user's decision; reopen to overrule).
  - `examples/signup` → `PINInput`: done. A passing submit now sends a code
    (the example states it, 246810, having no mail server) and a verification
    step takes six digits in `comps.PINInput` before "Account created". A
    wrong code is cleared with "That code is not the one we sent"; "Use a
    different address" returns to the form with its values kept. The step
    renders in `ctx.Scope("verify")` because PINInput holds hooks.
    `TestTheCodeStepRefusesAWrongCodeAndGoesBack`, and three tests now pass
    through the step. `docs/images/signup.png` is the form's mismatch error,
    which the step does not touch, so it was not retaken (its claims test
    passes).
  - `examples/chat` → `comps.MessageThread`: declined. The example exists to
    teach `core.For` and `core.Keyed`, which MessageThread hides, and the
    widget is taught by lessons 4.33 and 4.34 already; it also cannot grow to
    fill yet.

- **N-084** · raised `2026-0928-1917-next-list-overflow-check-ios-width-cap-sparkline-fade-reduce-motion`
  · closed 2026-09-28, `2026-0929-0058-next-list-escape-heading-focus-dark-mode-ios-contain-grid-discard` — the ✕ carries a new
  `core.PressKeepsFocus()`, a no-arg prop (`pressKeepsFocus: true` on the
  wire) that the web runtime turns into a `mousedown` preventDefault, so a
  press never blurs the field; the natives need nothing. Picked over a blur
  payload naming where focus went, which would put a node path in every blur
  for one widget. The ✕ also reports its own focus and blur as the field's, so
  Tab onto it is not a blur and Enter there discards. The fix exposed a second
  defect: the field was now focused when the discard removed it, and Chrome
  fires `blur` synchronously inside the removal, which re-entered Go with the
  removed field's positional ID (N-073's hazard, now firing): the next tap on
  the cell opened nothing. The runtime now drops any element event fired while
  it is mounting or applying a batch (`applyingTree`). Measured in headless
  Chrome with CDP's real mouse path on 4.37: 60, 120, 300 and 600ms holds all
  discard (before: 300 and 600 committed); Tab onto the ✕ outlasts the grace
  and Enter discards; return commits and lands on row 2; a 300ms tap on
  another cell commits and opens it. Pinned by
  `TestEditableGridDiscardIsOneFocusUnitWithTheField` and three runtime tests
  (the guard's mutation-tested).

- **N-081** · raised `2026-0924-1211-tutorial-overflow-sweep-web-floors-nested-scroll`
  · closed 2026-09-28, `2026-0928-1917-next-list-overflow-check-ios-width-cap-sparkline-fade-reduce-motion` — browser check 24. `wasm/verify/overflow.mjs` holds the
  sweep's reading (in the page) and its judgement (a pure function), and
  `overflow_test.mjs` reaches every rule with hand-built boxes. The check opens
  every lesson gen.go numbers from `tutorial.Chapters` (a new `lessons` field in
  the transcript) through the real site page's hash deep link, in the split at
  1280px and in the phone layout at 390 and 360, and fails on a box that
  escapes a parent that shows overflow, is cut off by one that hides it, runs
  past the screen's side, holds a word wider than itself, or is drawn smaller
  than its stated px size. Skipped: code editors, rotated layers, SVG
  internals, and inert subtrees (4.18's shut Drawer panel was the only finding
  on today's tree). 240 views in about a minute. Mutation-tested by reverting
  each fix of `2026-0924-1211` in turn: 1.1's stats row (escape), Avatar's
  FlexShrink(0) (squeezed 34 of 36 at 360), the field floors (Send and Show
  escape), the mount's overflow-wrap (6.8's and 4.11's text) and the nested
  Scroll rule (1.5 squeezed to 2px at all three views). Still first state only.
- **N-082** · raised `2026-0924-1211-tutorial-overflow-sweep-web-floors-nested-scroll`
  · closed 2026-09-28, `2026-0928-1917-next-list-overflow-check-ios-width-cap-sparkline-fade-reduce-motion` — `docs/images/tutorial-lesson.png` retaken with
  `wasm/shots/shoot.sh tutorial-lesson`; the card shows "Following" whole.
- **N-080** · raised `2026-0924-1211-tutorial-overflow-sweep-web-floors-nested-scroll`
  · closed 2026-09-28, `2026-0928-1917-next-list-overflow-check-ios-width-cap-sparkline-fade-reduce-motion` — seen on both natives, and SwiftUI had a defect.
  - Compose (the emulator at 411dp and, via `wm density 480`, at 360dp, reset
    after): 4.11's StaticMap frame takes a 318dp and a 266dp column and keeps
    its 180dp height; 1.1's avatar is round and the three stats sit inside
    the card; 1.5's short Scroll is 474px (158dp) inside its 1dp border; 4.3's
    avatars are round beside rows whose subtitle wraps.
  - SwiftUI (iPhone 17 Pro simulator, 402pt): 1.5's viewport is 158pt, 1.1's
    avatar 40×40, 4.3's 36×36. 4.11's map was **320pt wide at x 47, 13pt past
    its 306pt column** — `grMobDimension` drew a points Width as a rigid
    `frame(width:)`, which `GrMobMaxWidthLayout`'s narrowed proposal cannot
    shrink, and a percentage cap has no length to fold in. A points Width
    under a percentage cap is now a flexible frame (`minWidth: 0,
    idealWidth: w, maxWidth: w`, the `relativeCap` argument): 306pt, even
    margins. StaticMap is the only bundled node with that pair. Pinned in
    `TestSwiftCapsOutsideTheGrowFrame`; three new tests in
    `TutorialNativeFloorsUITests` (the map, the nested Scroll, the avatars),
    the map one seen failing on the old Swift at x 367 against 354.
  - The even crop under ContentModeFill is still unseen with a real picture:
    4.11's provider host is gone, which is the lesson's own subject.
- **N-025** · raised `2026-0916-1643-zero-basis-floor-area-fades-scatter-squares-android-look`
  · closed 2026-09-28, `2026-0928-1917-next-list-overflow-check-ios-width-cap-sparkline-fade-reduce-motion` — Sparkline's `Area` fades as AreaChart's does, 4D under
  the line's highest point to 0A at the bottom edge its area closes on
  (`areaFadeTo`, which `areaShape` now calls with the scale's zero), and keeps
  the flat 33 tint for a non-hex colour or no finite value.
  `TestSparklineAreaFadesTowardItsBottomEdge`; seen in headless Chrome on
  4.20. The natives already draw `LinearGradientFill` for AreaChart. (was #34)

- **N-016** · raised `2026-0916-1331-next-list-sweep-maxlines-chart-types-evenodd`
  · closed 2026-09-26 by the user, not done — the double-post claim was never
  reproduced in forty sessions of carrying it. A recurrence is a new item.
  (was #20)
- **N-036** · raised `2026-0918-0130-round-three-eight-widgets-and-what-a-text-node-cannot-do`
  · closed 2026-09-26 by the user, not done — a sixth low-hanging-fruit round
  with no candidates behind it. (was #46)

- **N-019** · raised `2026-0916-1410-chart-palette-and-canvas-gradients`
  · closed 2026-09-25, `/next-list` re-check. The one failure never came
  back: `2026-0923-1149` ran all Tutorial* classes, 48 tests with 0 failures,
  and that includes `TutorialChartsUITests.testChartsAreOneElementEachAndRedrawOnUpdate`
  (48 is the count of `func test` in ios/GrMobUITests/Tutorial*.swift). The
  original failure's reason was never captured, so a recurrence is a new item.

- **N-079** · raised `2026-0922-0440-next-list-radio-positions-browser-notify-fold-grid-scroll-ios-round-four`
  · closed 2026-09-23, `2026-0923-1149-next-list-slider-values-radar-centre-zero-basis-border-opacity-seen` — `comps.SliderRow` now states its readout as the
  slider's `core.AccessibilityValue` text (Format, or the default precision;
  nothing when Format returns ""). Both natives already honoured the text on
  any node (Compose's stateDescription, SwiftUI's accessibilityValue); the
  two web exporters' `ariaValue` gained a Slider arm that writes
  `aria-valuetext` alone, the input keeping its own value/min/max. Heard on
  the emulator's TalkBack: "$20, Minimum, Slider" and "$80, Maximum,
  Slider". On the simulator the combined "Price" element reads "$20, $80"
  and "$130, $130" after the push (`testSwatchesHexShortFormAndTheRangeThatCannotCross`
  asserts both); the inner sliders XCUITest synthesizes under the combine
  still say 10%/40%, which is N-078. Documented on `core.Slider`,
  `core.Style.AccessibilityValue` and docs/components.md.

- **N-077** · raised `2026-0922-0204-n076-logical-insets-hidden-fill-ios-carry-talkback-sweep`
  · closed 2026-09-22, `2026-0922-0440-next-list-radio-positions-browser-notify-fold-grid-scroll-ios-round-four` — Compose numbers a
  `selectableGroup`'s members by `layoutNode.placeOrder`, which restarts in
  every layout parent, so a grid of Rows was counted per Row (every heard
  number was one plus the count of lower places across both rows). Compose
  1.10's `setCollectionItemInfo` also overwrites a stated item info whenever
  the parent is a `selectableGroup`, so the radiogroup role no longer writes
  one: `RenderNode` states the group's `collectionInfo` and each radio's
  `collectionItemInfo`, counted in document order from the Go tree
  (`LocalGrMobRadioPositions`). Heard on the emulator: 5.9's swatches 1…8 of
  8 in order, and 4.16's RadioGroup "2 of 3". Pinned by
  `TestComposeStatesEachRadiosPlaceInItsGroup`.
- **N-029** · raised `2026-0917-0227-foldables-window-record-and-two-pane`
  · closed 2026-09-22, `2026-0922-0440-next-list-radio-positions-browser-notify-fold-grid-scroll-ios-round-four` — no person needed: CDP's
  `setDeviceMetricsOverride` takes a `displayFeature` and
  `setDevicePostureOverride` a posture, and browser check 23 drives lesson
  4.21 through a vertical hinge, the book posture, a tabletop hinge and none.
  It found that a segment change at an unchanged window size fires no
  `resize`, so the fold reached Go only on the next posture change; the
  runtime now also reports on the `(horizontal|vertical)-viewport-segments: 2`
  media queries. Mutation-tested by removing those listeners.
- **N-014** · raised `2026-0916-1157-next-list-charts-on-devices-tier-e-alarms-timezone`
  · closed 2026-09-22, `2026-0922-0440-next-list-radio-positions-browser-notify-fold-grid-scroll-ios-round-four` — the permission is granted over
  CDP (`Browser.grantPermissions`), so no person is needed. Browser check 22
  posts four notifications through the real runtime in headless Chrome and
  hears each real `Notification`'s "show": an immediate one at once, a
  scheduled one at its time, a sweep answering with that id alone, a
  swept timer never firing, another prefix's firing, and a second sweep
  reporting nothing. Mutation-tested by removing the sweep's `clearTimer` (the
  first version scheduled the swept post at +60s, which could never fire
  inside the check, and passed the mutant; it is now due between the sweep
  and the read).

- **N-076** · raised `2026-0921-2318-next-list-radio-arrows-readme-counts-theme-check-canvas-rtl-mirror`
  · closed 2026-09-22, `2026-0922-0204-n076-logical-insets-hidden-fill-ios-carry-talkback-sweep` — Left
  means leading, everywhere: the web now writes `padding-block`/`padding-inline`
  and `margin-block`/`margin-inline` (the runtime's `edgeLogicalCSS`,
  `htmlout.EdgeLogicalCSS`), matching Compose's `start` and SwiftUI's
  `leading`, and never a physical side for an inset; the code editor's gutter
  inset is `padding-inline-start` (the editor is `dir="ltr"`). The field names
  stay Left/Right, documented on `core.EdgeInsets` and the four side props.
  cssstyle.mjs models the logical pairs and refuses an element given both a
  physical and a logical name for one box; its CSSOM table gained six rows,
  replayed against Chrome by check 14. Browser check 21 now also reads a Left
  inset's computed side under each direction (mutation-tested by restoring
  the physical shorthand). BarChart's spacer Row is kept, its comment updated.

- **N-071** · raised `2026-0921-1057-comps-round-four-phase-4-charts`
  · closed 2026-09-21, `2026-0921-2318-next-list-radio-arrows-readme-counts-theme-check-canvas-rtl-mirror` — `core.CanvasMirrorsRTL`, an opt-in Canvas prop
  (`mirror: true` on the wire, only when set), reflects the drawing about its
  box's centre under RTL. Web and htmlout: `scale: var(--grmob-inline, 1) 1`
  on the `<svg>`, with `core.TranslateDirectionCSS` added on first use.
  Compose and SwiftUI: the viewport mirrored (`core.MirrorCanvasMapping`,
  restated as `CanvasViewport.mirrored` / `GrMobCanvasViewport.mirrored`)
  when the layout direction is RTL, held to `internal/canvasfixture`'s three
  mirrored cases by both native harnesses. Adopted by Line/Area, Bar
  (both orientations), Histogram, Scatter, Candlestick, Radar, Heatmap,
  Sparkline, Waveform and Rating's half star; Donut, Pie, Gauge, Funnel and
  QRCode stay fixed (`comps/canvas_mirror_test.go` is the census). Seen
  right under RTL in headless Chrome (4.20, 4.36) and on the Compose emulator
  with a per-app Arabic locale (4.20, 4.36's radar); browser check 21 pins
  the reflection, mutation-tested. SwiftUI type-checks and its geometry is
  verified, but it is unrun.
- **N-067** · raised `2026-0921-1019-comps-round-four-phase-2-inputs`
  · closed 2026-09-21, `2026-0921-2318-next-list-radio-arrows-readme-counts-theme-check-canvas-rtl-mirror` — a `radiogroup` now answers both arrow pairs on the
  web (Down/Right forward, Up/Left back, the horizontal pair mirrored under
  RTL, whatever the group's axis), in `handleCompositeKey`. One-axis
  composites still leave the cross pair to the page. Pinned in
  `wasm/verify/keynav_test.mjs` (dom.mjs only; not tried in a real Chrome on
  lesson 5.9).
- **N-063** · raised `2026-0921-0912-comps-round-four-phase-1-chat-family`
  · closed 2026-09-21, `2026-0921-2318-next-list-radio-arrows-readme-counts-theme-check-canvas-rtl-mirror` — README's chapter table restated (chapters 4, 5, 6
  were 14/6/5, are 37/9/8), and `examples/tutorial/readme_counts_test.go`
  now holds the table and both "N lessons across M chapters" sentences to
  `Chapters`. The plan doc's per-corner-radius entry is struck through.
- **N-075** · raised `2026-0921-1419-tutorial-light-dark-theme`
  · closed 2026-09-21, `2026-0921-2318-next-list-radio-arrows-readme-counts-theme-check-canvas-rtl-mirror` — browser check 20 (`wasm/verify/browser.mjs`)
  boots the site page at 1280px on lesson 1.2 and holds each pane's
  background and caption ink to the scheme under System on a dark OS, a
  click on Light, a reload with Light remembered (the head script's
  attribute before `<body>`, and RenderInitial's first tree), System again,
  and an OS change with no reload. Mutation-tested: removing boot()'s
  sendTheme and removing the head script's attribute each fail it.

- **N-055** · raised
  `2026-0919-1254-fold6-talkback-hid-harness-focus-after-navigation-inert-named-controls`
  · closed `2026-0919-2146-labelled-group-echo-on-compose` — the Stepper said its value
  twice on Compose ("2, Guests, 2"). (was #77)
- **N-056** · raised
  `2026-0919-1254-fold6-talkback-hid-harness-focus-after-navigation-inert-named-controls`
  · closed `2026-0919-2146-labelled-group-echo-on-compose` — a Drawer panel read
  "Notebook, Notebook". (was #78)

  Both were one bug: a labelled node merges its descendants, and Compose emits
  the label as a fake child beside the Texts rather than in place of them, so
  any child Text repeating the label or the stated value was spoken twice.
  `LocalGrMobGroupSaid` in `android/…/Renderer.kt` carries the nearest labelled
  ancestor's label and value text, and `GrMobText` clears the semantics of a
  Text that folds to either. Measured on the emulator's accessibility tree:
  the Stepper group's `'2'` TextView child and the panel's `'Notebook'`
  TextView child are both gone. Not the same fix as `LocalGrMobNamedControl`,
  which silences a *control's* whole content; a group's content stays readable
  apart from the echo.

- **N-026** · raised `2026-0917-0227-foldables-window-record-and-two-pane`
  · closed `2026-0919-2303-safe-insets-record-inert-codeeditor-sse-cleanup` — safe-area insets are a record. `core.SafeInsets`
  (`Top`/`Bottom`/`Left`/`Right`) is a field on `core.Window` rather than a
  record of its own: `Window` is `==`-comparable by design and dedupes on
  that, so insets ride the same `"window"` host event, the same dedupe and
  the existing `hooks.UseWindow` with no second pub/sub. Invalid insets are
  dropped on their own and the size kept, the same stance an unknown fold
  gets. Android reports `systemBars | displayCutout` — `safeDrawing` minus
  the IME, so the numbers match what its own `SafeArea` node applies — on an
  additive `OnGlobalLayoutListener` rather than
  `setOnApplyWindowInsetsListener`, which would displace the inset chain
  edge-to-edge and Compose depend on. iOS reads the root `GeometryReader`'s
  `safeAreaInsets`, which are the window's because the reader already
  ignores the safe area, and watches them as well as the size. The browser
  sends nothing (see N-061). Unrun on a device. (was #35)
- **N-059** · raised
  `2026-0919-1254-fold6-talkback-hid-harness-focus-after-navigation-inert-named-controls`
  · closed `2026-0919-2303-safe-insets-record-inert-codeeditor-sse-cleanup` — the premise was inverted, the leak was real. On this
  Compose version a nearer `focusProperties` does *not* beat an outer one:
  `fetchFocusProperties` walks up and the outermost wins, so RenderNode's
  head-of-chain placement was already right. What it cannot do is *reach*
  the CodeEditor's field — the walk takes `untilType = Nodes.FocusTarget`
  and stops at the first one it meets, and the field sits behind two scroll
  boxes that each delegate a focus target. An *editable* CodeEditor in a
  shut Drawer panel therefore stayed a hardware-keyboard Tab stop (a
  read-only one was saved by its own gate answering no). Fixed by reading
  `LocalGrMobInert.current` in the editor and conjoining it into the gate:
  `canFocus = !inert && (!readOnly || gate.open)`. Pinned by
  `TestComposeCodeEditorHonoursAnInertAncestor`. Still no bundled Inert
  subtree holds a CodeEditor, so it is unrun on a device. (was #81)
- **N-060** · raised `2026-0919-1421-rweb-serve-and-doctor-dev-server-check`
  · closed `2026-0919-2303-safe-insets-record-inert-codeeditor-sse-cleanup` — no upstream hook was needed after all. The constraint
  was self-imposed: `subscribe` queued the "hello" *into* the channel before
  registering it, which is what ruled out `SSEHub.Handler` and with it
  RWeb's on-close cleanup. Registering first and *broadcasting* the hello
  second keeps the same ordering guarantee — `mu` is held across both steps
  and across every broadcast, so no build can land in between — and lets the
  channel come from `Handler`, which unregisters it the instant the stream
  ends. The lingering channel and the "SSE Channel closed and drained"
  stdout line both go with it (the line came from the eviction closing a
  channel `sendSSE` was still reading; now the close happens after it has
  returned). The price is that hello reaches every open page, so
  `devclient.js` ignores a hello that tells it nothing.

Closures before the seed are written up in the session docs; the
most recent are in `2026-0919-1254-…` (#5, #62, #71, #75) and
`2026-0919-1118-…` (#7, #25, #70, #72, #73).
