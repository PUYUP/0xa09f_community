<script lang="ts">
	import { enhance } from '$app/forms';
	import { page } from '$app/state';
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import { assetSubtitle, kindOf, statusLabel, STATUSES } from '#lib/assets.js';
	import { breadcrumbs, siteOrigin, summarize } from '#lib/seo.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	const a = $derived(data.asset);
	const kind = $derived(kindOf(a.kind));
	const photos = $derived(a.photos ?? []);
	const base = $derived(`/workshops/${w.slug}/inventory`);
	const origin = $derived(siteOrigin(page.url.origin));
	const url = $derived(`${origin}${base}/${a.id}`);
	const fmt = (iso: string) => new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' });
	const step = $derived(STATUSES.findIndex((s) => s.value === a.status));
	const facts = $derived(
		[
			['Brand', a.brand],
			['Model', a.model],
			['Year', a.year ? String(a.year) : ''],
			['Serial number', a.serial]
		].filter(([, v]) => v)
	);
</script>

<!-- Devices and tools of public workshops are indexed; parts never are (members only). -->
<Seo
	title={`${a.name} · ${w.name}`}
	description={a.notes ? summarize(a.notes) : `${a.name}${assetSubtitle(a) ? ` (${assetSubtitle(a)})` : ''}, in the inventory of ${w.name} on a09f.`}
	path={`${base}/${a.id}`}
	noindex={w.visibility !== 'public' || a.kind === 'part'}
	image={photos[0]?.url}
	imageAlt={photos[0]?.caption || a.name}
	type="article"
	schema={[
		{
			'@type': 'IndividualProduct',
			'@id': `${url}#asset`,
			name: a.name,
			url,
			...(a.brand ? { brand: { '@type': 'Brand', name: a.brand } } : {}),
			...(a.model ? { model: a.model } : {}),
			...(a.year ? { productionDate: String(a.year) } : {}),
			...(a.serial ? { serialNumber: a.serial } : {}),
			...(a.notes ? { description: a.notes } : {}),
			...(photos.length ? { image: photos.map((p) => p.url) } : {})
		},
		breadcrumbs(origin, [
			{ name: 'a09f', path: '/' },
			{ name: w.name, path: `/workshops/${w.slug}` },
			{ name: 'Inventory', path: base },
			{ name: a.name, path: `${base}/${a.id}` }
		])
	]}
/>

<article class="space-y-6">
	<a href={base} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />Inventory</a>

	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="min-w-0 space-y-2">
			<h2 class="text-2xl font-bold sm:text-3xl">{a.name}</h2>
			{#if assetSubtitle(a)}<p class="text-muted-foreground text-base sm:text-lg">{assetSubtitle(a)}</p>{/if}
			<div class="flex flex-wrap gap-2">
				<Badge variant="outline"><kind.icon class="size-3.5" aria-hidden="true" />{kind.label}</Badge>
				{#if a.kind === 'device' && a.status}<Badge variant={a.status === 'done' ? 'default' : 'secondary'}>{statusLabel(a.status)}</Badge>{/if}
				{#if a.kind === 'part' && a.quantity !== undefined}<Badge variant={a.quantity === 0 ? 'destructive' : 'secondary'}>{a.quantity === 0 ? 'Out of stock' : `${a.quantity} in stock`}</Badge>{/if}
			</div>
		</div>
		{#if a.can_edit}
			<Button href={`${base}/${a.id}/edit`} variant="outline" class="h-11 text-base"><Icon.Edit data-icon="inline-start" class="size-5" aria-hidden="true" /> Edit</Button>
		{/if}
	</header>

	{#if form?.error}<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>{/if}

	<!-- Photos, each with its optional caption ("Rear panel: ..."). -->
	{#if photos.length}
		<section aria-label="Photos" class="space-y-4">
			<figure class="space-y-2">
				<a href={photos[0].url} target="_blank" rel="noopener" class="bg-muted block overflow-hidden rounded-xl">
					<img src={photos[0].url} alt={photos[0].caption || a.name} width={photos[0].width} height={photos[0].height} class="max-h-[70vh] w-full object-contain" />
				</a>
				{#if photos[0].caption}<figcaption class="text-muted-foreground text-base">{photos[0].caption}</figcaption>{/if}
			</figure>
			{#if photos.length > 1}
				<div class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
					{#each photos.slice(1) as p (p.id)}
						<figure class="space-y-1.5">
							<a href={p.url} target="_blank" rel="noopener" class="bg-muted block overflow-hidden rounded-lg">
								<img src={p.thumb_url} alt={p.caption || `${a.name}, photo`} loading="lazy" class="aspect-[4/3] w-full object-cover" />
							</a>
							{#if p.caption}<figcaption class="text-muted-foreground text-sm">{p.caption}</figcaption>{/if}
						</figure>
					{/each}
				</div>
			{/if}
		</section>
	{:else if a.can_edit}
		<a href={`${base}/${a.id}/edit#photos`} class="text-muted-foreground hover:bg-muted flex items-center justify-center gap-2 rounded-xl border border-dashed p-8 text-base">
			<Icon.AddPhotos class="size-6" aria-hidden="true" /> Add photos
		</a>
	{/if}

	<div class="grid gap-6 lg:grid-cols-[2fr_1fr]">
		<div class="space-y-6">
			{#if a.kind === 'device' && step >= 0}
				<section class="space-y-2" aria-labelledby="status-title">
					<h3 id="status-title" class="text-lg font-semibold">Repair status</h3>
					<ol class="flex flex-wrap gap-2">
						{#each STATUSES as s, i (s.value)}
							<li class="rounded-full border px-3 py-1 text-sm {i < step ? 'text-muted-foreground' : i === step ? 'bg-primary text-primary-foreground border-primary font-medium' : 'text-muted-foreground border-dashed'}" aria-current={i === step ? 'step' : undefined}>
								{s.label}
							</li>
						{/each}
					</ol>
				</section>
			{/if}
			{#if a.notes}
				<section class="space-y-2" aria-labelledby="notes-title">
					<h3 id="notes-title" class="text-lg font-semibold">Notes</h3>
					<p class="text-base whitespace-pre-line sm:text-lg">{a.notes}</p>
				</section>
			{/if}
		</div>

		<aside class="space-y-6">
			{#if facts.length}
				<dl class="divide-y rounded-lg border">
					{#each facts as [label, value] (label)}
						<div class="flex justify-between gap-4 p-3 text-base"><dt class="text-muted-foreground">{label}</dt><dd class="text-right font-medium">{value}</dd></div>
					{/each}
				</dl>
			{/if}

			{#if a.kind === 'part'}
				<section class="space-y-3 rounded-lg border p-4" aria-labelledby="stock-title">
					<h3 id="stock-title" class="text-lg font-semibold">Stock: {a.quantity}</h3>
					{#if a.can_edit}
						<form method="POST" action="?/stock" use:enhance class="space-y-3">
							{#if form?.stockError}<Alert variant="destructive"><AlertDescription>{form.stockError}</AlertDescription></Alert>{/if}
							<div class="grid grid-cols-[6rem_1fr] gap-2">
								<div class="space-y-1"><Label for="amount" class="text-sm">How many</Label><Input id="amount" name="amount" type="number" min={1} value="1" required class="h-11 text-base" /></div>
								<div class="space-y-1"><Label for="reason" class="text-sm">Why (optional)</Label><Input id="reason" name="reason" maxlength={200} placeholder="Used in the Grundig" class="h-11 text-base" /></div>
							</div>
							<div class="grid grid-cols-2 gap-2">
								<Button type="submit" name="direction" value="in" variant="outline" class="h-11 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add</Button>
								<Button type="submit" name="direction" value="out" variant="outline" class="h-11 text-base"><Icon.StockOut data-icon="inline-start" class="size-5" aria-hidden="true" /> Use</Button>
							</div>
						</form>
					{/if}
					{#if a.stock?.length}
						<h4 class="text-muted-foreground flex items-center gap-1.5 text-sm font-medium"><Icon.History class="size-4" aria-hidden="true" /> History</h4>
						<ul class="divide-y text-sm">
							{#each a.stock as m, i (i)}
								<li class="flex items-baseline justify-between gap-3 py-2">
									<span class="min-w-0"><span class="block truncate">{m.reason || (m.delta > 0 ? 'Added' : 'Used')}</span><span class="text-muted-foreground text-xs">{fmt(m.created_at)}{m.by ? ` · ${m.by}` : ''}</span></span>
									<span class="shrink-0 font-semibold tabular-nums {m.delta > 0 ? 'text-green-700 dark:text-green-400' : ''}">{m.delta > 0 ? `+${m.delta}` : m.delta}</span>
								</li>
							{/each}
						</ul>
					{/if}
				</section>
			{/if}

			{#if a.can_delete}
				<form method="POST" action="?/delete" use:enhance>
					<ConfirmSubmit
						title={`Remove ${a.name}?`}
						description="It and its photos are removed from the inventory for everyone. This cannot be undone."
						confirmLabel="Remove"
						confirmIcon={Icon.Delete}
						destructive
						variant="ghost"
						class="text-destructive h-11 w-full text-base"
					>
						<Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" /> Remove from inventory
					</ConfirmSubmit>
				</form>
			{/if}
		</aside>
	</div>
</article>
