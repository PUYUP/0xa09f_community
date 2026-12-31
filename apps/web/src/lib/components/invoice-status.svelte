<!-- Whether an invoice is paid (and since when), as text with a mark: never by colour alone. -->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { boughtOn as dayText } from '#lib/receipts.js';

	let { paidOn, withDay = false }: { paidOn: string; withDay?: boolean } = $props();
</script>

{#if paidOn}
	<span class="inline-flex items-center gap-1 text-sm font-medium text-green-800 dark:text-green-300"><Icon.Selected class="size-4" aria-hidden="true" />Paid{withDay ? ` on ${dayText(paidOn)}` : ''}</span>
{:else}
	<span class="inline-flex items-center gap-1.5 text-sm font-medium text-amber-800 dark:text-amber-300"><span class="size-2 rounded-full bg-amber-500" aria-hidden="true"></span>Not paid</span>
{/if}
