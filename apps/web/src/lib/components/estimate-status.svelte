<!-- Where an estimate stands (and since when), as text with a mark: never by colour alone. -->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { boughtOn as dayText } from '#lib/receipts.js';
	import type { EstimateStatus } from '#lib/server/api.js';

	let { status, expired = false, on = '' }: { status: EstimateStatus; /** nobody answered in time */ expired?: boolean; /** the day it was sent or answered, when to be said */ on?: string } = $props();
	const since = $derived(on ? ` on ${dayText(on)}` : '');
</script>

{#if status === 'approved'}
	<span class="inline-flex items-center gap-1 text-sm font-medium text-green-800 dark:text-green-300"><Icon.Selected class="size-4" aria-hidden="true" />Approved{since}</span>
{:else if status === 'refused'}
	<span class="text-destructive inline-flex items-center gap-1 text-sm font-medium"><Icon.Failed class="size-4" aria-hidden="true" />Refused{since}</span>
{:else if expired}
	<span class="text-muted-foreground inline-flex items-center gap-1 text-sm font-medium"><Icon.Clock class="size-4" aria-hidden="true" />Expired</span>
{:else if status === 'sent'}
	<span class="inline-flex items-center gap-1.5 text-sm font-medium text-amber-800 dark:text-amber-300"><span class="size-2 rounded-full bg-amber-500" aria-hidden="true"></span>Sent{since}</span>
{:else}
	<span class="text-muted-foreground inline-flex items-center gap-1.5 text-sm font-medium"><span class="bg-muted-foreground size-2 rounded-full" aria-hidden="true"></span>Draft</span>
{/if}
