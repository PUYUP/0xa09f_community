<!--
  The generations of a vehicle's model, oldest first: how many of each, the
  years they are from and the engines they have, as the vehicles say it.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { smallUrl } from '#lib/photo-sizes.js';
	import { modelFacts, modelHref, yearsText } from '#lib/models.js';
	import type { DeviceModel } from '#lib/server/api.js';

	let { model: m }: { model: DeviceModel } = $props();
	const ENGINES = 4;
</script>

<ul class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
	{#each m.generations ?? [] as g (g.generation_key)}
		<li>
			<a href={modelHref({ ...m, generation_key: g.generation_key })} class="hover:bg-muted flex h-full items-center gap-3 rounded-lg border p-3 no-underline">
				<span class="bg-muted text-muted-foreground grid size-14 shrink-0 place-items-center overflow-hidden rounded-md border">
					{#if g.cover_thumb_url}<img src={smallUrl(g.cover_thumb_url)} alt="" loading="lazy" class="size-full object-cover" />{:else}<Icon.Car class="size-6" aria-hidden="true" />{/if}
				</span>
				<span class="min-w-0 flex-1 space-y-0.5">
					<span class="text-foreground flex flex-wrap items-baseline gap-x-2 font-semibold break-words">{g.generation}{#if yearsText(g)}{' '}<span class="text-muted-foreground text-sm font-normal tabular-nums">{yearsText(g)}</span>{/if}</span>
					<span class="text-muted-foreground block text-sm tabular-nums">{modelFacts(g)}</span>
					{#if g.engines.length}<span class="text-muted-foreground block font-mono text-sm break-words">{g.engines.slice(0, ENGINES).map((e) => e.code).join(', ')}{g.engines.length > ENGINES ? '…' : ''}</span>{/if}
				</span>
			</a>
		</li>
	{/each}
</ul>
