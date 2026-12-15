<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import LinkedText from '#lib/components/linked-text.svelte';
	import { personName } from '#lib/people.js';
	import { serviceCategoryLabel } from '#lib/services.js';
	import { pendingSubmit } from '#lib/forms.svelte.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const c = $derived(data.conversation);
	const name = $derived(c.other ? personName(c.other) : 'Deleted account');
	const sending = pendingSubmit();
	const oldest = $derived(c.messages[0]);

	// Open at the newest message, and again after each reply.
	let end = $state<HTMLElement>();
	$effect(() => {
		void c.messages.length;
		if (!data.paged) end?.scrollIntoView({ block: 'end' });
	});
</script>

<Seo title={`Messages · ${name}`} description="A private conversation on a09f." noindex />

<div class="mx-auto max-w-3xl space-y-6">
	<a href="/messages" class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"
		><Icon.Back class="size-5" aria-hidden="true" />Messages</a
	>
	<header class="flex flex-wrap items-center justify-between gap-3">
		<div class="min-w-0">
			<h1 class="text-2xl font-bold sm:text-3xl">
				{#if c.other}<a href={`/u/${c.other.handle}`} class="hover:underline">{name}</a>{:else}{name}{/if}
			</h1>
			{#if c.other?.display_name}<p class="text-muted-foreground text-base">@{c.other.handle}</p>{/if}
		</div>
		{#if c.other}
			{#if c.blocked}
				<form method="POST" action="?/unblock" use:enhance>
					<input type="hidden" name="name" value={name} />
					<Button type="submit" variant="outline" class="h-11 text-base"
						><Icon.Unblock data-icon="inline-start" class="size-5" aria-hidden="true" /> Unblock</Button
					>
				</form>
			{:else}
				<form method="POST" action="?/block" use:enhance>
					<input type="hidden" name="name" value={name} />
					<ConfirmSubmit
						title={`Block ${name}?`}
						description="They can no longer send you messages. They are not told; their messages are refused. You can unblock them here at any time."
						confirmLabel="Block"
						confirmIcon={Icon.Block}
						destructive
						variant="ghost"
						class="text-destructive h-11 text-base"
					>
						<Icon.Block data-icon="inline-start" class="size-5" aria-hidden="true" /> Block
					</ConfirmSubmit>
				</form>
			{/if}
		{/if}
	</header>

	{#if c.has_more && oldest}
		<Button href={`?before=${oldest.id}`} variant="outline" class="h-11 text-base"
			><Icon.ExpandUp data-icon="inline-start" class="size-5" aria-hidden="true" /> Older messages</Button
		>
	{/if}

	<ol class="space-y-4" aria-label="Messages">
		{#each c.messages as m (m.id)}
			<li class="flex {m.mine ? 'justify-end' : 'justify-start'}">
				<div class="max-w-[85%] space-y-1.5">
					{#if m.service}
						<a
							href={`/w/${m.service.workshop_slug}/services`}
							class="hover:bg-muted flex flex-wrap items-center gap-2 rounded-lg border px-3 py-2 text-sm"
						>
							<Badge variant="secondary" class="gap-1"><Icon.Service class="size-3.5" aria-hidden="true" />{serviceCategoryLabel(m.service.category)}</Badge>
							<span>About <span class="font-medium">{m.service.name}</span> · {m.service.workshop_name}</span>
						</a>
					{/if}
					<div
						class="rounded-2xl px-4 py-3 text-base break-words whitespace-pre-line {m.mine
							? 'bg-primary text-primary-foreground [&_a]:text-primary-foreground'
							: 'bg-muted'}"
					>
						<LinkedText text={m.body} />
					</div>
					<p class="text-muted-foreground px-1 text-xs {m.mine ? 'text-right' : ''}">
						<span class="sr-only">{m.mine ? 'You' : name}, </span><time datetime={m.created_at}>{m.when}</time>
					</p>
				</div>
			</li>
		{/each}
	</ol>

	{#if data.paged}
		<Button href="?" variant="outline" class="h-11 text-base"
			><Icon.Expand data-icon="inline-start" class="size-5" aria-hidden="true" /> Newest messages</Button
		>
	{:else if !c.other}
		<p class="text-muted-foreground text-base">This person's account no longer exists, so you cannot reply.</p>
	{:else if c.blocked}
		<p class="text-muted-foreground text-base">You blocked {name}. Unblock them to write again.</p>
	{:else}
		<form
			method="POST"
			action="?/reply"
			use:enhance={sending.submit}
			class="bg-background sticky bottom-0 space-y-3 border-t pt-4 pb-2"
		>
			{#if form?.error}
				<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>
			{/if}
			<Label for="body" class="sr-only">Reply to {name}</Label>
			<Textarea
				id="body"
				name="body"
				required
				maxlength={4000}
				rows={3}
				value={form?.error ? (form.body ?? '') : ''}
				placeholder={`Reply to ${name}…`}
				class="text-base"
			/>
			<Button type="submit" class="h-11 text-base" disabled={sending.pending}>
				<Icon.Send data-icon="inline-start" class="size-5" aria-hidden="true" />
				{sending.pending ? 'Sending…' : 'Send'}
			</Button>
		</form>
	{/if}
	<div bind:this={end}></div>
</div>
