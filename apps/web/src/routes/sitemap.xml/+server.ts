import { api } from '#lib/server/api.js';
import { siteOrigin } from '#lib/seo.js';
import type { RequestHandler } from './$types';

type SitemapPage = { path: string; updated_at: string };

// The site's own pages, then every public workshop and every profile with
// something on it (from the Go API, which applies the same rules as the
// pages' robots tags).
const STATIC = ['/', '/workshops/discover', '/terms'];

const xml = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

export const GET: RequestHandler = async ({ url, locals }) => {
	const origin = siteOrigin(url.origin);
	// Signed-out view: the sitemap lists only what anyone may open.
	const r = await api<{ pages: SitemapPage[] }>({ ...locals, accessToken: undefined }, '/v1/sitemap');
	const entries = [
		...STATIC.map((p) => `<url><loc>${xml(origin + p)}</loc></url>`),
		...r.pages.map((p) => `<url><loc>${xml(origin + p.path)}</loc><lastmod>${xml(p.updated_at.slice(0, 10))}</lastmod></url>`)
	];
	const body = `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${entries.join('\n')}\n</urlset>\n`;
	return new Response(body, { headers: { 'Content-Type': 'application/xml; charset=utf-8', 'Cache-Control': 'public, max-age=3600' } });
};
