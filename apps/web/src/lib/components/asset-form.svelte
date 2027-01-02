<!--
  The item form, for adding (kind chosen here) and editing (kind fixed).
  Fields of one kind only (status and owner for devices, starting stock for parts)
  appear for that kind. Works without JavaScript: all fields are sent and the
  API ignores the ones that do not apply.
-->
<script lang="ts">
	import { grow } from '#lib/client/autogrow.js';
	import { enhance } from '$app/forms';
	import { onMount, tick, untrack } from 'svelte';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import PriceFields from '#lib/components/price-fields.svelte';
	import TzField from '#lib/components/tz-field.svelte';
	import { dayOf } from '#lib/work-date.js';
	import { numberBox, ORIGINS, unitLabel, UNIT_GROUPS } from '#lib/units.js';
	import WhoSees from '#lib/components/who-sees.svelte';
	import RequiredNote from '#lib/components/required-note.svelte';
	import { fieldOf, type Field } from '#lib/fields.js';
	import VehicleFields from '#lib/components/vehicle/vehicle-fields.svelte';
	import PartOfField from '#lib/components/vehicle/part-of-field.svelte';
	import IdentityFields from '#lib/components/vehicle/identity-fields.svelte';
	import type { VehicleIdentity, VehicleType } from '#lib/vehicle/types.js';
	import { CONDITIONS, conditionOf, hasStatus, KINDS, statusesFor, statusTitle, type AssetKind } from '#lib/assets.js';
	import type { Asset, Visibility } from '#lib/server/api.js';
	import { examplesOf } from '#lib/examples.js';

	let {
		asset,
		kind: initialKind = 'device',
		error = '',
		values,
		submitLabel,
		cancelHref,
		canAddParts = true,
		kinds = ['device', 'project', 'tool', 'part'],
		formId = 'asset-form',
		actions = true,
		services = [],
		serviceId = 0,
		slug = '',
		partOf,
		visibility,
		fields = ['electronics'],
		field: startField = ''
	}: {
		/** what the workshop works on; with one, it is not asked */
		fields?: string[];
		/** adding: what to start with (from a list of one field) */
		field?: string;
		/** its workshop's: who sees it unless it is kept to the workshop's people */
		visibility: Visibility;
		/** its workshop, to choose a vehicle from */
		slug?: string;
		/** adding: the vehicle it is a part of */
		partOf?: { id: number; name: string; kind?: string; vehicle_type?: string; status?: string };
		/** repairs: the workshop's services, one of which it may be done under */
		services?: { id: number; name: string; field: string }[];
		/** the service picked to start with (adding from a service's page) */
		serviceId?: number;
		/** editing this asset; absent when adding */
		asset?: Asset;
		kind?: AssetKind;
		error?: string;
		/** what was typed, after a refusal */
		values?: Record<string, unknown>;
		submitLabel: string;
		cancelHref: string;
		canAddParts?: boolean;
		/** its id: other fields (photo captions) can belong to it with form= */
		formId?: string;
		/** its own Save and Cancel at the end (off when the page puts them elsewhere) */
		actions?: boolean;
		/** the kinds this page adds (one: no choice shown) */
		kinds?: AssetKind[];
	} = $props();

	// the hand-picked tags (the API also lists those found in text, marked manual: false)
	const tagsValue = $derived(
		values?.tags != null
			? String(values.tags)
			: ((asset as { tags?: { name: string; label: string; manual?: boolean }[] } | undefined)?.tags ?? [])
					.filter((t) => t.manual)
					.map((t) => t.label)
					.join(' ')
	);
	const v = (k: string, fallback: unknown = '') => String(values?.[k] ?? (asset as Record<string, unknown> | undefined)?.[k] ?? fallback ?? '');
	// The device owner's details, as typed after a refusal or as saved.
	const ov = (k: 'name' | 'address' | 'contact') => {
		const typed = values?.owner as Record<string, string> | undefined;
		return typed?.[k] ?? asset?.owner?.[k] ?? '';
	};
	// Set from the start, so the page as sent (and without JavaScript) has this kind's fields.
	let kind = $state<AssetKind>(untrack(() => asset?.kind ?? ((values?.kind as AssetKind) || initialKind)));
	// Electronics or a vehicle: asked in a workshop that does both (tools and
	// parts may be for either); what only vehicles have shows for vehicles.
	const fieldChoices = $derived<Field[]>(fields.length < 2 ? [] : hasStatus(kind) ? ['electronics', 'vehicle'] : ['electronics', 'vehicle', 'both']);
	const firstField = untrack(() => String(values?.field ?? asset?.field ?? (startField || (fields.length === 1 ? fields[0] : ''))));
	let field = $state(firstField);
	const vehicle = $derived(field === 'vehicle' && hasStatus(kind));
	let vehicleType = $state<VehicleType | ''>(untrack(() => (v('vehicle_type') as VehicleType) || ''));
	const eg = $derived(examplesOf(field));
	// Services of its own field only (not said yet: all).
	const ourServices = $derived(services.filter((s) => !field || s.field === 'both' || s.field === field));
	const example = $derived(
		vehicle
			? { name: vehicleType === 'motorcycle' ? 'Honda CB750, barn find' : 'BMW 325i, body-off', brand: vehicleType === 'motorcycle' ? 'Honda' : 'BMW', model: vehicleType === 'motorcycle' ? 'CB750' : '325i', year: vehicleType === 'motorcycle' ? '1971' : '1988' }
			: field === 'vehicle'
				? { name: kind === 'tool' ? 'Engine hoist' : 'Door seal, front left', brand: kind === 'tool' ? 'Torin' : 'Bosch', model: '', year: '' }
				: { name: { part: 'Capacitor 47µF 400V', tool: 'Oscilloscope', project: 'Weather station', device: 'Valve radio' }[kind], brand: kind === 'tool' ? 'Tektronix' : 'Grundig', model: kind === 'tool' ? '465' : '5040 W/3D', year: '1957' }
	);
	const choices = $derived(KINDS.filter((k) => kinds.includes(k.value) && (k.value !== 'part' || canAddParts)));

	// Adding a tool: its physical units, at least one. Each row is the same
	// fields as on the tool's page; the count follows from the rows.
	type UnitRow = { key: number; label: string; serial: string; condition: string; condition_note: string };
	let nextKey = 0;
	const blankUnit = (): UnitRow => ({ key: nextKey++, label: '', serial: '', condition: 'working', condition_note: '' });
	// what was typed before a refusal; later the rows themselves keep the typing
	const typedUnits = untrack(() => (values?.unit_list as Omit<UnitRow, 'key'>[] | undefined) ?? []);
	let units = $state<UnitRow[]>(typedUnits.length ? typedUnits.map((u) => ({ ...blankUnit(), ...u })) : [blankUnit()]);
	let unitsList: HTMLOListElement | undefined = $state();
	let hydrated = $state(false); // "Add another unit" needs JavaScript
	let today = $state('');
	onMount(() => {
		hydrated = true;
		today = dayOf(new Date());
	});

	async function addUnit() {
		units.push(blankUnit());
		await tick();
		unitsList?.querySelector<HTMLInputElement>('li:last-child input:not([type=hidden])')?.focus();
	}

	// Removing a unit asks first, like every removal.
	let removing = $state<number | null>(null);
	function removeUnit() {
		if (removing !== null) units.splice(removing, 1);
		removing = null;
	}

	$effect.pre(() => {
		kind = asset?.kind ?? ((values?.kind as AssetKind) || initialKind);
	});
	// Parts: how many to start with, and what they cost (as typed, after a refusal).
	let quantity = $state(untrack(() => Number(values?.quantity ?? 0)));
	let unit = $state(untrack(() => v('unit', 'pcs') || 'pcs'));
	const typedPrice = $derived((values?.price_typed ?? {}) as { price?: string; shop?: string; currency?: string });
	const thisYear = new Date().getFullYear();
	const statuses = $derived(statusesFor(kind, vehicle ? 'other' : ''));
	// What the odometer showed, as typed before a refusal.
	const typedOdometer = untrack(() => { const o = values?.odometer as { value?: number } | undefined; return o?.value !== undefined && o.value >= 0 ? String(o.value) : ''; });
	const selectClass =
		'border-input bg-background h-11 w-full rounded-md border px-3 text-base focus-visible:ring-ring/50 focus-visible:ring-3 focus-visible:outline-none';
</script>

<form id={formId} method="POST" action="?/save" use:enhance={() => async ({ update }) => update({ reset: false })} class="space-y-6">
	<RequiredNote />
	{#if error}
		<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>
	{/if}

	{#if !asset && choices.length === 1}
		<input type="hidden" name="kind" value={choices[0].value} />
	{:else if !asset}
		<fieldset class="space-y-3">
			<legend class="text-base font-medium">What is it?</legend>
			<div class="grid gap-3 sm:grid-cols-2">
				{#each choices as k (k.value)}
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

	{#if fieldChoices.length}
		<fieldset class="space-y-3">
			<legend class="text-base font-medium">What is it for? <span class="text-destructive" aria-hidden="true">*</span></legend>
			<div class="grid gap-3 sm:grid-cols-3">
				{#each fieldChoices as f (f)}
					{@const m = fieldOf(f)}
					<label class="has-checked:border-primary has-checked:bg-primary/5 flex cursor-pointer items-center gap-3 rounded-lg border p-3">
						<input type="radio" name="field" value={f} bind:group={field} required class="size-5 shrink-0" />
						<span class="flex items-center gap-1.5 text-base font-medium"><m.icon class="size-4 shrink-0" aria-hidden="true" />{f === 'vehicle' && hasStatus(kind) ? 'A vehicle' : m.label}</span>
					</label>
				{/each}
			</div>
			{#if !hasStatus(kind)}<p class="text-muted-foreground text-sm">It is offered for work of that field only. Choose both for what you use on either, like a multimeter or an M6 bolt.</p>{/if}
		</fieldset>
	{:else if !asset}
		<input type="hidden" name="field" value={field} />
	{/if}

	<div class="space-y-2">
		<Label for="name" class="text-base" required>Name</Label>
		<Input id="name" name="name" required maxlength={120} value={v('name')} placeholder={example.name} class="h-11 text-base" />
	</div>

	<!-- Brand, model and year: things made by someone (not a project of your own, unless it is built on a vehicle). -->
	{#if kind !== 'project' || vehicle}
	<div class="grid gap-4 sm:grid-cols-3">
		<div class="space-y-2">
			<Label for="brand" class="text-base" optional>Brand</Label>
			<Input id="brand" name="brand" maxlength={80} value={v('brand')} placeholder={example.brand} class="h-11 text-base" />
		</div>
		<div class="space-y-2">
			<Label for="model" class="text-base" optional>Model</Label>
			<Input id="model" name="model" maxlength={80} value={v('model')} placeholder={example.model} class="h-11 text-base" />
		</div>
		<div class="space-y-2">
			<Label for="year" class="text-base" optional>Year</Label>
			<Input id="year" name="year" type="number" min={1800} max={thisYear + 1} value={v('year')} placeholder={example.year} class="h-11 text-base" />
		</div>
	</div>
	{/if}

	{#if vehicle}
		<VehicleFields bind:type={vehicleType} value={v} adding={!asset} odometer={typedOdometer} />
	{/if}

	{#if kind === 'tool' && !asset}
		<!-- One row per physical unit (two identical scopes = two units), each
		     with its own serial and condition. At least one; more can be added
		     here or later on the tool's page. -->
		<fieldset class="space-y-3">
			<legend class="text-base font-medium">Units <span class="text-muted-foreground font-normal">{units.length}</span></legend>
			<p class="text-muted-foreground -mt-1 text-sm">One for each physical tool. Two identical oscilloscopes? Add a second unit.</p>
			<ol bind:this={unitsList} class="space-y-3">
				{#each units as u, i (u.key)}
					<li class="space-y-3 rounded-lg border p-4">
						<div class="flex items-center justify-between gap-3">
							<span class="flex items-center gap-2 text-base font-medium"><span class="size-2.5 rounded-full {conditionOf(u.condition).dot}" aria-hidden="true"></span>Unit {i + 1}</span>
							{#if units.length > 1}
								<Button type="button" variant="ghost" class="text-destructive h-9 text-sm" onclick={() => (removing = i)}>
									<Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> Remove
								</Button>
							{/if}
						</div>
						<!-- "Which one?" tells identical units apart; one unit needs no name (a hidden
						     field still sends the row). -->
						<div class="grid gap-3 {units.length > 1 ? 'sm:grid-cols-2' : ''}">
							{#if units.length > 1}
								<div class="space-y-1.5">
									<Label for={`new-unit-label-${u.key}`} class="text-sm" optional>Which one?</Label>
									<Input id={`new-unit-label-${u.key}`} name="unit_label" maxlength={60} bind:value={u.label} placeholder="Bench, Field bag, Shelf" class="h-10 text-base" />
								</div>
							{:else}
								<input type="hidden" name="unit_label" value={u.label} />
							{/if}
							<div class="space-y-1.5">
								<Label for={`new-unit-serial-${u.key}`} class="text-sm" optional>Serial number</Label>
								<Input id={`new-unit-serial-${u.key}`} name="unit_serial" maxlength={80} bind:value={u.serial} class="h-10 text-base" />
							</div>
						</div>
						<div class="space-y-1.5">
							<Label for={`new-unit-condition-${u.key}`} class="text-sm">Condition</Label>
							<select id={`new-unit-condition-${u.key}`} name="unit_condition" bind:value={u.condition} class={selectClass}>
								{#each CONDITIONS as c (c.value)}<option value={c.value}>{c.label}</option>{/each}
							</select>
						</div>
						<div class="space-y-1.5">
							<Label for={`new-unit-note-${u.key}`} class="text-sm" optional>Note on its condition</Label>
							<textarea
								id={`new-unit-note-${u.key}`}
								name="unit_note"
								rows="1"
								maxlength="500"
								bind:value={u.condition_note}
								placeholder={eg.toolCondition}
								oninput={(e) => grow(e.currentTarget)}
								class="border-input focus-visible:ring-ring/50 w-full resize-none overflow-hidden rounded-md border bg-transparent px-3 py-2 text-base focus-visible:ring-3 focus-visible:outline-none"
							></textarea>
						</div>
					</li>
				{/each}
			</ol>
			{#if hydrated}
				<Button type="button" variant="outline" class="h-11 w-full text-base" disabled={units.length >= 50} onclick={addUnit}>
					<Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add another unit
				</Button>
			{/if}
			<noscript><p class="text-muted-foreground text-sm">More units can be added on the tool's page after saving.</p></noscript>
		</fieldset>

		<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
			<AlertDialog.Content>
				<AlertDialog.Header>
					<AlertDialog.Title class="text-xl">Remove unit {removing === null ? '' : removing + 1}?</AlertDialog.Title>
					<AlertDialog.Description class="text-base">What you typed for this unit is lost. The tool keeps its other units.</AlertDialog.Description>
				</AlertDialog.Header>
				<AlertDialog.Footer>
					<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
					<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={removeUnit}><Icon.Delete class="size-5" aria-hidden="true" />Remove</AlertDialog.Action>
				</AlertDialog.Footer>
			</AlertDialog.Content>
		</AlertDialog.Root>
	{/if}

	<div class="grid gap-4 sm:grid-cols-2">
		{#if kind !== 'tool' && kind !== 'project' && !vehicle}
			<div class="space-y-2">
				<Label for="serial" class="text-base" optional>Serial number</Label>
				<Input id="serial" name="serial" maxlength={80} value={v('serial')} class="h-11 text-base" />
			</div>
		{/if}
		{#if statuses.length}
			<div class="space-y-2">
				<Label for="status" class="text-base">{statusTitle(kind)}</Label>
				<select id="status" name="status" class={selectClass}>
					{#each statuses as s (s.value)}
						<option value={s.value} selected={v('status', statuses[0].value) === s.value}>{s.label}</option>
					{/each}
				</select>
			</div>
		{/if}
	</div>

	{#if kind === 'part'}
		<!-- What to look for when buying it again, and where it is. -->
		<div class="grid gap-4 sm:grid-cols-2">
			<div class="space-y-2">
				<Label for="part_number" class="text-base" optional>Part number</Label>
				<Input id="part_number" name="part_number" maxlength={80} value={v('part_number')} placeholder={eg.partNumber} autocomplete="off" class="h-11 font-mono text-base" />
			</div>
			<div class="space-y-2">
				<Label for="origin" class="text-base" optional>Where it comes from</Label>
				<select id="origin" name="origin" class={selectClass}>
					<option value="" selected={!v('origin')}>Not said</option>
					{#each ORIGINS as o (o.value)}<option value={o.value} selected={v('origin') === o.value}>{o.label}</option>{/each}
				</select>
			</div>
			<div class="space-y-2">
				<Label for="spec" class="text-base" optional>Specification</Label>
				<Input id="spec" name="spec" maxlength={300} value={v('spec')} placeholder={eg.spec} autocomplete="off" class="h-11 text-base" />
			</div>
			<div class="space-y-2">
				<Label for="equivalents" class="text-base" optional>Equivalents</Label>
				<Input id="equivalents" name="equivalents" maxlength={300} value={v('equivalents')} placeholder={eg.equivalents} autocomplete="off" class="h-11 text-base" />
			</div>
			<div class="space-y-2">
				<Label for="location" class="text-base" optional>Kept in</Label>
				<Input id="location" name="location" maxlength={120} value={v('location')} placeholder="Drawer 2, shelf B" autocomplete="off" class="h-11 text-base" />
			</div>
			<div class="space-y-2">
				<Label for="unit" class="text-base">Counted in</Label>
				<select id="unit" name="unit" bind:value={unit} class={selectClass}>
					{#each UNIT_GROUPS as g (g.title)}<optgroup label={g.title}>{#each g.units as u (u.value)}<option value={u.value}>{u.name}{u.name.toLowerCase().startsWith(u.label) ? '' : ` (${u.label})`}</option>{/each}</optgroup>{/each}
				</select>
			</div>
			{#if !asset}
				<div class="space-y-2">
					<Label for="quantity" class="text-base">In stock{unit === 'pcs' ? '' : ` (${unitLabel(unit)})`}</Label>
					<Input id="quantity" name="quantity" type="number" min={0} max={1000000} step={numberBox(unit).step} inputmode={numberBox(unit).inputmode} bind:value={quantity} class="h-11 text-base" />
				</div>
			{/if}
			<div class="space-y-2">
				<Label for="min_stock" class="text-base" optional>Keep at least{unit === 'pcs' ? '' : ` (${unitLabel(unit)})`}</Label>
				<Input id="min_stock" name="min_stock" type="number" min={0} max={1000000} step={numberBox(unit).step} inputmode={numberBox(unit).inputmode} value={v('min_stock')} aria-describedby="min-stock-hint" class="h-11 text-base" />
				<p id="min-stock-hint" class="text-muted-foreground text-sm">Below it, the part goes on the shopping list.</p>
			</div>
		</div>
	{/if}

	{#if kind === 'part' && !asset}
		<PriceFields id="new" quantity={quantity || 0} {unit} price={typedPrice.price ?? ''} shop={typedPrice.shop ?? ''} currency={typedPrice.currency ?? ''} />
	{/if}

	<!-- A car or a motorcycle is a whole one; anything else may have come out of one. -->
	{#if slug && hasStatus(kind) && (asset?.part_of || partOf || (fields.includes('vehicle') && !asset?.pieces?.length && (vehicle ? vehicleType === 'other' : fields.length > 1)))}
		<PartOfField {slug} saved={asset?.part_of} start={partOf} self={asset?.id} />
	{/if}

	{#if kind === 'device' && ourServices.length}
		{@const picked = Number(values?.service_id ?? asset?.service?.id ?? serviceId ?? 0)}
		<div class="space-y-2">
			<Label for="service_id" class="text-base" optional>Service</Label>
			<select id="service_id" name="service_id" class={selectClass}>
				<option value="0" selected={!picked}>None</option>
				{#each ourServices as s (s.id)}
					<option value={s.id} selected={picked === s.id}>{s.name}</option>
				{/each}
			</select>
			<p class="text-muted-foreground text-sm">Which of this workshop's services the repair is done under. The service's page lists its repairs.</p>
		</div>
	{/if}

	{#if vehicle}<IdentityFields type={vehicleType} value={(values?.identity as Partial<VehicleIdentity> | undefined) ?? asset?.identity} />{/if}

	{#if kind === 'device'}
		<!-- Whose device it is, to return it after the repair. Personal data:
		     only the workshop's people see it. -->
		<fieldset id="owner" class="bg-muted/40 scroll-mt-24 space-y-4 rounded-lg border p-4">
			<legend class="sr-only">{vehicle ? 'Vehicle' : 'Device'} owner</legend>
			<div class="space-y-1">
				<p class="flex items-center gap-2 text-base font-semibold" aria-hidden="true"><Icon.Person class="size-5" />{vehicle ? 'Vehicle' : 'Device'} owner</p>
				<p class="text-muted-foreground flex items-start gap-1.5 text-sm"><Icon.Private class="mt-0.5 size-4 shrink-0" aria-hidden="true" />Only people in this workshop can see this. Visitors never do.</p>
			</div>
			<div class="grid gap-4 sm:grid-cols-2">
				<div class="space-y-2">
					<Label for="owner_name" class="text-base" optional>Name</Label>
					<Input id="owner_name" name="owner_name" maxlength={120} autocomplete="off" value={ov('name')} placeholder="Who it belongs to" class="bg-background h-11 text-base" />
				</div>
				<div class="space-y-2">
					<Label for="owner_contact" class="text-base" optional>Contact</Label>
					<Input id="owner_contact" name="owner_contact" maxlength={200} autocomplete="off" value={ov('contact')} placeholder="Phone or email" class="bg-background h-11 text-base" />
				</div>
			</div>
			<div class="space-y-2">
				<Label for="owner_address" class="text-base" optional>Address</Label>
				<Textarea id="owner_address" name="owner_address" rows={2} maxlength={500} autocomplete="off" value={ov('address')} placeholder="Where to return it" class="bg-background text-base" />
			</div>
		</fieldset>
	{/if}

	<div class="space-y-2">
		<Label for="notes" class="text-base" optional>Notes</Label>
		<Textarea id="notes" name="notes" rows={5} maxlength={5000} value={v('notes')} placeholder={kind === 'device' ? 'Its story: where it comes from, its past repairs…' : vehicle ? 'What it is going to be, and what it is built from…' : kind === 'project' ? 'What it does, the board, the pins, a link to the code…' : 'Anything worth knowing'} class="text-base" />
	</div>

	<div class="space-y-2">
		<Label for="tags" class="text-base" optional>Tags</Label>
		<Input id="tags" name="tags" maxlength={400} value={tagsValue} placeholder={field === 'vehicle' ? 'welding, carburetor, rust' : 'smps, audio, vintage'} autocomplete="off" data-tags class="text-base" />
		<p class="text-muted-foreground text-sm">Separate with spaces or commas. A #tag written in the notes or logbook counts too.</p>
	</div>

	{#if kind !== 'part'}
		<WhoSees {visibility} peopleOnly={Boolean(values?.people_only ?? asset?.people_only)} />
	{/if}

	{#if !asset && (kind === 'device' || kind === 'project')}
		<!-- Work begun before it was written down here: its first entry gets that day. -->
		<div class="space-y-2">
			<TzField />
			<Label for="started_on" class="text-base" optional>Started on</Label>
			<Input id="started_on" name="started_on" type="date" max={today || undefined} value={v('started_on')} class="h-11 text-base sm:max-w-60" />
			<p class="text-muted-foreground text-sm">For work begun earlier, even years ago. Empty means today.</p>
		</div>
		<!-- Adding a repair or project starts its logbook (with the status above); this is its text. -->
		<div class="space-y-2">
			<Label for="first_entry" class="text-base" optional>First logbook entry</Label>
			<Textarea
				id="first_entry"
				name="first_entry"
				rows={3}
				maxlength={20000}
				value={v('first_entry')}
				placeholder={vehicle ? 'How it came in: engine seized, both sills rusted, seats missing. Last driven in 1998.' : kind === 'device' ? 'How it came in: no sound, dial lamp out. The owner says it worked last year.' : 'Where it starts: ESP32 and a BME280, readings on an OLED.'}
				class="text-base"
			/>
			<p class="text-muted-foreground text-sm">The logbook starts with the status chosen above, and this text with it. Anyone who can see this {vehicle ? 'vehicle' : kind === 'device' ? 'device' : 'project'} can read it, so leave out the owner's details{vehicle ? ', the plate and the chassis number' : ''}.</p>
		</div>
	{/if}

	{#if actions}
		<div class="flex flex-col gap-3 sm:flex-row">
			<Button type="submit" class="h-11 w-full text-base sm:w-auto"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> {submitLabel}</Button>
			<Button href={cancelHref} variant="ghost" class="h-11 w-full text-base sm:w-auto"><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
		</div>
	{/if}
</form>
