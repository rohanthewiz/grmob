// A minimal DOM for the WASM runtime harness.
//
// The runtime touches 27 distinct DOM members in total (createElement,
// createDocumentFragment, querySelector, activeElement, dataset, style,
// textContent, value, placeholder, src, disabled, checked, rows, children,
// parentNode, setAttribute, removeAttribute, appendChild, insertBefore,
// replaceWith, remove, addEventListener, focus, blur, tagName, innerHTML,
// getElementById), plus document.head for core.Spin's one stylesheet,
// isConnected for the runtime's teardown, and contains and nextSibling for
// move-children. That is
// small enough to
// implement rather than approximate, which is why this file exists instead of
// a jsdom dependency — the same trade ios/verify makes with its hand-written
// Swift harness.
//
// # What this is and is not
//
// It is a faithful model of the *bookkeeping* the runtime depends on:
// attribute storage, the dataset name mapping, parent/child links, listener
// registration and dispatch, and which element holds focus. Those are the
// things a patch can get wrong.
//
// It is not a browser. There is no layout, no CSS cascade, no real keyboard
// and no event bubbling — the runtime attaches every listener directly to the
// element that owns the prop (see mapEventName's note on focus and blur), so
// bubbling is not part of the contract under test. Anything that depends on
// real rendering — whether enterkeyhint actually relabels a soft keyboard,
// whether focus() opens it — is out of reach here.
//
// Three claims that used to be out of reach *and* load-bearing are not any
// more, and they were the keyboard's: that tabindex="-1" takes a <button> out
// of the tab order, that a disabled control refuses focus, and that
// preventDefault on ArrowDown stops the page scrolling. Each is a claim about
// what a browser does — here, `tabindex` is a string nobody reads, `focus()`
// is an assignment, and `defaultPrevented` is a flag this file sets itself —
// so widening the shim could only ever have restated them. browser.mjs drives
// a real headless Chrome instead. This file is not the place to grow toward
// that; where a fact needs a browser, it needs a browser.
//
// Where a behavior is deliberately simplified, the comment says so, because a
// shim that quietly lies is worse than no shim at all.

import { makeStyle } from "./cssstyle.mjs";

// dataset property name <-> attribute name, the standard's mapping:
// `nodeType` <-> `data-node-type`. Implemented rather than faked because the
// runtime both writes dataset properties (el.dataset.focusEpoch) and reads
// attributes elsewhere, and a shim that kept them in separate stores would
// hide a real collision.
function datasetToAttr(name) {
    return "data-" + name.replace(/[A-Z]/g, (c) => "-" + c.toLowerCase());
}

function attrToDataset(attr) {
    return attr
        .slice("data-".length)
        .replace(/-([a-z])/g, (_, c) => c.toUpperCase());
}

// makeDataset returns an attribute-backed dataset object. A Proxy rather than
// a plain object so that every read and write goes through the element's
// attribute map — which is what makes `el.dataset.nodeType = "Row"` and
// `el.getAttribute("data-node-type")` two views of one fact, as in a browser.
//
// Values are stringified on write, as the DOM does: the runtime stores an
// integer epoch and compares it back with String() on both sides precisely
// because of this, and a shim that preserved the number would make that
// comparison pass for the wrong reason.
function makeDataset(el) {
    return new Proxy(
        {},
        {
            get(_, name) {
                if (typeof name !== "string") return undefined;
                const v = el.attributes.get(datasetToAttr(name));
                return v === undefined ? undefined : v;
            },
            set(_, name, value) {
                el.attributes.set(datasetToAttr(name), String(value));
                return true;
            },
            has(_, name) {
                return el.attributes.has(datasetToAttr(name));
            },
            deleteProperty(_, name) {
                el.attributes.delete(datasetToAttr(name));
                return true;
            },
            ownKeys() {
                return [...el.attributes.keys()]
                    .filter((a) => a.startsWith("data-"))
                    .map(attrToDataset);
            },
            getOwnPropertyDescriptor() {
                return { enumerable: true, configurable: true };
            },
        }
    );
}

class Element {
    // Whether the element is in its document: its parent chain ends at the
    // document's body or head, as a browser's ends at the document. The
    // runtime asks it of a list it is about to scroll, a map it is about to
    // build, and every element holding something outside the DOM after a
    // batch (disposeDetached). It used to be undefined here, which the map's
    // `=== false` test read as "connected" and which every plain truthiness
    // test would read as "removed".
    get isConnected() {
        let n = this;
        while (n.parentNode) n = n.parentNode;
        const doc = this.ownerDocument;
        return !!doc && (n === doc.body || n === doc.head);
    }

    constructor(doc, tag) {
        this.ownerDocument = doc;
        this.tagName = tag.toUpperCase();
        this.attributes = new Map();
        this.children = [];
        this.parentNode = null;
        this.listeners = new Map();
        // style expands CSS shorthands into their longhands, as a real
        // CSSStyleDeclaration does. It was a plain object, which is faithful
        // for independent properties and blind to the one relationship
        // styleFromGrMob's totality can break: assigning `gap` and then
        // clearing row-gap and column-gap erases the gap in a browser and
        // did nothing here. See cssstyle.mjs for the model and its limits.
        this.style = makeStyle();
        this.textContent = "";
        // The form-control properties the runtime sets directly rather than
        // as attributes, exactly as a browser distinguishes them. `value` in
        // particular is a *property* — the runtime's echo bookkeeping depends
        // on reading back what it wrote, not on an attribute.
        this.value = undefined;
        this.placeholder = undefined;
        this.src = undefined;
        this.disabled = false;
        // A checkbox's live state and a textarea's height. Both start
        // undefined rather than at a browser default (false, 2) for the same
        // reason value does: an element the runtime never wrote to must be
        // distinguishable from one it wrote a default into, which is exactly
        // what the conformance replay compares.
        this.checked = undefined;
        this.rows = undefined;
        this.dataset = makeDataset(this);
    }

    setAttribute(name, value) {
        this.attributes.set(name, String(value));
    }

    getAttribute(name) {
        const v = this.attributes.get(name);
        return v === undefined ? null : v;
    }

    hasAttribute(name) {
        return this.attributes.has(name);
    }

    removeAttribute(name) {
        this.attributes.delete(name);
    }

    appendChild(child) {
        // textContent here is a stored string, not the live concatenation of
        // descendant text a browser computes. The runtime only ever sets it
        // on leaf types (Text's content, Button's label), so the two agree —
        // and this guard is what keeps that true: the moment the runtime puts
        // children under a node it has given text to, the simplification has
        // become a lie and says so, rather than quietly diverging.
        if (this.textContent !== "") {
            throw new Error(
                `harness DOM: appendChild onto <${this.tagName.toLowerCase()}> which already has textContent`
            );
        }
        // A fragment is spliced, not inserted. This is the one place the DOM's
        // appendChild does something other than "put this node here", and it
        // is the whole reason richTextToDOM builds into one: the fragment's
        // CHILDREN move and the fragment itself is left empty and unparented.
        // Modelled rather than approximated, because a harness that appended
        // the fragment as if it were an element would put a node in the tree
        // that no browser ever shows and every shape assertion below would be
        // describing a document the browser does not have.
        if (child instanceof DocumentFragment) {
            const moved = child.children;
            child.children = [];
            for (const c of moved) {
                c.parentNode = this;
                this.children.push(c);
            }
            return child;
        }
        if (child.parentNode) child.parentNode.removeChild(child);
        child.parentNode = this;
        this.children.push(child);
        return child;
    }

    // insertBefore(child, ref): ref null appends, exactly as the DOM does.
    //
    // Modelled rather than approximated with appendChild because both callers
    // depend on the position: the "add" patch fills the slot a path names, and
    // a TabView's bar has to land ahead of its pages or every chrome offset
    // downstream of it is wrong.
    insertBefore(child, ref) {
        if (child.parentNode) child.parentNode.removeChild(child);
        child.parentNode = this;
        const at = ref ? this.children.indexOf(ref) : -1;
        if (at < 0) {
            this.children.push(child);
        } else {
            this.children.splice(at, 0, child);
        }
        return child;
    }

    removeChild(child) {
        const i = this.children.indexOf(child);
        if (i >= 0) this.children.splice(i, 1);
        child.parentNode = null;
        // A browser takes focus away from an element leaving the document,
        // and from one whose ancestor is leaving it, which includes the first
        // half of a move by insertBefore or appendChild. move-children keeps
        // a moved element's focus by putting it back (or by moveBefore, which
        // this shim deliberately lacks, as some browsers do), so the loss has
        // to happen here for that to be tested.
        const active = this.ownerDocument && this.ownerDocument.activeElement;
        if (active && child.contains(active)) {
            this.ownerDocument.activeElement = null;
        }
        return child;
    }

    // Whether other is this element or under it.
    contains(other) {
        for (let n = other; n; n = n.parentNode) {
            if (n === this) return true;
        }
        return false;
    }

    // The next element under the same parent, or null. A browser's
    // nextSibling can be a text node; the runtime's containers hold elements
    // only, so the two agree on every tree it builds.
    get nextSibling() {
        if (!this.parentNode) return null;
        const i = this.parentNode.children.indexOf(this);
        return this.parentNode.children[i + 1] || null;
    }

    replaceWith(next) {
        const parent = this.parentNode;
        if (!parent) return;
        const i = parent.children.indexOf(this);
        // Detach the incoming node from wherever it was first, so a replace
        // can never leave one element in two child lists.
        if (next.parentNode) next.parentNode.removeChild(next);
        parent.children[i] = next;
        next.parentNode = parent;
        this.parentNode = null;
        // Focus does not survive the element that held it, which is what the
        // browser does and what makes a "blur" command after a replace a
        // no-op rather than a crash.
        if (this.ownerDocument.activeElement === this) {
            this.ownerDocument.activeElement = null;
        }
    }

    remove() {
        if (this.parentNode) this.parentNode.removeChild(this);
        if (this.ownerDocument.activeElement === this) {
            this.ownerDocument.activeElement = null;
        }
    }

    set innerHTML(v) {
        // The runtime only ever assigns "" (mount clearing its root), so this
        // is the clear, not a parser. Anything else is a harness bug and says
        // so rather than silently doing nothing.
        if (v !== "") throw new Error("harness DOM: innerHTML only supports \"\"");
        for (const c of this.children) c.parentNode = null;
        this.children = [];
    }

    addEventListener(type, fn) {
        if (!this.listeners.has(type)) this.listeners.set(type, []);
        this.listeners.get(type).push(fn);
    }

    // dispatch delivers an event to this element's own listeners only.
    //
    // No bubbling and no capture: the runtime attaches every listener to the
    // element that owns the prop, and says so where it wires focus and blur
    // (the two DOM events that do not bubble). A future move to delegated
    // listeners would break here, loudly, which is the right outcome.
    dispatch(type, init = {}) {
        const event = {
            type,
            target: this,
            currentTarget: this,
            defaultPrevented: false,
            preventDefault() {
                this.defaultPrevented = true;
            },
            ...init,
        };
        for (const fn of this.listeners.get(type) || []) fn(event);
        return event;
    }

    focus() {
        this.ownerDocument.activeElement = this;
    }

    blur() {
        if (this.ownerDocument.activeElement === this) {
            this.ownerDocument.activeElement = null;
        }
    }

    // The two helpers the tests use, not part of the DOM the runtime sees.

    // find walks the subtree for the first element satisfying pred.
    find(pred) {
        if (pred(this)) return this;
        for (const c of this.children) {
            const hit = c.find(pred);
            if (hit) return hit;
        }
        return null;
    }

    // findAll collects every element in the subtree satisfying pred, in
    // document order.
    findAll(pred, out = []) {
        if (pred(this)) out.push(this);
        for (const c of this.children) c.findAll(pred, out);
        return out;
    }
}

// A DocumentFragment: a parentless container whose children move out of it
// when it is appended somewhere.
//
// It is an Element with no tagName rather than a class of its own, so that the
// code building into it — richTextToDOM, which appends block elements and list
// containers exactly as it would to the editor — needs no branch for which
// kind of node it is holding. What makes it a fragment is Element.appendChild
// recognising the type, and nothing else here behaves differently.
//
// The nodeName is what a browser reports and is here only so that a harness
// bug that DID leave one in the tree names itself in an assertion rather than
// printing an empty tag.
class DocumentFragment extends Element {
    constructor(doc) {
        super(doc, "#document-fragment");
        this.tagName = "#document-fragment";
    }
}

class Document {
    constructor() {
        this.activeElement = null;
        this.body = new Element(this, "body");
        // The runtime appends a <style> here per rule, the first time a node
        // declares core.Spin or core.Transition (ensureRule). Detached from body on purpose, as
        // a real head is: querySelector walks body, so the stylesheet can
        // never be mistaken for a rendered node.
        this.head = new Element(this, "head");
        this.byId = new Map();
    }

    createElement(tag) {
        return new Element(this, tag);
    }

    // core.Canvas's <svg> and <path>. A browser keeps an SVG element's
    // tagName in its own case ("svg", not "SVG"), which is modelled because a
    // runtime check like FORM_CONTROLS.has(el.tagName.toLowerCase()) must see
    // the same string it would in a browser.
    createElementNS(ns, tag) {
        const el = new Element(this, tag);
        el.tagName = tag;
        el.namespaceURI = ns;
        return el;
    }

    createDocumentFragment() {
        return new DocumentFragment(this);
    }

    // A mount point the harness registers by hand; the runtime only ever
    // looks up the one id it was given.
    getElementById(id) {
        return this.byId.get(id) || null;
    }

    // The one selector shape the runtime uses: [data-node-path="root/1/0"].
    // Parsed rather than pattern-matched loosely, so a runtime that started
    // emitting a different selector fails here instead of matching nothing
    // and silently skipping every patch.
    querySelector(selector) {
        const m = /^\[([a-zA-Z-]+)="(.*)"\]$/.exec(selector);
        if (!m) {
            throw new Error(`harness DOM: unsupported selector ${selector}`);
        }
        const [, attr, value] = m;
        return this.body.find((el) => el.getAttribute(attr) === value);
    }
}

// newDOM returns a document, a window and a drainable animation-frame queue.
//
// requestAnimationFrame is a queue rather than a timer on purpose: the
// runtime defers focus() and blur() by one frame (the initial tree is built
// detached, and focus() on a node outside the document is a silent no-op), so
// a test has to be able to say "now the frame happened" and observe the
// difference. An automatic timer would make that a race.
export function newDOM() {
    const document = new Document();
    const frames = [];
    // Window-level event listeners, by type. The document has had its own
    // since the lifecycle work; the window needs them for the sensor events,
    // which are dispatched at the window and nowhere else
    // (deviceorientationabsolute has no element to target).
    const windowListeners = new Map();
    const window = {
        // Filled in by the harness or a test; the runtime calls it to reach
        // "Go". Left undefined here so an unexpected dispatch is a loud
        // TypeError rather than a silently swallowed event.
        GoInvokeCallback: undefined,
        addEventListener(type, fn) {
            if (!windowListeners.has(type)) windowListeners.set(type, []);
            windowListeners.get(type).push(fn);
        },
        removeEventListener(type, fn) {
            const list = windowListeners.get(type);
            if (!list) return;
            const i = list.indexOf(fn);
            if (i >= 0) list.splice(i, 1);
        },
    };
    window.document = document;

    return {
        document,
        window,
        // fireWindowEvent delivers one event to every listener registered for
        // type, and answers how many ran — zero being the interesting case,
        // since it means the runtime never attached (or has detached).
        fireWindowEvent(type, event) {
            const list = windowListeners.get(type) || [];
            for (const fn of [...list]) fn(event);
            return list.length;
        },
        windowListenerCount: (type) => (windowListeners.get(type) || []).length,
        requestAnimationFrame(fn) {
            frames.push(fn);
            return frames.length;
        },
        // drainFrames runs everything queued, including anything queued by a
        // callback while draining, and returns how many ran.
        drainFrames() {
            let ran = 0;
            while (frames.length) {
                const batch = frames.splice(0, frames.length);
                for (const fn of batch) {
                    fn(performance.now());
                    ran++;
                }
            }
            return ran;
        },
        pendingFrames: () => frames.length,
    };
}

export { Element, Document };
