/**
 * Search engines and link previews: canonical URLs, Open Graph and JSON-LD
 * (schema.org). Pages describe themselves with <Seo> (components/seo.svelte);
 * this file holds the shared pieces.
 */
import { plainText } from '#lib/richtext.js';
import { SITE_URL } from '$app/env/public';

export const SITE_NAME = 'a09f';
export const SITE_DESCRIPTION =
	'The logbook for things worth fixing: repair and restoration logs for electronics, cars and motorcycles, with photos, readings, parts and people to ask.';
/** 1200×630, for link previews of pages without their own picture. */
export const DEFAULT_IMAGE = '/og-default.png';

/** The site's public origin: SITE_URL, else the one the request came in on. */
export function siteOrigin(requestOrigin: string): string {
	return SITE_URL || requestOrigin;
}

export function absolute(origin: string, pathOrUrl: string): string {
	return /^https?:\/\//.test(pathOrUrl) ? pathOrUrl : origin + (pathOrUrl.startsWith('/') ? '' : '/') + pathOrUrl;
}

/**
 * JSON-LD for a <script type="application/ld+json">. Text in it can come from
 * members (a workshop name, a bio), so "<" is escaped: "</script>" in a bio
 * cannot end the script and inject HTML.
 */
export function jsonLd(data: unknown): string {
	return JSON.stringify(data).replace(/</g, '\\u003c').replace(/\u2028/g, '\\u2028').replace(/\u2029/g, '\\u2029');
}

export type Crumb = { name: string; path: string };

export function breadcrumbs(origin: string, crumbs: Crumb[]) {
	return {
		'@type': 'BreadcrumbList',
		itemListElement: crumbs.map((c, i) => ({
			'@type': 'ListItem',
			position: i + 1,
			name: c.name,
			item: absolute(origin, c.path)
		}))
	};
}

/** a09f itself, as the publisher of every page. */
export function siteOrganization(origin: string) {
	return {
		'@type': 'Organization',
		'@id': `${origin}/#organization`,
		name: SITE_NAME,
		url: `${origin}/`,
		logo: { '@type': 'ImageObject', url: `${origin}/icon-512.png`, width: 512, height: 512 }
	};
}

/** Search engines may list what a workshop shows: to anyone, and not made up. */
export const findableWorkshop = (w: { visibility: string; demo?: boolean }) => w.visibility === 'public' && !w.demo;

/** Shorten text for a meta description (search engines show ~155 characters). */
export function summarize(text: string, max = 155): string {
	const flat = plainText(text);
	if (flat.length <= max) return flat;
	const cut = flat.slice(0, max - 1);
	return cut.slice(0, Math.max(cut.lastIndexOf(' '), max - 20)).trimEnd() + '…';
}
