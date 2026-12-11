import { redirect } from '@sveltejs/kit';
import { sectionOf } from '#lib/assets.js';

/**
 * An item's pages live in its section (devices: repairs, projects: projects,
 * tools and parts: inventory). Asked under another one (an old address, a
 * printed label from before), it moves there for good, keeping the rest of
 * the address.
 */
export function inSection(url: URL, slug: string, section: string, kind: string, id: number) {
	const home = sectionOf(kind);
	if (section === home) return;
	const rest = url.pathname.split(`/${section}/${id}`)[1] ?? '';
	redirect(301, `/workshops/${slug}/${home}/${id}${rest}${url.search}`);
}
