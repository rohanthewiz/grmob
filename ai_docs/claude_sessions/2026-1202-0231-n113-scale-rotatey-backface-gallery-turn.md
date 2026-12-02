# N-113: core.Scale, core.RotateY and core.BackfaceHidden on all four targets, and Gallery's turn flip

Session: `7a63aaf3-6c8f-4863-a9e0-1e8b28fbd04a`
**Date:** 2026-12-02 ~01:55 → 02:31 · **Branch:** master (a765822 → this commit)

## Ask

The user pasted Next-list item N-113: core's paint transforms stop at Rotate
and Translate, so a 3-D card flip (rotation about the vertical axis, in
perspective) and a real zoom (a scale, plus pinch) were missing. Built the
transforms, used them in `comps.Gallery`, and left pinch as a new item.

## 1. Design

- **`core.Scale(f)`**: uniform, about the centre. Its initial value is 1,
  so zero is stored as `core.ScaleNone` (-1), Opacity's sentinel rule. A
  negative factor clamps to zero (a reflection is MirrorsRTL's or
  Rotate(180)'s job). NaN and ±Inf are unset. `Style.ScaleFactor` is the
  reference reading.
- **`core.RotateY(deg)`**: a turn about the vertical centre line through a
  fixed `core.TurnPerspective` of 1000 (px/dp/pt). It is a constant, not an
  argument, because CSS's perspective() cannot be relative to the box and the
  only consumer is a card. Leading-relative, like Translate: positive sends
  the trailing edge away.
- **`core.BackfaceHidden()`**: not drawn while the node's own angle has a
  negative cosine (`Style.TurnedAway`). Ancestors' turns do not count. On
  the web it also keeps the 3-D transform written at 0. Otherwise a turn to
  or from 0 interpolates against `none`, whose identity perspective flattens
  the visible half. This was the reason for a separate flag rather than
  always hiding backs or using a sentinel for "declared zero".
- **One order on every target**, outside in: translate, spin, turn,
  reflection, rotate, scale (core/turn.go's header). A scaled card turns
  over as a bigger card.
- Merges: Scale "non-zero wins" both ways (as Opacity), RotateY as Rotate,
  BackfaceHidden one-way (as MirrorRTL).

## 2. Per target

- **htmlout / WASM**: functions in the `transform` list,
  `perspective(1000px) rotateY(calc(var(--grmob-inline, 1) * Ndeg))` first
  (`htmlout.TurnTransform`; the runtime's `TURN_HEAD` is pinned to it) and
  `scale(N)` last, plus `backface-visibility:hidden`. A turn brings the
  direction rule. Scale is in the list rather than the `scale` property,
  which a Canvas owns.
- **Compose**: `Modifier.scale` innermost; a `TurnElement`/`TurnNode`
  layout node between SpinElement and MirrorElement with a layer's
  `rotationY` (negated under RTL), `cameraDistance = 1000 × density / 72`,
  and alpha 0 while turned away. The 72 comes from the Compose 1.10
  bytecode (javap): the scope's cameraDistance goes unchanged to
  RenderNode.setCameraDistance, which is in Skia inches at 72 pt each.
  `animatedStyle` now eases Rotate, RotateY and Scale. **Rotate used to
  snap on Compose** while the other targets eased it.
- **SwiftUI**: `GrMobTurn`, a GeometryEffect built by hand from CSS's matrix
  (rotation3DEffect's perspective is relative to the view's size). It is the
  first modifier inside `GrMobMotion`, so grMobBox's chain does not grow
  (the Release-build compiler limit). SwiftUI mirrors a GeometryEffect under
  RTL, so it gets the leading rule with no code.

## 3. Findings while verifying

- **SwiftUI draws a singular ProjectionTransform as the identity.** Rendered
  with ImageRenderer, a zero-scale view filled all of its pixels, while
  `.scaleEffect(0)` and a 1e-6 factor drew none. A collapsed back face and
  `Scale(0)` would have drawn at full size, so GrMobTurn floors at
  `vanish = 1e-6`.
- **Compose's rotationY sign matches CSS** (`ROTATION_Y_SIGN = 1`; Skia's
  camera turns about -y).
- **Depth matches to the pixel.** A temporary probe atop 4.41 (reverted): a
  200 × 100 dp card at RotateY(40) on GrMob_Foldable (density 2.625) drew
  edges of 281 and 247 px and a width of 404 px. CSS's formula gives 280.5,
  246.6 and 403.8. Under `set-app-locales ar` the edges swapped (247 left,
  281 right). The locale was reset afterwards.
- **iOS keeps a flipped card's front picture in the accessibility tree,**
  under the crossfade too, so the turn did not cause it. Raised as N-171.

## 4. comps.Gallery: `GalleryFlipTurn`

- `turnFrame` gives each face its own turning layer (RotateY,
  BackfaceHidden, the flip's Transition) holding a whole frame
  (`frameStyle`: clip, fill, radius, shadow, CardStyle), so the corners and
  the shadow turn. The front goes 0 → 180 and the back -180 → 0. The turn
  is on a wrapper because the frame's single Transition is the zoom's.
- facePose adds only AccessibilityHidden and Inert under the turn.
- At the turn's widest the near edge is about 17% taller than the card, so
  the stage's Overflow clips it for a few frames (seen; documented).
- Zoom's doc now says why Scale does not make it a magnification: there is
  no pinch or pan (N-172).
- Lesson 4.41 has a "Turn" segment and a paragraph on it.

## 5. Seen

- **Headless Chrome**: wasm/shots' shot.mjs with scratch scripts. They
  route by `GrMobWASM.HostEvent("route", {lesson:"4.41"})`, wait for the
  mode switch's own transitions, tap Details, then pause
  `document.getAnimations()` at 0/30/45/60/80/100%. The front turns with the
  right edge receding, the back comes round readable, and the end state is
  clean.
- **Emulator**: `animator_duration_scale 30` (put back to 1) and screencaps
  through the turn. Same direction and sequence.
- **iOS simulator**: `testTheTurnFlipShowsOneFaceAtATime` passes. At rest the
  picture shows, which proves the top-layer back at -180 vanishes in the
  real app. Flipped shows the back; Show picture returns the front.

## 6. Tests and pins

- core/turn_test.go, htmlout/turn_test.go, comps
  `TestGalleryTurnTurnsBothFacesTogether`.
- wasm/verify: rotate_test.mjs (5 new), totality FULL_STYLE (+3 fields),
  scale_test.go (sentinel on three runtimes),
  `TestRuntimeTurnTransformMatchesHTMLOut`.
- mobile/verify/turn_test.go: parsers, Compose layer order, SwiftUI
  placement, both perspective constants against Go's.
- ios/verify/turn.swift (wired into run.sh and main.swift): the matrix
  against CSS's formula, the RTL direction by rendering, and nothing drawn
  for a hidden back or a zero scale. Break-tested with vanish = 0 (3
  failures).
- Census fixes: `turn.go` added to the style-props apidoc topic; the Go file
  count went 795 → 800 in repowalks_test.go and timings_test.go; docs/api
  regenerated.
- Results: `go test ./...` passes, 740 node tests pass, ios/verify/run.sh
  passes (Release build included), compileDebugKotlin passes.

## Files

- New: `core/turn.go`, `core/turn_test.go`, `htmlout/turn_test.go`,
  `ios/verify/turn.swift`, `mobile/verify/turn_test.go`,
  `wasm/verify/scale_test.go`
- `core/style.go`, `core/style_equal_gen.go`, `htmlout/export.go`,
  `wasm/grmob-runtime.js`
- `android/.../GrMobStyle.kt`, `android/.../Renderer.kt`,
  `ios/GrMob/Runtime/GrMobStyle.swift`
- `comps/gallery.go`, `comps/gallery_test.go`,
  `examples/tutorial/chapter4.go`
- `ios/GrMobUITests/TutorialGallerySwipeUITests.swift`,
  `ios/verify/main.swift`, `ios/verify/run.sh`
- `wasm/verify/{jstable,repowalks,timings}_test.go`,
  `wasm/verify/{rotate,totality}_test.mjs`
- `internal/apidoc/packages.go`, `docs/api/*`, `docs/components.md`,
  `docs/concepts/styling-and-theming.md`, `ai_docs/todo/next-list.md`

## Next

Closed: N-113. Declined: None. Raised: N-171, N-172.
Deferred: None. Promoted: None. Moved: None.
Updated: None. Full list: `ai_docs/todo/next-list.md`.
