package verify

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rohanthewiz/grmob/core"
)

// core.TakePhoto is spelled in four places that never compile together:
// core/photo.go, the Kotlin object, the Swift class and the browser runtime.
// A reply under the wrong name or without its id leaves Go holding the
// caller's done forever (the camera closes and nothing happens), and a status
// core does not know arrives as a failure. So each shell is held to the event
// name, the request keys it reads, the reply keys core decodes, and every
// status in core.PhotoStatuses() but the one a shell never produces.
func TestPhotoEventSpellingsAgree(t *testing.T) {
	keys := []string{`"photo"`, `"id"`, `"status"`, `"src"`, `"mime"`, `"width"`, `"height"`, `"error"`}
	for _, shell := range []struct {
		name  string
		files []string
		// extra are literals only this shell must spell: the natives write a
		// path and read facing/maxSize by name; the browser reads them as
		// data.facing and data.maxSize, which no quoted scan sees (the JS
		// test pins those), and has no file to name.
		extra []string
		// absent are the statuses this shell never produces. The browser has
		// no permission step of its own — the person choosing a file is the
		// consent — so it never answers "denied".
		absent []core.PhotoStatus
	}{
		{"android", []string{
			nativeFile("android", "app", "src", "main", "java", "com", "grmob", "app", "PhotoCapture.kt"),
			nativeFile("android", "app", "src", "main", "java", "com", "grmob", "app", "SystemEvents.kt"),
		}, []string{`"path"`, `"facing"`, `"maxSize"`, `"front"`, `"camera"`}, nil},
		{"ios", []string{
			nativeFile("ios", "GrMob", "App", "PhotoCapture.swift"),
			nativeFile("ios", "GrMob", "App", "SystemEvents.swift"),
		}, []string{`"path"`, `"facing"`, `"maxSize"`, `"front"`, `"camera"`}, nil},
		{"web", []string{nativeFile("wasm", "grmob-runtime.js")}, nil, []core.PhotoStatus{core.PhotoDenied}},
	} {
		var src strings.Builder
		for _, f := range shell.files {
			raw, err := os.ReadFile(f)
			if err != nil {
				t.Fatalf("reading %s: %v", f, err)
			}
			src.Write(raw)
		}
		want := append(append([]string{}, keys...), shell.extra...)
		for _, s := range core.PhotoStatuses() {
			if !slices.Contains(shell.absent, s) {
				want = append(want, strconv.Quote(string(s)))
			}
		}
		for _, lit := range want {
			if !strings.Contains(src.String(), lit) {
				t.Errorf("%s shell never spells %s", shell.name, lit)
			}
		}
	}
}

// Each shell's system-event dispatcher must route "photo" to its capture
// object, and each native must attach what answers it. The spelling test
// above would pass with the literals in the capture file alone and the
// dispatcher arm missing — a camera that never opens.
func TestEveryShellDispatchesThePhotoEvent(t *testing.T) {
	app := func(name string) string {
		return nativeFile("android", "app", "src", "main", "java", "com", "grmob", "app", name)
	}
	for _, c := range []struct{ file, arm string }{
		{app("SystemEvents.kt"), `"photo" -> PhotoCapture.handle(data)`},
		// Attached per Activity, not per process: the launchers belong to
		// the Activity. Detached with it, so a destroyed one is not launched
		// from.
		{app("MainActivity.kt"), `PhotoCapture.attach(this, runtime::hostEvent)`},
		{app("MainActivity.kt"), `PhotoCapture.detach(this)`},
		{nativeFile("android", "app", "src", "main", "AndroidManifest.xml"), `android:authorities="${applicationId}.grmob.photos"`},
		{app("PhotoCapture.kt"), `host.packageName + ".grmob.photos"`},
		{nativeFile("android", "app", "src", "main", "res", "xml", "grmob_photo_paths.xml"), `path="grmob-photos/"`},
		{nativeFile("ios", "GrMob", "App", "SystemEvents.swift"),
			`case "photo": PhotoCapture.shared.handle(object)`},
		{nativeFile("ios", "GrMob", "App", "SystemEvents.swift"),
			`PhotoCapture.shared.report = { name, payload in runtime.hostEvent(name, payload) }`},
		// iOS terminates an app that prompts for the camera without it.
		{nativeFile("ios", "project.yml"), `NSCameraUsageDescription:`},
		{nativeFile("wasm", "grmob-runtime.js"), `GrMob.photo.handle(JSON.parse(payloadJSON))`},
	} {
		raw, err := os.ReadFile(c.file)
		if err != nil {
			t.Fatalf("reading %s: %v", c.file, err)
		}
		if !strings.Contains(string(raw), c.arm) {
			t.Errorf("%s has no line %q", c.file, c.arm)
		}
	}
}

// core.CameraView's props are read by name in three previews that never
// compile with Go. The names are taken from a rendered view rather than
// restated here, so renaming one in camera.go fails this until every preview
// reads the new name. The browser reads them as props.<name> (unquoted), so
// camera_test.mjs pins its half by driving the runtime with these props.
func TestEveryNativePreviewReadsTheCameraViewProps(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	var n *core.Node
	core.ComponentFunc(func(ctx *core.Context) *core.Node {
		n = core.CameraView(core.UseCameraRef(ctx), core.OnError(func(string) {})).Render(ctx)
		return n
	}).Render(ctx)
	var keys []string
	for k := range n.Props {
		keys = append(keys, k)
	}
	if len(keys) != 5 {
		t.Fatalf("CameraView carries %d props %v; this census expects the five every preview reads "+
			"(cameraId, facing, active, flash, onCameraError) — update it and the previews together", len(keys), keys)
	}
	for _, file := range []string{
		nativeFile("android", "app", "src", "main", "java", "com", "grmob", "runtime", "GrMobCameraView.kt"),
		nativeFile("ios", "GrMob", "Runtime", "GrMobCameraView.swift"),
	} {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("reading %s: %v", file, err)
		}
		for _, k := range keys {
			if !strings.Contains(string(raw), strconv.Quote(k)) {
				t.Errorf("%s never reads the CameraView prop %q", file, k)
			}
		}
	}
	// And each renderer draws the preview under the overlay, inside the
	// node's box; and each app layer routes a capture to the preview table.
	for _, c := range []struct{ file, arm string }{
		{nativeFile("android", "app", "src", "main", "java", "com", "grmob", "runtime", "Renderer.kt"),
			"GrMobCameraPreview(node, Modifier.matchParentSize())\n            RenderChildren(node)"},
		{nativeFile("ios", "GrMob", "Runtime", "Renderer.swift"),
			"GrMobCameraPreview(node: node)\n                    PlainChildren(node: node)"},
		{nativeFile("android", "app", "src", "main", "java", "com", "grmob", "app", "PhotoCapture.kt"),
			"GrMobCameras.capture("},
		{nativeFile("ios", "GrMob", "App", "PhotoCapture.swift"), "GrMobCameras.capture("},
	} {
		raw, err := os.ReadFile(c.file)
		if err != nil {
			t.Fatalf("reading %s: %v", c.file, err)
		}
		if !strings.Contains(string(raw), c.arm) {
			t.Errorf("%s has no %q", c.file, c.arm)
		}
	}
}
