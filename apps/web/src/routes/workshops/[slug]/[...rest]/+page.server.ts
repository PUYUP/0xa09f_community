import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';

// Workshops moved from /workshops/<slug>/… to /w/<handle>/…: every old address
// (links, printed QR labels, emails, search results) redirects for good. A
// handle changed since then redirects once more, there.
export const load: PageServerLoad = ({ params, url }) => {
	const rest = params.rest ? `/${params.rest}` : '';
	redirect(301, `/w/${encodeURIComponent(params.slug)}${rest}${url.search}`);
};
