<script lang="ts">
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { assignableRoles, roleLabel } from '#lib/workshop-roles.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
	const grantable = $derived(assignableRoles(w.my_role));
	const fmt = (iso: string) => new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' });
</script>

<svelte:head><title>Pending invitations · {w.name} · a09f</title></svelte:head>

<section aria-label="Pending invitations">
	{#if data.invitations.length === 0}
		<p class="text-muted-foreground py-8 text-center text-lg">
			No invitations are waiting for an answer. Use "Invite people" to send one.
		</p>
	{:else}
		<ul class="divide-y rounded-lg border">
			{#each data.invitations as inv (inv.id)}
				<li class="flex flex-wrap items-center justify-between gap-3 p-4">
					<div>
						<p class="text-lg">{inv.email} <Badge variant="outline">{roleLabel(inv.role)}</Badge></p>
						<p class="text-muted-foreground text-sm">
							Invited by {inv.invited_by_name || inv.invited_by_email} · valid until {fmt(inv.expires_at)}
						</p>
					</div>
					{#if grantable.some((r) => r.value === inv.role)}
						<form method="POST" action="?/revoke" use:enhance>
							<input type="hidden" name="id" value={inv.id} />
							<input type="hidden" name="email" value={inv.email} />
							<Button type="submit" variant="ghost" class="text-destructive h-11 text-base">
								<Icon.Revoke data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel invitation
							</Button>
						</form>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
</section>
