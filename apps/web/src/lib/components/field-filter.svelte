<!--
  Electronics, vehicles or both, on the pages that show what everyone does.
  One choice for all of them, remembered on this device (routes/field). With
  `nothing` it also says why the list is empty.
-->
<script lang="ts">
	import { applyAction, enhance, type SubmitFunction } from '$app/forms';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import * as Icon from '#lib/icons.js';
	import { WORK_FIELDS, fieldOf } from '#lib/fields.js';

	let { nothing = false, class: cls = '' }: { nothing?: boolean; class?: string } = $props();
	const chosen = $derived(page.data.showField ?? '');
	const CHOICES = [{ value: '', label: 'All', icon: Icon.BothFields }, ...WORK_FIELDS];

	// Another field is another list: back to its first page.
	const back = $derived.by(() => {
		const u = new URL(page.url.href);
		u.searchParams.delete('before');
		u.searchParams.delete('page');
		return u.pathname + u.search;
	});
	// The page stays where it is, with its lists read again.
	const stay: SubmitFunction = () => async ({ result }) => {
		if (result.type === 'redirect') await goto(result.location, { reset: false, replace: true, refreshAll: true });
		else await applyAction(result);
	};
</script>

<div class="space-y-2 {cls}">
	<form method="POST" action="/field" use:enhance={stay} class="inline-flex max-w-full gap-1 rounded-lg border p-1" aria-label="Show electronics, vehicles or both">
		<input type="hidden" name="back" value={back} />
		{#each CHOICES as c (c.value)}
			{@const active = chosen === c.value}
			<button
				type="submit"
				name="field"
				value={c.value}
				aria-pressed={active}
				class="inline-flex h-9 min-w-0 cursor-pointer items-center justify-center gap-1.5 rounded-md px-3 text-sm font-medium sm:px-4 {active ? 'bg-secondary text-secondary-foreground' : 'text-muted-foreground hover:bg-muted hover:text-foreground'}"
			>
				<c.icon class="size-4 shrink-0" aria-hidden="true" />{c.label}
			</button>
		{/each}
	</form>
	{#if nothing && chosen}
		<p class="text-muted-foreground text-base">You are looking at {fieldOf(chosen).label.toLowerCase()} only, and there is nothing here. Choose All to see the rest.</p>
	{/if}
</div>
