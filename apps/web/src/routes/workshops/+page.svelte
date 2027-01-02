<script lang="ts">
	import EmptyState from '#lib/components/empty-state.svelte';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import Seo from '#lib/components/seo.svelte';
	import { personName } from '#lib/people.js';
	import WorkshopCard from '#lib/components/workshop-card.svelte';
	import WorkshopsHeader from '#lib/components/workshops-header.svelte';
	import SearchSummary from '#lib/components/search-summary.svelte';
	import * as Icon from '#lib/icons.js';
	import { enhance } from '$app/forms';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { kindOf } from '#lib/assets.js';
	import { roleLabel } from '#lib/workshop-roles.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const fmt = (iso: string) => new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' });
</script>

<Seo title="My workshops" description="The workshops you are in on a09f." noindex />

<div class="space-y-8">
	<WorkshopsHeader signedIn />

	{#if form?.error}
		<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>
	{/if}

	<SearchSummary q={data.q} total={data.workshops.length} clearHref="/workshops" />

	<!-- While searching, show only the results. -->
	{#if data.invitations.length && !data.q}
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
								<ConfirmSubmit
									title={`Decline the invitation to ${inv.workshop_name}?`}
									description="The invitation is removed. To join later, you would need a new invitation."
									confirmLabel="Decline"
									confirmIcon={Icon.Cancel}
									cancelLabel="Keep it"
									destructive
									variant="outline"
									class="h-11 text-base"
								>
									<Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Decline
								</ConfirmSubmit>
							</form>
						</div>
					</Card.Content>
				</Card.Root>
			{/each}
		</section>
	{/if}

	{#if data.handovers.length && !data.q}
		<section class="space-y-3" aria-labelledby="handovers-heading">
			<h2 id="handovers-heading" class="text-xl font-semibold">Handed over to you</h2>
			{#each data.handovers as h (h.id)}
				{@const kind = kindOf(h.kind, h.vehicle_type)}
				<Card.Root class="border-primary/40">
					<Card.Content class="flex flex-wrap items-center justify-between gap-4">
						<div class="min-w-0 space-y-1">
							<p class="text-lg break-words"><strong>{h.by}</strong> hands over <strong>{h.item}</strong> <Badge variant="outline"><kind.icon class="size-3.5" aria-hidden="true" />{kind.label}</Badge></p>
							<p class="text-muted-foreground text-sm">From {h.workshop}, with its logbook. Valid until {fmt(h.expires_at)}</p>
						</div>
						<Button href={`/handovers/${h.id}`} class="h-11 text-base"><Icon.HandOver data-icon="inline-start" class="size-5" aria-hidden="true" /> Look and answer</Button>
					</Card.Content>
				</Card.Root>
			{/each}
		</section>
	{/if}

	<section class="grid gap-4 sm:grid-cols-2" aria-label="Your workshops">
		{#each data.workshops as w (w.slug)}
			<WorkshopCard workshop={w} />
		{:else}
			{#if !data.q}
				<div class="sm:col-span-2">
					<EmptyState icon={Icon.Workshop} title="No workshop yet" text="A workshop is your bench: your repairs, projects, tools and parts, alone or with friends.">
						<Button href="/workshops/new" class="h-11 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Create a workshop</Button>
						<Button href="/workshops/discover" variant="outline" class="h-11 text-base"><Icon.Discover data-icon="inline-start" class="size-5" aria-hidden="true" /> Look around</Button>
					</EmptyState>
				</div>
			{/if}
		{/each}
	</section>
</div>
