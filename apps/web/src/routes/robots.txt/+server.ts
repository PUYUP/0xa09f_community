import { siteOrigin } from '#lib/seo.js';
import type { RequestHandler } from './$types';

// Pages that only make sense for one signed-in person, or that only change
// state, are not crawled. Public pages that should stay out of results (a
// private workshop, a search) say so with <meta name="robots" content="noindex">.
const PRIVATE = ['/settings/', '/notifications', '/login', '/signup', '/reset-password', '/logout', '/profile-nudge', '/workshops/new'];

export const GET: RequestHandler = ({ url }) => {
	const origin = siteOrigin(url.origin);
	const body = ['User-agent: *', 'Allow: /', ...PRIVATE.map((p) => `Disallow: ${p}`), '', `Sitemap: ${origin}/sitemap.xml`, ''].join('\n');
	return new Response(body, { headers: { 'Content-Type': 'text/plain; charset=utf-8', 'Cache-Control': 'public, max-age=86400' } });
};
