<script lang="ts">
	import { enhance } from '$app/forms';
	import { page } from '$app/state';
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import PhotoGallery from '#lib/components/photo-gallery.svelte';
	import { assetSubtitle, CONDITIONS, conditionOf, kindOf, statusLabel, STATUSES } from '#lib/assets.js';
	import { breadcrumbs, siteOrigin, summarize } from '#lib/seo.js';
	import { inventoryListAddress } from '#lib/inventory-back.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	const a = $derived(data.asset);
	const kind = $derived(kindOf(a.kind));
	const photos = $derived(a.photos ?? []);
	const base = $derived(`/workshops/${w.slug}/inventory`);
	// Back to the list as it was left (kind, page); its first page without JavaScript.
	let backHref = $state('');
	$effect(() => {
		// ...and straight to this item's card there (scrolled into view, highlighted).
		backHref = `${inventoryListAddress(w.slug, base)}#asset-${a.id}`;
	});
	const origin = $derived(siteOrigin(page.url.origin));
	const url = $derived(`${origin}${base}/${a.id}`);
	// Stock form: the amount between the - and + buttons, and a reason box that
	// grows with what is typed. After a change, back to 1 and an empty reason.
	let amount = $state(1);
	function grow(t: HTMLTextAreaElement) {
		t.style.height = 'auto';
		t.style.height = `${t.scrollHeight + 2}px`;
	}
	const stockSubmit = ({ formElement }: { formElement: HTMLFormElement }) => async ({ result, update }: { result: { type: string }; update: (o?: { reset?: boolean }) => Promise<void> }) => {
		await update({ reset: result.type === 'success' });
		if (result.type === 'success') {
			amount = 1;
			const reason = formElement.querySelector('textarea');
			if (reason) reason.style.height = '';
		}
	};
	// Cancel in a unit form: put back what is saved (every field's defaultValue
	// follows the latest data) and close it.
	function cancelUnit(e: MouseEvent) {
		const button = e.currentTarget as HTMLButtonElement;
		button.form?.reset();
		for (const sel of button.form?.querySelectorAll('select[data-saved]') ?? []) {
			if (sel instanceof HTMLSelectElement) sel.value = sel.dataset.saved ?? sel.value;
		}
		button.form?.querySelectorAll('textarea').forEach((t) => (t.style.height = ''));
		const details = button.closest('details');
		if (details) details.open = false;
	}
	const fmt = (iso: string) => new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' });
	const step = $derived(STATUSES.findIndex((s) => s.value === a.status));
	// Anything for the wide left column? Otherwise the facts and stock stand alone.
	const hasMain = $derived(
		photos.length > 0 || a.can_edit || !!a.notes || (a.kind === 'device' && step >= 0) || (a.kind === 'tool' && !!a.units?.length)
	);
	/** A phone number or an email address as a link (call / write); anything else stays text. */
	function contactHref(c: string): string {
		const t = c.trim();
		if (/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(t)) return `mailto:${t}`;
		if (/^\+?[\d\s().-]{6,20}$/.test(t) && (t.match(/\d/g)?.length ?? 0) >= 6) return `tel:${t.replace(/[^\d+]/g, '')}`;
		return '';
	}
	const facts = $derived(
		[
			['Brand', a.brand],
			['Model', a.model],
			['Year', a.year ? String(a.year) : ''],
			['Serial number', a.serial]
		].filter(([, v]) => v)
	);
</script>

<!-- Devices and tools of public workshops are indexed; parts never are (members only). -->
<Seo
	title={`${a.name} · ${w.name}`}
	description={a.notes ? summarize(a.notes) : `${a.name}${assetSubtitle(a) ? ` (${assetSubtitle(a)})` : ''}, in the inventory of ${w.name} on a09f.`}
	path={`${base}/${a.id}`}
	noindex={w.visibility !== 'public' || a.kind === 'part'}
	image={photos[0]?.url}
	imageAlt={photos[0]?.caption || a.name}
	type="article"
	schema={[
		{
			'@type': 'IndividualProduct',
			'@id': `${url}#asset`,
			name: a.name,
			url,
			...(a.brand ? { brand: { '@type': 'Brand', name: a.brand } } : {}),
			...(a.model ? { model: a.model } : {}),
			...(a.year ? { productionDate: String(a.year) } : {}),
			...(a.serial ? { serialNumber: a.serial } : {}),
			...(a.notes ? { description: a.notes } : {}),
			...(photos.length ? { image: photos.map((p) => p.url) } : {})
		},
		breadcrumbs(origin, [
			{ name: 'a09f', path: '/' },
			{ name: w.name, path: `/workshops/${w.slug}` },
			{ name: 'Inventory', path: base },
			{ name: a.name, path: `${base}/${a.id}` }
		])
	]}
/>

<!-- "Which one?" tells identical units apart (Bench, Field bag); with a single
     unit there is nothing to tell apart, so it is not asked (but kept). -->
{#snippet unitFields(id: number, u: { label: string; serial: string; condition: string; condition_note: string } | undefined, askWhich: boolean)}
	<div class="grid gap-3 {askWhich ? 'sm:grid-cols-2' : ''}">
		{#if askWhich}
			<div class="space-y-1"><Label for={`unit-label-${id}`} class="text-sm">Which one? <span class="text-muted-foreground font-normal">(optional)</span></Label><Input id={`unit-label-${id}`} name="label" maxlength={60} value={u?.label ?? ''} defaultValue={u?.label ?? ''} placeholder="Bench, Field bag, Shelf" class="h-10 text-base" /></div>
		{:else}
			<input type="hidden" name="label" value={u?.label ?? ''} />
		{/if}
		<div class="space-y-1"><Label for={`unit-serial-${id}`} class="text-sm">Serial number</Label><Input id={`unit-serial-${id}`} name="serial" maxlength={80} value={u?.serial ?? ''} defaultValue={u?.serial ?? ''} class="h-10 text-base" /></div>
	</div>
	<div class="space-y-1">
		<Label for={`unit-condition-${id}`} class="text-sm">Condition</Label>
		<select id={`unit-condition-${id}`} name="condition" data-saved={u?.condition ?? 'working'} class="border-input bg-background h-10 w-full rounded-md border px-3 text-base">
			{#each CONDITIONS as c (c.value)}<option value={c.value} selected={(u?.condition ?? 'working') === c.value}>{c.label}</option>{/each}
		</select>
	</div>
	<div class="space-y-1">
		<Label for={`unit-note-${id}`} class="text-sm">Note on its condition <span class="text-muted-foreground font-normal">(optional)</span></Label>
		<textarea id={`unit-note-${id}`} name="condition_note" rows="1" maxlength="500" placeholder="CH2 noisy, trigger fine" value={u?.condition_note ?? ''} defaultValue={u?.condition_note ?? ''} oninput={(e) => grow(e.currentTarget)} class="border-input focus-visible:ring-ring/50 w-full resize-none overflow-hidden rounded-md border bg-transparent px-3 py-2 text-base focus-visible:ring-3 focus-visible:outline-none"></textarea>
	</div>
{/snippet}

<article class="space-y-6">
	<a href={backHref || `${base}#asset-${a.id}`} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />Inventory</a>

	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="min-w-0 space-y-2">
			<h2 class="text-2xl font-bold sm:text-3xl">{a.name}</h2>
			{#if assetSubtitle(a)}<p class="text-muted-foreground text-base sm:text-lg">{assetSubtitle(a)}</p>{/if}
			<div class="flex flex-wrap gap-2">
				<Badge variant="outline"><kind.icon class="size-3.5" aria-hidden="true" />{kind.label}</Badge>
				{#if a.kind === 'device' && a.status}<Badge variant={a.status === 'done' ? 'default' : 'secondary'}>{statusLabel(a.status)}</Badge>{/if}
				{#if a.kind === 'tool' && a.unit_count}<Badge variant="secondary">{a.unit_count} {a.unit_count === 1 ? 'unit' : 'units'}</Badge>{/if}
				{#if a.kind === 'part' && a.quantity !== undefined}<Badge variant={a.quantity === 0 ? 'destructive' : 'secondary'}>{a.quantity === 0 ? 'Out of stock' : `${a.quantity} in stock`}</Badge>{/if}
			</div>
		</div>
		{#if a.can_edit}
			<Button href={`${base}/${a.id}/edit`} variant="outline" class="h-11 text-base"><Icon.Edit data-icon="inline-start" class="size-5" aria-hidden="true" /> Edit</Button>
		{/if}
	</header>

	{#if form?.error}<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>{/if}

	<!-- Photos and the story on the left, the facts and stock beside them on the
	     right (below on phones). With nothing for the left, one column.
	     min-w-0: a long one-line stock reason (truncated) must not widen the page. -->
	<div class="grid gap-6 {hasMain ? 'lg:grid-cols-[2fr_1fr]' : ''}">
		{#if hasMain}
		<div class="min-w-0 space-y-6">
			<!-- Photos, each with its optional caption ("Rear panel: ..."); a tap opens the lightbox. -->
			{#if photos.length}
				<PhotoGallery {photos} name={a.name} />
			{:else if a.can_edit}
				<a href={`${base}/${a.id}/edit#photos`} class="text-muted-foreground hover:bg-muted flex min-h-48 flex-col items-center justify-center gap-2 rounded-xl border border-dashed p-8 text-base">
					<Icon.AddPhotos class="size-8" aria-hidden="true" /> Add photos
				</a>
			{/if}
			{#if a.kind === 'device' && step >= 0}
				<section class="space-y-2" aria-labelledby="status-title">
					<h3 id="status-title" class="text-lg font-semibold">Repair status</h3>
					<ol class="flex flex-wrap gap-2">
						{#each STATUSES as s, i (s.value)}
							<li class="rounded-full border px-3 py-1 text-sm {i < step ? 'text-muted-foreground' : i === step ? 'bg-primary text-primary-foreground border-primary font-medium' : 'text-muted-foreground border-dashed'}" aria-current={i === step ? 'step' : undefined}>
								{s.label}
							</li>
						{/each}
					</ol>
				</section>
			{/if}
			{#if a.notes}
				<section class="space-y-2" aria-labelledby="notes-title">
					<h3 id="notes-title" class="text-lg font-semibold">Notes</h3>
					<p class="text-base whitespace-pre-line sm:text-lg">{a.notes}</p>
				</section>
			{/if}
			{#if a.kind === 'tool' && a.units}
				<!-- One entry, several physical units: each with its own serial and condition. -->
				<section class="space-y-3" aria-labelledby="units-title">
					<h3 id="units-title" class="text-lg font-semibold">
						Units <span class="text-muted-foreground font-normal">{a.units.length}</span>
					</h3>
					{#if form?.unitError}<Alert variant="destructive"><AlertDescription>{form.unitError}</AlertDescription></Alert>{/if}
					<ul class="divide-y rounded-lg border">
						{#each a.units as u, i (u.id)}
							{@const c = conditionOf(u.condition)}
							<li class="p-3">
								{#snippet summary()}
									<span class="flex min-w-0 flex-1 flex-wrap items-center gap-x-3 gap-y-1">
										<span class="text-base font-medium">{u.label || `Unit ${i + 1}`}</span>
										<span class="inline-flex items-center gap-1.5 text-sm"><span class="size-2.5 rounded-full {c.dot}" aria-hidden="true"></span>{c.label}</span>
										{#if u.serial}<span class="text-muted-foreground text-sm">S/N {u.serial}</span>{/if}
									</span>
								{/snippet}
								{#if a.can_edit}
									<details class="group" open={form?.unitId === u.id && !!form?.unitError}>
										<summary class="flex cursor-pointer list-none items-center gap-2 [&::-webkit-details-marker]:hidden">
											{@render summary()}
											<span class="text-muted-foreground inline-flex items-center gap-1 text-sm"><Icon.Edit class="size-4" aria-hidden="true" />Edit</span>
										</summary>
										<form id={`unit-${u.id}`} method="POST" action="?/updateUnit" use:enhance={() => async ({ update }) => update({ reset: false })} class="mt-3 space-y-3">
											<input type="hidden" name="unit_id" value={u.id} />
											{@render unitFields(u.id, u, (a.units?.length ?? 0) > 1)}
										</form>
										<!-- [Remove]            [Cancel] [Save]: one row, outside both forms
										     (forms cannot nest); Save and Cancel belong to the edit form. -->
										<div class="mt-3 flex flex-wrap items-center justify-between gap-2">
											{#if a.units.length > 1}
												<form method="POST" action="?/deleteUnit" use:enhance>
													<input type="hidden" name="unit_id" value={u.id} />
													<ConfirmSubmit title={`Remove ${u.label || `unit ${i + 1}`}?`} description="This unit is removed from the tool. This cannot be undone." confirmLabel="Remove" confirmIcon={Icon.Delete} destructive variant="ghost" class="text-destructive h-10 text-base">
														<Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" /> Remove
													</ConfirmSubmit>
												</form>
											{:else}
												<span></span>
											{/if}
											<div class="flex gap-2">
												<Button type="button" form={`unit-${u.id}`} variant="ghost" class="h-10 text-base" onclick={cancelUnit}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
												<Button type="submit" form={`unit-${u.id}`} class="h-10 text-base"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save</Button>
											</div>
										</div>
									</details>
								{:else}
									<div class="flex items-center gap-2">{@render summary()}</div>
								{/if}
								{#if u.condition_note}<p class="text-muted-foreground mt-1.5 text-sm">{u.condition_note}</p>{/if}
							</li>
						{/each}
					</ul>
					{#if a.can_edit}
						<details class="rounded-lg border border-dashed p-3" open={form?.unitId === 0 && !!form?.unitError}>
							<summary class="flex cursor-pointer list-none items-center gap-2 text-base font-medium [&::-webkit-details-marker]:hidden">
								<Icon.Create class="size-5" aria-hidden="true" /> Add a unit
							</summary>
							<form method="POST" action="?/addUnit" use:enhance class="mt-3 space-y-3">
								{@render unitFields(0, undefined, true)}
								<div class="flex justify-end gap-2">
									<Button type="button" variant="ghost" class="h-10 text-base" onclick={cancelUnit}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
									<Button type="submit" class="h-10 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add unit</Button>
								</div>
							</form>
						</details>
					{/if}
				</section>
			{/if}
		</div>
		{/if}

		<aside class="min-w-0 space-y-6 {hasMain ? '' : 'max-w-xl'}">
			{#if facts.length}
				<dl class="divide-y rounded-lg border">
					{#each facts as [label, value] (label)}
						<div class="flex justify-between gap-4 p-3 text-base"><dt class="text-muted-foreground">{label}</dt><dd class="text-right font-medium">{value}</dd></div>
					{/each}
				</dl>
			{/if}

			<!-- Whose device it is: only the workshop's people get this from the API. -->
			{#if a.owner}
				{@const o = a.owner}
				<section class="space-y-3 rounded-lg border p-4" aria-labelledby="owner-title">
					<div class="space-y-1">
						<h3 id="owner-title" class="flex items-center gap-2 text-lg font-semibold"><Icon.Person class="size-5" aria-hidden="true" />Device owner</h3>
						<p class="text-muted-foreground flex items-center gap-1.5 text-sm"><Icon.Private class="size-4 shrink-0" aria-hidden="true" />Only people in this workshop see this.</p>
					</div>
					{#if o.name || o.contact || o.address}
						<dl class="space-y-2 text-base">
							{#if o.name}<div><dt class="sr-only">Name</dt><dd class="font-medium break-words">{o.name}</dd></div>{/if}
							{#if o.contact}
								{@const href = contactHref(o.contact)}
								<div class="flex items-start gap-2">
									<dt><Icon.Contact class="text-muted-foreground mt-1 size-4" aria-hidden="true" /><span class="sr-only">Contact</span></dt>
									<dd class="min-w-0 break-words">{#if href}<a {href} class="underline">{o.contact}</a>{:else}{o.contact}{/if}</dd>
								</div>
							{/if}
							{#if o.address}
								<div class="flex items-start gap-2">
									<dt><Icon.Address class="text-muted-foreground mt-1 size-4" aria-hidden="true" /><span class="sr-only">Address</span></dt>
									<dd class="min-w-0 break-words whitespace-pre-line">{o.address}</dd>
								</div>
							{/if}
						</dl>
					{:else}
						<p class="text-muted-foreground text-base">Not recorded yet.</p>
					{/if}
					{#if a.can_edit && !(o.name || o.contact || o.address)}
						<Button href={`${base}/${a.id}/edit#owner`} variant="outline" class="h-10 w-full text-base"><Icon.Edit data-icon="inline-start" class="size-4" aria-hidden="true" /> Add owner</Button>
					{/if}
				</section>
			{/if}

			{#if a.kind === 'part'}
				<section class="space-y-3 rounded-lg border p-4" aria-labelledby="stock-title">
					<h3 id="stock-title" class="text-lg font-semibold">Stock: {a.quantity}</h3>
					{#if a.can_edit}
						<!-- How many: a number between a red minus and a green plus, in one
						     box; typing works too (and without JavaScript). Then why, and
						     Add or Use. -->
						<form method="POST" action="?/stock" use:enhance={stockSubmit} class="space-y-3">
							{#if form?.stockError}<Alert variant="destructive"><AlertDescription>{form.stockError}</AlertDescription></Alert>{/if}
							<div class="space-y-1.5">
								<Label for="amount" class="text-sm">How many</Label>
								<div class="border-input focus-within:ring-ring/50 flex h-14 items-center gap-2 rounded-full border px-2 focus-within:ring-3">
									<button
										type="button"
										aria-label="Decrease"
										onclick={() => (amount = Math.max(1, amount - 1))}
										disabled={amount <= 1}
										class="bg-badge flex size-10 shrink-0 items-center justify-center rounded-full text-white transition-opacity hover:opacity-90 disabled:opacity-40"
									>
										<Icon.StockOut class="size-5" aria-hidden="true" />
									</button>
									<input
										id="amount"
										name="amount"
										type="number"
										inputmode="numeric"
										min="1"
										max="1000000"
										required
										bind:value={amount}
										class="min-w-0 flex-1 [appearance:textfield] bg-transparent text-center text-xl font-semibold tabular-nums outline-none [&::-webkit-inner-spin-button]:appearance-none [&::-webkit-outer-spin-button]:appearance-none"
									/>
									<button
										type="button"
										aria-label="Increase"
										onclick={() => (amount = Math.min(1_000_000, (Number(amount) || 0) + 1))}
										class="flex size-10 shrink-0 items-center justify-center rounded-full bg-green-700 text-white transition-opacity hover:opacity-90"
									>
										<Icon.Create class="size-5" aria-hidden="true" />
									</button>
								</div>
							</div>
							<div class="space-y-1.5">
								<Label for="reason" class="text-sm">Why <span class="text-muted-foreground font-normal">(optional)</span></Label>
								<textarea
									id="reason"
									name="reason"
									rows="1"
									maxlength="200"
									placeholder="Used in the Grundig"
									oninput={(e) => grow(e.currentTarget)}
									class="border-input focus-visible:ring-ring/50 w-full resize-none overflow-hidden rounded-md border bg-transparent px-3 py-2.5 text-base focus-visible:ring-3 focus-visible:outline-none"
								></textarea>
							</div>
							<div class="grid grid-cols-2 gap-2">
								<Button type="submit" name="direction" value="in" variant="outline" class="h-11 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add</Button>
								<Button type="submit" name="direction" value="out" variant="outline" class="h-11 text-base"><Icon.StockOut data-icon="inline-start" class="size-5" aria-hidden="true" /> Use</Button>
							</div>
						</form>
					{/if}
					{#if a.stock?.length}
						<h4 class="text-muted-foreground flex items-center gap-1.5 text-sm font-medium"><Icon.History class="size-4" aria-hidden="true" /> History</h4>
						<ul class="divide-y text-sm">
							{#each a.stock as m, i (i)}
								<li class="flex items-baseline justify-between gap-3 py-2">
									<span class="min-w-0"><span class="block truncate">{m.reason || (m.delta > 0 ? 'Added' : 'Used')}</span><span class="text-muted-foreground text-xs">{fmt(m.created_at)}{m.by ? ` · ${m.by}` : ''}</span></span>
									<span class="shrink-0 font-semibold tabular-nums {m.delta > 0 ? 'text-green-700 dark:text-green-400' : ''}">{m.delta > 0 ? `+${m.delta}` : m.delta}</span>
								</li>
							{/each}
						</ul>
					{/if}
				</section>
			{/if}

			{#if a.can_delete}
				<form method="POST" action="?/delete" use:enhance>
					<ConfirmSubmit
						title={`Remove ${a.name}?`}
						description="It and its photos are removed from the inventory for everyone. This cannot be undone."
						confirmLabel="Remove"
						confirmIcon={Icon.Delete}
						destructive
						variant="ghost"
						class="text-destructive h-11 w-full text-base"
					>
						<Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" /> Remove from inventory
					</ConfirmSubmit>
				</form>
			{/if}
		</aside>
	</div>
</article>
