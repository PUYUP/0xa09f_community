<!--
  What a person did on a09f: repairs fixed, projects working, answers that
  helped (and the problems they solved), logbook entries, likes received,
  and the badges earned from those numbers (highest per track). On one's own
  profile: how far to the next badge on each track. Counted only in the
  workshops the reader may see.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import type { ProfileBadge, PublicProfile } from '#lib/server/api.js';

	let { profile: p }: { profile: PublicProfile } = $props();

	const tiles = $derived([
		{ label: 'Repairs fixed', n: p.stats.repairs_done, icon: Icon.Device },
		{ label: 'Projects working', n: p.stats.projects_working, icon: Icon.Project },
		{ label: 'Answers that helped', n: p.stats.helped, icon: Icon.Helped },
		{ label: 'Problems solved for others', n: p.stats.help_solved, icon: Icon.HelpWanted },
		{ label: 'Logbook entries', n: p.stats.entries, icon: Icon.Logbook },
		{ label: 'Likes received', n: p.stats.likes_received, icon: Icon.Likes }
	]);
	const anything = $derived(Object.values(p.stats).some((n) => n > 0));
	const trackIcon = (t: ProfileBadge['track']) => ({ fixer: Icon.Device, maker: Icon.Project, helper: Icon.Helped, writer: Icon.Logbook })[t];
	const levelClass = (l: number) =>
		l >= 3
			? 'border-amber-500/60 bg-amber-500/15 text-amber-900 dark:text-amber-200'
			: l === 2
				? 'border-sky-500/50 bg-sky-500/10 text-sky-900 dark:text-sky-200'
				: 'border-green-600/40 bg-green-600/10 text-green-900 dark:text-green-200';
</script>

<section class="space-y-4" aria-labelledby="reputation-title">
	<h2 id="reputation-title" class="text-lg font-semibold sm:text-xl">On a09f</h2>
	{#if anything}
		<dl class="grid grid-cols-2 gap-2 sm:grid-cols-3">
			{#each tiles as t (t.label)}
				<div class="rounded-lg border p-3">
					<dt class="text-muted-foreground flex items-center gap-1.5 text-xs sm:text-sm"><t.icon class="size-4 shrink-0" aria-hidden="true" />{t.label}</dt>
					<dd class="mt-1 text-2xl font-bold tabular-nums">{t.n}</dd>
				</div>
			{/each}
		</dl>
	{:else}
		<p class="text-muted-foreground rounded-lg border border-dashed p-6 text-center text-base">
			{p.is_me ? 'Nothing to count yet. Fix something, build something, or answer someone who is stuck.' : 'Nothing to show here yet.'}
		</p>
	{/if}

	{#if p.badges.length}
		<ul class="flex flex-wrap gap-2" aria-label="Badges">
			{#each p.badges as b (b.key)}
				{@const I = trackIcon(b.track)}
				<li class="inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-sm font-semibold {levelClass(b.level)}" title={b.description}>
					<Icon.Badge class="size-4" aria-hidden="true" /><I class="size-4" aria-hidden="true" />{b.name}
					<span class="sr-only">: {b.description}</span>
				</li>
			{/each}
		</ul>
	{/if}

	{#if p.is_me && p.next?.length}
		<details class="group rounded-lg border px-3 py-2">
			<summary class="text-muted-foreground hover:text-foreground flex cursor-pointer list-none items-center gap-2 text-sm font-medium [&::-webkit-details-marker]:hidden">
				<Icon.Expand class="size-4 transition-transform group-open:rotate-180" aria-hidden="true" />Next badges
			</summary>
			<ul class="mt-2 space-y-3">
				{#each p.next as n (n.track)}
					{@const pct = Math.min(100, Math.round((n.have / n.need) * 100))}
					<li class="space-y-1">
						<p class="flex items-baseline justify-between gap-2 text-sm"><span class="font-medium">{n.name}</span><span class="text-muted-foreground tabular-nums">{n.have} / {n.need} {n.what}</span></p>
						<div class="bg-muted h-2 overflow-hidden rounded-full" role="progressbar" aria-label={`${n.name}: ${n.have} of ${n.need} ${n.what}`} aria-valuemin={0} aria-valuemax={n.need} aria-valuenow={n.have}>
							<div class="bg-primary h-full rounded-full" style:width={`${pct}%`}></div>
						</div>
					</li>
				{/each}
			</ul>
		</details>
	{/if}
</section>
