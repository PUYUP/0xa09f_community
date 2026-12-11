<!--
  The inventory form, for adding (kind chosen here) and editing (kind fixed).
  Fields of one kind only (status for devices, starting stock for parts)
  appear for that kind. Works without JavaScript: all fields are sent and the
  API ignores the ones that do not apply.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { CONDITIONS, KINDS, STATUSES, type AssetKind } from '#lib/assets.js';
	import type { Asset } from '#lib/server/api.js';

	let {
		asset,
		kind: initialKind = 'device',
		error = '',
		values,
		submitLabel,
		cancelHref,
		canAddParts = true
	}: {
		/** editing this asset; absent when adding */
		asset?: Asset;
		kind?: AssetKind;
		error?: string;
		/** what was typed, after a refusal */
		values?: Record<string, unknown>;
		submitLabel: string;
		cancelHref: string;
		canAddParts?: boolean;
	} = $props();

	const v = (k: string, fallback: unknown = '') => String(values?.[k] ?? (asset as Record<string, unknown> | undefined)?.[k] ?? fallback ?? '');
	let kind = $state<AssetKind>('device');
	$effect.pre(() => {
		kind = asset?.kind ?? ((values?.kind as AssetKind) || initialKind);
	});
	const thisYear = new Date().getFullYear();
	const selectClass =
		'border-input bg-background h-11 w-full rounded-md border px-3 text-base focus-visible:ring-ring/50 focus-visible:ring-3 focus-visible:outline-none';
</script>

<form method="POST" action="?/save" use:enhance={() => async ({ update }) => update({ reset: false })} class="space-y-6">
	{#if error}
		<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>
	{/if}

	{#if !asset}
		<fieldset class="space-y-3">
			<legend class="text-base font-medium">What is it?</legend>
			<div class="grid gap-3 sm:grid-cols-3">
				{#each KINDS.filter((k) => k.value !== 'part' || canAddParts) as k (k.value)}
					<label class="has-checked:border-primary has-checked:bg-primary/5 flex cursor-pointer items-start gap-3 rounded-lg border p-3">
						<input type="radio" name="kind" value={k.value} bind:group={kind} class="mt-1 size-5 shrink-0" />
						<span>
							<span class="flex items-center gap-1.5 text-base font-medium"><k.icon class="size-4" aria-hidden="true" />{k.label}</span>
							<span class="text-muted-foreground block text-sm">{k.hint}</span>
						</span>
					</label>
				{/each}
			</div>
		</fieldset>
	{/if}

	<div class="space-y-2">
		<Label for="name" class="text-base">Name</Label>
		<Input id="name" name="name" required maxlength={120} value={v('name')} placeholder={kind === 'part' ? 'Capacitor 47µF 400V' : kind === 'tool' ? 'Oscilloscope' : 'Valve radio'} class="h-11 text-base" />
	</div>

	<div class="grid gap-4 sm:grid-cols-3">
		<div class="space-y-2">
			<Label for="brand" class="text-base">Brand</Label>
			<Input id="brand" name="brand" maxlength={80} value={v('brand')} placeholder={kind === 'tool' ? 'Tektronix' : 'Grundig'} class="h-11 text-base" />
		</div>
		<div class="space-y-2">
			<Label for="model" class="text-base">Model</Label>
			<Input id="model" name="model" maxlength={80} value={v('model')} placeholder={kind === 'tool' ? '465' : '5040 W/3D'} class="h-11 text-base" />
		</div>
		<div class="space-y-2">
			<Label for="year" class="text-base">Year</Label>
			<Input id="year" name="year" type="number" min={1800} max={thisYear + 1} value={v('year')} placeholder="1957" class="h-11 text-base" />
		</div>
	</div>

	{#if kind === 'tool' && !asset}
		<!-- Several identical tools are one entry with several units; each unit
		     gets its own serial number and condition on the item's page. -->
		<div class="grid gap-4 sm:grid-cols-2">
			<div class="space-y-2">
				<Label for="units" class="text-base">How many units</Label>
				<Input id="units" name="units" type="number" min={1} max={50} value={v('units', '1')} class="h-11 text-base" />
			</div>
			<div class="space-y-2">
				<Label for="condition" class="text-base">Condition</Label>
				<select id="condition" name="condition" class={selectClass}>
					{#each CONDITIONS as c (c.value)}
						<option value={c.value} selected={v('condition', 'working') === c.value}>{c.label}</option>
					{/each}
				</select>
			</div>
		</div>
	{/if}

	<div class="grid gap-4 sm:grid-cols-2">
		{#if kind !== 'tool' || !asset}
			<div class="space-y-2">
				<Label for="serial" class="text-base">Serial number{#if kind === 'tool'} <span class="text-muted-foreground font-normal">(first unit)</span>{/if}</Label>
				<Input id="serial" name="serial" maxlength={80} value={v('serial')} class="h-11 text-base" />
			</div>
		{/if}
		{#if kind === 'device'}
			<div class="space-y-2">
				<Label for="status" class="text-base">Repair status</Label>
				<select id="status" name="status" class={selectClass}>
					{#each STATUSES as s (s.value)}
						<option value={s.value} selected={v('status', 'received') === s.value}>{s.label}</option>
					{/each}
				</select>
			</div>
		{:else if kind === 'part' && !asset}
			<div class="space-y-2">
				<Label for="quantity" class="text-base">How many in stock</Label>
				<Input id="quantity" name="quantity" type="number" min={0} max={1000000} value={v('quantity', '0')} class="h-11 text-base" />
			</div>
		{/if}
	</div>

	<div class="space-y-2">
		<Label for="notes" class="text-base">Notes</Label>
		<Textarea id="notes" name="notes" rows={5} maxlength={5000} value={v('notes')} placeholder={kind === 'device' ? 'Its story, the fault, what you have tried…' : 'Anything worth knowing'} class="text-base" />
	</div>

	<div class="flex flex-col gap-3 sm:flex-row">
		<Button type="submit" class="h-11 w-full text-base sm:w-auto"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> {submitLabel}</Button>
		<Button href={cancelHref} variant="ghost" class="h-11 w-full text-base sm:w-auto"><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
	</div>
</form>
