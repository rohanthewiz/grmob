// camera.js: an empty file, kept on purpose (N-182).
//
// This used to hold `window.GrMobCameraView`, a getUserMedia bridge the
// runtime never instantiated. The live viewfinder is grmob-runtime.js's camera
// section (core.CameraView), and nothing loads this file any more: neither
// wasm/index.html nor the host page `grmob new` renders, and build.sh.tmpl no
// longer copies it.
//
// It stays in the module, empty, for apps scaffolded before that change.
// Their build.sh was rendered once and is never re-rendered, and it runs
//
//     sync "$grmob/wasm/camera.js" wasm/camera.js
//
// under `set -eu`, so a module without this file would fail their build on
// the next grmob upgrade. Their host page also still has
// <script src="camera.js">, which this keeps from being a 404. Such an app
// can drop both lines (and wasm/camera.js from its .gitignore) whenever it
// likes. Once nothing old enough to need it is in use, delete this file.
