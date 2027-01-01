<!--
  Export an item's whole history: as a PDF or a ZIP, with what visitors see or
  with everything. A plain GET form: works without JavaScript.
-->
<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { itemHref, kindOf } from '#lib/assets.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const a = $derived(data.asset);
	const w = $derived(a.workshop!);
	const self = $derived(itemHref(w.slug, a.kind, a.id));
	const word = $derived(kindOf(a.kind).label.toLowerCase());
	const WITH = $derived([
		{ value: 'public', icon: Icon.Show, label: 'What visitors see', hint: 'Its details, logbook, photos and readings. Nothing about owners, prices or documents: safe to hand on.' },
		{
			value: 'private',
			icon: Icon.Private,
			label: 'Everything',
			hint: `Also ${a.kind === 'device' ? 'whose it is, costs, estimates, invoices' : a.kind === 'project' ? 'its costs' : 'what only your workshop sees'} and documents. Keep it to yourselves.`
		}
	]);
	const AS = [
		{ value: 'pdf', icon: Icon.Document, label: 'A PDF', hint: 'One document, with its photos: to read, print or send.' },
		{ value: 'zip', icon: Icon.Archive, label: 'A ZIP file', hint: 'The PDF, every photo in full size, the attached files, and the data for spreadsheets (CSV) and other programs (JSON).' }
	];
	// The browser does not say when a download starts: say that it will.
	let asked = $state(false);
	let timer: ReturnType<typeof setTimeout> | undefined;
	function ask() {
		asked = true;
		clearTimeout(timer);
		timer = setTimeout(() => (asked = false), 15_000);
	}
	$effect(() => () => clearTimeout(timer));
</script>

<Seo title={`Export: ${a.name} · ${w.name}`} description={`Export the whole history of ${a.name}.`} noindex />

{#snippet choice(name: string, c: { value: string; icon: typeof Icon.Document; label: string; hint: string }, first: boolean)}
	<label class="has-checked:border-primary flex cursor-pointer items-start gap-3 rounded-lg border p-3">
		<input type="radio" {name} value={c.value} checked={first} required class="mt-1 size-5 shrink-0" />
		<span class="min-w-0">
			<span class="flex items-center gap-1.5 text-base font-medium"><c.icon class="size-4 shrink-0" aria-hidden="true" />{c.label}</span>
			<span class="text-muted-foreground block text-sm">{c.hint}</span>
		</span>
	</label>
{/snippet}

<div class="mx-auto max-w-2xl space-y-6">
	<a href={self} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />{a.name}</a>
	<div class="space-y-2">
		<h1 class="flex items-center gap-2 text-2xl font-bold sm:text-3xl"><Icon.Export class="size-7" aria-hidden="true" />Export</h1>
		<p class="text-muted-foreground max-w-prose text-base">The whole history of this {word}, from the first entry on: to keep a copy, print it, or hand it over with the {word}.</p>
	</div>

	<form method="GET" action={`${self}/export/file`} data-sveltekit-reload class="space-y-6" onsubmit={ask}>
		<fieldset class="space-y-2">
			<legend class="mb-2 text-base font-medium">What goes in it <span class="text-destructive" aria-hidden="true">*</span></legend>
			{#each WITH as c, i (c.value)}{@render choice('with', c, i === 0)}{/each}
		</fieldset>
		<fieldset class="space-y-2">
			<legend class="mb-2 text-base font-medium">As <span class="text-destructive" aria-hidden="true">*</span></legend>
			{#each AS as c, i (c.value)}{@render choice('as', c, i === 0)}{/each}
		</fieldset>
		<div class="flex flex-wrap items-center gap-x-4 gap-y-2">
			<Button type="submit" class="h-11 text-base"><Icon.Export data-icon="inline-start" class="size-5" aria-hidden="true" /> Export</Button>
			<p class="text-muted-foreground text-sm" role="status">{asked ? 'It is being made. The download starts by itself.' : 'With many photos it takes a little while.'}</p>
		</div>
	</form>
</div>
