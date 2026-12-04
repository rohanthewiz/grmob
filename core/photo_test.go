package core

import (
	"os"
	"path/filepath"
	"testing"
)

// photoHost installs a system-event recorder for the test and removes it
// afterwards, returning the photo requests it saw. answer, when set, replies
// from inside SendSystemEvent, the way a host refusing synchronously would.
func photoHost(t *testing.T, answer func(data map[string]any)) *[]map[string]any {
	t.Helper()
	var seen []map[string]any
	SetSystemEventHandler(func(name string, data map[string]any) {
		if name != systemEventPhoto {
			return
		}
		seen = append(seen, data)
		if answer != nil {
			answer(data)
		}
	})
	t.Cleanup(func() {
		SetSystemEventHandler(nil)
		resetPhotoForTest()
	})
	return &seen
}

func TestPhotoStatusesMatchTheDeclaredConstants(t *testing.T) {
	requireExactEnum(t, "photo.go", "PhotoStatus", "PhotoStatuses()", PhotoStatuses())
}

func TestCameraFacingsMatchTheDeclaredConstants(t *testing.T) {
	requireExactEnum(t, "photo.go", "CameraFacing", "CameraFacings()", CameraFacings())
}

// A request is one event with the id, the facing and the size cap, and a
// "taken" reply with that id reaches done with every field decoded — even
// when the host answers from inside the request.
func TestTakePhotoSendsTheRequestAndDecodesATakenReply(t *testing.T) {
	seen := photoHost(t, func(data map[string]any) {
		// width and height as float64, the way a decoded JSON payload has
		// them; numberProp also takes the ints a Go-built payload carries.
		ReceiveHostEvent(hostEventPhoto, map[string]any{
			"id": data["id"], "status": "taken",
			"src": "file:///cache/grmob-photos/p.jpg", "path": "/cache/grmob-photos/p.jpg",
			"mime": "image/jpeg", "width": float64(1200), "height": float64(1600),
		})
	})
	var got []Photo
	TakePhoto(PhotoOptions{Facing: CameraFront, MaxSize: 1600}, func(p Photo) { got = append(got, p) })

	if len(*seen) != 1 {
		t.Fatalf("got %d events, want 1", len(*seen))
	}
	ev := (*seen)[0]
	if ev["id"] == "" || ev["facing"] != "front" || ev["maxSize"] != 1600 {
		t.Errorf("event = %v", ev)
	}
	want := Photo{Status: PhotoTaken, Src: "file:///cache/grmob-photos/p.jpg", Path: "/cache/grmob-photos/p.jpg",
		MimeType: "image/jpeg", Width: 1200, Height: 1600}
	if len(got) != 1 || got[0] != want {
		t.Errorf("done = %+v, want one %+v", got, want)
	}
	if !got[0].OK() {
		t.Error("a taken photo is not OK()")
	}
}

// The zero options are the rear camera at the picture's own size; a typo'd
// facing is the rear camera too, and a negative cap is no cap. None of those
// is worth failing a photo over.
func TestTakePhotoNormalisesItsOptions(t *testing.T) {
	seen := photoHost(t, nil)
	TakePhoto(PhotoOptions{}, func(Photo) {})
	TakePhoto(PhotoOptions{Facing: "selfie", MaxSize: -5}, func(Photo) {})
	for i, ev := range *seen {
		if ev["facing"] != "rear" || ev["maxSize"] != 0 {
			t.Errorf("event %d = %v, want rear and 0", i, ev)
		}
	}
	if len(*seen) != 2 || (*seen)[0]["id"] == (*seen)[1]["id"] {
		t.Errorf("want two requests with distinct ids, got %v", *seen)
	}
}

// With nobody to ask, done answers unavailable at once rather than leaving the
// caller waiting; a nil done sends nothing at all.
func TestTakePhotoHeadlessAndNilDone(t *testing.T) {
	SetSystemEventHandler(nil)
	calls := 0
	var got Photo
	TakePhoto(PhotoOptions{}, func(p Photo) { calls++; got = p })
	if calls != 1 || got.Status != PhotoUnavailable || got.OK() {
		t.Errorf("headless: calls=%d photo=%+v, want one unavailable", calls, got)
	}

	seen := photoHost(t, nil)
	TakePhoto(PhotoOptions{}, nil)
	if len(*seen) != 0 {
		t.Errorf("a nil done sent %d events", len(*seen))
	}
}

// Every status but taken passes through with its error; the picture fields a
// misbehaving host might add to them are not trusted.
func TestTakePhotoPassesThroughTheOtherStatuses(t *testing.T) {
	for _, status := range []PhotoStatus{PhotoCancelled, PhotoDenied, PhotoUnavailable, PhotoFailed} {
		t.Run(string(status), func(t *testing.T) {
			photoHost(t, func(data map[string]any) {
				ReceiveHostEvent(hostEventPhoto, map[string]any{
					"id": data["id"], "status": string(status), "error": "why", "src": "file:///stray.jpg",
				})
			})
			var got Photo
			TakePhoto(PhotoOptions{}, func(p Photo) { got = p })
			if got.Status != status || got.Error != "why" || got.Src != "" || got.OK() {
				t.Errorf("photo = %+v", got)
			}
		})
	}
}

// A reply that cannot be used arrives as a failure naming the problem: an
// unknown status, or "taken" with nothing to show.
func TestTakePhotoDistrustsAnUnusableReply(t *testing.T) {
	for name, reply := range map[string]map[string]any{
		"unknown status": {"status": "smiled"},
		"no status":      {},
		"taken, no src":  {"status": "taken", "path": "/x.jpg"},
	} {
		t.Run(name, func(t *testing.T) {
			photoHost(t, func(data map[string]any) {
				reply["id"] = data["id"]
				ReceiveHostEvent(hostEventPhoto, reply)
			})
			var got Photo
			TakePhoto(PhotoOptions{}, func(p Photo) { got = p })
			if got.Status != PhotoFailed || got.Error == "" {
				t.Errorf("photo = %+v, want a failure with a reason", got)
			}
		})
	}
}

// Each reply reaches the request that asked, once: two in flight are not
// crossed, a duplicate reply is dropped, and a reply for no request is
// dropped.
func TestTakePhotoMatchesRepliesById(t *testing.T) {
	seen := photoHost(t, nil)
	var first, second []PhotoStatus
	TakePhoto(PhotoOptions{}, func(p Photo) { first = append(first, p.Status) })
	TakePhoto(PhotoOptions{}, func(p Photo) { second = append(second, p.Status) })
	id1, id2 := (*seen)[0]["id"], (*seen)[1]["id"]

	ReceiveHostEvent(hostEventPhoto, map[string]any{"id": id2, "status": "failed", "error": "busy"})
	ReceiveHostEvent(hostEventPhoto, map[string]any{"id": id1, "status": "cancelled"})
	ReceiveHostEvent(hostEventPhoto, map[string]any{"id": id1, "status": "taken", "src": "data:,x"})
	ReceiveHostEvent(hostEventPhoto, map[string]any{"id": "999", "status": "taken", "src": "data:,x"})

	if len(first) != 1 || first[0] != PhotoCancelled {
		t.Errorf("first = %v, want [cancelled]", first)
	}
	if len(second) != 1 || second[0] != PhotoFailed {
		t.Errorf("second = %v, want [failed]", second)
	}
}

// Bytes reads the file on the natives and decodes the data: URI in the
// browser, in both of the forms RFC 2397 allows.
func TestPhotoBytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.jpg")
	if err := os.WriteFile(path, []byte("\xff\xd8jpeg"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		photo Photo
		want  string
	}{
		"native file":     {Photo{Status: PhotoTaken, Src: "file://" + path, Path: path}, "\xff\xd8jpeg"},
		"base64 data URI": {Photo{Status: PhotoTaken, Src: "data:image/jpeg;base64,/9hqcGVn"}, "\xff\xd8jpeg"},
		"upper-case":      {Photo{Status: PhotoTaken, Src: "DATA:image/png;BASE64,aGk="}, "hi"},
		"percent-encoded": {Photo{Status: PhotoTaken, Src: "data:text/plain,a%20b"}, "a b"},
	} {
		got, err := c.photo.Bytes()
		if err != nil || string(got) != c.want {
			t.Errorf("%s: Bytes() = %q, %v; want %q", name, got, err, c.want)
		}
	}

	if _, err := (Photo{Status: PhotoCancelled}).Bytes(); err != ErrNoPhoto {
		t.Errorf("cancelled: err = %v, want ErrNoPhoto", err)
	}
	for _, src := range []string{"https://example.com/p.jpg", "data:no-comma", "data:;base64,!!!"} {
		if _, err := (Photo{Status: PhotoTaken, Src: src}).Bytes(); err == nil {
			t.Errorf("Bytes() of %q succeeded", src)
		}
	}
}
