import CoreGraphics
import Foundation
import ImageIO
import os

#if canImport(UIKit)
import UIKit
#else
import AppKit
#endif

// core.Image's bitmaps: fetched once, decoded off the main thread at the size
// their box draws them, and kept.
//
// # What this replaced
//
// GrMobImage fetched with URLSession and decoded with `UIImage(data:)` in
// its own `.task`, and kept the result in its own @State. Three costs came
// with that, none of them visible on a screen of small images:
//
//   - No cache of decoded images. A view built again (a List row scrolled
//     back, a screen popped back to) started from a spinner, fetched again
//     and decoded again. URLCache stores a response only when it is under
//     about 5% of the cache's disk size, so a photo was usually fetched
//     from the network again.
//   - No downsampling. `UIImage(data:)` decodes every pixel: a 12-megapixel
//     photo in a 40-point avatar was 48 MB of bitmap, per view showing it.
//   - Decoding on the main thread. `UIImage(data:)` is lazy, so the decode
//     ran when the image was first drawn, on the main thread, mid-frame.
//
// And a failed load spun forever: nothing was logged, and the spinner the
// view showed while loading stayed up.
//
// # The pieces
//
// ```
//   GrMobImage (Renderer.swift)
//     │ its box, from onGeometryChange, and its ContentMode
//     ▼
//   GrMobImageNeed ── pixels(for: natural size) → how many pixels it draws
//     │
//     ▼
//   GrMobImageLoader.image(for: src, need:)          main actor
//     ├ GrMobImageCache hit that covers the need ──▶ done, no fetch
//     ├ a load of src already running ─────────────▶ wait for it
//     └ fetch (URLSession.shared) ──▶ GrMobImageDecoder.decode
//                                      (detached: off the main thread)
//                                      └▶ into the cache, larger kept
// ```
//
// Android's Coil does the same three things (a memory cache, a decode at the
// layout size, off the main thread), so this is iOS catching up with the
// other native host rather than going its own way.

#if canImport(UIKit)
typealias GrMobPlatformImage = UIImage
#else
// The macOS arm exists only so ios/verify, which compiles the runtime for a
// macOS target, has a type to name and a decoder to run.
typealias GrMobPlatformImage = NSImage
#endif

/// Whether a Width or Height string states a size: anything but empty or
/// "auto", which is grMobDimension's own identity case.
///
/// Here rather than in Renderer.swift so GrMobImageNeed reads the same rule
/// GrMobImage's frame does: the axes this calls stated are the axes whose
/// frame takes the proposal, and so the axes whose laid-out length is the box.
func grMobIsStated(_ dimension: String?) -> Bool {
    guard let d = dimension else { return false }
    return !d.isEmpty && d != "auto"
}

/// How large a GrMobImage draws its bitmap, as the decoder needs to know it.
///
/// # The box
///
/// On an axis the node states (grMobIsStated), GrMobImage's frame takes what
/// it is proposed, so the length it is laid out at IS the box, whatever the
/// Width says: points, a percentage, a Row's squeeze, a Gallery's zoom. That
/// is why the box comes from onGeometryChange and not from the style. On an
/// axis the node does not state, the image is its own size there, which is
/// the natural size, and that axis is no bound at all (nil).
///
/// Each length is rounded up to a multiple of `bucket` points before it gets
/// here. The rounding errs towards more pixels, and it is what keeps a box
/// that moves a point or two from asking for a new decode.
///
/// # How many pixels
///
/// The displayed scale of the bitmap per axis, by ContentMode, against the
/// natural size `n` and the box `b`:
///
/// ```
///   mode     both axes bounded       one axis bounded   none
///   ----     ---------------------   ----------------   ----
///   fit      min(bw/nw, bh/nh)       b/n on that axis   whole
///   fill     max(bw/nw, bh/nh)       whole              whole
///   stretch  bw/nw and bh/nh         whole              whole
///   center   whole (it is never resized: its size is its pixels)
/// ```
///
/// The pixels wanted are the longer side of the bitmap at that scale, times
/// the display's scale and the node's own core.Scale when that magnifies.
/// "whole" is nil: decode every pixel, as before. Fit with one bound axis is
/// still a bound: a fitted image never exceeds the box on the axis that has
/// one. Fill and stretch with an unbounded axis follow a proposal this view
/// does not know, so they get every pixel.
///
/// What this cannot see is a magnification from an ancestor: a container's
/// core.Scale above 1 draws the image larger than its box. Every such scale in
/// the library is a transition at or under 1, and one above it costs a softer
/// picture while it lasts, not a wrong layout.
struct GrMobImageNeed: Hashable, Sendable {
    /// The box in points on each axis, nil where the node states no size.
    var width: CGFloat?
    var height: CGFloat?
    /// core.ContentMode as written; "" is fit, as grMobScaled reads it.
    var mode: String
    /// Device pixels per point.
    var displayScale: CGFloat
    /// The node's own core.Scale when it magnifies, else 1.
    var magnify: CGFloat
    /// False while a stated axis has no laid-out length yet (before the
    /// first layout). A load started then would decode for no box at all.
    var isReady: Bool

    /// The grain the box is rounded up to, in points.
    static let bucket: CGFloat = 64

    /// Rounds a laid-out length up to the next whole bucket, and a length
    /// of zero up to one: a box collapsed for a frame still decodes something
    /// rather than nothing, and grows from there.
    static func bucketed(_ length: CGFloat) -> CGFloat {
        guard length.isFinite, length > 0 else { return bucket }
        return (length / bucket).rounded(.up) * bucket
    }

    /// The need of a node with `style` and ContentMode `mode`, laid out at
    /// `laidOut` (already bucketed, nil before the first layout).
    init(style: GrMobStyle?, mode: String, laidOut: CGSize?, displayScale: CGFloat) {
        let statesWidth = grMobIsStated(style?.width)
        let statesHeight = grMobIsStated(style?.height)
        width = statesWidth ? laidOut?.width : nil
        height = statesHeight ? laidOut?.height : nil
        self.mode = mode
        self.displayScale = displayScale > 0 ? displayScale : 1
        magnify = max(style?.scaleFactor ?? 1, 1)
        isReady = laidOut != nil || (!statesWidth && !statesHeight)
    }

    /// Pixels on the bitmap's longer side for an image of natural size
    /// `natural`, or nil for every pixel. See the table above.
    func pixels(for natural: CGSize) -> Int? {
        guard natural.width > 0, natural.height > 0 else { return nil }
        let sx = width.map { $0 / natural.width }
        let sy = height.map { $0 / natural.height }
        let dx: CGFloat, dy: CGFloat
        switch mode {
        case "center":
            return nil
        case "fill":
            guard let sx, let sy else { return nil }
            dx = max(sx, sy); dy = dx
        case "stretch":
            guard let sx, let sy else { return nil }
            dx = sx; dy = sy
        default:
            // fit, absent, or a mode this build predates: grMobScaled draws
            // all three as fit.
            guard let s = [sx, sy].compactMap({ $0 }).min() else { return nil }
            dx = s; dy = s
        }
        let longer = max(natural.width * dx, natural.height * dy) * displayScale * magnify
        guard longer.isFinite else { return nil }
        // Up to a whole pixel, less a thousandth: 4000 × (64 / 4000) comes out
        // a hair over 64 in floating point, and is 64.
        return max(Int((longer - 0.001).rounded(.up)), 1)
    }
}

/// One decoded bitmap and what it was decoded for.
///
/// Immutable, so it is shared between views and threads freely; that is
/// what the @unchecked Sendable says.
final class GrMobDecodedImage: @unchecked Sendable {
    /// The bitmap, upright, with a point size of `natural` (see decode).
    let image: GrMobPlatformImage
    /// The upright pixel size of the source, EXIF orientation applied. The
    /// size the flex floor reads (GrMobImageSizes) and the aspect ratio
    /// grMobScaled draws with, whatever was decoded.
    let natural: CGSize
    /// The longer side the decode was asked for, in pixels.
    let pixels: Int
    /// The decoded bitmap's own pixel size, upright: `natural` when full,
    /// smaller when downsampled.
    let bitmap: CGSize
    /// Whether every pixel was decoded: covers any need.
    let full: Bool
    /// The bitmap's memory, the cache's cost.
    let bytes: Int

    init(image: GrMobPlatformImage, natural: CGSize, pixels: Int, bitmap: CGSize,
         full: Bool, bytes: Int) {
        self.image = image
        self.natural = natural
        self.pixels = pixels
        self.bitmap = bitmap
        self.full = full
        self.bytes = bytes
    }

    /// Whether this bitmap has the pixels `need` draws.
    func covers(_ need: GrMobImageNeed) -> Bool {
        if full { return true }
        guard let want = need.pixels(for: natural) else { return false }
        return pixels >= want
    }
}

/// Bytes to a GrMobDecodedImage with ImageIO.
enum GrMobImageDecoder {
    /// Decodes `data` with the pixels `need` asks for, or every pixel when it
    /// asks for at least as many as there are. Nil when the bytes are not an
    /// image ImageIO reads.
    ///
    /// One call for both cases, CGImageSourceCreateThumbnailAtIndex:
    ///
    ///   - `FromImageAlways` decodes the image itself, never a JPEG's
    ///     embedded thumbnail, which is small and often a different crop.
    ///   - `WithTransform` applies the EXIF orientation, so the bitmap is
    ///     upright and the platform image is always `.up`; UIImage(data:)
    ///     answered the same upright size.
    ///   - `ShouldCacheImmediately` decodes now, on this thread, which is the
    ///     point of calling it off the main one. Without it the bitmap would
    ///     decode lazily at first draw, on the main thread, as before.
    ///   - `MaxPixelSize` is left out for a whole decode, which ImageIO reads
    ///     as "as big as the image".
    ///
    /// The natural size comes from the header (no decode needed), swapped for
    /// orientations 5 to 8, which turn the picture a quarter. A source whose
    /// header has no pixel size is decoded whole and measured.
    ///
    /// # The platform image's size
    ///
    /// A whole decode keeps scale 1: a bitmap's points are its pixels, which
    /// is the CSS px of an `<img>` with no srcset and what this host has
    /// always drawn. A downsampled one is given the scale that keeps its
    /// point size at the natural size (pixels / natural, below 1), so nothing
    /// that reads the image's size sees a smaller picture. The rounding of
    /// the short side to whole pixels can still move its ratio (2000 × 30 at
    /// 300 pixels is 300 × 4.5 in proportion, 4 or 5 in pixels), which is
    /// why grMobScaled is handed `natural` for the aspect ratio rather than
    /// reading it off the bitmap.
    static func decode(_ data: Data, need: GrMobImageNeed) -> GrMobDecodedImage? {
        guard let source = CGImageSourceCreateWithData(
                  data as CFData, [kCGImageSourceShouldCache: false] as CFDictionary),
              CGImageSourceGetCount(source) > 0 else { return nil }
        let props = CGImageSourceCopyPropertiesAtIndex(source, 0, nil) as? [CFString: Any]
        let pw = (props?[kCGImagePropertyPixelWidth] as? NSNumber)?.intValue ?? 0
        let ph = (props?[kCGImagePropertyPixelHeight] as? NSNumber)?.intValue ?? 0
        let orientation = (props?[kCGImagePropertyOrientation] as? NSNumber)?.intValue ?? 1
        let header: CGSize? = pw > 0 && ph > 0
            ? ((5...8).contains(orientation) ? CGSize(width: ph, height: pw)
                                             : CGSize(width: pw, height: ph))
            : nil

        // Downsample only when the need is smaller than the image.
        var target: Int?
        if let header, let want = need.pixels(for: header), want < max(pw, ph) {
            target = want
        }
        var options: [CFString: Any] = [
            kCGImageSourceCreateThumbnailFromImageAlways: true,
            kCGImageSourceCreateThumbnailWithTransform: true,
            kCGImageSourceShouldCacheImmediately: true,
        ]
        if let target { options[kCGImageSourceThumbnailMaxPixelSize] = target }
        guard let cg = CGImageSourceCreateThumbnailAtIndex(source, 0, options as CFDictionary) else {
            return nil
        }
        let natural = header ?? CGSize(width: cg.width, height: cg.height)
        return GrMobDecodedImage(
            image: platformImage(cg, natural: natural),
            natural: natural,
            // The pixels asked for, not the ones ImageIO rounded to, so a
            // bitmap one pixel short of its own request still covers it and
            // is not decoded again on every appearance.
            pixels: target ?? max(cg.width, cg.height),
            bitmap: CGSize(width: cg.width, height: cg.height),
            full: target == nil,
            bytes: cg.bytesPerRow * cg.height)
    }

    /// The platform image for a decoded bitmap, sized `natural` points.
    static func platformImage(_ cg: CGImage, natural: CGSize) -> GrMobPlatformImage {
        #if canImport(UIKit)
        let scale = natural.width > 0 ? CGFloat(cg.width) / natural.width : 1
        return UIImage(cgImage: cg, scale: scale, orientation: .up)
        #else
        return NSImage(cgImage: cg, size: natural)
        #endif
    }
}

/// Decoded images by src: the largest decode of each that memory allows.
///
/// NSCache rather than a dictionary: it is thread-safe (GrMobImage reads it
/// in its body, the loader writes it from the main actor), it evicts by cost
/// past its limit, and on iOS it empties itself under memory pressure, which
/// a dictionary would need a notification observer for.
///
/// One entry per src, the largest decode, because a larger bitmap serves
/// every smaller box: a 40-point avatar and a 300-point profile header of
/// the same URL share the header's decode once it exists.
final class GrMobImageCache: @unchecked Sendable {
    static let shared = GrMobImageCache(costLimit: GrMobImageCache.defaultCostLimit)

    /// A sixteenth of the device's memory, at most 128 MB. Coil's default on
    /// Android is a quarter of the app's memory class; this is below it on
    /// purpose, being the second cache of the same bytes on a device whose
    /// system frameworks hold their own.
    static var defaultCostLimit: Int {
        Int(min(ProcessInfo.processInfo.physicalMemory / 16, 128 << 20))
    }

    private let cache = NSCache<NSString, GrMobDecodedImage>()

    init(costLimit: Int) {
        cache.totalCostLimit = costLimit
    }

    /// The decode kept for src, if any.
    func image(for src: String) -> GrMobDecodedImage? {
        cache.object(forKey: src as NSString)
    }

    /// Keeps `image` for src unless what is kept already has at least its
    /// pixels.
    func store(_ image: GrMobDecodedImage, for src: String) {
        if let kept = self.image(for: src), kept.full || (!image.full && kept.pixels >= image.pixels) {
            return
        }
        cache.setObject(image, forKey: src as NSString, cost: image.bytes)
    }
}

/// Fetches and decodes images for GrMobImage, sharing one load of a src
/// between every view that asks for it at once.
///
/// # Main actor
///
/// Its bookkeeping (the loads in flight, the counters) is touched only on the
/// main actor, where GrMobImage's `.task` runs, so it needs no lock. The work
/// is not: URLSession suspends the caller while it fetches, and the decode
/// runs in a detached task.
///
/// # Shared loads
///
/// Twenty rows showing one avatar ask for it in the same frame. The first
/// starts the load; the rest wait on it and take its result when it covers
/// their own need, which for one avatar in one list it does. A waiter whose
/// box is larger than the load's starts its own after it, and the larger
/// decode replaces the smaller in the cache.
///
/// A load runs to the end even when every view that asked has gone: its
/// result lands in the cache, where the next view to ask finds it. That costs
/// the rest of a decode for an image scrolled past quickly, and saves a fetch
/// for one scrolled back to.
///
/// # Failures
///
/// Logged (subsystem com.grmob, category Image) with the src and why: a src
/// that is not a URL, a fetch that failed, or bytes that are not an image,
/// with the HTTP status when there is one, which is usually the answer (a
/// 403 from a host that refuses the client, a 404 page that is HTML). The
/// bytes are decoded whatever the status, as a browser does: some hosts
/// serve a placeholder image with a 404.
@MainActor
final class GrMobImageLoader {
    static let shared = GrMobImageLoader(cache: .shared, session: .shared)

    let cache: GrMobImageCache
    private let session: URLSession
    private let log = Logger(subsystem: "com.grmob", category: "Image")

    /// Fetches and decodes started since this loader was made. Read by
    /// ios/verify, which pins the cache hits and the shared loads by them.
    private(set) var fetches = 0
    private(set) var decodes = 0

    /// The load of each src in flight, with a serial so a finished load
    /// clears only its own entry and not a later one's.
    private var inflight: [String: (serial: Int, task: Task<GrMobDecodedImage?, Never>)] = [:]
    private var serial = 0

    init(cache: GrMobImageCache, session: URLSession) {
        self.cache = cache
        self.session = session
    }

    /// A bitmap of src with the pixels `need` draws, or nil when it cannot be
    /// had (logged).
    func image(for src: String, need: GrMobImageNeed) async -> GrMobDecodedImage? {
        // A loop because a wait can end short of this need: then the cache is
        // read again, and another waiter may already have started the larger
        // load, which is waited on in turn rather than duplicated.
        while true {
            if let kept = cache.image(for: src), kept.covers(need) { return kept }
            guard let running = inflight[src] else { break }
            let got = await running.task.value
            // A failed load is not retried in the same breath: every view
            // waiting on it would start one, against a host that just failed.
            guard let got else { return nil }
            if got.covers(need) { return got }
        }

        serial += 1
        let mine = serial
        let task = Task { [need] () -> GrMobDecodedImage? in
            let image = await self.load(src, need: need)
            if let image { self.cache.store(image, for: src) }
            // Cleared here rather than by the caller, so the entry is gone
            // before any waiter resumes and reads `inflight` again.
            if self.inflight[src]?.serial == mine { self.inflight[src] = nil }
            return image
        }
        inflight[src] = (mine, task)
        return await task.value
    }

    /// One fetch and one decode, no cache.
    private func load(_ src: String, need: GrMobImageNeed) async -> GrMobDecodedImage? {
        guard let url = URL(string: src) else {
            log.error("image \(src, privacy: .public): not a URL")
            return nil
        }
        fetches += 1
        let data: Data
        let response: URLResponse
        do {
            (data, response) = try await session.data(from: url)
        } catch {
            log.error("image \(src, privacy: .public): fetch failed: \(error.localizedDescription, privacy: .public)")
            return nil
        }
        decodes += 1
        let decoded = await Task.detached(priority: .userInitiated) {
            GrMobImageDecoder.decode(data, need: need)
        }.value
        guard let decoded else {
            let status = (response as? HTTPURLResponse).map { " (HTTP \($0.statusCode))" } ?? ""
            let type = response.mimeType ?? "no type"
            log.error("image \(src, privacy: .public): \(data.count) bytes of \(type, privacy: .public)\(status, privacy: .public) are not an image")
            return nil
        }
        // Debug level: not kept by default, and shown by
        //   log stream --level debug --predicate 'subsystem == "com.grmob"'
        // which is how a device run sees what each box was decoded at.
        log.debug("image \(src, privacy: .public): \(Int(decoded.bitmap.width))×\(Int(decoded.bitmap.height)) of \(Int(decoded.natural.width))×\(Int(decoded.natural.height))")
        return decoded
    }
}
