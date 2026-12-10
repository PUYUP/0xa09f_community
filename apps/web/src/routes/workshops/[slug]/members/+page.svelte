<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { enhance } from '$app/forms';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import LeaveWorkshop from '#lib/components/leave-workshop.svelte';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import { assignableRoles, canManage, roleLabel } from '#lib/workshop-roles.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	const myRole = $derived(w.my_role);
	const grantable = $derived(assignableRoles(myRole));
	const others = $derived(data.members.filter((m) => !m.is_me));
	const fmt = (iso: string) => new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' });

	// Who the transfer dialog is about (follows the select).
	let transferTo = $state<number | undefined>(undefined);
	const transferName = $derived.by(() => {
		const m = others.find((o) => o.user_id === (transferTo ?? others[0]?.user_id));
		return m ? m.display_name || m.email : 'This member';
	});

	// Invite dialog: closes on success (a toast confirms), stays open with the
	// error and the typed email when the invitation is refused.
	let inviteOpen = $state(false);
	const inviteSubmit = () => async ({ result, update }: { result: { type: string }; update: (o?: { reset?: boolean }) => Promise<void> }) => {
		await update({ reset: result.type === 'success' });
		if (result.type === 'success') inviteOpen = false;
	};

	const selectClass =
		'border-input bg-background h-11 rounded-md border px-3 text-base focus-visible:ring-ring/50 focus-visible:ring-3 focus-visible:outline-none';
</script>

<svelte:head><title>People · {w.name} · a09f</title></svelte:head>

<div class="space-y-8">
	{#if form?.error && !form?.invite}
		<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>
	{/if}



	<section class="space-y-3" aria-labelledby="people-heading">
		<div class="flex flex-wrap items-center justify-between gap-3">
			<h2 id="people-heading" class="text-xl font-semibold">People ({data.members.length})</h2>
			{#if w.permissions.includes('manage_members')}
				<Dialog.Root bind:open={inviteOpen}>
					<Dialog.Trigger>
						{#snippet child({ props })}
							<Button {...props} size="lg" class="h-11 text-base">
								<Icon.InvitePeople data-icon="inline-start" class="size-5" aria-hidden="true" /> Invite people
							</Button>
						{/snippet}
					</Dialog.Trigger>
					<Dialog.Content class="sm:max-w-lg">
						<Dialog.Header>
							<Dialog.Title class="text-xl">Invite someone to {w.name}</Dialog.Title>
							<Dialog.Description class="text-base">
								They get an email and accept after signing in with that address.
							</Dialog.Description>
						</Dialog.Header>
						<form method="POST" action="?/invite" use:enhance={inviteSubmit} class="space-y-4">
							{#if form?.invite && form?.error}
								<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>
							{/if}
					<div class="space-y-2">
						<Label for="invite-email" class="text-base">Email</Label>
						<Input id="invite-email" name="email" type="email" required autocomplete="off" value={form?.invite && !form?.invited ? (form?.email ?? '') : ''} class="h-11 text-base" />
					</div>
					<div class="space-y-2">
						<Label for="invite-role" class="text-base">Role</Label>
						<select id="invite-role" name="role" class="{selectClass} w-full">
							{#each grantable as r (r.value)}
								<option value={r.value} selected={r.value === 'member'}>{r.label}: {r.description}</option>
							{/each}
						</select>
					</div>
							<Dialog.Footer class="gap-2">
								<Dialog.Close>
									{#snippet child({ props })}
										<Button {...props} type="button" variant="ghost" class="h-11 text-base">
											<Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel
										</Button>
									{/snippet}
								</Dialog.Close>
								<Button type="submit" class="h-11 text-base">
									<Icon.Invite data-icon="inline-start" class="size-5" aria-hidden="true" /> Send invitation
								</Button>
							</Dialog.Footer>
						</form>
					</Dialog.Content>
				</Dialog.Root>
			{/if}
		</div>
		{#if w.permissions.includes('manage_members')}
			<!-- Without JavaScript the dialog cannot open: offer the form inline. -->
			<noscript>
				<form method="POST" action="?/invite" class="grid gap-3 rounded-lg border p-4 sm:grid-cols-2">
					<div class="space-y-2">
						<Label for="invite-nojs-email" class="text-base">Email</Label>
						<Input id="invite-nojs-email" name="email" type="email" required autocomplete="off" value={form?.invite && !form?.invited ? (form?.email ?? '') : ''} class="h-11 text-base" />
					</div>
					<div class="space-y-2">
						<Label for="invite-nojs-role" class="text-base">Role</Label>
						<select id="invite-nojs-role" name="role" class="{selectClass} w-full">
							{#each grantable as r (r.value)}
								<option value={r.value} selected={r.value === 'member'}>{r.label}: {r.description}</option>
							{/each}
						</select>
					</div>
					<Button type="submit" class="h-11 text-base sm:col-span-2">Send invitation</Button>
				</form>
			</noscript>
		{/if}
		<ul class="divide-y rounded-lg border">
			{#each data.members as m (m.user_id)}
				<li class="flex flex-wrap items-center justify-between gap-3 p-4">
					<div class="min-w-0">
						<p class="truncate text-lg font-medium">
							{m.display_name || m.email}{#if m.is_me}<span class="text-muted-foreground font-normal">&nbsp;(you)</span>{/if}
						</p>
						{#if m.display_name}<p class="text-muted-foreground truncate text-sm">{m.email}</p>{/if}
						<p class="text-muted-foreground text-sm">Joined {fmt(m.joined_at)}</p>
					</div>

					<div class="flex flex-wrap items-center gap-2">
						{#if !m.is_me && canManage(myRole, m.role)}
							<form method="POST" action="?/role" use:enhance class="flex items-center gap-2">
								<input type="hidden" name="user_id" value={m.user_id} />
								<input type="hidden" name="name" value={m.display_name || m.email} />
								<label class="sr-only" for={`role-${m.user_id}`}>Role for {m.email}</label>
								<select id={`role-${m.user_id}`} name="role" class={selectClass}>
									{#each grantable as r (r.value)}
										<option value={r.value} selected={r.value === m.role}>{r.label}</option>
									{/each}
								</select>
								<Button type="submit" variant="outline" class="h-11 text-base"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Update</Button>
							</form>
							<form method="POST" action="?/remove" use:enhance>
								<input type="hidden" name="user_id" value={m.user_id} />
								<input type="hidden" name="name" value={m.display_name || m.email} />
								<ConfirmSubmit
									title={`Remove ${m.display_name || m.email}?`}
									description={`They lose access to ${w.name} straight away and are notified. Anything they made here stays on a09f.`}
									confirmLabel="Remove"
									confirmIcon={Icon.Remove}
									destructive
									variant="ghost"
									class="text-destructive h-11 text-base"
								>
									<Icon.Remove data-icon="inline-start" class="size-5" aria-hidden="true" /> Remove
								</ConfirmSubmit>
							</form>
						{:else}
							<Badge variant={m.role === 'owner' ? 'default' : 'secondary'} class="text-sm">{roleLabel(m.role)}</Badge>
						{/if}
					</div>
				</li>
			{/each}
		</ul>
	</section>

	{#if data.invitations.length}
		<section class="space-y-3" aria-labelledby="pending-heading">
			<h2 id="pending-heading" class="text-xl font-semibold">Waiting for an answer ({data.invitations.length})</h2>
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
								<Button type="submit" variant="ghost" class="text-destructive h-11 text-base"><Icon.Revoke data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel invitation</Button>
							</form>
						{/if}
					</li>
				{/each}
			</ul>
		</section>
	{/if}

	{#if w.permissions.includes('transfer_ownership') && others.length}
		<Card.Root>
			<Card.Header>
				<Card.Title class="text-xl">Transfer ownership</Card.Title>
				<Card.Description class="text-base">
					The new owner gets full control. You stay in the workshop as an admin.
				</Card.Description>
			</Card.Header>
			<Card.Content>
				<form
					method="POST"
					action="?/transfer"
					use:enhance
					class="flex flex-wrap items-end gap-3"
				>
					<div class="space-y-2">
						<Label for="transfer-to" class="text-base">New owner</Label>
						<select id="transfer-to" name="user_id" class={selectClass} bind:value={transferTo}>
							{#each others as m (m.user_id)}
								<option value={m.user_id}>{m.display_name || m.email} ({roleLabel(m.role)})</option>
							{/each}
						</select>
					</div>
					<ConfirmSubmit
						title="Transfer ownership?"
						description={`${transferName} becomes the owner of ${w.name} and gets full control. You stay as an admin. Only the new owner can give ownership back.`}
						confirmLabel="Transfer ownership"
						confirmIcon={Icon.Owner}
						class="h-11 text-base"
					>
						<Icon.Owner data-icon="inline-start" class="size-5" aria-hidden="true" /> Transfer
					</ConfirmSubmit>
				</form>
			</Card.Content>
		</Card.Root>
	{/if}

	<LeaveWorkshop workshop={w} />
</div>
