// move-children on the page (N-129): a keyed reorder keeps its elements.
//
// The reconciler used to replace every slot whose key changed, so a reordered
// list was rebuilt on the web, element by element, and anything the page held
// on an item (focus, a scroll offset, a running transition) went with it. Go
// now sends one move-children on the parent carrying the new child list
// (reconcile.Slot), and the runtime rearranges the elements it has.
//
// What is pinned here:
//
//   - Go's own structural diffs (internal/transcriptfixture, which both
//     natives replay too) land: the page matches Go's tree after every step,
//     and every node element answers to the path of its place
//   - a moved item is the same element, under its new path, and so is
//     everything under it
//   - a ticker's step moves one element, not five
//   - focus inside a moved element survives the move
//   - chrome stays where it is, and ids derived from a path follow the move
//   - slots that do not fit the page change nothing and ask for Go's tree

import test from "node:test";
import assert from "node:assert/strict";

import { loadRuntime, loadTranscript, nodeAt } from "./load.mjs";

// mount builds a runtime holding tree, with the Go side stubbed out: Resync
// is recorded rather than answered, so a test can see that one was asked for
// and that the page was left as it was.
function mount(tree) {
    const rt = loadRuntime();
    rt.window.GoInvokeCallback = () => {};
    const resyncs = [];
    rt.window.GrMobWASM = { Resync() { resyncs.push("Resync"); return "[]"; } };
    rt.sandbox.console = { ...rt.sandbox.console, warn: () => {}, error: () => {} };
    rt.GrMob.mount(JSON.stringify(tree));
    rt.drainFrames();
    return { rt, resyncs };
}

const text = (key, content) => ({ Type: "Text", Key: key, Props: { content } });

// The node elements under el, in order: the children carrying a path, which
// is what a slot index counts.
function nodeChildren(el) {
    return el.children.filter((c) => c.getAttribute("data-node-path") !== null);
}

// describeGo and describePage spell a tree as one line per node: its path,
// type and key. The page's side reads the path off each element and also
// checks it against the element's place, since a rename that wrote the wrong
// path would otherwise compare equal to itself.
function describeGo(node, path, out = []) {
    out.push(`${path} ${node.Type} ${node.Key || ""}`);
    (node.Children || []).forEach((c, i) => describeGo(c, `${path}/${i}`, out));
    return out;
}

function describePage(el, path, out = []) {
    assert.equal(el.getAttribute("data-node-path"), path, `the element at ${path} answers to its place`);
    out.push(`${path} ${el.dataset.nodeType} ${el.dataset.key || ""}`);
    nodeChildren(el).forEach((c, i) => describePage(c, `${path}/${i}`, out));
    return out;
}

test("Go's structural diffs, moves included, leave the page equal to Go's tree after every step", () => {
    const st = loadTranscript().structural;
    assert.ok(st && st.Steps.length > 0, "the transcript carries the structural sequence (gen.go)");
    assert.ok(st.Steps.some((s) => s.includes('"move-children"')), "and it moves something");
    const { rt, resyncs } = mount(JSON.parse(st.Initial));
    st.Steps.forEach((step, i) => {
        rt.GrMob.patch(step);
        const want = describeGo(JSON.parse(st.After[i]), "root");
        const got = describePage(nodeAt(rt.document, "root"), "root");
        assert.deepEqual(got, want, `after step ${i + 1}`);
    });
    assert.deepEqual(resyncs, [], "Go's own diffs never drift");
});

test("a moved item is the same element under its new path, and so is everything under it", () => {
    const { rt } = mount({
        Type: "Column",
        Children: [
            text("a", "A"),
            { Type: "Row", Key: "b", Children: [text("", "b1"), text("", "b2")] },
            text("c", "C"),
        ],
    });
    const a = nodeAt(rt.document, "root/0");
    const b = nodeAt(rt.document, "root/1");
    const b2 = nodeAt(rt.document, "root/1/1");

    // b to the front, c dropped, x built between: [1, {x}, 0]. Then a patch
    // inside b, addressed by where b now is, as Go addresses it.
    rt.GrMob.patch(JSON.stringify([
        { Type: "move-children", TargetID: "root", Changes: [1, text("x", "X"), 0] },
        { Type: "update-props", TargetID: "root/0/1", Changes: { content: "b2!" } },
    ]));

    assert.equal(nodeAt(rt.document, "root/0"), b, "b kept its element");
    assert.equal(nodeAt(rt.document, "root/2"), a, "a kept its element");
    assert.equal(nodeAt(rt.document, "root/0/1"), b2, "b's child moved with it, renamed");
    assert.equal(b2.textContent, "b2!", "the patch after the move found it at its new path");
    assert.equal(nodeAt(rt.document, "root/1").textContent, "X");
    assert.equal(nodeAt(rt.document, "root/1/1"), null, "no element answers to b's old path");
    assert.deepEqual(nodeChildren(nodeAt(rt.document, "root")).map((e) => e.dataset.key), ["b", "x", "a"]);
});

test("a ticker's step moves one element: the quote going to the end", () => {
    const keys = ["AAPL", "MSFT", "GOOG", "AMZN", "NVDA"];
    const { rt } = mount({ Type: "Row", Children: keys.map((k) => text(k, k)) });
    const row = nodeAt(rt.document, "root");
    const before = nodeChildren(row);

    // Count the moves the runtime makes into this row.
    let moves = 0;
    const insertBefore = row.insertBefore.bind(row);
    row.insertBefore = (child, ref) => {
        moves++;
        return insertBefore(child, ref);
    };
    rt.GrMob.patch(JSON.stringify([{ Type: "move-children", TargetID: "root", Changes: [1, 2, 3, 4, 0] }]));
    assert.equal(moves, 1, "four quotes already stand in the new order and stay put");
    assert.deepEqual(nodeChildren(row), [...before.slice(1), before[0]], "every quote is the element it was");

    // The other way, the last quote to the front: still one move, not four.
    moves = 0;
    rt.GrMob.patch(JSON.stringify([{ Type: "move-children", TargetID: "root", Changes: [4, 0, 1, 2, 3] }]));
    assert.equal(moves, 1);
    assert.deepEqual(nodeChildren(row), before);
});

test("focus inside a moved element survives the move", () => {
    const { rt } = mount({
        Type: "Column",
        Children: [
            text("a", "A"),
            { Type: "Row", Key: "b", Children: [{ Type: "Button", Props: { label: "Buy" } }] },
        ],
    });
    const button = nodeAt(rt.document, "root/1/0");
    button.focus();
    rt.GrMob.patch(JSON.stringify([{ Type: "move-children", TargetID: "root", Changes: [1, 0] }]));
    assert.equal(nodeAt(rt.document, "root/0/0"), button);
    assert.equal(rt.document.activeElement, button, "the move took focus and the runtime put it back");
});

test("moveBefore is used where the browser has it", () => {
    const { rt } = mount({ Type: "Column", Children: [text("a", "A"), text("b", "B"), text("c", "C")] });
    const col = nodeAt(rt.document, "root");
    const a = nodeAt(rt.document, "root/0");
    const moved = [];
    // A stand-in with moveBefore's contract: the node is moved, and focus is
    // not touched.
    col.moveBefore = (child, ref) => {
        moved.push(child);
        const focus = rt.document.activeElement;
        col.insertBefore(child, ref);
        rt.document.activeElement = focus;
    };
    rt.GrMob.patch(JSON.stringify([{ Type: "move-children", TargetID: "root", Changes: [1, 2, 0] }]));
    assert.deepEqual(moved, [a]);
    assert.equal(nodeAt(rt.document, "root/2"), a);
});

test("a TabView's bar stays ahead of its pages, and a moved TabView's ids follow its path", () => {
    const tabs = {
        Type: "TabView",
        Key: "t",
        Props: { tabs: ["One", "Two"], selectedIndex: 0 },
        Children: [
            { Type: "Column", Key: "p1", Children: [text("", "first")] },
            { Type: "Column", Key: "p2", Children: [text("", "second")] },
        ],
    };
    const { rt } = mount({ Type: "Column", Children: [text("a", "A"), tabs] });
    const tabView = nodeAt(rt.document, "root/1");
    const bar = tabView.children[0];
    assert.ok(bar.dataset.grmobChrome !== undefined, "the TabView draws its bar as chrome");
    assert.equal(bar.children[0].getAttribute("id"), "grmob-root-1-tab-0");

    // The pages swap inside the TabView, and the TabView moves to the front.
    rt.GrMob.patch(JSON.stringify([
        { Type: "move-children", TargetID: "root", Changes: [1, 0] },
        { Type: "move-children", TargetID: "root/0", Changes: [1, 0] },
    ]));
    assert.equal(nodeAt(rt.document, "root/0"), tabView);
    assert.equal(tabView.children[0], bar, "the bar is still first");
    assert.deepEqual(nodeChildren(tabView).map((e) => e.dataset.key), ["p2", "p1"]);
    assert.equal(bar.children[0].getAttribute("id"), "grmob-root-0-tab-0", "the ids are the TabView's new path's");
    // The panels too, in the same batch: each page stands in another slot
    // under another path, and is still wired, to the tab now pointing at it.
    const pages = nodeChildren(tabView);
    assert.equal(pages[0].getAttribute("id"), "grmob-root-0-panel-0");
    assert.equal(pages[0].getAttribute("role"), "tabpanel");
    assert.equal(pages[0].getAttribute("aria-labelledby"), "grmob-root-0-tab-0");
    assert.equal(pages[1].getAttribute("id"), "grmob-root-0-panel-1");
    assert.equal(bar.children[1].getAttribute("aria-controls"), "grmob-root-0-panel-1");
});

test("slots that do not fit the page change nothing and ask for Go's tree", () => {
    for (const bad of [[0, 0], [0, 5], [0, -1], [0, 1.5], [0, null], "0,1"]) {
        const { rt, resyncs } = mount({ Type: "Column", Children: [text("a", "A"), text("b", "B")] });
        const before = nodeChildren(nodeAt(rt.document, "root"));
        rt.GrMob.patch(JSON.stringify([{ Type: "move-children", TargetID: "root", Changes: bad }]));
        assert.deepEqual(nodeChildren(nodeAt(rt.document, "root")), before, `${JSON.stringify(bad)} left the list alone`);
        assert.deepEqual(resyncs, ["Resync"], `${JSON.stringify(bad)} asked for Go's tree`);
    }
});
