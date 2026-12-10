<!--
  The "Invite someone" heading and card at the top of the Invitations tab: email, role
  (with what that role can do) and Send invitation, inline rather than in a
  dialog, so it also works without JavaScript. Only for people who manage
  members. The page must provide the `invite` action
  (workshop-actions.ts: inviteToWorkshop).
-->
<script lang="ts">
	import { page } from '$app/state';
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { assignableRoles, type Role } from '#lib/workshop-roles.js';
	import type { Workshop } from '#lib/server/api.js';

	let { workshop: w }: { workshop: Workshop } = $props();

	const grantable = $derived(assignableRoles(w.my_role));

	type ActionResult = { error?: string; invite?: boolean; email?: string; role?: Role; invited?: string } | null;
	const form = $derived(page.form as ActionResult);
	const failed = $derived(Boolean(form?.invite && form?.error));

	let role = $state<Role>('member');
	const roleHelp = $derived(grantable.find((r) => r.value === role)?.description ?? '');

	// Clear the email after a successful invitation (a toast confirms it);
	// keep it, with the error above, when the invitation is refused.
	const submit = () => async ({ result, update }: { result: { type: string }; update: (o?: { reset?: boolean }) => Promise<void> }) => {
		await update({ reset: result.type === 'success' });
		if (result.type === 'success') role = 'member';
	};

	const selectClass =
		'border-input bg-background h-11 w-full rounded-md border px-3 text-base focus-visible:ring-ring/50 focus-visible:ring-3 focus-visible:outline-none';
</script>

<section class="space-y-4" aria-labelledby="invite-title">
	<div class="space-y-1">
		<h2 id="invite-title" class="text-lg font-semibold sm:text-xl">Invite someone</h2>
		<p class="text-muted-foreground text-base">They get an email and accept after signing in with that address.</p>
	</div>

	<form method="POST" action="?/invite" use:enhance={submit} class="space-y-4 rounded-lg border p-4 sm:p-6">
		{#if failed}
			<Alert variant="destructive"><AlertDescription>{form?.error}</AlertDescription></Alert>
		{/if}
		<div class="grid gap-4 sm:grid-cols-[2fr_1fr]">
			<div class="space-y-2">
				<Label for="invite-email" class="text-base">Email</Label>
				<Input
					id="invite-email"
					name="email"
					type="email"
					required
					autocomplete="off"
					placeholder="name@example.com"
					value={failed ? (form?.email ?? '') : ''}
					class="h-11 text-base"
				/>
			</div>
			<div class="space-y-2">
				<Label for="invite-role" class="text-base">Role</Label>
				<select id="invite-role" name="role" bind:value={role} class={selectClass} aria-describedby="invite-role-help">
					{#each grantable as r (r.value)}
						<option value={r.value}>{r.label}</option>
					{/each}
				</select>
			</div>
		</div>
		<p id="invite-role-help" class="text-muted-foreground text-base">
			<span class="text-foreground font-medium">{grantable.find((r) => r.value === role)?.label}:</span> {roleHelp}
		</p>
		<Button type="submit" class="h-11 w-full text-base sm:w-auto">
			<Icon.Invite data-icon="inline-start" class="size-5" aria-hidden="true" /> Send invitation
		</Button>
	</form>
</section>
