<!-- Change what is known about a bag, and its photos. -->
<script lang="ts">
	import { enhance } from '$app/forms';
	import BagForm from '#lib/components/vehicle/bag-form.svelte';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { itemHref } from '#lib/assets.js';
	import { smallUrl } from '#lib/photo-sizes.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const a = $derived(data.asset);
	const w = $derived(a.workshop!);
	const b = $derived(data.bag);
	const here = $derived(`${itemHref(w.slug, a.kind, a.id)}/bags/${b.number}`);
	let saving = $state(false);
</script>

<Seo title={`Edit bag ${b.number}: ${b.name} · ${a.name}`} description="Change what is known about this bag." noindex />

<div class="mx-auto max-w-2xl space-y-6">
	<a href={here} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />Bag {b.number}</a>
	<h1 class="flex items-center gap-2 text-2xl font-bold sm:text-3xl"><Icon.Bag class="size-7 shrink-0" aria-hidden="true" />Edit bag {b.number}</h1>
	<!-- Removing a photo is a form of its own (forms cannot nest). -->
	{#each b.photos as p (p.id)}
		<form id={`bag-photo-${p.id}`} method="POST" action="?/deletePhoto" use:enhance={() => async ({ update }) => update({ reset: false })}>
			<input type="hidden" name="bag_id" value={b.id} /><input type="hidden" name="photo_id" value={p.id} />
		</form>
	{/each}
	<form
		method="POST"
		action="?/save"
		class="space-y-5"
		use:enhance={() => {
			saving = true;
			return async ({ update }) => {
				await update({ reset: false });
				saving = false;
			};
		}}
	>
		<input type="hidden" name="bag_id" value={b.id} />
		<BagForm asset={a} slug={w.slug} bag={b} number={b.number} places={data.places} error={form?.bagError ?? ''}>
			{#snippet photos()}
				{#if b.photos.length}
					<ul class="divide-y rounded-lg border" aria-label="Photos of this bag">
						{#each b.photos as p, i (p.id)}
							<li class="flex items-center gap-3 p-2.5">
								<img src={smallUrl(p.thumb_url)} alt={`Of bag ${b.number}, ${i + 1}`} class="bg-muted size-20 shrink-0 rounded-md border object-cover" />
								<ConfirmSubmit form={`bag-photo-${p.id}`} title="Remove this photo?" description="It is deleted from the bag for everyone. This cannot be undone." confirmLabel="Remove" confirmIcon={Icon.Delete} destructive variant="ghost" class="text-destructive h-9 gap-1 px-2 text-sm">
									<Icon.Delete class="size-4" aria-hidden="true" /> Remove
								</ConfirmSubmit>
							</li>
						{/each}
					</ul>
				{/if}
			{/snippet}
		</BagForm>
		<div class="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
			<Button href={here} variant="ghost" class="h-11 text-base"><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
			<Button type="submit" disabled={saving} class="h-11 text-base"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save</Button>
		</div>
	</form>
</div>
