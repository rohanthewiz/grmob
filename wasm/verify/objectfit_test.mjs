// An Image's object-fit against the live DOM (N-181).
//
// objectfit_test.go holds the runtime's table to htmlout's; this holds what
// the runtime draws with it. The table's "" means "no row", and an Image is
// never drawn with that: core.Image documents ContentModeFit as its default
// and omits the prop for it, both natives fold a missing or unknown mode into
// Fit, and a browser's own default, `fill`, stretches the bitmap whenever the
// box's ratio is not its own. So a mode-less Image is `contain`, on create
// and after a patch that removes its mode.
//
// The removal is the case the per-key loop could not reach: an update-props
// patch carries the whole new map, and a key that is not in it never comes up
// in Object.entries, so an Image that lost its mode kept the last one.

import test from "node:test";
import assert from "node:assert/strict";

import { loadRuntime, nodeAt } from "./load.mjs";

function mount(children) {
    const rt = loadRuntime();
    rt.GrMob.mount(JSON.stringify({ Type: "Column", Children: children }));
    rt.drainFrames();
    return { rt, at: (i) => nodeAt(rt.document, `root/${i}`) };
}

const image = (props) => ({ Type: "Image", Props: { src: "a.png", ...props } });

test("a mode-less Image is drawn as Fit, not the browser's stretching default", () => {
    const { at } = mount([image({})]);
    assert.equal(at(0).style.objectFit, "contain");
});

test("every mode keeps its own value, and an unknown one is Fit", () => {
    const { at } = mount([
        image({ contentMode: "fit" }),
        image({ contentMode: "fill" }),
        image({ contentMode: "stretch" }),
        image({ contentMode: "center" }),
        image({ contentMode: "sideways" }),
    ]);
    assert.deepEqual([0, 1, 2, 3, 4].map((i) => at(i).style.objectFit),
        ["contain", "cover", "fill", "none", "contain"]);
});

test("a patch that removes the mode puts the Image back to Fit", () => {
    const { rt, at } = mount([image({ contentMode: "fill" })]);
    assert.equal(at(0).style.objectFit, "cover");

    rt.GrMob.patch(JSON.stringify([
        { Type: "update-props", TargetID: "root/0", Changes: { src: "a.png" } },
    ]));
    rt.drainFrames();
    assert.equal(at(0).style.objectFit, "contain",
        "a mode removed by a patch must not leave the last one standing");

    rt.GrMob.patch(JSON.stringify([
        { Type: "update-props", TargetID: "root/0", Changes: { src: "a.png", contentMode: "center" } },
    ]));
    rt.drainFrames();
    assert.equal(at(0).style.objectFit, "none");
});

test("a node that is not an Image gains no object-fit", () => {
    const { at } = mount([{ Type: "Box", Props: { contentMode: "fill" } }]);
    assert.ok(!at(0).style.objectFit, "object-fit is an Image's alone");
});
