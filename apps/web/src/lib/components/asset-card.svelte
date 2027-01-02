<!--
  One item in a list: cover photo (or the kind's icon), name,
  brand/model/year, and the repair status (devices) or stock (parts).
-->
<script lang="ts">
	import { thumbSrcset } from '#lib/photo-sizes.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import * as Icon from '#lib/icons.js';
	import FieldMark from '#lib/components/field-mark.svelte';
	import StockBadge from '#lib/components/stock-badge.svelte';
	import StatusBadge from '#lib/components/status-badge.svelte';
	import { assetSubtitle, kindOf } from '#lib/assets.js';
	import { jobsDone } from '#lib/jobs.js';
	import { boughtOn } from '#lib/receipts.js';
	import type { Asset } from '#lib/server/api.js';

	let { asset: a, href, id, mark = false }: { asset: Asset; href: string; /** a tool or part says which field it is for (a workshop that does both) */ mark?: boolean; /** anchor for coming back to this card */ id?: string } = $props();
	const kind = $derived(kindOf(a.kind, a.vehicle_type));
	const subtitle = $derived(assetSubtitle(a));
</script>

<a {href} {id} class="asset-card hover:border-primary/50 bg-card flex h-full scroll-mt-24 flex-col overflow-hidden rounded-xl border transition-colors focus-visible:outline-2">
	<div class="bg-muted relative aspect-[4/3] w-full shrink-0 overflow-hidden">
		{#if a.cover_thumb_url}
			<img src={a.cover_thumb_url} srcset={thumbSrcset(a.cover_thumb_url)} sizes="auto, (min-width: 1024px) 20rem, (min-width: 640px) 50vw, 100vw" alt="" loading="lazy" class="absolute inset-0 size-full object-cover" />
		{:else}
			<div class="text-muted-foreground flex size-full items-center justify-center">
				<kind.icon class="size-12" aria-hidden="true" />
			</div>
		{/if}
		{#if a.photo_count > 1}
			<span class="absolute right-2 bottom-2 rounded-md bg-black/70 px-1.5 py-0.5 text-xs font-medium text-white">{a.photo_count} photos</span>
		{/if}
	</div>
	<div class="flex flex-1 flex-col gap-2 p-4">
		<div class="space-y-0.5">
			<p class="line-clamp-2 text-lg font-semibold">{a.name}</p>
			{#if subtitle}<p class="text-muted-foreground line-clamp-1 text-sm">{subtitle}</p>{/if}
			{#if a.part_of}<p class="text-muted-foreground line-clamp-1 text-sm">Part of {a.part_of.name}</p>{/if}
			{#if a.part_number}<p class="text-muted-foreground line-clamp-1 font-mono text-sm">{a.part_number}</p>{/if}
		</div>
		<div class="mt-auto flex flex-wrap items-center gap-2 text-sm">
			<Badge variant="outline"><kind.icon class="size-3.5" aria-hidden="true" />{kind.label}</Badge>
			{#if mark && (a.kind === 'tool' || a.kind === 'part')}<FieldMark field={a.field} />{/if}
			{#if a.people_only}<Badge variant="secondary" title="Only the workshop's people see it"><Icon.Private class="size-3.5" aria-hidden="true" />Workshop only</Badge>{/if}
			{#if (a.kind === 'device' || a.kind === 'project') && a.status}
				<StatusBadge kind={a.kind} status={a.status} outcome={a.outcome} />
				{#if a.jobs_total}<span class="text-muted-foreground inline-flex items-center gap-1 tabular-nums"><Icon.Jobs class="size-3.5 shrink-0" aria-hidden="true" />{jobsDone(a.jobs_done, a.jobs_total)}</span>{/if}
				{#if a.sent_open}<Badge variant="outline" class={a.sent_overdue ? 'border-red-600/60' : 'border-amber-500/60'}><span class="size-2 rounded-full {a.sent_overdue ? 'bg-red-600' : 'bg-amber-500'}" aria-hidden="true"></span>{a.sent_overdue ? 'Parts overdue' : 'Parts sent out'}</Badge>{/if}
				{#if a.help_count}<Badge variant="outline" class="border-amber-500/60 text-amber-900 dark:text-amber-200"><Icon.HelpWanted class="size-3.5" aria-hidden="true" />Help wanted{a.help_count > 1 ? ` (${a.help_count})` : ''}</Badge>{/if}
			{:else if a.kind === 'tool' && a.unit_count}
				<Badge variant="secondary">{a.unit_count} {a.unit_count === 1 ? 'unit' : 'units'}</Badge>
				{#if a.units_needing_attention}
					<Badge variant="outline" class="border-amber-500/60"><span class="size-2 rounded-full bg-amber-500" aria-hidden="true"></span>{a.units_needing_attention} {a.units_needing_attention === 1 ? 'needs' : 'need'} attention</Badge>
				{/if}
				{#if a.units_overdue}
					<Badge variant="outline" class="border-red-600/60"><span class="size-2 rounded-full bg-red-600" aria-hidden="true"></span>Calibration overdue{a.units_overdue > 1 ? ` (${a.units_overdue})` : ''}</Badge>
				{:else if a.calibration_due}
					<Badge variant="outline" class="border-amber-500/60"><span class="size-2 rounded-full bg-amber-500" aria-hidden="true"></span>Calibration due {boughtOn(a.calibration_due)}</Badge>
				{/if}
			{:else if a.kind === 'part' && a.quantity !== undefined}
				<StockBadge part={a} />
				{#if a.location}<span class="text-muted-foreground inline-flex min-w-0 items-center gap-1"><Icon.Address class="size-3.5 shrink-0" aria-hidden="true" /><span class="truncate">{a.location}</span></span>{/if}
			{/if}
			<!-- Someone is writing an entry on it (a draft): work in progress. -->
			{#if a.notes_open}<Badge variant="outline" class="border-green-600/50 text-green-800 dark:text-green-300"><span class="size-2 rounded-full bg-green-600" aria-hidden="true"></span>Being written</Badge>{/if}
		</div>
	</div>
</a>
