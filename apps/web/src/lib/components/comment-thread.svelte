<!--
  Comments the way Threads shows them, for a logbook entry or an item's
  discussion: the box to write one, Top / Newest, and each comment with its
  replies one step in along a line (two levels; a reply to a reply goes under
  the same comment, starting with @name). Each comment: who (and "Author",
  "Owner"…), when, the text (same formatting as the logbook), ❤, Reply and a
  ⋯ menu with what the reader may do (edit, delete, mark as helped, pin, hide,
  report). Posting, replying and liking work without JavaScript; the menu
  needs it. Every removal asks first.
-->
<script lang="ts">
	import EmptyState from '#lib/components/empty-state.svelte';
	import { enhance } from '$app/forms';
	import { page } from '$app/state';
	import * as Icon from '#lib/icons.js';
	import RichText from '#lib/components/rich-text.svelte';
	import CommentPhotos from '#lib/components/comment-photos.svelte';
	import EntryPhotos from '#lib/components/entry-photos.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import type { Comment, Thread } from '#lib/server/api.js';

	let {
		thread,
		assetId,
		entryId = 0,
		postId = 0,
		action = '',
		form = null,
		title = 'Comments',
		placeholder = 'Add a comment, a tip or a question…',
		onchanged,
		sortable = true
	}: {
		thread: Thread;
		assetId: number;
		/** 0: the item's discussion */
		entryId?: number;
		/** a post's comments (assetId 0) */
		postId?: number;
		/** the page whose actions handle the forms ('' : this page) */
		action?: string;
		form?: Record<string, unknown> | null;
		title?: string;
		placeholder?: string;
		/** after any change (a comment, a like…): e.g. reload a thread shown inside a list */
		onchanged?: () => void;
		/** Top / Newest links (they change the page's address: not inside a list) */
		sortable?: boolean;
	} = $props();

	const sortNew = $derived(page.url.searchParams.get('sort') === 'new');
	const sortHref = (newest: boolean) => {
		const u = new URL(page.url.href);
		if (newest) u.searchParams.set('sort', 'new');
		else u.searchParams.delete('sort');
		return `${u.pathname}${u.search}`;
	};
	const loginHref = $derived(`/login?next=${encodeURIComponent(page.url.pathname + page.url.search)}`);
	// This thread's own last error (several threads can be open in a list), else the page's (no JavaScript).
	let localError = $state<{ for: number; message: string } | null>(null);
	const errorFor = (id: number) =>
		localError ? (localError.for === id ? localError.message : '') : form?.commentError && Number(form?.commentFor ?? 0) === id ? String(form.commentError) : '';

	// Each comment box's photo picker, by the box's id (to add pasted pictures).
	let pickers = $state<Record<string, CommentPhotos>>({});
	let replyTo = $state<number | null>(null); // the top-level comment a reply goes under
	let replyText = $state('');
	let editing = $state<number | null>(null);
	let deleting = $state<Comment | null>(null);
	let hiding = $state<Comment | null>(null);
	let reporting = $state<Comment | null>(null);
	let actForm: HTMLFormElement | undefined = $state();
	let actName = $state('');
	let actId = $state(0);
	let actOn = $state('1');

	// The ⋯ menu's one-click actions go through one hidden form.
	function act(name: string, c: Comment, turnOn: boolean) {
		actName = name;
		actId = c.id;
		actOn = turnOn ? '1' : '0';
		queueMicrotask(() => actForm?.requestSubmit());
	}
	function reply(c: Comment, root: Comment) {
		replyTo = root.id;
		replyText = c.id !== root.id && c.author ? `@${c.author.handle} ` : '';
		queueMicrotask(() => document.getElementById(`reply-${root.id}`)?.focus());
	}

	const badge = (b?: string) => ({ author: 'Author', owner: 'Owner', admin: 'Admin', member: 'Member', viewer: 'Member' })[b ?? ''] ?? '';
	const when = (iso: string) => {
		const s = (Date.now() - new Date(iso).getTime()) / 1000;
		if (s < 60) return 'now';
		if (s < 3600) return `${Math.floor(s / 60)}m`;
		if (s < 86400) return `${Math.floor(s / 3600)}h`;
		if (s < 7 * 86400) return `${Math.floor(s / 86400)}d`;
		return new Date(iso).toLocaleDateString('en-US', { day: 'numeric', month: 'short', year: 'numeric' });
	};
	const initial = (c: Comment) => (c.author?.name || c.author?.handle || '?').slice(0, 1).toUpperCase();
	const hue = (c: Comment) => [...(c.author?.handle ?? '')].reduce((h, ch) => (h * 31 + ch.charCodeAt(0)) % 360, 7);
	type Done = { update: (o?: { reset?: boolean }) => Promise<void>; result: { type: string; data?: Record<string, unknown> } };
	// After every form here: show its error in this thread, or tidy up and tell the list.
	async function settle({ update, result }: Done, after?: () => void) {
		if (result.type === 'failure') {
			localError = { for: Number(result.data?.commentFor ?? 0), message: String(result.data?.commentError ?? 'That did not work. Please try again.') };
			await update({ reset: false });
			return;
		}
		localError = null;
		await update({ reset: result.type === 'success' });
		if (result.type === 'success') {
			after?.();
			onchanged?.();
		}
	}
	const keepOpen = () => async (d: Done) =>
		settle(d, () => {
			replyTo = null;
			replyText = '';
			editing = null;
		});
	const quiet = () => async (d: Done) => settle({ ...d, update: (o) => d.update({ ...o, reset: false }) });
</script>

{#snippet composer(parent: number, id: string, text: string, label: string, onCancel?: () => void)}
	<form method="POST" action={`${action}?/comment`} use:enhance={keepOpen} class="space-y-2">
		<input type="hidden" name="asset_id" value={assetId} />
		<input type="hidden" name="entry_id" value={entryId} />
		<input type="hidden" name="post_id" value={postId} />
		<input type="hidden" name="parent_id" value={parent} />
		<label for={id} class="sr-only">{label}</label>
		<textarea
			{id}
			name="body"
			rows={parent ? 2 : 3}
			maxlength="5000"
			value={text}
			onpaste={(e) => {
				const files = Array.from(e.clipboardData?.files ?? []).filter((f) => f.type.startsWith('image/'));
				if (files.length && pickers[id]) {
					e.preventDefault();
					pickers[id].add(files);
				}
			}}
			placeholder={parent ? 'Write a reply…' : placeholder}
			class="border-input focus-visible:ring-ring/50 bg-background w-full resize-none rounded-md border px-3 py-2.5 text-base focus-visible:ring-3 focus-visible:outline-none"
		></textarea>
		<CommentPhotos bind:this={pickers[id]} {assetId} uploadUrl={postId ? `/p/${postId}/comment-photos` : undefined} inputId={`${id}-photos`} />
		{#if errorFor(parent)}<p class="text-destructive text-sm">{errorFor(parent)}</p>{/if}
		<div class="flex flex-wrap items-center gap-2">
			<Button type="submit" class="h-10 px-4 text-base"><Icon.Send data-icon="inline-start" class="size-4" aria-hidden="true" /> {parent ? 'Reply' : 'Post'}</Button>
			<Button type="button" variant="outline" class="h-10 px-3 text-base" onclick={() => document.getElementById(`${id}-photos`)?.click()}><Icon.AddPhotos data-icon="inline-start" class="size-4" aria-hidden="true" /> Photo</Button>
			{#if onCancel}<Button type="button" variant="ghost" class="h-10 text-base" onclick={onCancel}><Icon.Cancel data-icon="inline-start" class="size-4" aria-hidden="true" /> Cancel</Button>{/if}
			<span class="text-muted-foreground text-xs">Put code between two lines of ``` to keep its layout.</span>
		</div>
	</form>
{/snippet}

{#snippet item(c: Comment, root: Comment)}
	<!-- [avatar] | name · Author · 2h        [⋯]
	              | the comment, right under the name -->
	<article id={`comment-${c.id}`} class="relative flex scroll-mt-24 gap-3 {c.hidden ? 'opacity-70' : ''}">
		<span class="grid shrink-0 place-items-center rounded-full font-semibold text-white {c.id === root.id ? 'size-9 text-sm' : 'size-8 text-xs'} {c.removed ? 'bg-muted-foreground/40' : ''}" style:background-color={c.removed ? undefined : `hsl(${hue(c)} 45% 42%)`} aria-hidden="true">{c.removed ? '–' : initial(c)}</span>
		<div class="min-w-0 flex-1 pr-7">
			<p class="text-sm leading-snug">
				{#if c.author}
					<a href={`/u/${c.author.handle}`} class="text-foreground font-semibold no-underline hover:underline">{c.author.name || `@${c.author.handle}`}</a>
					{#if badge(c.author.badge)}<span class="text-muted-foreground"> · {badge(c.author.badge)}</span>{/if}
					{#if c.author.helped}<span class="text-green-700 dark:text-green-400" title={`${c.author.helped} of their answers helped others`}> · <Icon.Helped class="inline size-3.5 align-[-2px]" aria-hidden="true" /> {c.author.helped} helped</span>{/if}
				{:else}
					<span class="text-muted-foreground italic">{c.removed ? 'Comment removed' : 'Someone who left a09f'}</span>
				{/if}
				<span class="text-muted-foreground"> · <time datetime={c.created_at}>{when(c.created_at)}</time>{c.edited ? ' · edited' : ''}</span>
				{#if c.pinned}<span class="text-muted-foreground ml-1.5 inline-flex items-center gap-0.5 text-xs font-medium"><Icon.Pin class="size-3" aria-hidden="true" />Pinned</span>{/if}
				{#if c.helped}<span class="ml-1.5 inline-flex items-center gap-0.5 text-xs font-medium text-green-700 dark:text-green-400"><Icon.Selected class="size-3" aria-hidden="true" />Helped</span>{/if}
				{#if c.hidden}<span class="ml-1.5 inline-flex items-center gap-0.5 text-xs font-medium text-amber-800 dark:text-amber-300"><Icon.Hide class="size-3" aria-hidden="true" />Hidden from others</span>{/if}
				{#if c.help?.state === 'open'}<span class="ml-1.5 inline-flex items-center gap-0.5 rounded-full bg-amber-500/15 px-1.5 text-xs font-semibold text-amber-900 dark:text-amber-200"><Icon.HelpWanted class="size-3" aria-hidden="true" />Help wanted</span>
				{:else if c.help?.state === 'solved'}<span class="ml-1.5 inline-flex items-center gap-0.5 rounded-full bg-green-600/10 px-1.5 text-xs font-semibold text-green-800 dark:text-green-300"><Icon.Selected class="size-3" aria-hidden="true" />Solved</span>
				{:else if c.help?.state === 'withdrawn'}<span class="text-muted-foreground ml-1.5 inline-flex items-center gap-0.5 text-xs font-medium"><Icon.HelpWanted class="size-3" aria-hidden="true" />Asked for help · no longer needed</span>{/if}
			</p>
		<div class="absolute -top-1.5 -right-1.5">
				{#if c.can_edit || c.can_help || c.can_pin || c.can_hide || (thread.can_comment && !c.removed)}
					<DropdownMenu.Root>
						<DropdownMenu.Trigger>
							{#snippet child({ props })}
								<button {...props} type="button" class="text-muted-foreground hover:bg-muted grid size-8 place-items-center rounded-full" aria-label="More for this comment"><Icon.More class="size-5" aria-hidden="true" /></button>
							{/snippet}
						</DropdownMenu.Trigger>
						<DropdownMenu.Content align="end" class="min-w-52">
							{#if c.can_edit}
								<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => (editing = c.id)}><Icon.Edit class="size-5" aria-hidden="true" />Edit</DropdownMenu.Item>
							{/if}
							{#if c.can_help}
								<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => act('helpedComment', c, !c.helped)}><Icon.Selected class="size-5" aria-hidden="true" />{c.helped ? 'Not the one that helped' : 'Mark as helped'}</DropdownMenu.Item>
							{/if}
							{#if c.can_pin}
								<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => act('pinComment', c, !c.pinned)}><Icon.Pin class="size-5" aria-hidden="true" />{c.pinned ? 'Unpin' : 'Pin to the top'}</DropdownMenu.Item>
							{/if}
							{#if c.can_hide}
								<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => (c.hidden ? act('hideComment', c, false) : (hiding = c))}><Icon.Hide class="size-5" aria-hidden="true" />{c.hidden ? 'Show again' : 'Hide'}</DropdownMenu.Item>
							{/if}
							{#if thread.can_comment && !c.can_edit}
								<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => (reporting = c)}><Icon.Flag class="size-5" aria-hidden="true" />Report</DropdownMenu.Item>
							{/if}
							{#if c.can_edit}
								<DropdownMenu.Separator />
								<DropdownMenu.Item class="text-destructive py-2.5 text-base" onSelect={() => (deleting = c)}><Icon.Delete class="size-5" aria-hidden="true" />Delete</DropdownMenu.Item>
							{/if}
						</DropdownMenu.Content>
					</DropdownMenu.Root>
				{/if}
		</div>
			{#if editing === c.id}
				<form method="POST" action={`${action}?/editComment`} use:enhance={keepOpen} class="mt-2 space-y-2">
					<input type="hidden" name="comment_id" value={c.id} />
					<label for={`edit-${c.id}`} class="sr-only">Edit your comment</label>
					<textarea id={`edit-${c.id}`} name="body" rows="3" maxlength="5000" required value={c.body} class="border-input bg-background w-full resize-none rounded-md border px-3 py-2.5 text-base"></textarea>
					{#if errorFor(c.id)}<p class="text-destructive text-sm">{errorFor(c.id)}</p>{/if}
					<div class="flex gap-2">
						<Button type="submit" class="h-10 text-base"><Icon.Save data-icon="inline-start" class="size-4" aria-hidden="true" /> Save</Button>
						<Button type="button" variant="ghost" class="h-10 text-base" onclick={() => (editing = null)}><Icon.Cancel data-icon="inline-start" class="size-4" aria-hidden="true" /> Cancel</Button>
					</div>
				</form>
			{:else if !c.removed && c.body}
				<div class="mt-0.5 text-base leading-snug break-words"><RichText text={c.body} /></div>
			{/if}
			{#if !c.removed && c.photos?.length}
				<EntryPhotos photos={c.photos} label={`comment by ${c.author?.name || c.author?.handle || 'someone'}`} />
			{/if}
			{#if !c.removed}
				<div class="text-muted-foreground mt-1 -ml-2.5 flex items-center gap-0.5">
					{#if thread.can_comment}
						<form method="POST" action={`${action}?/likeComment`} use:enhance={quiet}>
							<input type="hidden" name="comment_id" value={c.id} /><input type="hidden" name="on" value={c.liked ? '0' : '1'} />
							<button type="submit" class="hover:bg-muted inline-flex h-9 items-center gap-1.5 rounded-full px-2.5 text-sm {c.liked ? 'text-rose-600' : ''}" aria-pressed={!!c.liked} aria-label={`${c.liked ? 'Unlike' : 'Like'}${c.likes ? `, ${c.likes} likes` : ''}`}>
								<Icon.Heart class="size-4 {c.liked ? 'fill-current' : ''}" aria-hidden="true" />{#if c.likes}<span class="tabular-nums">{c.likes}</span>{/if}
							</button>
						</form>
						<button type="button" class="hover:bg-muted inline-flex h-9 items-center gap-1.5 rounded-full px-2.5 text-sm" onclick={() => reply(c, root)}>
							<Icon.Reply class="size-4" aria-hidden="true" />Reply
						</button>
					{:else if c.likes}
						<span class="inline-flex h-9 items-center gap-1.5 px-2.5 text-sm"><Icon.Heart class="size-4" aria-hidden="true" /><span class="tabular-nums">{c.likes}</span></span>
					{/if}
				</div>
			{/if}
		</div>
	</article>
{/snippet}

<section class="space-y-4" aria-labelledby={`comments-title-${entryId}`}>
	<div class="flex flex-wrap items-center justify-between gap-2">
		<h3 id={`comments-title-${entryId}`} class="flex items-center gap-2 text-lg font-semibold"><Icon.Comment class="text-muted-foreground size-5" aria-hidden="true" />{title} <span class="text-muted-foreground text-base font-normal">{thread.total}</span></h3>
		<div class="flex flex-wrap items-center gap-1">
			{#if sortable && thread.comments.length > 1}
				<nav class="flex gap-1 text-sm" aria-label="Order of comments">
					<a href={sortHref(false)} data-sveltekit-reset="false" class="rounded-full px-3 py-1.5 no-underline {sortNew ? 'hover:bg-muted text-muted-foreground' : 'bg-muted text-foreground font-medium'}" aria-current={!sortNew ? 'true' : undefined}>Top</a>
					<a href={sortHref(true)} data-sveltekit-reset="false" class="rounded-full px-3 py-1.5 no-underline {sortNew ? 'bg-muted text-foreground font-medium' : 'hover:bg-muted text-muted-foreground'}" aria-current={sortNew ? 'true' : undefined}>Newest</a>
				</nav>
			{/if}
			{#if thread.can_comment}
				<!-- Notifications from this conversation: off for oneself (@mentions still come). -->
				<form method="POST" action={`${action}?/muteThread`} use:enhance={quiet}>
					<input type="hidden" name="asset_id" value={assetId} />
					<input type="hidden" name="entry_id" value={entryId} />
					<input type="hidden" name="post_id" value={postId} />
					<input type="hidden" name="on" value={thread.muted ? '0' : '1'} />
					<button type="submit" class="hover:bg-muted text-muted-foreground inline-flex items-center gap-1.5 rounded-full px-3 py-1.5 text-sm" aria-pressed={thread.muted ? 'true' : 'false'} title={thread.muted ? 'You get no notifications from this conversation' : 'Stop notifications from this conversation'}>
						{#if thread.muted}<Icon.BellOff class="size-4" aria-hidden="true" /> Muted{:else}<Icon.Bell class="size-4" aria-hidden="true" /> Mute{/if}
					</button>
				</form>
			{/if}
		</div>
	</div>

	{#if thread.can_comment}
		{@render composer(0, `comment-new-${entryId}`, String(Number(form?.commentFor ?? -1) === 0 ? (form?.body ?? '') : ''), 'Write a comment')}
	{:else if thread.comment_hint === 'sign_in'}
		<p class="bg-muted/40 rounded-lg border px-4 py-3 text-base"><a href={loginHref} class="underline">Log in to comment</a> or ask a question. Anyone with an account can.</p>
	{/if}

	{#if thread.comments.length}
		<ul class="space-y-5">
			{#each thread.comments as c (c.id)}
				{@const replies = c.replies ?? []}
				{@const withForm = replyTo === c.id}
				<li>
					<!-- Like Threads: a line runs down from the comment's avatar and curves into each reply's. -->
					<div class="relative">
						{#if replies.length || withForm}<span class="bg-border absolute top-11 -bottom-1 left-[calc(1.125rem-1px)] w-0.5 rounded-full" aria-hidden="true"></span>{/if}
						{@render item(c, c)}
					</div>
					{#if replies.length || withForm}
						<ul class="mt-1 space-y-3 pl-12">
							{#each replies as r, i (r.id)}
								<li class="relative">
									<span class="border-border absolute top-0 -left-[calc(1.875rem+1px)] h-4 w-[1.6rem] rounded-bl-[0.9rem] border-b-2 border-l-2" aria-hidden="true"></span>
									{#if i < replies.length - 1 || withForm}<span class="bg-border absolute top-0 -bottom-3 -left-[calc(1.875rem+1px)] w-0.5" aria-hidden="true"></span>{/if}
									{@render item(r, c)}
								</li>
							{/each}
							{#if withForm}
								<li class="relative">
									<span class="border-border absolute top-0 -left-[calc(1.875rem+1px)] h-5 w-[1.6rem] rounded-bl-[0.9rem] border-b-2 border-l-2" aria-hidden="true"></span>
									{@render composer(c.id, `reply-${c.id}`, replyText, 'Write a reply', () => (replyTo = null))}
								</li>
							{/if}
						</ul>
					{/if}
				</li>
			{/each}
		</ul>
	{:else}
		<EmptyState compact icon={Icon.Comment} title="No comments yet" text={thread.can_comment ? (postId ? 'Be the first: a question, a tip, a compliment.' : 'Be the first: a tip, a question, a thank you. Stuck? “Ask for help” starts a thread anyone can answer.') : 'Questions, tips and answers show up here.'} />
	{/if}
</section>

<!-- The ⋯ menu's one-click actions (helped, pin, show again). -->
<form bind:this={actForm} method="POST" action={`${action}?/${actName}`} use:enhance={quiet} class="hidden" data-no-busy>
	<input type="hidden" name="comment_id" value={actId} />
	<input type="hidden" name="on" value={actOn} />
</form>

<AlertDialog.Root open={deleting !== null} onOpenChange={(o) => !o && (deleting = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Delete your comment?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">{deleting?.replies?.length ? 'It shows as "comment removed"; the replies under it stay.' : 'It is removed for everyone. This cannot be undone.'}</AlertDialog.Description>
		</AlertDialog.Header>
		<form method="POST" action={`${action}?/deleteComment`} use:enhance={() => async (d) => { deleting = null; await settle(d); }}>
			<input type="hidden" name="comment_id" value={deleting?.id ?? ''} />
			<AlertDialog.Footer>
				<AlertDialog.Cancel type="button" class="h-11 text-base">Cancel</AlertDialog.Cancel>
				<Button type="submit" variant="destructive" class="h-11 text-base"><Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" />Delete</Button>
			</AlertDialog.Footer>
		</form>
	</AlertDialog.Content>
</AlertDialog.Root>

<AlertDialog.Root open={hiding !== null} onOpenChange={(o) => !o && (hiding = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Hide this comment?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">Only the workshop's admins will see it, marked as hidden. You can show it again.</AlertDialog.Description>
		</AlertDialog.Header>
		<form method="POST" action={`${action}?/hideComment`} use:enhance={() => async (d) => { hiding = null; await settle(d); }}>
			<input type="hidden" name="comment_id" value={hiding?.id ?? ''} />
			<input type="hidden" name="on" value="1" />
			<AlertDialog.Footer>
				<AlertDialog.Cancel type="button" class="h-11 text-base">Cancel</AlertDialog.Cancel>
				<Button type="submit" variant="destructive" class="h-11 text-base"><Icon.Hide data-icon="inline-start" class="size-5" aria-hidden="true" />Hide</Button>
			</AlertDialog.Footer>
		</form>
	</AlertDialog.Content>
</AlertDialog.Root>

<Dialog.Root open={reporting !== null} onOpenChange={(o) => !o && (reporting = null)}>
	<Dialog.Content class="gap-4 p-4 sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title class="text-xl">Report this comment</Dialog.Title>
			<Dialog.Description class="text-base">The a09f team looks at every report. Spam, abuse, or something that should not be here?</Dialog.Description>
		</Dialog.Header>
		<form method="POST" action={`${action}?/reportComment`} use:enhance={() => async (d) => { reporting = null; await settle(d); }} class="space-y-3">
			<input type="hidden" name="comment_id" value={reporting?.id ?? ''} />
			<label for="report-reason" class="text-sm font-medium">What is wrong with it? <span class="text-muted-foreground font-normal">(optional)</span></label>
			<textarea id="report-reason" name="reason" rows="3" maxlength="500" class="border-input bg-background w-full rounded-md border px-3 py-2.5 text-base"></textarea>
			<div class="flex justify-end gap-2">
				<Button type="button" variant="ghost" class="h-11 text-base" onclick={() => (reporting = null)}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" />Cancel</Button>
				<Button type="submit" class="h-11 text-base"><Icon.Flag data-icon="inline-start" class="size-5" aria-hidden="true" />Report</Button>
			</div>
		</form>
	</Dialog.Content>
</Dialog.Root>
