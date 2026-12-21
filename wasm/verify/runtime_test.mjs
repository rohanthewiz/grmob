// Unit tests for the JavaScript runtime's event and prop paths.
//
// The replay test proves patches land on the right nodes. These prove the
// per-element logic those patches trigger — the parts with no Go counterpart
// to compare against, and the parts written most recently: the Enter filter
// on onSubmit, the void payload it has to send, the keyboard hint, and the
// focus command's frame deferral and epoch guard.

import test from "node:test";
import assert from "node:assert/strict";

import { asRead, loadRuntime, nodeAt } from "./load.mjs";

// mount renders one tree and returns the runtime plus the root's children by
// index, which is how every test below names the element it is driving.
function mount(children, rootProps = {}) {
    const rt = loadRuntime();
    rt.GrMob.mount(
        JSON.stringify({ Type: "Column", Props: rootProps, Children: children })
    );
    rt.drainFrames();
    return {
        rt,
        at: (i) => nodeAt(rt.document, `root/${i}`),
    };
}

const input = (props) => ({ Type: "Input", Props: props });

// --------------------------------------------------------------------------
// onSubmit: the return key
// --------------------------------------------------------------------------

test("Enter on a submitting field dispatches its callback", () => {
    const { rt, at } = mount([input({ value: "", onSubmit: "cb_1" })]);

    const event = at(0).dispatch("keydown", { key: "Enter", shiftKey: false });

    assert.deepEqual(rt.dispatched, [{ id: "cb_1", payload: {} }]);
    // Nothing else may also act on the keypress: inside a <form> the browser
    // would otherwise submit the page out from under the app.
    assert.equal(event.defaultPrevented, true);
});

test("the submit payload is void, not the field's text", () => {
    // Go registered onSubmit through the plain callback channel. A {value}
    // envelope would route it into the *text* callback map, where a void ID
    // does not exist, and the handler would silently never run — the same
    // trap focus and blur already carry a comment about.
    const { rt, at } = mount([input({ value: "typed", onSubmit: "cb_1" })]);

    at(0).dispatch("keydown", { key: "Enter" });

    assert.deepEqual(rt.dispatched[0].payload, {});
});

test("keys other than Enter do not submit", () => {
    const { rt, at } = mount([input({ value: "", onSubmit: "cb_1" })]);

    at(0).dispatch("keydown", { key: "a" });
    at(0).dispatch("keydown", { key: "Tab" });
    at(0).dispatch("keydown", { key: "Escape" });

    assert.deepEqual(rt.dispatched, []);
});

test("Shift+Enter does not submit", () => {
    // So a textarea keeps its "newline without submitting" convention — the
    // same split the native renderers get for free, where a multiline field
    // is given a newline key rather than an action key.
    const { rt, at } = mount([
        { Type: "TextArea", Props: { value: "", onSubmit: "cb_1" } },
    ]);

    const event = at(0).dispatch("keydown", { key: "Enter", shiftKey: true });

    assert.deepEqual(rt.dispatched, []);
    assert.equal(event.defaultPrevented, false);
});

test("a field with no onSubmit has no keydown listener at all", () => {
    const { at } = mount([input({ value: "", onChange: "txt_cb_0" })]);

    assert.equal(at(0).listeners.has("keydown"), false);
});

// --------------------------------------------------------------------------
// The other event payloads, which the submit filter sits alongside
// --------------------------------------------------------------------------

test("focus and blur send void payloads; input sends its value", () => {
    const { rt, at } = mount([
        input({ value: "abc", onChange: "txt_cb_0", onFocus: "cb_1", onBlur: "cb_2" }),
    ]);

    at(0).dispatch("focus");
    at(0).dispatch("blur");
    at(0).value = "abcd";
    at(0).dispatch("input", { target: at(0) });

    assert.deepEqual(rt.dispatched, [
        { id: "cb_1", payload: {} },
        { id: "cb_2", payload: {} },
        { id: "txt_cb_0", payload: { value: "abcd" } },
    ]);
});

// --------------------------------------------------------------------------
// enterkeyhint
// --------------------------------------------------------------------------

test("the keyboard hint reflects what the return key does", () => {
    const { at } = mount([
        input({ value: "", imeAction: "next", onSubmit: "cb_0" }),
        input({ value: "", imeAction: "", onSubmit: "cb_1" }),
        input({ value: "", imeAction: "" }),
        input({ value: "" }),
    ]);

    assert.equal(at(0).getAttribute("enterkeyhint"), "next");
    assert.equal(at(1).getAttribute("enterkeyhint"), "done");
    // No submit action at all: the attribute must be absent, not empty.
    // enterkeyhint has no empty value, and its absence is how HTML spells
    // "the browser's default return key".
    assert.equal(at(2).getAttribute("enterkeyhint"), null);
    assert.equal(at(3).getAttribute("enterkeyhint"), null);
});

test("a field that loses its submit action loses the hint", () => {
    // An update-props patch carries the whole new props map, so the hint has
    // to be recomputed from it — including down to nothing.
    const { rt, at } = mount([input({ value: "", imeAction: "next", onSubmit: "cb_0" })]);
    assert.equal(at(0).getAttribute("enterkeyhint"), "next");

    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-props", TargetID: "root/0", Changes: { value: "", imeAction: "" } },
        ])
    );

    assert.equal(at(0).getAttribute("enterkeyhint"), null);
});

test("a field promoted from done to next relabels its key", () => {
    const { rt, at } = mount([input({ value: "", imeAction: "", onSubmit: "cb_0" })]);
    assert.equal(at(0).getAttribute("enterkeyhint"), "done");

    rt.GrMob.patch(
        JSON.stringify([
            {
                Type: "update-props",
                TargetID: "root/0",
                Changes: { value: "", imeAction: "next", onSubmit: "cb_0" },
            },
        ])
    );

    assert.equal(at(0).getAttribute("enterkeyhint"), "next");
});

// --------------------------------------------------------------------------
// autocapitalize, autocorrect and spellcheck (core.Autocapitalize,
// core.Autocorrect)
// --------------------------------------------------------------------------

test("the text traits are written on the field that asks, and only there", () => {
    const { at } = mount([
        input({ value: "", autocapitalize: "none", autocorrect: "off" }),
        { Type: "TextArea", Props: { value: "", autocapitalize: "words" } },
        input({ value: "" }),
    ]);

    assert.equal(at(0).getAttribute("autocapitalize"), "none");
    assert.equal(at(0).getAttribute("autocorrect"), "off");
    assert.equal(at(0).getAttribute("spellcheck"), "false");
    // Capitalization alone says nothing about correction.
    assert.equal(at(1).getAttribute("autocapitalize"), "words");
    assert.equal(at(1).getAttribute("autocorrect"), null);
    assert.equal(at(1).getAttribute("spellcheck"), null);
    // A field that never asks keeps the browser's defaults: no attribute.
    for (const attr of ["autocapitalize", "autocorrect", "spellcheck"]) {
        assert.equal(at(2).getAttribute(attr), null, attr);
    }
});

test("a field that drops its text traits gets the browser's defaults back", () => {
    // The patch carries the whole new props map, so an absent key has to
    // remove the attribute rather than leave the last value standing.
    const { rt, at } = mount([input({ value: "", autocapitalize: "none", autocorrect: "off" })]);
    assert.equal(at(0).getAttribute("autocapitalize"), "none");

    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-props", TargetID: "root/0", Changes: { value: "x" } },
        ])
    );

    for (const attr of ["autocapitalize", "autocorrect", "spellcheck"]) {
        assert.equal(at(0).getAttribute(attr), null, attr);
    }

    rt.GrMob.patch(
        JSON.stringify([
            {
                Type: "update-props",
                TargetID: "root/0",
                Changes: { value: "x", autocapitalize: "characters" },
            },
        ])
    );
    assert.equal(at(0).getAttribute("autocapitalize"), "characters");
});

// --------------------------------------------------------------------------
// Focus commands
// --------------------------------------------------------------------------

test("focus is deferred one frame", () => {
    // On the initial render createElement builds the tree detached — mount
    // appends it only once assembled — and focus() on a node outside the
    // document is a silent no-op. The deferral is what makes a command that
    // arrives with the mount work at all.
    const rt = loadRuntime();
    rt.GrMob.mount(
        JSON.stringify({
            Type: "Column",
            Props: {},
            Children: [input({ value: "", focusEpoch: 1, focusAction: "focus" })],
        })
    );

    assert.equal(rt.document.activeElement, null, "focus was applied inline");
    assert.equal(rt.pendingFrames(), 1);

    rt.drainFrames();
    assert.equal(rt.document.activeElement, nodeAt(rt.document, "root/0"));
});

test("a focus command on a plain node makes it a programmatic target first", () => {
    // A heading named by core.FocusTarget (Wizard's step title): focus() on a
    // <div> with no tabindex does nothing in a browser, so the runtime gives
    // it tabindex -1, which takes focus and stays out of the Tab order. A
    // field is left as it is.
    const rt = loadRuntime();
    rt.GrMob.mount(JSON.stringify({
        Type: "Column",
        Children: [
            { Type: "Text", Props: { content: "Gift note", focusEpoch: 3, focusAction: "focus" } },
            input({ value: "", focusEpoch: 3, focusAction: "" }),
        ],
    }));
    rt.drainFrames();
    const title = nodeAt(rt.document, "root/0");
    assert.equal(title.getAttribute("tabindex"), "-1");
    assert.equal(rt.document.activeElement, title);
    assert.equal(nodeAt(rt.document, "root/1").getAttribute("tabindex"), null, "a field needs no tabindex");
});

test("epoch 0 is not a command", () => {
    // Zero is the sentinel for "nothing has ever been issued". Both props
    // always travel together, so a 0 must never be read as an instruction.
    const rt = loadRuntime();
    rt.GrMob.mount(
        JSON.stringify({
            Type: "Column",
            Props: {},
            Children: [input({ value: "", focusEpoch: 0, focusAction: "focus" })],
        })
    );
    rt.drainFrames();

    assert.equal(rt.document.activeElement, null);
});

test("blur only releases the field that holds focus", () => {
    // A dismiss reaches every focusable leaf, and exactly one of them is the
    // one to act. The guard is what stops the others from clearing a focus
    // that has already moved on.
    const { rt, at } = mount([input({ value: "" }), input({ value: "" })]);
    at(1).focus();

    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-props", TargetID: "root/0", Changes: { value: "", focusEpoch: 5, focusAction: "blur" } },
        ])
    );
    rt.drainFrames();
    assert.equal(rt.document.activeElement, at(1), "an unrelated field cleared the focus");

    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-props", TargetID: "root/1", Changes: { value: "", focusEpoch: 5, focusAction: "blur" } },
        ])
    );
    rt.drainFrames();
    assert.equal(rt.document.activeElement, null);
});

test("the empty action does nothing", () => {
    // Every non-target leaf is told "" on a focus command and must stay put:
    // requesting focus over there already takes it from here, and having both
    // sides act would make the outcome depend on ordering.
    const { rt, at } = mount([input({ value: "" }), input({ value: "" })]);
    at(1).focus();

    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-props", TargetID: "root/0", Changes: { value: "", focusEpoch: 5, focusAction: "" } },
        ])
    );
    rt.drainFrames();

    assert.equal(rt.document.activeElement, at(1));
});

test("a repeated epoch does not re-run the command", () => {
    // The epoch is the whole trigger; focusAction is only read once it has
    // moved. An update-props patch carries the entire new props map, so a
    // field re-rendered for its *value* would otherwise re-run whatever
    // command was last issued — stealing focus back on every keystroke
    // elsewhere on the screen.
    const { rt, at } = mount([input({ value: "", focusEpoch: 3, focusAction: "focus" })]);
    assert.equal(rt.document.activeElement, at(0));

    at(0).blur();
    rt.GrMob.patch(
        JSON.stringify([
            {
                Type: "update-props",
                TargetID: "root/0",
                Changes: { value: "typed", focusEpoch: 3, focusAction: "focus" },
            },
        ])
    );
    rt.drainFrames();

    assert.equal(rt.document.activeElement, null, "the stale stamp re-focused the field");
    assert.equal(at(0).value, "typed", "the value in the same patch was dropped");
});

test("a new epoch does re-run the command", () => {
    // The counterpart: focusing the already-focused field has to re-fire — a
    // "try again after a failed submit" — and only a changed value can say so.
    const { rt, at } = mount([input({ value: "", focusEpoch: 3, focusAction: "focus" })]);
    at(0).blur();

    rt.GrMob.patch(
        JSON.stringify([
            {
                Type: "update-props",
                TargetID: "root/0",
                Changes: { value: "", focusEpoch: 4, focusAction: "focus" },
            },
        ])
    );
    rt.drainFrames();

    assert.equal(rt.document.activeElement, at(0));
});

test("a bare focusAction says what but not when, and is ignored", () => {
    const { rt, at } = mount([input({ value: "" })]);

    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-props", TargetID: "root/0", Changes: { value: "", focusAction: "focus" } },
        ])
    );
    rt.drainFrames();

    assert.equal(rt.document.activeElement, null);
});

// --------------------------------------------------------------------------
// Listener bookkeeping, which every event path above depends on
// --------------------------------------------------------------------------

test("a changed callback ID reuses the one listener", () => {
    // IDs are per-pass sequence numbers, so they change constantly. The
    // element keeps one listener and reads the current ID out of its dataset
    // at dispatch time; attaching a second would fire the handler twice.
    const { rt, at } = mount([{ Type: "Button", Props: { label: "go", onClick: "cb_0" } }]);

    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-props", TargetID: "root/0", Changes: { label: "go", onClick: "cb_9" } },
        ])
    );
    at(0).dispatch("click");

    assert.equal(at(0).listeners.get("click").length, 1, "a second listener was attached");
    assert.deepEqual(rt.dispatched, [{ id: "cb_9", payload: {} }]);
});

// --------------------------------------------------------------------------
// core.PressKeepsFocus: a press that leaves the focus where it is
// --------------------------------------------------------------------------

test("a press on a pressKeepsFocus node prevents mousedown's focus move, and still clicks", () => {
    // mousedown's default action is the focus move; preventing it is the whole
    // mechanism. That the browser then keeps the field focused, and still
    // delivers the click, is Chrome's to say and not this shim's; what this
    // pins is that the runtime asks.
    const { rt, at } = mount([
        { Type: "Row", Props: { pressKeepsFocus: true, onClick: "cb_1" } },
        { Type: "Row", Props: { onClick: "cb_2" } },
    ]);
    assert.equal(at(0).dispatch("mousedown").defaultPrevented, true);
    assert.equal(at(1).dispatch("mousedown").defaultPrevented, false, "a plain node lets focus move");
    at(0).dispatch("click");
    assert.deepEqual(rt.dispatched, [{ id: "cb_1", payload: {} }]);
});

test("pressKeepsFocus follows the prop through patches, on one listener", () => {
    const { rt, at } = mount([{ Type: "Row", Props: { onClick: "cb_1" } }]);
    const setProps = (Changes) =>
        rt.GrMob.patch(JSON.stringify([{ Type: "update-props", TargetID: "root/0", Changes }]));

    setProps({ onClick: "cb_1", pressKeepsFocus: true });
    assert.equal(at(0).dispatch("mousedown").defaultPrevented, true, "gained by a patch");
    setProps({ onClick: "cb_1" });
    assert.equal(at(0).dispatch("mousedown").defaultPrevented, false, "a patch without it drops it");
    setProps({ onClick: "cb_1", pressKeepsFocus: true });
    assert.equal(at(0).listeners.get("mousedown").length, 1, "a second listener was attached");
});

test("an event the runtime's own patch causes is not dispatched", () => {
    // Chrome fires blur on a focused element synchronously from inside its
    // removal, while it is still connected. dom.mjs does not, so this element
    // is taught to, and the test holds what the runtime does with it: the
    // blur carries the removed field's ID, which the new pass has already
    // given to some other node, so it must not reach Go (applyingTree).
    const { rt, at } = mount([input({ value: "", onBlur: "cb_4" }), { Type: "Row", Props: { onClick: "cb_5" } }]);
    const field = at(0);
    const remove = field.remove.bind(field);
    field.remove = () => {
        field.dispatch("blur");
        remove();
    };
    rt.GrMob.patch(JSON.stringify([{ Type: "remove", TargetID: "root/0" }]));
    assert.deepEqual(rt.dispatched, [], "the removal's blur reached Go");

    // The same listener, outside a batch, is the reader's and goes through.
    const { rt: rt2, at: at2 } = mount([input({ value: "", onBlur: "cb_4" })]);
    at2(0).dispatch("blur");
    assert.deepEqual(rt2.dispatched, [{ id: "cb_4", payload: {} }]);
});

// --------------------------------------------------------------------------
// Style, the other thing a patch can put on the wrong element
// --------------------------------------------------------------------------

test("a disabled form control is disabled, not merely aria-disabled", () => {
    // The element *property* is what makes the browser refuse to dispatch the
    // events whose callback IDs are wired alongside it: the Go handler stays
    // registered and the platform, not the app, declines to call it.
    const { rt, at } = mount([input({ value: "", onChange: "txt_cb_0" }), { Type: "Row", Props: {} }]);

    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-style", TargetID: "root/0", Changes: { Disabled: true } },
            { Type: "update-style", TargetID: "root/1", Changes: { Disabled: true } },
        ])
    );

    assert.equal(at(0).disabled, true);
    assert.equal(at(0).getAttribute("aria-disabled"), null);
    // A div cannot be disabled, so the state is announced instead.
    assert.equal(at(1).getAttribute("aria-disabled"), "true");
});

test("update-style keeps the node type it needs for the flex axis", () => {
    // An update-style patch carries only the changed Style, not the type —
    // and the Row/everything-else split decides the flex axis. The type was
    // recorded on the element at creation for exactly this.
    const { rt, at } = mount([{ Type: "Row", Props: {} }]);

    rt.GrMob.patch(
        JSON.stringify([{ Type: "update-style", TargetID: "root/0", Changes: { Gap: 8 } }])
    );

    assert.equal(at(0).dataset.nodeType, "Row");
    assert.equal(at(0).style.flexDirection, "row");
});

// --------------------------------------------------------------------------
// The event vocabulary: Go node types, on both listener paths
// --------------------------------------------------------------------------

test("a checkbox reports its checked state, not its value", () => {
    // tagForType collapses Input, InputPassword, NumericInput and Checkbox
    // all onto <input>, so the HTML tag cannot tell a text field from a
    // checkbox. Only the Go node type can, which is why the element carries
    // it and why extractEventPayload is asked in that vocabulary.
    const { rt, at } = mount([{ Type: "Checkbox", Props: { checked: false, onToggle: "bool_cb_0" } }]);

    at(0).checked = true;
    at(0).dispatch("change", { target: at(0) });

    assert.deepEqual(rt.dispatched, [{ id: "bool_cb_0", payload: { value: true } }]);
});

test("both listener paths build the same envelope", () => {
    // The two call sites drifted apart once — one passed the Go node type,
    // the other the HTML tag, and the lookup only matched the tag. A field
    // present at the initial render then sent {} for every keystroke, Go
    // routed the void envelope to the void callback map where a txt_ ID does
    // not exist, and typing did nothing at all. This is the guard.
    const { rt, at } = mount([input({ value: "", onChange: "txt_cb_0" })]);

    // Path one: the listener createElement attached at mount.
    at(0).value = "typed at mount";
    at(0).dispatch("input", { target: at(0) });

    // Path two: the listener an update-props patch attaches to a field that
    // had no onChange before.
    rt.GrMob.patch(
        JSON.stringify([
            { Type: "add-child", TargetID: "root", Changes: { Type: "Input", Props: { value: "" } } },
        ])
    );
    const added = nodeAt(rt.document, "root/1");
    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-props", TargetID: "root/1", Changes: { value: "", onChange: "txt_cb_1" } },
        ])
    );
    added.value = "typed after a patch";
    added.dispatch("input", { target: added });

    assert.deepEqual(rt.dispatched, [
        { id: "txt_cb_0", payload: { value: "typed at mount" } },
        { id: "txt_cb_1", payload: { value: "typed after a patch" } },
    ]);
});

test("a listener attached by a patch also speaks in Go node types", () => {
    // The two listener sites are separate code paths, and only one of them
    // has the Go node in hand — the other has to read the type back off the
    // element. A Checkbox is the case that tells them apart: its tag is
    // <input>, so a path that asked the tag would fetch .value from a control
    // whose state lives in .checked.
    const { rt } = mount([]);

    rt.GrMob.patch(
        JSON.stringify([
            { Type: "add-child", TargetID: "root", Changes: { Type: "Checkbox", Props: { checked: false } } },
        ])
    );
    const box = nodeAt(rt.document, "root/0");
    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-props", TargetID: "root/0", Changes: { checked: false, onToggle: "bool_cb_0" } },
        ])
    );

    box.checked = true;
    box.dispatch("change", { target: box });

    assert.deepEqual(rt.dispatched, [{ id: "bool_cb_0", payload: { value: true } }]);
});

test("a listener attached by a patch follows the ID onward", () => {
    // The listener is attached once and reads the *current* ID out of the
    // element's dataset each time it fires. Capturing the ID in the closure
    // instead would work exactly once — until the next render renumbered it,
    // after which every event would name a callback Go had already purged.
    const { rt, at } = mount([{ Type: "Button", Props: { label: "go" } }]);

    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-props", TargetID: "root/0", Changes: { label: "go", onClick: "cb_0" } },
        ])
    );
    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-props", TargetID: "root/0", Changes: { label: "go", onClick: "cb_7" } },
        ])
    );
    at(0).dispatch("click");

    assert.equal(at(0).listeners.get("click").length, 1);
    assert.deepEqual(rt.dispatched, [{ id: "cb_7", payload: {} }]);
});

// --------------------------------------------------------------------------
// The structural patches, which decide where every later patch lands
// --------------------------------------------------------------------------

test("replace keeps the node path and re-paths the subtree", () => {
    // A replaced node inherits the path of the node it replaced — the paths
    // are positional, so anything else strands every patch aimed at that
    // subtree for the rest of the session.
    const { rt, at } = mount([{ Type: "Row", Props: {} }]);

    rt.GrMob.patch(
        JSON.stringify([
            {
                Type: "replace",
                TargetID: "root/0",
                Changes: {
                    Type: "Column",
                    Props: {},
                    Children: [{ Type: "Text", Props: { content: "new" } }],
                },
            },
        ])
    );

    assert.equal(at(0).dataset.nodeType, "Column");
    assert.equal(nodeAt(rt.document, "root/0/0").textContent, "new");
    // And the replacement is in the tree exactly once, in the slot the old
    // node held.
    assert.equal(rt.mountPoint.children[0].children.length, 1);
});

test("remove takes the node it names and nothing else", () => {
    const { rt } = mount([
        { Type: "Text", Props: { content: "a" } },
        { Type: "Text", Props: { content: "b" } },
    ]);

    rt.GrMob.patch(JSON.stringify([{ Type: "remove", TargetID: "root/0" }]));

    const root = rt.mountPoint.children[0];
    assert.equal(root.children.length, 1);
    assert.equal(root.children[0].textContent, "b");
});

test("mount clears whatever was in its root", () => {
    // mount is how a fresh tree arrives, so anything already under the mount
    // point is the previous one. Appending instead of clearing would leave
    // two trees on the page, both matching the same node paths — and
    // querySelector would then start handing patches to the dead one.
    const rt = loadRuntime();
    const stale = rt.document.createElement("div");
    stale.setAttribute("data-node-path", "root");
    rt.mountPoint.appendChild(stale);

    rt.GrMob.mount(JSON.stringify({ Type: "Column", Props: {}, Children: [] }));

    assert.equal(rt.mountPoint.children.length, 1);
    assert.notEqual(rt.mountPoint.children[0], stale);
});

// --------------------------------------------------------------------------
// Checkbox state and TextArea rows: the two props that reached no DOM
// property at all until the harness existed to notice
// --------------------------------------------------------------------------

test("each <input> variant carries the type that decides what is drawn", () => {
    // tagForType sends four Go node types to <input>, and an <input> with no
    // type attribute is a text box. A Checkbox therefore drew as a text field
    // — not a wrong state, an entirely wrong control.
    const { at } = mount([
        input({ value: "" }),
        { Type: "InputPassword", Props: { value: "" } },
        { Type: "NumericInput", Props: { value: "0" } },
        { Type: "Checkbox", Props: { checked: false } },
        { Type: "Switch", Props: { checked: false } },
        { Type: "TextArea", Props: { value: "", rows: 3 } },
        { Type: "Text", Props: { content: "not a control" } },
    ]);

    assert.equal(at(0).getAttribute("type"), "text");
    assert.equal(at(1).getAttribute("type"), "password");
    assert.equal(at(2).getAttribute("type"), "number");
    assert.equal(at(3).getAttribute("type"), "checkbox");
    // The one pair the type attribute does not separate: HTML has no switch
    // element, so a Switch is a checkbox and one more attribute. See the test
    // below for the attribute, and core.Switch for why the node types are two.
    assert.equal(at(4).getAttribute("type"), "checkbox");
    // A tag that already says what it is gets no discriminator, matching what
    // htmlout emits.
    assert.equal(at(5).tagName, "TEXTAREA");
    assert.equal(at(5).getAttribute("type"), null);
    assert.equal(at(6).getAttribute("type"), null);
});

test("a switch is a checkbox plus the switch attribute and the role", () => {
    const { at } = mount([
        { Type: "Switch", Props: { checked: true, onToggle: "bool_cb_0" } },
        { Type: "Checkbox", Props: { checked: true, onToggle: "bool_cb_1" } },
    ]);

    // The attribute HTML has for a switch: present, with the empty string as
    // its value, which is all a boolean attribute means in the DOM. htmlout
    // writes switch="switch" for the same presence, because element emits
    // key="value" pairs only.
    assert.equal(at(0).hasAttribute("switch"), true);
    assert.equal(at(0).getAttribute("switch"), "");
    // And the role, which is what makes a reader announce a switch in the
    // engines that still draw the box. It comes from the node type, so it is
    // here with no Style involved at all.
    assert.equal(at(0).getAttribute("role"), "switch");

    // Neither reaches the other control. A Checkbox that drew as a switch in
    // Safari would be the same silent divergence in the other direction.
    assert.equal(at(1).hasAttribute("switch"), false);
    assert.equal(at(1).getAttribute("role"), null);
});

test("a switch reports its checked state and follows a patch", () => {
    // The same two paths a Checkbox is held to next door, because the Switch
    // shares the prop: the state crosses the wire as `checked` (core.Switch
    // explains why it keeps the DOM's spelling) and the toggle goes up through
    // the bool channel.
    const { rt, at } = mount([{ Type: "Switch", Props: { checked: false, onToggle: "bool_cb_0" } }]);

    at(0).checked = true;
    at(0).dispatch("change", { target: at(0) });
    assert.deepEqual(rt.dispatched, [{ id: "bool_cb_0", payload: { value: true } }]);

    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-props", TargetID: "root/0", Changes: { checked: false, onToggle: "bool_cb_0" } },
        ])
    );
    assert.equal(at(0).checked, false, "Go's state never reached the control");
    // The attribute and the role survive a patch: both are written once at
    // create time, which is sound only because a node type cannot change under
    // a patch — the reconciler emits a replace for that.
    assert.equal(at(0).hasAttribute("switch"), true);
    assert.equal(at(0).getAttribute("role"), "switch");
});

test("a checkbox renders the state Go gave it", () => {
    const { at } = mount([
        { Type: "Checkbox", Props: { checked: true, onToggle: "bool_cb_0" } },
        { Type: "Checkbox", Props: { checked: false, onToggle: "bool_cb_1" } },
    ]);

    // The live property, not the attribute: the attribute is only a default
    // the browser stops consulting once the user touches the box.
    assert.equal(at(0).checked, true);
    assert.equal(at(1).checked, false);
    assert.equal(at(0).hasAttribute("checked"), false);
});

test("a checkbox's state follows an update-props patch both ways", () => {
    // The path that actually carries a toggle: Go owns the state, so the tick
    // the user sees is the one that came back through a patch, not the one
    // the browser drew on click.
    const { rt, at } = mount([
        { Type: "Checkbox", Props: { checked: false, onToggle: "bool_cb_0" } },
    ]);

    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-props", TargetID: "root/0", Changes: { checked: true, onToggle: "bool_cb_0" } },
        ])
    );
    assert.equal(at(0).checked, true);

    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-props", TargetID: "root/0", Changes: { checked: false, onToggle: "bool_cb_0" } },
        ])
    );
    assert.equal(at(0).checked, false, "unticking never reached the DOM");
});

test("a text area's height is the rows Go asked for", () => {
    const { rt, at } = mount([
        { Type: "TextArea", Props: { value: "", rows: 5, onChange: "txt_cb_0" } },
    ]);
    assert.equal(at(0).rows, 5);

    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-props", TargetID: "root/0", Changes: { value: "", rows: 2, onChange: "txt_cb_0" } },
        ])
    );
    assert.equal(at(0).rows, 2);
});

test("a non-positive rows leaves the browser's own default", () => {
    // rows is limited to positive numbers in the DOM — assigning 0 is an
    // error, not a request for a zero-line box. core.TextArea always supplies
    // a positive count, so this only covers a hand-built core.Node.
    const { at } = mount([
        { Type: "TextArea", Props: { value: "", rows: 0 } },
        { Type: "TextArea", Props: { value: "" } },
    ]);

    assert.equal(at(0).rows, undefined);
    assert.equal(at(1).rows, undefined);
});

// --------------------------------------------------------------------------
// Stale listeners: callback IDs are positional and get reused
// --------------------------------------------------------------------------

test("a node that loses a handler prop stops firing the ID it used to hold", () => {
    // Go re-derives callback IDs from a per-pass counter (core/event.go), so
    // "cb_0" means "the first registration of this pass" and belongs to a
    // different node the moment the tree's handler set changes. The update
    // loop only walked the keys present in Changes, so a dropped onClick left
    // its old ID sitting in the dataset — and the next pass gave that ID to
    // whichever node now registered first.
    const { rt, at } = mount([
        { Type: "Box", Props: { onClick: "cb_0" }, Children: [] },
        { Type: "Box", Props: {}, Children: [] },
    ]);

    at(0).dispatch("click");
    assert.deepEqual(rt.dispatched, [{ id: "cb_0", payload: {} }]);

    // Pass 2: the first box drops its handler, the second picks one up — and
    // because IDs are positional, the second one is now "cb_0".
    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-props", TargetID: "root/0", Changes: {} },
            { Type: "update-props", TargetID: "root/1", Changes: { onClick: "cb_0" } },
        ])
    );

    rt.dispatched.length = 0;
    at(0).dispatch("click");
    assert.deepEqual(
        rt.dispatched,
        [],
        "clicking the node that lost its handler must dispatch nothing"
    );

    at(1).dispatch("click");
    assert.deepEqual(rt.dispatched, [{ id: "cb_0", payload: {} }]);
});

test("a handler prop that comes back is wired again without stacking listeners", () => {
    // Pruning drops the ID but keeps the attached listener, so a prop that
    // returns must dispatch exactly once — not twice.
    const { rt, at } = mount([{ Type: "Box", Props: { onClick: "cb_0" }, Children: [] }]);

    rt.GrMob.patch(
        JSON.stringify([{ Type: "update-props", TargetID: "root/0", Changes: {} }])
    );
    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-props", TargetID: "root/0", Changes: { onClick: "cb_7" } },
        ])
    );

    rt.dispatched.length = 0;
    at(0).dispatch("click");
    assert.deepEqual(rt.dispatched, [{ id: "cb_7", payload: {} }]);
});

test("a field that loses onSubmit outright loses both the listener and the hint", () => {
    // The narrow version of this (imeAction still present in Changes) was
    // already covered; this is the case the old `"onSubmit" in p.Changes`
    // gate missed entirely — neither key survives into the new props map, so
    // nothing re-ran and the field kept advertising a submit it no longer had.
    const { rt, at } = mount([input({ value: "", onSubmit: "cb_0", imeAction: "next" })]);
    assert.equal(at(0).getAttribute("enterkeyhint"), "next");

    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-props", TargetID: "root/0", Changes: { value: "" } },
        ])
    );

    assert.equal(at(0).getAttribute("enterkeyhint"), null);

    rt.dispatched.length = 0;
    at(0).dispatch("keydown", { key: "Enter" });
    assert.deepEqual(rt.dispatched, [], "a field with no onSubmit must not submit");
});

// --------------------------------------------------------------------------
// onLongPress: a gesture the DOM has no event for
// --------------------------------------------------------------------------

const LONG_PRESS = 500;

test("holding a press past the threshold fires onLongPress", () => {
    const { rt, at } = mount([
        { Type: "Box", Props: { onLongPress: "cb_0" }, Children: [] },
    ]);

    at(0).dispatch("pointerdown");
    assert.deepEqual(rt.dispatched, [], "nothing fires before the threshold");

    rt.drainTimers(LONG_PRESS);
    assert.deepEqual(rt.dispatched, [{ id: "cb_0", payload: {} }]);
});

test("a press that ends early fires nothing", () => {
    // Every way a press stops being a press must disarm the timer, or a tap
    // would fire the long-press handler a moment after the finger left.
    for (const ender of ["pointerup", "pointercancel", "pointerleave"]) {
        const { rt, at } = mount([
            { Type: "Box", Props: { onLongPress: "cb_0" }, Children: [] },
        ]);

        at(0).dispatch("pointerdown");
        at(0).dispatch(ender);
        rt.drainTimers(LONG_PRESS);

        assert.deepEqual(rt.dispatched, [], `${ender} should cancel the long press`);
    }
});

test("a long press does not also fire the click", () => {
    // One gesture, one handler — what combinedClickable does on Android and
    // gesture arbitration does on iOS. The browser still delivers a click on
    // release, so the runtime has to swallow that one.
    const { rt, at } = mount([
        { Type: "Box", Props: { onClick: "cb_0", onLongPress: "cb_1" }, Children: [] },
    ]);

    at(0).dispatch("pointerdown");
    rt.drainTimers(LONG_PRESS);
    at(0).dispatch("pointerup");
    at(0).dispatch("click");

    assert.deepEqual(rt.dispatched, [{ id: "cb_1", payload: {} }]);

    // ...and the next, ordinary tap still clicks: the suppression is one-shot.
    at(0).dispatch("pointerdown");
    at(0).dispatch("pointerup");
    at(0).dispatch("click");

    assert.deepEqual(rt.dispatched, [
        { id: "cb_1", payload: {} },
        { id: "cb_0", payload: {} },
    ]);
});

test("onLongPress arriving on a later pass is wired", () => {
    // The gesture goes on through the update-props path too, which needs its
    // own branch: the generic on* handler would map it to a "longpress" DOM
    // event that does not exist.
    const { rt, at } = mount([{ Type: "Box", Props: {}, Children: [] }]);

    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-props", TargetID: "root/0", Changes: { onLongPress: "cb_4" } },
        ])
    );

    at(0).dispatch("pointerdown");
    rt.drainTimers(LONG_PRESS);
    assert.deepEqual(rt.dispatched, [{ id: "cb_4", payload: {} }]);
});

test("a node that loses onLongPress stops firing it", () => {
    const { rt, at } = mount([
        { Type: "Box", Props: { onLongPress: "cb_0" }, Children: [] },
    ]);

    rt.GrMob.patch(
        JSON.stringify([{ Type: "update-props", TargetID: "root/0", Changes: {} }])
    );

    at(0).dispatch("pointerdown");
    rt.drainTimers(LONG_PRESS);
    assert.deepEqual(rt.dispatched, []);
});

test("onTouch listens on pointerdown", () => {
    // core.OnTouch used to derive the event name "touch", which is not a DOM
    // event, so the prop attached a listener nothing ever fired.
    const { rt, at } = mount([
        { Type: "Box", Props: { onTouch: "cb_2" }, Children: [] },
    ]);

    at(0).dispatch("pointerdown");
    assert.deepEqual(rt.dispatched, [{ id: "cb_2", payload: {} }]);
});

// --------------------------------------------------------------------------
// Phase 3 parity: Style fields the natives read and this runtime did not
// --------------------------------------------------------------------------
//
// Each of these covers a field that was declared in Go, honored by Compose and
// SwiftUI, and silently dropped here. They share one failure mode — the style
// applies cleanly, the render succeeds, and the only symptom is that the web
// disagrees with the device — which is why none of them was caught by the
// conformance replay: it compares structure and props, not CSS.

// The shorthand rule stated from the contract rather than read off the
// implementation: an explicit side wins, an unset (zero) side takes its axis's
// shorthand. Both natives resolve core.EdgeInsets this way (parseEdges in
// GrMobStyle.swift and GrMobStyle.kt) and Go states it in htmlout/edges.go.
test("Padding/Margin resolve the Horizontal and Vertical shorthands", () => {
    const { at } = mount([
        { Type: "Box", Props: {}, Style: { Padding: { Horizontal: 16 } } },
        { Type: "Box", Props: {}, Style: { Margin: { Vertical: 6 } } },
        // The explicit side wins for its own axis and leaves the opposite side
        // on the shorthand.
        { Type: "Box", Props: {}, Style: { Padding: { Horizontal: 8, Left: 20 } } },
        { Type: "Box", Props: {}, Style: { Padding: { Top: 1, Right: 2, Bottom: 3, Left: 4 } } },
    ]);

    // Written as the logical pairs, block "top bottom" and inline
    // "left right", so Left is the leading side as on both natives.
    assert.equal(at(0).style.paddingBlock, "0px 0px");
    assert.equal(at(0).style.paddingInline, "16px 16px");
    assert.equal(at(1).style.marginBlock, "6px 6px");
    assert.equal(at(1).style.marginInline, "0px 0px");
    assert.equal(at(2).style.paddingInline, "20px 8px");
    assert.equal(at(3).style.paddingBlock, "1px 3px");
    assert.equal(at(3).style.paddingInline, "4px 2px");
});

// core.EdgeInsets' Left is the leading side on every target: Compose writes
// padding(start = left) and SwiftUI EdgeInsets(leading: left), so an indent
// mirrors under RTL there. The web has to say the same thing, which means no
// physical side may be written for an inset, on create or on update — a
// physical padding-left beside the logical pair would also be resolved by
// declaration order, not direction.
test("an inset is written without a physical side, so Left follows the direction", () => {
    const { rt, at } = mount([
        { Type: "Box", Props: {}, Style: { Padding: { Left: 24, Top: 2 }, Margin: { Right: 5 } } },
    ]);
    const el = at(0);
    assert.equal(el.style.paddingInlineStart, "24px");
    assert.equal(el.style.paddingInlineEnd, "0px");
    assert.equal(el.style.marginInlineEnd, "5px");
    for (const name of ["padding", "paddingLeft", "paddingRight", "margin", "marginLeft", "marginRight"]) {
        assert.equal(el.style[name], undefined, `${name} was never written`);
    }
    rt.GrMob.patch(JSON.stringify([{ Type: "update-style", TargetID: "root/0", Changes: {} }]));
    rt.drainFrames();
    assert.equal(el.style.paddingInline, "", "an inset that goes is cleared");
    assert.equal(el.style.marginBlock, "");
});

// One elevation number on every target against a CSS property that wants
// offsets, a blur and a color. The arithmetic is SwiftUI's grMobShadow
// restated (blur = elevation/2, y = elevation/3).
test("Shadow becomes a box-shadow, and zero clears it", () => {
    const { rt, at } = mount([
        { Type: "Card", Props: {}, Style: { Shadow: 6 } },
        { Type: "Card", Props: {}, Style: { Shadow: 4 } },
    ]);

    assert.equal(at(0).style.boxShadow, "0 2px 3px rgba(0,0,0,0.33)");
    // An elevation that does not divide evenly is rounded to the precision a
    // device pixel is meaningful at (4/3 = 1.3333333333333333). htmlout rounds
    // identically, so the two web targets emit the same declaration.
    assert.equal(at(1).style.boxShadow, "0 1.33px 2px rgba(0,0,0,0.33)");

    // Totality: an update-style patch carries the whole new Style, so a field
    // back at zero means "unset now" and the declaration has to go.
    rt.GrMob.patch(
        JSON.stringify([{ Type: "update-style", TargetID: "root/0", Changes: {} }])
    );
    assert.equal(at(0).style.boxShadow, "");
});

// px, not CSS's unitless multiplier: the field is an absolute line box height
// on both natives, and a bare number would mean "n times the font size".
test("LineHeight is an absolute px height", () => {
    const { at } = mount([{ Type: "Text", Props: { content: "x" }, Style: { LineHeight: 24 } }]);
    assert.equal(at(0).style.lineHeight, "24px");
});

// "none" is the one Display value that has to beat the flex declaration this
// runtime plants on every container; before this it emitted nothing at all, so
// core.Display(core.DisplayNone) hid a node on the natives and on htmlout and
// did nothing here.
test("Display none hides a node even though every container is flex", () => {
    const { rt, at } = mount([{ Type: "Column", Props: {}, Style: { Display: "none" } }]);

    assert.equal(at(0).style.display, "none");

    rt.GrMob.patch(
        JSON.stringify([{ Type: "update-style", TargetID: "root/0", Changes: {} }])
    );
    // Back to the stacking default a Column always carries.
    assert.equal(at(0).style.display, "flex");
});

// "hidden" and "visible" are not display keywords. Assigning one through
// el.style overwrote the flex display and was then rejected by the browser,
// which is why this runtime used to emit no Display at all. visibility keeps
// the node's space and drops its pixels — what SwiftUI's .opacity(0) and
// Compose's alpha 0 do with the same mode.
test("Display hidden becomes visibility, not display", () => {
    const { rt, at } = mount([{ Type: "Column", Props: {}, Style: { Display: "hidden" } }]);

    assert.equal(at(0).style.visibility, "hidden");
    // The container must still be a flex stack underneath.
    assert.equal(at(0).style.display, "flex");

    rt.GrMob.patch(
        JSON.stringify([
            { Type: "update-style", TargetID: "root/0", Changes: { Display: "visible" } },
        ])
    );
    assert.equal(at(0).style.visibility, "visible");

    rt.GrMob.patch(
        JSON.stringify([{ Type: "update-style", TargetID: "root/0", Changes: {} }])
    );
    assert.equal(at(0).style.visibility, "");
});

// The three semantics fields both natives have always read. aria-hidden wins
// alone, matching Compose's clearAndSetSemantics and SwiftUI's
// accessibilityHidden: a name on a pruned subtree is contradictory.
test("the accessibility fields become ARIA attributes", () => {
    const { rt, at } = mount([
        {
            Type: "Box", Props: {},
            Style: { AccessibilityLabel: "Close", AccessibilityHint: "Dismisses the sheet" },
        },
        {
            Type: "Box", Props: {},
            Style: { AccessibilityHidden: true, AccessibilityLabel: "Close" },
        },
    ]);

    assert.equal(at(0).getAttribute("aria-label"), "Close");
    assert.equal(at(0).getAttribute("aria-description"), "Dismisses the sheet");
    assert.equal(at(1).getAttribute("aria-hidden"), "true");
    assert.equal(at(1).getAttribute("aria-label"), null);

    // Totality again, and the reason the attributes are removed rather than
    // set to "": there is no empty attribute value that reads as absent.
    rt.GrMob.patch(
        JSON.stringify([{ Type: "update-style", TargetID: "root/0", Changes: {} }])
    );
    assert.equal(at(0).getAttribute("aria-label"), null);
    assert.equal(at(0).getAttribute("aria-description"), null);
});

// The fourth semantics field. core.Role's values are ARIA's own spellings, so
// the mapping is the value verbatim on both web targets — the reason the
// vocabulary is spelled that way at all.
//
// The list is restated here rather than imported: this file cannot see Go, and
// two independent statements of one contract is the point of a conformance
// test. htmlout's TestEveryRoleBecomesTheRoleAttribute holds the same list
// against core.Roles(), so a role added to core and forgotten here shows up
// there as the pair disagreeing.
const ROLES = [
    "table", "rowgroup", "row", "columnheader", "cell",
    "list", "listitem",
    "banner", "navigation", "search", "toolbar",
    "status", "alert",
    "heading", "button", "link",
];

test("every accessibility role becomes the role attribute", () => {
    const { rt, at } = mount(ROLES.map((role) => ({ Type: "Box", Props: {}, Style: { AccessibilityRole: role } })));

    ROLES.forEach((role, i) => {
        assert.equal(at(i).getAttribute("role"), role, `role ${role} did not reach the element`);
    });

    // Totality, as for the other three: a role dropped from the Style is a
    // role removed from the element, not one left standing.
    rt.GrMob.patch(
        JSON.stringify([{ Type: "update-style", TargetID: "root/0", Changes: {} }])
    );
    assert.equal(at(0).getAttribute("role"), null);
});

// aria-hidden prunes the subtree, so it wins over the role for the same reason
// it wins over the name: there is no element left in the tree for the role to
// describe.
test("aria-hidden wins over the role", () => {
    const { at } = mount([
        { Type: "Box", Props: {}, Style: { AccessibilityHidden: true, AccessibilityRole: "table" } },
    ]);
    assert.equal(at(0).getAttribute("aria-hidden"), "true");
    assert.equal(at(0).getAttribute("role"), null);
});

// Fields that had a StyleProp constructor in Go and no reader on any of the
// four targets. One CSS property each here.
test("the previously unread Style fields reach the element", () => {
    const { at } = mount([
        {
            Type: "Box", Props: {},
            Style: {
                MinWidth: "10px", MinHeight: "11px",
                MaxWidth: "12px", MaxHeight: "13px",
                Overflow: "hidden", WhiteSpace: "nowrap",
                Position: "absolute",
                Top: "1px", Right: "2px", Bottom: "3px", Left: "4px",
                ZIndex: 5,
                FlexWrap: "wrap", RowGap: 6, ColumnGap: 7,
                AlignSelf: "flex-end", FlexBasis: "50%", FlexShrink: 2,
                Animation: "bounce 2s infinite",
            },
        },
    ]);

    const s = at(0).style;
    assert.equal(s.minWidth, "10px");
    assert.equal(s.minHeight, "11px");
    assert.equal(s.maxWidth, "12px");
    assert.equal(s.maxHeight, "13px");
    assert.equal(s.overflow, "hidden");
    assert.equal(s.whiteSpace, "nowrap");
    assert.equal(s.position, "absolute");
    assert.equal(s.top, "1px");
    assert.equal(s.right, "2px");
    assert.equal(s.bottom, "3px");
    assert.equal(s.left, "4px");
    assert.equal(s.zIndex, "5");
    assert.equal(s.flexWrap, "wrap");
    assert.equal(s.rowGap, "6px");
    assert.equal(s.columnGap, "7px");
    assert.equal(s.alignSelf, "flex-end");
    assert.equal(s.flexBasis, "50%");
    assert.equal(s.flexShrink, "2");
    assert.equal(s.animation, "bounce 2s infinite");
});

// flex-wrap does not promote a non-container to a flex container: it means
// nothing until the box already is one, so promoting it for that alone would
// change the layout to no purpose.
test("flex-wrap does not create a flex container", () => {
    const { at } = mount([{ Type: "Text", Props: { content: "x" }, Style: { FlexWrap: "wrap" } }]);
    assert.equal(asRead(at(0).style.display), "");
});

// The axis gaps do promote, because `gap` IS `row-gap` plus `column-gap`: a
// node that sets one of them has asked for the same spacing Gap asks for, by
// another name, and needs the same flex container to get it. Every stack
// container (stackAxisFor) is flex already on both DOM targets, so the rule
// is only reachable on a node outside that table — a Text, as here.
test("an axis gap creates a flex container", () => {
    const { at } = mount([
        { Type: "Text", Props: { content: "x" }, Style: { RowGap: 4 } },
        { Type: "Text", Props: { content: "y" }, Style: { ColumnGap: 4 } },
    ]);
    assert.equal(at(0).style.display, "flex");
    assert.equal(at(0).style.rowGap, "4px");
    assert.equal(at(1).style.display, "flex");
    assert.equal(at(1).style.columnGap, "4px");
});

// core.Spacer(n) is n x n on both natives (Compose Spacer(Modifier.size),
// SwiftUI Color.clear.frame(width:height:)). Height alone made a Spacer inside
// a Row a zero-width box: n points of gap on device, nothing in the browser.
test("a Spacer is sized on both axes and refuses to shrink", () => {
    const { at } = mount([{ Type: "Spacer", Props: { size: 20 } }]);

    assert.equal(at(0).style.width, "20px");
    assert.equal(at(0).style.height, "20px");
    // Every container here is a flex container and a flex item shrinks by
    // default; a gap whose job is a fixed distance must not be what gives way.
    assert.equal(at(0).style.flexShrink, "0");
});

// The size lives in Props, so a change arrives as an update-props patch — and
// nothing on that path read the key, so a resized Spacer kept its first gap
// forever.
test("a Spacer resizes on the patch path", () => {
    const { rt, at } = mount([{ Type: "Spacer", Props: { size: 20 } }]);

    rt.GrMob.patch(
        JSON.stringify([{ Type: "update-props", TargetID: "root/0", Changes: { size: 40 } }])
    );

    assert.equal(at(0).style.width, "40px");
    assert.equal(at(0).style.height, "40px");
});

// The author's word beats the framework's, which is the rule everywhere else
// in this runtime and was not the rule here: the three declarations were
// written unconditionally after createElement, so a hand-assembled Spacer
// carrying a Width lost it to the size prop. core.Spacer(n) builds no Style,
// so this shape only arrives by hand — the same position core.ModalNode is in,
// and the Modal chassis already resolved it the other way.
test("a Spacer's own Style outranks its size prop", () => {
    const { at } = mount([{
        Type: "Spacer",
        Props: { size: 20 },
        Style: { Width: "80px", FlexShrink: 3 },
    }]);

    assert.equal(at(0).style.width, "80px");
    // Only the property the author named. The other two are still the
    // chassis's, which is what makes this a default rather than an all-or-
    // nothing switch.
    assert.equal(at(0).style.height, "20px");
    assert.equal(at(0).style.flexShrink, "3");
});

// styleFromGrMob is total — it assigns all three of these on every pass — so a
// chassis written once at creation is wiped by the first update-style patch
// that touches the node. That is the failure the Modal chassis comment warns
// about, and a Spacer had it: the size lives in Props, an update-style patch
// carries no props, and nothing put the gap back.
test("a Spacer keeps its gap across an update-style patch", () => {
    const { rt, at } = mount([{ Type: "Spacer", Props: { size: 20 } }]);

    rt.GrMob.patch(JSON.stringify([{
        Type: "update-style", TargetID: "root/0", Changes: { Background: "#ff0000" },
    }]));

    assert.equal(at(0).style.background, "#ff0000");
    assert.equal(at(0).style.width, "20px");
    assert.equal(at(0).style.height, "20px");
    assert.equal(at(0).style.flexShrink, "0");

    // And a patch that states one of the three still wins it, on the same
    // pass: the chassis fills what the style left empty rather than what it
    // disagrees with.
    rt.GrMob.patch(JSON.stringify([{
        Type: "update-style", TargetID: "root/0", Changes: { Height: "5px" },
    }]));
    assert.equal(at(0).style.height, "5px");
    assert.equal(at(0).style.width, "20px");
});

// --------------------------------------------------------------------------
// Toasts
// --------------------------------------------------------------------------

// A toast is host chrome, not app tree: it is built once with a default look
// and never reconciled or patched. styleFromGrMob is total by design — it
// returns "" for every unset property so an update-style patch clears what a
// live element no longer carries — and applying that total map straight onto a
// toast erased the defaults instead. A style setting one field wiped the rest
// of the look.
test("a styled toast keeps the defaults it does not override", () => {
    const rt = loadRuntime();

    rt.GrMob.showToast({ message: "saved", style: { Background: "#FF0000" } });
    // The first toast lands a beat after its layer; see the next test.
    rt.drainTimers(100);

    // The toast layer is appended to the body; the toast is its only child.
    const layer = rt.document.body.children[rt.document.body.children.length - 1];
    const toast = layer.children[0];

    assert.equal(toast.textContent, "saved");
    assert.equal(toast.style.background, "#FF0000");
    // Untouched by the style, and therefore still the default look.
    assert.equal(toast.style.padding, "10px 18px");
    assert.equal(toast.style.borderRadius, "8px");
    assert.equal(toast.style.boxShadow, "0 4px 12px rgba(0,0,0,0.25)");
    assert.equal(toast.style.maxWidth, "80vw");
});

// A toast is read out as it appears (N-179). The layer is a polite live
// region, and a screen reader announces a change to a region it already
// knows: one created in the same task as its first text is a node that
// arrived with the text in it, and the first toast went unsaid. So the
// first toast waits until the layer has been in the document a beat, and
// every later one lands at once. Not role="status": that role is atomic, and
// a second stacked toast would be read together with the first.
test("a toast lands in a live region that was in the document before it", () => {
    const rt = loadRuntime();

    rt.GrMob.showToast({ message: "Copied to clipboard" });
    const layer = rt.document.body.children[rt.document.body.children.length - 1];
    assert.equal(layer.getAttribute("aria-live"), "polite");
    assert.ok(!layer.getAttribute("role"), "a status role would read stacked toasts together");
    assert.equal(layer.children.length, 0, "the first toast landed with its region");

    rt.drainTimers(100);
    assert.equal(layer.children.length, 1);
    assert.equal(layer.children[0].textContent, "Copied to clipboard");

    // The region is known now, so the next toast needs no wait.
    rt.GrMob.showToast({ message: "Saved" });
    assert.equal(layer.children.length, 2);
    assert.equal(layer.children[1].textContent, "Saved");
});

// --------------------------------------------------------------------------
// Gap
// --------------------------------------------------------------------------

// core.Gap renders through row-gap and column-gap, never through the `gap`
// shorthand. In a real CSSOM `gap` IS row-gap plus column-gap, so the runtime
// writing the shorthand and then assigning the two longhands — which it does
// unconditionally, because styleFromGrMob is total and states "" for whatever
// the Style left unset — erased the gap it had just set. Every core.Gap() in
// every app rendered as no spacing at all on the web, while both natives and
// htmlout honored it.
//
// The bug was invisible here while dom.mjs's style was a plain object. It
// expands shorthands now (cssstyle.mjs), so the erasure itself would fail
// totality_test.mjs's sweep; this test keeps the narrower decision — one
// authority per property — by asserting the runtime never assigns `gap` at all.
// Reading `gap` back is a browser's answer composed from the two longhands.
test("Gap is written as the two axis longhands, not the gap shorthand", () => {
    const { at } = mount([{ Type: "Row", Style: { Gap: 8 } }]);

    assert.equal(at(0).style.rowGap, "8px");
    assert.equal(at(0).style.columnGap, "8px");
    assert.ok(!Object.keys(at(0).style).includes("gap"), "the runtime assigned the gap shorthand");
    assert.equal(at(0).style.gap, "8px");
});

test("an axis gap overrides the isotropic one on its own axis", () => {
    const { at } = mount([{ Type: "Row", Style: { Gap: 8, ColumnGap: 20 } }]);

    assert.equal(at(0).style.rowGap, "8px");
    assert.equal(at(0).style.columnGap, "20px");
});

test("an update-style patch that drops Gap clears both longhands", () => {
    // The totality rule: an update-style patch carries the whole new Style, so
    // a Gap the new Style no longer states has to be actively cleared or the
    // element keeps spacing Go has stopped asking for.
    const { rt, at } = mount([{ Type: "Row", Style: { Gap: 8 } }]);
    assert.equal(at(0).style.rowGap, "8px");

    rt.GrMob.patch(JSON.stringify([
        { Type: "update-style", TargetID: "root/0", Changes: { MinWidth: "10px" } },
    ]));

    assert.equal(at(0).style.rowGap, "");
    assert.equal(at(0).style.columnGap, "");
});
