<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import RequiredNote from '#lib/components/required-note.svelte';
	import WorkFields from '#lib/components/work-fields.svelte';
	import HandleField from '#lib/components/handle-field.svelte';
	import * as Card from '#lib/components/ui/card/index.js';
	import { VISIBILITY } from '#lib/workshop-roles.js';
	import { pendingSubmit } from '#lib/forms.svelte.js';
	import type { PageProps } from './$types';

	let { form }: PageProps = $props();
	const sending = pendingSubmit();
	const chosen = $derived(form?.visibility ?? 'private');
	// The handle follows the name until typed by hand.
	let nameValue = $derived(form?.name ?? '');
	let handle = $derived(form?.slug ?? '');
</script>

<Seo title="New workshop" description="Create a workshop on a09f." noindex />

<div class="mx-auto max-w-2xl space-y-6">
	<a href="/workshops" class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"
		><Icon.Back class="size-5" aria-hidden="true" />My workshops</a
	>
	<div class="space-y-2">
		<h1 class="text-2xl font-bold sm:text-3xl">New workshop</h1>
		<p class="text-muted-foreground text-lg">
			A shared place for your equipment, parts and log books. You can add a logo and invite people
			right after.
		</p>
	</div>

	<Card.Root>
		<Card.Content>
			<form method="POST" use:enhance={sending.submit} class="space-y-6">
				<RequiredNote />
				{#if form?.error}
					<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>
				{/if}

				<div class="space-y-2">
					<Label for="name" class="text-base" required>Name</Label>
					<Input id="name" name="name" maxlength={80} required bind:value={nameValue} class="h-12 text-lg" />
				</div>

				<HandleField bind:value={handle} name={nameValue} />

				<WorkFields chosen={form?.fields ?? ['electronics']} />

				<div class="space-y-2">
					<Label for="description" class="text-base" optional>Description</Label>
					<Textarea
						id="description"
						name="description"
						maxlength={2000}
						rows={3}
						value={form?.description ?? ''}
						class="text-base"
						placeholder="What do you repair or build here?"
					/>
				</div>

				<fieldset class="space-y-2">
					<legend class="mb-2 text-base font-medium">Who can see this workshop?</legend>
					{#each VISIBILITY as v (v.value)}
						<label class="has-checked:border-primary flex cursor-pointer items-start gap-3 rounded-lg border p-3">
							<input type="radio" name="visibility" value={v.value} checked={chosen === v.value} class="mt-1.5 size-4" />
							<span>
								<span class="block text-base font-medium">{v.label}</span>
								<span class="text-muted-foreground block text-sm">{v.description}</span>
							</span>
						</label>
					{/each}
					<p class="text-muted-foreground text-sm">You can change this later in Settings.</p>
				</fieldset>

				<div class="flex flex-wrap gap-2">
					<Button type="submit" size="lg" class="h-12 text-base" disabled={sending.pending}>
						<Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" />
						{sending.pending ? 'Creating…' : 'Create workshop'}
					</Button>
					<Button href="/workshops" variant="ghost" size="lg" class="h-12 text-base">
						<Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel
					</Button>
				</div>
			</form>
		</Card.Content>
	</Card.Root>
</div>
