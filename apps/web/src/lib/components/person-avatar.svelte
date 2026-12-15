<!--
  A person's profile photo, or their initial on a colour derived from their
  handle (so it never changes) when they have none.
-->
<script lang="ts">
	let {
		person,
		class: cls = 'size-10 text-sm',
		letters = 1,
		src,
		eager = false
	}: {
		person: { handle?: string; name?: string; display_name?: string; avatar_url?: string | null } | null | undefined;
		/** size and text size, e.g. "size-10 text-sm" */
		class?: string;
		/** how many initials without a photo: 1, or 2 on the profile page */
		letters?: 1 | 2;
		/** overrides the stored photo, e.g. a preview before saving */
		src?: string | null;
		eager?: boolean;
	} = $props();

	const label = $derived(person?.display_name || person?.name || person?.handle || '');
	const initials = $derived(
		label
			.split(/\s+/)
			.map((w) => w.replace(/[^\p{L}\p{N}]/gu, ''))
			.filter(Boolean)
			.slice(0, letters)
			.map((w) => [...w][0].toUpperCase())
			.join('') || '?'
	);
	const hue = $derived([...(person?.handle ?? '')].reduce((h, ch) => (h * 31 + ch.charCodeAt(0)) % 360, 7));
	const image = $derived(src ?? person?.avatar_url ?? null);
</script>

{#if image}
	<img src={image} alt="" class="{cls} bg-muted shrink-0 rounded-full object-cover" loading={eager ? 'eager' : 'lazy'} decoding="async" />
{:else}
	<span
		class="{cls} inline-grid shrink-0 place-items-center rounded-full font-semibold text-white select-none {person?.handle ? '' : 'bg-muted-foreground/40'}"
		style:background-color={person?.handle ? `hsl(${hue} 45% 42%)` : undefined}
		aria-hidden="true">{person?.handle ? initials : '?'}</span
	>
{/if}
