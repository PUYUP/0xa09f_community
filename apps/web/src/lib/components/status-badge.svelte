<!--
  An item's status as a badge in lists. A repair that is done shows how it
  ended instead: only a fixed one looks finished.
-->
<script lang="ts">
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { isFinished, statusLabel } from '#lib/assets.js';
	import { outcomeOf } from '#lib/outcomes.js';

	let { kind, status, outcome: how }: { kind: string; status: string; outcome?: string } = $props();
	const outcome = $derived(kind === 'device' && status === 'done' ? outcomeOf(how) : undefined);
</script>

{#if outcome && outcome.value !== 'fixed'}
	<Badge variant="secondary"><span class="size-2 rounded-full {outcome.dot}" aria-hidden="true"></span>{outcome.label}</Badge>
{:else}
	<Badge variant={isFinished(status) && (kind !== 'device' || outcome) ? 'default' : 'secondary'}>{outcome?.label ?? statusLabel(status)}</Badge>
{/if}
