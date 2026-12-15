<!--
  A post's photos as a collage, the way Facebook shows them, so a post takes
  about one screen whatever it holds:
    1: the photo (its shape, kept between 4:5 and 1.91:1, not too tall);
    2: side by side;  3: one large left, two right;  4: two by two;
    5 or more: two left, three right, the last saying "+N".
  A tap on any photo opens the gallery there (PhotoSwipe: swipe through all
  of them, zoom, the caption under each); the ones behind "+N" are in it too.
  Without JavaScript each is a link to the full photo.
-->
<script lang="ts">
	import { photoSrcset, cropSrcset } from '#lib/photo-sizes.js';
	import { onMount } from 'svelte';
	import type { PostPhoto } from '#lib/server/api.js';

	let { photos, label, eager = false }: { photos: PostPhoto[]; label: string; /** the first photo loads at once (the post's own page) */ eager?: boolean } = $props();

	let grid: HTMLElement | undefined = $state();
	const n = $derived(photos.length);
	const shown = $derived(Math.min(n, 5));
	const first = $derived(photos[0]);
	// one photo: the frame takes its shape (width / height)
	const ratio = $derived(first && first.height > 0 ? Math.min(1.91, Math.max(0.8, first.width / first.height)) : 1);

	// Where each shown photo sits (a 2-column grid; 6 rows when 5 or more).
	function place(i: number): string {
		if (n === 1) return 'col-span-2 row-span-6';
		if (n === 2) return 'row-span-6';
		if (n === 3) return ['col-start-1 row-start-1 row-span-6', 'col-start-2 row-start-1 row-span-3', 'col-start-2 row-start-4 row-span-3'][i];
		if (n === 4) return 'row-span-3';
		// fixed places (automatic placement would stagger them)
		return ['col-start-1 row-start-1 row-span-3', 'col-start-1 row-start-4 row-span-3', 'col-start-2 row-start-1 row-span-2', 'col-start-2 row-start-3 row-span-2', 'col-start-2 row-start-5 row-span-2'][i];
	}
	const frame = $derived(n === 1 ? '' : n === 2 ? 'aspect-[2/1]' : 'aspect-square');
	// image sizes for the browser to pick from: "auto" (lazy images) is the
	// size shown; otherwise a big tile is about half the column
	const sizes = $derived(n === 1 ? 'auto, (min-width: 768px) 640px, calc(100vw - 2rem)' : 'auto, (min-width: 768px) 320px, 50vw');

	onMount(() => {
		let lightbox: import('photoswipe/lightbox').default | undefined;
		let cancelled = false;
		Promise.all([import('photoswipe/lightbox'), import('photoswipe/style.css')]).then(([{ default: PhotoSwipeLightbox }]) => {
			if (cancelled || !grid) return;
			lightbox = new PhotoSwipeLightbox({
				gallery: grid,
				children: 'a[data-pswp-width]',
				pswpModule: () => import('photoswipe'),
				bgOpacity: 0.94,
				closeTitle: 'Close (Esc)',
				zoomTitle: 'Zoom in or out',
				arrowPrevTitle: 'Previous photo',
				arrowNextTitle: 'Next photo',
				indexIndicatorSep: ' of '
			});
			lightbox.on('uiRegister', () => {
				lightbox?.pswp?.ui?.registerElement({
					name: 'caption',
					order: 9,
					isButton: false,
					appendTo: 'root',
					onInit: (el, pswp) => {
						pswp.on('change', () => {
							const text = pswp.currSlide?.data.element?.getAttribute('data-caption') ?? '';
							el.textContent = text;
							el.hidden = !text;
						});
					}
				});
			});
			lightbox.init();
		});
		return () => {
			cancelled = true;
			lightbox?.destroy();
		};
	});
</script>

{#if n}
	<ul
		bind:this={grid}
		class="bg-muted grid grid-cols-2 grid-rows-6 gap-0.5 overflow-hidden rounded-lg border {frame} {n === 1 ? 'max-h-[36rem]' : ''}"
		style:aspect-ratio={n === 1 ? ratio : undefined}
		aria-label={`Photos: ${label}${n > 1 ? ` (${n})` : ''}`}
	>
		{#each photos as p, i (p.id)}
			<li class={i < shown ? `relative min-h-0 ${place(i)}` : 'hidden'}>
				<a
					href={p.url}
					target="_blank"
					rel="noopener"
					data-pswp-width={p.width}
					data-pswp-height={p.height}
					data-caption={p.caption}
					aria-label={`Open photo ${i + 1} of ${n}${p.caption ? `: ${p.caption}` : ''}`}
					class="group block size-full cursor-zoom-in overflow-hidden focus-visible:outline-2 focus-visible:-outline-offset-2"
				>
					{#if i < shown}
						<img
							src={p.thumb_url}
							srcset={n === 1 ? photoSrcset(p) : cropSrcset(p)}
							{sizes}
							alt={p.caption || `Photo ${i + 1}`}
							loading={eager && i === 0 ? 'eager' : 'lazy'}
							decoding="async"
							class="size-full object-cover transition-transform duration-300 group-hover:scale-[1.02]"
						/>
						{#if i === shown - 1 && n > shown}
							<span class="absolute inset-0 grid place-items-center bg-black/45 text-3xl font-semibold text-white" aria-hidden="true">+{n - shown}</span>
						{/if}
					{/if}
				</a>
			</li>
		{/each}
	</ul>
{/if}
