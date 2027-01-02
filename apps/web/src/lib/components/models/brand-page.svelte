<!-- A brand: every model of it people have repairs or tools of. -->
<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import ModelRow from '#lib/components/models/model-row.svelte';
	import * as Icon from '#lib/icons.js';
	import { page } from '$app/state';
	import { breadcrumbs, siteOrigin } from '#lib/seo.js';
	import { brandHref, modelFacts, modelHref, modelsHref, modelsText } from '#lib/models.js';
	import type { Brand } from '#lib/server/api.js';

	let { brand: b }: { brand: Brand } = $props();
	const origin = $derived(siteOrigin(page.url.origin));
	const path = $derived(brandHref(b.field, b.brand_key));
	const title = $derived(b.field === 'vehicle' ? `${b.brand} repairs and restorations by model` : `${b.brand} repairs by model`);
	const names = $derived(
		[...b.models]
			.sort((x, y) => y.repairs + y.projects - x.repairs - x.projects)
			.slice(0, 4)
			.map((m) => m.model)
			.join(', ')
	);
</script>

<!-- With one model, its own page says it all: that one is for search engines. -->
<Seo
	{title}
	description={`${modelsText(b.models.length)} of ${b.brand} on a09f: ${names}. What usually fails, the parts people replaced and what healthy ones measure.`}
	{path}
	noindex={b.models.length < 2}
	schema={[
		{
			'@type': 'CollectionPage',
			name: title,
			url: `${origin}${path}`,
			isPartOf: { '@id': `${origin}/#website` },
			dateModified: b.updated_at,
			mainEntity: {
				'@type': 'ItemList',
				numberOfItems: b.models.length,
				itemListElement: b.models.slice(0, 100).map((m, i) => ({ '@type': 'ListItem', position: i + 1, url: `${origin}${modelHref(m)}`, name: `${m.brand} ${m.model}` }))
			}
		},
		breadcrumbs(origin, [
			{ name: 'a09f', path: '/' },
			{ name: b.field === 'vehicle' ? 'Vehicle brands and models' : 'Brands and models', path: modelsHref(b.field) },
			{ name: b.brand, path }
		])
	]}
/>

<div class="space-y-6">
	<a href={modelsHref(b.field)} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />{b.field === 'vehicle' ? 'Vehicle brands and models' : 'Brands and models'}</a>
	<header class="space-y-2">
		<p class="text-muted-foreground text-sm">Brand</p>
		<h1 class="text-2xl font-bold sm:text-3xl">{b.brand}</h1>
		<p class="text-muted-foreground text-base tabular-nums">{modelsText(b.models.length)}: {modelFacts(b)}</p>
	</header>
	<ul class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
		{#each b.models as m (m.model_key)}<li><ModelRow model={m} /></li>{/each}
	</ul>
</div>
