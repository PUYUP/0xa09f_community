/**
 * Sending what waits in the outbox (store.ts): from an open page, or from the
 * service worker when a page is not open any more. Each thing has an id the
 * server keeps once, so it can be sent again whenever an answer got lost.
 * One sender at a time on a device (a lock), the oldest first.
 */
import type { DraftNote } from '#lib/server/api.js';
import { localDay } from '#lib/receipts.js';
import { changeLog, changePhoto, dropLog, dropPhoto, logs, photos, picture, type Place, type WaitingLog, type WaitingPhoto } from './store.js';

/** No connection, the server is busy, or nobody is logged in: all of it waits. */
export class Later extends Error {
	constructor(public why: 'connection' | 'server' | 'login') {
		super(why);
	}
}
/** The server does not want this one: its owner has to decide. */
class Refused extends Error {
	constructor(
		message: string,
		public status: number
	) {
		super(message);
	}
}

export type Presigned = { url: string; headers: Record<string, string>; key: string };
export type Put = (up: Presigned, data: Blob, id: string) => Promise<number>;

export type Hooks = {
	/** sends the picture, and answers with the status (with progress, in a page) */
	put?: Put;
	/** kept by the server: the note it became; none: it was posted or removed since */
	sent?: (p: WaitingPhoto, note?: DraftNote) => void;
	/** a quick log written here is on the server */
	logSent?: (l: WaitingLog, place: Place) => void;
	/** something about what waits is different now */
	changed?: () => void;
	/** not this one yet: its caption is being written */
	busy?: (id: string) => boolean;
};

const HEADERS = { 'content-type': 'application/json', 'x-a09f-draft': '1', 'x-a09f-upload': '1' };

async function call<T>(method: string, url: string, body?: unknown): Promise<T> {
	let res: Response;
	try {
		res = await fetch(url, { method, headers: HEADERS, body: body === undefined ? undefined : JSON.stringify(body) });
	} catch {
		throw new Later('connection');
	}
	if (res.status === 401 || res.status === 409) throw new Later('login'); // 409: someone else is logged in
	if (res.status === 429 || res.status >= 500) throw new Later('server');
	const d = (await res.json().catch(() => undefined)) as (T & { message?: string }) | undefined;
	if (!res.ok) throw new Refused(d?.message ?? 'It was refused.', res.status);
	if (d === undefined && res.status !== 204) throw new Later('server'); // not our server: a sign-in page of the network, for one
	return d as T;
}

const putPlain: Put = async (up, data) => (await fetch(up.url, { method: 'PUT', headers: up.headers, body: data })).status;

/** The addresses of a place: where its photos are uploaded, and kept. */
function addresses(p: Place) {
	if (p.kind === 'quick') return { upload: `/w/${p.slug}/unfinished/${p.draft}/photos`, keep: `/w/${p.slug}/unfinished/${p.draft}/notes` };
	if (p.kind === 'item') return { upload: `/w/${p.slug}/inventory/${p.item}/log-photos`, keep: `/w/${p.slug}/inventory/${p.item}/draft-photo` };
	throw new Error('Its quick log is not sent yet.');
}

async function upload(p: WaitingPhoto, put: Put): Promise<string> {
	const data = await picture(p.id);
	if (!data) throw new Refused('The picture is not on this device any more.', 0);
	const up = await call<Presigned>('POST', addresses(p.place).upload, { content_type: p.type, size: data.byteLength });
	let status: number;
	try {
		status = await put(up, new Blob([data], { type: p.type }), p.id);
	} catch {
		throw new Later('connection');
	}
	if (status >= 300) throw new Later('server'); // the address ran out, or the store is busy: again with a new one
	await changePhoto(p.id, { key: up.key });
	return up.key;
}

/** Keep an uploaded photo in its draft. */
const keep = (p: WaitingPhoto, key: string) =>
	call<DraftNote & { gone?: boolean }>('POST', addresses(p.place).keep, { photo_key: key, body: p.caption.trim(), caption: p.caption.trim(), send_id: p.id, by: p.user });

const startLog = (l: Pick<WaitingLog, 'id' | 'user' | 'slug' | 'body' | 'at' | 'day'>) =>
	call<{ id: number; gone?: boolean }>('POST', `/w/${l.slug}/unfinished`, {
		body: l.body,
		send_id: l.id,
		by: l.user,
		started_at: new Date(l.at).toISOString(),
		worked_on: l.day === localDay() ? '' : l.day
	});

/** Held while a quick log is being written in a page: it is not sent half written. */
export const writingLock = (id: string) => `a09f-writing-${id}`;
async function beingWritten(id: string): Promise<boolean> {
	if (!navigator.locks) return false;
	return navigator.locks.request(writingLock(id), { ifAvailable: true }, (lock) => lock === null);
}

async function sendLogs(user: number, h: Hooks) {
	for (const l of await logs()) {
		if (l.user !== user || l.problem || (await beingWritten(l.id))) continue;
		const own = (await photos()).some((p) => p.place.kind === 'log' && p.place.log === l.id);
		if (!l.body.trim() && !own) {
			await dropLog(l.id); // opened, and nothing was written
			continue;
		}
		try {
			const d = await startLog(l);
			if (d.gone || !d.id) {
				// Sent before, and discarded since. Photos it still had are their owner's to decide on.
				for (const p of await photos()) if (p.place.kind === 'log' && p.place.log === l.id) await changePhoto(p.id, { problem: 'The quick log it was for is gone.' });
				if (own) await changeLog(l.id, { problem: 'This quick log was discarded.' });
				else await dropLog(l.id);
				h.changed?.();
				continue;
			}
			const place: Place = { kind: 'quick', slug: l.slug, draft: d.id, name: l.workshop, log: l.id };
			await dropLog(l.id, place);
			h.logSent?.(l, place);
		} catch (e) {
			if (!(e instanceof Refused)) throw e;
			await changeLog(l.id, { problem: e.message });
		}
		h.changed?.();
	}
}

/** The photo's quick log was joined to another draft meanwhile: where it is now. */
async function moved(p: WaitingPhoto): Promise<Place | undefined> {
	if (p.place.kind !== 'quick' || !p.place.log) return;
	const d = await startLog({ id: p.place.log, user: p.user, slug: p.place.slug, body: '', at: p.at, day: '' }).catch((e) => {
		if (e instanceof Refused) return undefined;
		throw e;
	});
	if (d?.id && !d.gone && d.id !== p.place.draft) return { ...p.place, draft: d.id };
}

async function sendPhotos(user: number, h: Hooks) {
	const put = h.put ?? putPlain;
	const ahead = new Map<string, Promise<string>>(); // three pictures on their way at once; kept in their order
	const again = new Set<string>();
	for (;;) {
		const queue = (await photos()).filter((p) => p.user === user && !p.problem && p.place.kind !== 'log' && !h.busy?.(p.id));
		if (!queue.length) return;
		for (const p of queue.slice(0, 3)) {
			if (ahead.has(p.id)) continue;
			const up = p.key ? Promise.resolve(p.key) : upload(p, put);
			up.catch(() => {});
			ahead.set(p.id, up);
		}
		const [p] = queue;
		try {
			const key = await ahead.get(p.id)!;
			const now = (await photos()).find((x) => x.id === p.id); // its caption as it is now; none: taken off meanwhile
			if (!now || h.busy?.(p.id)) continue;
			const note = await keep(now, key);
			if (await dropPhoto(p.id)) h.sent?.(now, note.gone ? undefined : note);
			else if (!note.gone) await call('DELETE', `${addresses(now.place).keep}?id=${note.id}`).catch(() => {}); // taken off while it was sent
		} catch (e) {
			ahead.delete(p.id);
			if (!(e instanceof Refused)) throw e;
			if (!again.has(p.id)) {
				again.add(p.id);
				const to = e.status === 404 ? await moved(p) : undefined;
				if (to || e.status === 400) {
					await changePhoto(p.id, { key: undefined, ...(to ? { place: to } : {}) }); // the upload is gone, or its draft moved: once more
					continue;
				}
			}
			await changePhoto(p.id, { problem: e.status === 404 ? 'Where it belongs is gone, or you cannot write there any more.' : e.message });
		}
		h.changed?.();
	}
}

/** Send all that waits for `user`. Throws Later when it has to wait. */
export async function sendAll(user: number, h: Hooks = {}): Promise<void> {
	const all = async () => {
		if (![...(await logs()), ...(await photos())].some((x) => x.user === user && !x.problem)) return;
		// Who is logged in now, before anything is offered in their name.
		if ((await call<{ user_id: number }>('GET', '/me/id')).user_id !== user) throw new Later('login');
		await sendLogs(user, h);
		await sendPhotos(user, h);
	};
	if (!navigator.locks) return all();
	await navigator.locks.request('a09f-outbox', all);
}

/** Without a page (the service worker): for everyone who has something here. */
export async function sendInBackground(h: Hooks): Promise<void> {
	const users = new Set([...(await logs()), ...(await photos())].filter((x) => !x.problem).map((x) => x.user));
	for (const u of users) await sendAll(u, h).catch((e) => {
		if (!(e instanceof Later && e.why === 'login')) throw e; // not theirs to send now: with the next page
	});
}
