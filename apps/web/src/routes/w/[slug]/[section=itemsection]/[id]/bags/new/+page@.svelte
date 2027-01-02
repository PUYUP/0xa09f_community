<!--
  Add a bag of parts (outside the workshop's layout: on a phone, next to the
  car, only the form counts). "Save, next bag" goes straight on.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import BagForm from '#lib/components/vehicle/bag-form.svelte';
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { itemHref } from '#lib/assets.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const a = $derived(data.asset);
	const w = $derived(a.workshop!);
	const self = $derived(itemHref(w.slug, a.kind, a.id));
	let saving = $state(false);
</script>

<Seo title={`Add a bag: ${a.name} · ${w.name}`} description="What came off, and which bag it is in." noindex />

<div class="mx-auto max-w-2xl space-y-6">
	<a href={`${self}?tab=bags`} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />{a.name}: bags</a>
	<div class="space-y-1">
		<h1 class="flex items-center gap-2 text-2xl font-bold sm:text-3xl"><Icon.Bag class="size-7 shrink-0" aria-hidden="true" />Add a bag</h1>
		{#if data.labeled}<p class="text-muted-foreground text-base">Nothing is in bag {data.number} yet. What goes in it?</p>{/if}
	</div>
	<!-- A new number: a new form, empty but for what carries over. -->
	{#key data.number}
		<form
			method="POST"
			class="space-y-5"
			use:enhance={() => {
				saving = true;
				return async ({ update }) => {
					await update({ reset: false });
					saving = false;
				};
			}}
		>
			<BagForm asset={a} slug={w.slug} number={data.number} places={data.places} jobId={data.job} storedAt={data.kept} error={form?.bagError ?? ''} />
			<div class="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
				<Button href={`${self}?tab=bags`} variant="ghost" class="h-11 text-base"><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
				<Button type="submit" variant="outline" disabled={saving} class="h-11 text-base"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save</Button>
				<Button type="submit" name="then" value="next" disabled={saving} class="h-11 text-base"><Icon.Continue data-icon="inline-start" class="size-5" aria-hidden="true" /> Save, next bag</Button>
			</div>
		</form>
	{/key}
</div>
