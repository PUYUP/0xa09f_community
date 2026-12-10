<script lang="ts">
	import WorkshopLogo from '#lib/components/workshop-logo.svelte';
	import * as Icon from '#lib/icons.js';
	import { enhance } from '$app/forms';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { roleLabel, visibilityLabel } from '#lib/workshop-roles.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	let creating = $state(false);
	const showCreate = $derived(creating || !!form?.create);
	const fmt = (iso: string) => new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' });
</script>

<svelte:head><title>Workshops · a09f</title></svelte:head>

<div class="space-y-8">
	<div class="flex flex-wrap items-center justify-between gap-4">
		<h1 class="text-3xl font-bold">Workshops</h1>
		{#if !showCreate}
			<Button size="lg" class="h-12 text-base" onclick={() => (creating = true)}><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> New workshop</Button>
		{/if}
	</div>

	{#if form?.error && !form?.create}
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
								<strong>{inv.invited_by_name || inv.invited_by_email}</strong> invited you to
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

	{#if showCreate}
		<Card.Root>
			<Card.Header>
				<Card.Title class="text-xl">New workshop</Card.Title>
				<Card.Description class="text-base">
					A shared place for your equipment, parts and log books. You can invite people afterwards.
				</Card.Description>
			</Card.Header>
			<Card.Content>
				<form method="POST" action="?/create" use:enhance class="space-y-4">
					{#if form?.create && form?.error}
						<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>
					{/if}
					<div class="space-y-2">
						<Label for="name" class="text-base">Name</Label>
						<Input id="name" name="name" maxlength={80} required value={form?.name ?? ''} class="h-12 text-lg" />
					</div>
					<div class="space-y-2">
						<Label for="description" class="text-base">Description <span class="text-muted-foreground">(optional)</span></Label>
						<Textarea id="description" name="description" maxlength={2000} rows={3} value={form?.description ?? ''} class="text-base" />
					</div>
					<div class="flex gap-2">
						<Button type="submit" size="lg" class="h-12 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Create workshop</Button>
						<Button type="button" size="lg" variant="ghost" class="h-12 text-base" onclick={() => (creating = false)}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
					</div>
				</form>
			</Card.Content>
		</Card.Root>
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
							<Card.Title class="text-xl">{w.name}</Card.Title>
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
			<p class="text-muted-foreground">You are not in any workshop yet.</p>
		{/each}
	</section>
</div>
