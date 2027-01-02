<!--
  Unfinished logs: what is written but not in the logbook yet.
  - Quick logs, anyone's in the workshop, not assigned to an item yet: open
    one (its author goes on writing; anyone who may write assigns it).
  - One's own drafts on the workshop's items: continue where it was left.
-->
<script lang="ts">
	import { goto } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import Seo from '#lib/components/seo.svelte';
	import PersonAvatar from '#lib/components/person-avatar.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Icon from '#lib/icons.js';
	import { smallUrl } from '#lib/photo-sizes.js';
	import { itemHref, jobLabel, kindOf } from '#lib/assets.js';
	import { plainText } from '#lib/richtext.js';
	import { timeAgo } from '#lib/format.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
	const u = $derived(data.unfinished);

	let starting = $state(false);
	async function start() {
		starting = true;
		try {
			const res = await fetch(`/w/${w.slug}/unfinished`, { method: 'POST', headers: { 'content-type': 'application/json', 'x-a09f-draft': '1' }, body: '{}' });
			const d = (await res.json().catch(() => ({}))) as { id?: number; message?: string };
			if (!res.ok || !d.id) throw new Error(d.message ?? 'It did not start. Please try again.');
			await goto(`/w/${w.slug}/unfinished/${d.id}`);
		} catch (e) {
			toast.error(e instanceof Error ? e.message : String(e));
		} finally {
			starting = false;
		}
	}
</script>

<Seo title={`Unfinished logs · ${w.name}`} description="Logbook entries not finished yet." noindex />

<div class="space-y-6">
	<div class="flex flex-wrap items-start justify-between gap-3">
		<div class="min-w-0 space-y-1">
			<h2 class="flex items-center gap-2 text-xl font-semibold sm:text-2xl"><Icon.UnfinishedLogs class="text-muted-foreground size-6" aria-hidden="true" />Unfinished logs</h2>
			<p class="text-muted-foreground text-base">Written at the bench, not in the logbook yet. Assign a quick log to its repair or project, then finish it there.</p>
		</div>
		{#if u.can_write}
			<Button type="button" class="h-11 text-base" onclick={start} disabled={starting}><Icon.QuickLog data-icon="inline-start" class="size-5" aria-hidden="true" /> {starting ? 'Starting…' : 'Quick log'}</Button>
		{/if}
	</div>

	<section class="space-y-2" aria-labelledby="ql-title">
		<h3 id="ql-title" class="text-base font-medium">Not assigned yet{#if u.quick_logs.length}&nbsp;<span class="text-muted-foreground font-normal">{u.quick_logs.length}</span>{/if}</h3>
		{#if u.quick_logs.length}
			<ul class="divide-y overflow-hidden rounded-lg border">
				{#each u.quick_logs as ql (ql.id)}
					{@const shots = ql.notes.filter((n) => n.photo)}
					{@const text = plainText(ql.body) || ql.notes.find((n) => !n.photo)?.body || ''}
					<li>
						<a href={`/w/${w.slug}/unfinished/${ql.id}`} class="hover:bg-muted flex items-start gap-3 p-3 no-underline">
							<span class="bg-muted text-muted-foreground flex size-12 shrink-0 items-center justify-center overflow-hidden rounded-md border">
								{#if shots[0]?.photo}<img src={smallUrl(shots[0].photo.thumb_url || shots[0].photo.url)} alt="" class="size-full object-cover" />{:else}<Icon.QuickLog class="size-5" aria-hidden="true" />{/if}
							</span>
							<span class="min-w-0 flex-1 space-y-0.5">
								<span class="text-foreground line-clamp-2 block text-base break-words">{text || (shots.length ? `${shots.length} photo${shots.length === 1 ? '' : 's'}` : 'Empty')}</span>
								<span class="text-muted-foreground flex flex-wrap items-center gap-1.5 text-sm">
									<PersonAvatar person={ql.author} class="size-5 text-[0.6rem]" />
									{ql.mine ? 'You' : ql.author.name || `@${ql.author.handle}`} · <time datetime={ql.updated_at}>{timeAgo(ql.updated_at)}</time>{#if shots.length && text}{' '}· {shots.length} photo{shots.length === 1 ? '' : 's'}{/if}
								</span>
							</span>
							<span class="text-primary shrink-0 pt-1 text-sm font-medium">{ql.mine ? 'Continue' : ql.can_assign ? 'Assign' : 'Open'}</span>
						</a>
					</li>
				{/each}
			</ul>
		{:else}
			<p class="text-muted-foreground rounded-lg border border-dashed p-4 text-base">Nothing waiting. A quick log (New entry, then Quick log) lets you write and take photos first, and choose the repair or project later.</p>
		{/if}
	</section>

	<section class="space-y-2" aria-labelledby="drafts-title">
		<h3 id="drafts-title" class="text-base font-medium">Your drafts on items{#if u.drafts.length}&nbsp;<span class="text-muted-foreground font-normal">{u.drafts.length}</span>{/if}</h3>
		{#if u.drafts.length}
			<ul class="divide-y overflow-hidden rounded-lg border">
				{#each u.drafts as d (d.id)}
					{@const k = kindOf(d.item.kind, d.item.vehicle_type)}
					<li>
						<a href={`${itemHref(w.slug, d.item.kind, d.item.id)}?write=1#log-entry-form`} class="hover:bg-muted flex items-start gap-3 p-3 no-underline">
							<span class="bg-muted text-muted-foreground flex size-12 shrink-0 items-center justify-center rounded-md border"><k.icon class="size-5" aria-hidden="true" /></span>
							<span class="min-w-0 flex-1 space-y-0.5">
								<span class="text-foreground block truncate text-base font-medium">{d.item.name}</span>
								<span class="text-muted-foreground block text-sm">{jobLabel(d.item.kind)} · {d.notes ? `${d.notes} ${d.notes === 1 ? 'note' : 'notes'} · ` : ''}<time datetime={d.updated_at}>{timeAgo(d.updated_at)}</time></span>
								{#if d.body || d.last_note}<span class="text-muted-foreground line-clamp-1 block text-sm break-all">“{plainText(d.body || d.last_note || '')}”</span>{/if}
							</span>
							<span class="text-primary shrink-0 pt-1 text-sm font-medium">Continue</span>
						</a>
					</li>
				{/each}
			</ul>
		{:else}
			<p class="text-muted-foreground rounded-lg border border-dashed p-4 text-base">No drafts of yours on this workshop's items.</p>
		{/if}
	</section>
</div>
