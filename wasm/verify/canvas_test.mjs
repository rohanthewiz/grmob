// core.Canvas through the real runtime: an <svg> in the SVG namespace holding
// one <path> per shape, with attributes that must be exactly the ones htmlout
// exports. Go computes htmlout's answers for each case (gen.go canvasCases);
// this file computes the runtime's from the same tree and compares, which is
// what holds canvasPathData and canvasShapeAttrs to PathData and
// CanvasShapeAttrs across the language boundary.

import test from "node:test";
import assert from "node:assert/strict";

import { loadRuntime, loadTranscript, nodeAt } from "./load.mjs";

const SVG_NS = "http://www.w3.org/2000/svg";

function mount(tree) {
    const rt = loadRuntime();
    rt.GrMob.mount(JSON.stringify({ Type: "Column", Children: [JSON.parse(tree)] }));
    rt.drainFrames();
    return { rt, svg: nodeAt(rt.document, "root/0") };
}

// The attributes a path carries, minus the runtime's own bookkeeping
// (data-node-path, data-node-type), as ordered name/value pairs.
const drawn = (el) => [...el.attributes.entries()]
    .filter(([name]) => !name.startsWith("data-"))
    .flat();

// Order is compared as a set of pairs: attribute order is not observable in
// a browser, and the runtime removes stale ones before writing new ones.
const pairs = (flat) => {
    const out = new Map();
    for (let i = 0; i + 1 < flat.length; i += 2) out.set(flat[i], flat[i + 1]);
    return out;
};

const { canvases } = loadTranscript();

test("the transcript carries canvas cases", () => {
    assert.ok(canvases && canvases.length > 0, "gen.go produced no canvas cases");
    assert.ok(canvases.some((c) => c.container) && canvases.some((c) => !c.container),
        "the cases reach a canvas with text and one without");
});

// The <svg>'s size containment (htmlout.CanvasTextContainment), compared
// with the pairs Go wrote for the case: htmlout's kebab-case names, read
// back from the runtime's style as the camelCase properties it assigns. A
// canvas Go writes none for must carry none: never written, or cleared.
const camel = (name) => name.replace(/-([a-z])/g, (_, ch) => ch.toUpperCase());
const CONTAINMENT_PROPS = ["containerType", "containIntrinsicSize"];
function assertContainment(svg, container, what) {
    const want = new Map();
    for (let i = 0; container && i + 1 < container.length; i += 2) want.set(camel(container[i]), container[i + 1]);
    for (const name of new Set([...CONTAINMENT_PROPS, ...want.keys()])) {
        assert.equal(svg.style[name] || "", want.get(name) || "", `${name} on ${what}`);
    }
}

// The containment follows the text: written when the canvas gains its first
// text shape, taken back with its last, so a canvas without text lays out
// as htmlout exports one. The custom properties follow the same way; they
// are not read here because the test DOM's style has no custom properties
// (see mountText).
test("a canvas is a size container only while it holds text", () => {
    const withText = canvases.find((c) => c.container);
    const without = canvases.find((c) => !c.container);
    const textTree = JSON.parse(withText.tree);
    const { rt, svg } = mount(without.tree);
    assertContainment(svg, null, "a canvas with no text");

    // A text shape is added: the containment arrives with it.
    const text = textTree.Children.find((ch) => ch.Type === "CanvasText");
    const slot = JSON.parse(without.tree).Children.length;
    rt.GrMob.patch(JSON.stringify([{ Type: "add-child", TargetID: "root/0", Changes: text }]));
    rt.drainFrames();
    assert.equal(svg.children[svg.children.length - 1].tagName, "g", "the text landed in the canvas");
    assertContainment(svg, withText.container, "the canvas after a text was added");

    // And leaves with it.
    rt.GrMob.patch(JSON.stringify([{ Type: "remove-child", TargetID: `root/0/${slot}` }]));
    rt.drainFrames();
    assertContainment(svg, null, "the canvas after its text was removed");
});

for (const c of canvases ?? []) {
    test(`canvas matches htmlout: ${c.what}`, () => {
        const { svg } = mount(c.tree);
        assert.equal(svg.namespaceURI, SVG_NS, "the canvas is an SVG element");
        assert.equal(svg.tagName, "svg");
        assert.equal(svg.getAttribute("viewBox"), c.viewBox);
        assert.equal(svg.getAttribute("preserveAspectRatio"), c.preserve);
        assert.equal(svg.style.display, "block");
        assert.equal(svg.style.width, "100%");
        assert.equal(svg.style.scale || "", c.scale || "", "the mirror's CSS scale, as htmlout writes it");
        // htmlout.CanvasTextContainment: a canvas holding text is a size
        // container on both web targets, and one without text is not.
        assertContainment(svg, c.container, c.what);
        // The node children are the shapes; a leading <defs> is chrome.
        const gradients = c.gradients ?? [];
        const [defs, ...paths] = gradients.length ? [...svg.children] : [null, ...svg.children];
        assert.equal(paths.length, c.shapes.length);
        if (gradients.length) {
            assert.equal(defs.tagName, "defs");
            assert.equal(defs.getAttribute("data-grmob-chrome"), "gradients");
            assert.equal(defs.getAttribute("data-node-path"), null, "the <defs> is not a node");
            assert.equal(defs.children.length, gradients.length);
            gradients.forEach((g, i) => {
                const server = defs.children[i];
                assert.equal(server.namespaceURI, SVG_NS);
                assert.equal(server.tagName, g.tag);
                assert.deepEqual(pairs(drawn(server)), pairs(g.attrs), `server ${i} of ${c.what}`);
                assert.equal(server.children.length, g.stops.length);
                g.stops.forEach((stop, j) => {
                    // A gradient's <stop>s, or a clip's one <path>.
                    assert.equal(server.children[j].tagName, g.child || "stop");
                    assert.deepEqual(pairs(drawn(server.children[j])), pairs(stop));
                });
            });
        }
        // Element attributes as comparable pairs, less the accessibility
        // bookkeeping every node gets.
        const own = (el) => new Map([...pairs(drawn(el))]
            .filter(([name]) => !name.startsWith("aria-") && name !== "role"));
        paths.forEach((path, i) => {
            assert.equal(path.namespaceURI, SVG_NS, `shape ${i} is an SVG element`);
            const group = c.groups?.[i];
            if (Array.isArray(group)) {
                // A CanvasText: a <g> with the clip, around one <text>.
                assert.equal(path.tagName, "g", `text shape ${i} is a group`);
                assert.deepEqual(own(path), pairs(group), `text group ${i} of ${c.what}`);
                assert.equal(path.children.length, 1);
                const text = path.children[0];
                assert.equal(text.namespaceURI, SVG_NS);
                assert.equal(text.tagName, "text");
                assert.deepEqual(own(text), pairs(c.shapes[i]), `text ${i} of ${c.what}`);
                assert.equal(text.textContent, c.texts[i]);
                return;
            }
            assert.equal(path.tagName, "path");
            assert.deepEqual(own(path), pairs(c.shapes[i]), `shape ${i} of ${c.what}`);
        });
    });
}

// core.CanvasText.Fallback: the runtime writes a text at its first place,
// then, once the canvas reports a box, measures it and moves it to the place
// Go's core.CanvasTextPlacement chooses (internal/canvasfixture's table).
// There is no layout here, so the test stands in for the browser. It gives
// the <svg> its box and the <text> its measured width, then delivers the
// resize the browser would report.
const { canvasTexts } = loadTranscript();

test("the transcript carries canvas text placements", () => {
    assert.ok(canvasTexts && canvasTexts.length > 0, "gen.go produced no canvas text cases");
    assert.ok(canvasTexts.some((c) => c.fallback) && canvasTexts.some((c) => !c.fallback),
        "the table reaches both places");
});

// Mounts a text case with a recording ResizeObserver and returns a function
// that lays the canvas out at a width (the text at its measured width) and
// reports the resize.
function mountText(c) {
    const rt = loadRuntime({ resizeObserver: true });
    rt.GrMob.mount(JSON.stringify({ Type: "Column", Children: [JSON.parse(c.tree)] }));
    rt.drainFrames();
    const svg = nodeAt(rt.document, "root/0");
    const group = svg.children[svg.children.length - 1];
    const text = () => group.children[0];
    // The test DOM's style (cssstyle.mjs) has no custom-property methods,
    // and the counter-scale writes two that this test does not read. The
    // style is a Proxy that stringifies what it is given, so the methods are
    // added by wrapping it rather than assigned onto it.
    const style = svg.style;
    svg.style = new Proxy(style, {
        get: (target, name) => name === "setProperty" || name === "removeProperty"
            ? () => {} : target[name],
        set: (target, name, value) => { target[name] = value; return true; },
    });
    const layOut = (boxW, width) => {
        svg.clientWidth = boxW;
        svg.clientHeight = c.boxH;
        text().getComputedTextLength = () => width;
        const observer = rt.resizeObservers.find((o) => o.targets.has(svg));
        assert.ok(observer, "a canvas with text is observed for resizes");
        observer.callback([{ target: svg }]);
    };
    return { rt, svg, group, text, layOut };
}

const textAttrs = (el) => new Map([...pairs(drawn(el))]
    .filter(([name]) => !name.startsWith("aria-") && name !== "role"));

for (const c of canvasTexts ?? []) {
    test(`canvas text placement matches Go: ${c.what}`, () => {
        const { text, layOut } = mountText(c);
        assert.deepEqual(textAttrs(text()), pairs(c.first), "before a measurement: the first place");
        layOut(c.boxW, c.width);
        assert.deepEqual(textAttrs(text()), pairs(c.placed),
            `measured: the ${c.fallback ? "fallback" : "first"} place, as htmlout writes it`);
    });
}

// The place follows the box both ways, and a patch to a fallen-back text
// keeps it where it is rather than writing the first place back.
test("a fallen-back label moves out on a wider box and stays put across a patch", () => {
    const c = canvasTexts.find((x) => x.what === "no room past the tip: inside");
    assert.ok(c, "the case is in the table");
    const { rt, text, layOut } = mountText(c);
    layOut(c.boxW, c.width);
    assert.deepEqual(textAttrs(text()), pairs(c.placed), "narrow: inside");

    // The same text in a box three times as wide has room past the tip.
    layOut(c.boxW * 3, c.width);
    assert.deepEqual(textAttrs(text()), pairs(c.first), "wide: past the tip again");

    layOut(c.boxW, c.width);
    const before = textAttrs(text());
    // A patch that changes only the content. The sync that follows rewrites
    // every text; this one must be written at its fallback, not flipped out.
    // In a real page the flip would be undone in the same frame, but the
    // attributes would churn on every patch.
    const tree = JSON.parse(c.tree);
    const props = { ...tree.Children[0].Props, text: "5,678" };
    const writes = [];
    const t = text();
    const setAttribute = t.setAttribute.bind(t);
    t.setAttribute = (name, value) => { writes.push([name, value]); setAttribute(name, value); };
    rt.GrMob.patch(JSON.stringify([{ Type: "update-props", TargetID: "root/0/0", Changes: props }]));
    rt.drainFrames();
    assert.equal(text().textContent, "5,678");
    assert.deepEqual(textAttrs(text()), before, "still inside, in the fallback's ink");
    assert.ok(!writes.some(([name, value]) => name === "text-anchor" && value === "start"),
        "never written at the first place on the way");
});

// A text shape's props patch rewrites its <text> in place and drops what it
// lost; a clip added later appears in the <defs> under the shape's slot.
test("an update-props on a text shape rewrites it and its clip", () => {
    const tree = JSON.stringify({
        Type: "Canvas",
        Props: { vw: 100, vh: 50, scale: "fit" },
        Children: [
            { Type: "CanvasShape", Props: { d: [0, 0, 0, 1, 10, 10], stroke: "#000", strokeWidth: 1 } },
            { Type: "CanvasText", Props: { text: "Jan", at: [10, 20], size: 12, fill: "#111", bold: true, align: "end" } },
        ],
    });
    const { rt, svg } = mount(tree);
    const group = svg.children[1];
    const text = () => group.children[0];
    assert.equal(text().textContent, "Jan");
    assert.equal(text().getAttribute("font-weight"), "700");
    assert.equal(text().getAttribute("text-anchor"), "end");
    assert.equal(group.getAttribute("clip-path"), null);

    rt.GrMob.patch(JSON.stringify([{
        Type: "update-props",
        TargetID: "root/0/1",
        Changes: { text: "Feb", at: [30, 20], size: 14, clip: [0, 0, 0, 1, 50, 0, 1, 50, 50, 3] },
    }]));
    rt.drainFrames();

    assert.equal(svg.children[2], group, "the text is patched in place, not rebuilt");
    assert.equal(group.children.length, 1, "still one <text>");
    assert.equal(text().textContent, "Feb");
    assert.equal(text().getAttribute("x"), "30");
    assert.equal(text().getAttribute("font-size"), "14");
    assert.equal(text().getAttribute("font-weight"), null, "bold went with the props");
    assert.equal(text().getAttribute("text-anchor"), "start");
    assert.equal(text().getAttribute("fill"), "none", "no fill paints nothing");
    assert.equal(group.getAttribute("clip-path"), "url(#grmob-root-0-clip-1)");
    const defs = svg.children[0];
    assert.equal(defs.getAttribute("data-grmob-chrome"), "gradients");
    assert.equal(defs.children[0].tagName, "clipPath");
    assert.equal(defs.children[0].getAttribute("id"), "grmob-root-0-clip-1");
    assert.equal(defs.children[0].children[0].getAttribute("d"), "M0 0L50 0L50 50Z");
});

// A pointer click on a canvas with a tappable shape reports where it landed,
// in the box, and does not also fire the canvas's onClick; a keyboard click
// (detail 0) fires onClick alone. A mirrored canvas under rtl reports the
// drawing's x, reflected back.
test("a click on a canvas with onShapeTap reports its box point", () => {
    const tree = (mirror) => JSON.stringify({
        Type: "Canvas",
        Props: { vw: 100, vh: 50, scale: "fit", onClick: "cb_1", onShapeTap: "txt_cb_1", ...(mirror ? { mirror: true } : {}) },
        Children: [{ Type: "CanvasShape", Props: { d: [0, 0, 0, 1, 10, 10], fill: "#000" } }],
    });
    const place = (svg) => {
        svg.getBoundingClientRect = () => ({ left: 10, top: 20, width: 200, height: 100 });
        svg.clientWidth = 200;
        svg.clientHeight = 100;
    };

    let { rt, svg } = mount(tree(false));
    place(svg);
    svg.dispatch("click", { detail: 1, clientX: 60, clientY: 45 });
    svg.dispatch("click", { detail: 0 });
    assert.deepEqual(rt.dispatched, [
        { id: "txt_cb_1", payload: { value: "50,25,200,100" } },
        { id: "cb_1", payload: {} },
    ]);

    ({ rt, svg } = mount(tree(true)));
    place(svg);
    rt.sandbox.getComputedStyle = () => ({ getPropertyValue: (name) => name === "--grmob-inline" ? " -1" : "" });
    svg.dispatch("click", { detail: 1, clientX: 60, clientY: 45 });
    assert.deepEqual(rt.dispatched, [{ id: "txt_cb_1", payload: { value: "150,25,200,100" } }]);

    // Losing the last tappable shape gives pointer clicks back to onClick.
    rt.GrMob.patch(JSON.stringify([{
        Type: "update-props", TargetID: "root/0", Changes: { vw: 100, vh: 50, scale: "fit", onClick: "cb_1" },
    }]));
    rt.drainFrames();
    svg.dispatch("click", { detail: 1, clientX: 60, clientY: 45 });
    assert.deepEqual(rt.dispatched.at(-1), { id: "cb_1", payload: {} });
});

test("an update-props on a shape rewrites its paint and drops what it lost", () => {
    const tree = JSON.stringify({
        Type: "Canvas",
        Props: { vw: 10, vh: 10, scale: "fit" },
        Children: [
            { Type: "CanvasShape", Props: { d: [0, 0, 0, 1, 10, 10], stroke: "#000", strokeWidth: 2, cap: "round", dash: [2, 1] } },
            { Type: "CanvasShape", Props: { d: [0, 5, 5, 3], fill: "#f00" } },
        ],
    });
    const { rt, svg } = mount(tree);
    const untouched = svg.children[1];

    rt.GrMob.patch(JSON.stringify([{
        Type: "update-props",
        TargetID: "root/0/0",
        Changes: { d: [0, 0, 10, 1, 10, 0], fill: "#0f0" },
    }]));
    rt.drainFrames();

    const line = svg.children[0];
    assert.equal(line.getAttribute("d"), "M0 10L10 0");
    assert.equal(line.getAttribute("fill"), "#0f0");
    for (const gone of ["stroke", "stroke-width", "vector-effect", "stroke-linecap", "stroke-dasharray"]) {
        assert.equal(line.getAttribute(gone), null, `${gone} survived losing the stroke`);
    }
    assert.equal(svg.children[1], untouched, "the other shape is the same element");
});

test("an update-props on the canvas moves its viewBox, scale and aspect ratio together", () => {
    const { rt, svg } = mount(JSON.stringify({ Type: "Canvas", Props: { vw: 100, vh: 50, scale: "fit" } }));
    assert.equal(svg.style.aspectRatio, "100 / 50");

    rt.GrMob.patch(JSON.stringify([{
        Type: "update-props",
        TargetID: "root/0",
        Changes: { vw: 200, vh: 40, scale: "stretch" },
    }]));
    rt.drainFrames();

    assert.equal(svg.getAttribute("viewBox"), "0 0 200 40");
    assert.equal(svg.getAttribute("preserveAspectRatio"), "none");
    assert.equal(svg.style.aspectRatio, "200 / 40");
});

// Gradient ids follow the slot: a shape added ahead of a gradient shape moves
// its id and its fill reference together, a patch that drops the gradient
// drops the <defs>, and an add-child lands after the chrome.
test("gradient <defs> follows add, update and loss of the gradient", () => {
    const grad = { gradient: "linear", gradientAt: [0, 0, 0, 10], gradientStops: [0, 1], gradientColors: ["#000000", "#ffffff"] };
    const tree = JSON.stringify({
        Type: "Canvas",
        Props: { vw: 10, vh: 10, scale: "fit" },
        Children: [
            { Type: "CanvasShape", Props: { d: [0, 0, 0, 1, 10, 10], ...grad } },
        ],
    });
    const { rt, svg } = mount(tree);
    const defs = () => [...svg.children].filter((el) => el.getAttribute("data-grmob-chrome") === "gradients");
    const shapes = () => [...svg.children].filter((el) => el.getAttribute("data-node-path") !== null);

    assert.equal(defs().length, 1);
    assert.equal(svg.children[0], defs()[0], "the <defs> leads");
    assert.equal(shapes()[0].getAttribute("fill"), "url(#grmob-root-0-fill-0)");
    assert.equal(defs()[0].children[0].getAttribute("id"), "grmob-root-0-fill-0");

    // A second shape added after it: the add lands after the chrome, and
    // the first shape keeps slot 0.
    rt.GrMob.patch(JSON.stringify([{
        Type: "add",
        TargetID: "root/0/1",
        Changes: { Type: "CanvasShape", Props: { d: [0, 0, 0], ...grad, gradientColors: ["#ff0000", "#0000ff"] } },
    }]));
    rt.drainFrames();
    assert.equal(svg.children[0], defs()[0], "the <defs> still leads after an add");
    assert.equal(shapes().length, 2);
    assert.equal(shapes()[1].getAttribute("data-node-path"), "root/0/1");
    assert.equal(shapes()[1].getAttribute("fill"), "url(#grmob-root-0-fill-1)");
    assert.deepEqual([...defs()[0].children].map((g) => g.getAttribute("id")),
        ["grmob-root-0-fill-0", "grmob-root-0-fill-1"]);

    // Losing both gradients to flat fills removes the <defs>.
    rt.GrMob.patch(JSON.stringify([
        { Type: "update-props", TargetID: "root/0/0", Changes: { d: [0, 0, 0], fill: "#123456" } },
        { Type: "update-props", TargetID: "root/0/1", Changes: { d: [0, 0, 0] } },
    ]));
    rt.drainFrames();
    assert.equal(defs().length, 0, "a canvas with no gradient keeps no <defs>");
    assert.equal(shapes()[0].getAttribute("fill"), "#123456");
    assert.equal(shapes()[1].getAttribute("fill"), "none");
});

// A stroke gradient's server is named -stroke-i, sits after the same shape's
// fill server, and follows its slot like a fill's; losing it rewrites the
// stroke to the flat colour the new props carry.
test("a stroke gradient's server follows its slot and goes with it", () => {
    const grad = { strokeGradient: "linear", strokeGradientAt: [0, 0, 10, 0], strokeGradientStops: [0, 1], strokeGradientColors: ["#000000", "#ffffff"] };
    const fillGrad = { gradient: "linear", gradientAt: [0, 0, 0, 10], gradientStops: [0, 1], gradientColors: ["#000000", "#ffffff"] };
    const tree = JSON.stringify({
        Type: "Canvas",
        Props: { vw: 10, vh: 10, scale: "fit" },
        Children: [{ Type: "CanvasShape", Props: { d: [0, 0, 0, 1, 10, 10], strokeWidth: 2, ...grad } }],
    });
    const { rt, svg } = mount(tree);
    const defs = () => [...svg.children].filter((el) => el.getAttribute("data-grmob-chrome") === "gradients");
    const ids = () => [...defs()[0].children].map((g) => g.getAttribute("id"));
    const shapes = () => [...svg.children].filter((el) => el.getAttribute("data-node-path") !== null);
    assert.deepEqual(ids(), ["grmob-root-0-stroke-0"]);
    assert.equal(shapes()[0].getAttribute("stroke"), "url(#grmob-root-0-stroke-0)");
    assert.equal(shapes()[0].getAttribute("fill"), "none");

    // A second shape with both gradients: its fill server, then its stroke's.
    rt.GrMob.patch(JSON.stringify([{
        Type: "add",
        TargetID: "root/0/1",
        Changes: { Type: "CanvasShape", Props: { d: [0, 0, 0], strokeWidth: 1, ...fillGrad, ...grad } },
    }]));
    rt.drainFrames();
    assert.deepEqual(ids(), ["grmob-root-0-stroke-0", "grmob-root-0-fill-1", "grmob-root-0-stroke-1"]);
    assert.equal(shapes()[1].getAttribute("fill"), "url(#grmob-root-0-fill-1)");
    assert.equal(shapes()[1].getAttribute("stroke"), "url(#grmob-root-0-stroke-1)");

    // Both lose their stroke gradients to flat strokes; only the fill server
    // is left.
    rt.GrMob.patch(JSON.stringify([
        { Type: "update-props", TargetID: "root/0/0", Changes: { d: [0, 0, 0], stroke: "#123456", strokeWidth: 2 } },
        { Type: "update-props", TargetID: "root/0/1", Changes: { d: [0, 0, 0], ...fillGrad } },
    ]));
    rt.drainFrames();
    assert.deepEqual(ids(), ["grmob-root-0-fill-1"]);
    assert.equal(shapes()[0].getAttribute("stroke"), "#123456");
    assert.equal(shapes()[1].getAttribute("stroke"), null);
});

test("a mirror follows update-props both ways and adds the direction rule once", () => {
    // core.CanvasMirrorsRTL reads --grmob-inline, so the page needs
    // core.TranslateDirectionCSS as a translating node does. Off, the scale is
    // cleared: a canvas that stops mirroring must not keep a stale reflection.
    const base = { Type: "Canvas", Props: { vw: 100, vh: 50, scale: "stretch" }, Children: [] };
    const { rt, svg } = mount(JSON.stringify({ ...base, Props: { ...base.Props, mirror: true } }));
    assert.equal(svg.style.scale, "var(--grmob-inline, 1) 1");
    const rules = () => rt.document.head.children
        .filter((s) => s.textContent === "[dir=rtl]{--grmob-inline:-1}[dir=ltr]{--grmob-inline:1}").length;
    assert.equal(rules(), 1, "the direction rule is on the page");

    rt.GrMob.patch(JSON.stringify([{ Type: "update-props", TargetID: "root/0", Changes: base.Props }]));
    rt.drainFrames();
    assert.equal(svg.style.scale || "", "", "a canvas that stops mirroring keeps no reflection");

    rt.GrMob.patch(JSON.stringify([{ Type: "update-props", TargetID: "root/0", Changes: { ...base.Props, mirror: true } }]));
    rt.drainFrames();
    assert.equal(svg.style.scale, "var(--grmob-inline, 1) 1");
    assert.equal(rules(), 1, "added once, not per canvas or per patch");
});
