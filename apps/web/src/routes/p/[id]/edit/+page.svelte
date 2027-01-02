<!--
  Editing a post (its author): the caption, and its photos: add, remove,
  change the order (the first is the cover) and their captions. Nothing
  changes until Save.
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
	const p = $derived(data.post);
	let uploads = $state<PostUpload[]>([]);
	let caption = $state('');
	$effect.pre(() => {
		uploads = data.post.photos.map((x) => ({ id: x.id, name: x.caption || `Photo ${x.id}`, preview: x.thumb_url, large: x.url, progress: 100, caption: x.caption, existing: x.id }));
		caption = form?.caption !== undefined ? String(form.caption) : data.post.caption;
	});
	let picker: PostPhotoPicker | undefined = $state();
	let saving = $state(false);
	const uploading = $derived(uploads.some((u) => !u.media && !u.existing && !u.error));
	const ready = $derived(uploads.some((u) => u.media || u.existing));

	function paste(e: ClipboardEvent) {
		const files = Array.from(e.clipboardData?.files ?? []).filter((f) => f.type.startsWith('image/'));
		if (files.length) {
			e.preventDefault();
			picker?.add(files);
		}
	}
</script>

<Seo title="Edit post" description="Change a post's photos and caption." path={`/p/${p.id}/edit`} noindex />

<div class="mx-auto max-w-2xl space-y-6">
	<header class="space-y-1">
		<a href={`/p/${p.id}`} class="text-muted-foreground inline-flex items-center gap-1 text-sm no-underline hover:underline"><Icon.Back class="size-4" aria-hidden="true" />Back to the post</a>
		<h1 class="text-2xl font-bold sm:text-3xl">Edit post</h1>
		<p class="text-muted-foreground text-base">{p.workshop ? `In ${p.workshop.name}` : 'On your profile'}. Nothing changes until you save.</p>
	</header>

	<form
		method="POST"
		class="space-y-6"
		use:enhance={() => {
			saving = true;
			return async ({ update }) => {
				await update({ reset: false });
				saving = false;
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

		<div class="flex justify-end gap-2">
			<Button href={`/p/${p.id}`} variant="ghost" class="h-11 text-base"><Icon.Cancel data-icon="inline-start" class="size-4" aria-hidden="true" /> Cancel</Button>
			<Button type="submit" class="h-11 min-w-32 text-base" disabled={saving || uploading || !ready}>
				<Icon.Save data-icon="inline-start" class="size-4" aria-hidden="true" />
				{saving ? 'Saving…' : uploading ? 'Uploading…' : 'Save'}
			</Button>
		</div>
	</form>
</div>
