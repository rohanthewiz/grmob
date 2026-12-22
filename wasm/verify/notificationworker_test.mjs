// Notifications on a browser that refuses `new Notification`, which is Chrome
// on Android (N-190). The page half is grmob-runtime.js and the other half is
// grmob-sw.js, two files that meet only in the messages between them, so both
// real files run here, wired together by a model of the browser between them.
//
// The model is of what the two depend on, and each part of it was seen on
// Chrome 153, Android 16, before it was written down here:
//
//   - the constructor throws, whatever the permission
//   - a registration whose scope covers no page still posts, and event.source
//     still names the page that asked
//   - register() resolves while a first worker is still installing
//   - one scope holds one worker

import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import vm from "node:vm";

import { loadRuntime } from "./load.mjs";

const WORKER = readFileSync(new URL("../grmob-sw.js", import.meta.url), "utf8");
const PAGE = "https://desk.test/app/index.html";
const SCOPE = "https://desk.test/app/grmob-notifications/";

// Lets every promise already in motion finish: the lines in both files are
// promise chains with no timers in them.
const settle = () => new Promise((resolve) => setImmediate(resolve));

// browser() models one browser: its registrations, its open tabs and the
// banners on screen, which outlive any page. page() opens a tab running the
// real runtime.
function browser({ missing = false } = {}) {
    const b = { registrations: new Map(), tabs: [], banners: [], fetched: [], opened: [], warnings: [] };

    function startWorker(reg) {
        const listeners = {};
        const self = {
            addEventListener: (type, fn) => { listeners[type] = fn; },
            registration: reg,
            clients: {
                get: async (id) => b.tabs.find((t) => t.client.id === id)?.client,
                matchAll: async () => b.tabs.map((t) => t.client),
                openWindow: async (url) => { b.opened.push(url); return b.page({ url }).client; },
            },
        };
        vm.runInContext(WORKER, vm.createContext({ self, Promise }), { filename: "grmob-sw.js" });
        return async (type, event) => {
            const waits = [];
            listeners[type]({ ...event, waitUntil: (p) => waits.push(p) });
            await Promise.all(waits);
        };
    }

    function newRegistration(scope, script) {
        const reg = {
            scope, script, active: null, updates: 0,
            update: async () => { reg.updates++; },
            // Slower than a lookup, so a cancel that does not wait its turn
            // finds nothing and fails the ordering test.
            showNotification: async (title, options) => {
                await settle();
                b.banners = b.banners.filter((n) => n.tag !== options.tag);
                const n = { title, ...options, close: () => { b.banners = b.banners.filter((x) => x !== n); } };
                b.banners.push(n);
            },
            getNotifications: async ({ tag }) => b.banners.filter((n) => n.tag === tag),
        };
        b.registrations.set(scope, reg);
        return reg;
    }
    b.newRegistration = newRegistration;

    b.page = ({ url = PAGE, id = `client-${b.tabs.length + 1}`, mount = true } = {}) => {
        const inbox = [];
        const tab = { taps: [], focused: 0 };
        tab.client = {
            id, url,
            focus: async () => { tab.focused++; return tab.client; },
            postMessage: (data) => inbox.forEach((fn) => fn({ data })),
        };
        const container = {
            addEventListener: (type, fn) => { if (type === "message") inbox.push(fn); },
            getRegistration: async (at) => [...b.registrations.values()]
                .filter((r) => at.startsWith(r.scope)).sort((x, y) => y.scope.length - x.scope.length)[0],
            register: async (script, { scope }) => {
                const known = b.registrations.get(scope);
                if (known && known.script === script) return known;
                b.fetched.push(script);
                if (missing) throw new TypeError("404");
                const reg = newRegistration(scope, script);
                const deliver = startWorker(reg);
                reg.deliver = deliver;
                const changed = [];
                const worker = { state: "installing", addEventListener: (_, fn) => changed.push(fn) };
                reg.installing = worker;
                setImmediate(() => {
                    reg.installing = null;
                    reg.active = { postMessage: (data) => deliver("message", { data, source: reg.from }) };
                    worker.state = "activated";
                    changed.forEach((fn) => fn());
                });
                return reg;
            },
        };
        // event.source is the sender. A registration is shared by every tab,
        // so the sending tab stamps itself on it as its message leaves.
        const stamp = (reg) => { if (reg) reg.from = tab.client; return reg; };
        for (const name of ["register", "getRegistration"]) {
            const real = container[name];
            container[name] = async (...args) => stamp(await real(...args));
        }
        const live = loadRuntime({ navigator: { serviceWorker: container } });
        tab.rt = live;
        live.document.baseURI = url;
        live.sandbox.URL = URL;
        live.sandbox.console = { ...console, warn: (...args) => b.warnings.push(args.join(" ")) };
        live.sandbox.Notification = class {
            static permission = "granted";
            constructor() { throw new TypeError("Illegal constructor. Use ServiceWorkerRegistration.showNotification() instead."); }
        };
        tab.start = () => {
            live.window.GrMobWASM = { HostEvent: (name, json) => tab.taps.push([name, JSON.parse(json).id]) };
            live.GrMob.mount(JSON.stringify({ Type: "Text", Props: { text: "hi" } }));
        };
        tab.post = (id, extra = {}) => live.GrMob.notifications.handle({ command: "post", id, title: "T", body: "B", ...extra });
        tab.cancel = (id) => live.GrMob.notifications.handle({ command: "cancel", id });
        b.tabs.push(tab);
        if (mount) tab.start();
        return tab;
    };
    b.close = (tab) => { b.tabs = b.tabs.filter((t) => t !== tab); };
    b.tap = async (tag) => {
        const banner = b.banners.find((n) => n.tag === tag);
        await b.registrations.get(SCOPE).deliver("notificationclick", { notification: banner });
        await settle();
    };
    b.idle = async () => { for (let i = 0; i < 12; i++) await settle(); };
    return b;
}

test("a refused constructor posts through the worker instead", async () => {
    const b = browser();
    const tab = b.page();
    tab.post("w1:p3");
    await b.idle();
    assert.deepEqual(b.banners.map((n) => [n.title, n.body, n.tag, n.renotify]), [["T", "B", "w1:p3", true]]);
    assert.deepEqual([...b.registrations.keys()], [SCOPE], "the worker's scope must cover no page");
    assert.deepEqual(b.fetched, ["https://desk.test/app/grmob-sw.js"]);
    assert.deepEqual(b.warnings, []);
});

test("a browser with the constructor never fetches the worker", async () => {
    const b = browser();
    const tab = b.page();
    const shown = [];
    tab.rt.sandbox.Notification = class {
        static permission = "granted";
        constructor(title) { shown.push(title); }
        close() {}
    };
    tab.post("a");
    tab.cancel("a");
    tab.cancel("never-posted");
    await b.idle();
    assert.deepEqual(shown, ["T"]);
    assert.deepEqual(b.fetched, []);
});

test("posts and cancels take effect in the order they were made", async () => {
    const b = browser();
    const tab = b.page();
    tab.post("a");
    tab.cancel("a"); // the worker is still installing
    tab.post("b");
    tab.cancel("b");
    tab.post("b", { title: "again" });
    await b.idle();
    assert.deepEqual(b.banners.map((n) => [n.tag, n.title]), [["b", "again"]]);
});

test("a cancel takes down a banner an earlier page load posted", async () => {
    const b = browser();
    const before = b.page();
    before.post("old");
    await b.idle();
    b.close(before);
    b.page({ id: "reloaded" }).cancel("old");
    await b.idle();
    assert.deepEqual(b.banners, []);
});

test("a cancel leaves the app's own worker alone", async () => {
    const b = browser();
    const own = b.newRegistration("https://desk.test/app/", "https://desk.test/app/theirs.js");
    const heard = [];
    own.active = { postMessage: (data) => heard.push(data) };
    b.page().cancel("x");
    await b.idle();
    assert.deepEqual(heard, []);
});

test("a tap goes to the tab that posted, not the other one", async () => {
    const b = browser();
    const other = b.page();
    const poster = b.page();
    poster.post("mine");
    await b.idle();
    await b.tap("mine");
    assert.deepEqual(poster.taps, [["notification_tap", "mine"]]);
    assert.equal(poster.focused, 1);
    assert.deepEqual([other.taps, other.focused, b.opened, b.banners], [[], 0, [], []]);
});

test("a tap after a reload finds the page at the same address", async () => {
    const b = browser();
    const before = b.page({ url: PAGE + "?a=1#x" });
    before.post("p");
    await b.idle();
    b.close(before);
    const after = b.page({ url: PAGE, id: "reloaded" });
    await b.tap("p");
    assert.deepEqual([after.taps, b.opened], [[["notification_tap", "p"]], []]);
});

test("a tap with the page closed opens it, and waits for the app to mount", async () => {
    const b = browser();
    const before = b.page();
    before.post("p");
    await b.idle();
    b.close(before);
    // The reopened page gets the message before Go is there to hear it.
    const real = b.page;
    b.page = (options) => real({ ...options, mount: false });
    await b.tap("p");
    assert.deepEqual(b.opened, [PAGE]);
    const [reopened] = b.tabs;
    assert.deepEqual(reopened.taps, []);
    reopened.start();
    assert.deepEqual(reopened.taps, [["notification_tap", "p"]]);
});

test("a worker the browser already has is checked for a new version once a load", async () => {
    const b = browser();
    b.page().post("a");
    await b.idle();
    const reg = b.registrations.get(SCOPE);
    assert.equal(reg.updates, 0, "a worker just fetched needs no check");
    const tab = b.page();
    tab.post("b");
    tab.post("c");
    await b.idle();
    assert.equal(reg.updates, 1);
});

test("a missing worker file is a warning that names it, and later posts still try", async () => {
    const b = browser({ missing: true });
    const tab = b.page();
    tab.post("a");
    await b.idle();
    assert.equal(b.warnings.length, 1);
    assert.match(b.warnings[0], /https:\/\/desk\.test\/app\/grmob-sw\.js did not start/);
    tab.post("b");
    await b.idle();
    assert.equal(b.fetched.length, 2);
});

test("a page where reading navigator.serviceWorker throws still loads", () => {
    const navigator = { get serviceWorker() { throw new Error("sandboxed"); } };
    const rt = loadRuntime({ navigator });
    rt.GrMob.notifications.handle({ command: "cancel", id: "x" });
});
