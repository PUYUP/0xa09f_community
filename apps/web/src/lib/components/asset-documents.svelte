<!--
  An item's documents, for the workshop's members: service manuals,
  schematics, datasheets. Each is an uploaded PDF or a link. Those who can
  edit the item upload PDFs (presign -> PUT straight to the store -> confirm,
  with progress; needs JavaScript) or add a link (a plain form), and remove
  them (asking first). A link to a page that is public anyway may be shown to
  visitors; files never are.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import RequiredNote from '#lib/components/required-note.svelte';
	import type { Asset } from '#lib/server/api.js';

	let { asset: a, slug, form }: { asset: Asset; slug: string; form: Record<string, unknown> | null } = $props();

	const MAX_BYTES = 50 * 1024 * 1024;
	const MAX_DOCS = 20;
	const docs = $derived(a.documents ?? []);
	const typed = $derived((form?.docValues as { title?: string; url?: string; public?: boolean } | undefined) ?? {});

	let input: HTMLInputElement | undefined = $state();
	let uploading = $state<{ name: string; progress: number } | null>(null);
	let error = $state('');

	const size = (n = 0) => (n >= 1024 * 1024 ? `${(n / 1024 / 1024).toFixed(1)} MB` : `${Math.max(1, Math.round(n / 1024))} KB`);
	const host = (u: string) => {
		try {
			return new URL(u).hostname.replace(/^www\./, '');
		} catch {
			return u;
		}
	};
	// "Grundig_5040-service-manual.pdf" -> "Grundig 5040 service manual"
	const titleFromFile = (name: string) => name.replace(/\.pdf$/i, '').replace(/[_-]+/g, ' ').replace(/\s+/g, ' ').trim().slice(0, 200) || 'Document';

	async function call<T>(body: Record<string, unknown>): Promise<T> {
		const res = await fetch(`/w/${slug}/inventory/${a.id}/documents`, {
			method: 'POST',
			headers: { 'content-type': 'application/json', 'x-a09f-upload': '1' },
			body: JSON.stringify(body)
		});
		const data = (await res.json().catch(() => ({}))) as T & { message?: string };
		if (!res.ok) throw new Error(data.message ?? 'The upload failed. Please try again.');
		return data;
	}

	function putFile(up: { url: string; headers: Record<string, string> }, f: File) {
		return new Promise<void>((resolve, reject) => {
			const xhr = new XMLHttpRequest(); // fetch() cannot report upload progress
			xhr.open('PUT', up.url);
			for (const [k, v] of Object.entries(up.headers)) xhr.setRequestHeader(k, v);
			xhr.upload.onprogress = (e) => e.lengthComputable && uploading && (uploading.progress = Math.round((e.loaded / e.total) * 95));
			xhr.onload = () => (xhr.status < 300 ? resolve() : reject(new Error('The upload was refused. Please try again.')));
			xhr.onerror = () => reject(new Error('Network problem during the upload. Please try again.'));
			xhr.send(f);
		});
	}

	async function upload() {
		error = '';
		const f = input?.files?.[0];
		if (input) input.value = '';
		if (!f) return;
		if (f.type !== 'application/pdf' && !/\.pdf$/i.test(f.name)) return void (error = 'Choose a PDF file.');
		if (f.size > MAX_BYTES) return void (error = 'A document can be at most 50 MB.');
		uploading = { name: f.name, progress: 0 };
		try {
			const up = await call<{ url: string; headers: Record<string, string>; key: string }>({ step: 'presign', size: f.size });
			await putFile(up, f);
			uploading.progress = 98;
			await call({ step: 'confirm', key: up.key, file_name: f.name, title: titleFromFile(f.name) });
			await invalidateAll();
			toast.success('Document added.');
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		} finally {
			uploading = null;
		}
	}
</script>

<section class="space-y-3 rounded-lg border p-4" aria-labelledby="documents-title">
	<div class="space-y-1">
		<h3 id="documents-title" class="flex items-center gap-2 text-lg font-semibold">
			<Icon.Document class="size-5" aria-hidden="true" />Documents <span class="text-muted-foreground font-normal">{docs.length}</span>
		</h3>
		<p class="text-muted-foreground flex items-center gap-1.5 text-sm"><Icon.Private class="size-4 shrink-0" aria-hidden="true" />Only people in this workshop see these, except links you show to visitors.</p>
	</div>

	{#if form?.docError && !form?.docValues}<Alert variant="destructive"><AlertDescription>{form.docError}</AlertDescription></Alert>{/if}

	{#if docs.length}
		<ul class="divide-y">
			{#each docs as d (d.id)}
				<li class="flex items-start gap-3 py-2.5">
					{#if d.is_file}
						<Icon.Document class="text-muted-foreground mt-0.5 size-5 shrink-0" aria-hidden="true" />
					{:else}
						<Icon.WebLink class="text-muted-foreground mt-0.5 size-5 shrink-0" aria-hidden="true" />
					{/if}
					<!-- Title on its own line (it wraps between words); kind, size and Remove below it. -->
					<div class="min-w-0 flex-1 space-y-0.5">
						<a href={d.url} target="_blank" rel="noopener noreferrer nofollow" class="relative text-base break-words underline">
							{d.title}<Icon.External class="ml-1 inline size-3.5 align-baseline" aria-hidden="true" /><span class="sr-only">(opens in a new tab)</span>
						</a>
						<!-- Kind and size on the left, a small Remove on the right. -->
						<div class="flex min-w-0 items-center justify-between gap-3">
							<span class="text-muted-foreground min-w-0 truncate text-xs">{d.is_file ? `PDF · ${size(d.size)}` : host(d.url)}{#if d.public}<span class="text-foreground font-medium"> · Visitors see it</span>{/if}</span>
							{#if a.can_edit}
								<div class="flex shrink-0 items-center gap-3">
								{#if !d.is_file}
									<form method="POST" action="?tab=details&/showDocument" use:enhance>
										<input type="hidden" name="document_id" value={d.id} />
										<input type="hidden" name="public" value={d.public ? '0' : '1'} />
										<button type="submit" class="inline-flex items-center gap-1 py-0.5 text-xs font-medium hover:underline">
											{#if d.public}<Icon.Hide class="size-3.5" aria-hidden="true" />Hide from visitors{:else}<Icon.Show class="size-3.5" aria-hidden="true" />Show to visitors{/if}
										</button>
									</form>
								{/if}
								<form method="POST" action="?tab=details&/deleteDocument" use:enhance class="shrink-0">
									<input type="hidden" name="document_id" value={d.id} />
									<ConfirmSubmit
										title={`Remove “${d.title}”?`}
										description={d.is_file ? 'The PDF is deleted for everyone. This cannot be undone.' : 'The link is removed for everyone.'}
										confirmLabel="Remove"
										confirmIcon={Icon.Delete}
										destructive
										variant="ghost"
										class="text-destructive h-auto gap-1 px-0 py-0.5 text-xs hover:bg-transparent hover:underline"
									>
										<Icon.Delete class="size-3.5" aria-hidden="true" /> Remove
									</ConfirmSubmit>
								</form>
								</div>
							{/if}
						</div>
					</div>
				</li>
			{/each}
		</ul>
	{:else}
		<p class="text-muted-foreground text-base">No documents yet.{#if a.can_edit}{' '}Add the service manual, a schematic or a datasheet.{/if}</p>
	{/if}

	{#if a.can_edit}
		{#if error}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}
		{#if uploading}
			<div class="space-y-1 text-sm" aria-live="polite">
				<div class="flex justify-between gap-3"><span class="truncate">{uploading.name}</span><span class="text-muted-foreground">{uploading.progress >= 95 ? 'Checking…' : `${uploading.progress}%`}</span></div>
				<div class="bg-muted h-2 overflow-hidden rounded-full"><div class="bg-primary h-full transition-[width]" style:width={`${uploading.progress}%`}></div></div>
			</div>
		{/if}
		<input bind:this={input} id="document-file" type="file" accept="application/pdf,.pdf" class="sr-only" onchange={upload} disabled={!!uploading} />
		<Button type="button" variant="outline" class="h-11 w-full text-base" disabled={!!uploading || docs.length >= MAX_DOCS} onclick={() => input?.click()}>
			<Icon.UploadDocument data-icon="inline-start" class="size-5" aria-hidden="true" /> {uploading ? 'Uploading…' : 'Upload a PDF'}
		</Button>
		<noscript><p class="text-muted-foreground text-sm">Uploading needs JavaScript; links work without it.</p></noscript>

		<details class="group" open={!!form?.docValues}>
			<summary class="hover:bg-muted flex h-11 cursor-pointer list-none items-center justify-center gap-2 rounded-md border text-base font-medium group-open:hidden">
				<Icon.WebLink class="size-5" aria-hidden="true" />Add a link
			</summary>
			<form method="POST" action="?tab=details&/addLink" use:enhance={() => async ({ result, update }) => update({ reset: result.type === 'success' })} class="space-y-3">
				<RequiredNote />
				{#if form?.docError && form?.docValues}<Alert variant="destructive"><AlertDescription>{form.docError}</AlertDescription></Alert>{/if}
				<div class="space-y-1.5">
					<Label for="doc-title" class="text-sm" required>Title</Label>
					<Input id="doc-title" name="title" required maxlength={200} value={typed.title ?? ''} placeholder="Service manual" class="h-10 text-base" />
				</div>
				<div class="space-y-1.5">
					<Label for="doc-url" class="text-sm" required>Web address</Label>
					<Input id="doc-url" name="url" type="url" required maxlength={2000} value={typed.url ?? ''} placeholder="https://" class="h-10 text-base" />
				</div>
				<label class="flex items-start gap-2.5">
					<input type="checkbox" name="public" value="1" checked={typed.public ?? false} class="mt-0.5 size-5 shrink-0" />
					<span class="text-base">Show it to visitors too<span class="text-muted-foreground block text-sm">For a manual on a public website. It is also listed on the page of this model, for others who have one.</span></span>
				</label>
				<Button type="submit" class="h-11 w-full text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add link</Button>
			</form>
		</details>
	{/if}
</section>
