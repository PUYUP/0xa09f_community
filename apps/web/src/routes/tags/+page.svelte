<!-- Tags: the ones used most this month, each linking to everything tagged with it. -->
<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import FieldFilter from '#lib/components/field-filter.svelte';
	import * as Icon from '#lib/icons.js';
	import { page } from '$app/state';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<Seo title="Tags" description="What people who repair and restore are tagging this month: repairs, projects, tools and the talk around them." path="/tags" />

<div class="space-y-6">
	<header class="space-y-2">
		<h1 class="flex items-center gap-2 text-2xl font-bold sm:text-3xl"><Icon.Hashtag class="text-primary size-7" aria-hidden="true" />Tags</h1>
		<p class="text-muted-foreground text-base">Used most in the last 30 days. Write a #tag in any note, logbook entry or comment, or add tags to an item.</p>
	</header>
	<FieldFilter nothing={!data.tags.length} />
	{#if data.tags.length}
		<ul class="flex flex-wrap gap-2">
			{#each data.tags as t (t.name)}
				<li>
					<a href={`/tags/${encodeURIComponent(t.name)}`} class="hover:bg-muted inline-flex h-10 items-center gap-1.5 rounded-full border px-4 text-base font-medium no-underline">
						<span class="text-primary">#</span>{t.label}<span class="text-muted-foreground text-sm tabular-nums">{t.uses}</span>
					</a>
				</li>
			{/each}
		</ul>
	{:else}
		<EmptyState icon={Icon.Hashtag} title="No tags yet this month" text={`Write a #tag in a logbook entry, like ${page.data.showField === 'vehicle' ? '#welding or #carburetor' : '#smps or #recap'}, and it shows up here.`} />
	{/if}
</div>
