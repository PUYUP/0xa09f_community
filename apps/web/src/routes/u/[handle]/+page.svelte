<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import WorkshopLogo from '#lib/components/workshop-logo.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const p = $derived(data.profile);
	const name = $derived(p.display_name || '@' + p.handle);
	const initials = $derived(
		(p.display_name || p.handle)
			.split(/\s+/)
			.map((w) => w.replace(/[^\p{L}\p{N}]/gu, ''))
			.filter(Boolean)
			.slice(0, 2)
			.map((w) => w[0].toUpperCase())
			.join('')
	);
	const joined = $derived(new Date(p.joined_at).toLocaleDateString('en-US', { month: 'long', year: 'numeric', timeZone: 'UTC' }));
</script>

<svelte:head><title>{name} · a09f</title></svelte:head>

<div class="space-y-8">
	<header class="space-y-4">
		<div class="flex items-center gap-4">
			<div class="bg-primary text-primary-foreground flex size-20 shrink-0 items-center justify-center rounded-full text-3xl font-bold" aria-hidden="true">
				{initials}
			</div>
			<div class="min-w-0 space-y-1">
				<h1 class="text-2xl font-bold sm:text-3xl">{name}</h1>
				{#if p.display_name}<p class="text-muted-foreground text-base sm:text-lg">@{p.handle}</p>{/if}
			</div>
		</div>
		{#if p.bio}
			<p class="max-w-3xl text-base whitespace-pre-line sm:text-lg">{p.bio}</p>
		{/if}
		<p class="text-muted-foreground inline-flex items-center gap-1.5 text-base">
			<Icon.Joined class="size-5" aria-hidden="true" /> Joined {joined}
		</p>
		{#if p.is_me}
			<div>
				<Button href="/settings/profile" variant="outline" class="h-11 w-full text-base sm:w-auto">
					<Icon.EditProfile data-icon="inline-start" class="size-5" aria-hidden="true" /> Edit profile
				</Button>
			</div>
		{/if}
	</header>

	<section class="space-y-4" aria-labelledby="workshops-title">
		<h2 id="workshops-title" class="text-lg font-semibold sm:text-xl">Workshops</h2>
		{#if p.workshops.length === 0}
			<p class="text-muted-foreground rounded-lg border border-dashed p-6 text-center text-base">
				{p.is_me ? 'Your workshops are private, so they are not listed here.' : 'No workshops to show.'}
			</p>
		{:else}
			<div class="grid gap-4 sm:grid-cols-2">
				{#each p.workshops as w (w.slug)}
					<a href={`/workshops/${w.slug}`} class="block rounded-xl focus-visible:outline-2">
						<Card.Root class="hover:border-primary/50 h-full transition-colors">
							<Card.Header>
								<div class="flex items-center gap-3">
									<WorkshopLogo workshop={w} size="md" />
									<Card.Title class="text-xl">{w.name}</Card.Title>
								</div>
								{#if w.description}
									<Card.Description class="line-clamp-2 text-base">{w.description}</Card.Description>
								{/if}
							</Card.Header>
						</Card.Root>
					</a>
				{/each}
			</div>
		{/if}
	</section>
</div>
