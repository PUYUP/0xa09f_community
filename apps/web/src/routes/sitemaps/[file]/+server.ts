import { error } from '@sveltejs/kit';
import { api, tryApi, type BrandList } from '#lib/server/api.js';
import { siteOrigin } from '#lib/seo.js';
import type { RequestHandler } from './$types';

// One sitemap of the index (/sitemap.xml): "pages" (the site's own), or
// "<kind>-<n>.xml" with up to 40,000 addresses: public workshops (with their
// lists that are not empty), profiles, items, their long logbooks from the
// start, models, brands or posts.
type SitemapPage = { path: string; updated_at: string };

const STATIC = ['/', '/workshops/discover', '/models', '/help', '/about', '/contact', '/privacy', '/terms'];
const xml = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

export const GET: RequestHandler = async ({ url, locals, params }) => {
	const origin = siteOrigin(url.origin);
	let entries: string[];
	if (params.file === 'pages.xml') {
		// Without a vehicle on it, that page is not for search engines yet.
		const cars = await tryApi(() => api<BrandList>({ ...locals, accessToken: undefined }, '/v1/models?field=vehicle'));
		entries = [...STATIC, ...(cars.ok && cars.value.brands.length ? ['/models/vehicles'] : [])].map((p) => `<url><loc>${xml(origin + p)}</loc></url>`);
	} else {
		const m = /^(workshops|profiles|items|stories|models|brands|posts)-(\d{1,5})\.xml$/.exec(params.file);
		if (!m) error(404, 'Not found');
		// Signed-out view: only what anyone may open.
		const r = await tryApi(() => api<{ pages: SitemapPage[] }>({ ...locals, accessToken: undefined }, `/v1/sitemap/${m[1]}/${m[2]}`));
		if (!r.ok || (r.value.pages.length === 0 && m[2] !== '1')) error(404, 'Not found');
		entries = r.value.pages.map((p) => `<url><loc>${xml(origin + p.path)}</loc><lastmod>${xml(p.updated_at.slice(0, 10))}</lastmod></url>`);
	}
	const body = `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${entries.join('\n')}\n</urlset>\n`;
	return new Response(body, { headers: { 'Content-Type': 'application/xml; charset=utf-8', 'Cache-Control': 'public, max-age=3600' } });
};
