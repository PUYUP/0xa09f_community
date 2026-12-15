<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { personName } from '#lib/people.js';
	import * as Icon from '#lib/icons.js';
	import { enhance } from '$app/forms';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import LeaveWorkshop from '#lib/components/leave-workshop.svelte';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import PersonAvatar from '#lib/components/person-avatar.svelte';
	import { assignableRoles, canManage, roleLabel } from '#lib/workshop-roles.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
	const myRole = $derived(w.my_role);
	const grantable = $derived(assignableRoles(myRole));
	const others = $derived(data.members.filter((m) => !m.is_me));
	const fmt = (iso: string) => new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' });

	// Who the transfer dialog is about (follows the select).
	let transferTo = $state<number | undefined>(undefined);
	const transferName = $derived.by(() => {
		const m = others.find((o) => o.user_id === (transferTo ?? others[0]?.user_id));
		return m ? personName(m) : 'This member';
	});

	const selectClass =
		'border-input bg-background h-11 rounded-md border px-3 text-base focus-visible:ring-ring/50 focus-visible:ring-3 focus-visible:outline-none';
</script>

<Seo title={`People · ${w.name}`} description={`People of ${w.name} on a09f.`} noindex />

<div class="space-y-8">
	<section class="space-y-4" aria-label="Members">
		<ul class="divide-y rounded-lg border">
			{#each data.members as m (m.user_id)}
				<li class="flex flex-wrap items-center justify-between gap-3 p-4">
					<div class="flex min-w-0 items-center gap-3">
						<a href={`/u/${m.handle}`} class="shrink-0 rounded-full" tabindex="-1" aria-hidden="true"><PersonAvatar person={m} class="size-12 text-base" /></a>
						<div class="min-w-0">
							<p class="text-lg font-medium">
								<a href={`/u/${m.handle}`} class="hover:underline">{personName(m)}</a>{#if m.is_me}<span class="text-muted-foreground font-normal">&nbsp;(you)</span>{/if}
							</p>
							{#if m.display_name}<p class="text-muted-foreground truncate text-sm"><a href={`/u/${m.handle}`} class="underline">@{m.handle}</a></p>{/if}
							<p class="text-muted-foreground text-sm">Joined {fmt(m.joined_at)}</p>
						</div>
					</div>

					<div class="flex flex-wrap items-center gap-2">
						{#if !m.is_me && canManage(myRole, m.role)}
							<form method="POST" action="?/role" use:enhance class="flex items-center gap-2">
								<input type="hidden" name="user_id" value={m.user_id} />
								<input type="hidden" name="name" value={personName(m)} />
								<label class="sr-only" for={`role-${m.user_id}`}>Role for {personName(m)}</label>
								<select id={`role-${m.user_id}`} name="role" class={selectClass}>
									{#each grantable as r (r.value)}
										<option value={r.value} selected={r.value === m.role}>{r.label}</option>
									{/each}
								</select>
								<Button type="submit" variant="outline" class="h-11 text-base"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Update</Button>
							</form>
							<form method="POST" action="?/remove" use:enhance>
								<input type="hidden" name="user_id" value={m.user_id} />
								<input type="hidden" name="name" value={personName(m)} />
								<ConfirmSubmit
									title={`Remove ${personName(m)}?`}
									description={`They lose access to ${w.name} straight away and are notified. Anything they made here stays, credited to them.`}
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
								<option value={m.user_id}>{personName(m)} ({roleLabel(m.role)})</option>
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
