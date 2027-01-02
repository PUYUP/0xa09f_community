<script lang="ts">
	import { smallUrl, cropSrcset } from '#lib/photo-sizes.js';
	import StatusChip from '#lib/components/status-chip.svelte';
	import { goto } from '$app/navigation';
	import EmptyState from '#lib/components/empty-state.svelte';
	import FollowButton from '#lib/components/follow-button.svelte';
	import HelpWantedBox from '#lib/components/help-wanted.svelte';
	import { grow } from '#lib/client/autogrow.js';
	import { enhance } from '$app/forms';
	import { page } from '$app/state';
	import Seo from '#lib/components/seo.svelte';
	import CommentThread from '#lib/components/comment-thread.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import PhotoGallery, { galleryRequest } from '#lib/components/photo-gallery.svelte';
	import AssetLogbook from '#lib/components/asset-logbook.svelte';
	import AssetDocuments from '#lib/components/asset-documents.svelte';
	import VehicleBags from '#lib/components/vehicle/vehicle-bags.svelte';
	import SentOut from '#lib/components/vehicle/sent-out.svelte';
	import Pieces from '#lib/components/vehicle/pieces.svelte';
	import Originality from '#lib/components/vehicle/originality.svelte';
	import IdentityCard from '#lib/components/vehicle/identity-card.svelte';
	import { modelHref, modelName } from '#lib/models.js';
	import EntryPhotos from '#lib/components/entry-photos.svelte';
	import ExpandableText from '#lib/components/expandable-text.svelte';
	import DevicePicker from '#lib/components/device-picker.svelte';
	import ShowOlder from '#lib/components/show-older.svelte';
	import AssetBom from '#lib/components/asset-bom.svelte';
	import AssetJobs from '#lib/components/asset-jobs.svelte';
	import AssetChecklists from '#lib/components/asset-checklists.svelte';
	import AssetReadings from '#lib/components/asset-readings.svelte';
	import UnitCalibration from '#lib/components/unit-calibration.svelte';
	import AssetCosts from '#lib/components/asset-costs.svelte';
	import RepairSummary from '#lib/components/repair-summary.svelte';
	import { Paged } from '#lib/paged.svelte.js';
	import { loadMore, type ListName } from '#lib/load-more.js';
	import { jobLabel, CONDITIONS, conditionOf, itemHref, kindOf, SECTION_LABEL, sectionOf, statusesFor, statusTitle } from '#lib/assets.js';
	import { breadcrumbs, siteOrigin } from '#lib/seo.js';
	import { itemArticle, itemDescription, itemTitle } from '#lib/item-seo.js';
	import { inventoryListAddress } from '#lib/inventory-back.js';
	import { compactCount } from '#lib/format.js';
	import { each, money, sum, unpriced } from '#lib/money.js';
	import { warrantyText } from '#lib/receipts.js';
	import EstimateStatus from '#lib/components/estimate-status.svelte';
	import InvoiceStatus from '#lib/components/invoice-status.svelte';
	import PriceFields from '#lib/components/price-fields.svelte';
	import PartLines from '#lib/components/part-lines.svelte';
	import StockBadge from '#lib/components/stock-badge.svelte';
	import { countText, numberBox, originLabel, perUnit, quantityText, stepped, unitLabel } from '#lib/units.js';
	import type { PageProps } from './$types';
	import FieldMark from '#lib/components/field-mark.svelte';
	import { distanceText } from '#lib/vehicle/types.js';
	import type { LogPhoto, PartUsed, StockMovement, ToolUse } from '#lib/server/api.js';
	import { examplesOf, showExamplesOf } from '#lib/examples.js';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	const a = $derived(data.asset);
	showExamplesOf(() => a.field);
	const eg = $derived(examplesOf(a.field));
	const kind = $derived(kindOf(a.kind, a.vehicle_type));
	const photos = $derived(a.photos ?? []);
	// The item's section (Repairs, Projects, Tools or Parts): its list and its
	// own address.
	const home = $derived(`/w/${w.slug}/${sectionOf(a.kind)}`);
	const self = $derived(`${home}/${a.id}`);
	/** approved by the customer, and not billed yet: the next invoice starts from it */
	const approved = $derived(a.estimates?.find((e) => e.status === 'approved' && !e.invoiced));
	// Back to the list as it was left (kind, page); its first page without JavaScript.
	let backHref = $state('');
	$effect(() => {
		// ...and straight to this item's card there (scrolled into view, highlighted).
		backHref = `${inventoryListAddress(w.slug, home)}#asset-${a.id}`;
	});
	const origin = $derived(siteOrigin(page.url.origin));
	// Stock form: the amount between the - and + buttons, and a reason box that
	// grows with what is typed. After a change, back to 1 and an empty reason.
	let amount = $state(1);
	let price = $state('');
	let shop = $state('');
	// "Used for", when using parts: from ?for= (opened from a job's parts or the shopping list), else none.
	type UsedFor = { id: number; name: string; status: string; kind?: string };
	let usedFor = $derived<UsedFor | null>(data.usedFor); // writable: the picker changes it
	const stockSubmit = ({ formElement }: { formElement: HTMLFormElement }) => async ({ result, update }: { result: { type: string }; update: (o?: { reset?: boolean }) => Promise<void> }) => {
		await update({ reset: result.type === 'success' });
		if (result.type === 'success') {
			amount = 1;
			price = shop = '';
			usedFor = data.usedFor;
			const reason = formElement.querySelector('textarea');
			if (reason) reason.style.height = '';
		}
	};
	// A price saved or removed: its form closes; a refusal keeps what was typed.
	const savePrice = ({ formElement }: { formElement: HTMLFormElement }) => async ({ result, update }: { result: { type: string }; update: (o?: { reset?: boolean }) => Promise<void> }) => {
		await update({ reset: false });
		const details = formElement.closest('details');
		if (result.type === 'success' && details) details.open = false;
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
	// The status steps of this kind (devices: repair, projects: build).
	const STEPS = $derived(statusesFor(a.kind, a.vehicle_type));
	/** A phone number or an email address as a link (call / write); anything else stays text. */
	function contactHref(c: string): string {
		const t = c.trim();
		if (/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(t)) return `mailto:${t}`;
		if (/^\+?[\d\s().-]{6,20}$/.test(t) && (t.match(/\d/g)?.length ?? 0) >= 6) return `tel:${t.replace(/[^\d+]/g, '')}`;
		return '';
	}
	// The long lists, a page at a time ("Show older"): the logbook's photos,
	// a part's stock history, the parts used in a device or tool.
	const page_ = <T,>(list: ListName, key: string) => (before: number, limit?: number) =>
		loadMore<Record<string, T[]> & { has_more: boolean }>(w.slug, a.id, list, { before, limit }).then((r) => ({ items: r[key], has_more: r.has_more }));
	const logPhotoPages = new Paged<LogPhoto>(() => a.log_photos ?? [], () => !!a.log_photos_has_more, page_<LogPhoto>('photos', 'photos'));
	const stockPages = new Paged<StockMovement>(() => a.stock ?? [], () => !!a.stock_has_more, page_<StockMovement>('stock', 'stock'));
	const partsPages = new Paged<PartUsed>(() => a.parts_used ?? [], () => !!a.parts_used_has_more, page_<PartUsed>('parts', 'parts_used'));
	const usedPages = new Paged<ToolUse>(() => a.used_in ?? [], () => !!a.used_in_has_more, page_<ToolUse>('used', 'used_in'));
	// Every photo from the logbook, each linked to its entry (on the page if it
	// is among the entries shown, else the logbook from that entry on).
	const logPhotos = $derived(
		logPhotoPages.items.map((p) => {
			const shown = (a.log ?? []).some((e) => e.id === p.entry_id);
			return { ...p, link: { href: `${self}${shown ? '' : `?log_from=${p.entry_id}`}#log-entry-${p.entry_id}`, label: `Entry of ${fmt(p.entry_created_at)}` } };
		})
	);
	const photoCount = $derived(photos.length + (a.log_photo_total ?? 0));
	// The page's tabs: the logbook (devices, tools) or the stock (parts) first,
	// then Photos, for everyone; Parts for the workshop's people, and for
	// visitors when it shows what it fitted; Details (owner, documents,
	// removing) for the workshop's people, who get those from the API.
	const member = $derived(a.documents !== undefined);
	const fitted = $derived(a.fitted ?? []);
	const partsTotal = $derived(Math.max(a.parts_used_parts ?? 0, fitted.length));
	const unit = $derived(a.unit ?? 'pcs'); // a part's
	const box = $derived(numberBox(unit));
	// Parts: with a list of parts needed (repairs, projects), how many of them
	// are all in ("3/5"), a dot when some must be bought; else how many went in.
	const bomIn = $derived((a.bom ?? []).filter((l) => l.used >= l.needed).length);
	const partsBadge = $derived(a.bom?.length ? `${bomIn}/${a.bom.length}` : undefined);
	type Tab = { value: string; label: string; icon: typeof Icon.Part; count: number; badge?: string; /** what the badge counts, for screen readers */ says?: string; /** something needs attention: what, for screen readers */ dot?: string; /** ...and is late */ late?: boolean; done?: boolean };
	const tabs = $derived<Tab[]>([
		...(a.kind === 'part'
			? [{ value: 'stock', label: 'Stock', icon: Icon.Part, count: 0 }]
			: [{ value: 'logbook', label: 'Logbook', icon: Icon.Logbook, count: a.log_total ?? 0 }]),
		...(a.kind === 'tool' ? [{ value: 'used', label: 'Used in', icon: Icon.History, count: a.used_in_total ?? 0 }] : []),
		// Repairs and projects: the jobs they are split into, for who can add them and, once there are some, everyone.
		...(a.jobs && (a.can_edit || a.jobs.length || a.checklists_total)
			? [{ value: 'jobs', label: 'Jobs', icon: Icon.Jobs, count: 0, badge: a.jobs_total ? `${a.jobs_done}/${a.jobs_total}` : undefined, done: !!a.jobs_total && a.jobs_done === a.jobs_total, says: 'jobs done' }]
			: []),
		// What was measured on it: for who can add it and, once there is some, everyone.
		...(a.kind !== 'part' && (a.can_edit || a.readings_total) ? [{ value: 'readings', label: 'Readings', icon: Icon.Readings, count: a.readings_total ?? 0 }] : []),
		// Parts: what was taken out and fitted; for members also what the job needs, the stock used and its cost.
		...(a.kind !== 'part' && (member || fitted.length)
			? [{ value: 'parts', label: 'Parts', icon: Icon.Part, count: partsTotal, badge: partsBadge, dot: (a.bom ?? []).some((l) => l.missing > 0) ? 'some to buy' : undefined, done: !!a.bom?.length && bomIn === a.bom.length, says: 'parts all in' }]
			: []),
		// A vehicle in pieces: what came off it and is out (its workshop's people), and how original it is (everyone).
		...(a.bags && (a.can_edit || a.bags.total || a.bags.sent)
			? [{ value: 'bags', label: 'Bags', icon: Icon.Bag, count: 0, badge: a.bags.total ? `${a.bags.total - a.bags.off}/${a.bags.total}` : undefined, done: !!a.bags.total && !a.bags.off && !a.bags.sent_open, says: 'bags refitted or explained', dot: a.bags.sent_overdue ? 'some parts sent out are late' : a.bags.sent_open ? 'some parts are sent out' : undefined, late: a.bags.sent_overdue > 0 }]
			: []),
		...(a.originality && (a.can_edit || a.originality.length) ? [{ value: 'originality', label: 'Originality', icon: Icon.Originality, count: a.originality.length }] : []),
		...(a.costs ? [{ value: 'costs', label: 'Costs', icon: Icon.Costs, count: 0 }] : []),
		{ value: 'photos', label: 'Photos', icon: Icon.Gallery, count: photoCount },
		// Repairs and projects: their discussion (anyone who can see them reads it).
		...(a.discussion !== undefined ? [{ value: 'discussion', label: 'Discuss', icon: Icon.Comment, count: a.discussion }] : []),
		...(member || a.can_delete ? [{ value: 'details', label: 'Details', icon: Icon.Details, count: a.documents?.length ?? 0 }] : [])
	]);
	// ?tab=bom: the old name of what is now in Parts.
	const tabParam = $derived(((t) => (t === 'bom' ? 'parts' : t))(page.url.searchParams.get('tab')));
	const tab = $derived(tabs.find((t) => t.value === tabParam)?.value ?? tabs[0].value);
	// The cover clicked in the header: on to the Photos tab, the tabs in view,
	// its lightbox opening on that photo (without JavaScript: just the tab).
	function openCover(e: MouseEvent) {
		if (e.metaKey || e.ctrlKey || e.shiftKey || e.button !== 0) return;
		e.preventDefault();
		galleryRequest.at = 0; // the gallery opens it as soon as it is there
		if (tab !== 'photos') goto(`${self}?tab=photos`, { reset: false });
		requestAnimationFrame(() => document.getElementById('item-tabs')?.scrollIntoView({ behavior: 'smooth', block: 'start' }));
	}
	// Since when the item has its status (the logbook's last change to it), for the status chip.
	const statusSince = $derived(((e) => e?.worked_at ?? e?.created_at)(a.log?.find((e) => e.status === a.status)));
	// For search engines and previews.
	const headline = $derived(itemTitle(a));
	const shown = $derived(photos[0] ?? a.log_photos?.[0]);
	const described = $derived(itemDescription(a, w.name));
	// Header grid columns (see the header): the cover only on phones; the
	// actions (editors) beside the name from sm up, in a row of their own on
	// phones, so the name keeps the width next to the cover.
	const headerCols = $derived(
		photos[0]
			? a.can_edit
				? 'grid-cols-[auto_1fr] sm:grid-cols-[auto_1fr_auto] lg:grid-cols-1'
				: 'grid-cols-[auto_1fr] lg:grid-cols-1'
			: a.can_edit
				? 'grid-cols-1 sm:grid-cols-[1fr_auto]'
				: 'grid-cols-1'
	);
	// Brand/model and badges run under the cover on phones.
	const textSpan = $derived(photos[0] ? 'col-span-2 col-start-1 sm:col-span-full lg:col-span-1' : 'col-span-full');
	// Brand, model, year and serial run under the name, each with its label.
	const make = $derived(
		[
			['Brand', a.brand],
			['Model', a.model],
			['Generation', a.generation],
			['Year', a.year ? String(a.year) : ''],
			['Engine', a.engine_code],
			['Odometer', a.odometer ? distanceText(a.odometer) : ''],
			['Serial', a.serial],
			// a part: what to look for, and where it is
			['Part number', a.part_number],
			['Specification', a.spec],
			['Equivalents', a.equivalents],
			['Kept in', a.location],
			['Keep at least', a.min_stock === undefined ? '' : quantityText(a.min_stock, a.unit)],
			['Comes from', originLabel(a.origin)]
		].filter(([, v]) => v)
	);
	const UNITS_SHOWN = 3; // the rest behind "Show more units"
	// Its model across a09f (devices and tools with a brand and model).
	const modelPage = $derived(a.model_page ? modelHref(a.model_page) : '');
</script>

<!-- The API says which items are worth finding: for anyone to see, with something to read (never a part). -->
<Seo
	title={`${headline} · ${w.name}`}
	description={described}
	path={`${self}`}
	noindex={!a.findable}
	image={shown?.url}
	imageAlt={shown?.caption || a.name}
	type="article"
	schema={[
		itemArticle(origin, self, a, w, { path: self, headline, description: described }),
		breadcrumbs(origin, [
			{ name: 'a09f', path: '/' },
			{ name: w.name, path: `/w/${w.slug}` },
			{ name: SECTION_LABEL[sectionOf(a.kind)], path: home },
			{ name: a.name, path: `${self}` }
		])
	]}
/>

<!-- "Which one?" tells identical units apart (Bench, Field bag); with a single
     unit there is nothing to tell apart, so it is not asked (but kept). -->
{#snippet unitFields(id: number, u: { label: string; serial: string; condition: string; condition_note: string } | undefined, askWhich: boolean)}
	<div class="grid gap-3 {askWhich ? 'sm:grid-cols-2' : ''}">
		{#if askWhich}
			<div class="space-y-1"><Label for={`unit-label-${id}`} class="text-sm" optional>Which one?</Label><Input id={`unit-label-${id}`} name="label" maxlength={60} value={u?.label ?? ''} defaultValue={u?.label ?? ''} placeholder="Bench, Field bag, Shelf" class="h-10 text-base" /></div>
		{:else}
			<input type="hidden" name="label" value={u?.label ?? ''} />
		{/if}
		<div class="space-y-1"><Label for={`unit-serial-${id}`} class="text-sm" optional>Serial number</Label><Input id={`unit-serial-${id}`} name="serial" maxlength={80} value={u?.serial ?? ''} defaultValue={u?.serial ?? ''} class="h-10 text-base" /></div>
	</div>
	<div class="space-y-1">
		<Label for={`unit-condition-${id}`} class="text-sm">Condition</Label>
		<select id={`unit-condition-${id}`} name="condition" data-saved={u?.condition ?? 'working'} class="border-input bg-background h-10 w-full rounded-md border px-3 text-base">
			{#each CONDITIONS as c (c.value)}<option value={c.value} selected={(u?.condition ?? 'working') === c.value}>{c.label}</option>{/each}
		</select>
	</div>
	<div class="space-y-1">
		<Label for={`unit-note-${id}`} class="text-sm" optional>Note on its condition</Label>
		<textarea id={`unit-note-${id}`} name="condition_note" rows="1" maxlength="500" placeholder={eg.toolCondition} value={u?.condition_note ?? ''} defaultValue={u?.condition_note ?? ''} oninput={(e) => grow(e.currentTarget)} class="border-input focus-visible:ring-ring/50 w-full resize-none overflow-hidden rounded-md border bg-transparent px-3 py-2 text-base focus-visible:ring-3 focus-visible:outline-none"></textarea>
	</div>
{/snippet}

{#snippet unitRow(u: NonNullable<typeof a.units>[number], i: number)}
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
						{#if (a.units?.length ?? 0) > 1}
							<form method="POST" action="?/deleteUnit" use:enhance>
								<input type="hidden" name="unit_id" value={u.id} />
								<ConfirmSubmit title={`Remove ${u.label || `unit ${i + 1}`}?`} description={`This unit is removed from the tool${u.calibrated_on ? ', with its calibrations' : ''}. This cannot be undone.`} confirmLabel="Remove" confirmIcon={Icon.Delete} destructive variant="ghost" class="text-destructive h-10 text-base">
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
			<UnitCalibration unit={u} name={u.label || ((a.units?.length ?? 0) > 1 ? `unit ${i + 1}` : 'this tool')} calibrations={(a.calibrations ?? []).filter((k) => k.unit_id === u.id)} canEdit={!!a.can_edit} sheets={data.sheets} {self} {form} />
	</li>
{/snippet}

<!-- What parts added earlier cost: recorded or corrected afterwards. -->
{#snippet priceForm(m: StockMovement)}
	{@const failed = form?.priceFor === m.id ? form?.priceError : ''}
	<details class="group" open={!!failed}>
		<summary class="text-muted-foreground hover:text-foreground inline-flex h-8 cursor-pointer list-none items-center gap-1 text-sm underline [&::-webkit-details-marker]:hidden">
			{#if m.cost}<Icon.Edit class="size-3.5" aria-hidden="true" />Edit price{:else}<Icon.Create class="size-3.5" aria-hidden="true" />Add price{/if}
		</summary>
		<div class="mt-1 space-y-3 rounded-lg border p-3">
			{#if failed}<Alert variant="destructive"><AlertDescription>{failed}</AlertDescription></Alert>{/if}
			<form id={`price-${m.id}`} method="POST" action="?/setPrice" use:enhance={savePrice}>
				<input type="hidden" name="movement_id" value={m.id} />
				<PriceFields id={`price-${m.id}`} quantity={m.delta} {unit} price={m.cost ? String(m.cost.amount / 100) : ''} shop={m.shop ?? ''} required />
			</form>
			<div class="flex flex-wrap items-center justify-between gap-2">
				{#if m.cost}
					<form method="POST" action="?/removePrice" use:enhance={savePrice}>
						<input type="hidden" name="movement_id" value={m.id} />
						<ConfirmSubmit title="Remove this price?" description={`What was paid for these ${quantityText(m.delta, unit)} is forgotten. The stock stays as it is; costs of repairs and projects are worked out without it.`} confirmLabel="Remove" confirmIcon={Icon.Delete} destructive variant="ghost" class="text-destructive h-10 text-base">
							<Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" /> Remove
						</ConfirmSubmit>
					</form>
				{:else}<span></span>{/if}
				<Button type="submit" form={`price-${m.id}`} class="h-10 text-base"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save price</Button>
			</div>
		</div>
	</details>
{/snippet}

{#snippet usedIcon(u: ToolUse)}{@const K = kindOf(u.asset_kind, u.vehicle_type).icon}<K class="text-muted-foreground size-4 shrink-0" aria-hidden="true" />{/snippet}

{#snippet itemActions()}
	{#if a.estimates && !a.estimates.length && !a.invoices?.length}<Button href={`/w/${w.slug}/estimates/new?repair=${a.id}`} variant="outline" class="h-10 justify-center px-3 text-sm sm:h-11 sm:px-4 sm:text-base"><Icon.Estimate data-icon="inline-start" class="size-4 sm:size-5" aria-hidden="true" /> Create estimate</Button>{/if}
	{#if a.invoices && !a.invoices.length}<Button href={`/w/${w.slug}/invoices/new?repair=${a.id}${approved ? `&estimate=${approved.id}` : ''}`} variant="outline" class="{a.estimates?.length ? 'col-span-2' : ''} h-10 justify-center px-3 text-sm sm:h-11 sm:px-4 sm:text-base"><Icon.Invoice data-icon="inline-start" class="size-4 sm:size-5" aria-hidden="true" /> Create invoice</Button>{/if}
	<Button href={`${self}/edit`} variant="outline" class="h-10 justify-center px-3 text-sm sm:order-last sm:justify-start sm:h-11 sm:px-4 sm:text-base"><Icon.Edit data-icon="inline-start" class="size-4 sm:size-5" aria-hidden="true" /> Edit</Button>
	<Button href={`${self}/label`} variant="outline" class="h-10 justify-center px-3 text-sm sm:justify-start sm:h-11 sm:px-4 sm:text-base"><Icon.Label data-icon="inline-start" class="size-4 sm:size-5" aria-hidden="true" /> Print label</Button>
{/snippet}

<article class="space-y-6">
	<a href={backHref || `${home}#asset-${a.id}`} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />{SECTION_LABEL[sectionOf(a.kind)]}</a>

	<!-- Wider screens: the name, its make, badges and description on the left, the
	     cover on the right (opening the Photos tab), like a product page. -->
	<div class="space-y-6 lg:grid lg:items-start lg:gap-x-8 lg:space-y-0 {photos[0] ? 'lg:grid-cols-[1fr_16rem]' : ''}">
	<div class="min-w-0 space-y-6">
	<!-- Phones: [cover][name] in the first row; brand/model and the badges below,
	     from the left edge (under the cover too); then the actions, side by side.
	     From sm up: [cover][name][actions]; wider screens show the cover on the
	     right, so: [name][actions]. -->
	<header class="grid items-start gap-x-3 gap-y-2 sm:gap-x-4 {headerCols}">
		{#if photos[0]}
			<a href={`${self}?tab=photos`} onclick={openCover} class="bg-muted col-start-1 row-start-1 size-16 shrink-0 overflow-hidden rounded-lg border lg:hidden" aria-label={`Photos of ${a.name}`}>
				<img src={smallUrl(photos[0].thumb_url)} alt="" loading="lazy" class="size-full object-cover" />
			</a>
		{/if}
		<h1 class="row-start-1 min-w-0 self-center text-2xl font-bold break-words sm:text-3xl {photos[0] ? 'col-start-2 lg:col-start-1' : 'col-start-1'}">{a.name}</h1>
		{#if make.length}
			<dl class="look-plate row-start-2 flex flex-wrap gap-x-4 gap-y-1 text-base sm:text-lg {textSpan}">
				{#each make as [label, value] (label)}
					<div class="flex items-baseline gap-1.5"><dt class="text-muted-foreground text-sm sm:text-base">{label}</dt>{#if label === 'Model' && a.model_page}<dd class="font-medium break-words"><a href={modelPage} class="font-medium">{value}</a></dd>{:else}<dd class="font-medium break-words">{value}</dd>{/if}</div>
				{/each}
			</dl>
		{/if}
		<div class="row-start-3 flex flex-wrap items-center gap-x-3 gap-y-2 {textSpan}">
				<Badge variant="outline"><kind.icon class="size-3.5" aria-hidden="true" />{kind.label}</Badge>
				{#if a.kind === 'tool' || a.kind === 'part'}<FieldMark field={a.field} />{/if}
				{#if a.part_of}{@const V = kindOf('device', a.part_of.vehicle_type)}<a href={itemHref(a.part_of.workshop.slug, a.part_of.kind, a.part_of.id)} class="inline-flex min-w-0 items-center gap-1.5 text-base"><V.icon class="size-4 shrink-0" aria-hidden="true" /><span class="break-words">Part of {a.part_of.name}</span></a>{/if}
				{#if a.people_only}<Badge variant="secondary" title="Only the workshop's people see it"><Icon.Private class="size-3.5" aria-hidden="true" />Workshop only</Badge>{/if}
				{#if STEPS.length && a.status}<StatusChip steps={STEPS} status={a.status} since={statusSince} title={statusTitle(a.kind)} outcome={a.outcome} repair={a.kind === 'device'} />{/if}
				{#if a.service}
					<a href={`/w/${page.params.slug}/services`} class="hover:underline" title="The service this repair is done under">
						<Badge variant="secondary" class="gap-1"><Icon.Service class="size-3.5" aria-hidden="true" />{a.service.name}</Badge>
					</a>
				{/if}
				{#if a.kind === 'tool' && a.unit_count}<Badge variant="secondary">{a.unit_count} {a.unit_count === 1 ? 'unit' : 'units'}</Badge>{/if}
				{#if a.kind === 'part' && a.quantity !== undefined}<StockBadge part={a} />{/if}
				<!-- Alone in the workshop there is no news for its owner: only who follows it. -->
				{#if a.follow}<FollowButton follow={a.follow} what={{ of: 'item', key: a.id }} name={a.name} label={`Follow this ${jobLabel(a.kind).toLowerCase()}`} own={w.my_role === 'owner' && w.member_count === 1} small />{/if}
			</div>
		{#if a.can_edit}
			<!-- With a cover, wider screens show these under it (the name keeps the room). -->
			<div class="col-span-full row-start-4 grid shrink-0 grid-cols-2 gap-2 sm:col-span-1 sm:row-start-1 sm:flex {photos[0] ? 'sm:col-start-3 lg:hidden' : 'sm:col-start-2'}">
				{@render itemActions()}
			</div>
		{/if}
	</header>

	{#if a.handover}
		<p class="bg-muted/40 flex flex-wrap items-center gap-x-3 gap-y-1 rounded-lg border px-4 py-3 text-base">
			<Icon.HandOver class="text-primary size-5 shrink-0" aria-hidden="true" />
			<span class="min-w-0 flex-1 break-words">Offered to {a.handover.to}. It stays here until they accept.</span>
			{#if a.can_delete}<a href={`${self}/hand-over`} class="font-medium underline">See the offer</a>{/if}
		</p>
	{/if}

	<!-- The description: a few lines with "Show more"; its web addresses are links. -->
	{#if a.notes}<ExpandableText text={a.notes} class="max-w-prose" />{/if}
	{#if a.tags?.length}
		<ul class="-mt-2 flex flex-wrap gap-x-3 gap-y-1 text-base" aria-label="Tags">
			{#each a.tags as t (t.name)}<li><a href={`/tags/${encodeURIComponent(t.name)}`} class="text-primary font-medium no-underline hover:underline">#{t.label}</a></li>{/each}
		</ul>
	{/if}
	<!-- Tools: their units under the description (the Logbook tab keeps to the logbook). -->
	{#if a.kind === 'tool' && a.units}
			<!-- One entry, several physical units: each with its own serial and condition. -->
			<section class="space-y-3" aria-label="Units">
				{#if form?.unitError}<Alert variant="destructive"><AlertDescription>{form.unitError}</AlertDescription></Alert>{/if}
				<ul class="divide-y rounded-lg border">
					{#each a.units.slice(0, UNITS_SHOWN) as u, i (u.id)}{@render unitRow(u, i)}{/each}
				</ul>
				{#if a.units.length > UNITS_SHOWN}
					{@const rest = a.units.length - UNITS_SHOWN}
					<details class="group -mt-1" open={!!form?.unitError && a.units.findIndex((u) => u.id === form?.unitId) >= UNITS_SHOWN}>
						<summary class="text-muted-foreground hover:text-foreground inline-flex h-10 cursor-pointer list-none items-center gap-1.5 text-sm font-medium [&::-webkit-details-marker]:hidden">
							<Icon.Expand class="size-4 transition-transform group-open:rotate-180" aria-hidden="true" /><span class="group-open:hidden">Show {rest} more {rest === 1 ? 'unit' : 'units'}</span><span class="hidden group-open:inline">Show fewer</span>
						</summary>
						<ul class="mt-1 divide-y rounded-lg border">
							{#each a.units.slice(UNITS_SHOWN) as u, i (u.id)}{@render unitRow(u, i + UNITS_SHOWN)}{/each}
						</ul>
					</details>
				{/if}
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
	{#if photos[0]}
		<div class="hidden space-y-2 lg:block">
		<a href={`${self}?tab=photos`} onclick={openCover} class="group bg-muted relative block overflow-hidden rounded-lg border" aria-label={`Photos of ${a.name}`}>
			<img src={photos[0].thumb_url} srcset={cropSrcset(photos[0])} sizes="20rem" loading="lazy" alt={photos[0].caption || a.name} class="aspect-[4/3] w-full object-cover transition-transform duration-300 group-hover:scale-[1.02]" />
			<span class="absolute right-2 bottom-2 inline-flex items-center gap-1 rounded-md bg-black/70 px-2 py-1 text-xs font-medium text-white"><Icon.Gallery class="size-3.5" aria-hidden="true" />{photoCount} {photoCount === 1 ? 'photo' : 'photos'}</span>
		</a>
		{#if a.can_edit}<div class="grid grid-cols-2 gap-2 [&>a]:justify-center [&>a[href*='/new?']]:col-span-2">{@render itemActions()}</div>{/if}
		</div>
	{/if}
	</div>


	<h2 class="sr-only">About this {jobLabel(a.kind).toLowerCase()}</h2>
	{#if a.kind === 'device'}<RepairSummary asset={a} error={form?.outcomeError ?? ''} />{/if}

	<!-- A vehicle's radio, engine and the like, each with its own page. With none yet, adding one is on the Parts tab. -->
	{#if a.pieces?.length}<Pieces asset={a} slug={w.slug} {form} />{/if}

	<!-- Others with the same brand and model: their repairs, problems and fixes. -->
	{#if a.model_page && a.model_page.others > 0}
		<a href={modelPage} class="hover:bg-muted flex items-center gap-3 rounded-lg border px-3 py-2.5 no-underline">
			<Icon.Discover class="text-primary size-5 shrink-0" aria-hidden="true" />
			<span class="min-w-0 flex-1 text-sm">
				<span class="text-foreground font-medium">{a.model_page.others} more {modelName(a.model_page)} to compare</span>
				<span class="text-muted-foreground block">What usually fails, the parts people replaced and what healthy ones measure</span>
			</span>
			<Icon.Next class="text-muted-foreground size-5 shrink-0" aria-hidden="true" />
		</a>
	{/if}

	<!-- Visitors: the manuals that are public anyway (members have them all under Details). -->
	{#if a.links?.length}
		<section class="space-y-2 rounded-lg border p-4" aria-labelledby="links-title">
			<h3 id="links-title" class="flex items-center gap-2 text-base font-semibold"><Icon.Document class="size-5" aria-hidden="true" />Manuals and links</h3>
			<ul class="space-y-1.5">
				{#each a.links as l (l.id)}
					<li><a href={l.url} target="_blank" rel="noopener noreferrer nofollow ugc" class="text-base break-words underline">{l.title}<Icon.External class="ml-1 inline size-3.5 align-baseline" aria-hidden="true" /><span class="sr-only">(opens in a new tab)</span></a></li>
				{/each}
			</ul>
		</section>
	{/if}

	<!-- Repairs and projects: stuck? ask everyone (the Needs help list, the Feed). -->
	{#if a.kind === 'device' || a.kind === 'project'}
		<HelpWantedBox open={a.help_open} canEdit={a.can_edit} kind={a.kind} discussionHref={`${self}?tab=discussion`} {form} />
	{/if}

	<!-- What its owner was told and billed (the workshop's people). -->
	{#if a.invoices?.length || a.estimates?.length}
		<section class="rounded-lg border" aria-label="Estimates and invoices">
			<ul class="divide-y">
				{#each a.estimates ?? [] as e (e.id)}
					<li><a href={`/w/${w.slug}/estimates/${e.id}`} class="hover:bg-muted flex flex-wrap items-center gap-x-3 gap-y-1 px-3 py-2.5 text-base no-underline">
						<Icon.Estimate class="text-muted-foreground size-5 shrink-0" aria-hidden="true" />
						<span class="font-medium">Estimate {e.number}</span>
						<EstimateStatus status={e.status} expired={e.expired} />
						<span class="ml-auto font-semibold tabular-nums">{money(e.total)}</span>
					</a></li>
				{/each}
				{#each a.invoices ?? [] as v (v.id)}
					<li><a href={`/w/${w.slug}/invoices/${v.id}`} class="hover:bg-muted flex flex-wrap items-center gap-x-3 gap-y-1 px-3 py-2.5 text-base no-underline">
						<Icon.Invoice class="text-muted-foreground size-5 shrink-0" aria-hidden="true" />
						<span class="font-medium">Invoice {v.number}</span>
						<InvoiceStatus paidOn={v.paid_on} />
						{#if v.warranty_until}<span class="text-muted-foreground inline-flex items-center gap-1 text-sm"><Icon.Warranty class="size-4" aria-hidden="true" />Warranty {warrantyText(v.warranty_until)}</span>{/if}
						<span class="ml-auto font-semibold tabular-nums">{money(v.total)}</span>
					</a></li>
				{/each}
			</ul>
			{#if a.can_edit}
				<div class="flex flex-wrap gap-x-4 border-t px-3">
					<a href={`/w/${w.slug}/estimates/new?repair=${a.id}`} class="text-muted-foreground hover:text-foreground flex h-10 items-center gap-1.5 text-sm underline"><Icon.Create class="size-4" aria-hidden="true" />{a.estimates?.length ? 'Another estimate' : 'New estimate'}</a>
					{#if a.invoices?.length}<a href={`/w/${w.slug}/invoices/new?repair=${a.id}${approved ? `&estimate=${approved.id}` : ''}`} class="text-muted-foreground hover:text-foreground flex h-10 items-center gap-1.5 text-sm underline"><Icon.Create class="size-4" aria-hidden="true" />Another invoice</a>{/if}
				</div>
			{/if}
		</section>
	{/if}

	{#if form?.error}<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>{/if}

	<!-- Tabs: the item at a glance, and the rarely needed parts for the
	     workshop's people (links: no JavaScript needed, Back works; switching
	     keeps the scroll position instead of jumping to the top). -->
	{#if tabs.length > 1}
		<nav id="item-tabs" class="grid scroll-mt-24 gap-1 sm:flex sm:flex-wrap sm:gap-2 {['', '', 'grid-cols-2', 'grid-cols-3', 'grid-cols-4', 'grid-cols-5', 'grid-cols-3', 'grid-cols-4', 'grid-cols-4', 'grid-cols-5', 'grid-cols-5'][tabs.length]}" aria-label="Item sections">
			{#each tabs as t (t.value)}
				{@const active = tab === t.value}
				<a
					href={t.value === tabs[0].value ? `${self}` : `${self}?tab=${t.value}`}
					aria-current={active ? 'page' : undefined}
					data-sveltekit-reset="false"
					class="relative flex min-w-0 flex-col items-center gap-0.5 rounded-lg border px-0.5 py-2 text-center text-xs leading-tight font-medium sm:h-10 sm:text-sm sm:flex-row sm:gap-1.5 sm:rounded-full sm:px-3.5 sm:py-0 {active
						? 'bg-primary text-primary-foreground border-primary'
						: 'hover:bg-muted'}"
				>
					<!-- The count: a small badge in the corner on phones (the label stays on one
					     line; "2/9" is wider, and stands beside the icon), next to the label on
					     wider screens. -->
					{#if t.badge}
						<span class="flex items-center gap-0.5 sm:contents">
							<t.icon class="size-5 shrink-0 sm:size-4" aria-hidden="true" />
							<span class="text-[11px] leading-5 font-semibold tabular-nums sm:hidden {t.done && !active ? 'text-green-700 dark:text-green-400' : ''}" aria-hidden="true">{t.badge}</span>
						</span>
					{:else}
						<t.icon class="size-5 sm:size-4" aria-hidden="true" />
					{/if}
					<span class="truncate">{t.label}{#if t.badge || t.count}<span class="font-normal max-sm:sr-only {active ? 'opacity-80' : t.done ? 'font-medium text-green-700 dark:text-green-400' : 'text-muted-foreground'}">{' '}{t.badge ?? compactCount(t.count)}</span>{/if}{#if t.badge}<span class="sr-only"> {t.says}</span>{/if}{#if t.dot}<span class="sr-only">, {t.dot}</span>{/if}</span>
					{#if t.count && !t.badge}
						<span class="absolute top-1 right-1 min-w-5 rounded-full px-1 text-[11px] leading-5 font-semibold tabular-nums sm:hidden {active ? 'text-primary bg-white' : 'bg-muted text-foreground'}" aria-hidden="true">{t.count > 99 ? '99+' : t.count}</span>
					{/if}
					{#if t.dot}<span class="absolute top-1 left-1 size-2.5 rounded-full {t.late ? 'bg-red-600' : 'bg-amber-500'} ring-2 sm:static sm:size-2 sm:ring-0 {active ? 'ring-primary' : 'ring-background'}" aria-hidden="true"></span>{/if}
				</a>
			{/each}
		</nav>
	{/if}

	<h2 class="sr-only">{tabs.find((t) => t.value === tab)?.label}</h2>
	<!-- Logbook / Stock and Photos: the tab on the left, the item at a glance
	     on the right (the repair or build status; below the tab on phones).
	     min-w-0: long one-line texts (truncated) must not widen the page. -->
	{#if tab === 'logbook' || tab === 'photos' || tab === 'stock' || tab === 'used'}
		<!-- The Photos tab is the photos alone, full width; the others have the item at a glance beside them. -->
		<div class="grid gap-6">
			<div class="min-w-0 space-y-6">
				{#if tab === 'logbook'}
					{#if a.can_edit || a.log?.length}
						<AssetLogbook asset={a} {form} older={data.older.log} job={data.job} />
					{:else}
						<EmptyState compact icon={Icon.Logbook} title="No logbook entries yet" text="Its steps, measurements and fixes show up here as they are written." />
					{/if}
					<!-- Visitors read on: what was measured and what went in, folded up, without
					     going through the tabs (and for search engines, which read one page). -->
					{#if !member && data.sheets.length}<AssetReadings asset={a} sheets={data.sheets} starts={null} slug={w.slug} {self} form={null} folded />{/if}
					{#if !member && fitted.length}
						<details class="group rounded-lg border">
							<summary class="flex min-h-11 cursor-pointer list-none items-center gap-2 px-3 [&::-webkit-details-marker]:hidden">
								<Icon.Expand class="size-5 shrink-0 -rotate-90 transition-transform group-open:rotate-0" aria-hidden="true" />
								<h3 class="flex items-baseline gap-2 text-base font-semibold">Parts taken out and fitted <span class="text-muted-foreground font-normal">{fitted.length}</span></h3>
							</summary>
							<div class="border-t p-3"><PartLines parts={fitted} partHref={(id) => itemHref(w.slug, 'part', id)} entryHref={(id) => `${self}/log/${id}`} /></div>
						</details>
					{/if}
				{:else if tab === 'used'}
					<!-- A tool's jobs: the logbook entries (of devices and other tools) it was used in. -->
					<section aria-label="Used in">
						{#if data.older.used}<p class="text-muted-foreground mb-3 text-sm">Older jobs. <a href={`${self}?tab=used`} class="underline">Back to the newest</a></p>{/if}
						{#if usedPages.items.length}
							<ul class="divide-y rounded-lg border">
								{#each usedPages.items as u (u.id)}
									<li class="p-3">
										<a href={`${itemHref(w.slug, u.asset_kind, u.asset_id)}?log_from=${u.entry_id}#log-entry-${u.entry_id}`} class="block space-y-0.5 hover:underline">
											<span class="flex items-center gap-2 text-base font-medium">{@render usedIcon(u)}<span class="break-words">{u.asset_name}</span></span>
											{#if u.excerpt}<span class="block text-sm break-words">{u.excerpt}</span>{/if}
											<span class="text-muted-foreground block text-sm">{fmt(u.entry_created_at)}</span>
										</a>
									</li>
								{/each}
							</ul>
							{#if usedPages.hasMore}
								<div class="mt-3"><ShowOlder href={`?tab=used&used_before=${usedPages.lastId}`} label="Show older jobs" loading={usedPages.loading} error={usedPages.error} onclick={usedPages.next} /></div>
							{/if}
						{:else}
							<EmptyState compact icon={Icon.History} title="Not used in a job yet" text="Pick it under “Tools used” when you write a logbook entry: every job it helped with shows up here." />
						{/if}
					</section>
				{:else if tab === 'photos'}
					<!-- The item's photos, then every photo from its logbook (each linked to its entry). -->
					{#if photos.length}
						<PhotoGallery {photos} name={a.name} title="Of the item" />
					{:else if a.can_edit}
						<a href={`${self}/edit#photos`} class="text-muted-foreground hover:bg-muted flex min-h-48 flex-col items-center justify-center gap-2 rounded-xl border border-dashed p-8 text-base">
							<Icon.AddPhotos class="size-8" aria-hidden="true" /> Add photos
						</a>
					{:else}
						<EmptyState compact icon={Icon.Gallery} title="No photos of it yet" />
					{/if}
					{#if logPhotos.length || data.older.photos}
						<section class="space-y-2" aria-labelledby="from-log-title">
							<h3 id="from-log-title" class="flex items-center gap-2 text-lg font-semibold">
								<Icon.Logbook class="text-muted-foreground size-5" aria-hidden="true" />From the logbook <span class="text-muted-foreground font-normal">{a.log_photo_total ?? logPhotos.length}</span>
							</h3>
							{#if data.older.photos}<p class="text-muted-foreground text-sm">Older photos. <a href={`${self}?tab=photos`} class="underline">Back to the newest</a></p>{/if}
							<EntryPhotos photos={logPhotos} label="from the logbook" wide />
							{#if logPhotoPages.hasMore}
								<ShowOlder href={`?tab=photos&photos_before=${logPhotoPages.lastId}`} label="Show more photos" loading={logPhotoPages.loading} error={logPhotoPages.error} onclick={logPhotoPages.next} />
							{/if}
						</section>
					{/if}
				{:else}
					{#if a.kind === 'part'}
						<section class="space-y-3 rounded-lg border p-4" aria-labelledby="stock-title">
						<h3 id="stock-title" class="text-lg font-semibold {(a.quantity ?? 0) < 0 ? 'text-destructive' : ''}">Stock: {quantityText(a.quantity ?? 0, unit)}</h3>
						{#if (a.quantity ?? 0) < 0}
							<!-- Parts were used from the logbook beyond what the stock said. -->
							<p class="rounded-md border border-amber-500/40 bg-amber-50 p-3 text-sm text-amber-900 dark:bg-amber-950 dark:text-amber-200">
								More were used than the stock said. Count what is in the drawer and add the difference with <strong>Add</strong>.
							</p>
						{/if}
						{#if a.price}
							{@const p = a.price}
							<!-- What it costs: the last purchase, and the average of all of them. -->
							<dl class="grid grid-cols-2 gap-3 text-base">
								<div>
									<dt class="text-muted-foreground text-sm">Last price</dt>
									<dd class="font-semibold tabular-nums">{each(p.last_cost, p.last_quantity, p.currency)} <span class="text-muted-foreground text-sm font-normal">{perUnit(unit)}</span></dd>
									<dd class="text-muted-foreground text-sm break-words">{fmt(p.last_at)}{p.last_shop ? ` · ${p.last_shop}` : ''}</dd>
								</div>
								<div>
									<dt class="text-muted-foreground text-sm">Average price</dt>
									<dd class="font-semibold tabular-nums">{each(p.total_cost, p.total_quantity, p.currency)} <span class="text-muted-foreground text-sm font-normal">{perUnit(unit)}</span></dd>
									<dd class="text-muted-foreground text-sm">Over {quantityText(p.total_quantity, unit)} bought</dd>
								</div>
							</dl>
						{/if}
						{#if a.can_edit}
							<!-- How many: a number between a red minus and a green plus, in one
							     box; typing works too (and without JavaScript). Then why, and
							     Add or Use. -->
							<form method="POST" action="?/stock" use:enhance={stockSubmit} class="space-y-3">
								{#if form?.stockError}<Alert variant="destructive"><AlertDescription>{form.stockError}</AlertDescription></Alert>{/if}
								<input type="hidden" name="unit" value={unit} />
								<div class="space-y-1.5">
									<Label for="amount" class="text-sm">{unit === 'pcs' ? 'How many' : `How much (${unitLabel(unit)})`}</Label>
									<div class="border-input focus-within:ring-ring/50 flex h-14 items-center gap-2 rounded-full border px-2 focus-within:ring-3">
										<button
											type="button"
											aria-label="Decrease"
											onclick={() => (amount = stepped(amount, -1, unit, 1_000_000))}
											disabled={amount <= box.min}
											class="bg-badge flex size-10 shrink-0 items-center justify-center rounded-full text-white transition-opacity hover:opacity-90 disabled:opacity-40"
										>
											<Icon.StockOut class="size-5" aria-hidden="true" />
										</button>
										<input
											id="amount"
											name="amount"
											type="number"
											inputmode={box.inputmode}
											min={box.min}
											step={box.step}
											max="1000000"
											required
											bind:value={amount}
											class="min-w-0 flex-1 [appearance:textfield] bg-transparent text-center text-xl font-semibold tabular-nums outline-none [&::-webkit-inner-spin-button]:appearance-none [&::-webkit-outer-spin-button]:appearance-none"
										/>
										<button
											type="button"
											aria-label="Increase"
											onclick={() => (amount = stepped(amount, 1, unit, 1_000_000))}
											class="flex size-10 shrink-0 items-center justify-center rounded-full bg-green-700 text-white transition-opacity hover:opacity-90"
										>
											<Icon.Create class="size-5" aria-hidden="true" />
										</button>
									</div>
								</div>
								<PriceFields id="add" quantity={Number(amount) || 0} {unit} bind:price bind:shop note="Only when you add parts." />
								<div class="space-y-1.5">
									<Label for="reason" class="text-sm" optional>Why</Label>
									<textarea
										id="reason"
										name="reason"
										rows="1"
										maxlength="200"
										placeholder={eg.stockWhy}
										oninput={(e) => grow(e.currentTarget)}
										class="border-input focus-visible:ring-ring/50 w-full resize-none overflow-hidden rounded-md border bg-transparent px-3 py-2.5 text-base focus-visible:ring-3 focus-visible:outline-none"
									></textarea>
								</div>
								{#if a.workshop}
									<!-- Using parts: say which device they went into (shown on its page), found by searching. -->
									<div class="space-y-1.5">
										<Label for="device-select" class="text-sm" optional>Used for</Label>
										<DevicePicker slug={a.workshop.slug} field={a.field} bind:chosen={usedFor} />
										<p class="text-muted-foreground text-xs">Only when you use parts.</p>
									</div>
								{/if}
								<div class="grid grid-cols-2 gap-2">
									<Button type="submit" name="direction" value="in" variant="outline" class="h-11 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add</Button>
									<Button type="submit" name="direction" value="out" variant="outline" class="h-11 text-base"><Icon.StockOut data-icon="inline-start" class="size-5" aria-hidden="true" /> Use</Button>
								</div>
							</form>
						{/if}
						{#if stockPages.items.length}
							<h4 class="text-muted-foreground flex items-center gap-1.5 text-sm font-medium"><Icon.History class="size-4" aria-hidden="true" /> History <span class="font-normal">{a.stock_total ?? ''}</span></h4>
							{#if data.older.stock}<p class="text-muted-foreground text-sm">Older changes. <a href={`${self}`} class="underline">Back to the newest</a></p>{/if}
							<ul class="divide-y text-sm">
								{#each stockPages.items as m (m.id)}
									<li class="py-2">
									<div class="flex items-baseline justify-between gap-3">
										<span class="min-w-0"
											><span class="block truncate">{m.reason || (m.receipt_id ? 'Bought' : m.delta > 0 ? 'Added' : 'Used')}</span>{#if m.device_id}{@const DK = m.device_kind === 'project' ? Icon.Project : Icon.Device}<a href={itemHref(w.slug, m.device_kind || 'device', m.device_id)} class="flex items-center gap-1 truncate text-xs underline"
													><DK class="size-3.5 shrink-0" aria-hidden="true" /><span class="truncate">{m.device_name}</span></a
												>{/if}<span class="text-muted-foreground text-xs">{fmt(m.created_at)}{m.by ? ` · ${m.by}` : ''}{m.shop ? ` · ${m.shop}` : ''}</span></span
										>
										<span class="shrink-0 text-right">
											<span class="block font-semibold tabular-nums {m.delta > 0 ? 'text-green-700 dark:text-green-400' : ''}">{m.delta > 0 ? '+' : ''}{quantityText(m.delta, unit)}</span>
											{#if m.cost}<span class="block tabular-nums">{money(m.cost)}</span>{/if}
										</span>
									</div>
									{#if m.receipt_id}
										<!-- Its price is the receipt's: changed there. -->
										<a href={`/w/${w.slug}/receipts/${m.receipt_id}`} class="text-muted-foreground hover:text-foreground inline-flex h-8 items-center gap-1 text-sm underline"><Icon.Receipt class="size-3.5" aria-hidden="true" />Receipt</a>
									{:else if m.delta > 0 && a.can_edit}{@render priceForm(m)}{/if}
									</li>
								{/each}
							</ul>
							{#if stockPages.hasMore}
								<ShowOlder href={`?stock_before=${stockPages.lastId}#stock-title`} label="Show older changes" loading={stockPages.loading} error={stockPages.error} onclick={stockPages.next} />
							{/if}
						{/if}
						</section>
				{/if}
				{/if}
			</div>

		</div>
	{:else if tab === 'parts'}
		<!-- Parts: what the job needs, with what to buy on top (members; repairs,
		     projects), then what was taken out and fitted (visitors too, when the
		     workshop shows it), then the stock it used and its cost (members). -->
		<div class="space-y-8">
		{#if a.bom}<AssetBom asset={a} {form} />{/if}
		{#if fitted.length}
			<section class="space-y-3" aria-labelledby="fitted-title">
				<h3 id="fitted-title" class="flex items-baseline gap-2 text-lg font-semibold">Taken out and fitted <span class="text-muted-foreground text-base font-normal">{fitted.length}</span></h3>
				{#if member}
					<p class="text-muted-foreground flex items-start gap-1.5 text-sm">
						{#if w.show_parts}<Icon.Show class="mt-0.5 size-4 shrink-0" aria-hidden="true" /><span>Anyone who can see this {jobLabel(a.kind).toLowerCase()} sees this list. The stock, prices and shops stay in the workshop.</span>
						{:else}<Icon.Private class="mt-0.5 size-4 shrink-0" aria-hidden="true" /><span>Only people in this workshop see this list.{#if w.permissions.includes('edit_settings')}{' '}<a href={`/w/${w.slug}/settings#show-parts`} class="underline">Show it to visitors</a>{/if}</span>{/if}
					</p>
				{/if}
				<PartLines parts={fitted} partHref={(id) => itemHref(w.slug, 'part', id)} entryHref={(id) => `${self}/log/${id}`} />
			</section>
		{/if}
		{#if a.can_edit && a.pieces && !a.pieces.length && !a.part_of}<Pieces asset={a} slug={w.slug} {form} />{/if}
		{#if member}
		<section class="space-y-3" aria-labelledby="parts-used-title">
			<h3 id="parts-used-title" class="flex items-baseline gap-2 text-lg font-semibold">Used from the stock <span class="text-muted-foreground text-base font-normal">{a.parts_used_parts ?? 0} {a.parts_used_parts === 1 ? 'part' : 'parts'}</span></h3>
			{#if a.parts_cost?.totals.length}
				<!-- What they cost: the average paid for each part by the time it was used. -->
				<p class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1 rounded-lg border px-3 py-2.5">
					<span class="text-base font-medium">Parts cost</span>
					<span class="text-lg font-semibold tabular-nums">{sum(a.parts_cost)}</span>
					{#if a.parts_cost.unpriced}<span class="text-muted-foreground w-full text-sm">Not counted: {unpriced(a.parts_cost)}. Add what you paid in the part's stock history.</span>{/if}
				</p>
			{:else if a.parts_cost?.unpriced}
				<p class="text-muted-foreground text-sm">No cost yet: add what you paid in each part's stock history.</p>
			{/if}
			{#if data.older.parts}<p class="text-muted-foreground text-sm">Older uses. <a href={`${self}?tab=parts`} class="underline">Back to the newest</a></p>{/if}
			{#if partsPages.items.length}
				<ul class="divide-y rounded-lg border">
					{#each partsPages.items as u (u.id)}
						<li class="flex items-start justify-between gap-4 p-3">
							<span class="min-w-0 space-y-0.5">
								<a href={itemHref(w.slug, 'part', u.part_id)} class="block text-base break-words underline">{u.part_name}</a>
								{#if u.reason}<span class="block text-sm break-words">{u.reason}</span>{/if}
								<span class="text-muted-foreground block text-sm">{fmt(u.created_at)}{u.by ? ` · ${u.by}` : ''}</span>
							</span>
							<span class="shrink-0 text-right">
								<span class="block text-lg font-semibold tabular-nums">{countText(u.quantity, u.unit)}</span>
								{#if u.cost}<span class="text-muted-foreground block text-sm tabular-nums">{money(u.cost)}</span>{/if}
							</span>
						</li>
					{/each}
				</ul>
				{#if partsPages.hasMore}
					<div><ShowOlder href={`?tab=parts&parts_before=${partsPages.lastId}`} label="Show older uses" loading={partsPages.loading} error={partsPages.error} onclick={partsPages.next} /></div>
				{/if}
			{:else}
				<EmptyState compact icon={Icon.Part} title="No parts used yet" text={`Add them to a logbook entry under “Parts used”${a.kind !== 'tool' ? `, or choose this ${jobLabel(a.kind).toLowerCase()} under “Used for” on a part's page` : ''}: they come off the stock and stay on record here.`} />
			{/if}
		</section>
		{/if}
		</div>
	{:else if tab === 'jobs'}
		<div class="space-y-8">
			{#if a.can_edit || a.jobs?.length}<AssetJobs asset={a} templates={data.templates} {self} {form} />{/if}
			{#if a.can_edit || data.checklists.length}<AssetChecklists asset={a} lists={data.checklists} starts={data.checklistStarts} {self} {form} />{/if}
		</div>
	{:else if tab === 'readings'}
		<AssetReadings asset={a} sheets={data.sheets} starts={data.sheetStarts} slug={w.slug} {self} {form} />
	{:else if tab === 'costs' && a.costs}
		<AssetCosts asset={a} slug={w.slug} {self} {form} />
	{:else if tab === 'bags'}
		{#if data.inBags}
			<div class="space-y-8">
				<SentOut asset={a} list={data.inBags.sent_out} {self} {form} />
				<VehicleBags asset={a} bags={data.inBags.bags} {self} {form} />
			</div>
		{/if}
	{:else if tab === 'originality'}
		<Originality asset={a} {self} {form} />
	{:else if tab === 'discussion'}
		{#if data.thread}
			<CommentThread thread={data.thread} assetId={a.id} entryId={0} {form} title="Discussion" placeholder={a.kind === 'project' ? 'Ask about it, suggest a part, share your build…' : eg.discuss} />
		{/if}
	{:else if tab === 'details'}
		<!-- Rarely needed: whose device it is, its documents, removing it. -->
		<div class="grid items-start gap-6 lg:grid-cols-2">
		<!-- Whose device it is: only the workshop's people get this from the API. -->
		{#if a.owner}
			{@const o = a.owner}
			<section class="space-y-3 rounded-lg border p-4" aria-labelledby="owner-title">
				<div class="space-y-1">
					<h3 id="owner-title" class="flex items-center gap-2 text-lg font-semibold"><Icon.Person class="size-5" aria-hidden="true" />{a.vehicle_type ? 'Vehicle' : 'Device'} owner</h3>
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
					<Button href={`${self}/edit#owner`} variant="outline" class="h-10 w-full text-base"><Icon.Edit data-icon="inline-start" class="size-4" aria-hidden="true" /> Add owner</Button>
				{/if}
			</section>
		{/if}

		{#if a.identity}<IdentityCard identity={a.identity} type={a.vehicle_type} editHref={a.can_edit ? `${self}/edit` : ''} />{/if}

		<!-- Manuals, schematics, datasheets: the API sends them to the workshop's people only. -->
		{#if a.documents}
			<AssetDocuments asset={a} slug={w.slug} {form} />
		{/if}

		</div>
		{#if a.can_delete}
			<div class="flex flex-col items-start gap-x-6 gap-y-3 sm:flex-row sm:items-center">
			{#if a.kind !== 'part'}
				<Button href={`${self}/hand-over`} variant="outline" class="h-11 w-full text-base sm:w-auto"><Icon.HandOver data-icon="inline-start" class="size-5" aria-hidden="true" /> Move or hand over</Button>
			{/if}
			<form method="POST" action="?/delete" use:enhance class="w-full sm:w-auto">
				<ConfirmSubmit
					title={`Remove ${a.name}?`}
					description="It and its photos are removed from the workshop for everyone. This cannot be undone."
					confirmLabel="Remove"
					confirmIcon={Icon.Delete}
					destructive
					variant="ghost"
					class="text-destructive h-11 w-full justify-center text-base sm:w-auto sm:justify-start sm:px-0"
				>
					<Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" /> Remove {kind.label.toLowerCase()}
				</ConfirmSubmit>
			</form>
			</div>
		{/if}
	{/if}
</article>
