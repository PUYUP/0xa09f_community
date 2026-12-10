<!--
  People tabs: "People (N)" at /members and "Pending invitations (N)" at
  /members/invitations (admins and the owner only). Each tab has its own URL
  so each list can be paginated on its own later. The invite dialog and
  action errors are shared by both tabs.
-->
<script lang="ts">
	import { page } from '$app/state';
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { assignableRoles } from '#lib/workshop-roles.js';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();
	const w = $derived(data.workshop);
	const grantable = $derived(assignableRoles(w.my_role));
	const canInvite = $derived(w.permissions.includes('manage_members'));

	// Form results come from whichever tab's action ran.
	type ActionResult = { error?: string; invite?: boolean; email?: string; invited?: string } | null;
	const form = $derived(page.form as ActionResult);

	const base = $derived(`/workshops/${w.slug}/members`);
	const tabs = $derived(
		[
			{ href: base, label: 'People', count: data.members.length, icon: Icon.People, show: true },
			{ href: `${base}/invitations`, label: 'Pending invitations', count: data.invitations.length, icon: Icon.Email, show: canInvite }
		].filter((t) => t.show)
	);

	// Invite dialog: closes on success (a toast confirms), stays open with the
	// error and the typed email when the invitation is refused.
	let inviteOpen = $state(false);
	const inviteSubmit = () => async ({ result, update }: { result: { type: string }; update: (o?: { reset?: boolean }) => Promise<void> }) => {
		await update({ reset: result.type === 'success' });
		if (result.type === 'success') inviteOpen = false;
	};

	const selectClass =
		'border-input bg-background h-11 w-full rounded-md border px-3 text-base focus-visible:ring-ring/50 focus-visible:ring-3 focus-visible:outline-none';
</script>

{#snippet inviteFields(id: string)}
	<div class="space-y-2">
		<Label for={`${id}-email`} class="text-base">Email</Label>
		<Input id={`${id}-email`} name="email" type="email" required autocomplete="off" value={form?.invite && !form?.invited ? (form?.email ?? '') : ''} class="h-11 text-base" />
	</div>
	<div class="space-y-2">
		<Label for={`${id}-role`} class="text-base">Role</Label>
		<select id={`${id}-role`} name="role" class={selectClass}>
			{#each grantable as r (r.value)}
				<option value={r.value} selected={r.value === 'member'}>{r.label}: {r.description}</option>
			{/each}
		</select>
	</div>
{/snippet}

<div class="space-y-6">
	{#if form?.error && !form?.invite}
		<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>
	{/if}

	<div class="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
		{#if tabs.length > 1}
			<nav class="tabs-row sm:flex-1" aria-label="People in this workshop">
				{#each tabs as tab (tab.href)}
					{@const active = page.url.pathname === tab.href}
					<a
						href={tab.href}
						aria-current={active ? 'page' : undefined}
						class="inline-flex flex-1 flex-col items-center gap-1 border-b-2 px-3 py-2 text-sm font-medium sm:flex-none sm:flex-row sm:gap-2 sm:px-4 sm:py-3 sm:text-base {active
							? 'border-primary text-foreground'
							: 'text-muted-foreground hover:text-foreground border-transparent'}"
					>
						<tab.icon class="size-5" aria-hidden="true" />{tab.label} ({tab.count})
					</a>
				{/each}
			</nav>
		{:else}
			<h2 class="text-xl font-semibold sm:pb-3">People ({data.members.length})</h2>
		{/if}

		{#if canInvite}
			<div class="order-first sm:order-last sm:pb-2">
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
							{@render inviteFields('invite')}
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
			</div>
		{/if}
	</div>

	{#if canInvite}
		<!-- Without JavaScript the dialog cannot open: offer the form inline. -->
		<noscript>
			<form method="POST" action="?/invite" class="grid gap-3 rounded-lg border p-4 sm:grid-cols-2">
				{@render inviteFields('invite-nojs')}
				<Button type="submit" class="h-11 text-base sm:col-span-2">Send invitation</Button>
			</form>
		</noscript>
	{/if}

	{@render children()}
</div>
