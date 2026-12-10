<script lang="ts">
	import { personName } from '#lib/people.js';
	import WorkshopLogo from '#lib/components/workshop-logo.svelte';
	import * as Icon from '#lib/icons.js';
	import { enhance } from '$app/forms';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { roleLabel, visibilityLabel } from '#lib/workshop-roles.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const fmt = (iso: string) => new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' });
</script>

<svelte:head><title>Workshops · a09f</title></svelte:head>

<div class="space-y-8">
	<div class="flex flex-wrap items-center justify-between gap-4">
		<h1 class="text-2xl font-bold sm:text-3xl">Workshops</h1>
		<Button href="/workshops/new" size="lg" class="h-12 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> New workshop</Button>
	</div>

	{#if form?.error}
		<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>
	{/if}

	{#if data.invitations.length}
		<section class="space-y-3" aria-labelledby="invites-heading">
			<h2 id="invites-heading" class="text-xl font-semibold">Invitations for you</h2>
			{#each data.invitations as inv (inv.id)}
				<Card.Root class="border-primary/40">
					<Card.Content class="flex flex-wrap items-center justify-between gap-4">
						<div class="space-y-1">
							<p class="text-lg">
								<strong>{personName({ display_name: inv.invited_by_name, handle: inv.invited_by_handle })}</strong> invited you to
								<strong>{inv.workshop_name}</strong> as <Badge variant="secondary">{roleLabel(inv.role)}</Badge>
							</p>
							<p class="text-muted-foreground text-sm">Valid until {fmt(inv.expires_at)}</p>
						</div>
						<div class="flex gap-2">
							<form method="POST" action="?/accept" use:enhance>
								<input type="hidden" name="id" value={inv.id} />
								<Button type="submit" size="lg" class="h-11 text-base"><Icon.Accept data-icon="inline-start" class="size-5" aria-hidden="true" /> Accept</Button>
							</form>
							<form method="POST" action="?/decline" use:enhance>
								<input type="hidden" name="id" value={inv.id} />
								<Button type="submit" size="lg" variant="outline" class="h-11 text-base"><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Decline</Button>
							</form>
						</div>
					</Card.Content>
				</Card.Root>
			{/each}
		</section>
	{/if}

	<section class="grid gap-4 sm:grid-cols-2" aria-label="Your workshops">
		{#each data.workshops as w (w.slug)}
			<a href={`/workshops/${w.slug}`} class="block rounded-xl focus-visible:outline-2">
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
									<p class="text-muted-foreground text-sm">by {w.owner_name}</p>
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
						<span>{w.member_count} {w.member_count === 1 ? 'person' : 'people'}</span>
					</Card.Content>
				</Card.Root>
			</a>
		{:else}
			<p class="text-muted-foreground">
				You are not in any workshop yet. <a class="underline" href="/workshops/new">Create one</a>.
			</p>
		{/each}
	</section>
</div>
