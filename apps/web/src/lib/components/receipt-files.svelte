<!--
  Adding photos and PDFs of a receipt: each uploads at once (presign -> PUT
  straight to the store, with progress). On the form of a new receipt they
  are sent with it (file_key, file_name); with receiptId they go on that
  receipt as soon as they are there. Needs JavaScript.
-->
<script module lang="ts">
	export type ReceiptUpload = { id: number; name: string; size: number; progress: number; key?: string; error?: string };
	let nextId = 0;
</script>

<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import * as Icon from '#lib/icons.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { MAX_RECEIPT_FILE_BYTES, MAX_RECEIPT_FILES } from '#lib/limits.js';
	import { fileSize } from '#lib/receipts.js';

	let {
		slug,
		uploads = $bindable([]),
		have = 0,
		receiptId = 0
	}: {
		slug: string;
		uploads?: ReceiptUpload[];
		/** how many the receipt has already */
		have?: number;
		receiptId?: number;
	} = $props();

	const TYPES = ['image/png', 'image/jpeg', 'image/webp', 'application/pdf'];
	let input: HTMLInputElement | undefined = $state();
	let note = $state('');
	const left = $derived(MAX_RECEIPT_FILES - have - uploads.length);

	async function post<T>(url: string, body: Record<string, unknown>): Promise<T> {
		const res = await fetch(url, { method: 'POST', headers: { 'content-type': 'application/json', 'x-a09f-upload': '1' }, body: JSON.stringify(body) });
		const data = (await res.json().catch(() => ({}))) as T & { message?: string };
		if (!res.ok) throw new Error(data.message ?? 'The upload failed. Please try again.');
		return data;
	}

	function put(up: { url: string; headers: Record<string, string> }, f: File, item: ReceiptUpload) {
		return new Promise<void>((resolve, reject) => {
			const xhr = new XMLHttpRequest(); // fetch() cannot report upload progress
			xhr.open('PUT', up.url);
			for (const [k, v] of Object.entries(up.headers)) xhr.setRequestHeader(k, v);
			xhr.upload.onprogress = (e) => e.lengthComputable && (item.progress = Math.round((e.loaded / e.total) * 95));
			xhr.onload = () => (xhr.status < 300 ? resolve() : reject(new Error('The upload was refused. Please try again.')));
			xhr.onerror = () => reject(new Error('Network problem during the upload. Please try again.'));
			xhr.send(f);
		});
	}

	async function upload(f: File, item: ReceiptUpload) {
		try {
			const up = await post<{ url: string; headers: Record<string, string>; key: string }>(`/w/${slug}/receipts/upload`, { content_type: f.type, size: f.size });
			await put(up, f, item);
			if (receiptId) {
				await post(`/w/${slug}/receipts/${receiptId}/files`, { key: up.key, name: f.name });
				await invalidateAll();
				uploads = uploads.filter((u) => u.id !== item.id);
				toast.success(`${f.name} added.`);
			} else {
				item.key = up.key;
			}
		} catch (e) {
			item.error = e instanceof Error ? e.message : String(e);
		}
	}

	async function choose() {
		const files = Array.from(input?.files ?? []);
		if (input) input.value = '';
		note = files.length > left ? `A receipt can have at most ${MAX_RECEIPT_FILES} photos and PDFs.` : '';
		const started: Promise<void>[] = [];
		for (const f of files.slice(0, Math.max(0, left))) {
			uploads.push({ id: nextId++, name: f.name, size: f.size, progress: 0 });
			const item = uploads[uploads.length - 1];
			if (!TYPES.includes(f.type)) item.error = 'Choose a photo (PNG, JPEG or WebP) or a PDF.';
			else if (f.size > MAX_RECEIPT_FILE_BYTES) item.error = 'Larger than 15 MB.';
			else started.push(upload(f, item));
		}
		await Promise.all(started);
	}

	let removing = $state<ReceiptUpload | null>(null);
	function remove() {
		uploads = uploads.filter((u) => u.id !== removing?.id);
		removing = null;
	}
</script>

<div class="space-y-2">
	{#if uploads.length}
		<ul class="divide-y rounded-lg border" aria-label="Photos and PDFs being added">
			{#each uploads as u (u.id)}
				<li class="flex items-center gap-3 p-2.5">
					{#if u.key}
						<input type="hidden" name="file_key" value={u.key} />
						<input type="hidden" name="file_name" value={u.name} />
					{/if}
					<Icon.Attachment class="text-muted-foreground size-5 shrink-0" aria-hidden="true" />
					<div class="min-w-0 flex-1 space-y-1">
						<div class="flex items-baseline justify-between gap-2">
							<span class="min-w-0 truncate text-sm font-medium">{u.name}</span>
							{#if u.size}<span class="text-muted-foreground shrink-0 text-xs tabular-nums">{fileSize(u.size)}</span>{/if}
						</div>
						{#if u.error}
							<p class="text-destructive text-sm" role="alert">{u.error}</p>
						{:else if !u.key}
							<div class="bg-muted h-1.5 w-full overflow-hidden rounded-full" role="progressbar" aria-valuenow={u.progress} aria-valuemin={0} aria-valuemax={100} aria-label={`Uploading ${u.name}`}>
								<div class="bg-primary h-full transition-[width]" style:width={`${u.progress}%`}></div>
							</div>
						{/if}
					</div>
					{#if u.key || u.error}
						<Button type="button" variant="ghost" class="text-destructive h-9 shrink-0 px-2 text-sm" onclick={() => (removing = u)}>
							<Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> Remove
						</Button>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
	<Button id="receipt-files-add" type="button" variant="outline" class="h-11 w-full text-base sm:w-auto" disabled={left <= 0} onclick={() => input?.click()}>
		<Icon.UploadDocument data-icon="inline-start" class="size-5" aria-hidden="true" /> Add photo or PDF
	</Button>
	<p class="text-muted-foreground text-sm">Up to 15 MB each. Only the workshop's people see them.</p>
	{#if note}<p class="text-destructive text-sm" role="alert">{note}</p>{/if}
	<noscript><p class="text-muted-foreground text-sm">Adding photos and PDFs needs JavaScript.</p></noscript>
	<input bind:this={input} type="file" accept={TYPES.join(',')} multiple class="sr-only" tabindex="-1" aria-label="Photos and PDFs of the receipt" onchange={choose} />
</div>

<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Remove {removing?.name}?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">It is taken off this list; it has not been saved yet.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={remove}><Icon.Delete class="size-5" aria-hidden="true" />Remove</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
