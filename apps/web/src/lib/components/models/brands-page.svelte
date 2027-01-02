<!--
  The brands people have repairs and tools of, by letter, and the models
  repaired most; electronics and vehicles are two such pages. A box narrows the list while typing; without JavaScript it
  is a search.
-->
<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import FieldTabs from '#lib/components/models/field-tabs.svelte';
	import ModelRow from '#lib/components/models/model-row.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { page } from '$app/state';
	import { breadcrumbs, siteOrigin } from '#lib/seo.js';
	import { brandHref, byLetter, modelsHref, modelsText } from '#lib/models.js';
	import type { BrandList } from '#lib/server/api.js';

	let { list }: { list: BrandList } = $props();
	const origin = $derived(siteOrigin(page.url.origin));
	const path = $derived(modelsHref(list.field));
	const vehicles = $derived(list.field === 'vehicle');
	const words = $derived(
		vehicles
			? {
					title: 'Vehicle repairs and restorations by model',
					description: 'Browse cars and motorcycles by brand, model and generation: what usually fails, the parts people replaced, what healthy ones measure, and where the manuals are.',
					intro: 'Look up what is in your garage. Each generation has its own page that adds up its repairs: what usually fails, the parts people replaced, what healthy ones measure, and where the manuals are.',
					empty: 'Give a vehicle its brand, model and generation, and it shows up here with every other one of its kind.'
				}
			: {
					title: 'Repairs by brand and model',
					description: 'Browse repairs by brand and model: what usually fails, the parts people replaced, what healthy ones measure, and where the manuals are.',
					intro: "Look up what is on your bench. A model's page adds up its repairs: what usually fails, the parts people replaced, what healthy ones measure, and where the manuals are.",
					empty: 'Give a repair or a tool its brand and model, and it shows up here with every other one of its kind.'
				}
	);
	let typed = $state('');
	const norm = (s: string) => s.toLowerCase().replace(/[^\p{L}\p{N}]+/gu, '');
	const shown = $derived(typed.trim() ? list.brands.filter((b) => b.brand_key.includes(norm(typed))) : list.brands);
	const groups = $derived(byLetter(shown));
</script>

<Seo
	title={words.title}
	description={words.description}
	{path}
	noindex={!list.brands.length}
	schema={[
		{ '@type': 'CollectionPage', name: words.title, url: `${origin}${path}`, isPartOf: { '@id': `${origin}/#website` } },
		breadcrumbs(origin, [
			{ name: 'a09f', path: '/' },
			{ name: 'Brands and models', path }
		])
	]}
/>

<div class="space-y-8">
	<header class="space-y-2">
		<h1 class="text-2xl font-bold sm:text-3xl">Brands and models</h1>
		<p class="text-muted-foreground max-w-prose text-base">{words.intro}</p>
	</header>
	<FieldTabs field={list.field} />

	{#if list.brands.length}
		<form method="GET" action="/search" role="search" class="flex max-w-xl gap-2">
			<input type="hidden" name="type" value="models" />
			<input type="hidden" name="field" value={list.field} />
			<label for="brand-search" class="sr-only">Find a brand or model</label>
			<div class="relative min-w-0 flex-1">
				<Icon.Search class="text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2" aria-hidden="true" />
				<Input id="brand-search" name="q" type="search" bind:value={typed} maxlength={200} enterkeyhint="search" autocomplete="off" placeholder="Brand or model" class="h-11 pl-10 text-base" />
			</div>
			<Button type="submit" class="h-11 text-base"><Icon.Search data-icon="inline-start" class="size-5" aria-hidden="true" /> Search</Button>
		</form>

		{#if list.top.length && !typed.trim()}
			<section class="space-y-3" aria-labelledby="top-title">
				<h2 id="top-title" class="text-lg font-semibold sm:text-xl">{vehicles ? 'Worked on most' : 'Repaired most'}</h2>
				<ul class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
					{#each list.top as m (`${m.brand_key}/${m.model_key}`)}<li><ModelRow model={m} withBrand /></li>{/each}
				</ul>
			</section>
		{/if}

		<section class="space-y-4" aria-labelledby="brands-title">
			<h2 id="brands-title" class="text-lg font-semibold sm:text-xl">All brands <span class="text-muted-foreground font-normal tabular-nums">{shown.length}</span></h2>
			{#if shown.length}
				<div class="space-y-4">
					{#each groups as g (g.letter)}
						<div class="grid grid-cols-[2.5rem_1fr] gap-x-3 border-t pt-3">
							<h3 class="text-muted-foreground text-lg font-semibold">{g.letter}</h3>
							<ul class="grid gap-x-6 gap-y-1 sm:grid-cols-2 lg:grid-cols-3">
								{#each g.brands as b (b.brand_key)}
									<li><a href={brandHref(list.field, b.brand_key)} class="flex min-h-9 items-baseline gap-2 py-1 text-base"><span class="min-w-0 font-medium break-words">{b.brand}</span><span class="text-muted-foreground shrink-0 text-sm tabular-nums">{modelsText(b.models)}</span></a></li>
								{/each}
							</ul>
						</div>
					{/each}
				</div>
			{:else}
				<p class="text-muted-foreground text-base">No brand like “{typed.trim()}”. Press Search to look for a model.</p>
			{/if}
		</section>
	{:else}
		<EmptyState icon={Icon.Model} title="No models yet" text={words.empty} />
	{/if}
</div>
