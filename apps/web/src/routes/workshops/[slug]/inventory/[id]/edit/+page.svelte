<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import AssetForm from '#lib/components/asset-form.svelte';
	import AssetPhotos from '#lib/components/asset-photos.svelte';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	const a = $derived(data.asset);
	const back = $derived(`/workshops/${w.slug}/inventory/${a.id}`);
</script>

<Seo title={`Edit ${a.name} · ${w.name}`} description={`Edit ${a.name}.`} noindex />

<div class="max-w-3xl space-y-10">
	<section class="space-y-6" aria-labelledby="details-title">
		<h2 id="details-title" class="text-xl font-semibold sm:text-2xl">Edit {a.name}</h2>
		<AssetForm asset={a} error={form?.error ?? ''} values={form?.values} submitLabel="Save" cancelHref={back} />
	</section>

	<section id="photos" class="space-y-4" aria-labelledby="photos-title">
		<div class="space-y-1">
			<h2 id="photos-title" class="text-xl font-semibold sm:text-2xl">Photos</h2>
			<p class="text-muted-foreground text-base">
				The first photo is the cover. Add a caption to say what a photo shows, for example the ports on the rear panel.
			</p>
		</div>
		<AssetPhotos asset={a} slug={w.slug} {form} />
	</section>
</div>
