<script lang="ts">
	import EmptyState from '#lib/components/empty-state.svelte';
	import { page } from '$app/state';
	import { scrollTabs } from '#lib/tabs.js';
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { onMount, tick } from 'svelte';
	import { enhance } from '$app/forms';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	// Keep the current tab across form actions: "?/bulk" alone would drop
	// ?filter=all and reload the Unread list after deleting on the All tab.
	const act = (name: string) => (data.filter === 'all' ? `?filter=all&/${name}` : `?/${name}`);

	// Selection for the bulk actions (Select all needs JavaScript; without it
	// the boxes still post normally and the server explains an empty choice).
	let selected = $state<string[]>([]);
	let mounted = $state(false);
	let selectAllBox: HTMLInputElement | undefined = $state();
	onMount(() => (mounted = true));
	const allKeys = $derived(data.notifications.map((n) => n.ids.join(',')));
	const allSelected = $derived(allKeys.length > 0 && allKeys.every((k) => selected.includes(k)));
	const someSelected = $derived(selected.length > 0 && !allSelected);
	$effect(() => {
		if (selectAllBox) selectAllBox.indeterminate = someSelected;
	});
	function toggleAll() {
		selected = allSelected ? [] : [...allKeys];
	}
	// After an action the list reloads: start with nothing ticked.
	const afterBulk = () => async ({ update }: { update: () => Promise<void> }) => {
		await update();
		selected = [];
	};
	const noneTicked = $derived(mounted && selected.length === 0);

	// The Actions menu submits the bulk form with the chosen action.
	let bulkForm: HTMLFormElement | undefined = $state();
	let bulkAction = $state('');
	let confirmDelete = $state(false);
	async function runBulk(action: 'read' | 'unread' | 'delete') {
		bulkAction = action;
		await tick();
		bulkForm?.requestSubmit();
	}

	const tabs = [
		{ value: 'unread', label: 'Unread', href: '/notifications', icon: Icon.Inbox },
		{ value: 'all', label: 'All', href: '/notifications?filter=all', icon: Icon.List }
	];
</script>

<Seo title="Notifications" description="Your notifications on a09f." noindex />

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-4">
		<h1 class="text-2xl font-bold sm:text-3xl">Notifications</h1>
		<div class="flex flex-wrap gap-2">
			{#if data.unreadCount > 0}
				<form method="POST" action={act('readAll')} use:enhance>
					<Button type="submit" variant="outline" size="lg" class="h-11 text-base"><Icon.MarkAllRead data-icon="inline-start" class="size-5" aria-hidden="true" /> Mark all as read</Button>
				</form>
			{/if}
			<Button href="/following" variant="ghost" size="lg" class="h-11 text-base"><Icon.Following data-icon="inline-start" class="size-5" aria-hidden="true" /> Following</Button>
			<Button href="/settings/notifications" variant="ghost" size="lg" class="h-11 text-base"><Icon.EmailSettings data-icon="inline-start" class="size-5" aria-hidden="true" /> Email settings</Button>
		</div>
	</div>

	<nav class="tabs-row" use:scrollTabs={page.url.pathname + page.url.search} aria-label="Which notifications">
		{#each tabs as tab (tab.value)}
			{@const active = data.filter === tab.value}
			<a
				href={tab.href}
				aria-current={active ? 'page' : undefined}
				class="inline-flex flex-1 flex-col items-center gap-1 border-b-2 px-3 py-2 text-xs font-medium sm:flex-none sm:flex-row sm:gap-2 sm:px-4 sm:py-3 sm:text-base {active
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
		<EmptyState icon={Icon.Bell} title={data.filter === 'unread' ? 'You are all caught up' : 'No notifications yet'} text={data.filter === 'unread' ? 'Nothing new. Replies, help requests, invitations and news of what you follow show up here.' : 'Replies to your comments, help requests in your workshops, invitations and news of what you follow show up here.'} />
	{:else}
		<!-- One form for the checkboxes and bulk buttons (works without JavaScript). -->
		<form id="bulk" method="POST" action={act('bulk')} use:enhance={afterBulk} bind:this={bulkForm}>
			{#if mounted}<input type="hidden" name="action" value={bulkAction} />{/if}
		</form>

		<!-- Actions sit above the list and stay in view while scrolling. -->
		<div
			class="bg-background/95 sticky top-(--header-offset) z-10 transition-[top] duration-300 motion-reduce:transition-none -mx-1 flex flex-wrap items-center gap-2 border-b px-1 py-3 backdrop-blur"
			role="toolbar"
			aria-label="Actions for the ticked notifications"
		>
			{#if mounted}
				<label class="hover:bg-muted inline-flex h-11 cursor-pointer items-center gap-2 rounded-md pr-3 pl-2 text-base font-medium">
					<input
						bind:this={selectAllBox}
						type="checkbox"
						class="size-5"
						checked={allSelected}
						onchange={toggleAll}
					/>
					{allSelected ? 'Unselect all' : 'Select all'}
				</label>
				<span class="text-muted-foreground mr-2 text-base" aria-live="polite">
					{selected.length ? `${selected.length} selected` : 'Tick notifications to act on them'}
				</span>
			{:else}
				<span class="text-muted-foreground text-base">With the ticked ones:</span>
			{/if}
			{#if mounted}
				<div class="ml-auto">
					<DropdownMenu.Root>
						<DropdownMenu.Trigger disabled={noneTicked}>
							{#snippet child({ props })}
								<Button {...props} variant="outline" class="h-11 text-base" disabled={noneTicked}>
									Actions
									<Icon.Expand data-icon="inline-end" class="size-4" aria-hidden="true" />
								</Button>
							{/snippet}
						</DropdownMenu.Trigger>
						<DropdownMenu.Content align="end" class="min-w-56">
							<DropdownMenu.Label class="text-muted-foreground text-sm font-normal">
								With {selected.length} selected
							</DropdownMenu.Label>
							<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => runBulk('read')}>
								<Icon.MarkRead class="size-5" aria-hidden="true" /> Mark as read
							</DropdownMenu.Item>
							<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => runBulk('unread')}>
								<Icon.MarkUnread class="size-5" aria-hidden="true" /> Mark as unread
							</DropdownMenu.Item>
							<DropdownMenu.Separator />
							<DropdownMenu.Item variant="destructive" class="py-2.5 text-base" onSelect={() => (confirmDelete = true)}>
								<Icon.Delete class="size-5" aria-hidden="true" /> Delete
							</DropdownMenu.Item>
						</DropdownMenu.Content>
					</DropdownMenu.Root>
				</div>

				<AlertDialog.Root bind:open={confirmDelete}>
					<AlertDialog.Content>
						<AlertDialog.Header>
							<AlertDialog.Title class="text-xl">
								{selected.length > 1 ? `Delete ${selected.length} notifications?` : 'Delete the ticked notification?'}
							</AlertDialog.Title>
							<AlertDialog.Description class="text-base">
								They are removed for good. This does not undo anything they were about.
							</AlertDialog.Description>
						</AlertDialog.Header>
						<AlertDialog.Footer>
							<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
							<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={() => runBulk('delete')}>
								<Icon.Delete class="size-5" aria-hidden="true" /> Delete
							</AlertDialog.Action>
						</AlertDialog.Footer>
					</AlertDialog.Content>
				</AlertDialog.Root>
			{:else}
				<!-- Without JavaScript: plain buttons (a menu needs JavaScript). -->
				<Button type="submit" form="bulk" name="action" value="read" variant="outline" class="h-11 text-base"><Icon.MarkRead data-icon="inline-start" class="size-5" aria-hidden="true" /> Mark as read</Button>
				<Button type="submit" form="bulk" name="action" value="unread" variant="outline" class="h-11 text-base"><Icon.MarkUnread data-icon="inline-start" class="size-5" aria-hidden="true" /> Mark as unread</Button>
				<Button type="submit" form="bulk" name="action" value="delete" variant="outline" class="text-destructive h-11 text-base"><Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" /> Delete</Button>
			{/if}
		</div>

		<ul class="divide-y rounded-lg border">
			{#each data.notifications as n (n.ids.join(','))}
				<li class="flex items-start gap-3 p-4 {n.read ? '' : 'bg-primary/5'}">
					<input
						type="checkbox"
						form="bulk"
						name="ids"
						value={n.ids.join(',')}
						bind:group={selected}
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

	{/if}
	<!-- A page at a time: older ones on the next page, a way back to the newest. -->
	{#if data.nextBefore || data.before}
		<nav class="flex flex-wrap items-center justify-between gap-3" aria-label="More notifications">
			{#if data.before}
				<a href={data.filter === 'all' ? '/notifications?filter=all' : '/notifications'} class="inline-flex h-11 items-center gap-2 rounded-md border px-4 text-base font-medium hover:bg-muted"><Icon.Previous class="size-5" aria-hidden="true" />Newest</a>
			{:else}<span></span>{/if}
			{#if data.nextBefore}
				<a href={`/notifications?${data.filter === 'all' ? 'filter=all&' : ''}before=${data.nextBefore}`} class="inline-flex h-11 items-center gap-2 rounded-md border px-4 text-base font-medium hover:bg-muted">Older notifications<Icon.Next class="size-5" aria-hidden="true" /></a>
			{/if}
		</nav>
	{/if}
</div>
