<!--
  For when there is no connection: kept on the device by the service worker,
  and shown in place of a page that cannot be reached (?from= that page).
  Write down what was done and take photos all the same: a quick log that
  waits on the device (lib/outbox) and is sent once there is a connection.
  Nothing here comes from the server, and nobody is in the kept page: who
  writes, and in which workshops, is what the device remembers.
-->
<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { toast } from 'svelte-sonner';
	import Seo from '#lib/components/seo.svelte';
	import OutboxBar from '#lib/components/outbox-bar.svelte';
	import WaitingPhotos from '#lib/components/waiting-photos.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { MAX_ENTRY_PHOTOS } from '#lib/limits.js';
	import { lastAccount, outbox, PHOTO_TYPES, type Account } from '#lib/outbox/outbox.svelte.js';
	import { writingLock } from '#lib/outbox/send.js';
	import { changeLog, type WaitingLog } from '#lib/outbox/store.js';
	import { localDay } from '#lib/receipts.js';

	let account = $state<Account | null>(null);
	let ready = $state(false);
	let online = $state(false);
	// Where one was going: an address on this site, or the home page.
	const from = $derived.by(() => {
		const f = (ready && page.url.searchParams.get('from')) || '/';
		return /^\/(?![/\\])/.test(f) ? f : '/';
	});

	// ---- the quick log being written: on the device from its first letter ------------------
	let slug = $state('');
	let text = $state('');
	let log = $state<WaitingLog | null>(null);
	let release: (() => void) | undefined; // not sent while this page holds on to it
	const photos = $derived(log ? outbox.mine.filter((p) => p.place.kind === 'log' && p.place.log === log!.id) : []);
	const workshop = $derived(account?.workshops.find((w) => w.slug === slug));

	function holdOn(id: string) {
		release?.();
		release = undefined;
		void navigator.locks?.request(writingLock(id), () => new Promise<void>((done) => (release = done)));
	}
	// A plain text, kept as paragraphs are: one for each line.
	const html = (t: string) =>
		t
			.trim()
			.split('\n')
			.map((l) => `<p>${l.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;') || '<br>'}</p>`)
			.join('');
	const plain = (h: string) => h.replace(/<br>/g, '').replace(/<\/p><p>/g, '\n').replace(/<\/?p>/g, '').replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&amp;/g, '&');

	async function keep(): Promise<WaitingLog | null> {
		if (!account || !workshop) return null;
		if (!log) {
			const id = crypto.randomUUID();
			holdOn(id);
			log = { id, user: account.user, at: Date.now(), day: localDay(), slug, workshop: workshop.name, body: '', open: true };
		}
		log = { ...log, slug, workshop: workshop.name, body: text.trim() ? html(text) : '' };
		await outbox.write($state.snapshot(log));
		return log;
	}
	let cameraInput: HTMLInputElement | undefined = $state();
	let fileInput: HTMLInputElement | undefined = $state();
	async function add(input: HTMLInputElement | undefined) {
		const files = Array.from(input?.files ?? []).slice(0, MAX_ENTRY_PHOTOS - photos.length);
		if (input) input.value = '';
		const l = files.length ? await keep() : null;
		if (!l) return;
		for (const why of await outbox.add(files, { kind: 'log', slug: l.slug, log: l.id, name: l.workshop })) toast.error(why);
	}
	async function done() {
		const l = await keep();
		if (!l) return;
		await changeLog(l.id, { open: false });
		log = null;
		text = '';
		release?.();
		release = undefined;
		toast.success(online ? 'Kept. It is being sent.' : 'Kept on this device. It is sent when you are connected.');
		void outbox.load().then(() => outbox.send());
	}

	onMount(() => {
		ready = true;
		online = navigator.onLine;
		account = lastAccount();
		const on = () => (online = navigator.onLine);
		window.addEventListener('online', on);
		window.addEventListener('offline', on);
		const stop = account ? outbox.start(account.user) : undefined;
		const remembered = localStorage.getItem('a09f:write:workshop');
		slug = (account?.workshops.find((w) => w.slug === remembered) ?? account?.workshops[0])?.slug ?? '';
		// One that was being written when the page was closed (or the camera pushed it out).
		void outbox.load().then(() => {
			const open = outbox.myLogs.findLast((l) => l.open && !l.problem && account?.workshops.some((w) => w.slug === l.slug));
			if (!open || log) return;
			holdOn(open.id);
			log = open;
			slug = open.slug;
			text = plain(open.body);
		});
		return () => {
			window.removeEventListener('online', on);
			window.removeEventListener('offline', on);
			release?.();
			stop?.();
		};
	});
</script>

<Seo title="No connection" description="Write it down now, it is sent later." noindex />

<div class="mx-auto max-w-2xl space-y-6">
	<div class="space-y-3">
		<h1 class="flex items-center gap-3 text-2xl font-bold sm:text-3xl">{#if online}<Icon.Accept class="text-primary size-7 shrink-0" aria-hidden="true" />You are connected again{:else}<Icon.Offline class="text-muted-foreground size-7 shrink-0" aria-hidden="true" />No connection{/if}</h1>
		<p class="text-muted-foreground text-lg">
			{#if online}What you kept here is being sent.{:else if account?.workshops.length}This page could not be reached. You can write down what you do all the same: it stays on this device and is sent when you are connected.{:else}This page could not be reached. Please try again when you are connected.{/if}
		</p>
		<Button href={from} data-sveltekit-reload variant={online ? 'default' : 'outline'} class="h-11 text-base"><Icon.Refresh data-icon="inline-start" class="size-5" aria-hidden="true" /> {online ? 'Go on' : 'Try again'}</Button>
	</div>

	{#if account}<div class="-mx-4"><OutboxBar loggedIn /></div>{/if}

	{#if account?.workshops.length}
		<section class="space-y-4 rounded-lg border p-4" aria-labelledby="write-title">
			<div>
				<h2 id="write-title" class="flex items-center gap-2 text-xl font-semibold"><Icon.QuickLog class="text-muted-foreground size-5" aria-hidden="true" />Quick log</h2>
				<p class="text-muted-foreground text-base">For @{account.handle}. Assign it to a repair, project or tool later, under Unfinished.</p>
			</div>
			{#if account.workshops.length > 1}
				<div class="space-y-1.5">
					<Label for="offline-workshop" class="text-base" required>Workshop</Label>
					<select id="offline-workshop" bind:value={slug} disabled={photos.length > 0} onchange={() => log && keep()} class="border-input bg-background h-11 w-full rounded-md border px-3 text-base">
						{#each account.workshops as w (w.slug)}<option value={w.slug}>{w.name}</option>{/each}
					</select>
				</div>
			{/if}
			<div class="space-y-1.5">
				<Label for="offline-text" class="text-base" optional>What did you find, measure or do?</Label>
				<Textarea id="offline-text" bind:value={text} oninput={() => keep()} rows={6} maxlength={15000} placeholder={'22:31 C12 bulging, ripple 2 V p-p on the B+ rail'} class="text-base" />
			</div>
			<div class="space-y-2">
				<div class="flex flex-wrap items-center justify-between gap-2">
					<h3 class="text-base font-medium">Photos{#if photos.length}&nbsp;<span class="text-muted-foreground font-normal">{photos.length}</span>{/if} <span class="text-muted-foreground text-sm font-normal">(optional)</span></h3>
					<div class="flex flex-wrap gap-2">
						<input bind:this={cameraInput} type="file" accept="image/*" capture="environment" class="sr-only" tabindex="-1" aria-hidden="true" onchange={() => add(cameraInput)} />
						<input bind:this={fileInput} type="file" accept={PHOTO_TYPES.join(',')} multiple class="sr-only" tabindex="-1" aria-hidden="true" onchange={() => add(fileInput)} />
						<Button type="button" variant="outline" class="h-11 text-base md:hidden" onclick={() => cameraInput?.click()}><Icon.Camera data-icon="inline-start" class="size-5" aria-hidden="true" /> Take photo</Button>
						<Button type="button" variant="outline" class="h-11 text-base" onclick={() => fileInput?.click()}><Icon.AddPhotos data-icon="inline-start" class="size-5" aria-hidden="true" /> Add photos</Button>
					</div>
				</div>
				<WaitingPhotos {photos} />
			</div>
			<div class="flex flex-wrap items-center justify-between gap-2 border-t pt-4">
				<p class="text-muted-foreground min-w-48 flex-1 text-sm">{log ? 'Kept on this device as you go.' : 'Nothing written yet.'}</p>
				<Button type="button" class="h-11 text-base" disabled={!text.trim() && !photos.length} onclick={done}><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Done</Button>
			</div>
		</section>
	{/if}
</div>
