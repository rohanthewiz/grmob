// Checks for GrMobImageLoader.swift: the pixels an image box needs, the
// ImageIO decode at that size, the cache that keeps the larger decode, and the
// loader's cache hits, shared loads and failures (N-139 P9b).
//
// # Why this can run here
//
// The loader is UI-free: GrMobImageNeed is arithmetic, the decoder is ImageIO,
// and the loader fetches through URLSession, which reads `data:` URLs without
// a network. So real PNG and JPEG bytes are made here with ImageIO, served as
// data URLs, and the whole path from src to bitmap runs on macOS. What does
// not run here is GrMobImage itself (its geometry and its task), which lives
// in Renderer.swift and needs SwiftUI on a device; mobile/verify's
// imagefloor_test.go holds its wiring to the loader.
//
// The loader is @MainActor, and this harness runs synchronously on the main
// thread, so the async half spins the main run loop until its task is done
// (awaitMain below). The main actor's jobs are on the main queue, which the
// run loop drains.
import CoreGraphics
import Foundation
import ImageIO
import UniformTypeIdentifiers

/// An image of w × h pixels, in a format ImageIO writes, with extra
/// properties (orientation, DPI) on the frame.
private func encoded(_ w: Int, _ h: Int, type: UTType = .png,
                     properties: [CFString: Any] = [:]) -> Data {
    let ctx = CGContext(data: nil, width: w, height: h, bitsPerComponent: 8, bytesPerRow: 0,
                        space: CGColorSpaceCreateDeviceRGB(),
                        bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)!
    ctx.setFillColor(red: 0.2, green: 0.4, blue: 0.8, alpha: 1)
    ctx.fill(CGRect(x: 0, y: 0, width: w, height: h))
    let out = NSMutableData()
    let dest = CGImageDestinationCreateWithData(out, type.identifier as CFString, 1, nil)!
    CGImageDestinationAddImage(dest, ctx.makeImage()!, properties as CFDictionary)
    CGImageDestinationFinalize(dest)
    return out as Data
}

private func dataURL(_ data: Data, mime: String = "image/png") -> String {
    "data:\(mime);base64,\(data.base64EncodedString())"
}

/// A need for a box of w × h points (nil: unstated) at scale 1.
private func need(_ w: CGFloat?, _ h: CGFloat?, mode: String = "",
                  scale: CGFloat = 1, magnify: CGFloat = 1) -> GrMobImageNeed {
    var style = GrMobStyle()
    style.width = w == nil ? "" : "100%"
    style.height = h == nil ? "" : "100%"
    style.scale = magnify == 1 ? 0 : magnify
    return GrMobImageNeed(style: style, mode: mode,
                          laidOut: CGSize(width: w ?? 0, height: h ?? 0), displayScale: scale)
}

/// Runs an async main-actor body to its end from synchronous main-thread
/// code, by spinning the main run loop. Ten seconds is a hang, not a slow
/// decode: every image here is a few hundred pixels.
@MainActor
private func awaitMain<T>(_ body: @escaping @MainActor () async -> T) -> T? {
    var result: T?
    var done = false
    Task { @MainActor in
        result = await body()
        done = true
    }
    let deadline = Date().addingTimeInterval(10)
    while !done && Date() < deadline {
        RunLoop.main.run(mode: .default, before: Date().addingTimeInterval(0.01))
    }
    return result
}

@MainActor
func checkImages() -> [String] {
    var problems: [String] = []

    // --- the box: which axes bound the bitmap ---------------------------------
    for (length, want) in [(0.0, 64.0), (1, 64), (64, 64), (65, 128), (370, 384), (.infinity, 64)] {
        if GrMobImageNeed.bucketed(CGFloat(length)) != CGFloat(want) {
            problems.append("bucketed(\(length)) = \(GrMobImageNeed.bucketed(CGFloat(length))), want \(want)")
        }
    }
    var gallery = GrMobStyle()
    gallery.width = "100%"
    gallery.height = "424px"
    let laid = GrMobImageNeed(style: gallery, mode: "fill", laidOut: CGSize(width: 384, height: 448),
                              displayScale: 3)
    if laid.width != 384 || laid.height != 448 || !laid.isReady {
        problems.append("a stated box should take its laid-out size on both axes: \(laid)")
    }
    if GrMobImageNeed(style: gallery, mode: "", laidOut: nil, displayScale: 3).isReady {
        problems.append("a stated box with no layout yet must not be ready: it would decode for no box")
    }
    let unsized = GrMobImageNeed(style: nil, mode: "", laidOut: CGSize(width: 64, height: 64),
                                 displayScale: 3)
    if unsized.width != nil || unsized.height != nil || !unsized.isReady {
        problems.append("an unsized image is its own size: no bound, and ready at once: \(unsized)")
    }
    if !GrMobImageNeed(style: nil, mode: "", laidOut: nil, displayScale: 2).isReady {
        problems.append("an unsized image needs no layout to load")
    }

    // --- how many pixels -------------------------------------------------------
    //
    // A 4000 × 3000 photo in a 64 × 64 box: fit scales by 64/4000, fill by
    // 64/3000, and the longer side is what is asked for.
    let photo = CGSize(width: 4000, height: 3000)
    let pixelCases: [(String, GrMobImageNeed, Int?)] = [
        ("fit", need(64, 64), 64),
        ("fit at 3x", need(64, 64, scale: 3), 192),
        ("absent mode is fit", need(64, 64, mode: ""), 64),
        ("unknown mode is fit", need(64, 64, mode: "tile"), 64),
        ("fill", need(64, 64, mode: "fill"), 86),
        ("stretch", need(64, 64, mode: "stretch"), 64),
        ("stretch, tall box", need(64, 200, mode: "stretch"), 200),
        ("center is never resized", need(64, 64, mode: "center"), nil),
        ("fit, width only", need(64, nil), 64),
        ("fit, height only", need(nil, 30), 40),
        ("fill, width only", need(64, nil, mode: "fill"), nil),
        ("stretch, width only", need(64, nil, mode: "stretch"), nil),
        ("unbounded", need(nil, nil), nil),
        ("core.Scale magnifies", need(64, 64, magnify: 2), 128),
    ]
    for (name, n, want) in pixelCases {
        let got = n.pixels(for: photo)
        if got != want {
            problems.append("pixels, \(name): got \(String(describing: got)), want \(String(describing: want))")
        }
    }
    // 55 / 400 × 400 is a hair over 55 in floating point; rounded up
    // without the tolerance it would ask for 56.
    if let p = need(55, 55).pixels(for: CGSize(width: 400, height: 100)), p != 55 {
        problems.append("a 55-point fit of a 400-pixel image should be 55 pixels, got \(p)")
    }
    if need(64, 64).pixels(for: CGSize(width: 0, height: 30)) != nil {
        problems.append("a natural size with a zero side should ask for every pixel")
    }

    // --- the decode ------------------------------------------------------------
    let wide = encoded(400, 100)
    guard let small = GrMobImageDecoder.decode(wide, need: need(64, 64)) else {
        return problems + ["a 400 × 100 PNG did not decode"]
    }
    if small.natural != CGSize(width: 400, height: 100) || small.full || small.pixels != 64 {
        problems.append("a 64-point fit of 400 × 100: natural \(small.natural), full \(small.full), pixels \(small.pixels)")
    }
    if small.bitmap != CGSize(width: 64, height: 16) {
        problems.append("the downsampled bitmap is \(small.bitmap), want 64 × 16")
    }
    // Its point size stays the natural size, so nothing that reads it sees
    // a smaller picture.
    if small.image.size != CGSize(width: 400, height: 100) {
        problems.append("a downsampled image should keep the natural point size, got \(small.image.size)")
    }
    guard let whole = GrMobImageDecoder.decode(wide, need: need(800, 800)) else {
        return problems + ["a 400 × 100 PNG did not decode whole"]
    }
    if !whole.full || whole.pixels != 400 || whole.bitmap != CGSize(width: 400, height: 100)
        || whole.image.size != CGSize(width: 400, height: 100) {
        problems.append("a box larger than the image should decode it whole: full \(whole.full), pixels \(whole.pixels)")
    }
    // EXIF orientation 6 turns the picture a quarter: 400 × 100 stored is
    // 100 × 400 upright, which is what UIImage(data:) answered as its size.
    let turned = encoded(400, 100, type: .jpeg, properties: [kCGImagePropertyOrientation: 6])
    if let t = GrMobImageDecoder.decode(turned, need: need(nil, nil)) {
        if t.natural != CGSize(width: 100, height: 400) || t.bitmap != CGSize(width: 100, height: 400) {
            problems.append("an orientation-6 JPEG should be 100 × 400 upright: natural \(t.natural), bitmap \(t.bitmap)")
        }
    } else {
        problems.append("an orientation-6 JPEG did not decode")
    }
    // The pixel size is the size, whatever DPI the file claims, as
    // UIImage(data:) (scale 1) and an <img> both read it.
    let dense = encoded(400, 100, properties: [kCGImagePropertyDPIWidth: 144, kCGImagePropertyDPIHeight: 144])
    if let d = GrMobImageDecoder.decode(dense, need: need(nil, nil)),
       d.natural != CGSize(width: 400, height: 100) || d.bitmap != CGSize(width: 400, height: 100)
        || d.image.size != CGSize(width: 400, height: 100) {
        problems.append("a 144-DPI PNG should still be 400 × 100: natural \(d.natural), image \(d.image.size)")
    }
    if GrMobImageDecoder.decode(Data("<html>404</html>".utf8), need: need(nil, nil)) != nil {
        problems.append("HTML bytes decoded as an image")
    }

    // --- covers, and the cache keeping the larger ------------------------------
    if !small.covers(need(64, 64)) || !small.covers(need(32, 32)) || small.covers(need(128, 128)) {
        problems.append("a 64-pixel decode should cover a 64 and a 32 box, and not a 128")
    }
    if !whole.covers(need(4000, 4000, scale: 3)) {
        problems.append("a whole decode should cover any box")
    }
    let cache = GrMobImageCache(costLimit: 64 << 20)
    cache.store(small, for: "a")
    cache.store(whole, for: "a")
    cache.store(small, for: "a")
    if cache.image(for: "a") !== whole {
        problems.append("the cache should keep the larger decode of a src, whatever order they land in")
    }

    // --- the loader --------------------------------------------------------------
    let src = dataURL(wide)
    let loader = GrMobImageLoader(cache: GrMobImageCache(costLimit: 64 << 20), session: .shared)
    let first = awaitMain { await loader.image(for: src, need: need(64, 64)) }
    if first??.pixels != 64 || loader.fetches != 1 {
        problems.append("the first load should fetch once and decode 64 pixels: fetches \(loader.fetches), pixels \(String(describing: first??.pixels))")
    }
    _ = awaitMain { await loader.image(for: src, need: need(64, 64)) }
    _ = awaitMain { await loader.image(for: src, need: need(32, 32)) }
    if loader.fetches != 1 {
        problems.append("a repeat and a smaller box should be cache hits: \(loader.fetches) fetches")
    }
    let larger = awaitMain { await loader.image(for: src, need: need(200, 200)) }
    if loader.fetches != 2 || larger??.pixels != 200 {
        problems.append("a larger box should fetch again at its own size: fetches \(loader.fetches)")
    }
    _ = awaitMain { await loader.image(for: src, need: need(64, 64)) }
    if loader.fetches != 2 {
        problems.append("a smaller box after a larger decode should be served by it")
    }

    // Twenty views asking at once share one load.
    let shared = GrMobImageLoader(cache: GrMobImageCache(costLimit: 64 << 20), session: .shared)
    let got = awaitMain { () -> [Int?] in
        await withTaskGroup(of: Int?.self) { group in
            for _ in 0..<20 {
                group.addTask { @MainActor in await shared.image(for: src, need: need(64, 64))?.pixels }
            }
            var all: [Int?] = []
            for await p in group { all.append(p) }
            return all
        }
    } ?? []
    if shared.fetches != 1 || got != Array(repeating: 64, count: 20) {
        problems.append("20 concurrent asks should share 1 fetch: \(shared.fetches), results \(got)")
    }
    // A larger box that arrives while a smaller load is in flight waits for
    // it, finds it short, and loads its own. The yield lets the small load
    // register before the large one asks.
    let joined = GrMobImageLoader(cache: GrMobImageCache(costLimit: 64 << 20), session: .shared)
    let both = awaitMain { () -> (Int?, Int?) in
        let small = Task { @MainActor in await joined.image(for: src, need: need(64, 64))?.pixels }
        await Task.yield()
        let large = await joined.image(for: src, need: need(256, 256))?.pixels
        return (await small.value, large)
    }
    if joined.fetches != 2 || both?.0 != 64 || both?.1 != 256 {
        problems.append("a larger box joining a smaller load should fetch its own: fetches \(joined.fetches), pixels \(String(describing: both))")
    }

    // A failure is nil, logged, and not retried by the views waiting on it.
    let failing = GrMobImageLoader(cache: GrMobImageCache(costLimit: 64 << 20), session: .shared)
    let notImage = "data:text/html;base64,\(Data("<html>404</html>".utf8).base64EncodedString())"
    let failed = awaitMain { () -> [Bool] in
        await withTaskGroup(of: Bool.self) { group in
            for _ in 0..<3 {
                group.addTask { @MainActor in await failing.image(for: notImage, need: need(64, 64)) == nil }
            }
            var all: [Bool] = []
            for await f in group { all.append(f) }
            return all
        }
    } ?? []
    if failed != [true, true, true] || failing.fetches != 1 {
        problems.append("a failing src should be one fetch answered nil to all: \(failed), fetches \(failing.fetches)")
    }
    let notURL = awaitMain { await failing.image(for: "http://[::1", need: need(64, 64)) }
    if case .some(.some) = notURL {
        problems.append("a src that is not a URL should answer nil")
    }
    return problems
}
