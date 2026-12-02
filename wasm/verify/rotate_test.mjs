// core.Rotate against the live DOM.
//
// htmlout writes the same declaration into a static document and is tested
// there; this is the live half, where the interesting property is the one a
// static export cannot have — that a node which *stops* being rotated has its
// old transform removed rather than left standing on the reused element.
//
// That is the whole reason styleFromGrMob is total: an update-style patch
// carries the entire new Style, so a field back at its zero value means
// "unset now". A compass whose bearing passes through north sends Rotate: 0,
// and a guarded write would stick the dial one frame short and never return.

import test from "node:test";
import assert from "node:assert/strict";

import { asRead, loadRuntime, nodeAt } from "./load.mjs";

function mount(children) {
    const rt = loadRuntime();
    rt.GrMob.mount(JSON.stringify({ Type: "Column", Children: children }));
    rt.drainFrames();
    return { rt, at: (i) => nodeAt(rt.document, `root/${i}`) };
}

const box = (style) => ({ Type: "Box", Style: style });

test("a rotated node gets a transform", () => {
    const { at } = mount([box({ Rotate: 123.4 })]);
    assert.equal(at(0).style.transform, "rotate(123.4deg)");
});

test("an unrotated node gets no transform", () => {
    // Not an identity rotate(0deg): a transform declaration, even an identity
    // one, makes the element a containing block for fixed and absolutely
    // positioned descendants. "No rotation" has to mean no declaration.
    const { at } = mount([box({})]);
    assert.equal(asRead(at(0).style.transform), "");
});

test("the winding survives; the runtime does not fold the angle", () => {
    const { at } = mount([box({ Rotate: -90 }), box({ Rotate: 370 })]);
    assert.equal(at(0).style.transform, "rotate(-90deg)");
    assert.equal(at(1).style.transform, "rotate(370deg)");
});

test("returning to zero clears the transform on the live element", () => {
    // The patch path reuses the element, so this is the case a guarded write
    // gets wrong — and it is the case a compass hits every time it passes
    // north.
    const { rt, at } = mount([box({ Rotate: 45 })]);
    assert.equal(at(0).style.transform, "rotate(45deg)");

    rt.GrMob.patch(JSON.stringify([
        { Type: "update-style", TargetID: "root/0", Changes: { Rotate: 0 } },
    ]));
    rt.drainFrames();
    assert.equal(at(0).style.transform, "",
        "the dial stuck at its last angle instead of returning to north");
});

// core.MirrorsRTL: a function at the head of Rotate's own transform list, the
// direction rule its --grmob-inline needs, and the same totality rule as
// Rotate when a node stops mirroring.

test("a mirroring node reflects before it turns and brings the direction rule", () => {
    const { rt, at } = mount([
        box({ MirrorRTL: true }),
        box({ MirrorRTL: true, Rotate: 90 }),
    ]);
    assert.equal(at(0).style.transform, "scale(var(--grmob-inline, 1), 1)");
    // Functions apply right to left: turned, then reflected. The other order
    // would point an open chevron up under RTL.
    assert.equal(at(1).style.transform, "scale(var(--grmob-inline, 1), 1) rotate(90deg)");
    const texts = rt.document.head.children.map((s) => s.textContent);
    assert.deepEqual(texts, ["[dir=rtl]{--grmob-inline:-1}[dir=ltr]{--grmob-inline:1}"],
        "the reflection reads --grmob-inline, so the direction rule must be on the page, once");
});

test("a node that stops mirroring loses the reflection and keeps its turn", () => {
    const { rt, at } = mount([box({ MirrorRTL: true, Rotate: 30 })]);
    rt.GrMob.patch(JSON.stringify([
        { Type: "update-style", TargetID: "root/0", Changes: { Rotate: 30 } },
    ]));
    rt.drainFrames();
    assert.equal(at(0).style.transform, "rotate(30deg)",
        "the reflection stood on the live element after MirrorRTL was dropped");
});

test("a mirrored canvas keeps its own scale through a style patch", () => {
    // CanvasMirrorsRTL owns `scale` on the <svg>, and the <svg> is the
    // Canvas's own element, so the style pass reaches it. The reflection a
    // Style asks for is a transform function for this reason: a `scale`
    // written by the style pass would have erased the canvas's on every
    // update-style patch.
    const { rt, at } = mount([{
        Type: "Canvas", Style: { Width: "10px" },
        Props: { vw: 10, vh: 10, scale: "fit", mirror: true },
    }]);
    assert.equal(at(0).style.scale, "var(--grmob-inline, 1) 1");
    rt.GrMob.patch(JSON.stringify([
        { Type: "update-style", TargetID: "root/0", Changes: { Width: "12px" } },
    ]));
    rt.drainFrames();
    assert.equal(at(0).style.scale, "var(--grmob-inline, 1) 1",
        "a style patch erased the canvas's reflection");
});

// core.Spin: an animation list entry, the keyframes it names, and the same
// totality rule as Rotate when it stops.

test("a spinning node names grmob-spin and the document gains its keyframes once", () => {
    const { rt, at } = mount([box({ Spin: 1000, Rotate: 30 }), box({ Spin: -400 })]);
    assert.equal(at(0).style.animation, "grmob-spin 1000ms linear infinite");
    assert.equal(at(1).style.animation, "grmob-spin 400ms linear infinite reverse");
    // Composition: the fixed angle stays on transform under the spin.
    assert.equal(at(0).style.transform, "rotate(30deg)");

    const sheets = rt.document.head.children;
    assert.equal(sheets.length, 1, "two spinning nodes should share one stylesheet");
    assert.equal(sheets[0].tagName.toLowerCase(), "style");
    assert.equal(sheets[0].textContent,
        "@keyframes grmob-spin{from{rotate:0deg}to{rotate:360deg}}");
});

// core.Transition: the reduced-motion rule, once, in a sheet of its own so a
// page that only spins keeps exactly the one sheet the test above counts.
test("a transitioning node adds the reduced-motion rule once, beside the spin's", () => {
    const { rt, at } = mount([
        box({ Transition: "250ms ease" }),
        box({ Transition: "100ms linear", Spin: 1000 }),
    ]);
    assert.equal(at(0).style.transition, "all 250ms ease");
    const texts = rt.document.head.children.map((s) => s.textContent);
    assert.equal(texts.length, 2, "one sheet per rule, however many nodes need it");
    assert.ok(texts.includes(
        `@media (prefers-reduced-motion:reduce){[style*="transition"]{transition:none!important}}`));
    assert.ok(texts.includes("@keyframes grmob-spin{from{rotate:0deg}to{rotate:360deg}}"));
});

// core.Translate: the individual translate property, x through --grmob-inline,
// the three forms the natives read and nothing for the rest, and the direction
// rule only when x moves.
test("a translated node gets a leading-relative translate and the direction rule", () => {
    const { rt, at } = mount([
        box({ TranslateX: "-100%", Rotate: 30 }),
        box({ TranslateY: "12" }),
        box({ TranslateX: "0px", TranslateY: "1em" }),
    ]);
    assert.equal(at(0).style.translate, "calc(var(--grmob-inline, 1) * -100%) 0px");
    assert.equal(at(0).style.transform, "rotate(30deg)", "Translate displaced Rotate's transform");
    assert.equal(at(1).style.translate, "calc(var(--grmob-inline, 1) * 0px) 12px");
    assert.equal(asRead(at(2).style.translate), "", "zero and an unread unit must write nothing");
    const texts = rt.document.head.children.map((s) => s.textContent);
    assert.deepEqual(texts, ["[dir=rtl]{--grmob-inline:-1}[dir=ltr]{--grmob-inline:1}"]);
});

test("a panel that opens loses its translate on the live element", () => {
    // Drawer's open style carries no TranslateX; a guarded write would leave
    // the panel standing off-screen after the patch.
    const { rt, at } = mount([box({ TranslateX: "-100%", Transition: "250ms ease-out" })]);
    rt.GrMob.patch(JSON.stringify([
        { Type: "update-style", TargetID: "root/0", Changes: { Transition: "250ms ease-out" } },
    ]));
    rt.drainFrames();
    assert.equal(at(0).style.translate, "");
});

test("a still page adds no stylesheet", () => {
    const { rt } = mount([box({ Rotate: 10 })]);
    assert.equal(rt.document.head.children.length, 0);
});

test("an author Animation shares the list after the spin", () => {
    const { at } = mount([box({ Spin: 900, Animation: "pulse 2s infinite" })]);
    assert.equal(at(0).style.animation, "grmob-spin 900ms linear infinite, pulse 2s infinite");
});

test("stopping a spin clears the animation on the live element", () => {
    // A Spinner that is re-styled still, or a node whose role style stops
    // spinning, arrives as an update-style patch with no Spin key.
    const { rt, at } = mount([box({ Spin: 1000 })]);
    rt.GrMob.patch(JSON.stringify([
        { Type: "update-style", TargetID: "root/0", Changes: {} },
    ]));
    rt.drainFrames();
    assert.equal(at(0).style.animation, "", "the node kept spinning after its Spin was removed");
});

// core.Glide: the second looping entry of the list, its keyframes (with the
// reduced-motion twin inside them) once, the direction rule those keyframes
// read, and the fixed translate it replaces on its node.
test("a gliding node names grmob-glide and gains its keyframes and the direction rule", () => {
    const { rt, at } = mount([
        box({ Glide: 12000, Spin: 800 }),
        box({ Glide: -500, TranslateX: "-100%", TranslateY: "3px" }),
    ]);
    assert.equal(at(0).style.animation,
        "grmob-spin 800ms linear infinite, grmob-glide 12000ms linear infinite");
    // A negative period is the rule played in reverse: toward the trailing edge.
    assert.equal(at(1).style.animation, "grmob-glide 500ms linear infinite reverse");
    assert.equal(asRead(at(1).style.translate), "", "Glide replaces the fixed translate on its node");

    const texts = rt.document.head.children.map((s) => s.textContent);
    assert.equal(texts.length, 3, "spin keyframes, glide keyframes and the direction rule, once each");
    assert.ok(texts.includes(
        "@keyframes grmob-glide{from{translate:0px 0px}to{translate:calc(var(--grmob-inline,1)*-100%) 0px}}"
        + "@media (prefers-reduced-motion:reduce){@keyframes grmob-glide{from,to{translate:0px 0px}}}"));
    assert.ok(texts.includes("[dir=rtl]{--grmob-inline:-1}[dir=ltr]{--grmob-inline:1}"),
        "the glide's keyframes read --grmob-inline, so the direction rule must be on the page");
});

test("stopping a glide clears the animation and lets a fixed translate through again", () => {
    // A ticker whose caller turns Glide off arrives as an update-style patch
    // with no Glide key; whatever Translate the node carries applies again.
    const { rt, at } = mount([box({ Glide: 12000, TranslateX: "10px" })]);
    assert.equal(asRead(at(0).style.translate), "");
    rt.GrMob.patch(JSON.stringify([
        { Type: "update-style", TargetID: "root/0", Changes: { TranslateX: "10px" } },
    ]));
    rt.drainFrames();
    assert.equal(at(0).style.animation, "", "the node kept gliding after its Glide was removed");
    assert.equal(at(0).style.translate, "calc(var(--grmob-inline, 1) * 10px) 0px");
});

// core.RotateY, core.BackfaceHidden and core.Scale: the two ends of the same
// transform list, in the order core's turn.go fixes for every target, and the
// same totality rule as Rotate when a node stops turning or scaling.

const TURN = (deg) => `perspective(1000px) rotateY(calc(var(--grmob-inline, 1) * ${deg}deg))`;

test("a turned node leads its list with the perspective and brings the direction rule", () => {
    const { rt, at } = mount([box({ RotateY: 30 })]);
    assert.equal(at(0).style.transform, TURN(30));
    // Leading-relative, like Translate: the angle reads --grmob-inline.
    const sheets = rt.document.head.children.map((n) => n.textContent);
    assert.ok(sheets.includes("[dir=rtl]{--grmob-inline:-1}[dir=ltr]{--grmob-inline:1}"),
        "a turn without the direction rule turns the same way under RTL");
});

test("the full list composes turn, reflection, rotation and scale in that order", () => {
    const { at } = mount([box({ RotateY: 180, MirrorRTL: true, Rotate: 90, Scale: 1.5 })]);
    assert.equal(at(0).style.transform,
        `${TURN(180)} scale(var(--grmob-inline, 1), 1) rotate(90deg) scale(1.5)`);
});

test("a hidden-back face writes its turn at zero, and its backface rule", () => {
    // The turn at zero is the point: a face turning to or from zero must
    // interpolate rotateY() against rotateY(), not against `none`.
    const { at } = mount([box({ BackfaceHidden: true }), box({ BackfaceHidden: true, RotateY: -180 })]);
    assert.equal(at(0).style.transform, TURN(0));
    assert.equal(at(0).style.backfaceVisibility, "hidden");
    assert.equal(at(1).style.transform, TURN(-180));
});

test("the scale sentinel is a scale of zero, and an unscaled node writes none", () => {
    const { at } = mount([box({ Scale: -1 }), box({ Scale: 2 }), box({})]);
    assert.equal(at(0).style.transform, "scale(0)");
    assert.equal(at(1).style.transform, "scale(2)");
    assert.equal(asRead(at(2).style.transform), "");
});

test("a node that stops turning, hiding its back or scaling loses all three", () => {
    const { rt, at } = mount([box({ RotateY: 180, BackfaceHidden: true, Scale: 2 })]);
    rt.GrMob.patch(JSON.stringify([
        { Type: "update-style", TargetID: "root/0", Changes: {} },
    ]));
    rt.drainFrames();
    assert.equal(at(0).style.transform, "");
    assert.equal(at(0).style.backfaceVisibility, "");
});
