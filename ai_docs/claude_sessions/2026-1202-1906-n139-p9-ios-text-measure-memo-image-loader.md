# N-139 P9: the iOS min-content memo and the image loader

Session: `cb2d325d-a118-4981-a530-b9049c9490c3`
**Date:** 2026-12-02 → 19:06 · **Branch:** master (c97f5a6, then this commit)

## Ask

Next-list item N-139 (host and library hot spots, plan P6–P9) was pasted
after a `/clear`. P6, P7, P8a, P8c and P8d had landed, and P8b is a deferred
decision, so the work was P9, the two iOS rows of
`ai_docs/plans/reliability-performance-convenience.md`:

- **P9a.** Min-content text is re-measured for every Row on every body
  evaluation. Memoise `measure` by run, size and weight, and cache the
  `CTFont`.
- **P9b.** Images have no decoded cache and no downsampling. Use an
  `NSCache` keyed by src and `CGImageSourceCreateThumbnailAtIndex` at the box
  size, off the main thread. A failed load also spins forever with no log.

Then `/sw`.

## 1. P9a: `GrMobTextMeasure`

The floor is asked for in FlexChildren's body, once per child of every Row,
and `width(of:)` recurses. So a Text under three nested Rows is typeset by
all three on every pass, and each word cost a CTFont built from a descriptor
plus a CTLine.

Baseline from a scratch benchmark (40 six-word Texts, three nested Rows,
the runtime compiled `-O` for macOS): **9.0 ms a pass**, about 12 µs a word.

- Run memo plus a font cache: 0.46 ms. Most of what was left was
  `runs(of:)` re-splitting every string.
- A whole-string memo on top: **0.1 ms**, with the same widths (same
  checksum).

`GrMobTextMeasure` (in GrMobMinContent.swift) holds both memos, keyed by
text, point size and weight trait. The face is the system font, so it is not
in the key. The class also keeps the CTFonts it builds.

- **Bound:** each memo empties past 4,096 entries. This is a cliff, not an
  LRU: a lookup stays a dictionary read, and a refill costs one pass at the
  old price.
- **Lock:** an NSLock. Every caller is on the main thread today. ios/verify
  measures too.
- **Code moves:** `measure` and `textWidth` route through it. `typeset` and
  `systemFont` are no longer private, so the memo can call them.

Pin: `checkTextMeasureMemo` (ios/verify/mincontent.swift) counts typesets:

- a repeat costs none;
- a new size or a new weight costs one each;
- a phrase typesets only its new words;
- a run cleared by the cliff is typeset again;
- a second walk of a tree typesets none.

## 2. P9b: `GrMobImageLoader.swift`

### The pieces

| Piece | What it does |
|---|---|
| `GrMobImageNeed` | The box: the laid-out size on each axis the node states (`grMobIsStated`, moved here from Renderer.swift). It is rounded up to 64 pt and is not ready until the first layout. `pixels(for: natural)` turns it into the longer side to decode, by ContentMode: fit uses `min` of the axis scales (one bounded axis is enough), fill uses `max` (needs both), stretch scales per axis, and center always decodes whole. That is multiplied by the display scale and by the node's own core.Scale when it is above 1. It rounds up with a 0.001 tolerance, because 55/400 × 400 is a hair over 55. |
| `GrMobImageDecoder` | Calls `CGImageSourceCreateThumbnailAtIndex` with FromImageAlways, WithTransform (EXIF orientation) and ShouldCacheImmediately, plus MaxPixelSize only when downsampling. The natural size comes from the header, swapped for orientations 5–8. A downsampled UIImage gets scale = pixels / natural, so its point size stays the natural size. |
| `GrMobDecodedImage` | Immutable. Holds the image, the natural size, the pixels asked for (not the ones ImageIO rounded to), the bitmap size, `full` and the byte cost. `covers(need)` says whether it has enough pixels. |
| `GrMobImageCache` | An NSCache by src that keeps the largest decode. The cost limit is a sixteenth of physical memory, at most 128 MB. |
| `GrMobImageLoader` | @MainActor. Loads in flight are shared by src, with a serial so a finished load clears only its own entry. A waiter whose box is larger starts its own load after the shared one. A failure is not retried by the waiters. Failures are logged as errors in com.grmob/Image with the HTTP status and MIME type. Each decode is logged at debug level as bitmap vs natural. Bytes are decoded whatever the HTTP status, as a browser does. |

### GrMobImage (Renderer.swift)

- Reads `@Environment(\.displayScale)` and gets its box from
  `onGeometryChange`, bucketed inside the transform so the action fires
  only when a bucket changes.
- `.task(id: GrMobImageRequest(src, need))`. When a picture is already up,
  a larger decode waits 150 ms for the box to settle.
- The first body draws `GrMobImageCache.shared.image(for: src)` when the
  view has no load of its own yet.
- A failed src draws `Color.clear.frame(width: 0, height: 0)`, not
  `Color.clear`, because Color.clear is greedy on an unstated axis.
- With no src it still shows the spinner, which was the documented behaviour.
- It records `image.natural` for the flex floor.
- `grMobScaled` takes the natural size and uses
  `aspectRatio(natural ratio, contentMode:)` for fit, fill and default.
  Without it, a downsampled 2000 × 30 banner (300 × 4.5 → 4 or 5 px) would
  move its ratio by about 11%.
- The `GrMobPlatformImage` typealias moved to the new file.

### Pins

- **ios/verify/images.swift** (new, added to run.sh). Its tests:
  - the bucket and the need table;
  - real PNG and JPEG bytes from ImageIO: downsampled to 64 × 16 while
    keeping a 400 × 100 point size, a whole decode, EXIF orientation 6 as
    100 × 400 upright, 144 DPI still 400 × 100, HTML bytes as nil;
  - `covers`, and the cache keeping the larger decode;
  - the loader over `data:` URLs: cache hits, a larger box fetching again,
    20 concurrent asks making 1 fetch, a larger box joining a smaller load
    making 2, a failure answered nil to three waiters with one fetch, and a
    non-URL.

  The async half spins the main run loop (`awaitMain`).
- **mobile/verify/imagefloor_test.go**: the natural-size pin now reads
  `record(image.natural, for: src)`. New
  `TestIOSImagesLoadThroughTheSharedLoader` pins the view's wiring: loader,
  need from the laid-out box, bucketed geometry, cached first body, natural
  size to grMobScaled, and no `GrMobPlatformImage(data:`.

Mutations, each run on a copy of the runtime in the scratchpad:

| Mutation | What failed |
|---|---|
| walk bypassing the memo | `checkTextMeasureMemo` |
| no run memo | `checkTextMeasureMemo` |
| size missing from the key | `checkTextMeasureMemo` |
| no cache check | the loader checks |
| no shared loads | the loader checks |
| no float tolerance | the 55/400 case, after that case was added |
| cache keeping the last decode | the cache check |
| no WithTransform | the orientation check |

One false failure along the way: an NSImage's representation reports its
point size as pixels on macOS, so the harness reads `bitmap` instead.

## 3. On the simulator (iPhone 17 Pro, iOS 26.5)

- **Tutorial.** Rebuilt the framework from `./examples/tutorial`, ran
  `xcodegen generate` (needed for the new file), then built and installed.
  On lesson 4.41 the five 900 × 600 picsum photos decode whole: a 384 × 448
  pt stage filled at 3× needs 2,016 px.
  `TutorialGallerySwipeUITests` passed 6/6, including the zoom (a box that
  grows), RTL and the turn flip.
- **Throwaway app.** A Go tree printed by `render.New(...).RenderInitial()`
  from a scratch module (`replace` → repo, `go 1.26.8` for the toolchain
  switch), rendered by an xcodegen app over a copy of the runtime, with
  images from `python3 -m http.server` on localhost. Results:
  - a 3000 × 2000 JPEG fitted in an 80 pt box: **384 × 256** decoded
    (0.4 MB of bitmap instead of 24 MB);
  - the same filled into 100% × 120 pt: 1152 × 768;
  - a 2000 × 30 banner in 300 × 60: 960 × 14, drawn 4.5 pt tall;
  - an unsized 200 × 100: whole;
  - a 404: logged as "335 bytes of text/html (HTTP 404) are not an image",
    and the box drew empty over its grey background;
  - after unmounting and remounting, only the failed src was fetched again
    (6 fetches in all).
- **HEAD comparison.** The same app built over HEAD's runtime laid out
  identically, apart from the 404 box (HEAD: a spinner forever). The 80 pt
  fit now shows the source's faint grid lines, which the old full-size GPU
  downscale averaged away.
- Raised **N-178** from that run: an unsized image draws at the column's
  width on HEAD too, against GrMobImage's own doc.
- **Cleanup.** Both throwaway apps uninstalled. The http server and the log
  stream stopped. The tutorial build stays installed.

## Checks run

- `ios/verify/run.sh`: everything passed, including the whole-module
  (Release) compile and the iOS SDK app-layer typecheck.
- `go test ./...`: passed.
- An xcodebuild for the simulator: no new warnings.

## Not checked

- No physical device. Memory pressure (NSCache purging) is unobserved.
- A box growing past its decode (rotation, a Gallery zoom of a large photo)
  re-decoding after the 150 ms settle is not seen on a device. Lesson 4.41's
  photos decode whole, so its zoom does not exercise it.
- An ancestor's core.Scale above 1 enlarges an image past its decode. This
  is documented as a softer picture, not measured.
- The text memo's gain was measured on the Mac, not on a phone.

## Next

Closed: None. Declined: None. Raised: N-178. Deferred: None. Promoted: None.
Moved: None. Updated: N-139 (P9a and P9b landed; only P8b remains). Full
list: `ai_docs/todo/next-list.md`.
