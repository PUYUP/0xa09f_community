/**
 * Photo sizes, so each <img> downloads about what it shows.
 *
 * The API stores every photo four times, named after its thumbnail
 * (services/api/internal/imaging): <base>.jpg (longest side 2048),
 * <base>-md.jpg (1280), <base>-thumb.jpg (640) and <base>-sm.jpg (320).
 * Only the large and thumbnail URLs come in responses; the others follow
 * from the thumbnail's. A URL not named that way is used as it is.
 */

const THUMB = /-thumb\.jpg$/;

type Sized = { url: string; thumb_url: string; width?: number; height?: number };

/** The 320px image: for covers and icons up to about 100px across. */
export function smallUrl(thumb: string): string {
	return THUMB.test(thumb) ? thumb.replace(THUMB, '-sm.jpg') : thumb;
}

function mediumUrl(thumb: string): string {
	return thumb.replace(THUMB, '-md.jpg');
}

/** srcset from a thumbnail alone (size unknown): 320 and 640. */
export function thumbSrcset(thumb: string): string | undefined {
	return THUMB.test(thumb) ? `${smallUrl(thumb)} 320w, ${thumb} 640w` : undefined;
}

function srcset(p: Sized, crop: boolean): string {
	const w = p.width || 2048;
	const h = p.height || w;
	const long = Math.max(w, h);
	// A cropped (object-cover) cell is filled by the shorter side; a whole
	// photo is as wide as its width.
	const side = crop ? Math.min(w, h) : w;
	const at = (max: number) => (long <= max ? side : Math.round((side * max) / long));
	const list: [string, number][] = THUMB.test(p.thumb_url)
		? [
				[smallUrl(p.thumb_url), at(320)],
				[p.thumb_url, at(640)],
				[mediumUrl(p.thumb_url), at(1280)],
				[p.url, side]
			]
		: [
				[p.thumb_url, at(640)],
				[p.url, side]
			];
	// A small photo has the same width in several sizes: keep the first.
	const seen = new Set<number>();
	return list
		.filter(([, n]) => !seen.has(n) && seen.add(n))
		.map(([u, n]) => `${u} ${n}w`)
		.join(', ');
}

/** srcset for a whole photo (object-contain, or a frame of its own ratio). */
export function photoSrcset(p: Sized): string {
	return srcset(p, false);
}

/** srcset for a photo cropped to fill a cell (object-cover). */
export function cropSrcset(p: Sized): string {
	return srcset(p, true);
}
