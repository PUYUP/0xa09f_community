<!--
  What left this workshop: who has it now, and what is on offer.
-->
<script lang="ts">
	import EmptyState from '#lib/components/empty-state.svelte';
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { kindOf } from '#lib/assets.js';
	import type { HandedOver } from '#lib/server/api.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
	const list = $derived(data.list);
	const base = $derived(`/w/${w.slug}/handed-over`);
	const day = (iso?: string) => (iso ? new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' }) : '');
	const what = (h: HandedOver) =>
		h.status === 'pending'
			? `Offered to ${h.to} by ${h.by}, open until ${day(h.expires_at)}`
			: h.status === 'moved'
				? `Moved to ${h.to_workshop ?? 'another workshop'} by ${h.by} on ${day(h.answered_at)}`
				: `Accepted by ${h.to}${h.to_workshop ? `, into ${h.to_workshop}` : ''}, on ${day(h.answered_at)}`;
</script>

<Seo title={`Handed over · ${w.name}`} description="What went from this workshop to another." noindex />

<div class="space-y-5">
	<div class="space-y-1">
		<h2 class="flex items-center gap-2 text-xl font-semibold sm:text-2xl"><Icon.HandOver class="text-muted-foreground size-6" aria-hidden="true" />Handed over</h2>
		<p class="text-muted-foreground text-base">What went to another workshop with its history, and what is on offer. Only the workshop's people see this list.</p>
	</div>
	{#if data.older}<p class="text-muted-foreground text-sm">Older ones. <a href={base} class="underline">Back to the newest</a></p>{/if}
	{#if list.handovers.length}
		<ul class="divide-y rounded-lg border">
			{#each list.handovers as h (h.id)}
				{@const kind = kindOf(h.kind, h.vehicle_type)}
				<li class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 p-3">
					<div class="min-w-0 space-y-0.5">
						<p class="flex items-center gap-2 text-base font-medium"><kind.icon class="text-muted-foreground size-4 shrink-0" aria-hidden="true" />{#if h.url}<a href={h.url} class="min-w-0 break-words underline">{h.item}</a>{:else}<span class="min-w-0 break-words">{h.item}</span>{/if}</p>
						<p class="text-muted-foreground text-sm break-words">{what(h)}</p>
					</div>
					{#if h.status === 'pending'}<Badge variant="outline" class="border-amber-500/60"><span class="size-2 rounded-full bg-amber-500" aria-hidden="true"></span>On offer</Badge>{/if}
				</li>
			{/each}
		</ul>
		{#if list.has_more}
			<Button href={`${base}?before=${list.handovers[list.handovers.length - 1].id}`} variant="outline" class="h-11 text-base"><Icon.Expand data-icon="inline-start" class="size-5" aria-hidden="true" /> Show older ones</Button>
		{/if}
	{:else}
		<EmptyState icon={Icon.HandOver} title="Nothing handed over" text="An item can go to another workshop with its history: open its Details and choose Move or hand over." />
	{/if}
</div>
