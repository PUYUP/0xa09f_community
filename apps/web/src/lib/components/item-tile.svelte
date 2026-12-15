<!--
  An item from any workshop as a tile: cover, name, what it is and where,
  its status and its latest logbook line (a device model's or a tag's page).
-->
<script lang="ts">
	import { smallUrl } from '#lib/photo-sizes.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { itemHref, jobLabel, kindOf, statusLabel, isFinished } from '#lib/assets.js';
	import type { DeviceModel } from '#lib/server/api.js';

	let { item: it }: { item: DeviceModel['items'][number] } = $props();
	const kind = $derived(kindOf(it.kind));
</script>

<a href={itemHref(it.workshop.slug, it.kind, it.id)} class="hover:bg-muted flex h-full gap-3 rounded-lg border p-3 no-underline">
	<span class="bg-muted text-muted-foreground grid size-16 shrink-0 place-items-center overflow-hidden rounded-md border">
		{#if it.cover_thumb_url}<img src={smallUrl(it.cover_thumb_url)} alt="" loading="lazy" class="size-full object-cover" />{:else}<kind.icon class="size-7" aria-hidden="true" />{/if}
	</span>
	<span class="min-w-0 flex-1 space-y-1">
		<span class="text-foreground block truncate font-semibold">{it.name}</span>
		<span class="text-muted-foreground block truncate text-sm">{jobLabel(it.kind)} · {it.workshop.name}</span>
		{#if it.status}<Badge variant={isFinished(it.status) ? 'default' : 'secondary'}>{statusLabel(it.status)}</Badge>{/if}
		{#if it.last_entry}<span class="text-muted-foreground line-clamp-2 block text-sm">{it.last_entry}</span>{/if}
	</span>
</a>
