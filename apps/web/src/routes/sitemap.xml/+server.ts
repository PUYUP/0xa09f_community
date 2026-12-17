import { api } from '#lib/server/api.js';
import { siteOrigin } from '#lib/seo.js';
import type { RequestHandler } from './$types';

// The sitemap index: one file for the site's own pages, then the public
// workshops (and their lists), profiles, items, device models and posts in
// files of up to 40,000 addresses
// (a sitemap file may hold 50,000), from the Go API, which applies the same
// rules as the pages' robots tags.
type Section = { name: string; files: number };

const xml = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

export const GET: RequestHandler = async ({ url, locals }) => {
	const origin = siteOrigin(url.origin);
	// Signed-out view: the sitemaps list only what anyone may open.
	const r = await api<{ sections: Section[] }>({ ...locals, accessToken: undefined }, '/v1/sitemap');
	const files = ['pages', ...r.sections.flatMap((s) => Array.from({ length: s.files }, (_, i) => `${s.name}-${i + 1}`))];
	const body = `<?xml version="1.0" encoding="UTF-8"?>\n<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${files
		.map((f) => `<sitemap><loc>${xml(`${origin}/sitemaps/${f}.xml`)}</loc></sitemap>`)
		.join('\n')}\n</sitemapindex>\n`;
	return new Response(body, { headers: { 'Content-Type': 'application/xml; charset=utf-8', 'Cache-Control': 'public, max-age=3600' } });
};
