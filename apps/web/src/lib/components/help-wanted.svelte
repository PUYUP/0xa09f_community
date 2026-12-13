<!--
  Help wanted on a repair or project: up to 3 open requests, one per
  problem, each a thread in the discussion (its first comment says what is
  stuck, the answers are its replies; marking the reply that helped solves
  it). Here: each open one in an amber box with who asked, when, how many
  answers, and "Help" (its thread); its people can edit it or close it
  (asks first: solved, or no longer needed), and ask about another problem.
  Anyone who may see the item finds them on the Needs help list and in the
  Feed; closed ones stay marked in the discussion.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { timeAgo } from '#lib/format.js';
	import type { HelpWanted } from '#lib/server/api.js';

	const MAX = 3;
	let {
		open = [],
		canEdit,
		discussionHref,
		kind,
		form = null
	}: {
		open?: HelpWanted[];
		canEdit: boolean;
		discussionHref: string;
		kind: string;
		form?: { helpError?: string; helpNote?: string; helpFor?: number } | null;
	} = $props();

	// The dialog: a new request (null id) or one being edited.
	let editing = $state<{ id: number; note: string } | null>(null);
	let closing = $state<HelpWanted | null>(null);
	let saving = $state(false);
	$effect(() => {
		if (form?.helpError) editing = { id: form.helpFor ?? 0, note: form.helpNote ?? '' }; // keep it open on a problem
	});
	const threadHref = (h: HelpWanted) => (h.comment_id ? `${discussionHref}#comment-${h.comment_id}` : discussionHref);
	const placeholder = $derived(
		kind === 'project'
			? 'The ESP32 resets when the relay switches. Tried a 470 µF cap on 5 V, no change.'
			: 'No sound on the left channel after recapping. Bias reads 0 V at TP3.'
	);
</script>

{#if open.length}
	<section class="space-y-2" aria-labelledby="help-title">
		<h3 id="help-title" class="flex items-center gap-2 text-base font-semibold text-amber-900 dark:text-amber-200">
			<Icon.HelpWanted class="size-5" aria-hidden="true" />Help wanted{open.length > 1 ? ` (${open.length})` : ''}
		</h3>
		<ul class="space-y-2">
			{#each open as h (h.id)}
				<li class="space-y-2 rounded-lg border border-amber-500/50 bg-amber-500/10 p-3 sm:p-4">
					<p class="text-base whitespace-pre-line break-words">{h.note}</p>
					<p class="text-muted-foreground text-sm">
						Asked{#if h.by}{' '}by {h.by}{/if}{#if h.since}{' · '}<time datetime={h.since}>{timeAgo(h.since)}</time>{/if}
						· {!h.answers ? 'No answers yet' : h.answers === 1 ? '1 answer' : `${h.answers} answers`}
					</p>
					<div class="flex flex-wrap gap-2">
						<Button href={threadHref(h)} class="h-10 text-base"><Icon.Comment data-icon="inline-start" class="size-4" aria-hidden="true" /> {h.answers ? 'See answers' : 'Help'}</Button>
						{#if canEdit}
							<Button type="button" variant="outline" class="h-10 text-base" onclick={() => (editing = { id: h.id ?? 0, note: h.note })}><Icon.Edit data-icon="inline-start" class="size-4" aria-hidden="true" /> Edit</Button>
							<Button type="button" variant="outline" class="h-10 text-base" onclick={() => (closing = h)}><Icon.Selected data-icon="inline-start" class="size-4" aria-hidden="true" /> Close request</Button>
						{/if}
					</div>
				</li>
			{/each}
		</ul>
		{#if canEdit && open.length < MAX}
			<Button type="button" variant="ghost" class="h-10 text-base" onclick={() => (editing = { id: 0, note: '' })}><Icon.Create data-icon="inline-start" class="size-4" aria-hidden="true" /> Ask about another problem</Button>
		{/if}
	</section>
{:else if canEdit}
	<div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-dashed px-3 py-2">
		<p class="text-muted-foreground text-sm">Stuck? Ask for help: it starts a thread in the discussion and goes on the Needs help list, for everyone to see.</p>
		<Button type="button" variant="outline" class="h-10 text-base" onclick={() => (editing = { id: 0, note: '' })}><Icon.HelpWanted data-icon="inline-start" class="size-4" aria-hidden="true" /> Ask for help</Button>
	</div>
{/if}

<Dialog.Root open={editing !== null} onOpenChange={(o) => !o && (editing = null)}>
	<Dialog.Content class="gap-4 p-4 sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title class="text-xl">{editing?.id ? 'What are you stuck on?' : 'Ask for help'}</Dialog.Title>
			<Dialog.Description class="text-base">One problem: what happens, what you measured and what you tried. People answer in its thread in the discussion.</Dialog.Description>
		</Dialog.Header>
		<form
			method="POST"
			action="?/askHelp"
			use:enhance={() => {
				saving = true;
				return async ({ update, result }) => {
					await update({ reset: false });
					saving = false;
					if (result.type === 'success') editing = null;
				};
			}}
			class="space-y-3"
		>
			<input type="hidden" name="request_id" value={editing?.id ?? 0} />
			<label for="help-note" class="text-sm font-medium">What you are stuck on <span class="text-destructive">*</span></label>
			<textarea id="help-note" name="note" rows="4" maxlength="1000" required value={editing?.note ?? ''} {placeholder} class="border-input bg-background w-full rounded-md border px-3 py-2.5 text-base"></textarea>
			{#if form?.helpError}<p class="text-destructive text-sm">{form.helpError}</p>{/if}
			<div class="flex justify-end gap-2">
				<Button type="button" variant="ghost" class="h-11 text-base" onclick={() => (editing = null)}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" />Cancel</Button>
				<Button type="submit" class="h-11 text-base" disabled={saving}><Icon.HelpWanted data-icon="inline-start" class="size-5" aria-hidden="true" />{editing?.id ? 'Save' : 'Ask for help'}</Button>
			</div>
		</form>
	</Dialog.Content>
</Dialog.Root>

<AlertDialog.Root open={closing !== null} onOpenChange={(o) => !o && (closing = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Close this help request?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">It leaves the Needs help list; its thread stays in the discussion, marked. Tip: mark the reply that helped instead, so others find the answer.</AlertDialog.Description>
		</AlertDialog.Header>
		<form method="POST" action="?/solveHelp" use:enhance={() => async ({ update }) => { closing = null; await update(); }}>
			<input type="hidden" name="request_id" value={closing?.id ?? 0} />
			<AlertDialog.Footer>
				<AlertDialog.Cancel type="button" class="h-11 text-base">Cancel</AlertDialog.Cancel>
				<Button type="submit" name="outcome" value="withdrawn" variant="outline" class="h-11 text-base"><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" />No longer needed</Button>
				<Button type="submit" name="outcome" value="solved" class="h-11 text-base"><Icon.Selected data-icon="inline-start" class="size-5" aria-hidden="true" />Solved</Button>
			</AlertDialog.Footer>
		</form>
	</AlertDialog.Content>
</AlertDialog.Root>
