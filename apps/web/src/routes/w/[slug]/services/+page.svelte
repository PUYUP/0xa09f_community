<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { findableWorkshop } from '#lib/seo.js';
	import * as Icon from '#lib/icons.js';
	import { enhance } from '$app/forms';
	import { page } from '$app/state';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import FieldMark from '#lib/components/field-mark.svelte';
	import ServiceKind from '#lib/components/service-kind.svelte';
	import RequiredNote from '#lib/components/required-note.svelte';
	import { serviceCategoryLabel } from '#lib/services.js';
	import type { WorkshopService } from '#lib/server/api.js';
	import type { SubmitFunction } from '$app/forms';
	import type { PageProps } from './$types';
	import { examplesOf } from '#lib/examples.js';
	import { vehiclesOnly, worksOnBoth } from '#lib/fields.js';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	const canEdit = $derived(w.permissions.includes('edit_settings'));
	const canAddRepair = $derived(w.permissions.includes('edit_content'));
	// The owner is who "Ask about this" writes to: not themselves.
	const isOwner = $derived(w.my_role === 'owner');
	const signedIn = $derived(!!page.data.me);

	// One form open at a time: "new" or the id of the service being edited.
	// ?add and ?edit=<id> open them without JavaScript too.
	const fromUrl = (): 'new' | number | null => {
		const q = page.url.searchParams;
		if (q.has('add')) return 'new';
		const e = Number(q.get('edit'));
		return e > 0 ? e : null;
	};
	let open = $state<'new' | number | null>(fromUrl());
	const show = (what: 'new' | number | null) => (e: MouseEvent) => {
		e.preventDefault();
		open = what;
	};
	$effect.pre(() => {
		// A refused form stays open with what was typed.
		if (form?.error && form.action === 'create') open = 'new';
		if (form?.error && form.action === 'update' && typeof form.id === 'number') open = form.id;
	});
	const closeOnSuccess: SubmitFunction = () => {
		return async ({ result, update }) => {
			await update();
			if (result.type === 'success') open = null;
		};
	};

	const askHref = (s: WorkshopService) => {
		const target = `/messages/new?service=${s.id}`;
		return signedIn ? target : `/login?next=${encodeURIComponent(target)}`;
	};
</script>

<Seo
	title={`Services · ${w.name}`}
	description={data.services.length
		? `${w.name} offers ${data.services.map((s) => s.name).join(', ')}. Ask about them on a09f.`
		: `Services of ${w.name} on a09f.`}
	noindex={!findableWorkshop(w)}
/>

{#snippet serviceForm(s: WorkshopService | null)}
	{@const echo = form && (s ? form.action === 'update' && form.id === s.id : form.action === 'create') ? form : null}
	<form method="POST" action={s ? '?/update' : '?/create'} use:enhance={closeOnSuccess} class="space-y-5">
		{#if s}<input type="hidden" name="id" value={s.id} />{/if}
		<RequiredNote />
		{#if echo?.error}
			<Alert variant="destructive"><AlertDescription>{echo.error}</AlertDescription></Alert>
		{/if}
		<div class="space-y-5">
			<ServiceKind id={s?.id ?? 'new'} fields={w.fields} field={echo?.for ?? s?.field} category={echo?.category ?? s?.category} />
			<div class="space-y-2">
				<Label for={`name-${s?.id ?? 'new'}`} class="text-base" required>Name</Label>
				<Input
					id={`name-${s?.id ?? 'new'}`}
					name="name"
					required
					maxlength={80}
					value={echo?.name ?? s?.name ?? ''}
					placeholder={examplesOf(vehiclesOnly(w.fields) ? 'vehicle' : '').service}
					class="h-11 text-base"
				/>
			</div>
		</div>
		<div class="space-y-2">
			<Label for={`description-${s?.id ?? 'new'}`} class="text-base" optional>Description</Label>
			<Textarea
				id={`description-${s?.id ?? 'new'}`}
				name="description"
				maxlength={2000}
				rows={4}
				value={echo?.description ?? s?.description ?? ''}
				placeholder={vehiclesOnly(w.fields) ? 'What you do, for which vehicles, how long it takes, whether people can send you the part…' : 'What you do, for which equipment, how long it takes, whether people can post it to you…'}
				class="text-base"
			/>
		</div>
		<div class="space-y-2">
			<Label for={`price-${s?.id ?? 'new'}`} class="text-base" optional>Price</Label>
			<Input
				id={`price-${s?.id ?? 'new'}`}
				name="price"
				maxlength={80}
				value={echo?.price ?? s?.price ?? ''}
				placeholder="From $40, or Ask for a quote"
				class="h-11 text-base sm:max-w-sm"
			/>
		</div>
		<div class="flex flex-wrap gap-2">
			<Button type="submit" class="h-11 text-base">
				{#if s}<Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save{:else}<Icon.Create
						data-icon="inline-start"
						class="size-5"
						aria-hidden="true"
					/> Add service{/if}
			</Button>
			<Button href={page.url.pathname} variant="ghost" class="h-11 text-base" onclick={show(null)}>
				<Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel
			</Button>
		</div>
	</form>
{/snippet}

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<p class="text-muted-foreground max-w-2xl text-base">
			{#if isOwner}
				What you offer to others. People ask about a service by private message, and you get an email.
			{:else}
				What {w.name} offers. Ask about a service and the owner answers you by private message.
			{/if}
		</p>
		{#if canEdit && open !== 'new' && data.services.length}
			<Button href="?add" variant="outline" class="h-11 text-base" onclick={show('new')}>
				<Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add a service
			</Button>
		{/if}
	</div>

	{#if canEdit && open === 'new'}
		<Card.Root>
			<Card.Header><Card.Title class="text-xl">New service</Card.Title></Card.Header>
			<Card.Content>{@render serviceForm(null)}</Card.Content>
		</Card.Root>
	{/if}

	{#if data.services.length}
		<ul class="space-y-4">
			{#each data.services as s, i (s.id)}
				<li>
					<Card.Root>
						<Card.Content class="space-y-3">
							{#if open === s.id}
								{@render serviceForm(s)}
							{:else}
								<div class="flex flex-wrap items-start justify-between gap-3">
									<div class="min-w-0 space-y-1">
										<p class="flex flex-wrap gap-1.5">
											<Badge variant="secondary" class="gap-1"><Icon.Service class="size-3.5" aria-hidden="true" />{serviceCategoryLabel(s.category)}</Badge>
											{#if worksOnBoth(w.fields)}<FieldMark field={s.field} />{/if}
										</p>
										<h2 class="text-xl font-semibold">{s.name}</h2>
										{#if s.price}<p class="text-base font-medium">{s.price}</p>{/if}
									</div>
									{#if !isOwner}
										<Button href={askHref(s)} class="h-11 text-base">
											<Icon.Messages data-icon="inline-start" class="size-5" aria-hidden="true" /> Ask about this
										</Button>
									{/if}
								</div>
								{#if s.description}
									<p class="text-muted-foreground text-base whitespace-pre-line">{s.description}</p>
								{/if}
								<!-- Its track record: the repairs done under it. -->
								{#if s.repairs || canAddRepair}
									<p class="flex flex-wrap items-center gap-x-4 gap-y-1 text-base">
										{#if s.repairs}
											<a href={`/w/${w.slug}/repairs?service=${s.id}`} class="inline-flex items-center gap-1.5 underline">
												<Icon.Device class="size-4" aria-hidden="true" />{`${s.repairs} ${s.repairs === 1 ? 'repair' : 'repairs'}`}{#if s.done}, {s.done} done{/if}
											</a>
										{/if}
										{#if canAddRepair}
											<a href={`/w/${w.slug}/repairs/new?service=${s.id}`} class="text-muted-foreground inline-flex items-center gap-1.5 underline">
												<Icon.Create class="size-4" aria-hidden="true" />Add a repair under it
											</a>
										{/if}
									</p>
								{/if}
								{#if canEdit}
									<div class="flex flex-wrap gap-2 border-t pt-3">
										<Button href={`?edit=${s.id}`} variant="outline" class="h-11 text-base" onclick={show(s.id)}>
											<Icon.Edit data-icon="inline-start" class="size-5" aria-hidden="true" /> Edit
										</Button>
										{#if data.services.length > 1}
											<form method="POST" action="?/move" use:enhance class="flex gap-2">
												<input type="hidden" name="id" value={s.id} />
												<input type="hidden" name="name" value={s.name} />
												<Button type="submit" name="direction" value="up" variant="ghost" class="h-11 text-base" disabled={i === 0}>
													<Icon.MoveUp data-icon="inline-start" class="size-5" aria-hidden="true" /> Move up
												</Button>
												<Button
													type="submit"
													name="direction"
													value="down"
													variant="ghost"
													class="h-11 text-base"
													disabled={i === data.services.length - 1}
												>
													<Icon.MoveDown data-icon="inline-start" class="size-5" aria-hidden="true" /> Move down
												</Button>
											</form>
										{/if}
										<form method="POST" action="?/remove" use:enhance>
											<input type="hidden" name="id" value={s.id} />
											<input type="hidden" name="name" value={s.name} />
											<ConfirmSubmit
												title={`Remove "${s.name}"?`}
												description="It is no longer shown on this workshop. Messages people already sent about it stay, without the link to it."
												confirmLabel="Remove"
												confirmIcon={Icon.Delete}
												destructive
												variant="ghost"
												class="text-destructive h-11 text-base"
											>
												<Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" /> Remove
											</ConfirmSubmit>
										</form>
									</div>
								{/if}
							{/if}
						</Card.Content>
					</Card.Root>
				</li>
			{/each}
		</ul>
	{:else if canEdit}
		{#if open !== 'new'}
			<EmptyState
				icon={Icon.Service}
				title="Offer your services"
				text="List what you do for others, like {vehiclesOnly(w.fields) ? 'bodywork or an engine rebuild' : 'calibration or repairs'}. People can ask about each one by private message."
			>
				<Button href="?add" class="h-11 text-base" onclick={show('new')}>
					<Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add a service
				</Button>
			</EmptyState>
		{/if}
	{:else}
		<EmptyState icon={Icon.Service} title="No services yet" text={`${w.name} does not offer services to others yet.`} />
	{/if}
</div>
