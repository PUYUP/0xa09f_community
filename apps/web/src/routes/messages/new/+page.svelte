<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { personName } from '#lib/people.js';
	import { serviceCategoryLabel } from '#lib/services.js';
	import { pendingSubmit } from '#lib/forms.svelte.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const sending = pendingSubmit();
	const recipient = $derived(data.workshop ? data.workshop.name : data.person ? personName(data.person) : '');
	const back = $derived(
		data.workshop ? { href: `/w/${data.workshop.slug}/services`, label: data.workshop.name } : { href: `/u/${data.person?.handle}`, label: recipient }
	);
</script>

<Seo title={`Message ${recipient}`} description="Send a private message on a09f." noindex />

<div class="mx-auto max-w-2xl space-y-6">
	<a href={back.href} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"
		><Icon.Back class="size-5" aria-hidden="true" />{back.label}</a
	>
	<div class="space-y-2">
		<h1 class="text-2xl font-bold sm:text-3xl">
			{data.service ? 'Ask about a service' : 'New message'}
		</h1>
		<p class="text-muted-foreground text-base">
			{#if data.workshop}
				To <span class="text-foreground font-medium">{recipient}</span>: its owner and admins read it, get an email
				and answer you here, in Messages. Nobody else can read it.
			{:else}
				To <span class="text-foreground font-medium">{recipient}</span>. Only the two of you can read it. They get an
				email and answer here, in Messages.
			{/if}
		</p>
	</div>

	{#if data.service}
		<Card.Root>
			<Card.Content class="space-y-1">
				<Badge variant="secondary" class="gap-1"><Icon.Service class="size-3.5" aria-hidden="true" />{serviceCategoryLabel(data.service.category)}</Badge>
				<p class="text-lg font-semibold">{data.service.name}</p>
				{#if data.service.price}<p class="text-base">{data.service.price}</p>{/if}
			</Card.Content>
		</Card.Root>
	{/if}

	<form method="POST" use:enhance={sending.submit} class="space-y-4">
		{#if form?.error}
			<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>
		{/if}
		<div class="space-y-2">
			<Label for="body" class="text-base" required>Message</Label>
			<Textarea
				id="body"
				name="body"
				required
				maxlength={4000}
				rows={6}
				value={form?.body ?? ''}
				class="text-base"
				placeholder={data.service
					? 'Which equipment is it (make and model), what do you need, and where are you?'
					: 'Write your message…'}
			/>
		</div>
		<div class="flex flex-wrap gap-2">
			<Button type="submit" size="lg" class="h-12 text-base" disabled={sending.pending}>
				<Icon.Send data-icon="inline-start" class="size-5" aria-hidden="true" />
				{sending.pending ? 'Sending…' : 'Send message'}
			</Button>
			<Button href={back.href} variant="ghost" size="lg" class="h-12 text-base">
				<Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel
			</Button>
		</div>
	</form>
</div>
