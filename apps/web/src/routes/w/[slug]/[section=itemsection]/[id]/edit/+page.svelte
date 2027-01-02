<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import AssetForm from '#lib/components/asset-form.svelte';
	import AssetPhotos from '#lib/components/asset-photos.svelte';
	import { itemHref } from '#lib/assets.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import type { PageProps } from './$types';
	import { showExamplesOf } from '#lib/examples.js';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	const a = $derived(data.asset);
	showExamplesOf(() => a.field);
	const back = $derived(itemHref(w.slug, a.kind, a.id));
</script>

<Seo title={`Edit ${a.name} · ${w.name}`} description={`Edit ${a.name}.`} noindex />

<div class="max-w-3xl space-y-10">
	<section class="space-y-4" aria-labelledby="details-title">
		<h2 id="details-title" class="text-xl font-semibold sm:text-2xl">Edit {a.name}</h2>
		<Card.Root>
			<Card.Content>
				<AssetForm slug={data.workshop.slug} visibility={a.workshop?.visibility ?? 'private'} asset={a} fields={w.fields} services={data.services} error={form?.error ?? ''} values={form?.values} submitLabel="Save" cancelHref={back} actions={false} />
			</Card.Content>
		</Card.Root>
	</section>

	<section id="photos" class="space-y-4" aria-labelledby="photos-title">
		<div class="space-y-1">
			<h2 id="photos-title" class="text-xl font-semibold sm:text-2xl">Photos</h2>
			<p class="text-muted-foreground text-base">
				The first photo is the cover. Drag a photo by its Move handle to change the order, or use Set as cover. Captions say what a photo shows, for example the ports on the rear panel; Save below saves them with the details.
			</p>
		</div>
		<Card.Root>
			<Card.Content>
				<AssetPhotos asset={a} slug={w.slug} {form} />
			</Card.Content>
		</Card.Root>
	</section>

	<!-- One Save for the details and the captions (they belong to its form). -->
	<div class="-mt-4 flex items-center justify-end gap-2">
		<Button href={back} variant="ghost" class="h-11 text-base"><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
		<Button type="submit" form="asset-form" class="h-11 text-base"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save</Button>
	</div>
</div>
