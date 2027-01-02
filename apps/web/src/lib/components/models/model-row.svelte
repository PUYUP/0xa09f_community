<!-- A model in a list: its picture, name and what there is of it. -->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { smallUrl } from '#lib/photo-sizes.js';
	import { modelFacts, modelHref } from '#lib/models.js';
	import type { ModelSummary } from '#lib/server/api.js';

	let { model: m, withBrand = false }: { model: ModelSummary; withBrand?: boolean } = $props();
</script>

<a href={modelHref(m)} class="hover:bg-muted flex h-full items-center gap-3 rounded-lg border p-3 no-underline">
	<span class="bg-muted text-muted-foreground grid size-14 shrink-0 place-items-center overflow-hidden rounded-md border">
		{#if m.cover_thumb_url}<img src={smallUrl(m.cover_thumb_url)} alt="" loading="lazy" class="size-full object-cover" />{:else if m.field === 'vehicle'}<Icon.Car class="size-6" aria-hidden="true" />{:else}<Icon.Model class="size-6" aria-hidden="true" />{/if}
	</span>
	<span class="min-w-0 flex-1 space-y-0.5">
		<span class="text-foreground block font-semibold break-words">{withBrand ? `${m.brand} ` : ''}{m.model}</span>
		<span class="text-muted-foreground block text-sm tabular-nums">{modelFacts(m)}</span>
	</span>
</a>
