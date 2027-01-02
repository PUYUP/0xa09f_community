<!--
  Share photos: up to 100 (the first is the cover), a caption (#tags and
  @handles work; # suggests the tags in use), and where: one's profile
  (everyone sees it) or a workshop one adds to (seen as the workshop is).
-->
<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import PostPhotoPicker, { type PostUpload } from '#lib/components/post-photo-picker.svelte';
	import QuillEditor from '#lib/components/quill-editor.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	let uploads = $state<PostUpload[]>([]);
	let picker: PostPhotoPicker | undefined = $state();
	let where = $state('');
	let caption = $state('');
	$effect.pre(() => {
		where = form?.workshop ?? data.workshop;
		if (form?.caption !== undefined) caption = String(form.caption);
	});
	let sharing = $state(false);
	const uploading = $derived(uploads.some((u) => !u.media && !u.error));
	const ready = $derived(uploads.some((u) => u.media));
	const VIS: Record<string, string> = { public: 'Public workshop: everyone sees it', members: 'a09f members see it', private: 'Only its people see it' };

	function paste(e: ClipboardEvent) {
		const files = Array.from(e.clipboardData?.files ?? []).filter((f) => f.type.startsWith('image/'));
		if (files.length) {
			e.preventDefault();
			picker?.add(files);
		}
	}
</script>

<Seo title="Share photos" description="Share photos of your bench, a repair or a build." path="/p/new" noindex />

<div class="mx-auto max-w-2xl space-y-6">
	<header class="space-y-1">
		<h1 class="flex items-center gap-2 text-2xl font-bold sm:text-3xl"><Icon.AddPhotos class="text-primary size-7" aria-hidden="true" />Share photos</h1>
		<p class="text-muted-foreground text-base">Your bench, a find, a build, a before and after. No repair or project needed.</p>
	</header>

	<form
		method="POST"
		class="space-y-6"
		use:enhance={() => {
			sharing = true;
			return async ({ update }) => {
				await update({ reset: false });
				sharing = false;
			};
		}}
	>
		{#if form?.error}<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>{/if}

		<div class="space-y-2">
			<Label for="post-photos" class="text-base" required>Photos</Label>
			<PostPhotoPicker bind:this={picker} bind:uploads invalid={!!form?.error && !ready} />
		</div>

		<div class="space-y-2" onpaste={paste}>
			<Label for="caption" class="text-base" optional>Description</Label>
			<QuillEditor id="caption" name="caption" bind:value={caption} maxlength={2200} placeholder="What are you working on? Add #tags: #tubes #bodywork #restoration" />
		</div>

		<fieldset class="space-y-2">
			<legend class="mb-2 text-base font-medium">Share to <span class="text-destructive" aria-hidden="true">*</span></legend>
			<label class="has-checked:border-primary has-checked:bg-primary/5 flex cursor-pointer items-start gap-3 rounded-lg border p-3">
				<input type="radio" name="workshop" value="" bind:group={where} class="mt-1 size-4" />
				<span>
					<span class="flex items-center gap-1.5 font-medium"><Icon.Profile class="size-4" aria-hidden="true" />My profile</span>
					<span class="text-muted-foreground block text-sm">Everyone sees it.</span>
				</span>
			</label>
			{#each data.workshops as w (w.slug)}
				<label class="has-checked:border-primary has-checked:bg-primary/5 flex cursor-pointer items-start gap-3 rounded-lg border p-3">
					<input type="radio" name="workshop" value={w.slug} bind:group={where} class="mt-1 size-4" />
					<span>
						<span class="flex items-center gap-1.5 font-medium"><Icon.Workshop class="size-4" aria-hidden="true" />{w.name}</span>
						<span class="text-muted-foreground block text-sm">{VIS[w.visibility] ?? ''}</span>
					</span>
				</label>
			{/each}
		</fieldset>

		<div class="flex justify-end gap-2">
			<Button href="/" variant="ghost" class="h-11 text-base"><Icon.Cancel data-icon="inline-start" class="size-4" aria-hidden="true" /> Cancel</Button>
			<Button type="submit" class="h-11 min-w-32 text-base" disabled={sharing || uploading || !ready}>
				<Icon.Upload data-icon="inline-start" class="size-4" aria-hidden="true" />
				{sharing ? 'Sharing…' : uploading ? 'Uploading…' : 'Share'}
			</Button>
		</div>
	</form>
</div>
