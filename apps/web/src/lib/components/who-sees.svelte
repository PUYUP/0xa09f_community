<!--
  Who can see an item: everyone who can see its workshop, or only the
  workshop's people. Sends people_only=1 or 0.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import type { Visibility } from '#lib/server/api.js';

	let { visibility, peopleOnly = false }: { /** the workshop's ('': not chosen yet) */ visibility: Visibility | ''; peopleOnly?: boolean } = $props();
	const everyone = $derived(
		{
			'': 'As the workshop is set: public, a09f members, or private.',
			public: 'The workshop is public: anyone can find it, also on the web.',
			members: 'The workshop is open to a09f members: anyone signed in.',
			private: 'The workshop is private now: only its people. If it opens one day, so does this.'
		}[visibility]
	);
	const CHOICES = $derived([
		{ value: '0', icon: Icon.Show, label: 'Everyone who can see the workshop', hint: everyone, on: !peopleOnly },
		{ value: '1', icon: Icon.Private, label: "Only the workshop's people", hint: 'It is not in lists, search or the feed for anyone else, and its page is not found.', on: peopleOnly }
	]);
</script>

<fieldset class="space-y-2">
	<legend class="mb-2 text-base font-medium">Who can see it</legend>
	{#each CHOICES as c (c.value)}
		<label class="has-checked:border-primary flex cursor-pointer items-start gap-3 rounded-lg border p-3">
			<input type="radio" name="people_only" value={c.value} checked={c.on} class="mt-1 size-5 shrink-0" />
			<span class="min-w-0">
				<span class="flex items-center gap-1.5 text-base font-medium"><c.icon class="size-4 shrink-0" aria-hidden="true" />{c.label}</span>
				<span class="text-muted-foreground block text-sm">{c.hint}</span>
			</span>
		</label>
	{/each}
</fieldset>
