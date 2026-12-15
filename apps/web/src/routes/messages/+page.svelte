<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import WorkshopLogo from '#lib/components/workshop-logo.svelte';
	import { conversationSubtitle, conversationTitle } from '#lib/messages.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const last = $derived(data.conversations.at(-1));
</script>

<Seo title="Messages" description="Your private messages on a09f." noindex />

<div class="mx-auto max-w-3xl space-y-6">
	<div class="space-y-2">
		<h1 class="text-2xl font-bold sm:text-3xl">Messages</h1>
		<p class="text-muted-foreground text-base">
			Private conversations with one person, or with a workshop you asked about a service. To write to someone,
			open their profile. Questions to your workshops show here too, for you and its other admins.
		</p>
	</div>

	{#if data.conversations.length}
		<ul class="divide-y rounded-lg border">
			{#each data.conversations as c (c.id)}
				{@const title = conversationTitle(c)}
				{@const subtitle = conversationSubtitle(c)}
				<li>
					<a
						href={`/messages/${c.id}`}
						class="hover:bg-muted flex items-start gap-3 p-4 {c.unread ? 'bg-primary/5' : ''}"
						aria-label={`${title}${subtitle ? ', ' + subtitle : ''}${c.unread ? ', unread' : ''}`}
					>
						{#if c.workshop}
							<WorkshopLogo workshop={c.workshop} size="sm" />
						{:else}
							<span class="bg-muted grid size-10 shrink-0 place-items-center rounded-lg" aria-hidden="true"
								><Icon.Person class="text-muted-foreground size-6" aria-hidden="true" /></span
							>
						{/if}
						<div class="min-w-0 flex-1">
							<div class="flex flex-wrap items-baseline justify-between gap-x-3">
								<p class="text-lg {c.unread ? 'font-semibold' : 'font-medium'}">{title}</p>
								<time datetime={c.last_message_at} class="text-muted-foreground text-sm">{c.ago}</time>
							</div>
							{#if subtitle}<p class="text-muted-foreground text-sm">{subtitle}</p>{/if}
							<p class="truncate text-base {c.unread ? 'text-foreground' : 'text-muted-foreground'}">
								{#if c.last_mine}<span class="text-muted-foreground">You: </span>{/if}{c.last_message}
							</p>
						</div>
						{#if c.unread}<span class="bg-badge mt-2 size-2.5 shrink-0 rounded-full" aria-hidden="true"></span>{/if}
					</a>
				</li>
			{/each}
		</ul>
		<div class="flex flex-wrap gap-2">
			{#if data.paged}
				<Button href="/messages" variant="outline" class="h-11 text-base"><Icon.MoveUp data-icon="inline-start" class="size-5" aria-hidden="true" /> Newest</Button>
			{/if}
			{#if data.hasMore && last}
				<Button href={`/messages?before=${last.id}`} variant="outline" class="h-11 text-base"><Icon.Expand data-icon="inline-start" class="size-5" aria-hidden="true" /> Older conversations</Button>
			{/if}
		</div>
	{:else}
		<EmptyState
			icon={Icon.Messages}
			title="No messages yet"
			text="When you write to someone, or someone writes to you, the conversation shows here."
		>
			<Button href="/workshops/discover" variant="outline" class="h-11 text-base"><Icon.Discover data-icon="inline-start" class="size-5" aria-hidden="true" /> Discover workshops</Button>
		</EmptyState>
	{/if}
</div>
