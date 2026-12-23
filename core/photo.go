package core

import (
	"encoding/base64"
	"errors"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Taking a photo with the platform's own camera screen: the app asks, the
// system camera UI takes over the display, and the app hears back once with
// the picture (or with why there is none).
//
//	app ──SendSystemEvent("photo", {id: "7", facing, maxSize})──▶ host
//	        host shows its camera UI; the person shoots, retakes, or backs out
//	app ◀──ReceiveHostEvent("photo", {id: "7", status, src, path, …})── host
//
//	host     camera UI                               file
//	Android  ACTION_IMAGE_CAPTURE (the camera app)   cacheDir/grmob-photos/*.jpg
//	iOS      UIImagePickerController(.camera)        Caches/grmob-photos/*.jpg
//	web      <input type=file accept=image/* capture> none: a data: URI
//
// # Why the system camera rather than a viewfinder of grmob's own
//
// Most apps that "need the camera" need one picture: an avatar, a receipt, a
// damaged parcel. For that, the platform's camera is strictly better than
// anything an app draws — it already has focus, exposure, zoom, flash, the
// shutter sound, the retake/use review step and the accessibility work, it is
// what the person already knows how to drive, and on Android it needs no
// camera library in the app at all. CameraView is the other half, for the apps
// that must draw over a live preview (a QR frame, a document guide); it is a
// much larger surface on every host and is not what a one-photo app should
// pay for.
//
// It is ReadClipboard's and Share's mould: one request, one reply, matched by
// a correlation id (see clipboard.go for why an id rather than a shared
// record). A photo is the clearest case yet for the id — two pictures taken
// in a row are two different answers to two different questions.
//
// # What the person sees, and what the app gets back
//
// Photo.Src is always something core.Image can draw on the host that produced
// it, so the common case — show what was just taken — is one line:
//
//	core.TakePhoto(core.PhotoOptions{MaxSize: 1600}, func(p core.Photo) {
//		if p.OK() {
//			shot.Set(p.Src) // later: core.Image(shot.Get())
//		}
//	})
//
// On the natives Src is a file:// URL and Path the same file, which the app
// may read, upload or move with the os package (Go runs in the app's own
// process and sandbox, so the path is the app's to open). The file lives in
// the platform's cache directory, which the OS may clear when storage runs
// low, so an app that keeps a photo copies it somewhere of its own (Bytes
// gives the contents on every host). In the browser there is no file system a
// Go program can reach, so the picture arrives as a data: URI in Src and Path
// is empty; Bytes decodes it.
//
// # Size
//
// A phone camera's picture is 12 megapixels or more — several megabytes of
// JPEG, which is far more than a thumbnail, an avatar or an upload usually
// wants, and in the browser it crosses into Go as base64 text. MaxSize caps
// the longer edge: each host scales the picture down (never up) and
// re-encodes it as JPEG before it answers, so the cost is paid once, on the
// host's side, rather than by every screen that shows it. 0 keeps the
// picture as the camera wrote it.
//
// A scaled picture is also rotated upright and loses its EXIF orientation tag,
// so Width and Height are the edges as displayed. An unscaled one keeps
// whatever the camera wrote (Android cameras commonly write landscape pixels
// plus a rotate tag); every image loader grmob uses honours the tag, and
// Width/Height are still reported upright.
//
// # Threading and lifetime
//
// As ReadClipboard: done runs exactly once, on whichever goroutine delivered
// the host event — inside render.Manager.Dispatch on the natives — so a
// State.Set from it is rendered by the pass that follows. Every shipped host
// answers every request, including with PhotoFailed on an error, so there is
// no timeout: a person may legitimately spend minutes in the camera.
//
// One exception is outside any host's power: Android may kill the app's
// process while the camera app is in front (it is a separate app, and a
// low-memory phone reclaims the one in the background). The process that
// comes back is a new Go program with no pending request, so done never runs
// and the host drops the result (the picture's file is left in the cache
// directory, where the system's cache clearing reclaims it). The person sees
// the app reopen without the photo and takes it again; there is no Go state to
// restore it into.
//
// # Only one at a time
//
// A device has one camera screen. A second TakePhoto while one is showing
// (a double tap that got through) is answered PhotoFailed with the error
// "busy" at once, and the first carries on; a host never queues a second
// camera behind the first.

// systemEventPhoto and hostEventPhoto share a spelling, as the clipboard's
// do. Held to the shells by mobile/verify's TestPhotoEventSpellingsAgree.
const (
	systemEventPhoto = "photo"
	hostEventPhoto   = "photo"
)

// PhotoStatus says how a TakePhoto request ended. Exactly one of these
// arrives per request.
type PhotoStatus string

const (
	// PhotoTaken: the person took a picture and kept it. Src is set.
	PhotoTaken PhotoStatus = "taken"
	// PhotoCancelled: the camera was shown and the person backed out. Not an
	// error, and nothing to tell them about.
	PhotoCancelled PhotoStatus = "cancelled"
	// PhotoDenied: the person (or a device policy) refused the app the camera.
	// permission.Camera explains where; an app usually offers to open the
	// settings.
	PhotoDenied PhotoStatus = "denied"
	// PhotoUnavailable: there is no camera to show — a device without one,
	// the iOS Simulator, a camera another app holds exclusively, or no host
	// registered at all (a headless test, htmlout). The app should not offer
	// the action again until something changes.
	PhotoUnavailable PhotoStatus = "unavailable"
	// PhotoFailed: anything else went wrong — the picture could not be
	// written or decoded, or another TakePhoto was still showing ("busy").
	// Photo.Error carries the host's message.
	PhotoFailed PhotoStatus = "failed"
)

// PhotoStatuses lists every PhotoStatus, for tests and for the census that
// holds each host to the vocabulary (mobile/verify, wasm/verify).
func PhotoStatuses() []PhotoStatus {
	return []PhotoStatus{PhotoTaken, PhotoCancelled, PhotoDenied, PhotoUnavailable, PhotoFailed}
}

// CameraFacing names which camera to start with.
type CameraFacing string

const (
	// CameraRear is the camera on the back, facing away from the person:
	// the default, and the one a document, a parcel or a view wants.
	CameraRear CameraFacing = "rear"
	// CameraFront is the selfie camera, facing the person holding the phone.
	CameraFront CameraFacing = "front"
)

// CameraFacings lists every CameraFacing.
func CameraFacings() []CameraFacing {
	return []CameraFacing{CameraRear, CameraFront}
}

// PhotoOptions tunes one TakePhoto. The zero value is the rear camera at the
// picture's own size.
type PhotoOptions struct {
	// Facing is the camera to open with. A hint, not a demand: iOS honours
	// it whenever the device has that camera; Android passes it to the camera
	// app through the extras most camera apps read, and one that reads none
	// opens with its own last choice; a browser is asked through the capture
	// attribute, which says no more than "the camera" to Chrome on Android
	// (there too the camera app opens with its last choice), and a desktop
	// one has only a file chooser. The person can switch cameras in every
	// system camera UI anyway. Empty means CameraRear.
	Facing CameraFacing
	// MaxSize caps the longer edge of the picture, in pixels. The host scales
	// down (never up), rotates upright and re-encodes as JPEG. 0, or a
	// negative number, keeps the picture as taken. See the file comment.
	MaxSize int
}

// Photo is the answer to one TakePhoto.
type Photo struct {
	// Status says how the request ended. Everything below is meaningful only
	// when it is PhotoTaken, except Error.
	Status PhotoStatus
	// Src is a source core.Image draws: a file:// URL on the natives, a data:
	// URI in the browser.
	Src string
	// Path is the picture's file on the natives, readable with the os
	// package; empty in the browser, which has no file to name.
	Path string
	// MimeType is the picture's media type: image/jpeg from every native, and
	// whatever the browser read the file as (image/jpeg from a phone camera,
	// anything a desktop file chooser offered).
	MimeType string
	// Width and Height are the picture's size in pixels as it is displayed
	// (upright). 0 when the host could not read them.
	Width, Height int
	// Error is the host's explanation for PhotoFailed ("busy", or a platform
	// message), and empty otherwise.
	Error string
}

// OK reports whether a picture was taken and kept.
func (p Photo) OK() bool { return p.Status == PhotoTaken }

// ErrNoPhoto is Bytes' answer for a Photo that holds no picture: any status
// but PhotoTaken.
var ErrNoPhoto = errors.New("grmob: no photo was taken")

// Bytes returns the picture's encoded contents (a JPEG, usually) on every
// host: the file at Path on the natives, the decoded data: URI in the
// browser. It reads on the caller's goroutine, and a full-size picture is
// several megabytes, so a caller in a render or event handler that does not
// need the bytes at once is better off reading them in a goroutine of its
// own.
func (p Photo) Bytes() ([]byte, error) {
	if !p.OK() {
		return nil, ErrNoPhoto
	}
	if p.Path != "" {
		return os.ReadFile(p.Path)
	}
	return decodeDataURI(p.Src)
}

// decodeDataURI returns the payload of a data: URI (RFC 2397): base64 when the
// metadata ends ";base64", percent-encoded text otherwise. The browser's
// FileReader and canvas both write the base64 form; the other is accepted so
// a hand-built Photo (a test, an embedder) behaves the same.
func decodeDataURI(src string) ([]byte, error) {
	if len(src) < 5 || !strings.EqualFold(src[:5], "data:") {
		return nil, errors.New("grmob: photo source is neither a file nor a data: URI")
	}
	meta, payload, ok := strings.Cut(src[5:], ",")
	if !ok {
		return nil, errors.New("grmob: malformed data: URI (no comma)")
	}
	if strings.HasSuffix(strings.ToLower(meta), ";base64") {
		return base64.StdEncoding.DecodeString(payload)
	}
	text, err := url.PathUnescape(payload)
	if err != nil {
		return nil, err
	}
	return []byte(text), nil
}

var (
	photoMu      sync.Mutex
	photoPending = map[string]func(Photo){}
	photoNext    uint64
)

// TakePhoto shows the platform's camera and calls done once with the result:
// PhotoTaken with the picture, or the reason there is none. See the file
// comment for each host's camera and for where the picture is kept.
//
// done may be nil only by mistake (a picture nobody hears about is a camera
// shown for nothing), so a nil done sends nothing.
//
// With no host registered (a headless test, htmlout) done runs immediately
// with PhotoUnavailable on the caller's goroutine, as ReadClipboard answers
// a headless read.
//
// Call it from a tap handler. A browser opens its file chooser only during a
// user gesture, and the natives present the camera over the screen the person
// is looking at.
//
// The camera permission is asked for as part of the call where the platform
// needs it (iOS always; Android when the app declares CAMERA in its manifest,
// which grmob's shell does), so an app does not have to run permission.Request
// first; one that wants to explain before the system prompt does so, and
// permission.Check tells it whether the prompt is still to come.
func TakePhoto(opts PhotoOptions, done func(Photo)) {
	if done == nil {
		return
	}
	facing := opts.Facing
	if facing != CameraFront {
		// Anything that is not front is the default. An unknown value from a
		// typo is not worth failing the photo over: the person can switch.
		facing = CameraRear
	}
	requestPhoto(map[string]any{
		"facing":  string(facing),
		"maxSize": max(opts.MaxSize, 0),
	}, done)
}

// requestPhoto is the one request path behind TakePhoto and CameraRef.Capture:
// it gives payload an id, registers done under it, and sends the "photo"
// system event. A payload with a "camera" key is a capture from a live
// CameraView (camera.go); one without is the system camera.
//
// With no host registered done runs at once with PhotoUnavailable, on the
// caller's goroutine.
func requestPhoto(payload map[string]any, done func(Photo)) {
	if !HasSystemEventHandler() {
		done(Photo{Status: PhotoUnavailable})
		return
	}
	// Registered before the event is sent: a host may answer synchronously
	// inside SendSystemEvent (a "busy" refusal, or "unavailable" on a device
	// with no camera), and the reply must find done already waiting.
	photoMu.Lock()
	photoNext++
	id := strconv.FormatUint(photoNext, 10)
	photoPending[id] = done
	photoMu.Unlock()

	payload["id"] = id
	SendSystemEvent(systemEventPhoto, payload)
}

// receivePhoto decodes the "photo" host event, the reply to one TakePhoto.
// The payload is the contract every host writes:
//
//	id      string  the request's id, echoed
//	status  string  one of PhotoStatuses()
//	src     string  core.Image source (taken only)
//	path    string  the file on the natives (taken only; absent in the browser)
//	mime    string  the picture's media type (taken only)
//	width   number  upright width in pixels (taken only; absent if unknown)
//	height  number  upright height in pixels (taken only; absent if unknown)
//	error   string  the host's message (failed only)
//
// A reply is distrusted where trusting it would hand the app something it
// cannot use: an unknown status, or "taken" without a src, both arrive as
// PhotoFailed with an error naming what was wrong, so a shell bug surfaces as
// a visible failure rather than an empty image.
func receivePhoto(data map[string]any) {
	id, _ := data["id"].(string)
	if id == "" {
		return
	}
	photoMu.Lock()
	done := photoPending[id]
	delete(photoPending, id)
	photoMu.Unlock()
	if done == nil {
		return
	}

	status, _ := data["status"].(string)
	p := Photo{Status: PhotoStatus(status)}
	p.Error, _ = data["error"].(string)
	switch {
	case !slices.Contains(PhotoStatuses(), p.Status):
		p = Photo{Status: PhotoFailed, Error: "host answered an unknown photo status " + strconv.Quote(status)}
	case p.Status == PhotoTaken:
		p.Src, _ = data["src"].(string)
		p.Path, _ = data["path"].(string)
		p.MimeType, _ = data["mime"].(string)
		if w, ok := numberProp(data, "width"); ok && w > 0 {
			p.Width = int(w)
		}
		if h, ok := numberProp(data, "height"); ok && h > 0 {
			p.Height = int(h)
		}
		if p.Src == "" {
			p = Photo{Status: PhotoFailed, Error: "host reported a photo taken with no src"}
		}
	}
	// Outside the lock: done may take another photo.
	done(p)
}

// resetPhotoForTest drops every pending request so one test's unanswered
// photo cannot be answered by the next test's host.
func resetPhotoForTest() {
	photoMu.Lock()
	defer photoMu.Unlock()
	photoPending = map[string]func(Photo){}
}
