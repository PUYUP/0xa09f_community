<!--
  A vehicle's parts that have a page of their own: its radio on the
  electronics bench, its engine as a project. Each keeps its own logbook and
  field of work; here one sees how far they are and goes there. Who can change
  the vehicle adds a new one, links one that is there, or takes one off.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import DevicePicker from '#lib/components/device-picker.svelte';
	import FieldMark from '#lib/components/field-mark.svelte';
	import StatusBadge from '#lib/components/status-badge.svelte';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Icon from '#lib/icons.js';
	import { itemHref, kindOf } from '#lib/assets.js';
	import { thumbSrcset } from '#lib/photo-sizes.js';
	import type { Asset } from '#lib/server/api.js';

	let { asset: a, slug, form }: { asset: Asset; slug: string; form: Record<string, unknown> | null } = $props();

	const list = $derived(a.pieces ?? []);
	const error = $derived(String(form?.pieceError ?? ''));
	let linking = $derived(!!error); // writable: the button opens it
	let chosen = $state<{ id: number; name: string; status: string } | null>(null);
</script>

<section id="pieces" class="scroll-mt-24 rounded-lg border" aria-labelledby="pieces-title">
	<div class="space-y-0.5 px-3 pt-3 pb-2">
		<h3 id="pieces-title" class="flex items-baseline gap-2 text-base font-semibold">Parts with a logbook of their own {#if list.length}<span class="text-muted-foreground font-mono text-sm font-normal">{list.length}</span>{/if}</h3>
		{#if !list.length}<p class="text-muted-foreground text-sm">Its radio, its gauges, its engine: give a part its own page, and the two link to each other.</p>{/if}
	</div>
	{#if list.length}
		<ul class="divide-y border-t">
			{#each list as p (p.id)}
				{@const K = kindOf(p.kind, p.vehicle_type)}
				<li class="flex items-center gap-2 pr-2">
					<a href={itemHref(p.workshop.slug, p.kind, p.id)} class="hover:bg-muted flex min-w-0 flex-1 items-center gap-3 px-3 py-2.5 no-underline">
						{#if p.cover_thumb_url}
							<img src={p.cover_thumb_url} srcset={thumbSrcset(p.cover_thumb_url)} sizes="3rem" alt="" loading="lazy" class="bg-muted size-12 shrink-0 rounded-md border object-cover" />
						{:else}
							<span class="bg-muted text-muted-foreground grid size-12 shrink-0 place-items-center rounded-md border"><K.icon class="size-6" aria-hidden="true" /></span>
						{/if}
						<span class="min-w-0 flex-1 space-y-1">
							<span class="text-foreground block text-base font-medium break-words">{p.name}</span>
							<span class="flex flex-wrap items-center gap-x-2 gap-y-1">
								<FieldMark field={p.field} />
								<StatusBadge kind={p.kind} status={p.status} outcome={p.outcome} />
								<span class="text-muted-foreground text-sm">{p.entries} {p.entries === 1 ? 'entry' : 'entries'}{p.workshop.slug === slug ? '' : `, at ${p.workshop.name}`}</span>
							</span>
						</span>
					</a>
					{#if a.can_edit}
						<form method="POST" action="?/removePiece" use:enhance>
							<input type="hidden" name="piece_id" value={p.id} />
							<ConfirmSubmit title={`Unlink ${p.name}?`} description="Its page and logbook stay as they are. It is only no longer listed here, and its page no longer names this vehicle." confirmLabel="Unlink" confirmIcon={Icon.Unlink} destructive variant="ghost" class="text-destructive h-10 px-2 text-sm">
								<Icon.Unlink data-icon="inline-start" class="size-4" aria-hidden="true" /> Unlink
							</ConfirmSubmit>
						</form>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
	{#if a.can_edit && !a.part_of}
		<div class="space-y-3 border-t p-3">
			{#if error}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}
			{#if linking}
				<form method="POST" action="?/linkPiece" use:enhance={() => async ({ result, update }) => { await update(); if (result.type === 'success') { chosen = null; linking = false; } }} class="space-y-3">
					<DevicePicker {slug} id="piece" name="piece_id" none="Choose a repair or project" leaveOut={[a.id, ...list.map((p) => p.id)]} title="Link an item" description="Which repair or project is a part of this vehicle? Electronics or vehicle, finished or not." bind:chosen />
					<div class="flex justify-end gap-2">
						<Button type="button" variant="ghost" class="h-10 text-base" onclick={() => (linking = false)}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
						<Button type="submit" class="h-10 text-base" disabled={!chosen}><Icon.Link data-icon="inline-start" class="size-5" aria-hidden="true" /> Link</Button>
					</div>
				</form>
			{:else}
				<div class="flex flex-wrap gap-2">
					<Button href={`/w/${slug}/repairs/new?part_of=${a.id}`} variant="outline" class="h-10 px-3 text-sm"><Icon.Create data-icon="inline-start" class="size-4" aria-hidden="true" /> New repair</Button>
					<Button href={`/w/${slug}/projects/new?part_of=${a.id}`} variant="outline" class="h-10 px-3 text-sm"><Icon.Create data-icon="inline-start" class="size-4" aria-hidden="true" /> New project</Button>
					<Button type="button" variant="outline" class="h-10 px-3 text-sm" onclick={() => (linking = true)}><Icon.Link data-icon="inline-start" class="size-4" aria-hidden="true" /> Link an item</Button>
				</div>
			{/if}
		</div>
	{/if}
</section>
