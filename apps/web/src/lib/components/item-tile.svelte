<!--
  An item from any workshop as a tile: cover, name, what it is and where,
  its status and its latest logbook line (a device model's or a tag's page).
-->
<script lang="ts">
	import { smallUrl } from '#lib/photo-sizes.js';
	import StatusBadge from '#lib/components/status-badge.svelte';
	import { itemHref, jobLabel, kindOf } from '#lib/assets.js';
	import type { DeviceModel } from '#lib/server/api.js';

	let { item: it }: { item: DeviceModel['items'][number] } = $props();
	const kind = $derived(kindOf(it.kind, it.vehicle_type));
	// What tells two of a model apart: a vehicle's year and engine.
	const make = $derived(it.field === 'vehicle' ? [it.year, it.engine_code].filter(Boolean).join(' · ') : '');
</script>

<a href={itemHref(it.workshop.slug, it.kind, it.id)} class="hover:bg-muted flex h-full gap-3 rounded-lg border p-3 no-underline">
	<span class="bg-muted text-muted-foreground grid size-16 shrink-0 place-items-center overflow-hidden rounded-md border">
		{#if it.cover_thumb_url}<img src={smallUrl(it.cover_thumb_url)} alt="" loading="lazy" class="size-full object-cover" />{:else}<kind.icon class="size-7" aria-hidden="true" />{/if}
	</span>
	<span class="min-w-0 flex-1 space-y-1">
		<span class="text-foreground block truncate font-semibold">{it.name}</span>
		<span class="text-muted-foreground block truncate text-sm">{jobLabel(it.kind)} · {it.workshop.name}</span>
		{#if make}<span class="text-muted-foreground block truncate font-mono text-sm">{make}</span>{/if}
		{#if it.status}<StatusBadge kind={it.kind} status={it.status} outcome={it.outcome} />{/if}
		{#if it.last_entry}<span class="text-muted-foreground line-clamp-2 block text-sm">{it.last_entry}</span>{/if}
	</span>
</a>
