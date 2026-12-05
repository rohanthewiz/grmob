package core

import (
	"strconv"
	"sync"
	"sync/atomic"
)

// CameraView is a live viewfinder: the camera's preview drawn in the layout
// like any other box, with an overlay over it, and a picture taken from Go
// when the app says so.
//
//	cam := core.UseCameraRef(ctx)
//
//	core.CameraView(cam,
//	    core.CameraStyle(core.Width("100%"), core.Height("360px")),
//	    core.WithOverlay(scanFrame),           // drawn over the preview
//	    core.OnError(func(reason string) { cameraProblem.Set(reason) }),
//	)
//	core.Button("Shoot", func() {
//	    cam.Capture(1600, func(p core.Photo) {
//	        if p.OK() { shot.Set(p) }
//	    })
//	})
//
// Each host draws its platform's camera:
//
//	Android  CameraX: a PreviewView with Preview and ImageCapture use cases,
//	         bound to the Activity's lifecycle (GrMobCameraView.kt)
//	iOS      AVCaptureSession with a preview layer and an AVCapturePhotoOutput
//	         (GrMobCameraView.swift)
//	Browser  getUserMedia into a <video>, a picture drawn from a frame onto a
//	         canvas (the camera section of grmob-runtime.js)
//	htmlout  a placeholder box: a static document has no camera to run
//
// # When to use TakePhoto instead
//
// Almost always, if the app wants one picture. TakePhoto (photo.go) hands the
// screen to the platform's own camera, which already has focus, zoom, HDR,
// the shutter sound and a review step, and it costs the app nothing. This
// node is for the screens where the preview has to be *part of* the app: a
// frame to line a document up in, a guide over a face, a code scanner's
// window, a shutter that is the app's own button.
//
// # Taking the picture: a ref, and the photo channel
//
// A picture is an imperative act on one particular view, so it is named the
// way core.Focus names its node: by a ref from a hook, handed to the view as
// one of its props. Capture then travels the same channel TakePhoto does —
// the "photo" system event, answered by the "photo" host event and decoded
// by the same code into the same Photo — with one extra key, "camera", naming
// the view. A host that meets that key takes the picture from the live
// preview registered under that id instead of opening its camera screen:
//
//	cam.Capture ──SendSystemEvent("photo", {id, camera: "cam-3", maxSize})──▶ host
//	           ◀──ReceiveHostEvent("photo", {id, status, src, …})─────────── host
//
// Reusing the channel is the point: there is one result type, one decoder,
// one set of statuses and one census holding the hosts to them. The ref's id
// is assigned once per hook slot, so it survives every re-render, and each
// host keeps a table of the previews on screen by that id.
//
// A capture for a ref whose view is not on screen — not rendered yet, or
// rendered with CameraActive(false) — answers PhotoUnavailable or PhotoFailed
// at once rather than waiting for a preview that may never come. A capture in
// the same handler that first shows the view is that case: the view does not
// exist until the pass after the handler.
//
// # Permission and errors
//
// The view asks for the camera permission itself when it first appears,
// where the platform needs it asked (every platform, for a live preview),
// so a screen showing a viewfinder does not have to run permission.Request
// first. What goes wrong is reported through OnError with one of:
//
//	"denied"       the person or a policy refused the camera
//	"unavailable"  no camera (the iOS Simulator), or one another app holds
//	"unsupported"  the preview runs, but this host cannot scan codes for
//	               OnBarcode (a browser without BarcodeDetector)
//	anything else  the platform's own message, for a log
//
// The view stays on screen as its themed box (black in every bundled theme)
// whatever the reason, so the layout holds and the overlay can explain.
//
// # Lifetime
//
// The camera is opened when the view appears with CameraActive(true) (the
// default) and released when it leaves the tree or turns inactive. Keeping a
// screen's viewfinder inactive while a sheet covers it is what saves the
// battery and turns the camera-in-use indicator off; the natives also release
// it while the app is in the background, as their lifecycles require.
type CameraProp interface {
	Apply(*CameraNode)
}

// CameraNode is CameraView's configuration as its props build it.
type CameraNode struct {
	// OnCapture runs with Photo.Src after every successful Capture through
	// this view's ref, in addition to that Capture's own callback. It is the
	// older shape of the capture event, kept for callers that wired it; a new
	// caller reads the Photo that Capture hands it.
	OnCapture func(string)
	// OnError reports why the preview cannot run; see CameraView.
	OnError func(string)
	// Active opens the camera when true (the default) and releases it when
	// false.
	Active bool
	// Flash fires the flash for a Capture, on a camera that has one. The
	// browser has no flash control and ignores it.
	Flash bool
	// Facing is the camera the preview starts with. Changing it switches
	// cameras live.
	Facing CameraFacing
	// Overlay is drawn over the preview, from its top-leading corner.
	Overlay View
	// Style is layered over the theme's Components.Camera base.
	Style Style
	// Ref names the view for Capture. A view with no ref is a preview that
	// can never be shot, which is a legitimate thing to show (a mirror).
	Ref *CameraRef
	// OnBarcode, when set, makes the view a scanner; see barcode.go.
	OnBarcode func(Barcode)
	// BarcodeFormats are the formats OnBarcode wants; empty means all.
	BarcodeFormats []BarcodeFormat
}

func CameraView(props ...CameraProp) View {
	return ComponentFunc(func(ctx *Context) *Node {
		node := &CameraNode{
			Active: true, // default
			Facing: CameraRear,
		}

		for _, p := range props {
			if p != nil {
				p.Apply(node)
			}
		}
		if node.Facing != CameraFront {
			// As TakePhoto: anything that is not front is the default.
			node.Facing = CameraRear
		}

		// The theme's viewfinder base (a black block, in every bundled theme:
		// what shows before the first frame and when there is no camera), with
		// the caller's style layered over it. CameraView used to ignore the
		// base entirely and only core.Image read it — the field is named for
		// this node.
		style := ctx.Theme().Components.Camera
		UseStyle(node.Style).Apply(&style)

		propMap := map[string]any{
			"active": node.Active,
			"flash":  node.Flash,
			"facing": string(node.Facing),
		}
		if node.Ref != nil {
			propMap["cameraId"] = node.Ref.id
			node.Ref.mu.Lock()
			node.Ref.onCapture = node.OnCapture
			node.Ref.mu.Unlock()
		}
		if node.OnError != nil {
			// "onCameraError" rather than "onError" on the wire: the browser
			// runtime wires any on* prop it does not know to the DOM event of
			// that name, and "error" is a real DOM event with its own meaning.
			// A name no DOM event has keeps the generic path inert.
			propMap["onCameraError"] = ctx.registerTextCallback(node.OnError)
		}
		if node.OnBarcode != nil {
			// Two props, both present only on a scanner, so a plain
			// viewfinder's wire shape is unchanged and a host never runs a
			// detector nobody listens to. "barcodes" is the formats as one
			// stable string (the hosts compare it to decide whether to
			// rebuild their detector); "onBarcode" is a name no DOM event
			// has, for the reason onCameraError gives above.
			formats := barcodeFormatsProp(node.BarcodeFormats)
			onBarcode := node.OnBarcode
			propMap["barcodes"] = formats
			propMap["onBarcode"] = ctx.registerTextCallback(func(payload string) {
				if code, ok := parseBarcodePayload(payload, formats); ok {
					onBarcode(code)
				}
			})
		}

		children := []View{}
		if node.Overlay != nil {
			children = append(children, node.Overlay)
		}

		return &Node{
			Type:     "CameraView",
			Props:    propMap,
			Style:    &style,
			Children: renderAll(ctx, "CameraView", children),
		}
	})
}

// CameraRef names one CameraView so Capture can take its picture. Get one from
// UseCameraRef and pass it to CameraView as a prop.
type CameraRef struct {
	// id is what the view carries as "cameraId" and what Capture sends as
	// "camera": assigned once, so the same view keeps the same name for the
	// life of the hook slot.
	id   string
	once sync.Once

	mu sync.Mutex
	// onCapture is the view's OnCapture as of its latest render, so a
	// Capture finishing later runs the handler the screen has now.
	onCapture func(string)
}

// cameraRefNext numbers refs for the whole process. Process-wide rather than
// per Context because the hosts' preview tables are process-wide: one device,
// one camera.
var cameraRefNext atomic.Uint64

// UseCameraRef returns a CameraRef that is stable for the lifetime of this
// hook slot, for the reason UseFocusRef's is: a ref built inline would be a
// new identity every pass, and the view and the button would name different
// cameras.
func UseCameraRef(ctx *Context) *CameraRef {
	// Through a variable: State's accessors have pointer receivers and
	// NewState's result is not addressable (UseFocusRef's two steps).
	slot := NewState(ctx, &CameraRef{})
	ref := slot.Get()
	// NewState keeps the first pointer; the refs allocated on later passes
	// are discarded unread. The id is assigned here, once, rather than in the
	// literal above, so those discarded refs do not each burn a number.
	ref.once.Do(func() {
		ref.id = "cam-" + strconv.FormatUint(cameraRefNext.Add(1), 10)
	})
	return ref
}

// Apply makes a ref a CameraProp: core.CameraView(cam, …).
func (r *CameraRef) Apply(c *CameraNode) { c.Ref = r }

// Capture takes a picture from this ref's live preview and calls done once
// with it, exactly as TakePhoto's done is called (see photo.go for the
// statuses, where the file is kept and what Src is). maxSize caps the longer
// edge as PhotoOptions.MaxSize does; 0 keeps the camera's full size.
//
// done may be nil when the view's OnCapture is all the caller wants. A nil
// ref answers PhotoUnavailable.
//
// Call it while the view is on screen and active; see "Taking the picture"
// on CameraView for what happens otherwise.
func (r *CameraRef) Capture(maxSize int, done func(Photo)) {
	if r == nil || r.id == "" {
		// An id-less ref was built without UseCameraRef: there is no view to
		// name.
		if done != nil {
			done(Photo{Status: PhotoUnavailable, Error: "no CameraRef from UseCameraRef"})
		}
		return
	}
	requestPhoto(map[string]any{
		"camera":  r.id,
		"maxSize": max(maxSize, 0),
	}, func(p Photo) {
		r.mu.Lock()
		onCapture := r.onCapture
		r.mu.Unlock()
		if p.OK() && onCapture != nil {
			onCapture(p.Src)
		}
		if done != nil {
			done(p)
		}
	})
}

type cameraFunc func(*CameraNode)

func (f cameraFunc) Apply(c *CameraNode) { f(c) }

// WithFlash fires the flash for each Capture (natives only).
func WithFlash(enabled bool) CameraProp {
	return cameraFunc(func(c *CameraNode) {
		c.Flash = enabled
	})
}

// SetFacing chooses the camera; changing it on a later render switches the
// live preview. "front" and "rear" (CameraFront, CameraRear) as untyped
// strings still compile, which is what callers of the older string signature
// wrote.
func SetFacing(facing CameraFacing) CameraProp {
	return cameraFunc(func(c *CameraNode) {
		c.Facing = facing
	})
}

// CameraActive opens (true, the default) or releases (false) the camera
// without taking the view out of the layout.
func CameraActive(active bool) CameraProp {
	return cameraFunc(func(c *CameraNode) {
		c.Active = active
	})
}

// OnError reports why the preview cannot run: "denied", "unavailable", or a
// platform message. See CameraView.
func OnError(fn func(string)) CameraProp {
	return cameraFunc(func(c *CameraNode) {
		c.OnError = fn
	})
}

// OnCapture runs with the Src of every successful Capture through this view's
// ref. See CameraNode.OnCapture.
func OnCapture(fn func(string)) CameraProp {
	return cameraFunc(func(c *CameraNode) {
		c.OnCapture = fn
	})
}

// WithOverlay draws view over the preview, from its top-leading corner. Give
// it Width/Height 100% to lay it out against the whole viewfinder.
func WithOverlay(view View) CameraProp {
	return cameraFunc(func(c *CameraNode) {
		c.Overlay = view
	})
}

// WithStyle layers a whole Style over the viewfinder's themed base.
func WithStyle(style Style) CameraProp {
	return cameraFunc(func(c *CameraNode) {
		UseStyle(style).Apply(&c.Style)
	})
}

// CameraStyle applies ordinary style props (core.Width, core.Height,
// core.BorderRadius, …) to the viewfinder, the way every other node takes
// them.
func CameraStyle(props ...StyleProp) CameraProp {
	return cameraFunc(func(c *CameraNode) {
		for _, sp := range props {
			if sp != nil {
				sp.Apply(&c.Style)
			}
		}
	})
}
