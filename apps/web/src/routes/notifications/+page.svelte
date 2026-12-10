<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { enhance } from '$app/forms';
	import { Button } from '#lib/components/ui/button/index.js';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	// Keep the current tab across form actions: "?/bulk" alone would drop
	// ?filter=all and reload the Unread list after deleting on the All tab.
	const act = (name: string) => (data.filter === 'all' ? `?filter=all&/${name}` : `?/${name}`);

	const tabs = [
		{ value: 'unread', label: 'Unread', href: '/notifications', icon: Icon.Inbox },
		{ value: 'all', label: 'All', href: '/notifications?filter=all', icon: Icon.List }
	];
</script>

<svelte:head><title>Notifications · a09f</title></svelte:head>

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-4">
		<h1 class="text-3xl font-bold">Notifications</h1>
		<div class="flex flex-wrap gap-2">
			{#if data.unreadCount > 0}
				<form method="POST" action={act('readAll')} use:enhance>
					<Button type="submit" variant="outline" size="lg" class="h-11 text-base"><Icon.MarkAllRead data-icon="inline-start" class="size-5" aria-hidden="true" /> Mark all as read</Button>
				</form>
			{/if}
			<Button href="/settings/notifications" variant="ghost" size="lg" class="h-11 text-base"><Icon.EmailSettings data-icon="inline-start" class="size-5" aria-hidden="true" /> Email settings</Button>
		</div>
	</div>

	<nav class="flex gap-1 border-b" aria-label="Which notifications">
		{#each tabs as tab (tab.value)}
			{@const active = data.filter === tab.value}
			<a
				href={tab.href}
				aria-current={active ? 'page' : undefined}
				class="-mb-px inline-flex items-center gap-2 border-b-2 px-4 py-3 text-base font-medium {active
					? 'border-primary text-foreground'
					: 'text-muted-foreground hover:text-foreground border-transparent'}"
			>
				<tab.icon class="size-5" aria-hidden="true" />{tab.label}{#if tab.value === 'unread' && data.unreadCount}&nbsp;({data.unreadCount}){/if}
			</a>
		{/each}
	</nav>

	{#if form?.error}
		<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>
	{/if}

	{#if data.notifications.length === 0}
		<p class="text-muted-foreground py-8 text-center text-lg">
			{data.filter === 'unread' ? 'You are all caught up. Nothing new.' : 'No notifications yet.'}
		</p>
	{:else}
		<!-- One form for the checkboxes and bulk buttons (works without JavaScript). -->
		<form id="bulk" method="POST" action={act('bulk')} use:enhance></form>

		<ul class="divide-y rounded-lg border">
			{#each data.notifications as n (n.ids.join(','))}
				<li class="flex items-start gap-3 p-4 {n.read ? '' : 'bg-primary/5'}">
					<input
						type="checkbox"
						form="bulk"
						name="ids"
						value={n.ids.join(',')}
						class="mt-1.5 size-5 shrink-0"
						aria-label={`Select: ${n.text}`}
					/>
					<div class="min-w-0 flex-1">
						<form method="POST" action="?/open">
							<input type="hidden" name="ids" value={n.ids.join(',')} />
							<input type="hidden" name="url" value={n.url} />
							<button type="submit" class="text-left text-lg hover:underline {n.read ? '' : 'font-semibold'}">
								{#if !n.read}<span class="sr-only">Unread: </span>{/if}{n.text}
							</button>
						</form>
						<p class="text-muted-foreground text-sm">{n.ago}</p>
					</div>
					{#if !n.read}
						<span class="bg-primary mt-2.5 size-2.5 shrink-0 rounded-full" aria-hidden="true"></span>
					{/if}
				</li>
			{/each}
		</ul>

		<div class="flex flex-wrap items-center gap-2">
			<span class="text-muted-foreground text-base">With the ticked ones:</span>
			<Button type="submit" form="bulk" name="action" value="read" variant="outline" class="h-11 text-base"><Icon.MarkRead data-icon="inline-start" class="size-5" aria-hidden="true" /> Mark as read</Button>
			<Button type="submit" form="bulk" name="action" value="unread" variant="outline" class="h-11 text-base"><Icon.MarkUnread data-icon="inline-start" class="size-5" aria-hidden="true" /> Mark as unread</Button>
			<ConfirmSubmit
				form="bulk"
				name="action"
				value="delete"
				title="Delete the ticked notifications?"
				description="They are removed for good. This does not undo anything they were about."
				confirmLabel="Delete"
				confirmIcon={Icon.Delete}
				destructive
				class="text-destructive h-11 text-base"
			>
				<Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" /> Delete
			</ConfirmSubmit>
		</div>
	{/if}
</div>
