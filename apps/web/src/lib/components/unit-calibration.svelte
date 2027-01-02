<!--
  Under a tool's unit: when it was calibrated and when the next one is due
  (red once past, amber in the last 30 days), the earlier ones, and for those
  who can edit a form to record one. Visitors see nothing when it never was.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import CalibrationForm from '#lib/components/calibration-form.svelte';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import { foundText } from '#lib/calibrations.js';
	import { boughtOn } from '#lib/receipts.js';
	import type { AssetUnit, Calibration } from '#lib/server/api.js';

	let {
		unit: u,
		name,
		calibrations,
		canEdit,
		sheets,
		self,
		form
	}: {
		unit: AssetUnit;
		/** how it is called: "Bench", "Unit 2" */
		name: string;
		/** of this unit, the latest first */
		calibrations: Calibration[];
		canEdit: boolean;
		sheets: { id: number; name: string }[];
		/** the tool's address */
		self: string;
		form: Record<string, unknown> | null;
	} = $props();

	const last = $derived(calibrations[0]);
	const error = $derived(String(form?.calibrationError ?? ''));
	const failedAt = $derived(error ? String(form?.calibrationFor ?? '') : '');
	const summary = 'text-muted-foreground hover:text-foreground inline-flex h-10 cursor-pointer list-none items-center gap-1.5 text-sm font-medium [&::-webkit-details-marker]:hidden';

	// Saved or removed: the form closes; a refusal keeps what was typed.
	const submit = ({ formElement }: { formElement: HTMLFormElement }) => async ({ result, update }: { result: { type: string }; update: (o?: { reset?: boolean }) => Promise<void> }) => {
		await update({ reset: false });
		if (result.type === 'success') close(formElement);
	};
	function close(from: Element) {
		const d = from.closest('details');
		if (d) d.open = false;
	}
	let typed = $state(0); // Cancel: the fields start again
	function cancel(e: MouseEvent) {
		close(e.currentTarget as Element);
		typed++;
	}
</script>

{#snippet buttons(formId: string, label: string)}
	<Button type="button" variant="ghost" class="h-10 text-base" onclick={cancel}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
	<Button type="submit" form={formId} class="h-10 text-base"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> {label}</Button>
{/snippet}

{#if last || canEdit}
	<div class="mt-2 space-y-1">
		{#if last}
			<p class="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-sm">
				<Icon.Readings class="text-muted-foreground size-4 shrink-0" aria-hidden="true" />
				<span>Calibrated <span class="tabular-nums">{boughtOn(last.calibrated_on)}</span></span>
				{#if last.due_on && u.condition !== 'retired'}
					<span class="inline-flex items-center gap-1.5 {u.calibration_state === 'overdue' ? 'text-destructive font-medium' : ''}">
						{#if u.calibration_state}<span class="size-2.5 rounded-full {u.calibration_state === 'overdue' ? 'bg-red-600' : 'bg-amber-500'}" aria-hidden="true"></span>{:else}<span class="text-muted-foreground" aria-hidden="true">·</span>{/if}
						<span>{u.calibration_state === 'overdue' ? 'Next one was due' : u.calibration_state === 'soon' ? 'Next one due soon,' : 'Next one due'} <span class="tabular-nums">{boughtOn(last.due_on)}</span></span>
					</span>
				{/if}
			</p>
			<details class="group" open={failedAt.startsWith('c') && calibrations.some((c) => failedAt === `c${c.id}`)}>
				<summary class={summary}><Icon.Expand class="size-4 transition-transform group-open:rotate-180" aria-hidden="true" />{calibrations.length === 1 ? 'About this calibration' : `${calibrations.length} calibrations`}</summary>
				<ol class="divide-y rounded-lg border">
					{#each calibrations as c (c.id)}
						{@const fid = `calibration-${c.id}`}
						<li class="space-y-1 p-3">
							<p class="text-base font-medium tabular-nums">{boughtOn(c.calibrated_on)}{#if foundText(c)}<span class="ml-2 inline-flex items-center gap-1.5 text-sm font-normal"><span class="size-2.5 rounded-full {c.found === 'outside' ? 'bg-amber-500' : c.found === 'within' ? 'bg-green-600' : 'bg-muted-foreground'}" aria-hidden="true"></span>{foundText(c)}</span>{/if}</p>
							{#if c.by || c.reference}<p class="text-sm break-words">{c.by ? `By ${c.by}` : 'Held'}{c.reference ? ` against ${c.reference}` : ''}</p>{/if}
							{#if c.certificate}<p class="text-sm break-words">Certificate <span class="font-mono">{c.certificate}</span></p>{/if}
							{#if c.due_on}<p class="text-muted-foreground text-sm">Good until <span class="tabular-nums">{boughtOn(c.due_on)}</span></p>{/if}
							{#if c.note}<p class="text-sm break-words whitespace-pre-line">{c.note}</p>{/if}
							{#if c.sheet || c.entry_id}
								<p class="flex flex-wrap gap-x-4 gap-y-1 text-sm">
									{#if c.sheet}<a href={`${self}?tab=readings#sheet-${c.sheet.id}`} class="inline-flex min-h-8 items-center gap-1.5 underline"><Icon.Readings class="size-4 shrink-0" aria-hidden="true" />{c.sheet.name}</a>{/if}
									{#if c.entry_id}<a href={`${self}/log/${c.entry_id}`} class="inline-flex min-h-8 items-center gap-1.5 underline"><Icon.Logbook class="size-4 shrink-0" aria-hidden="true" />Logbook entry</a>{/if}
								</p>
							{/if}
							{#if canEdit}
								<details class="group/edit" open={failedAt === `c${c.id}`}>
									<summary class={summary}><Icon.Edit class="size-4" aria-hidden="true" />Edit</summary>
									{#if failedAt === `c${c.id}`}<Alert variant="destructive" class="mb-3"><AlertDescription>{error}</AlertDescription></Alert>{/if}
									<form id={fid} method="POST" action="?/updateCalibration" use:enhance={submit}>
										<input type="hidden" name="calibration_id" value={c.id} />
										{#key typed}<CalibrationForm id={fid} saved={c} {sheets} />{/key}
									</form>
									<div class="mt-3 flex flex-wrap items-center justify-between gap-2">
										<form method="POST" action="?/deleteCalibration" use:enhance>
											<input type="hidden" name="calibration_id" value={c.id} />
											<ConfirmSubmit title="Remove this calibration?" description={`The one of ${boughtOn(c.calibrated_on)} is taken off ${name}.${c.entry_id ? ' Its logbook entry stays.' : ''} This cannot be undone.`} confirmLabel="Remove" confirmIcon={Icon.Delete} destructive variant="ghost" class="text-destructive h-10 text-base">
												<Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" /> Remove
											</ConfirmSubmit>
										</form>
										<div class="flex gap-2">{@render buttons(fid, 'Save')}</div>
									</div>
								</details>
							{/if}
						</li>
					{/each}
				</ol>
			</details>
		{/if}
		{#if canEdit && u.condition !== 'retired'}
			<details class="group" open={failedAt === `u${u.id}`}>
				<summary class={summary}><Icon.Create class="size-4" aria-hidden="true" />Record a calibration</summary>
				<div class="space-y-3 rounded-lg border p-3">
					{#if failedAt === `u${u.id}`}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}
					<form id={`calibrate-${u.id}`} method="POST" action="?/addCalibration" use:enhance={submit}>
						<input type="hidden" name="unit_id" value={u.id} />
						{#key `${last?.id ?? 0}/${typed}`}<CalibrationForm id={`calibrate-${u.id}`} {last} {sheets} />{/key}
					</form>
					<div class="flex flex-wrap justify-end gap-2">{@render buttons(`calibrate-${u.id}`, 'Save calibration')}</div>
				</div>
			</details>
		{/if}
	</div>
{/if}
