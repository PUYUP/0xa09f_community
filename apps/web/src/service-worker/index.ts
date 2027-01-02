/**
 * The service worker, for who is logged in (registered by the root layout):
 *  - keeps the page for when there is no connection (/offline), with its
 *    scripts and styles, and nothing else: every other page comes from the
 *    network as always. Asked for without cookies, so nothing of anyone is in it;
 *  - shows it in place of a page that cannot be reached;
 *  - sends what waits in the outbox when the connection is back and no page
 *    is open (Background Sync, where the browser has it).
 */
import { version } from '$app/env';
import { self } from '$app/service-worker';
import { sendInBackground } from '#lib/outbox/send.js';

const CACHE = `a09f-offline-${version}`;
const PAGE = '/offline';

async function keepOfflinePage() {
	const res = await fetch(PAGE, { credentials: 'omit', cache: 'reload' });
	if (!res.ok) throw new Error(`The page for when there is no connection: ${res.status}`);
	// What it is made of is named in the page and in its Link header.
	const text = `${await res.clone().text()} ${res.headers.get('link') ?? ''}`;
	const files = new Set([...text.matchAll(/_app\/immutable\/[\w./-]+\.(?:js|css|svg|png|woff2)/g)].map((m) => `/${m[0]}`));
	const cache = await caches.open(CACHE);
	await cache.addAll([...files]);
	await cache.put(PAGE, res);
}

self.addEventListener('install', (event) => {
	event.waitUntil(keepOfflinePage().then(() => self.skipWaiting()));
});

self.addEventListener('activate', (event) => {
	event.waitUntil(
		(async () => {
			for (const name of await caches.keys()) if (name.startsWith('a09f-offline-') && name !== CACHE) await caches.delete(name);
			await self.registration.navigationPreload?.enable(); // no wait for this worker to start
			await self.clients.claim();
		})()
	);
});

const kept = async (what: RequestInfo) => (await caches.open(CACHE)).match(what, { ignoreSearch: true, ignoreVary: true });

async function pageOf(event: FetchEvent, url: URL): Promise<Response> {
	try {
		return ((await event.preloadResponse) as Response | undefined) ?? (await fetch(event.request));
	} catch (e) {
		const offline = await kept(PAGE);
		if (!offline) throw e;
		// Its own address (its files are found from there), and the way back.
		if (url.pathname === PAGE) return offline;
		return Response.redirect(`${PAGE}?from=${encodeURIComponent(url.pathname + url.search)}`, 302);
	}
}

self.addEventListener('fetch', (event) => {
	const { request } = event;
	const url = new URL(request.url);
	if (request.method !== 'GET' || url.origin !== self.location.origin) return;
	if (request.mode === 'navigate') event.respondWith(pageOf(event, url));
	else if (url.pathname.startsWith('/_app/immutable/')) event.respondWith(kept(request).then((r) => r ?? fetch(request)));
});

type SyncEvent = ExtendableEvent & { tag: string }; // not in TypeScript's library: not every browser has it
self.addEventListener('sync' as 'message', (e) => {
	const event = e as unknown as SyncEvent;
	if (event.tag !== 'a09f-outbox') return;
	// A rejection makes the browser try again later.
	const channel = new BroadcastChannel('a09f-outbox');
	event.waitUntil(
		sendInBackground({
			sent: (p, note) => channel.postMessage({ sent: p, note }),
			changed: () => channel.postMessage({})
		}).finally(() => channel.close())
	);
});
