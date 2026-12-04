package core

import (
	"strings"
	"testing"
)

// cameraPass renders one frame of a screen holding a CameraView named by a
// ref from UseCameraRef, and returns the ref and the view's node. extra props
// go to the view after the ref.
func cameraPass(ctx *Context, extra ...CameraProp) (*CameraRef, *Node) {
	ctx.BeginRenderPass()
	ctx.Reset()
	var ref *CameraRef
	view := ComponentFunc(func(ctx *Context) *Node {
		ref = UseCameraRef(ctx)
		return CameraView(append([]CameraProp{ref}, extra...)...).Render(ctx)
	})
	return ref, view.Render(ctx)
}

// The view carries what every host reads, and its box starts from the theme's
// viewfinder base with the caller's style over it.
func TestCameraViewCarriesItsPropsAndTheThemedBase(t *testing.T) {
	ctx := NewContext()
	ref, n := cameraPass(ctx,
		SetFacing(CameraFront),
		WithFlash(true),
		CameraStyle(Height("300px")),
		OnError(func(string) {}),
		WithOverlay(Text("Line the receipt up")),
	)
	if n.Type != "CameraView" {
		t.Fatalf("type = %q", n.Type)
	}
	if n.Props["cameraId"] != ref.id || !strings.HasPrefix(ref.id, "cam-") {
		t.Errorf("cameraId = %v, ref id = %q", n.Props["cameraId"], ref.id)
	}
	if n.Props["facing"] != "front" || n.Props["flash"] != true || n.Props["active"] != true {
		t.Errorf("props = %v", n.Props)
	}
	// "onCameraError", never "onError": see CameraView for why the wire name
	// differs from the Go name.
	if _, ok := n.Props["onCameraError"].(string); !ok {
		t.Errorf("onCameraError = %v, want a callback id", n.Props["onCameraError"])
	}
	if _, ok := n.Props["onError"]; ok {
		t.Error("the view carries an onError prop, which the browser would wire to the DOM error event")
	}
	base := ctx.Theme().Components.Camera
	if n.Style.Background != base.Background || n.Style.Display != base.Display || n.Style.Height != "300px" {
		t.Errorf("style = bg %q display %q height %q; want the theme's %q/%q under the caller's height",
			n.Style.Background, n.Style.Display, n.Style.Height, base.Background, base.Display)
	}
	if len(n.Children) != 1 {
		t.Errorf("%d children, want the overlay", len(n.Children))
	}
}

// The defaults: rear, active, no flash; an unknown facing is the rear camera,
// and CameraActive(false) is carried for the host to release the camera.
func TestCameraViewDefaultsAndInactive(t *testing.T) {
	n := CameraView().Render(NewContext())
	if n.Props["facing"] != "rear" || n.Props["active"] != true || n.Props["flash"] != false {
		t.Errorf("defaults = %v", n.Props)
	}
	if _, ok := n.Props["cameraId"]; ok {
		t.Error("a view with no ref carries a cameraId")
	}
	n = CameraView(SetFacing("sideways"), CameraActive(false)).Render(NewContext())
	if n.Props["facing"] != "rear" || n.Props["active"] != false {
		t.Errorf("props = %v", n.Props)
	}
}

// The ref is an identity, so it has to be the same pointer with the same id
// on every pass — the view and the shutter button name one camera — and two
// refs never share an id.
func TestUseCameraRefIsStableAndUnique(t *testing.T) {
	ctx := NewContext()
	first, _ := cameraPass(ctx)
	again, n := cameraPass(ctx)
	if again != first || again.id != first.id || n.Props["cameraId"] != first.id {
		t.Fatalf("ref changed between passes: %p %q → %p %q", first, first.id, again, again.id)
	}
	other, _ := cameraPass(NewContext())
	if other.id == first.id {
		t.Errorf("two refs share the id %q", first.id)
	}
}

// Capture is a "photo" request carrying the view's id, answered through the
// same decoder as TakePhoto; the view's OnCapture hears the src of a taken
// picture, and a refusal reaches done without it.
func TestCaptureRidesThePhotoChannel(t *testing.T) {
	var answer map[string]any
	seen := photoHost(t, func(data map[string]any) {
		reply := map[string]any{"id": data["id"]}
		for k, v := range answer {
			reply[k] = v
		}
		ReceiveHostEvent(hostEventPhoto, reply)
	})
	var captured []string
	ref, _ := cameraPass(NewContext(), OnCapture(func(src string) { captured = append(captured, src) }))

	answer = map[string]any{"status": "taken", "src": "file:///p.jpg", "path": "/p.jpg", "width": 800, "height": 600}
	var got []Photo
	ref.Capture(800, func(p Photo) { got = append(got, p) })
	if len(*seen) != 1 || (*seen)[0]["camera"] != ref.id || (*seen)[0]["maxSize"] != 800 {
		t.Fatalf("request = %v, want camera %q and maxSize 800", *seen, ref.id)
	}
	if _, ok := (*seen)[0]["facing"]; ok {
		t.Error("a capture carries a facing: the view's own prop says which camera, not the request")
	}
	if len(got) != 1 || !got[0].OK() || got[0].Width != 800 {
		t.Errorf("done = %+v", got)
	}
	if len(captured) != 1 || captured[0] != "file:///p.jpg" {
		t.Errorf("OnCapture = %v", captured)
	}

	answer = map[string]any{"status": "failed", "error": "the camera is not running"}
	got = nil
	ref.Capture(-3, func(p Photo) { got = append(got, p) })
	if (*seen)[1]["maxSize"] != 0 {
		t.Errorf("a negative cap went out as %v, want 0", (*seen)[1]["maxSize"])
	}
	if len(got) != 1 || got[0].Status != PhotoFailed || len(captured) != 1 {
		t.Errorf("failed capture: done = %+v, OnCapture calls = %d", got, len(captured))
	}

	// done may be nil when OnCapture is all a caller wants.
	answer = map[string]any{"status": "taken", "src": "data:,x"}
	ref.Capture(0, nil)
	if len(captured) != 2 {
		t.Errorf("OnCapture calls = %d after a capture with no done, want 2", len(captured))
	}
}

// A ref nobody got from UseCameraRef names no view, and with no host at all a
// capture cannot be taken; both answer at once rather than hang.
func TestCaptureWithoutAViewOrAHost(t *testing.T) {
	var got Photo
	var zero *CameraRef
	zero.Capture(0, func(p Photo) { got = p })
	if got.Status != PhotoUnavailable {
		t.Errorf("nil ref: %+v", got)
	}
	got = Photo{}
	(&CameraRef{}).Capture(0, func(p Photo) { got = p })
	if got.Status != PhotoUnavailable {
		t.Errorf("id-less ref: %+v", got)
	}

	SetSystemEventHandler(nil)
	ref, _ := cameraPass(NewContext())
	got = Photo{}
	ref.Capture(0, func(p Photo) { got = p })
	if got.Status != PhotoUnavailable {
		t.Errorf("headless: %+v", got)
	}
}
