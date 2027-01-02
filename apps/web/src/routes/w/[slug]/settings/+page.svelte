<script lang="ts">
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import Seo from '#lib/components/seo.svelte';
	import LogoUploader from '#lib/components/logo-uploader.svelte';
	import WorkshopLogo from '#lib/components/workshop-logo.svelte';
	import * as Icon from '#lib/icons.js';
	import { enhance } from '$app/forms';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import RequiredNote from '#lib/components/required-note.svelte';
	import WorkFields from '#lib/components/work-fields.svelte';
	import HandleField from '#lib/components/handle-field.svelte';
	import * as Card from '#lib/components/ui/card/index.js';
	import { currencies } from '#lib/money.js';
	import { VISIBILITY } from '#lib/workshop-roles.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	// The handle: at most once in 30 days; until then the box is locked, saying when.
	const handleLockedUntil = $derived(w.handle_change_available_at ? new Date(w.handle_change_available_at) : null);
	const handleNote = $derived(
		handleLockedUntil
			? `Changed recently: it can change again on ${handleLockedUntil.toLocaleDateString('en-US', { day: 'numeric', month: 'long', year: 'numeric' })}.`
			: 'It can change once in 30 days. Old links keep working (they lead here); labels printed from then on show the new address.'
	);
</script>

<Seo title={`Settings · ${w.name}`} description={`Settings of ${w.name} on a09f.`} noindex />

<!-- A page of its own (no workshop sections around it), like creating a workshop. -->
<div class="mx-auto max-w-2xl space-y-8">
	<header class="space-y-4">
		<a href={`/w/${w.slug}`} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />{w.name}</a>
		<div class="flex items-center gap-3">
			<WorkshopLogo workshop={w} size="md" />
			<h1 class="text-2xl font-bold sm:text-3xl">Workshop settings</h1>
		</div>
	</header>

	<Card.Root>
		<Card.Header>
			<Card.Title class="text-xl">Logo <span class="text-muted-foreground text-base font-normal">(optional)</span></Card.Title>
		</Card.Header>
		<Card.Content>
			<LogoUploader workshop={w} />
		</Card.Content>
	</Card.Root>

	<Card.Root>
		<Card.Header>
			<Card.Title class="text-xl">General</Card.Title>
		</Card.Header>
		<Card.Content>
			<form method="POST" action="?/update" use:enhance={() => async ({ update }) => update({ reset: false })} class="space-y-5">
				<RequiredNote />
				{#if form?.update && form?.error}
					<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>
				{/if}
				<div class="space-y-2">
					<Label for="name" class="text-base" required>Name</Label>
					<Input id="name" name="name" maxlength={80} required value={w.name} class="h-12 text-lg" />
				</div>
				<HandleField value={w.slug} workshop={w.slug} disabled={!!handleLockedUntil} note={handleNote} />
				<div class="space-y-2">
					<Label for="description" class="text-base" optional>Description</Label>
					<Textarea id="description" name="description" maxlength={2000} rows={4} value={w.description} class="text-base" />
				</div>
				<WorkFields chosen={w.fields} />
				<fieldset class="space-y-2">
					<legend class="mb-2 text-base font-medium">Who can see this workshop?</legend>
					{#each VISIBILITY as v (v.value)}
						<label class="flex cursor-pointer items-start gap-3 rounded-lg border p-3 has-checked:border-primary">
							<input type="radio" name="visibility" value={v.value} checked={w.visibility === v.value} class="mt-1.5 size-4" />
							<span>
								<span class="block text-base font-medium">{v.label}</span>
								<span class="text-muted-foreground block text-sm">{v.description}</span>
							</span>
						</label>
					{/each}
				</fieldset>
				<div id="show-parts" class="scroll-mt-24 space-y-2">
					<p class="text-base font-medium">Parts</p>
					<label class="flex cursor-pointer items-start gap-3 rounded-lg border p-3 has-checked:border-primary">
						<input type="checkbox" name="show_parts" value="1" checked={w.show_parts} class="mt-1.5 size-4" />
						<span>
							<span class="block text-base font-medium">Show visitors the parts you fit</span>
							<span class="text-muted-foreground block text-sm">What was taken out, what went in and where, in each logbook entry and on a list per item: it helps others with the same repair. Your stock, prices and shops are never shown.</span>
						</span>
					</label>
				</div>
				<div id="show-hours" class="scroll-mt-24 space-y-2">
					<p class="text-base font-medium">Time spent</p>
					<label class="flex cursor-pointer items-start gap-3 rounded-lg border p-3 has-checked:border-primary">
						<input type="checkbox" name="show_hours" value="1" checked={w.show_hours} class="mt-1.5 size-4" />
						<span>
							<span class="block text-base font-medium">Show visitors how long the work took</span>
							<span class="text-muted-foreground block text-sm">The hours in each logbook entry, per job and in all. What it cost is never shown.</span>
						</span>
					</label>
				</div>
				<div class="space-y-2">
					<Label for="currency" class="text-base" optional>Currency of part prices</Label>
					<select id="currency" name="currency" class="border-input bg-background h-12 w-full rounded-md border px-3 text-base">
						<option value="" selected={!w.currency}>Not chosen yet</option>
						{#each currencies() as c (c.code)}<option value={c.code} selected={w.currency === c.code}>{c.label}</option>{/each}
					</select>
					<p class="text-muted-foreground text-sm">For new prices. Prices already recorded keep their currency; nothing is converted. Only people in this workshop see prices.</p>
				</div>
				<Button type="submit" size="lg" class="h-12 text-base"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save changes</Button>
			</form>
		</Card.Content>
	</Card.Root>

	{#if w.permissions.includes('delete')}
		<Card.Root class="border-destructive/50">
			<Card.Header>
				<Card.Title class="text-destructive text-xl">Delete workshop</Card.Title>
				<Card.Description class="space-y-2 text-base">
					<span class="block">
						This removes the workshop, its member list, its invitations, its receipts, its estimates and its invoices, and everyone
						loses access to it. It cannot be undone. Members are notified.
					</span>
					<span class="block">
						<strong class="text-foreground">Content made in this workshop is not deleted.</strong>
						Assets, log books, photos and comments stay, credited to the people who made them,
						but no longer belong to any workshop. See the <a class="underline" href="/terms#workshops">Terms</a>.
					</span>
				</Card.Description>
			</Card.Header>
			<Card.Content>
				<form method="POST" action="?/delete" use:enhance class="space-y-4">
					{#if form?.delete && form?.error}
						<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>
					{/if}
					<div class="space-y-2">
						<Label for="confirm_name" class="text-base">Type <strong>{w.name}</strong> to confirm</Label>
						<Input id="confirm_name" name="confirm_name" autocomplete="off" required class="h-12 text-lg" />
					</div>
					<!-- Typing the name, then a last warning (every removal asks first). -->
					<ConfirmSubmit
						title={`Delete ${w.name}?`}
						description="The workshop, its member list and its invitations are removed for everyone, and members are notified. Content made in it stays. This cannot be undone."
						confirmLabel="Delete workshop"
						confirmIcon={Icon.Delete}
						destructive
						variant="destructive"
						class="h-12 text-base"
					>
						<Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" /> Delete this workshop
					</ConfirmSubmit>
				</form>
			</Card.Content>
		</Card.Root>
	{/if}
</div>
