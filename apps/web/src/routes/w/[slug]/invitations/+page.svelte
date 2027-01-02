<script lang="ts">
	import EmptyState from '#lib/components/empty-state.svelte';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import Seo from '#lib/components/seo.svelte';
	import { personName } from '#lib/people.js';
	import InviteCard from '#lib/components/invite-card.svelte';
	import { page } from '$app/state';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { assignableRoles, roleLabel } from '#lib/workshop-roles.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
	const grantable = $derived(assignableRoles(w.my_role));
	// Errors from cancelling an invitation (invite errors show in the card).
	const revokeError = $derived.by(() => {
		const f = page.form as { error?: string; invite?: boolean } | null;
		return f?.error && !f.invite ? f.error : '';
	});
	const fmt = (iso: string) => new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' });
</script>

<Seo title={`Invitations · ${w.name}`} description={`Invitations of ${w.name} on a09f.`} noindex />

<div class="space-y-8">
	<InviteCard workshop={w} />

	<section class="space-y-4" aria-labelledby="pending-title">
		<h2 id="pending-title" class="text-lg font-semibold sm:text-xl">Waiting for an answer</h2>
		{#if revokeError}
			<Alert variant="destructive"><AlertDescription>{revokeError}</AlertDescription></Alert>
		{/if}
		{#if data.invitations.length === 0}
			<EmptyState compact icon={Icon.Email} title="No invitations waiting" text="Invite someone above: a friend who repairs or restores too, or whoever shares your workshop." />
		{:else}
			<ul class="divide-y rounded-lg border">
				{#each data.invitations as inv (inv.id)}
					<li class="flex flex-wrap items-center justify-between gap-3 p-4">
						<div>
							<p class="text-lg">{inv.email} <Badge variant="outline">{roleLabel(inv.role)}</Badge></p>
							<p class="text-muted-foreground text-sm">
								Invited by {personName({ display_name: inv.invited_by_name, handle: inv.invited_by_handle })} · valid until {fmt(inv.expires_at)}
							</p>
						</div>
						{#if grantable.some((r) => r.value === inv.role)}
							<form method="POST" action="?/revoke" use:enhance>
								<input type="hidden" name="id" value={inv.id} />
								<input type="hidden" name="email" value={inv.email} />
								<ConfirmSubmit
									title={`Cancel the invitation to ${inv.email}?`}
									description="The invitation link stops working. You can invite them again later."
									confirmLabel="Cancel invitation"
									confirmIcon={Icon.Revoke}
									cancelLabel="Keep it"
									destructive
									variant="ghost"
									class="text-destructive h-11 text-base"
								>
									<Icon.Revoke data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel invitation
								</ConfirmSubmit>
							</form>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	</section>
</div>
