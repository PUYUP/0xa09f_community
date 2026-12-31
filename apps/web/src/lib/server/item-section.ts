import { redirect } from '@sveltejs/kit';
import { sectionOf } from '#lib/assets.js';

/**
 * An item's pages live in its section (repairs, projects, tools, parts).
 * Asked under another one (an old /inventory/ address, a printed label from
 * before), it moves there for good, keeping the rest of the address.
 */
export function inSection(url: URL, slug: string, section: string, kind: string, id: number) {
	const home = sectionOf(kind);
	if (section === home) return;
	const rest = url.pathname.split(`/${section}/${id}`)[1] ?? '';
	redirect(301, `/w/${slug}/${home}/${id}${rest}${url.search}`);
}

/**
 * Where an old Inventory address (?kind= device, project, tool or part; none:
 * tools) lives now, with the rest of its query: Tools and Parts are sections
 * of their own.
 */
export function movedInventory(slug: string, url: URL, rest = '') {
	const qs = new URLSearchParams(url.searchParams);
	const kind = qs.get('kind') ?? '';
	qs.delete('kind');
	return `/w/${slug}/${sectionOf(kind)}${rest}${qs.size ? `?${qs}` : ''}`;
}
