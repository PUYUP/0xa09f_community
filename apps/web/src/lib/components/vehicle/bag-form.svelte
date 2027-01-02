<!--
  One bag: what is in it, where on the vehicle that was, its bolts, where the
  bag is kept and what is to be done with the part. Photos and a name are
  enough while the spanners are out; the rest can wait. For a new bag and an
  existing one (its photos then sit above the new ones).
-->
<script lang="ts">
	import { untrack, type Snippet } from 'svelte';
	import LogPhotoUploader, { type LogUpload } from '#lib/components/log-photo-uploader.svelte';
	import RequiredNote from '#lib/components/required-note.svelte';
	import * as Icon from '#lib/icons.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { openFirst } from '#lib/jobs.js';
	import { localDay } from '#lib/receipts.js';
	import { MARKS, MAX_BAG_PHOTOS, SIDES, VERDICTS, type Bag } from '#lib/vehicle/bags.js';
	import type { Asset } from '#lib/server/api.js';

	let {
		asset: a,
		slug,
		bag,
		number,
		places = [],
		jobId = 0,
		storedAt = '',
		error = '',
		photos
	}: {
		asset: Asset;
		slug: string;
		/** the one being changed */
		bag?: Bag;
		/** the number it has, or gets */
		number: number;
		/** where other bags are kept, to choose from */
		places?: string[];
		/** a new one starts from the bag before it */
		jobId?: number;
		storedAt?: string;
		error?: string;
		/** the photos it has already */
		photos?: Snippet;
	} = $props();

	let uploads = $state<LogUpload[]>([]);
	const room = $derived(MAX_BAG_PHOTOS - (bag?.photos.length ?? 0));
	let verdict = $state(untrack(() => bag?.verdict ?? ''));
	let mark = $state(untrack(() => bag?.mark ?? ''));
	const jobs = $derived(openFirst(a.jobs));
	const select = 'border-input bg-background h-11 w-full rounded-md border px-3 text-base';
	// More than the name and the place was said: shown open.
	const more = $derived(!!bag && !!(bag.note || bag.mark || bag.kept || bag.job));
</script>

<div class="space-y-5">
	<RequiredNote />
	{#if error}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}

	<LogPhotoUploader {slug} assetId={a.id} bind:uploads {room} to={`/w/${slug}/inventory/${a.id}/bags/photos`} what="bag" captions={false} inputId="bag-photos" empty={bag?.photos.length ? '' : 'Before it comes off: how it sits, which way round, where the washers go.'}>
		{@render photos?.()}
	</LogPhotoUploader>

	<div class="grid grid-cols-[6.5rem_1fr] gap-3">
		<div class="space-y-1.5">
			<Label for="bag-number" class="text-base" required>Bag no.</Label>
			<Input id="bag-number" name="number" required inputmode="numeric" pattern={'[0-9]{1,5}'} maxlength={5} value={number} autocomplete="off" class="h-11 text-center font-mono text-lg font-semibold tabular-nums" />
		</div>
		<div class="space-y-1.5">
			<Label for="bag-name" class="text-base" required>What is in it</Label>
			<Input id="bag-name" name="name" required maxlength={120} value={bag?.name ?? ''} autocomplete="off" placeholder="Front bumper bolts" class="h-11 text-base" />
		</div>
	</div>

	<div class="grid gap-3 sm:grid-cols-2">
		<div class="space-y-1.5">
			<Label for="bag-origin" class="text-base" optional>Where on the vehicle</Label>
			<Input id="bag-origin" name="origin" maxlength={200} value={bag?.origin ?? ''} autocomplete="off" placeholder="Behind the grille, upper row" class="h-11 text-base" />
		</div>
		<div class="space-y-1.5">
			<Label for="bag-side" class="text-base" optional>Side</Label>
			<select id="bag-side" name="side" class={select}>
				<option value="">Not one side</option>
				{#each SIDES as s (s.value)}<option value={s.value} selected={bag?.side === s.value}>{s.label}</option>{/each}
			</select>
		</div>
	</div>

	<div class="grid grid-cols-[6.5rem_1fr] gap-3">
		<div class="space-y-1.5">
			<Label for="bag-count" class="text-base">Bolts</Label>
			<Input id="bag-count" name="fastener_count" inputmode="numeric" pattern={'[0-9]{1,5}'} maxlength={5} value={bag?.fastener_count ?? ''} autocomplete="off" placeholder="How many" class="h-11 text-base tabular-nums" />
		</div>
		<div class="space-y-1.5">
			<Label for="bag-fasteners" class="text-base" optional>Which ones</Label>
			<Textarea id="bag-fasteners" name="fasteners" rows={1} maxlength={500} value={bag?.fasteners ?? ''} placeholder="M8×25, 10.9, 22 N·m, one longer at the top" class="min-h-11 text-base" />
		</div>
	</div>

	<div class="space-y-1.5">
		<Label for="bag-place" class="text-base" optional>Kept in</Label>
		<Input id="bag-place" name="stored_at" maxlength={120} value={bag ? (bag.stored_at ?? '') : storedAt} list="bag-places" autocomplete="off" placeholder="Shelf B2, blue box" class="h-11 text-base" />
		<datalist id="bag-places">{#each places as p (p)}<option value={p}></option>{/each}</datalist>
	</div>

	<fieldset class="space-y-2">
		<legend class="mb-2 text-base font-medium">What to do with it</legend>
		<div class="flex flex-wrap gap-2">
			{#each [{ value: '', label: 'Not decided', hint: '' }, ...VERDICTS] as v (v.value)}
				<label class="has-focus-visible:ring-ring/50 inline-flex h-10 cursor-pointer items-center gap-1.5 rounded-full border px-3.5 text-sm font-medium has-focus-visible:ring-3 {verdict === v.value ? 'bg-primary text-primary-foreground border-primary' : 'hover:bg-muted'}" title={v.hint}>
					<input type="radio" name="verdict" value={v.value} bind:group={verdict} class="sr-only" />
					{#if verdict === v.value}<Icon.Selected class="size-4" aria-hidden="true" />{/if}{v.label}
				</label>
			{/each}
		</div>
		<p class="text-muted-foreground min-h-5 text-sm" aria-live="polite">{VERDICTS.find((v) => v.value === verdict)?.hint ?? ''}</p>
	</fieldset>

	<details class="rounded-lg border px-3 py-2" open={more}>
		<summary class="flex min-h-9 cursor-pointer list-none items-center justify-between gap-2 text-base font-medium [&::-webkit-details-marker]:hidden">
			<span>More: day, job, how original, note</span><Icon.Expand class="size-5 shrink-0" aria-hidden="true" />
		</summary>
		<div class="space-y-4 pt-3 pb-2">
			<div class="grid gap-3 sm:grid-cols-2">
				<div class="space-y-1.5">
					<Label for="bag-day" class="text-base" required>Came off on</Label>
					<Input id="bag-day" name="removed_on" type="date" required value={bag?.removed_on ?? localDay()} class="h-11 text-base" />
				</div>
				{#if jobs.length}
					<div class="space-y-1.5">
						<Label for="bag-job" class="text-base" optional>Job</Label>
						<select id="bag-job" name="job_id" class={select}>
							<option value="0">No job in particular</option>
							{#each jobs as j (j.id)}<option value={j.id} selected={j.id === (bag ? bag.job?.id : jobId)}>{j.name}</option>{/each}
						</select>
					</div>
				{/if}
				<div class="space-y-1.5">
					<Label for="bag-mark" class="text-base" optional>How original</Label>
					<select id="bag-mark" name="mark" bind:value={mark} class={select}>
						<option value="">Nothing said</option>
						{#each MARKS as m (m.value)}<option value={m.value}>{m.label}</option>{/each}
					</select>
				</div>
				{#if mark}
					<div class="space-y-1.5">
						<Label for="bag-mark-year" class="text-base" optional>Year of the part, or of the work</Label>
						<Input id="bag-mark-year" name="mark_year" inputmode="numeric" pattern={'[0-9]{4}'} maxlength={4} value={bag?.mark_year ?? ''} autocomplete="off" placeholder="1986" class="h-11 text-base tabular-nums" />
					</div>
				{/if}
			</div>
			{#if mark}<p class="text-muted-foreground flex items-start gap-1.5 text-sm"><Icon.Show class="mt-0.5 size-4 shrink-0" aria-hidden="true" />Goes on the Originality list, which anyone who can see the vehicle reads. The bag itself stays in the workshop.</p>{/if}
			<label class="flex cursor-pointer items-start gap-3">
				<input type="checkbox" name="kept" value="1" checked={!!bag?.kept} class="mt-1 size-5 shrink-0" />
				<span><span class="block text-base font-medium">Keep the old part</span><span class="text-muted-foreground block text-sm">Not used again, and not thrown away: it belongs to the vehicle.</span></span>
			</label>
			<div class="space-y-1.5">
				<Label for="bag-note" class="text-base" optional>Note</Label>
				<Textarea id="bag-note" name="note" rows={2} maxlength={1000} value={bag?.note ?? ''} placeholder="The left clip was broken already" class="text-base" />
			</div>
		</div>
	</details>
</div>
