<!--
  A workshop as a card that links to it: logo, name, "by ...", description,
  then role (if you are in it), visibility and size. Used on Yours, Discover
  and profile pages so a workshop looks the same everywhere.
-->
<script lang="ts">
	import WorkshopLogo from '#lib/components/workshop-logo.svelte';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { roleLabel, visibilityLabel } from '#lib/workshop-roles.js';
	import { serviceCategoryLabel } from '#lib/services.js';
	import * as Icon from '#lib/icons.js';
	import { ownerLabel } from '#lib/people.js';
	import type { Workshop } from '#lib/server/api.js';

	let { workshop: w }: { workshop: Workshop } = $props();
</script>

<a href={`/w/${w.slug}`} class="block rounded-xl focus-visible:outline-2">
	<!-- Column layout + mt-auto: the badges always sit at the bottom, so cards
	     in a row line up whatever the description length. -->
	<Card.Root class="hover:border-primary/50 flex h-full flex-col transition-colors">
		<Card.Header>
			<div class="flex items-center gap-3">
				<WorkshopLogo workshop={w} size="md" />
				<div class="min-w-0 space-y-0.5">
					<Card.Title class="text-xl">{w.name}</Card.Title>
					{#if w.my_role === 'owner'}
						<p class="text-muted-foreground text-sm">by you</p>
					{:else if w.owner_name}
						<p class="text-muted-foreground text-sm">by {ownerLabel(w)}</p>
					{/if}
				</div>
			</div>
			{#if w.description}
				<Card.Description class="line-clamp-2 text-base" title={w.description}>{w.description}</Card.Description>
			{:else}
				<Card.Description class="text-base italic">No description provided</Card.Description>
			{/if}
		</Card.Header>
		<Card.Content class="text-muted-foreground mt-auto flex flex-wrap items-center gap-2 text-sm">
			{#if w.my_role}<Badge>{roleLabel(w.my_role)}</Badge>{/if}
			<Badge variant="outline">{visibilityLabel(w.visibility)}</Badge>
			{#if w.member_count !== undefined}
				<span>{w.member_count} {w.member_count === 1 ? 'person' : 'people'}</span>
			{/if}
			{#each w.service_categories ?? [] as c (c)}
				<Badge variant="secondary" class="gap-1"><Icon.Service class="size-3.5" aria-hidden="true" />{serviceCategoryLabel(c)}</Badge>
			{/each}
		</Card.Content>
	</Card.Root>
</a>
