// The browser half of core.TakePhoto (core/photo.go): a hidden capture input.
// What is worth pinning, since no Go test can see the page:
//
//   - every request is answered, because Go holds done until its id comes
//     back and has no timeout — including when a browser closes the chooser
//     without a cancel event (the next request answers the old one)
//   - the input asks for images, from the camera the facing names
//   - the reply carries a data: URI, the file's own when there is no size
//     cap, a scaled JPEG when there is, with upright dimensions
//   - a cap the browser cannot honour (an undecodable image) is a failure,
//     not a silently oversized picture
//   - the input leaves the document once answered
//
// What is not pinned here: that a real browser opens its camera for the
// capture attribute. That is the browser's promise, and a phone is the only
// place to see it.

import test from "node:test";
import assert from "node:assert/strict";

import { loadRuntime } from "./load.mjs";

// harness loads the runtime with a FileReader and, when bitmaps is given, a
// createImageBitmap that answers with those dimensions (or rejects when it is
// "undecodable"). Each <input> the runtime creates is recorded with a click
// counter, so a test plays the person: pick a file, or cancel.
function harness({ bitmap = null } = {}) {
    const rt = loadRuntime();
    const replies = [];
    rt.window.GrMobWASM = {
        HostEvent: (name, json) => replies.push({ name, data: JSON.parse(json) }),
    };
    const inputs = [];
    const createElement = rt.document.createElement.bind(rt.document);
    const drawn = [];
    rt.document.createElement = (tag) => {
        const el = createElement(tag);
        if (tag === "input") {
            el.clicks = 0;
            el.click = () => { el.clicks++; };
            inputs.push(el);
        }
        if (tag === "canvas") {
            el.getContext = () => ({
                drawImage: (_img, x, y, w, h) => drawn.push([x, y, w, h]),
            });
            el.toDataURL = (type, quality) => `data:${type};base64,U0NBTEVE#q=${quality}`;
        }
        return el;
    };
    rt.sandbox.FileReader = class {
        readAsDataURL(file) {
            this.result = `data:${file.type};base64,${file.body}`;
            Promise.resolve().then(() => this.onload());
        }
    };
    if (bitmap) {
        rt.sandbox.createImageBitmap = (file, opts) => {
            assert.equal(opts.imageOrientation, "from-image");
            return bitmap === "undecodable"
                ? Promise.reject(new Error("bad image"))
                : Promise.resolve({ width: bitmap[0], height: bitmap[1], close() {} });
        };
    }
    const settle = async () => {
        for (let i = 0; i < 5; i++) await new Promise((resolve) => setImmediate(resolve));
    };
    // pick plays the person choosing (or shooting) a file in the newest
    // chooser.
    const pick = (file) => {
        const input = inputs[inputs.length - 1];
        input.files = file ? [file] : [];
        input.dispatch("change");
    };
    return { rt, replies, inputs, drawn, settle, pick };
}

const photo = { type: "image/jpeg", body: "UkFX" };

test("the input asks for an image from the named camera, clicked inside the call", () => {
    const h = harness();
    h.rt.GrMob.photo.handle({ id: "1", facing: "rear", maxSize: 0 });
    const input = h.inputs[0];
    assert.equal(input.type, "file");
    assert.equal(input.accept, "image/*");
    assert.equal(input.getAttribute("capture"), "environment");
    assert.equal(input.clicks, 1);
    assert.equal(input.parentNode, h.rt.document.body, "Safari needs the input attached");

    const h2 = harness();
    h2.rt.GrMob.photo.handle({ id: "1", facing: "front", maxSize: 0 });
    assert.equal(h2.inputs[0].getAttribute("capture"), "user");
});

test("an uncapped photo is the file's own data: URI, with its dimensions", async () => {
    const h = harness({ bitmap: [3000, 4000] });
    h.rt.GrMob.photo.handle({ id: "7", facing: "rear", maxSize: 0 });
    h.pick(photo);
    await h.settle();
    assert.deepEqual(h.replies, [{ name: "photo", data: {
        id: "7", status: "taken", src: "data:image/jpeg;base64,UkFX",
        mime: "image/jpeg", width: 3000, height: 4000,
    } }]);
    assert.equal(h.inputs[0].parentNode, null, "the input stays in the document");
});

test("without createImageBitmap an uncapped photo still arrives, without dimensions", async () => {
    const h = harness();
    h.rt.GrMob.photo.handle({ id: "1", maxSize: 0 });
    h.pick(photo);
    await h.settle();
    assert.equal(h.replies[0].data.status, "taken");
    assert.equal(h.replies[0].data.src, "data:image/jpeg;base64,UkFX");
    assert.equal("width" in h.replies[0].data, false);
});

test("a capped photo is scaled on its longer edge and re-encoded as JPEG", async () => {
    const h = harness({ bitmap: [4000, 3000] });
    h.rt.GrMob.photo.handle({ id: "1", maxSize: 1600 });
    h.pick(photo);
    await h.settle();
    assert.deepEqual(h.drawn, [[0, 0, 1600, 1200]]);
    assert.deepEqual(h.replies[0].data, {
        id: "1", status: "taken", src: "data:image/jpeg;base64,U0NBTEVE#q=0.9",
        mime: "image/jpeg", width: 1600, height: 1200,
    });
});

test("a cap larger than the photo leaves it alone", async () => {
    const h = harness({ bitmap: [800, 600] });
    h.rt.GrMob.photo.handle({ id: "1", maxSize: 1600 });
    h.pick(photo);
    await h.settle();
    assert.equal(h.drawn.length, 0, "a small photo was redrawn");
    assert.equal(h.replies[0].data.src, "data:image/jpeg;base64,UkFX");
    assert.equal(h.replies[0].data.width, 800);
});

test("a cap on a picture the browser cannot decode is a failure", async () => {
    const h = harness({ bitmap: "undecodable" });
    h.rt.GrMob.photo.handle({ id: "1", maxSize: 1600 });
    h.pick({ type: "image/heic", body: "SEVJQw==" });
    await h.settle();
    assert.equal(h.replies[0].data.status, "failed");
    assert.match(h.replies[0].data.error, /decode/);
});

test("cancelling answers cancelled, once", async () => {
    const h = harness();
    h.rt.GrMob.photo.handle({ id: "1", maxSize: 0 });
    h.inputs[0].dispatch("cancel");
    h.inputs[0].dispatch("cancel");
    h.pick(null);
    await h.settle();
    assert.deepEqual(h.replies.map((r) => [r.data.id, r.data.status]), [["1", "cancelled"]]);
});

test("a chooser that closed without a word is answered by the next request", async () => {
    const h = harness();
    h.rt.GrMob.photo.handle({ id: "1", maxSize: 0 });
    h.rt.GrMob.photo.handle({ id: "2", maxSize: 0 });
    h.pick(photo);
    await h.settle();
    assert.deepEqual(h.replies.map((r) => [r.data.id, r.data.status]),
        [["1", "cancelled"], ["2", "taken"]]);
    assert.equal(h.inputs[0].parentNode, null);
});

test("a page with no FileReader answers unavailable, after the call returns", async () => {
    const h = harness();
    delete h.rt.sandbox.FileReader;
    h.rt.GrMob.photo.handle({ id: "1", maxSize: 0 });
    assert.equal(h.replies.length, 0, "a reply was delivered inside the call");
    await h.settle();
    assert.deepEqual(h.replies.map((r) => [r.data.id, r.data.status]), [["1", "unavailable"]]);
    assert.equal(h.inputs.length, 0);
});

test("the dispatcher routes the photo event, and a request without an id is dropped", async () => {
    const h = harness();
    h.rt.window.GrMobSystemEvent("photo", JSON.stringify({ maxSize: 0 }));
    h.rt.window.GrMobSystemEvent("photo", JSON.stringify({ id: "3", facing: "front", maxSize: 0 }));
    assert.equal(h.inputs.length, 1);
    assert.equal(h.inputs[0].getAttribute("capture"), "user");
});
