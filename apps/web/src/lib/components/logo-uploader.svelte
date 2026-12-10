<!--
  Settings > Logo. Pick an image, see it as it will appear (square, centre
  crop), then save: presign -> PUT straight to storage with a progress bar
  -> confirm. Removing goes through the confirmation dialog.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import WorkshopLogo from '#lib/components/workshop-logo.svelte';
	import type { Workshop } from '#lib/server/api.js';

	let { workshop: w }: { workshop: Workshop } = $props();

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
		const res = await fetch(`/workshops/${w.slug}/logo`, {
			method: 'POST',
			headers: { 'content-type': 'application/json', 'x-a09f-upload': '1' },
			body: JSON.stringify(body)
		});
		const data = (await res.json().catch(() => ({}))) as T & { message?: string };
		if (!res.ok) throw new Error(data.message ?? 'Saving the logo failed. Please try again.');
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
			await invalidateAll(); // new logo everywhere + "Logo updated." toast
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
		<WorkshopLogo workshop={w} size="lg" src={preview} />
		<div class="min-w-60 flex-1 space-y-1 text-base">
			{#if preview}
				<p class="font-medium">This is how it will look. Save it to use it.</p>
			{:else if w.logo_url}
				<p class="font-medium">Your workshop's logo.</p>
			{:else}
				<p class="font-medium">No logo yet: the initials are shown instead.</p>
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
		id="logo-file"
		type="file"
		accept="image/png,image/jpeg,image/webp"
		class="sr-only"
		onchange={choose}
		disabled={busy}
	/>

	<div class="flex flex-wrap gap-2">
		{#if preview}
			<Button size="lg" class="h-11 text-base" onclick={save} disabled={busy}>
				<Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save logo
			</Button>
			<Button variant="ghost" size="lg" class="h-11 text-base" onclick={reset} disabled={busy}>
				<Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel
			</Button>
		{:else}
			<Button variant="outline" size="lg" class="h-11 text-base" onclick={() => input?.click()}>
				<Icon.Upload data-icon="inline-start" class="size-5" aria-hidden="true" />
				{w.logo_url ? 'Choose another image' : 'Upload a logo'}
			</Button>
			{#if w.logo_url}
				<form method="POST" action="?/removeLogo" use:enhance>
					<ConfirmSubmit
						title="Remove the logo?"
						description={`${w.name} will show its initials instead. You can upload a logo again at any time.`}
						confirmLabel="Remove logo"
						confirmIcon={Icon.Delete}
						destructive
						variant="ghost"
						class="text-destructive h-11 text-base"
					>
						<Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" /> Remove logo
					</ConfirmSubmit>
				</form>
			{/if}
		{/if}
	</div>
	<noscript><p class="text-muted-foreground">Uploading a logo needs JavaScript.</p></noscript>
</div>
