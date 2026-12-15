<!--
  A square picture: a workshop's logo, a member's profile photo. Pick an
  image, see it as it will appear (square, centre crop), then save:
  presign -> PUT straight to storage with a progress bar -> confirm.
  Removing goes through the confirmation dialog.
-->
<script lang="ts">
	import type { Snippet } from 'svelte';
	import { enhance } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';

	let {
		endpoint,
		hasImage,
		noun,
		current,
		empty,
		removeAction,
		removeDescription,
		preview: show
	}: {
		/** the page's server route for the presign and confirm steps */
		endpoint: string;
		hasImage: boolean;
		/** "logo", "photo" */
		noun: string;
		/** what the saved picture is, e.g. "Your workshop's logo." */
		current: string;
		/** shown without a picture, e.g. "No logo yet: the initials are shown instead." */
		empty: string;
		/** the form action that removes it, e.g. "?/removeLogo" */
		removeAction: string;
		removeDescription: string;
		/** the picture as it appears, given the preview (or null for the saved one) */
		preview: Snippet<[string | null]>;
	} = $props();

	const TYPES = ['image/png', 'image/jpeg', 'image/webp'];
	const MAX_BYTES = 5 * 1024 * 1024;

	let input: HTMLInputElement | undefined = $state();
	let file = $state<File | null>(null);
	let preview = $state<string | null>(null);
	let progress = $state<number | null>(null);
	let error = $state('');
	const busy = $derived(progress !== null);

	function reset() {
		if (preview) URL.revokeObjectURL(preview);
		file = null;
		preview = null;
		progress = null;
		if (input) input.value = '';
	}

	async function choose() {
		error = '';
		const f = input?.files?.[0];
		if (!f) return;
		if (!TYPES.includes(f.type)) return fail('Choose a PNG, JPEG or WebP image.');
		if (f.size > MAX_BYTES) return fail('The image can be at most 5 MB.');
		const url = URL.createObjectURL(f);
		const readable = await new Promise<boolean>((resolve) => {
			const img = new Image();
			img.onload = () => resolve(img.naturalWidth >= 32 && img.naturalHeight >= 32);
			img.onerror = () => resolve(false);
			img.src = url;
		});
		if (!readable) {
			URL.revokeObjectURL(url);
			return fail('This image is too small (under 32 pixels) or cannot be read.');
		}
		reset();
		file = f;
		preview = url;
	}

	function fail(message: string) {
		error = message;
		if (input) input.value = '';
	}

	type Presigned = { url: string; headers: Record<string, string>; key: string };

	async function call<T>(body: Record<string, unknown>): Promise<T> {
		const res = await fetch(endpoint, {
			method: 'POST',
			headers: { 'content-type': 'application/json', 'x-a09f-upload': '1' },
			body: JSON.stringify(body)
		});
		const data = (await res.json().catch(() => ({}))) as T & { message?: string };
		if (!res.ok) throw new Error(data.message ?? `Saving the ${noun} failed. Please try again.`);
		return data;
	}

	function putFile(up: { url: string; headers: Record<string, string> }, f: File) {
		return new Promise<void>((resolve, reject) => {
			const xhr = new XMLHttpRequest(); // fetch() cannot report upload progress
			xhr.open('PUT', up.url);
			for (const [k, v] of Object.entries(up.headers)) xhr.setRequestHeader(k, v);
			xhr.upload.onprogress = (e) => {
				if (e.lengthComputable) progress = Math.round((e.loaded / e.total) * 100);
			};
			xhr.onload = () =>
				xhr.status < 300 ? resolve() : reject(new Error('The upload was refused. Please try again.'));
			xhr.onerror = () => reject(new Error('Network problem during the upload. Please try again.'));
			xhr.send(f);
		});
	}

	async function save() {
		if (!file) return;
		error = '';
		progress = 0;
		try {
			const up = await call<Presigned>({ step: 'presign', content_type: file.type, size: file.size });
			await putFile(up, file);
			progress = 100;
			await call<{ ok: boolean }>({ step: 'confirm', key: up.key });
			reset();
			await invalidateAll(); // the new picture everywhere + the toast
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
			progress = null;
		}
	}
</script>

<div class="space-y-4">
	{#if error}
		<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>
	{/if}

	<div class="flex flex-wrap items-center gap-5">
		{@render show(preview)}
		<div class="min-w-60 flex-1 space-y-1 text-base">
			{#if preview}
				<p class="font-medium">This is how it will look. Save it to use it.</p>
			{:else if hasImage}
				<p class="font-medium">{current}</p>
			{:else}
				<p class="font-medium">{empty}</p>
			{/if}
			<p class="text-muted-foreground">
				PNG, JPEG or WebP, up to 5 MB. Square pictures work best; others are cropped to a square
				from the centre.
			</p>
		</div>
	</div>

	{#if busy}
		<div class="space-y-1" role="status" aria-live="polite">
			<div class="bg-muted h-3 overflow-hidden rounded-full">
				<div class="bg-primary h-full transition-[width]" style:width={`${progress}%`}></div>
			</div>
			<p class="text-muted-foreground text-sm">{progress === 100 ? 'Processing…' : `Uploading… ${progress}%`}</p>
		</div>
	{/if}

	<input
		bind:this={input}
		type="file"
		accept="image/png,image/jpeg,image/webp"
		class="sr-only"
		aria-label={`Choose a ${noun}`}
		onchange={choose}
		disabled={busy}
	/>

	<div class="flex flex-wrap gap-2">
		{#if preview}
			<Button size="lg" class="h-11 text-base" onclick={save} disabled={busy}>
				<Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save {noun}
			</Button>
			<Button variant="ghost" size="lg" class="h-11 text-base" onclick={reset} disabled={busy}>
				<Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel
			</Button>
		{:else}
			<Button variant="outline" size="lg" class="h-11 text-base" onclick={() => input?.click()}>
				<Icon.Upload data-icon="inline-start" class="size-5" aria-hidden="true" />
				{hasImage ? 'Choose another image' : `Upload a ${noun}`}
			</Button>
			{#if hasImage}
				<form method="POST" action={removeAction} use:enhance>
					<ConfirmSubmit
						title={`Remove the ${noun}?`}
						description={removeDescription}
						confirmLabel={`Remove ${noun}`}
						confirmIcon={Icon.Delete}
						destructive
						variant="ghost"
						class="text-destructive h-11 text-base"
					>
						<Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" /> Remove {noun}
					</ConfirmSubmit>
				</form>
			{/if}
		{/if}
	</div>
	<noscript><p class="text-muted-foreground">Uploading a {noun} needs JavaScript.</p></noscript>
</div>
