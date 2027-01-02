/**
 * Saving a drawing from a page: its picture and its scene go straight to the
 * store (presigned uploads, like photos), then the page keeps them together.
 */
import { fetchOr, noAnswer, NO_CONNECTION } from '#lib/client/upload.js';
import type { DrawingStart } from './excalidraw-mount.js';

const DRAFT = { 'content-type': 'application/json', 'x-a09f-draft': '1' };

/** Upload a blob where `presign` says (POST {content_type, size} -> {url, headers, key}); its key. */
export async function uploadTo(presign: string, blob: Blob, headers: Record<string, string> = DRAFT): Promise<string> {
	const res = await fetchOr(presign, { method: 'POST', headers, body: JSON.stringify({ content_type: blob.type, size: blob.size }) });
	const up = (await res.json().catch(() => ({}))) as { url?: string; headers?: Record<string, string>; key?: string; message?: string };
	if (!res.ok || !up.url || !up.key) throw new Error(up.message ?? 'The upload failed.');
	const put = await fetchOr(up.url, { method: 'PUT', headers: up.headers, body: blob });
	if (!put.ok) throw new Error(noAnswer(put) ? NO_CONNECTION : 'The upload was refused.');
	return up.key;
}

const dataUrl = (blob: Blob) =>
	new Promise<string>((resolve, reject) => {
		const r = new FileReader();
		r.onload = () => resolve(String(r.result));
		r.onerror = () => reject(new Error('The picture could not be read.'));
		r.readAsDataURL(blob);
	});

/** A picture (from this site: a note's photo) to draw on. */
export async function imageStart(src: string): Promise<DrawingStart> {
	const res = await fetchOr(src);
	if (!res.ok) throw new Error(noAnswer(res) ? NO_CONNECTION : 'The photo could not be opened.');
	const blob = await res.blob();
	const bmp = await createImageBitmap(blob);
	const start = { image: { dataURL: await dataUrl(blob), mimeType: blob.type || 'image/jpeg', width: bmp.width, height: bmp.height } };
	bmp.close();
	return start;
}

/** A saved drawing's scene (from this site), to change it. */
export async function sceneStart(src: string): Promise<DrawingStart> {
	const res = await fetchOr(src);
	if (!res.ok) throw new Error(noAnswer(res) ? NO_CONNECTION : 'The drawing could not be opened.');
	return { scene: await res.text() };
}
