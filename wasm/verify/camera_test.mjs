// The browser half of core.CameraView (the camera section of
// grmob-runtime.js). What is worth pinning, since no Go test can see the page
// and the harness has no camera:
//
//   - the video is leading chrome, so the overlay is still the node at its
//     path and patches aimed at it land on it
//   - the stream follows the props: started when active, restarted on a
//     facing change, stopped (tracks ended) when inactive or removed
//   - a refusal is reported once through onCameraError and not retried until
//     the facing or the active flag changes — the loop an app echoing the
//     error into state would otherwise start
//   - a Capture through the photo event is drawn from the current frame,
//     capped, and answered with the request's id; with no such view, or no
//     stream, it is answered at once with the reason
//
// What is not pinned here: that a browser actually shows a camera. That is
// getUserMedia's promise, checked by hand in Chrome (see the session doc).

import test from "node:test";
import assert from "node:assert/strict";

import { loadRuntime, nodeAt } from "./load.mjs";

// A fake MediaStream whose tracks record being stopped.
function fakeStream(label) {
    const tracks = [{ label, stopped: false, stop() { this.stopped = true; } }];
    return { label, getTracks: () => tracks };
}

// harness loads the runtime with a mediaDevices.getUserMedia whose answer the
// test decides per call: answer(i, constraints) returns a stream or throws an
// error object to reject with.
function harness(answer) {
    const rt = loadRuntime();
    const calls = [];
    const streams = [];
    rt.sandbox.navigator = rt.sandbox.navigator || {};
    rt.sandbox.navigator.mediaDevices = {
        getUserMedia: (constraints) => {
            const i = calls.length;
            calls.push(JSON.parse(JSON.stringify(constraints)));
            try {
                const s = answer(i, constraints);
                streams.push(s);
                return Promise.resolve(s);
            } catch (err) {
                return Promise.reject(err);
            }
        },
    };
    const replies = [];
    rt.window.GrMobWASM = {
        HostEvent: (name, json) => replies.push({ name, data: JSON.parse(json) }),
    };
    // A canvas that records what it was asked to draw.
    const drawn = [];
    const createElement = rt.document.createElement.bind(rt.document);
    rt.document.createElement = (tag) => {
        const el = createElement(tag);
        if (tag === "canvas") {
            el.getContext = () => ({ drawImage: (_v, x, y, w, h) => drawn.push([x, y, w, h]) });
            el.toDataURL = (type, q) => `data:${type};base64,RlJBTUU=#${q}`;
        }
        if (tag === "video") {
            el.play = () => Promise.resolve();
        }
        return el;
    };
    const settle = async () => {
        for (let i = 0; i < 5; i++) await new Promise((r) => setImmediate(r));
    };
    return { rt, calls, streams, replies, drawn, settle };
}

function cameraTree(props = {}, overlay = true) {
    return {
        Type: "Column",
        Children: [{
            Type: "CameraView",
            Props: { cameraId: "cam-1", facing: "rear", active: true, flash: false, onCameraError: "cb_err", ...props },
            Style: { Height: "300px" },
            Children: overlay ? [{ Type: "Text", Props: { content: "Line it up" } }] : [],
        }],
    };
}

const video = (el) => el.children.find((c) => c.tagName === "VIDEO");

test("the video is leading chrome under the overlay, and the rear camera is asked for", async () => {
    const h = harness(() => fakeStream("rear"));
    h.rt.GrMob.mount(JSON.stringify(cameraTree()));
    await h.settle();
    const el = nodeAt(h.rt.document, "root/0");
    assert.equal(el.children[0].tagName, "VIDEO");
    assert.equal(el.children[0].dataset.grmobChrome, "camera");
    assert.equal(el.children[0].style.zIndex, "-1");
    assert.equal(nodeAt(h.rt.document, "root/0/0").textContent, "Line it up",
        "the overlay is no longer the node at root/0/0");
    assert.equal(el.style.position, "relative");
    assert.equal(el.style.isolation, "isolate");
    assert.deepEqual(h.calls, [{ video: { facingMode: { ideal: "environment" } }, audio: false }]);
    assert.equal(video(el).srcObject, h.streams[0]);
    assert.equal(video(el).style.transform, "", "the rear preview is mirrored");
});

test("a facing change restarts on the other camera, mirrored, and stops the first", async () => {
    const h = harness((i) => fakeStream(i === 0 ? "rear" : "front"));
    h.rt.GrMob.mount(JSON.stringify(cameraTree()));
    await h.settle();
    h.rt.GrMob.patch(JSON.stringify([{ Type: "update-props", TargetID: "root/0",
        Changes: { cameraId: "cam-1", facing: "front", active: true, flash: false, onCameraError: "cb_err" } }]));
    await h.settle();
    const el = nodeAt(h.rt.document, "root/0");
    assert.equal(h.calls.length, 2);
    assert.equal(h.calls[1].video.facingMode.ideal, "user");
    assert.equal(h.streams[0].getTracks()[0].stopped, true, "the rear camera was left running");
    assert.equal(video(el).srcObject, h.streams[1]);
    assert.equal(video(el).style.transform, "scaleX(-1)");

    // A re-render that changes nothing starts nothing.
    h.rt.GrMob.patch(JSON.stringify([{ Type: "update-props", TargetID: "root/0",
        Changes: { cameraId: "cam-1", facing: "front", active: true, flash: false, onCameraError: "cb_err" } }]));
    await h.settle();
    assert.equal(h.calls.length, 2);
});

test("inactive stops the tracks; removal stops them too", async () => {
    const h = harness(() => fakeStream("rear"));
    h.rt.GrMob.mount(JSON.stringify(cameraTree()));
    await h.settle();
    h.rt.GrMob.patch(JSON.stringify([{ Type: "update-props", TargetID: "root/0",
        Changes: { cameraId: "cam-1", facing: "rear", active: false, flash: false } }]));
    await h.settle();
    assert.equal(h.streams[0].getTracks()[0].stopped, true);
    assert.equal(video(nodeAt(h.rt.document, "root/0")).srcObject, null);

    h.rt.GrMob.patch(JSON.stringify([{ Type: "update-props", TargetID: "root/0",
        Changes: { cameraId: "cam-1", facing: "rear", active: true, flash: false } }]));
    await h.settle();
    assert.equal(h.calls.length, 2, "re-activating did not start the camera again");

    h.rt.GrMob.patch(JSON.stringify([{ Type: "remove", TargetID: "root/0" }]));
    h.rt.drainFrames();
    await h.settle();
    assert.equal(h.streams[1].getTracks()[0].stopped, true, "a removed viewfinder kept the camera");
});

test("a refusal is reported once, and not asked again until something changes", async () => {
    const denied = Object.assign(new Error("Permission denied"), { name: "NotAllowedError" });
    const h = harness(() => { throw denied; });
    h.rt.GrMob.mount(JSON.stringify(cameraTree()));
    await h.settle();
    assert.deepEqual(h.rt.dispatched.map((d) => [d.id, d.payload.value]), [["cb_err", "denied"]]);

    // The app echoed the reason into state and re-rendered.
    h.rt.GrMob.patch(JSON.stringify([{ Type: "update-props", TargetID: "root/0",
        Changes: { cameraId: "cam-1", facing: "rear", active: true, flash: false, onCameraError: "cb_err" } }]));
    await h.settle();
    assert.equal(h.calls.length, 1, "a re-render asked for the refused camera again");
    assert.equal(h.rt.dispatched.length, 1);

    // The other camera is a new question.
    h.rt.GrMob.patch(JSON.stringify([{ Type: "update-props", TargetID: "root/0",
        Changes: { cameraId: "cam-1", facing: "front", active: true, flash: false, onCameraError: "cb_err" } }]));
    await h.settle();
    assert.equal(h.calls.length, 2);
});

test("getUserMedia's errors map to the documented reasons", async () => {
    for (const [name, want] of [["NotFoundError", "unavailable"], ["NotReadableError", "unavailable"],
        ["SecurityError", "denied"], ["AbortError", "boom"]]) {
        const h = harness(() => { throw Object.assign(new Error("boom"), { name }); });
        h.rt.GrMob.mount(JSON.stringify(cameraTree()));
        await h.settle();
        assert.equal(h.rt.dispatched[0].payload.value, want, name);
    }
    const h = harness(() => fakeStream("x"));
    delete h.rt.sandbox.navigator.mediaDevices;
    h.rt.GrMob.mount(JSON.stringify(cameraTree()));
    await h.settle();
    assert.equal(h.rt.dispatched[0].payload.value, "unavailable", "no camera API");
});

test("a capture draws the current frame, capped, and answers the request's id", async () => {
    const h = harness(() => fakeStream("rear"));
    h.rt.GrMob.mount(JSON.stringify(cameraTree()));
    await h.settle();
    const v = video(nodeAt(h.rt.document, "root/0"));
    v.videoWidth = 1920;
    v.videoHeight = 1080;
    h.rt.window.GrMobSystemEvent("photo", JSON.stringify({ id: "9", camera: "cam-1", maxSize: 960 }));
    assert.equal(h.replies.length, 0, "answered inside the call");
    await h.settle();
    assert.deepEqual(h.drawn, [[0, 0, 960, 540]]);
    assert.deepEqual(h.replies, [{ name: "photo", data: {
        id: "9", status: "taken", src: "data:image/jpeg;base64,RlJBTUU=#0.9",
        mime: "image/jpeg", width: 960, height: 540,
    } }]);
});

test("a capture with no view, no stream or no frame says why", async () => {
    const denied = Object.assign(new Error("no"), { name: "NotAllowedError" });
    let refuse = false;
    const h = harness(() => { if (refuse) throw denied; return fakeStream("rear"); });

    h.rt.GrMob.photo.handle({ id: "1", camera: "cam-404", maxSize: 0 });
    h.rt.GrMob.mount(JSON.stringify(cameraTree()));
    await h.settle();
    // Mounted and streaming, but no frame has arrived (videoWidth 0).
    h.rt.GrMob.photo.handle({ id: "2", camera: "cam-1", maxSize: 0 });
    // Inactive.
    h.rt.GrMob.patch(JSON.stringify([{ Type: "update-props", TargetID: "root/0",
        Changes: { cameraId: "cam-1", facing: "rear", active: false } }]));
    h.rt.GrMob.photo.handle({ id: "3", camera: "cam-1", maxSize: 0 });
    // Refused.
    refuse = true;
    h.rt.GrMob.patch(JSON.stringify([{ Type: "update-props", TargetID: "root/0",
        Changes: { cameraId: "cam-1", facing: "front", active: true } }]));
    await h.settle();
    h.rt.GrMob.photo.handle({ id: "4", camera: "cam-1", maxSize: 0 });
    await h.settle();

    const by = Object.fromEntries(h.replies.map((r) => [r.data.id, r.data]));
    assert.equal(by["1"].status, "unavailable");
    assert.equal(by["2"].status, "failed");
    assert.match(by["2"].error, /frame/);
    assert.equal(by["3"].status, "failed");
    assert.match(by["3"].error, /not active/);
    assert.equal(by["4"].status, "denied");
});

// ── Scanning (core.OnBarcode) ────────────────────────────────────────────
//
// A fake BarcodeDetector stands in for the Shape Detection API: it records
// the formats it was made for, and each detect() answers with whatever the
// test has put in view. The scan tick is a setTimeout, so the sandbox's timer
// queue is what moves time on, and Date.now is pinned so the quiet window is
// the test's to cross.

function scanHarness({ supported = ["qr_code", "ean_13", "upc_a"] } = {}) {
    const h = harness(() => fakeStream("rear"));
    const made = [];
    let inView = [];
    h.rt.sandbox.BarcodeDetector = class {
        constructor(opts) { made.push(JSON.parse(JSON.stringify(opts.formats))); }
        static getSupportedFormats() { return Promise.resolve(supported); }
        detect() { return Promise.resolve(inView.map((c) => ({ ...c }))); }
    };
    // The context's own Date is not reachable from here; a global of the same
    // name on the sandbox shadows it for the runtime.
    let now = 1_000_000;
    h.rt.sandbox.Date = class extends Date { static now() { return now; } };
    const tick = async () => {
        // A frame has arrived once the video reports a size and a ready state.
        for (const el of [nodeAt(h.rt.document, "root/0")]) {
            const v = video(el);
            if (v) { v.videoWidth = 1280; v.videoHeight = 720; v.readyState = 4; }
        }
        h.rt.drainTimers(250);
        await h.settle();
    };
    return {
        ...h, made, tick,
        show: (codes) => { inView = codes; },
        advance: (ms) => { now += ms; },
        reports: () => h.rt.dispatched.filter((d) => d.id === "cb_scan").map((d) => d.payload.value),
    };
}

const scanTree = (barcodes = "qr") =>
    cameraTree({ barcodes, onBarcode: "cb_scan" });

test("a scanner reports a code once while it stays in view, and again after it has been gone", async () => {
    const h = scanHarness();
    h.rt.GrMob.mount(JSON.stringify(scanTree("qr")));
    await h.settle();
    assert.deepEqual(h.made, [["qr_code"]], "the detector was made for the wrong formats");

    h.show([{ format: "qr_code", rawValue: "cats://pair?u=a" }]);
    await h.tick();
    await h.tick();
    h.advance(500);
    await h.tick();
    assert.deepEqual(h.reports(), ["qr\ncats://pair?u=a"], "a code in view was reported more than once");

    // Out of view for longer than the quiet window, then back: a new sighting.
    h.show([]);
    h.advance(1500);
    await h.tick();
    h.show([{ format: "qr_code", rawValue: "cats://pair?u=a" }]);
    await h.tick();
    assert.equal(h.reports().length, 2);

    // A second code beside the first is its own report; a format the view
    // did not ask for (or that core does not know) is never sent.
    h.show([
        { format: "qr_code", rawValue: "cats://pair?u=a" },
        { format: "qr_code", rawValue: "cats://pair?u=b" },
        { format: "ean_13", rawValue: "4006381333931" },
        { format: "unknown", rawValue: "?" },
    ]);
    await h.tick();
    assert.deepEqual(h.reports().slice(2), ["qr\ncats://pair?u=b"]);
});

test("the detector is made only for formats the browser reads, and remade when they change", async () => {
    const h = scanHarness({ supported: ["qr_code", "ean_13"] });
    h.rt.GrMob.mount(JSON.stringify(scanTree("qr,ean13,upca")));
    await h.settle();
    assert.deepEqual(h.made, [["qr_code", "ean_13"]]);

    h.rt.GrMob.patch(JSON.stringify([{ Type: "update-props", TargetID: "root/0",
        Changes: { cameraId: "cam-1", facing: "rear", active: true, flash: false,
            onCameraError: "cb_err", barcodes: "ean13", onBarcode: "cb_scan" } }]));
    await h.settle();
    assert.deepEqual(h.made, [["qr_code", "ean_13"], ["ean_13"]]);

    // The same formats again build nothing.
    h.rt.GrMob.patch(JSON.stringify([{ Type: "update-props", TargetID: "root/0",
        Changes: { cameraId: "cam-1", facing: "rear", active: true, flash: false,
            onCameraError: "cb_err", barcodes: "ean13", onBarcode: "cb_scan" } }]));
    await h.settle();
    assert.equal(h.made.length, 2);
});

test("a browser without BarcodeDetector says unsupported once and keeps the preview", async () => {
    const h = harness(() => fakeStream("rear"));
    h.rt.GrMob.mount(JSON.stringify(scanTree("qr")));
    await h.settle();
    h.rt.GrMob.patch(JSON.stringify([{ Type: "update-props", TargetID: "root/0",
        Changes: { cameraId: "cam-1", facing: "rear", active: true, flash: false,
            onCameraError: "cb_err", barcodes: "qr", onBarcode: "cb_scan" } }]));
    await h.settle();
    assert.deepEqual(h.rt.dispatched.map((d) => [d.id, d.payload.value]), [["cb_err", "unsupported"]]);
    assert.equal(video(nodeAt(h.rt.document, "root/0")).srcObject, h.streams[0], "the preview stopped");
});

test("none of the wanted formats readable is unsupported too", async () => {
    const h = scanHarness({ supported: ["ean_13"] });
    h.rt.GrMob.mount(JSON.stringify(scanTree("qr")));
    await h.settle();
    assert.deepEqual(h.made, []);
    assert.deepEqual(h.rt.dispatched.map((d) => d.payload.value), ["unsupported"]);
});

test("a plain viewfinder runs no scanner, and dropping the prop stops one", async () => {
    const h = scanHarness();
    h.rt.GrMob.mount(JSON.stringify(cameraTree()));
    await h.settle();
    assert.deepEqual(h.made, []);
    const idle = h.rt.pendingTimers();

    h.rt.GrMob.patch(JSON.stringify([{ Type: "update-props", TargetID: "root/0",
        Changes: { cameraId: "cam-1", facing: "rear", active: true, flash: false,
            onCameraError: "cb_err", barcodes: "qr", onBarcode: "cb_scan" } }]));
    await h.settle();
    assert.equal(h.rt.pendingTimers(), idle + 1, "a scanner queued no tick");

    h.rt.GrMob.patch(JSON.stringify([{ Type: "update-props", TargetID: "root/0",
        Changes: { cameraId: "cam-1", facing: "rear", active: true, flash: false, onCameraError: "cb_err" } }]));
    await h.settle();
    assert.equal(h.rt.pendingTimers(), idle, "a viewfinder that stopped scanning kept ticking");
});
