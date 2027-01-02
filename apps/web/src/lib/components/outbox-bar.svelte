<!--
  A line below the header while something waits on this device (lib/outbox):
  how much and why, Send now, and all of it in a dialog, which needs no
  connection. Photos an open form shows itself are not repeated while they
  are simply being sent.
-->
<script lang="ts">
	// Nobody is logged in: only how much waits, not what (the device may be shared).
	import * as Icon from '#lib/icons.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import WaitingPhotos from '#lib/components/waiting-photos.svelte';
	import { outbox } from '#lib/outbox/outbox.svelte.js';
	import type { WaitingLog } from '#lib/outbox/store.js';
	import { plainText } from '#lib/richtext.js';

	let { loggedIn }: { loggedIn: boolean } = $props();

	const waits = $derived(outbox.state !== 'sending' && outbox.state !== 'idle');
	const photos = $derived(waits || !loggedIn ? outbox.mine : outbox.elsewhere);
	const logs = $derived(outbox.myLogs);
	const problems = $derived(photos.filter((p) => p.problem).length + logs.filter((l) => l.problem).length);
	const total = $derived(photos.length + logs.length);
	const counted = (n: number, one: string) => (n === 0 ? '' : n === 1 ? `a ${one}` : `${n} ${one}s`);
	const things = $derived([counted(logs.length, 'quick log'), counted(photos.length, 'photo')].filter(Boolean).join(' and '));
	const Things = $derived(things.charAt(0).toUpperCase() + things.slice(1));
	const are = $derived(total === 1 ? 'is' : 'are');
	const text = $derived(
		!loggedIn
			? `${Things} ${are} waiting on this device. Log in to send ${total === 1 ? 'it' : 'them'}.`
			: outbox.state === 'connection'
				? `No connection. ${Things} ${are} kept on this device, and sent when you are connected again.`
				: outbox.state === 'login'
					? `${Things} ${are} waiting on this device. Log in again to send ${total === 1 ? 'it' : 'them'}.`
					: outbox.state === 'server'
						? `a09f does not answer right now. ${Things} ${are} kept on this device, and sent as soon as it does.`
						: problems
							? `${problems === 1 ? 'Something' : `${problems} things`} on this device could not be sent.`
							: `Sending ${things}…`
	);
	let open = $state(false);
	$effect(() => {
		if (!total) open = false;
	});
	let removing = $state<WaitingLog | null>(null);
	const ofLog = (l: WaitingLog) => outbox.mine.filter((p) => p.place.kind === 'log' && p.place.log === l.id).length;
</script>

{#if total}
	<aside class="mx-auto mt-4 w-full max-w-5xl px-4 print:hidden" aria-label="Waiting on this device">
		<div class="flex flex-wrap items-center gap-x-3 gap-y-2 rounded-lg border px-4 py-3 text-base">
			<span class="size-2.5 shrink-0 rounded-full {problems ? 'bg-red-600' : waits || !loggedIn ? 'bg-amber-500' : 'bg-green-600'}" aria-hidden="true"></span>
			<p class="min-w-48 flex-1" role="status">{text}</p>
			<div class="flex flex-wrap gap-2">
				{#if loggedIn}<Button type="button" variant="outline" class="h-10 text-base" onclick={() => (open = true)}><Icon.List data-icon="inline-start" class="size-4" aria-hidden="true" /> See {total === 1 ? 'it' : 'them'}</Button>{/if}
				{#if !loggedIn || outbox.state === 'login'}
					<Button href="/login" data-sveltekit-reload class="h-10 text-base"><Icon.LogIn data-icon="inline-start" class="size-4" aria-hidden="true" /> Log in</Button>
				{:else if waits}
					<Button type="button" class="h-10 text-base" onclick={() => outbox.send()}><Icon.Send data-icon="inline-start" class="size-4" aria-hidden="true" /> Send now</Button>
				{/if}
			</div>
		</div>
	</aside>
{/if}

<Dialog.Root bind:open>
	<Dialog.Content showCloseButton={false} class="flex max-h-[85svh] flex-col gap-3 p-4 sm:max-w-xl">
		<Dialog.Header>
			<Dialog.Title class="text-xl">Waiting on this device</Dialog.Title>
			<Dialog.Description class="text-base">Not on a09f yet. It is sent by itself, each thing once, even if this page is closed and opened again.</Dialog.Description>
		</Dialog.Header>
		<div class="min-h-0 flex-1 space-y-3 overflow-y-auto">
			{#if logs.length}
				<ul class="divide-y rounded-lg border" aria-label="Quick logs">
					{#each logs as l (l.id)}
						{@const n = ofLog(l)}
						<li class="space-y-1 p-3">
							<p class="text-base font-medium break-words">Quick log in {l.workshop}{#if n}<span class="text-muted-foreground font-normal">, with {n} {n === 1 ? 'photo' : 'photos'}</span>{/if}</p>
							{#if plainText(l.body)}<p class="text-muted-foreground line-clamp-3 text-sm break-words whitespace-pre-line">{plainText(l.body)}</p>{/if}
							{#if l.problem}<p class="text-destructive text-sm">{l.problem}</p>{/if}
							<div class="flex flex-wrap gap-1">
								{#if l.problem}<Button type="button" variant="ghost" class="h-8 gap-1 px-2 text-sm" onclick={() => outbox.retry(l.id)}><Icon.Refresh class="size-4" aria-hidden="true" /> Try again</Button>{/if}
								<Button type="button" variant="ghost" class="text-destructive ml-auto h-8 gap-1 px-2 text-sm" onclick={() => (removing = l)}><Icon.Delete class="size-4" aria-hidden="true" /> Remove</Button>
							</div>
						</li>
					{/each}
				</ul>
			{/if}
			<WaitingPhotos photos={outbox.mine} where label="Photos" />
		</div>
		<Dialog.Footer>
			<Button type="button" variant="outline" class="h-11 w-full text-base sm:w-auto" onclick={() => (open = false)}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Close</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Remove this quick log?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">It is only on this device: its text{removing && ofLog(removing) ? ` and ${ofLog(removing)} ${ofLog(removing) === 1 ? 'photo' : 'photos'}` : ''} are removed and never sent. This cannot be undone.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action
				variant="destructive"
				class="h-11 text-base"
				onclick={() => {
					if (removing) void outbox.removeLog(removing.id);
					removing = null;
				}}><Icon.Delete class="size-5" aria-hidden="true" />Remove</AlertDialog.Action
			>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
