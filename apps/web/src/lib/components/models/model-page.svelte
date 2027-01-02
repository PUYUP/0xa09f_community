<!--
  A model across a09f, for whoever has one on the bench: what usually goes
  wrong and what fixed it, the parts people replaced and where, what healthy
  ones measure, and manuals on public websites; then the questions people
  asked about it, every repair (and tool) of it the reader may see, and the
  latest logbook entries. All of it is added up from the repairs.

  A vehicle's model has such a page per generation, and this one without a
  generation lists them: what fails on an E30 is never mixed with an E36's.
  Below the list come only the vehicles that do not say which one they are.
-->
<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import { breadcrumbs, siteOrigin, summarize } from '#lib/seo.js';
	import * as Icon from '#lib/icons.js';
	import FollowButton from '#lib/components/follow-button.svelte';
	import LogEntryCard from '#lib/components/log-entry-card.svelte';
	import Generations from '#lib/components/vehicle/generations.svelte';
	import ItemTile from '#lib/components/item-tile.svelte';
	import StatusBadge from '#lib/components/status-badge.svelte';
	import { itemHref } from '#lib/assets.js';
	import { timeAgo } from '#lib/format.js';
	import { brandHref, generationsText, measuredText, modelHref, modelName, modelsHref, repairsText, yearsText } from '#lib/models.js';
	import { byPlace, limitsText } from '#lib/readings.js';
	import type { DeviceModel } from '#lib/server/api.js';

	let { model: m }: { model: DeviceModel } = $props();
	const title = $derived(modelName(m));
	const vehicle = $derived(m.field === 'vehicle');
	// A vehicle's model whatever its generation, with generations to choose from.
	const overview = $derived(!m.generation_key && !!m.generations?.length);
	const others = $derived(m.generation_key ? (m.generations ?? []).filter((g) => g.generation_key !== m.generation_key) : []);
	const loose = $derived(m.items.length); // those that do not say their generation
	const brands = $derived(vehicle ? 'Vehicle brands and models' : 'Brands and models');
	const origin = $derived(siteOrigin(page.url.origin));
	const path = $derived(modelHref(m));
	const modelPage = $derived(modelHref({ ...m, generation_key: '' }));
	const stats = $derived(
		[
			{ label: m.repairs === 1 ? 'repair' : 'repairs', n: m.repairs },
			{ label: m.projects === 1 ? 'project' : 'projects', n: m.projects },
			{ label: 'fixed', n: m.fixed },
			{ label: 'not fixed', n: m.not_fixed },
			{ label: m.tools === 1 ? 'in a workshop as a tool' : 'in workshops as tools', n: m.tools },
			{ label: m.workshops === 1 ? 'workshop' : 'workshops', n: m.workshops }
		].filter((s) => s.n > 0)
	);
	const itemsTitle = $derived(overview ? 'Generation not given' : ['Repairs', m.projects && 'projects', m.tools && 'tools'].filter(Boolean).join(m.projects && m.tools ? ', ' : ' and '));
	const readingLines = $derived(m.readings.reduce((n, s) => n + s.rows.length, 0));
	// What the page has, as links into it and for its title in search results.
	const sections = $derived(
		[
			{ id: 'generations', label: 'Generations', n: overview ? (m.generations ?? []).length : 0 },
			{ id: 'faults', label: 'Common faults', n: m.faults.length },
			{ id: 'parts', label: 'Parts replaced', n: m.parts.length },
			{ id: 'readings', label: 'Readings', n: readingLines },
			{ id: 'manuals', label: 'Manuals', n: m.links.length },
			{ id: 'questions', label: 'Questions', n: m.problems.length },
			{ id: 'items', label: itemsTitle, n: m.items.length }
		].filter((s) => s.n > 0)
	);
	const has = $derived([m.faults.length && 'common faults', m.parts.length && 'parts replaced', m.readings.length && 'readings', m.links.length && 'manuals'].filter(Boolean) as string[]);
	const list = (xs: string[]) => (xs.length < 2 ? xs.join('') : `${xs.slice(0, -1).join(', ')} and ${xs.at(-1)}`);
	const description = $derived(
		summarize(
			overview
				? `${title} by generation: ${(m.generations ?? [])
						.slice(0, 6)
						.map((g) => `${g.generation}${yearsText(g) ? ` (${yearsText(g)})` : ''}`)
						.join(', ')}. What usually fails on each, the parts people replaced and what healthy ones measure.`
			: m.faults.length
				? `${title}: ${m.faults
						.slice(0, 3)
						.map((f) => f.what.replace(/\s+/g, ' ').replace(/[.\s]+$/, ''))
						.join('. ')}. ${list(['common faults', ...has.filter((x) => x !== 'common faults')])} from ${repairsText(m.repairs)}.`
				: `${title}: ${m.repairs ? `${repairsText(m.repairs)} logged on a09f` : 'on a09f'}${m.problems.length ? ', the problems people had and what fixed them' : ''}.`
		)
	);
	const caseLines = (c: DeviceModel['faults'][number]['cases'][number]) =>
		([['Symptom', c.symptom], ['Cause', c.cause], ['Fix', c.fix], [c.outcome === 'partly_fixed' ? 'What is left' : 'Why not', c.reason]] as [string, string | undefined][]).filter(([, v]) => v);
	const host = (u: string) => new URL(u).hostname.replace(/^www\./, '');
	const heading = 'flex items-center gap-2 text-lg font-semibold sm:text-xl scroll-mt-24';
</script>

<Seo
	title={overview ? `${title} repairs and restorations by generation` : has.length ? `${title}: ${list(has)}` : `${title} ${vehicle ? 'repairs and restorations' : 'repairs'}`}
	{description}
	{path}
	noindex={overview && (m.generations ?? []).length < 2 && !loose}
	schema={[
		{ '@type': 'CollectionPage', name: `${title} repairs`, url: `${origin}${path}`, isPartOf: { '@id': `${origin}/#website` }, dateModified: m.updated_at },
		breadcrumbs(origin, [
			{ name: 'a09f', path: '/' },
			{ name: brands, path: modelsHref(m.field) },
			{ name: m.brand, path: brandHref(m.field, m.brand_key) },
			...(m.generation_key ? [{ name: `${m.brand} ${m.model}`, path: modelPage }] : []),
			{ name: title, path }
		])
	]}
/>

{#snippet faultCase(c: DeviceModel['faults'][number]['cases'][number])}
	<div class="space-y-2">
		<dl class="space-y-1.5 text-base">
			{#each caseLines(c) as [label, text] (label)}
				<div class="sm:grid sm:grid-cols-[6rem_1fr] sm:gap-3">
					<dt class="text-muted-foreground text-sm sm:pt-0.5">{label}</dt>
					<dd class="break-words whitespace-pre-line">{text}</dd>
				</div>
			{/each}
		</dl>
		<p class="text-muted-foreground flex flex-wrap items-center gap-x-2 gap-y-1 text-sm">
			<a href={itemHref(c.item.workshop.slug, c.item.kind, c.item.id)} class="underline">{c.item.name}</a><span>{c.item.workshop.name}</span>
			{#if c.status}<StatusBadge kind="device" status={c.status} outcome={c.outcome} />{/if}
		</p>
	</div>
{/snippet}

<div class="space-y-8">
	<header class="space-y-2">
		<nav aria-label="Breadcrumb" class="text-muted-foreground flex flex-wrap items-center gap-1.5 text-sm">
			<a href={modelsHref(m.field)}>{brands}</a><Icon.Next class="size-3.5" aria-hidden="true" /><a href={brandHref(m.field, m.brand_key)}>{m.brand}</a>{#if m.generation_key}<Icon.Next class="size-3.5" aria-hidden="true" /><a href={modelPage}>{m.model}</a>{/if}
		</nav>
		<h1 class="text-2xl font-bold sm:text-3xl">{title}</h1>
		{#if stats.length}
			<p class="text-muted-foreground flex flex-wrap gap-x-4 gap-y-1 text-base">
				{#each stats as s (s.label)}<span><span class="text-foreground font-semibold tabular-nums">{s.n}</span> {s.label}</span>{/each}
			</p>
		{/if}
		{#if vehicle && (m.year_from || m.engines?.length)}
			<dl class="flex flex-wrap gap-x-6 gap-y-1 text-base">
				{#if yearsText(m)}<div class="flex items-baseline gap-2"><dt class="text-muted-foreground text-sm">{m.year_from === m.year_to ? 'Year' : 'Years'}</dt><dd class="font-medium tabular-nums">{yearsText(m)}</dd></div>{/if}
				{#if m.engines?.length}
					<div class="flex min-w-0 flex-wrap items-baseline gap-x-2"><dt class="text-muted-foreground text-sm">{m.engines.length === 1 ? 'Engine' : 'Engines'}</dt>
						{#each m.engines as e (e.code)}<dd class="font-mono font-medium break-all">{e.code}{#if e.vehicles > 1}<span class="text-muted-foreground ml-1 font-sans text-sm font-normal tabular-nums">×{e.vehicles}</span>{/if}</dd>{/each}
					</div>
				{/if}
			</dl>
			<p class="text-muted-foreground text-sm">As the vehicles on a09f say it, not from a catalog.</p>
		{/if}
		<FollowButton follow={m.follow} what={{ of: 'model', brand: m.brand_key, model: m.model_key, generation: m.generation_key ?? '', field: m.field }} name={title} class="pt-1" />
		{#if sections.length > 2}
			<nav aria-label="On this page" class="flex flex-wrap gap-x-4 gap-y-1 pt-2 text-base">
				{#each sections as s (s.id)}<a href={`#${s.id}`} class="underline">{s.label} <span class="text-muted-foreground tabular-nums">{s.n}</span></a>{/each}
			</nav>
		{/if}
	</header>

	{#if overview}
		<section class="space-y-3" aria-labelledby="generations">
			<h2 id="generations" class={heading}><Icon.Model class="text-primary size-5" aria-hidden="true" />{generationsText((m.generations ?? []).length)}</h2>
			<p class="text-muted-foreground max-w-prose text-base">What fails on one says little about the next, so each has its own page.</p>
			<Generations model={m} />
		</section>
	{/if}

	{#if m.faults.length}
		<section class="space-y-3" aria-labelledby="faults">
			<h2 id="faults" class={heading}><Icon.Fault class="text-primary size-5" aria-hidden="true" />Common faults</h2>
			<p class="text-muted-foreground max-w-prose text-base">What was wrong, and what was done, as each repair says it. The fault found most often comes first.</p>
			<ul class="space-y-3">
				{#each m.faults as f (f.cases[0].item.id)}
					<li class="space-y-3 rounded-lg border p-3 sm:p-4">
						{#if f.repairs > 1}<p class="text-base font-semibold"><span class="tabular-nums">{f.repairs}</span> repairs found this</p>{/if}
						{@render faultCase(f.cases[0])}
						{#if f.repairs > 1}
							<details class="group">
								<summary class="text-primary inline-flex min-h-9 cursor-pointer list-none items-center gap-1.5 text-base font-medium [&::-webkit-details-marker]:hidden">
									<Icon.Expand class="size-4 transition-transform group-open:rotate-180" aria-hidden="true" />{f.repairs === 2 ? 'The other one' : `The other ${f.repairs - 1}`}
								</summary>
								<ul class="mt-2 space-y-3 border-l-2 pl-3 sm:pl-4">
									{#each f.cases.slice(1) as c (c.item.id)}<li>{@render faultCase(c)}</li>{/each}
								</ul>
							</details>
						{/if}
					</li>
				{/each}
			</ul>
		</section>
	{/if}

	{#if m.parts.length}
		<section class="space-y-3" aria-labelledby="parts">
			<h2 id="parts" class={heading}><Icon.Part class="text-primary size-5" aria-hidden="true" />Parts people replaced</h2>
			<p class="text-muted-foreground max-w-prose text-base">From {m.parts_from === 1 ? 'the repair that lists its parts' : `the ${m.parts_from} repairs that list their parts`}.</p>
			<div class="overflow-x-auto rounded-lg border">
				<table class="w-full text-left text-base">
					<thead class="text-muted-foreground border-b text-sm">
						<tr>
							<th class="px-3 py-2 font-medium">Part</th>
							<th class="px-3 py-2 font-medium">Where</th>
							<th class="w-20 px-3 py-2 text-right font-medium">Repairs</th>
						</tr>
					</thead>
					<tbody class="divide-y">
						{#each m.parts as p, i (i)}
							<tr>
								<th scope="row" class="px-3 py-2 align-top font-normal">
									<span class="font-medium break-words">{p.name || 'Taken out'}</span>
									{#if p.part_number}<span class="text-muted-foreground block font-mono text-sm break-all">{p.part_number}</span>{/if}
									{#if p.removed?.length}<span class="text-muted-foreground block text-sm break-words">{p.name ? 'instead of ' : ''}{p.removed.join(', ')}</span>{/if}
								</th>
								<td class="px-3 py-2 align-top break-words">{p.places?.join(', ') ?? ''}</td>
								<td class="px-3 py-2 text-right align-top tabular-nums">{p.repairs}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</section>
	{/if}

	{#if m.readings.length}
		<section class="space-y-3" aria-labelledby="readings">
			<h2 id="readings" class={heading}><Icon.Readings class="text-primary size-5" aria-hidden="true" />What healthy ones measure</h2>
			<p class="text-muted-foreground max-w-prose text-base">The middle value after the work, or as found when it was fine, with the lowest and highest. Before is what was measured where the work changed it.</p>
			{#each m.readings as s, si (si)}
				<div class="overflow-x-auto rounded-lg border">
					<table class="w-full text-left text-base">
						<caption class="px-3 py-2 text-left font-semibold">{s.name}</caption>
						<thead class="text-muted-foreground border-y text-sm">
							<tr>
								<th class="px-3 py-2 font-medium">Measured</th>
								<th class="w-1/3 px-2 py-2 text-right font-medium sm:px-3">Healthy</th>
								<th class="w-1/4 px-2 py-2 text-right font-medium sm:px-3">Before</th>
							</tr>
						</thead>
						{#each byPlace(s.rows) as g, gi (gi)}
							<tbody class="divide-y border-b last:border-b-0">
								{#if g.place}<tr class="bg-muted"><th scope="rowgroup" colspan="3" class="px-3 py-1.5 font-semibold">{g.place}</th></tr>{/if}
								{#each g.rows as r, ri (ri)}
									<tr>
										<th scope="row" class="px-3 py-2 align-top font-normal break-words">
											{r.label}
											{#if limitsText(r)}<span class="text-muted-foreground block text-sm tabular-nums" title={r.reference || undefined}>{limitsText(r)}</span>{/if}
										</th>
										<td class="px-2 py-2 text-right align-top tabular-nums sm:px-3">
											{#if r.healthy}{measuredText(r.healthy, r.unit)}{#if r.healthy.repairs > 1}<span class="text-muted-foreground block text-sm">{r.healthy.repairs} measured</span>{/if}{:else}<span class="text-muted-foreground">–</span>{/if}
										</td>
										<td class="text-muted-foreground px-2 py-2 text-right align-top tabular-nums sm:px-3">{r.before ? measuredText(r.before, r.unit) : '–'}</td>
									</tr>
								{/each}
							</tbody>
						{/each}
					</table>
				</div>
			{/each}
		</section>
	{/if}

	{#if m.links.length}
		<section class="space-y-3" aria-labelledby="manuals">
			<h2 id="manuals" class={heading}><Icon.Document class="text-primary size-5" aria-hidden="true" />Manuals and schematics</h2>
			<ul class="divide-y rounded-lg border">
				{#each m.links as l (l.url)}
					<li class="flex items-start gap-3 p-3">
						<Icon.WebLink class="text-muted-foreground mt-0.5 size-5 shrink-0" aria-hidden="true" />
						<div class="min-w-0 flex-1">
							<a href={l.url} target="_blank" rel="noopener noreferrer nofollow ugc" class="text-base break-words underline">{l.title}<Icon.External class="ml-1 inline size-3.5 align-baseline" aria-hidden="true" /><span class="sr-only">(opens in a new tab)</span></a>
							<p class="text-muted-foreground text-sm break-words">{host(l.url)}, from <a href={itemHref(l.item.workshop.slug, l.item.kind, l.item.id)} class="underline">{l.item.name}</a></p>
						</div>
					</li>
				{/each}
			</ul>
		</section>
	{/if}

	{#if m.problems.length}
		<section class="space-y-3" aria-labelledby="questions">
			<h2 id="questions" class={heading}><Icon.HelpWanted class="size-5 text-amber-600" aria-hidden="true" />Asked and answered</h2>
			<ul class="space-y-3">
				{#each m.problems as p (p.id)}
					<li class="space-y-2 rounded-lg border p-3 sm:p-4">
						<p class="text-muted-foreground text-sm">
							<a href={itemHref(p.item.workshop.slug, p.item.kind, p.item.id)}>{p.item.name}</a> · {p.item.workshop.name} · <time datetime={p.asked_at}>{timeAgo(p.asked_at)}</time>
						</p>
						<p class="text-base whitespace-pre-line break-words">{p.note}</p>
						{#if p.open}
							<a href={p.url} class="inline-flex items-center gap-1.5 rounded-full bg-amber-500/15 px-3 py-1 text-sm font-semibold text-amber-900 no-underline dark:text-amber-200"><Icon.HelpWanted class="size-4" aria-hidden="true" />Still looking for help: answer it</a>
						{:else}
							<div class="rounded-md border border-green-600/30 bg-green-600/5 px-3 py-2 text-sm">
								<p class="font-medium text-green-800 dark:text-green-300"><Icon.Selected class="mr-1 inline size-4 align-[-3px]" aria-hidden="true" />Solved{#if p.helped}{' '}with help from {p.helped.by}{/if}</p>
								{#if p.helped?.body}<p class="mt-1 line-clamp-4 break-words">“{p.helped.body}”</p>{/if}
								<a href={p.helped?.url ?? p.url} class="mt-1 inline-block text-sm font-medium">See the thread</a>
							</div>
						{/if}
					</li>
				{/each}
			</ul>
		</section>
	{/if}

	{#if m.items.length}
	<section class="space-y-3" aria-labelledby="items">
		<h2 id="items" class={heading}>{itemsTitle}</h2>
		{#if overview}<p class="text-muted-foreground max-w-prose text-base">{loose === 1 ? 'This one does' : 'These do'} not say which generation {loose === 1 ? 'it is' : 'they are'}. Yours? Choose Edit on its page and fill in Generation: it is then counted with its own kind.</p>{/if}
		<ul class="grid grid-cols-1 gap-3 sm:grid-cols-2">
			{#each m.items as it (it.id)}
				<li><ItemTile item={it} /></li>
			{/each}
		</ul>
		{#if !m.faults.length && m.repairs && !overview}
			<p class="text-muted-foreground max-w-prose text-base">Repairs that say their symptom, cause and fix add up to the common faults of this model. Have one on the bench? Write those three lines in its repair summary.</p>
		{/if}
	</section>
	{/if}

	{#if others.length}
		<section class="space-y-3" aria-labelledby="others">
			<h2 id="others" class={heading}>Other generations of the {m.brand} {m.model}</h2>
			<Generations model={{ ...m, generations: others }} />
		</section>
	{/if}

	{#if m.entries.length}
		<section class="space-y-3" aria-labelledby="entries">
			<h2 id="entries" class={heading}>Latest from the logbooks</h2>
			<ul class="space-y-3">
				{#each m.entries as e (e.id)}<li><LogEntryCard entry={e} slug={e.workshop_slug ?? ''} /></li>{/each}
			</ul>
		</section>
	{/if}
</div>
