<!-- The numbers that say which vehicle it is, on its Details tab: only the workshop's people get them from the API. -->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { identityFields, type VehicleIdentity } from '#lib/vehicle/types.js';

	let { identity, type, editHref }: { identity: VehicleIdentity; type: string | undefined; /** '' when one may not change it */ editHref: string } = $props();
	const known = $derived(identityFields(type).filter((f) => identity[f.key]));
</script>

<section class="space-y-3 rounded-lg border p-4" aria-labelledby="identity-title">
	<div class="space-y-1">
		<h3 id="identity-title" class="flex items-center gap-2 text-lg font-semibold"><Icon.Identity class="size-5" aria-hidden="true" />Plate and numbers</h3>
		<p class="text-muted-foreground flex items-center gap-1.5 text-sm"><Icon.Private class="size-4 shrink-0" aria-hidden="true" />Only people in this workshop see this.</p>
	</div>
	{#if known.length}
		<dl class="grid gap-x-6 gap-y-2 text-base sm:grid-cols-2">
			{#each known as f (f.key)}
				<div class="min-w-0 {f.key === 'other' ? 'sm:col-span-2' : ''}">
					<dt class="text-muted-foreground text-sm">{f.label}</dt>
					<dd class="font-mono break-words whitespace-pre-line select-all">{identity[f.key]}</dd>
				</div>
			{/each}
		</dl>
	{:else}
		<p class="text-muted-foreground text-base">Not recorded yet.</p>
	{/if}
	{#if editHref && !known.length}
		<Button href={`${editHref}#identity`} variant="outline" class="h-10 w-full text-base"><Icon.Edit data-icon="inline-start" class="size-4" aria-hidden="true" /> Add numbers</Button>
	{/if}
</section>
