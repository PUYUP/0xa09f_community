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
	import WorkshopLogo from '#lib/components/workshop-logo.svelte';
	import PersonAvatar from '#lib/components/person-avatar.svelte';
	import { personName } from '#lib/people.js';
	import { conversationSubtitle, conversationTitle } from '#lib/messages.js';
	import { serviceCategoryLabel } from '#lib/services.js';
	import { pendingSubmit } from '#lib/forms.svelte.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const c = $derived(data.conversation);
	const title = $derived(conversationTitle(c));
	const subtitle = $derived(conversationSubtitle(c));
	const isWorkshop = $derived(c.kind === 'workshop');
	// What the title links to: the person's profile, or the workshop.
	const titleHref = $derived(
		isWorkshop && !c.as_staff ? (c.workshop ? `/w/${c.workshop.slug}/services` : null) : c.other ? `/u/${c.other.handle}` : null
	);
	// Who blocking is about, and what it does.
	const blockWhat = $derived(
		!isWorkshop
			? { label: 'Block', title: `Block ${title}?`, text: 'They can no longer send you messages, and you cannot write to them. They are not told. You can unblock them here at any time.' }
			: c.as_staff
				? { label: 'Block person', title: `Block ${title}?`, text: `They can no longer write to ${c.workshop?.name ?? 'the workshop'} or ask about its services. They are not told. Every admin can unblock them here.` }
				: { label: 'Block workshop', title: `Block ${title}?`, text: 'Its owner and admins can no longer send you messages, and you cannot write to them. They are not told. You can unblock it here at any time.' }
	);
	const canBlock = $derived(isWorkshop ? !!c.workshop : !!c.other);
	const sending = pendingSubmit();
	const oldest = $derived(c.messages[0]);

	// Open at the newest message, and again after each reply.
	let end = $state<HTMLElement>();
	$effect(() => {
		void c.messages.length;
		if (!data.paged) end?.scrollIntoView({ block: 'end' });
	});
</script>

<Seo title={`Messages · ${title}`} description="A private conversation on a09f." noindex />

<div class="mx-auto max-w-3xl space-y-6">
	<a href="/messages" class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"
		><Icon.Back class="size-5" aria-hidden="true" />Messages</a
	>
	<header class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex min-w-0 items-center gap-3">
			{#if isWorkshop && !c.as_staff && c.workshop}<WorkshopLogo workshop={c.workshop} size="md" />{:else if c.other}<PersonAvatar person={c.other} class="size-12 text-lg" />{/if}
			<div class="min-w-0">
				<h1 class="text-2xl font-bold sm:text-3xl">
					{#if titleHref}<a href={titleHref} class="hover:underline">{title}</a>{:else}{title}{/if}
				</h1>
				{#if subtitle}
					<p class="text-muted-foreground text-base">
						{#if c.as_staff && c.workshop}Asking <a href={`/w/${c.workshop.slug}/services`} class="underline">{c.workshop.name}</a>{:else}{subtitle}{/if}
					</p>
				{/if}
			</div>
		</div>
		<div class="flex flex-wrap gap-2">
			<form method="POST" action="?/hide" use:enhance>
				<Button type="submit" variant="outline" class="h-11 text-base"
					><Icon.Hide data-icon="inline-start" class="size-5" aria-hidden="true" /> Hide</Button
				>
			</form>
			{#if canBlock}
				{#if c.blocked}
					<form method="POST" action="?/unblock" use:enhance>
						<input type="hidden" name="name" value={title} />
						<Button type="submit" variant="outline" class="h-11 text-base"
							><Icon.Unblock data-icon="inline-start" class="size-5" aria-hidden="true" /> Unblock</Button
						>
					</form>
				{:else}
					<form method="POST" action="?/block" use:enhance>
						<input type="hidden" name="name" value={title} />
						<ConfirmSubmit
							title={blockWhat.title}
							description={blockWhat.text}
							confirmLabel={blockWhat.label}
							confirmIcon={Icon.Block}
							destructive
							variant="ghost"
							class="text-destructive h-11 text-base"
						>
							<Icon.Block data-icon="inline-start" class="size-5" aria-hidden="true" />
							{blockWhat.label}
						</ConfirmSubmit>
					</form>
				{/if}
			{/if}
		</div>
	</header>

	{#if form?.error && !('body' in form)}
		<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>
	{/if}

	{#if c.has_more && oldest}
		<Button href={`?before=${oldest.id}`} variant="outline" class="h-11 text-base"
			><Icon.ExpandUp data-icon="inline-start" class="size-5" aria-hidden="true" /> Older messages</Button
		>
	{/if}

	<ol class="space-y-4" aria-label="Messages">
		{#each c.messages as m (m.id)}
			{@const who = m.mine ? 'You' : m.sender ? personName(m.sender) : 'Deleted account'}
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
					<!-- In a workshop conversation several people may write: say who. -->
					{#if isWorkshop && !m.mine}<p class="text-muted-foreground px-1 text-sm font-medium">{who}</p>{/if}
					<div
						class="rounded-2xl px-4 py-3 text-base break-words whitespace-pre-line {m.mine
							? 'bg-primary text-primary-foreground [&_a]:text-primary-foreground'
							: 'bg-muted'}"
					>
						<LinkedText text={m.body} />
					</div>
					<div class="text-muted-foreground flex items-center gap-2 px-1 text-xs {m.mine ? 'justify-end' : ''}">
						<span class="sr-only">{who}, </span><time datetime={m.created_at}>{m.when}</time>
						{#if !m.mine}
							<form method="POST" action="?/report" use:enhance>
								<input type="hidden" name="message_id" value={m.id} />
								<ConfirmSubmit
									title="Report this message?"
									description="The a09f team reads it and acts if it breaks the rules (spam, abuse, scams). The sender is not told who reported it."
									confirmLabel="Report"
									confirmIcon={Icon.Flag}
									destructive
									variant="ghost"
									class="text-muted-foreground h-8 px-2 text-xs"
								>
									<Icon.Flag data-icon="inline-start" class="size-3.5" aria-hidden="true" /> Report
								</ConfirmSubmit>
							</form>
						{/if}
					</div>
				</div>
			</li>
		{/each}
	</ol>

	{#if data.paged}
		<Button href="?" variant="outline" class="h-11 text-base"
			><Icon.Expand data-icon="inline-start" class="size-5" aria-hidden="true" /> Newest messages</Button
		>
	{:else if c.cannot_reply}
		<p class="text-muted-foreground text-base">{c.cannot_reply}</p>
	{:else}
		<form
			method="POST"
			action="?/reply"
			use:enhance={sending.submit}
			class="bg-background sticky bottom-(--bottom-nav-h) space-y-3 border-t pt-4 pb-2"
		>
			{#if form?.error && 'body' in form}
				<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>
			{/if}
			{#if c.as_staff}
				<p class="text-muted-foreground text-sm">You answer for {c.workshop?.name}. Its other admins see this conversation too.</p>
			{/if}
			<Label for="body" class="sr-only">Reply to {title}</Label>
			<Textarea
				id="body"
				name="body"
				required
				maxlength={4000}
				rows={3}
				value={form?.error && 'body' in form ? (form.body ?? '') : ''}
				placeholder={`Reply to ${title}…`}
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
