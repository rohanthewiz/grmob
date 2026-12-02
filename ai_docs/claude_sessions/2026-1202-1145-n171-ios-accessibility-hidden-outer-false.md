# N-171: AccessibilityHidden hid nothing on iOS; an outer `accessibilityHidden(false)` wins

Session: `43f9886b-22fb-4e32-b373-f003148ec13c`
**Date:** 2026-12-02 → 11:45 · **Branch:** master (b00ce43 → this commit)

## Ask

The user pasted N-171: on iOS a flipped comps.Gallery card's front picture
was still found by XCUITest after Details, though the hidden face carries
AccessibilityHidden and Inert. Unchecked were whether the hidden
container's labelled Image re-exposed itself in Renderer.swift, and whether
the web and TalkBack hid it. Then `/sw`.

## 1. Reproduce: it is not the Gallery

A temporary probe in TutorialGallerySwipeUITests (removed) dumped
`app.debugDescription` after Details. Not only the front picture was there:
cards 2-5 (non-current layers, themselves AccessibilityHidden) with their
pictures and captions, and the hidden tap-zone row's zones as unlabelled
Buttons. A second probe opened lesson 4.18: a shut Drawer's ✕ and
destinations were in the tree too, at x = −254. So hidden subtrees leaked
everywhere, contrary to the N-099 doc's note that the Drawer's hidden
layers "cannot be queried".

Dead ends, each measured: the environment-propagated hide
(`hidden || underHidden` on every descendant) changed nothing; disabling
GrMobSwipePan changed nothing.

## 2. Root cause, in plain SwiftUI

A throwaway xcodegen app (`CODE_SIGNING_ALLOWED NO`, app + ui-testing
target) with no grmob code, counting XCUITest matches per row:

| inside | outside | found |
| --- | --- | --- |
| `Text.hidden(true)` | VStack, nothing stated | no |
| `Text.hidden(true)` | `VStack.hidden(false)` | yes |
| `VStack.hidden(true) > Text` | `VStack.hidden(false)` | yes |
| `Text.hidden(true)` | two levels of `.hidden(false)` | yes |
| `Text.hidden(true).hidden(false)` | (one view) | yes |
| `Text.hidden(true)` | `.hidden(true, isEnabled: false)` | no |
| `VStack > Text` | `.hidden(true, isEnabled: true)` | no |

SwiftUI settles `accessibilityHidden` by the outermost value stated. Since
N-106 (2026-10-10) `grMobAccessibility` put `.accessibilityHidden(hidden)`
on every node (hidden became an argument so a flip keeps the view's
identity), and its comment called `false` the identity. Every shown node,
the root first, re-exposed everything hidden below it.

A second throwaway app rendered a Go-generated tree (a scratch module with
`replace github.com/rohanthewiz/grmob => <repo>`, `render.New(...).RenderInitial()`,
embedded as a Swift raw string) through a copy of `ios/GrMob/Runtime/*.swift`
(it imports nothing from the Go framework). Seven hidden shapes all leaked,
even a bare hidden Text, and still did with a second `hidden(true)` added at
RenderNode's outermost layer, which is what pointed at an ancestor.
An `EXP` launch variable switched layers off via `AnyView` so one build ran
every bisect step.

## 3. The fix

`GrMobHidden` (GrMobStyle.swift), applied where `.accessibilityHidden(hidden)`
was:

```swift
if #available(iOS 18.0, macOS 15.0, *) {
    content.accessibilityHidden(true, isEnabled: hidden)
} else {
    content.accessibilityHidden(hidden)
}
```

`isEnabled: false` is SwiftUI's own "no effect", and the modifier type is
the same in both states, so N-106's identity holds (a plain `if hidden`
branch would rebuild the Drawer on every open, the N-106 bug). macOS 15 in
the check only because ios/verify typechecks for macOS 14. iOS 17 has no
such form and keeps the old one: N-175.

## 4. What VoiceOver reaches, and why XCUITest cannot say for the Gallery

With the fix the Drawer's layers behaved in XCUITest, but the Gallery's
pictures were still found. Plain SwiftUI again: XCUITest lists every view
under a container that is an element of its own
(`accessibilityElement(children: .contain/.combine)`), hidden or not, even
a leaf that itself says `hidden(true)`, and even the merged parts of a
`.combine`. comps.Gallery's root is such a group ("Gallery").

So the probe app got an in-app walk of UIKit's accessibility containers
(from each window: stop at `accessibilityElementsHidden`, report
`isAccessibilityElement`, else descend `accessibilityElements`, the
element-at-index API, or subviews), shown in a tiny Text that XCUITest
reads. Over a controlled `comps.Gallery{State: {Flipped: true}}` with
Details, under the fade and the turn:

- unfixed: `Eleven | Show picture | d11 | Eleven Details | Eleven | d11 |
  g11x front | 2 of 2, Eleven b | …` (the back, then the front's title,
  description and picture, then the off-stage card; plus `<nil>` tap zones)
- fixed: the back, then the nav controls. Nothing else.

## 5. Web and TalkBack (the item's other unchecked half)

- **Web:** a scratch CDP script (headless Chrome 152, the tutorial's wasm
  build, LIVE_PAGE's boot with a `route` host event to 4.41) read
  `Accessibility.getFullAXTree`. Front: card 1's picture exposed, card 2's
  absent even as an ignored node. After clicking Details: the front picture
  gone, "Show picture" exposed. The runtime removes `aria-hidden` rather
  than writing `"false"`, and an ancestor's `aria-hidden="true"` cannot be
  undone below it anyway.
- **TalkBack:** GrMob_Foldable, the 10:22 install (after the last Gallery
  change). `uiautomator dump` on 4.41: the front shows card 1 only; after
  Details the back alone (Show picture, description, the Details rows),
  under Fade and under Turn (the Turn segment `checked="true"`). Compose's
  `clearAndSetSemantics {}` prunes the subtree.

## 6. A side effect: frames beside hidden text (N-174)

The full UI suite (77 tests) with the fix: 68 passed. Of the 9 failures,
five were the mobileapp/todoapp tests (the framework holds the tutorial),
two flaked and passed on rerun (AlarmNotify relaunch sweep, RoundFour's
reaction chip; both also passed on the unfixed runtime), and two were the
fix's: StockTicker's glide speed came out at half the expected.

The glide was right (one copy's width per 15s). The "Stock prices" group's
frame had grown from 1085pt to 2194pt: with the hidden copy now out of the
tree, its text is folded into the labelled copy's frame. The same in UIKit's
`accessibilityFrame`, i.e. the VoiceOver focus ring: the Gallery's current
card went from 354 to 724pt. Narrowed in the runtime-copy app:

- hidden Text merges into the adjacent labelled element (a `.contain`
  group, a `.combine` group, or a single labelled cell; before or after it);
  hidden boxes with no text do not;
- the plain `if hidden` branch merges the same, so it is not `isEnabled:`;
- dropping the box styling, the text styling, or RenderNode's wrappers
  did not stop it; removing GrMobLoop's TimelineView fixed the Gallery card
  but not the plain rows;
- no plain SwiftUI arrangement tried (HStack, a custom Layout, ForEach in a
  Layout, TimelineView wrappers) reproduces it.

Stopped there; raised as N-174. What is read is right, only the ring is
large. The StockTicker glide tests now take their width from the first
copy's quotes (`quoteSpan`), which is what their comment always meant.

## 7. Tests and pins

- `ios/GrMobUITests/TutorialHiddenSubtreeUITests.swift` (new; `xcodegen
  generate`): 4.18 shut (screen in, ✕ and Starred out), open (✕ and
  Starred in, "Showing …" and ☰ out), shut again by the ✕. Passes with the
  fix; on the old modifier it fails at "a shut drawer's ✕ is in the
  accessibility tree".
- `mobile/verify/viewidentity_test.go`: the N-106 pin now looks for
  `.modifier(GrMobHidden(hidden: hidden))`; new
  `TestAShownNodeStatesNothingAboutHiding` reads GrMobHidden's body
  (`swiftTypeBody`, anchored at `private struct GrMobHidden: ViewModifier`):
  the isEnabled form, no `if hidden`, the one-argument call once and only
  after the `#available`, and exactly one computed-flag
  `.accessibilityHidden(` in the file.
- TutorialGallerySwipeUITests: the Turn test's "Not asserted" note now says
  why (XCUITest under a labelled group), pointing at the new test's doc.
- `go test ./...` clean; `ios/verify/run.sh` all OK (including the WMO
  Release build); StockTicker's four UI tests pass.

## Learned

- **`accessibilityHidden(false)` is not the identity in SwiftUI.** The
  outermost stated value wins. `accessibilityHidden(_:isEnabled:)` (iOS 18)
  is the no-effect form.
- **XCUITest is not VoiceOver's tree under a labelled container.** It lists
  everything below an `accessibilityElement(children:)` element, hidden or
  not. A walk of the UIAccessibilityContainer API inside the app is the
  closer proxy, and it discriminates (it showed the leak on the unfixed
  runtime and its absence after).
- **The runtime renders without Go.** `ios/GrMob/Runtime/*.swift` imports
  nothing from the framework, so a throwaway app can render any Go tree
  (generated by a scratch module) through a copy of it, and bisect with an
  `EXP` launch variable and `AnyView`, a few minutes per build.
- The scratch SwiftUI app needs `iOS: "18.0"` to use the isEnabled form; a
  regenerated project can run a stale UI-test bundle once (rerun).

## Files

- `ios/GrMob/Runtime/GrMobStyle.swift` (GrMobHidden, grMobAccessibility's doc)
- `ios/GrMobUITests/TutorialHiddenSubtreeUITests.swift` (new)
- `ios/GrMobUITests/TutorialStockTickerUITests.swift` (`quoteSpan`)
- `ios/GrMobUITests/TutorialGallerySwipeUITests.swift` (note only)
- `mobile/verify/viewidentity_test.go`
- `ai_docs/todo/next-list.md`

## Next

Closed: N-171. Declined: None. Raised: N-174, N-175.
Deferred: None. Promoted: None. Moved: None.
Updated: N-004, N-066. Full list: `ai_docs/todo/next-list.md`.
