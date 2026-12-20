<!--
  A workshop's logo, or its initials on a colour from the a09f logo when it
  has none. The colour is derived from the slug, so it never changes.
-->
<script lang="ts">
	let {
		workshop,
		size = 'md',
		src
	}: {
		workshop: { name: string; slug: string; logo_url: string | null };
		size?: 'sm' | 'md' | 'lg';
		/** overrides the stored logo, e.g. a preview before saving */
		src?: string | null;
	} = $props();

	// The four colours of the a09f logo, teal and green a shade deeper so the
	// white initials pass WCAG AA (4.5:1) in light and dark mode.
	const PALETTE = ['#007C89', '#163A70', '#1E7E34', '#C81E2B'];

	const SIZES = {
		sm: 'size-10 text-base rounded-lg',
		md: 'size-12 text-lg rounded-xl',
		lg: 'size-20 text-3xl rounded-2xl'
	} as const;

	const initials = $derived(
		workshop.name
			.split(/\s+/)
			.map((w) => w.replace(/[^\p{L}\p{N}]/gu, ''))
			.filter(Boolean)
			.slice(0, 2)
			.map((w) => [...w][0].toUpperCase())
			.join('') || '?'
	);

	const colour = $derived.by(() => {
		let h = 0;
		for (const ch of workshop.slug) h = (h * 31 + ch.charCodeAt(0)) >>> 0;
		return PALETTE[h % PALETTE.length];
	});

	const image = $derived(src ?? workshop.logo_url);

	// A stored logo is 256px with a 128px copy next to it (logo-<id>-sm.png,
	// services/api/internal/imaging): the 40-48px places take the small one.
	const srcset = $derived(!src && image && /\/logo-[^/]+\.png$/.test(image) ? `${image.replace(/\.png$/, '-sm.png')} 128w, ${image} 256w` : undefined);
	const WIDTHS = { sm: '2.5rem', md: '3rem', lg: '5rem' } as const;
</script>

{#if image}
	<img
		src={image}
		{srcset}
		sizes={srcset ? WIDTHS[size] : undefined}
		alt=""
		class="look-logo {SIZES[size]} shrink-0 object-cover"
		loading="lazy"
		decoding="async"
	/>
{:else}
	<span
		class="{SIZES[size]} inline-flex shrink-0 items-center justify-center font-bold text-white select-none"
		style:background-color={colour}
		aria-hidden="true">{initials}</span
	>
{/if}
