// grmob-sw.js: the service worker that posts notifications where a page may
// not (N-190).
//
// Chrome on Android refuses `new Notification(...)` with a TypeError and
// names the one way it allows instead: showNotification on a service worker's
// registration. The runtime (grmob-runtime.js, "notifications") tries the
// constructor first and starts this worker only when that throws, so a
// desktop browser never fetches this file.
//
//	page                                     this worker
//	────                                     ───────────
//	new Notification(…) throws
//	register("grmob-sw.js") ───────────────▶ installs, activates
//	postMessage {command: "post", …} ──────▶ showNotification, tag = the id
//	postMessage {command: "cancel", id} ───▶ close every banner with that tag
//	                                               │ the user taps one
//	{event: "notification_tap", id} ◀─────── focus the page that posted it,
//	   └──▶ GrMobWASM.HostEvent              or open it again if it is gone
//
// It must be served from the page's origin, beside grmob-runtime.js. A
// deployment without it is silent on Android and logs a console warning there.
//
// # What it deliberately does not do
//
// It has no fetch handler, and the runtime registers it under a scope that
// covers no page (see workerScope there). So it caches nothing, never sits
// between a page and its files, and leaves the page's own scope free for a
// worker the app may have, since a scope holds only one.
//
// It is not server push either. It posts what a running page asks it to; when
// the page is gone or frozen, nothing asks.

// One operation at a time, in the order the page sent them. showNotification
// and getNotifications are both asynchronous, so a cancel handled beside the
// post it follows could look for the banner before it was up and leave it
// there for good.
//
// A variable is enough to hold the line even though a browser stops an idle
// worker and forgets its memory: waitUntil keeps it alive while anything is
// queued, so the line is always empty when it is lost.
let line = Promise.resolve();
function enqueue(work) {
    // A refusal (the permission was revoked a moment ago) is dropped, as
    // every host drops a post it cannot draw, and must not break the line.
    line = line.then(work).catch(() => {});
    return line;
}

self.addEventListener("message", (event) => {
    const data = event.data || {};
    const id = data["id"];
    if (!id) return;
    if (data["command"] === "post") {
        const from = event.source; // the page's Client, controlled or not
        event.waitUntil(enqueue(() => self.registration.showNotification(data["title"] || "", {
            body: data["body"] || "",
            tag: id,
            // Without this a banner replacing one with the same tag arrives
            // silently. A second post under an id is news, and both natives
            // and the constructor path alert for it.
            renotify: true,
            // Everything the tap needs, kept on the banner itself: it may
            // outlive this worker's memory, the page and the browser process.
            data: { id, client: from ? from.id : "", url: from ? from.url : "" },
        })));
    } else if (data["command"] === "cancel") {
        event.waitUntil(enqueue(async () => {
            for (const n of await self.registration.getNotifications({ tag: id })) n.close();
        }));
    }
});

self.addEventListener("notificationclick", (event) => {
    event.notification.close();
    const from = event.notification.data || {};
    if (!from.id) return;
    event.waitUntil(bringForward(from).then((client) => {
        // A page opened just now has not loaded its listener yet; the browser
        // holds the message until its document is parsed, and the runtime
        // holds it from there until the app has mounted.
        if (client) client.postMessage({ "event": "notification_tap", "id": from.id });
    }));
});

// bringForward puts the page a banner belongs to on screen and returns its
// client:
//
//	the tab that posted it is open       → focus it
//	it was reloaded (a new client id)    → focus the tab at the same address
//	it was closed, or Chrome was killed  → open the address again
//
// The id comes first because two tabs may run the same app with different
// state, and only one of them knows what it posted. Among tabs at one address
// matchAll lists the most recently focused first, the best guess left.
async function bringForward(from) {
    let client = from.client ? await self.clients.get(from.client) : null;
    if (!client) {
        const page = (url) => url.split(/[?#]/)[0];
        const open = await self.clients.matchAll({ type: "window", includeUncontrolled: true });
        client = open.find((c) => page(c.url) === page(from.url));
    }
    if (!client) return self.clients.openWindow(from.url);
    // focus() rejects when the browser no longer counts this as the user's
    // tap. The page is still there to be told which banner it was.
    return client.focus().catch(() => client);
}
