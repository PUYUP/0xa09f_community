/**
 * Uploads from an open page: straight to the store, with progress. Without a
 * connection a file waits and goes on by itself when there is one again, for
 * as long as the page is open (leaving it asks first). Photos of a logbook
 * entry or a quick log survive closing the page too: see lib/outbox.
 */
export const NO_CONNECTION = 'No connection. Please try again when you are back online.';

export type Target = { url: string; headers: Record<string, string>; key: string };
/** What a page shows of a file on its way. */
export type Sending = { progress: number; waiting?: boolean };
type Ask = { url: string; body: Record<string, unknown> };

/** PUT with progress: fetch() cannot report it. */
export function putWithProgress(up: Pick<Target, 'url' | 'headers'>, data: Blob, onprogress: (percent: number) => void): Promise<number> {
	return new Promise((resolve, reject) => {
		const xhr = new XMLHttpRequest();
		xhr.open('PUT', up.url);
		for (const [k, v] of Object.entries(up.headers)) xhr.setRequestHeader(k, v);
		xhr.upload.onprogress = (e) => e.lengthComputable && onprogress(Math.round((e.loaded / e.total) * 100));
		xhr.onload = () => resolve(xhr.status);
		xhr.onerror = () => reject(new Lost());
		xhr.send(data);
	});
}

/** fetch() that answers "no connection" like any other refusal, instead of throwing. */
export const fetchOr = (url: string, init?: RequestInit): Promise<Response> =>
	fetch(url, init).catch(() => new Response(JSON.stringify({ message: NO_CONNECTION }), { status: 503, headers: { 'content-type': 'application/json', 'x-a09f-lost': '1' } }));
/** That answer: nothing came back. */
export const noAnswer = (res: Response) => res.headers.has('x-a09f-lost');

/** No answer: it may or may not have arrived. */
class Lost extends Error {}
class Refused extends Error {}

async function post<T>(a: Ask): Promise<T> {
	const res = await fetch(a.url, { method: 'POST', headers: { 'content-type': 'application/json', 'x-a09f-upload': '1' }, body: JSON.stringify(a.body) }).catch(() => {
		throw new Lost();
	});
	const d = (await res.json().catch(() => ({}))) as T & { message?: string };
	if (!res.ok) throw new Refused(d.message ?? 'The upload failed. Please try again.');
	return d;
}

let open = 0; // files on their way in this page
const stay = (e: BeforeUnloadEvent) => e.preventDefault();

/** Until the connection is back, or a while: "online" does not come on every network. */
const aWhile = (ms: number) =>
	new Promise<void>((go) => {
		const done = () => {
			clearTimeout(t);
			window.removeEventListener('online', done);
			go();
		};
		const t = setTimeout(done, ms);
		window.addEventListener('online', done);
	});

/**
 * Send one file. `ask` gives its address in the store; `take` has the server
 * take it from there (when it is not sent along with a form). Throws what the
 * server had against it, in words for the page.
 */
export async function sendFile<T = unknown>(
	f: Blob,
	item: Sending,
	o: {
		ask: Ask;
		take?: (key: string) => Ask;
		/** its answer got lost: is the file there? */
		taken?: () => Promise<boolean>;
		/** taken off by its owner: no more tries */
		stop?: () => boolean;
	}
): Promise<{ key: string; answer?: T }> {
	let key = '';
	let lost = false; // the answer of `take`
	let busy = 0;
	if (!open++) window.addEventListener('beforeunload', stay);
	try {
		for (let tries = 0; ; tries++) {
			try {
				if (!key) {
					const up = await post<Target>(o.ask);
					item.waiting = false;
					const status = await putWithProgress(up, f, (p) => (item.progress = Math.round(p * (o.take ? 0.95 : 1))));
					if (status >= 500 && ++busy < 3) continue;
					if (status >= 300) throw new Refused('The upload was refused. Please try again.');
					key = up.key;
				}
				if (!o.take) return { key };
				item.progress = 97;
				const answer = await post<T>(o.take(key)).catch((e) => {
					if (e instanceof Lost) lost = true;
					throw e;
				});
				return { key, answer };
			} catch (e) {
				if (e instanceof Refused && lost) {
					// Taken the time before, or cut off halfway: then from the start.
					lost = false;
					if (await o.taken?.()) return { key };
					key = '';
					continue;
				}
				if (!(e instanceof Lost) || o.stop?.()) throw e;
				item.waiting = true;
				item.progress = 0;
				await aWhile(Math.min(60, 3 * 2 ** tries) * 1000);
				if (o.stop?.()) throw e;
			}
		}
	} finally {
		item.waiting = false;
		if (!--open) window.removeEventListener('beforeunload', stay);
	}
}
