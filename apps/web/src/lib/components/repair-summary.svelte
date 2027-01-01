<!--
  How a repair ended, and the repair in three lines: symptom, cause, fix. For
  whoever has the same fault; its people write it here (the form opens in
  place). A repair that is done without an outcome says so, and asks.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { NOT_RECORDED, OUTCOMES, outcomeOf } from '#lib/outcomes.js';
	import type { Asset } from '#lib/server/api.js';

	let { asset: a, error = '' }: { asset: Asset; error?: string } = $props();

	const done = $derived(a.status === 'done');
	const outcome = $derived(outcomeOf(a.outcome));
	const lines = $derived(
		(
			[
				['Symptom', a.symptom],
				['Cause', a.cause],
				['Fix', a.fix],
				[a.outcome === 'partly_fixed' ? 'What is left' : 'Why not', a.outcome_reason]
			] as [string, string | undefined][]
		).filter(([, v]) => v)
	);
	const ask = $derived(done && !outcome);
	let open = $state(false);
	let saving = $state(false);
	let picked = $state('');
	$effect.pre(() => {
		picked = a.outcome ?? '';
	});
	$effect(() => {
		if (error) open = true;
	});
	const areaClass = 'min-h-10 resize-none py-2 text-base';
</script>

{#if done || lines.length || a.can_edit}
	<section class="space-y-3 rounded-lg border p-4 {ask && a.can_edit ? 'border-amber-500/50 bg-amber-500/5' : ''}" aria-labelledby="summary-title">
		<div class="flex flex-wrap items-center justify-between gap-x-3 gap-y-2">
			<h3 id="summary-title" class="flex flex-wrap items-center gap-x-3 gap-y-1 text-base font-semibold">
				Repair summary
				{#if done}
					<span class="inline-flex items-center gap-1.5 text-sm font-medium">
						<span class="size-2.5 rounded-full {outcome?.dot ?? 'bg-zinc-400'}" aria-hidden="true"></span>{outcome?.label ?? NOT_RECORDED}
					</span>
				{/if}
			</h3>
			{#if a.can_edit && !open}
				<Button type="button" variant="outline" class="h-9 px-3 text-sm" onclick={() => (open = true)}>
					{#if ask}<Icon.Create data-icon="inline-start" class="size-4" aria-hidden="true" /> Record the outcome{:else}<Icon.Edit data-icon="inline-start" class="size-4" aria-hidden="true" /> {lines.length || outcome ? 'Edit summary' : 'Write it'}{/if}
				</Button>
			{/if}
		</div>

		{#if !open}
			{#if lines.length}
				<dl class="space-y-2 text-base">
					{#each lines as [label, text] (label)}
						<div class="sm:grid sm:grid-cols-[7rem_1fr] sm:gap-3">
							<dt class="text-muted-foreground text-sm sm:pt-0.5">{label}</dt>
							<dd class="break-words whitespace-pre-line">{text}</dd>
						</div>
					{/each}
				</dl>
			{:else if a.can_edit}
				<p class="text-muted-foreground text-sm">{ask ? 'This repair is done. Did it work? Only repairs recorded as fixed count as fixed.' : 'Symptom, cause and fix in a few words: the first thing someone with the same fault looks for.'}</p>
			{/if}
		{/if}

		{#if a.can_edit && open}
			<form
				method="POST"
				action="?/setOutcome"
				use:enhance={() => {
					saving = true;
					return async ({ result, update }) => {
						await update({ reset: false });
						saving = false;
						if (result.type === 'success') open = false;
					};
				}}
				class="space-y-4"
			>
				{#if error}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}
				{#if done}
					<fieldset>
						<legend class="mb-2 text-base font-medium">How did it end?</legend>
						<div class="grid gap-2 sm:grid-cols-2">
							{#each OUTCOMES as o (o.value)}
								<label class="has-checked:border-primary has-checked:bg-primary/5 flex cursor-pointer items-start gap-3 rounded-lg border p-3">
									<input type="radio" name="outcome" value={o.value} bind:group={picked} class="mt-1 size-4 shrink-0" />
									<span><span class="flex items-center gap-1.5 text-base font-medium"><span class="size-2.5 rounded-full {o.dot}" aria-hidden="true"></span>{o.label}</span><span class="text-muted-foreground block text-sm">{o.hint}</span></span>
								</label>
							{/each}
						</div>
					</fieldset>
					{#if picked && picked !== 'fixed'}
						<div class="space-y-1.5">
							<Label for="outcome_reason" class="text-base" optional>{picked === 'partly_fixed' ? 'What is left' : 'Why not'}</Label>
							<Textarea id="outcome_reason" name="reason" maxlength={1000} rows={2} value={a.outcome_reason ?? ''} placeholder={picked === 'partly_fixed' ? 'FM still weak above 100 MHz' : 'No spare part to be found, or not worth the cost'} class={areaClass} />
						</div>
					{/if}
				{/if}
				{#each [['symptom', 'Symptom', a.symptom, 'No sound, dial lamp out'], ['cause', 'Cause', a.cause, 'C12 shorted, took R14 with it'], ['fix', 'Fix', a.fix, 'Replaced C12 and R14, set the bias to 35 mA']] as [name, label, value, hint] (name)}
					<div class="space-y-1.5">
						<Label for={name} class="text-base" optional>{label}</Label>
						<Textarea id={name} {name} maxlength={1000} rows={2} value={value ?? ''} placeholder={hint} class={areaClass} />
					</div>
				{/each}
				<p class="text-muted-foreground text-sm">Anyone who can see this repair reads this, so leave out the owner's details.</p>
				<div class="flex justify-end gap-2">
					<Button type="button" variant="ghost" class="h-11 text-base" onclick={() => { open = false; picked = a.outcome ?? ''; }}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
					<Button type="submit" class="h-11 text-base" disabled={saving}><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> {saving ? 'Saving…' : 'Save'}</Button>
				</div>
			</form>
		{/if}
	</section>
{/if}
