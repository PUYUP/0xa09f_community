<!--
  Attachments for a logbook entry being written or edited: "Attach" uploads
  each file at once (presign -> PUT straight to the store, with progress) and
  emits hidden inputs (attachment_key, attachment_name) when saved.
-->
<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as Icon from '#lib/icons.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { ATTACHMENT_ACCEPT, ATTACHMENT_EXTENSIONS, MAX_ENTRY_ATTACHMENTS, MAX_LOG_ATTACHMENT_BYTES } from '#lib/limits.js';

	export type LogAttachmentUpload = { id: number; name: string; size: number; progress: number; key?: string; error?: string };

	let {
		slug,
		assetId,
		uploads = $bindable([]),
		room = MAX_ENTRY_ATTACHMENTS,
		inputId = 'log-attachment-input',
		empty = '',
		buttonClass = 'h-10 w-32 shrink-0 justify-center px-2 text-sm sm:w-36 sm:px-3 sm:text-base',
		buttonLabel = '',
		showHeader = true,
		children
	}: {
		slug: string;
		assetId: number;
		uploads: LogAttachmentUpload[];
		room?: number;
		inputId?: string;
		empty?: string;
		buttonClass?: string;
		buttonLabel?: string;
		/** false when the parent form provides its own Attach button (e.g. log-entry-form) */
		showHeader?: boolean;
		children?: Snippet;
	} = $props();

	let input: HTMLInputElement | undefined = $state();
	let note = $state('');
	let nextId = 0;
	const left = $derived(room - uploads.length);

	export function openPicker() {
		input?.click();
	}

	function formatSize(bytes: number): string {
		if (bytes < 1024) return `${bytes} B`;
		if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
		return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
	}

	function hasAllowedExt(name: string): boolean {
		const dot = name.lastIndexOf('.');
		if (dot < 0) return false;
		return ATTACHMENT_EXTENSIONS.includes(name.slice(dot).toLowerCase());
	}

	function putFile(up: { url: string; headers: Record<string, string> }, f: File, item: LogAttachmentUpload) {
		return new Promise<void>((resolve, reject) => {
			const xhr = new XMLHttpRequest();
			xhr.open('PUT', up.url);
			for (const [k, v] of Object.entries(up.headers)) xhr.setRequestHeader(k, v);
			xhr.upload.onprogress = (e) => e.lengthComputable && (item.progress = Math.round((e.loaded / e.total) * 100));
			xhr.onload = () => (xhr.status < 300 ? resolve() : reject(new Error('The upload was refused.')));
			xhr.onerror = () => reject(new Error('Network problem during the upload.'));
			xhr.send(f);
		});
	}

	async function upload(f: File, item: LogAttachmentUpload) {
		try {
			const res = await fetch(`/w/${slug}/inventory/${assetId}/log-attachments`, {
				method: 'POST',
				headers: { 'content-type': 'application/json', 'x-a09f-upload': '1' },
				body: JSON.stringify({ file_name: f.name, size: f.size })
			});
			const up = (await res.json().catch(() => ({}))) as { url: string; headers: Record<string, string>; key: string; message?: string };
			if (!res.ok) throw new Error(up.message ?? 'The upload failed.');
			await putFile(up, f, item);
			item.key = up.key;
			item.progress = 100;
		} catch (e) {
			item.error = e instanceof Error ? e.message : String(e);
		}
	}

	function choose() {
		note = '';
		const files = Array.from(input?.files ?? []);
		if (input) input.value = '';
		if (files.length > left) {
			note = left > 0 ? `You can add ${left} more file${left === 1 ? '' : 's'} to this entry.` : 'This entry has the most attachments it can have.';
		}
		for (const f of files.slice(0, Math.max(0, left))) {
			const item: LogAttachmentUpload = { id: nextId++, name: f.name, size: f.size, progress: 0 };
			if (!hasAllowedExt(f.name)) item.error = 'Unsupported file type (PDF, txt/log, csv, json, zip, etc.).';
			else if (f.size <= 0) item.error = 'File is empty.';
			else if (f.size > MAX_LOG_ATTACHMENT_BYTES) item.error = 'Larger than 50 MB.';
			uploads.push(item);
			const live = uploads[uploads.length - 1];
			if (!live.error) upload(f, live);
		}
	}

	let removing = $state<LogAttachmentUpload | null>(null);
	function remove() {
		if (removing) {
			uploads = uploads.filter((u) => u.id !== removing!.id);
		}
		removing = null;
	}
</script>

<div class="space-y-2">
	{#if showHeader}
		<div class="flex items-center justify-between gap-2">
			<Label for={inputId} class="text-base" optional>Attachments</Label>
			<Button type="button" variant="outline" class={buttonClass} disabled={left <= 0} onclick={() => input?.click()}>
				<Icon.Attachment data-icon="inline-start" class="size-4" aria-hidden="true" /> {buttonLabel || (uploads.length ? 'Add more' : 'Add files')}
			</Button>
		</div>
	{/if}
	{@render children?.()}
	{#if empty && !uploads.length}<p class="text-muted-foreground text-sm">{empty}</p>{/if}
	{#if uploads.length}
		<ul class="divide-y rounded-lg border" aria-label="Attachments for this entry">
			{#each uploads as u (u.id)}
				<li class="flex items-center gap-3 p-2.5">
					{#if u.key}
						<input type="hidden" name="attachment_key" value={u.key} />
						<input type="hidden" name="attachment_name" value={u.name} />
					{/if}
					<Icon.Attachment class="text-muted-foreground size-5 shrink-0" aria-hidden="true" />
					<div class="min-w-0 flex-1 space-y-1">
						<div class="flex items-baseline justify-between gap-2">
							<span class="min-w-0 truncate text-sm font-medium">{u.name}</span>
							<span class="text-muted-foreground shrink-0 text-xs tabular-nums">{formatSize(u.size)}</span>
						</div>
						{#if u.error}
							<p class="text-destructive text-sm">{u.error}</p>
						{:else if !u.key}
							<div class="bg-muted h-1.5 w-full overflow-hidden rounded-full" aria-label={`Uploading ${u.name}`}>
								<div class="bg-primary h-full transition-[width]" style:width={`${u.progress}%`}></div>
							</div>
						{/if}
					</div>
					<Button type="button" variant="ghost" class="text-destructive h-8 shrink-0 gap-1 px-2 text-sm" onclick={() => (removing = u)}>
						<Icon.Delete class="size-4" aria-hidden="true" /> Remove
					</Button>
				</li>
			{/each}
		</ul>
	{/if}
	{#if note}<p class="text-muted-foreground text-sm">{note}</p>{/if}
	<input bind:this={input} id={inputId} type="file" accept={ATTACHMENT_ACCEPT} multiple class="sr-only" tabindex="-1" onchange={choose} />
</div>

<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Remove this attachment?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">It is taken off the entry; nothing has been saved yet.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={remove}><Icon.Delete class="size-5" aria-hidden="true" />Remove</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
