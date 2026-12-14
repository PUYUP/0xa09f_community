<!--
  A post's photos, the way Instagram shows them: one at a time, full width,
  swiped (a scroll-snapping row: works without JavaScript), with ‹ › buttons
  and dots when there are several. A tap opens the lightbox (PhotoSwipe:
  zoom, the caption under the photo). The frame takes the first photo's
  shape, kept between 4:5 (tall) and 1.91:1 (wide); the others fit inside.
-->
<script lang="ts">
	import { onMount } from 'svelte';
	import * as Icon from '#lib/icons.js';
	import 'photoswipe/style.css';
	import type { PostPhoto } from '#lib/server/api.js';

	let { photos, label, eager = false }: { photos: PostPhoto[]; label: string; /** the first photo loads at once (the post's own page) */ eager?: boolean } = $props();

	let row: HTMLElement | undefined = $state();
	let at = $state(0);
	const first = $derived(photos[0]);
	// width / height of the frame
	const ratio = $derived(first && first.height > 0 ? Math.min(1.91, Math.max(0.8, first.width / first.height)) : 1);

	function go(i: number) {
		if (!row) return;
		const n = Math.max(0, Math.min(photos.length - 1, i));
		row.scrollTo({ left: n * row.clientWidth, behavior: 'smooth' });
	}
	function onScroll() {
		if (row) at = Math.round(row.scrollLeft / Math.max(1, row.clientWidth));
	}

	onMount(() => {
		let lightbox: import('photoswipe/lightbox').default | undefined;
		let cancelled = false;
		import('photoswipe/lightbox').then(({ default: PhotoSwipeLightbox }) => {
			if (cancelled || !row) return;
			lightbox = new PhotoSwipeLightbox({
				gallery: row,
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
			// Closing on another photo: the row shows that one.
			lightbox.on('close', () => go(lightbox?.pswp?.currIndex ?? at));
			lightbox.init();
		});
		return () => {
			cancelled = true;
			lightbox?.destroy();
		};
	});
</script>

{#if photos.length}
	<div class="group/photos bg-muted relative overflow-hidden rounded-lg border" style:aspect-ratio={ratio}>
		<ul
			bind:this={row}
			onscroll={onScroll}
			class="flex size-full snap-x snap-mandatory overflow-x-auto overscroll-x-contain [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
			aria-label={`Photos: ${label}`}
		>
			{#each photos as p, i (p.id)}
				<li class="size-full shrink-0 snap-center">
					<a
						href={p.url}
						target="_blank"
						rel="noopener"
						data-pswp-width={p.width}
						data-pswp-height={p.height}
						data-caption={p.caption}
						aria-label={`Open photo ${i + 1} of ${photos.length} large${p.caption ? `: ${p.caption}` : ''}`}
						class="block size-full cursor-zoom-in focus-visible:outline-2 focus-visible:-outline-offset-2"
					>
						<img src={i === 0 ? p.url : p.thumb_url} srcset={`${p.thumb_url} 480w, ${p.url} 1600w`} sizes="(min-width: 768px) 640px, 100vw" alt={p.caption || `Photo ${i + 1}`} loading={eager && i === 0 ? 'eager' : 'lazy'} class="size-full object-contain" />
					</a>
				</li>
			{/each}
		</ul>
		{#if photos.length > 1}
			<span class="absolute top-2 right-2 rounded-full bg-black/60 px-2 py-0.5 text-xs font-medium text-white tabular-nums" aria-hidden="true">{at + 1}/{photos.length}</span>
			{#if at > 0}
				<button type="button" onclick={() => go(at - 1)} class="absolute top-1/2 left-2 grid size-9 -translate-y-1/2 place-items-center rounded-full bg-white/85 text-black shadow hover:bg-white" aria-label="Previous photo">
					<Icon.Back class="size-5" aria-hidden="true" />
				</button>
			{/if}
			{#if at < photos.length - 1}
				<button type="button" onclick={() => go(at + 1)} class="absolute top-1/2 right-2 grid size-9 -translate-y-1/2 place-items-center rounded-full bg-white/85 text-black shadow hover:bg-white" aria-label="Next photo">
					<Icon.Continue class="size-5" aria-hidden="true" />
				</button>
			{/if}
			<div class="absolute inset-x-0 bottom-2 flex justify-center gap-1.5" aria-hidden="true">
				{#each photos as p, i (p.id)}<span class="size-1.5 rounded-full {i === at ? 'bg-white' : 'bg-white/50'}"></span>{/each}
			</div>
		{/if}
	</div>
{/if}
