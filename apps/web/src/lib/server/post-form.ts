/**
 * A post's photos from its form (the picker's fields, in order): `photo` is
 * "id:<n>" (a photo the post has) or "key:<k>" (a new upload), each with its
 * `photo_caption`.
 */
export type PostPhotoField = { id?: number; key?: string; caption: string };

export function postPhotos(data: FormData): PostPhotoField[] {
	const captions = data.getAll('photo_caption').map((v) => String(v).trim());
	const out: PostPhotoField[] = [];
	data.getAll('photo').forEach((v, i) => {
		const s = String(v);
		const caption = captions[i] ?? '';
		if (s.startsWith('id:') && /^\d{1,18}$/.test(s.slice(3))) out.push({ id: Number(s.slice(3)), caption });
		else if (s.startsWith('key:') && s.length > 4) out.push({ key: s.slice(4), caption });
	});
	return out;
}
