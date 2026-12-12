<!--
  Help wanted on a repair or project. Asked: an amber box with what its
  people are stuck on, who asked and when, and "Help in the discussion";
  its people can change the note, or close it (asks first): solved, or no
  longer needed. Not asked: its people see "Ask for help", a dialog for the
  note. Below: the help asked before and how it ended (the comment that
  helped). Anyone who may see the item finds it on the Needs help list and
  in the Feed.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { timeAgo } from '#lib/format.js';
	import type { HelpHistoryItem, HelpWanted } from '#lib/server/api.js';

	let {
		help,
		history = [],
		canEdit,
		discussionHref,
		kind,
		form = null
	}: {
		help?: HelpWanted;
		history?: HelpHistoryItem[];
		canEdit: boolean;
		discussionHref: string;
		kind: string;
		form?: { helpError?: string; helpNote?: string } | null;
	} = $props();

	let asking = $state(false);
	let solving = $state(false);
	let saving = $state(false);
	$effect(() => {
		if (form?.helpError) asking = true; // keep the dialog open on a problem
	});
	const placeholder = $derived(
		kind === 'project'
			? 'The ESP32 resets when the relay switches. Tried a 470 µF cap on 5 V, no change.'
			: 'No sound on the left channel after recapping. Bias reads 0 V at TP3. Schematic attached in the discussion.'
	);
</script>

{#if help}
	<section class="space-y-2 rounded-lg border border-amber-500/50 bg-amber-500/10 p-3 sm:p-4" aria-labelledby="help-title">
		<h3 id="help-title" class="flex items-center gap-2 text-base font-semibold text-amber-900 dark:text-amber-200">
			<Icon.HelpWanted class="size-5" aria-hidden="true" />Help wanted
		</h3>
		<p class="text-base whitespace-pre-line break-words">{help.note}</p>
		<p class="text-muted-foreground text-sm">Asked{#if help.by}{' '}by {help.by}{/if}{#if help.since}{' · '}<time datetime={help.since}>{timeAgo(help.since)}</time>{/if}</p>
		<div class="flex flex-wrap gap-2 pt-1">
			<Button href={discussionHref} class="h-10 text-base"><Icon.Comment data-icon="inline-start" class="size-4" aria-hidden="true" /> Help in the discussion</Button>
			{#if canEdit}
				<Button type="button" variant="outline" class="h-10 text-base" onclick={() => (asking = true)}><Icon.Edit data-icon="inline-start" class="size-4" aria-hidden="true" /> Edit</Button>
				<Button type="button" variant="outline" class="h-10 text-base" onclick={() => (solving = true)}><Icon.Selected data-icon="inline-start" class="size-4" aria-hidden="true" /> Close request</Button>
			{/if}
		</div>
	</section>
{:else if canEdit}
	<div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-dashed px-3 py-2">
		<p class="text-muted-foreground text-sm">Stuck? Ask everyone on a09f: it goes on the Needs help list.</p>
		<Button type="button" variant="outline" class="h-10 text-base" onclick={() => (asking = true)}><Icon.HelpWanted data-icon="inline-start" class="size-4" aria-hidden="true" /> Ask for help</Button>
	</div>
{/if}

{#if history.length}
	<details class="group rounded-lg border px-3 py-2">
		<summary class="text-muted-foreground hover:text-foreground flex cursor-pointer list-none items-center gap-2 text-sm font-medium [&::-webkit-details-marker]:hidden">
			<Icon.Expand class="size-4 transition-transform group-open:rotate-180" aria-hidden="true" />Help history ({history.length})
		</summary>
		<ol class="mt-2 space-y-3">
			{#each history as h (h.id)}
				<li class="space-y-1.5 border-t pt-3 first:border-t-0 first:pt-1">
					<p class="text-sm whitespace-pre-line break-words">{h.note}</p>
					<p class="text-muted-foreground text-xs">Asked{#if h.asked_by}{' '}by {h.asked_by}{/if} · <time datetime={h.asked_at}>{timeAgo(h.asked_at)}</time></p>
					{#if h.outcome === 'solved'}
						<div class="rounded-md border border-green-600/30 bg-green-600/5 px-3 py-2 text-sm">
							<p class="font-medium text-green-800 dark:text-green-300"><Icon.Selected class="mr-1 inline size-4 align-[-3px]" aria-hidden="true" />Solved{#if h.helped}{' '}with help from {h.helped.by}{/if} · <time datetime={h.closed_at}>{timeAgo(h.closed_at)}</time></p>
							{#if h.helped?.body}<p class="text-muted-foreground mt-1 line-clamp-3 break-words">“{h.helped.body}”</p>{/if}
							{#if h.helped}<a href={h.helped.url} class="mt-1 inline-block text-sm font-medium">See the answer</a>{/if}
						</div>
					{:else}
						<p class="text-muted-foreground text-xs">No longer needed · <time datetime={h.closed_at}>{timeAgo(h.closed_at)}</time></p>
					{/if}
				</li>
			{/each}
		</ol>
	</details>
{/if}

<Dialog.Root open={asking} onOpenChange={(o) => (asking = o)}>
	<Dialog.Content class="gap-4 p-4 sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title class="text-xl">{help ? 'What are you stuck on?' : 'Ask for help'}</Dialog.Title>
			<Dialog.Description class="text-base">Say what happens, what you measured and what you tried. People answer in the discussion.</Dialog.Description>
		</Dialog.Header>
		<form
			method="POST"
			action="?/askHelp"
			use:enhance={() => {
				saving = true;
				return async ({ update, result }) => {
					await update({ reset: false });
					saving = false;
					if (result.type === 'success') asking = false;
				};
			}}
			class="space-y-3"
		>
			<label for="help-note" class="text-sm font-medium">What you are stuck on <span class="text-destructive">*</span></label>
			<textarea id="help-note" name="note" rows="4" maxlength="1000" required value={form?.helpNote ?? help?.note ?? ''} {placeholder} class="border-input bg-background w-full rounded-md border px-3 py-2.5 text-base"></textarea>
			{#if form?.helpError}<p class="text-destructive text-sm">{form.helpError}</p>{/if}
			<div class="flex justify-end gap-2">
				<Button type="button" variant="ghost" class="h-11 text-base" onclick={() => (asking = false)}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" />Cancel</Button>
				<Button type="submit" class="h-11 text-base" disabled={saving}><Icon.HelpWanted data-icon="inline-start" class="size-5" aria-hidden="true" />{help ? 'Save' : 'Ask for help'}</Button>
			</div>
		</form>
	</Dialog.Content>
</Dialog.Root>

<AlertDialog.Root open={solving} onOpenChange={(o) => (solving = o)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Close this help request?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">It leaves the Needs help list and stays in this item's help history. Tip: mark the comment that helped instead, so others find the answer.</AlertDialog.Description>
		</AlertDialog.Header>
		<form method="POST" action="?/solveHelp" use:enhance={() => async ({ update }) => { solving = false; await update(); }}>
			<AlertDialog.Footer>
				<AlertDialog.Cancel type="button" class="h-11 text-base">Cancel</AlertDialog.Cancel>
				<Button type="submit" name="outcome" value="withdrawn" variant="outline" class="h-11 text-base"><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" />No longer needed</Button>
				<Button type="submit" name="outcome" value="solved" class="h-11 text-base"><Icon.Selected data-icon="inline-start" class="size-5" aria-hidden="true" />Solved</Button>
			</AlertDialog.Footer>
		</form>
	</AlertDialog.Content>
</AlertDialog.Root>
