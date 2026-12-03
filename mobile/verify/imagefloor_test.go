package verify

import (
	"strings"
	"testing"
)

// An Image's natural size on iOS (N-021).
//
// A browser floors an `<img>` flex item at min(declared width, natural width
// carried through its declared height), so a squeezed row may narrow an image
// box down to the bitmap's own proportions. iOS used to floor every Image with
// a src at its declared width, because GrMobImage was an AsyncImage and no
// natural size ever reached the tree walk. Three pieces now carry it, and
// each is a silent no-op if it goes missing:
//
//  1. GrMobImage decodes the bitmap itself and records its size in
//     GrMobImageSizes. Without the record the floor never leaves the
//     declared width.
//  2. FlexChildren marks a Row's image child squeezable, and grMobBox hands
//     that to grMobDimension. Without it the Width stays a rigid frame that
//     reports the declared width whatever the Row proposes, so a lowered
//     floor would only make the image draw over its neighbour.
//  3. grMobDimension's flexible arm takes the squeezable case.
//
// The floor's arithmetic (imageFloor: Chrome's 110 × 40 measurements, the
// unsized and percentage heights, a zero side, margins, an image still
// loading) runs on macOS in ios/verify's mincontent.swift. These checks hold
// the wiring, which only a simulator would otherwise exercise.
func TestIOSImageFloorReadsTheNaturalSize(t *testing.T) {
	renderer := valuesIn(t, swiftRenderer)
	style := valuesIn(t, swiftStyle)
	minContent := valuesIn(t, maxWidthMinContent)
	for _, pin := range []struct{ file, src, code, why string }{
		// image.natural, not the bitmap's size: since N-139 P9b the bitmap
		// may be downsampled to the box, and the floor wants the source's.
		{swiftRenderer, renderer, "GrMobImageSizes.shared.record(image.natural, for: src)",
			"GrMobImage must record the decoded bitmap's natural size, or the floor never leaves the declared width"},
		{swiftRenderer, renderer, "squeezable: axis == .horizontal\n                                                   && GrMobMinContent.isReplacedImage(child)",
			"a Row must mark its image children squeezable, the same images the floor treats as replaced"},
		{swiftStyle, style, "squeezable: grow.squeezesWidth)",
			"grMobBox must hand the squeezable flag to the Width frame"},
		{swiftStyle, style, "case .horizontal where relativeCap || squeezable:",
			"a squeezable Width must be the flexible frame, or it ignores the slot the Row narrowed"},
		{maxWidthMinContent, minContent, "imageFloor(declared: w, height: s.height,\n                                  natural: GrMobImageSizes.shared.size(for: node.stringProp(\"src\")))",
			"the width walk must read the recorded natural size for an Image with a src"},
		{maxWidthMinContent, minContent, "@Observable\nfinal class GrMobImageSizes",
			"the store must be observable, or a Row whose floor was read before its image arrived keeps the stale floor"},
	} {
		if !strings.Contains(pin.src, pin.code) {
			t.Errorf("%s: lacks %q — %s", pin.file, pin.code, pin.why)
		}
	}
	// AsyncImage hands its content a SwiftUI Image and no size, which is the
	// shape this replaced. Back on it, the record above would have nothing to
	// record.
	if strings.Contains(renderer, "AsyncImage(") {
		t.Errorf("%s: GrMobImage is an AsyncImage again; it has no natural size to give the floor", swiftRenderer)
	}
}

// GrMobImage's wiring to GrMobImageLoader (N-139 P9b).
//
// The loader, the decoder and the cache run on macOS in ios/verify's
// images.swift, with real image bytes. What only a device would otherwise
// exercise is the view's use of them, and each line pinned here is one whose
// loss is silent, with every picture still drawn:
//
//   - a view that fetched and decoded for itself again would bypass the cache
//     and the shared loads, and decode lazily on the main thread;
//   - a need built without the laid-out box would decode every photo whole;
//   - a first body that ignored the cache would show a spinner for a frame
//     on every view built again, and fetch again;
//   - grMobScaled reading its ratio off a downsampled bitmap would fit a thin
//     banner into a box of the wrong height.
func TestIOSImagesLoadThroughTheSharedLoader(t *testing.T) {
	renderer := valuesIn(t, swiftRenderer)
	for _, pin := range []struct{ code, why string }{
		{"GrMobImageLoader.shared.image(for: src, need: need)",
			"GrMobImage must load through the shared loader, or it has no cache, no shared loads and no off-main decode"},
		{"GrMobImageNeed(style: node.style, mode: mode, laidOut: box,",
			"the need must carry the laid-out box, or every image decodes whole"},
		{".onGeometryChange(for: CGSize.self) { proxy in\n            CGSize(width: GrMobImageNeed.bucketed(proxy.size.width),",
			"the box must come from the layout, bucketed, or the need has no box"},
		{"GrMobImageCache.shared.image(for: src)",
			"a view built again must draw the cached bitmap in its first body"},
		{"grMobScaled(grMobImage(shown.image), mode: mode, natural: shown.natural)",
			"grMobScaled must be handed the natural size for the aspect ratio"},
	} {
		if !strings.Contains(renderer, pin.code) {
			t.Errorf("%s: lacks %q — %s", swiftRenderer, pin.code, pin.why)
		}
	}
	// The decode that UIImage(data:) did lazily at first draw, on the main
	// thread, and whole.
	if strings.Contains(renderer, "GrMobPlatformImage(data:") {
		t.Errorf("%s: decodes an image from data itself; GrMobImageDecoder does that off the main thread", swiftRenderer)
	}
}
