/**
 * The outbox: photos and quick logs kept on this device until the server has
 * them. In IndexedDB, so that they outlive a closed page, a flat battery and
 * a day without a connection; the service worker reads the same. Where that
 * cannot be (no room, a browser that keeps nothing), they are kept in the
 * open page instead (`inPage`), until it is closed.
 *
 * A photo's picture is apart from the rest of it: listing what waits does
 * not read every picture.
 */

/** Where a photo goes: one's draft on an item, a quick log, or a quick log that waits here itself. */
export type Place =
	| { kind: 'item'; slug: string; item: number; name: string }
	| { kind: 'quick'; slug: string; draft: number; name: string; /** it was written here: its own id */ log?: string }
	| { kind: 'log'; slug: string; log: string; name: string };

export type WaitingPhoto = {
	/** chosen here; the server keeps each id once */
	id: string;
	user: number;
	at: number;
	place: Place;
	caption: string;
	type: string;
	size: number;
	/** a small picture, as a data: address */
	thumb: string;
	/** it is in the store already, under this key */
	key?: string;
	/** the server refused it, for this reason: it waits for its owner to decide */
	problem?: string;
	inPage?: boolean;
};

/** A quick log written without a connection. */
export type WaitingLog = {
	id: string;
	user: number;
	/** when it was started */
	at: number;
	/** the day there and then: "2026-12-31" */
	day: string;
	slug: string;
	/** the workshop's name */
	workshop: string;
	body: string;
	/** still being written: its page goes on with it when it is opened again */
	open?: boolean;
	problem?: string;
	/** made for photos whose place is gone */
	rescue?: boolean;
	inPage?: boolean;
};

type Stores = { photos: WaitingPhoto; pictures: ArrayBuffer; logs: WaitingLog };
const page: { [K in keyof Stores]: Map<string, Stores[K]> } = { photos: new Map(), pictures: new Map(), logs: new Map() };

let opened: Promise<IDBDatabase> | undefined;
function db(): Promise<IDBDatabase> {
	opened ??= new Promise<IDBDatabase>((resolve, reject) => {
		const r = indexedDB.open('a09f-outbox', 1);
		r.onupgradeneeded = () => {
			for (const name of ['photos', 'logs']) r.result.createObjectStore(name, { keyPath: 'id' });
			r.result.createObjectStore('pictures');
		};
		r.onsuccess = () => {
			r.result.onclose = r.result.onversionchange = () => {
				r.result.close();
				opened = undefined; // opened again when needed
			};
			resolve(r.result);
		};
		r.onerror = () => reject(r.error);
	}).catch((e) => {
		opened = undefined;
		throw e;
	});
	return opened;
}

/** One transaction; what `work` asked for last is its answer, once all of it is kept. */
async function within<T>(mode: IDBTransactionMode, work: (tx: IDBTransaction) => IDBRequest<T> | void): Promise<T | undefined> {
	const tx = (await db()).transaction(['photos', 'pictures', 'logs'], mode);
	return new Promise((resolve, reject) => {
		const r = work(tx);
		tx.oncomplete = () => resolve(r ? r.result : undefined);
		tx.onerror = tx.onabort = () => reject(tx.error ?? new Error('Nothing was kept.'));
	});
}

async function list<K extends 'photos' | 'logs'>(name: K): Promise<Stores[K][]> {
	const kept = await within('readonly', (tx) => tx.objectStore(name).getAll() as IDBRequest<Stores[K][]>).catch(() => []);
	return [...(kept ?? []), ...page[name].values()].sort((a, b) => a.at - b.at);
}
export const photos = () => list('photos');
export const logs = () => list('logs');

/** A photo's picture. */
export async function picture(id: string): Promise<ArrayBuffer | undefined> {
	return page.pictures.get(id) ?? (await within('readonly', (tx) => tx.objectStore('pictures').get(id) as IDBRequest<ArrayBuffer>));
}

/** Keep a new photo; true: it stays when the page is closed. */
export async function keepPhoto(p: WaitingPhoto, data: ArrayBuffer): Promise<boolean> {
	try {
		await within('readwrite', (tx) => {
			tx.objectStore('photos').put(p);
			tx.objectStore('pictures').put(data, p.id);
		});
		return true;
	} catch {
		page.photos.set(p.id, { ...p, inPage: true });
		page.pictures.set(p.id, data);
		return false;
	}
}

export async function keepLog(l: WaitingLog): Promise<boolean> {
	try {
		if (page.logs.has(l.id)) throw new Error('in the page');
		await within('readwrite', (tx) => void tx.objectStore('logs').put(l));
		return true;
	} catch {
		page.logs.set(l.id, { ...l, inPage: true });
		return false;
	}
}

/** Change a few things of one that still waits; undefined: it is not here any more. */
async function change<K extends 'photos' | 'logs'>(name: K, id: string, to: Partial<Stores[K]>): Promise<Stores[K] | undefined> {
	const here = page[name].get(id);
	if (here) {
		const now = { ...here, ...to };
		page[name].set(id, now);
		return now;
	}
	let now: Stores[K] | undefined;
	await within('readwrite', (tx) => {
		const store = tx.objectStore(name);
		const r = store.get(id) as IDBRequest<Stores[K] | undefined>;
		r.onsuccess = () => {
			if (r.result) store.put((now = { ...r.result, ...to }));
		};
	});
	return now;
}
export const changePhoto = (id: string, to: Partial<WaitingPhoto>) => change('photos', id, to);
export const changeLog = (id: string, to: Partial<WaitingLog>) => change('logs', id, to);

/** Sent, or removed by its owner. False: it was not here any more. */
export async function dropPhoto(id: string): Promise<boolean> {
	page.pictures.delete(id);
	if (page.photos.delete(id)) return true;
	let was = false;
	await within('readwrite', (tx) => {
		const r = tx.objectStore('photos').getKey(id);
		r.onsuccess = () => (was = r.result !== undefined);
		tx.objectStore('photos').delete(id);
		tx.objectStore('pictures').delete(id);
	});
	return was;
}

/** A quick log is gone from here: its photos go to `to`, or with it. */
export async function dropLog(id: string, to?: Place) {
	const of = (p: WaitingPhoto) => p.place.kind === 'log' && p.place.log === id;
	page.logs.delete(id);
	for (const p of [...page.photos.values()].filter(of)) {
		if (to) page.photos.set(p.id, { ...p, place: to, problem: undefined });
		else {
			page.photos.delete(p.id);
			page.pictures.delete(p.id);
		}
	}
	await within('readwrite', (tx) => {
		tx.objectStore('logs').delete(id);
		const store = tx.objectStore('photos');
		const r = store.getAll() as IDBRequest<WaitingPhoto[]>;
		r.onsuccess = () => {
			for (const p of r.result.filter(of)) {
				if (to) store.put({ ...p, place: to, problem: undefined });
				else {
					store.delete(p.id);
					tx.objectStore('pictures').delete(p.id);
				}
			}
		};
	}).catch(() => {}); // nothing is kept in this browser: only in the page
}
