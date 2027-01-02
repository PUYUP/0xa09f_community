<!-- Change what is known about parts at a specialist, and which parts went. -->
<script lang="ts">
	import { enhance } from '$app/forms';
	import SentOutForm from '#lib/components/vehicle/sent-out-form.svelte';
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { itemHref } from '#lib/assets.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const a = $derived(data.asset);
	const back = $derived(`${itemHref(data.workshop.slug, a.kind, a.id)}?tab=bags`);
	let saving = $state(false);
</script>

<Seo title={`Edit what was sent out: ${a.name} · ${data.workshop.name}`} description="Parts at a specialist, and when they are due back." noindex />

<div class="mx-auto max-w-2xl space-y-6">
	<a href={back} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />{a.name}: bags</a>
	<h1 class="flex items-center gap-2 text-2xl font-bold sm:text-3xl"><Icon.SentOut class="size-7 shrink-0" aria-hidden="true" />Edit what was sent out</h1>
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
		<SentOutForm asset={a} sent={data.sent} bags={data.bags} shops={data.shops} error={form?.sentError ?? ''} />
		<div class="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
			<Button href={back} variant="ghost" class="h-11 text-base"><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
			<Button type="submit" disabled={saving} class="h-11 text-base"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save</Button>
		</div>
	</form>
</div>
