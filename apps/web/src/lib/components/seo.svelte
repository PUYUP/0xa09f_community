<!--
  Everything a page tells search engines and link previews, in one place:
  title, description, canonical URL, robots, Open Graph, Twitter card and
  JSON-LD. Every page renders exactly one <Seo> (scripts/smoke_seo.py checks).

  Pages that are private, personal or thin pass `noindex`: they still work,
  they just stay out of search results.
-->
<script lang="ts">
	import { page } from '$app/state';
	import { DEFAULT_IMAGE, SITE_NAME, absolute, jsonLd, siteOrganization, siteOrigin } from '#lib/seo.js';

	let {
		title,
		description,
		path,
		noindex = false,
		image,
		imageAlt,
		imageSquare = false,
		type = 'website',
		schema = []
	}: {
		/** Without " · a09f"; that is added (except on the home page, which passes its full title). */
		title: string;
		/** One or two sentences, ~155 characters. */
		description: string;
		/** Canonical path; defaults to the current path (query string dropped). */
		path?: string;
		noindex?: boolean;
		/** Absolute URL or site path; defaults to the 1200×630 site image. */
		image?: string | null;
		imageAlt?: string;
		/** A square picture (a logo) gets the small Twitter card. */
		imageSquare?: boolean;
		type?: 'website' | 'profile' | 'article';
		/** schema.org nodes for this page; a09f's Organization is always added. */
		schema?: Record<string, unknown>[];
	} = $props();

	const origin = $derived(siteOrigin(page.url.origin));
	const fullTitle = $derived(title.includes(SITE_NAME) ? title : `${title} · ${SITE_NAME}`);
	const canonical = $derived(absolute(origin, path ?? page.url.pathname));
	const img = $derived(absolute(origin, image || DEFAULT_IMAGE));
	const graph = $derived(jsonLd({ '@context': 'https://schema.org', '@graph': [siteOrganization(origin), ...schema] }));
</script>

<svelte:head>
	<title>{fullTitle}</title>
	<meta name="description" content={description} />
	<link rel="canonical" href={canonical} />
	<meta name="robots" content={noindex ? 'noindex, follow' : 'index, follow, max-image-preview:large'} />

	<meta property="og:site_name" content={SITE_NAME} />
	<meta property="og:locale" content="en_US" />
	<meta property="og:type" content={type} />
	<meta property="og:title" content={fullTitle} />
	<meta property="og:description" content={description} />
	<meta property="og:url" content={canonical} />
	<meta property="og:image" content={img} />
	{#if !image}
		<meta property="og:image:width" content="1200" />
		<meta property="og:image:height" content="630" />
	{/if}
	<meta property="og:image:alt" content={imageAlt ?? fullTitle} />

	<meta name="twitter:card" content={imageSquare ? 'summary' : 'summary_large_image'} />
	<meta name="twitter:title" content={fullTitle} />
	<meta name="twitter:description" content={description} />
	<meta name="twitter:image" content={img} />
	<meta name="twitter:image:alt" content={imageAlt ?? fullTitle} />

	<!-- eslint-disable-next-line svelte/no-at-html-tags -- escaped by jsonLd() -->
	{@html `<script type="application/ld+json">${graph}</script>`}
</svelte:head>
