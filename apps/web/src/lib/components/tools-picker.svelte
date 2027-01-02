<!--
  "Select tools" in a logbook entry: a dialog with a search box (results as
  you type) over the workshop's tools; Add puts one on the entry (once).
  What is picked is shown and sent by <PickedTools> (same `picked`). The
  item itself is never offered. Needs JavaScript.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { examples } from '#lib/examples.js';

	export type PickedTool = { id: number; name: string };

	let {
		slug,
		self = 0,
		picked = $bindable([]),
		buttonId = 'tools-select',
		buttonClass = 'h-11 w-full text-base',
		buttonLabel = '',
		max = 20,
		field = '',
		title = 'Select tools',
		description = 'Which tools did you use? Each tool keeps a list of the jobs it was used on.'
	}: {
		slug: string;
		/** the item the entry is about */
		self?: number;
		picked: PickedTool[];
		buttonId?: string;
		/** the Select tools button (full width by default) */
		buttonClass?: string;
		/** the button's text (default: Select tools / Select more) */
		buttonLabel?: string;
		/** 1: choosing one takes the place of the other and closes the dialog */
		max?: number;
		/** the item's field: only tools for it, or for both ('' all) */
		field?: string;
		title?: string;
		description?: string;
	} = $props();

	const eg = examples();

	let open = $state(false);
	let q = $state('');
	type Found = PickedTool & { /** past its calibration date */ overdue?: boolean };
	let found = $state<Found[]>([]);
	let total = $state(0);
	let loading = $state(false);
	let failed = $state('');
	let timer: ReturnType<typeof setTimeout> | undefined;
	let latest = 0;

	async function search() {
		const mine = ++latest;
		loading = true;
		failed = '';
		try {
			const res = await fetch(`/w/${slug}/inventory/tools?q=${encodeURIComponent(q.trim())}${field ? `&field=${field}` : ''}`);
			const data = (await res.json()) as { tools?: Found[]; total?: number; message?: string };
			if (mine !== latest) return;
			if (!res.ok) throw new Error(data.message ?? 'The tools could not be loaded.');
			found = (data.tools ?? []).filter((t) => t.id !== self);
			total = data.total ?? 0;
		} catch (e) {
			if (mine === latest) failed = e instanceof Error ? e.message : String(e);
		} finally {
			if (mine === latest) loading = false;
		}
	}
	function typed() {
		clearTimeout(timer);
		timer = setTimeout(search, 250);
	}
	const isPicked = (id: number) => picked.some((t) => t.id === id);
	function add(t: PickedTool) {
		if (max === 1) {
			picked = [{ id: t.id, name: t.name }];
			open = false;
		} else if (!isPicked(t.id) && picked.length < max) picked.push({ id: t.id, name: t.name });
	}
</script>

<Button
	id={buttonId}
	type="button"
	variant="outline"
	class={buttonClass}
	disabled={max > 1 && picked.length >= max}
	onclick={() => {
		open = true;
		search();
	}}
>
	<Icon.Tool data-icon="inline-start" class="size-4" aria-hidden="true" /> {buttonLabel || (picked.length ? 'Select more' : 'Select tools')}
</Button>

<Dialog.Root bind:open>
	<Dialog.Content showCloseButton={false} class="flex max-h-[85svh] flex-col gap-3 p-4 sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title class="text-xl">{title}</Dialog.Title>
			<Dialog.Description class="text-base">{description}</Dialog.Description>
		</Dialog.Header>
		<div class="relative">
			<Icon.Search class="text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2" aria-hidden="true" />
			<label for={`${buttonId}-search`} class="sr-only">Search tools</label>
			<Input id={`${buttonId}-search`} type="search" bind:value={q} oninput={typed} placeholder={`Search tools: ${eg.is.findTool}…`} autocomplete="off" class="h-11 pl-10 text-base" />
		</div>
		<div class="min-h-40 flex-1 overflow-y-auto rounded-lg border" aria-busy={loading}>
			{#if failed}
				<p class="text-destructive p-4 text-base">{failed}</p>
			{:else if !found.length && !loading}
				<p class="text-muted-foreground p-4 text-base">{q.trim() ? 'No tools match.' : 'This workshop has no tools yet.'}</p>
			{:else}
				<ul class="divide-y">
					{#each found as t (t.id)}
						{@const on = isPicked(t.id)}
						<li class="flex items-center justify-between gap-3 p-3">
							<span class="min-w-0 text-base break-words">{t.name}{#if t.overdue}<span class="text-muted-foreground flex items-center gap-1.5 text-sm"><span class="size-2.5 shrink-0 rounded-full bg-red-600" aria-hidden="true"></span>Calibration overdue</span>{/if}</span>
							<Button type="button" variant={on ? 'secondary' : 'outline'} class="h-10 shrink-0 text-base" disabled={on || (max > 1 && picked.length >= max)} onclick={() => add(t)}>
								{#if on}<Icon.Selected data-icon="inline-start" class="size-4" aria-hidden="true" /> {max === 1 ? 'Chosen' : 'Added'}{:else if max === 1}<Icon.Accept data-icon="inline-start" class="size-4" aria-hidden="true" /> Choose{:else}<Icon.Create data-icon="inline-start" class="size-4" aria-hidden="true" /> Add{/if}
							</Button>
						</li>
					{/each}
				</ul>
				{#if total > found.length}
					<p class="text-muted-foreground border-t p-3 text-sm">Showing {found.length} of {total}. Search to find the others.</p>
				{/if}
			{/if}
		</div>
		<Dialog.Footer>
			<Button type="button" class="h-11 w-full text-base sm:w-auto" onclick={() => (open = false)}>
				<Icon.Accept data-icon="inline-start" class="size-5" aria-hidden="true" /> Done{#if picked.length}{' '}({picked.length} {picked.length === 1 ? 'tool' : 'tools'}){/if}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
