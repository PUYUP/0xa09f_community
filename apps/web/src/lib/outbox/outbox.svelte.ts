/**
 * The outbox in an open page: adds photos to it, sends them, tries again when
 * the connection is back, and shows how it goes. The layout starts it for
 * who is logged in; forms add to it and hear when their photos are kept.
 */
import { untrack } from 'svelte';
import { toast } from 'svelte-sonner';
import { goto } from '$app/navigation';
import { putWithProgress } from '#lib/client/upload.js';
import type { DraftNote } from '#lib/server/api.js';
import { Later, sendAll, type Presigned } from './send.js';
import { changeLog, changePhoto, dropLog, dropPhoto, keepLog, keepPhoto, logs, photos, picture, type Place, type WaitingLog, type WaitingPhoto } from './store.js';

export const PHOTO_TYPES = ['image/png', 'image/jpeg', 'image/webp'];
export const MAX_PHOTO_BYTES = 15 * 1024 * 1024;

type Listener = { place: (p: Place) => boolean; sent: (note: DraftNote, p: WaitingPhoto) => void };
const LAST_ACCOUNT = 'a09f:account';
/** Who used this device last, and the workshops they write in: for when there is no connection. */
export type Account = { user: number; handle: string; workshops: { slug: string; name: string }[]; at: number };
export function lastAccount(): Account | null {
	try {
		const a = JSON.parse(localStorage.getItem(LAST_ACCOUNT) ?? 'null') as Account | null;
		return a && a.user ? a : null;
	} catch {
		return null;
	}
}

/** A small picture of a photo, for the lists; "" when this browser cannot make one. */
async function thumbOf(f: Blob): Promise<string> {
	try {
		const bmp = await createImageBitmap(f);
		const k = Math.min(1, 240 / Math.max(bmp.width, bmp.height));
		const c = document.createElement('canvas');
		c.width = Math.max(1, Math.round(bmp.width * k));
		c.height = Math.max(1, Math.round(bmp.height * k));
		const ctx = c.getContext('2d')!;
		ctx.fillStyle = '#fff';
		ctx.fillRect(0, 0, c.width, c.height);
		ctx.drawImage(bmp, 0, 0, c.width, c.height);
		bmp.close();
		return c.toDataURL('image/jpeg', 0.7);
	} catch {
		return '';
	}
}

const WAITS = [3, 5, 10, 30, 60, 120]; // seconds until the next try

class Outbox {
	photos = $state<WaitingPhoto[]>([]);
	logs = $state<WaitingLog[]>([]);
	/** how far each picture is on its way, in percent */
	progress = $state<Record<string, number>>({});
	/** being sent now, or why it waits */
	state = $state<'idle' | 'sending' | 'connection' | 'server' | 'login'>('idle');
	/** 0: nobody is logged in */
	user = $state(0);

	#listeners = new Set<Listener>();
	#listening = $state(0);
	#busy = new Set<string>();
	#channel: BroadcastChannel | undefined;
	#timer: ReturnType<typeof setTimeout> | undefined;
	#tries = 0;
	#running = false;
	#again = false;
	#waited = false;
	#quietly = 0; // photos sent after a wait, which no form showed

	/** Those of who is logged in (nobody: everyone's). */
	get mine() {
		return this.photos.filter((p) => !this.user || p.user === this.user);
	}
	get myLogs() {
		return this.logs.filter((l) => !this.user || l.user === this.user);
	}
	/** Not shown by an open form. */
	get elsewhere() {
		void this.#listening;
		return this.mine.filter((p) => ![...this.#listeners].some((l) => l.place(p.place)));
	}

	/** For who is logged in (0: nobody); returns what stops it. */
	start(user: number): () => void {
		this.user = user;
		const online = () => this.send();
		const offline = () => this.#count && (this.state = 'connection');
		const shown = () => document.visibilityState === 'visible' && this.state !== 'sending' && this.#count && this.send();
		window.addEventListener('online', online);
		window.addEventListener('offline', offline);
		document.addEventListener('visibilitychange', shown);
		if ('BroadcastChannel' in window) {
			this.#channel = new BroadcastChannel('a09f-outbox');
			this.#channel.onmessage = (e: MessageEvent<{ sent?: WaitingPhoto; note?: DraftNote }>) => {
				if (e.data.sent) this.#tell(e.data.sent, e.data.note);
				void this.load();
			};
		}
		void this.load().then(() => (this.#count ? this.send() : undefined));
		return () => {
			window.removeEventListener('online', online);
			window.removeEventListener('offline', offline);
			document.removeEventListener('visibilitychange', shown);
			clearTimeout(this.#timer);
			this.#channel?.close();
			this.#channel = undefined;
		};
	}
	get #count() {
		return this.mine.some((p) => !p.problem) || this.myLogs.some((l) => !l.problem);
	}

	async load() {
		[this.photos, this.logs] = await Promise.all([photos(), logs()]);
		if (!this.#count && this.state !== 'sending') this.state = 'idle';
	}
	async #changed() {
		await this.load();
		this.#channel?.postMessage({});
	}
	#tell(p: WaitingPhoto, note?: DraftNote) {
		const shown = [...this.#listeners].filter((l) => l.place(p.place));
		if (!shown.length) this.#quietly++;
		if (note) for (const l of shown) l.sent(note, p);
	}

	/** A form shows the photos of a place, and takes them over once kept; returns what ends it. */
	listen(place: Listener['place'], sent: Listener['sent']): () => void {
		const l = { place, sent };
		this.#listeners.add(l);
		untrack(() => this.#listening++); // called in the page's effects
		return () => {
			this.#listeners.delete(l);
			untrack(() => this.#listening--);
		};
	}

	/** Photos for a place, kept here at once and sent as soon as it goes. Those that cannot be: why not. */
	async add(files: Iterable<File>, place: Place, user = this.user): Promise<string[]> {
		const refused: string[] = [];
		for (const f of files) {
			if (!PHOTO_TYPES.includes(f.type) || f.size > MAX_PHOTO_BYTES) {
				refused.push(`${f.name}: a PNG, JPEG or WebP photo up to 15 MB.`);
				continue;
			}
			try {
				const data = await f.arrayBuffer(); // a copy: the file itself can be gone by the time it is sent
				const p: WaitingPhoto = { id: crypto.randomUUID(), user, at: Date.now(), place, caption: '', type: f.type, size: f.size, thumb: await thumbOf(f) };
				await keepPhoto(p, data);
			} catch {
				refused.push(`${f.name}: it could not be read.`);
				continue;
			}
			await this.#changed();
		}
		void navigator.storage?.persist?.().catch(() => false); // not the first to go when the device is full
		void this.send();
		return refused;
	}

	/** A quick log written here (a page without a connection); sent once its page lets go of it. */
	async write(l: WaitingLog) {
		await keepLog(l);
		await this.#changed();
	}

	async caption(id: string, caption: string) {
		await changePhoto(id, { caption });
		const p = this.photos.find((x) => x.id === id);
		if (p) p.caption = caption;
	}
	/** While its caption is written, a photo is not taken from under the cursor. */
	hold(id: string) {
		this.#busy.add(id);
	}
	release(id: string) {
		if (this.#busy.delete(id)) void this.send();
	}

	async remove(id: string) {
		await dropPhoto(id);
		await this.#changed();
	}
	async removeLog(id: string) {
		await dropLog(id);
		await this.#changed();
	}
	/** Once more, after it was refused. */
	async retry(id: string) {
		await changePhoto(id, { problem: undefined, key: undefined });
		await changeLog(id, { problem: undefined });
		await this.#changed();
		await this.send();
	}
	/** Its place is gone: into a quick log of that workshop, to assign again. */
	async rescue(p: WaitingPhoto) {
		const { slug, name } = p.place;
		const known = lastAccount()?.workshops.find((w) => w.slug === slug)?.name ?? name;
		const all = await logs();
		let l = all.find((x) => x.rescue && !x.problem && x.slug === slug && x.user === p.user);
		if (!l) {
			const day = new Date(p.at);
			l = { id: crypto.randomUUID(), user: p.user, at: p.at, day: `${day.getFullYear()}-${String(day.getMonth() + 1).padStart(2, '0')}-${String(day.getDate()).padStart(2, '0')}`, slug, workshop: known, body: `<p>Photos for ${name.replace(/[&<>]/g, '')}</p>`, rescue: true };
			await keepLog(l);
		}
		await changePhoto(p.id, { place: { kind: 'log', slug, log: l.id, name: known }, problem: undefined, key: undefined });
		await this.#changed();
		await this.send();
	}
	/** The whole picture, to keep it somewhere else. */
	async download(p: WaitingPhoto) {
		const data = await picture(p.id);
		if (!data) return;
		const a = document.createElement('a');
		a.href = URL.createObjectURL(new Blob([data], { type: p.type }));
		a.download = `photo-${new Date(p.at).toISOString().slice(0, 19).replace(/[T:]/g, '-')}.${p.type.split('/')[1].replace('jpeg', 'jpg')}`;
		a.click();
		setTimeout(() => URL.revokeObjectURL(a.href), 30_000);
	}

	/** Send what waits; what has to wait longer is tried again by itself. */
	async send(): Promise<void> {
		if (!this.user) return;
		if (this.#running) {
			this.#again = true;
			return;
		}
		clearTimeout(this.#timer);
		this.#running = true;
		try {
			do {
				this.#again = false;
				await this.load();
				if (!this.#count) break;
				if (!navigator.onLine) throw new Later('connection');
				this.state = 'sending';
				await sendAll(this.user, {
					put: (up: Presigned, data, id) => putWithProgress(up, data, (n) => (this.progress[id] = n)),
					sent: (p, note) => {
						delete this.progress[p.id];
						this.#tries = 0;
						this.#tell(p, note);
						this.#channel?.postMessage({ sent: p, note });
						void this.load();
					},
					logSent: (l, place) => {
						if (place.kind !== 'quick') return;
						const at = `/w/${place.slug}/unfinished/${place.draft}`;
						toast.success(`Your quick log is in ${l.workshop} now.`, { action: { label: 'Open it', onClick: () => goto(at) }, duration: 12_000 });
					},
					changed: () => void this.#changed(),
					busy: (id) => this.#busy.has(id)
				});
			} while (this.#again);
			await this.load();
			this.state = 'idle';
			if (this.#waited && this.#quietly) toast.success(this.#quietly === 1 ? 'The photo that waited is sent.' : `${this.#quietly} photos that waited are sent.`);
			this.#quietly = 0;
			this.#waited = false;
		} catch (e) {
			if (!(e instanceof Later)) console.error(e);
			await this.load();
			this.progress = {};
			this.#waited = true;
			this.state = e instanceof Later ? e.why : 'server';
			if (this.state !== 'login') this.#timer = setTimeout(() => this.send(), WAITS[Math.min(this.#tries++, WAITS.length - 1)] * 1000);
			void this.#inBackground();
		} finally {
			this.#running = false;
		}
	}
	/** Ask the browser to send it even when this page is closed (where it can: lib's service worker). */
	async #inBackground() {
		try {
			const r = (await navigator.serviceWorker?.getRegistration()) as (ServiceWorkerRegistration & { sync?: { register(tag: string): Promise<void> } }) | undefined;
			await r?.sync?.register('a09f-outbox');
		} catch {
			// not in this browser: with the next page
		}
	}
}

export const outbox = new Outbox();

/** Remember who uses this device and where they write, for the page without a connection (/offline). */
export async function rememberAccount(user: number, handle: string) {
	const a = lastAccount();
	if (a?.user === user && a.handle === handle && Date.now() - a.at < 6 * 3600_000) return;
	try {
		const res = await fetch('/me/write');
		if (!res.ok) return;
		const d = (await res.json()) as { workshops?: { slug: string; name: string }[] };
		const now: Account = { user, handle, workshops: (d.workshops ?? []).map(({ slug, name }) => ({ slug, name })), at: Date.now() };
		localStorage.setItem(LAST_ACCOUNT, JSON.stringify(now));
	} catch {
		// with the next page
	}
}
export const forgetAccount = () => localStorage.removeItem(LAST_ACCOUNT);
