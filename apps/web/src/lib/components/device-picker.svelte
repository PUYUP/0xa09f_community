<!--
  "Used for" on a part's page: which repair (device) or project the parts went
  into, picked in a dialog with a search box (results as you type) over the
  workshop's devices and projects, open and finished alike; a receipt's
  "Bought for" too. Sends device_id, or the field named (empty: none in particular); a project's BOM counts them as used. Without
  JavaScript the parts are used without one.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { jobLabel, kindOf, statusLabel } from '#lib/assets.js';

	type Device = { id: number; name: string; status: string; kind?: string; vehicle_type?: string };
	let {
		slug,
		id = 'device-select',
		name = 'device_id',
		title = 'Used for',
		description = 'Which repair or project did these parts go into? It shows on its page, and a project’s BOM counts them as used.',
		field = '',
		none = 'No repair or project',
		leaveOut = [],
		chosen = $bindable(null)
	}: { slug: string; /** what it says when none is chosen */ none?: string; /** ids not to offer */ leaveOut?: number[]; /** only items of this field ('' or both: all) */ field?: string; id?: string; /** the field it sends */ name?: string; title?: string; description?: string; chosen?: Device | null } = $props();

	let open = $state(false);
	let q = $state('');
	let found = $state<Device[]>([]);
	const ChosenIcon = $derived(kindOf(chosen?.kind ?? 'device', chosen?.vehicle_type).icon);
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
			const res = await fetch(`/w/${slug}/inventory/devices?q=${encodeURIComponent(q.trim())}${field && field !== 'both' ? `&field=${field}` : ''}`);
			const data = (await res.json()) as { devices?: Device[]; total?: number; message?: string };
			if (mine !== latest) return;
			if (!res.ok) throw new Error(data.message ?? 'The repairs and projects could not be loaded.');
			found = (data.devices ?? []).filter((d) => !leaveOut.includes(d.id));
			total = (data.total ?? 0) - ((data.devices?.length ?? 0) - found.length);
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
	function pick(d: Device | null) {
		chosen = d;
		open = false;
	}
</script>

<input type="hidden" {name} value={chosen?.id ?? ''} />
<Button
	{id}
	type="button"
	variant="outline"
	class="h-11 w-full justify-between text-base"
	onclick={() => {
		open = true;
		search();
	}}
>
	<span class="flex min-w-0 items-center gap-2">
		<ChosenIcon class="size-5 shrink-0" aria-hidden="true" /><span class="truncate">{chosen ? chosen.name : none}</span>
	</span>
	<Icon.Expand class="size-4 shrink-0" aria-hidden="true" />
</Button>

<Dialog.Root bind:open>
	<Dialog.Content showCloseButton={false} class="flex max-h-[85svh] flex-col gap-3 p-4 sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title class="text-xl">{title}</Dialog.Title>
			<Dialog.Description class="text-base">{description}</Dialog.Description>
		</Dialog.Header>
		<div class="relative">
			<Icon.Search class="text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2" aria-hidden="true" />
			<label for={`${id}-search`} class="sr-only">Search repairs and projects</label>
			<Input id={`${id}-search`} type="search" bind:value={q} oninput={typed} placeholder="Name, brand or model" autocomplete="off" class="h-11 pl-10 text-base" />
		</div>
		<div class="min-h-40 flex-1 overflow-y-auto rounded-lg border" aria-busy={loading}>
			<ul class="divide-y">
				<li>
					<button type="button" class="hover:bg-muted flex w-full items-center gap-3 p-3 text-left" onclick={() => pick(null)}>
						<Icon.Selected class="size-5 shrink-0 {chosen ? 'invisible' : ''}" aria-hidden="true" />
						<span class="text-base">{none}</span>
					</button>
				</li>
				{#if failed}
					<li class="text-destructive p-4 text-base">{failed}</li>
				{:else if !found.length && !loading}
					<li class="text-muted-foreground p-4 text-base">{q.trim() ? 'Nothing matches.' : field === 'vehicle' ? 'There are no vehicles to choose yet.' : 'There are no repairs or projects to choose yet.'}</li>
				{/if}
				{#each found as d (d.id)}
					<li>
						<button type="button" class="hover:bg-muted flex w-full items-center gap-3 p-3 text-left" onclick={() => pick(d)}>
							<Icon.Selected class="size-5 shrink-0 {chosen?.id === d.id ? '' : 'invisible'}" aria-hidden="true" />
							{#if d.vehicle_type}{@const V = kindOf('device', d.vehicle_type).icon}<V class="text-muted-foreground size-5 shrink-0" aria-hidden="true" />{/if}
							<span class="min-w-0">
								<span class="block text-base break-words">{d.name}</span>
								<span class="text-muted-foreground block text-sm">{jobLabel(d.kind ?? 'device')}{#if d.status}{' '}· {statusLabel(d.status)}{/if}</span>
							</span>
						</button>
					</li>
				{/each}
			</ul>
			{#if total > found.length}
				<p class="text-muted-foreground border-t p-3 text-sm">Showing {found.length} of {total}. Search to find the others.</p>
			{/if}
		</div>
		<Dialog.Footer>
			<Button type="button" variant="outline" class="h-11 w-full text-base sm:w-auto" onclick={() => (open = false)}>
				<Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Close
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
