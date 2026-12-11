<!--
  A logbook entry's photos: small thumbnails that open the lightbox
  (PhotoSwipe, loaded on first use: swipe, pinch or double-tap to zoom).
  Without JavaScript each is a link to the full photo.
-->
<script lang="ts">
	import { onMount } from 'svelte';
	import * as Icon from '#lib/icons.js';
	import 'photoswipe/style.css';

	type Photo = { id: number; url: string; thumb_url: string; width: number; height: number; caption: string };
	let { photos, label }: { photos: Photo[]; label: string } = $props();
	let list: HTMLElement | undefined = $state();

	onMount(() => {
		let lightbox: import('photoswipe/lightbox').default | undefined;
		let cancelled = false;
		import('photoswipe/lightbox').then(({ default: PhotoSwipeLightbox }) => {
			if (cancelled || !list) return;
			lightbox = new PhotoSwipeLightbox({
				gallery: list,
				children: 'a',
				pswpModule: () => import('photoswipe'),
				bgOpacity: 0.94,
				closeTitle: 'Close (Esc)',
				zoomTitle: 'Zoom in or out',
				arrowPrevTitle: 'Previous photo',
				arrowNextTitle: 'Next photo',
				indexIndicatorSep: ' of '
			});
			// The photo's caption under it in the lightbox.
			lightbox.on('uiRegister', () => {
				lightbox?.pswp?.ui?.registerElement({
					name: 'caption',
					order: 9,
					isButton: false,
					appendTo: 'root',
					onInit: (el, pswp) => {
						pswp.on('change', () => {
							const text = pswp.currSlide?.data.element?.closest('li')?.querySelector('figcaption')?.textContent?.trim() ?? '';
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

<ul bind:this={list} class="mt-2 grid max-w-md grid-cols-4 gap-2" aria-label={`Photos: ${label}`}>
	{#each photos as p, i (p.id)}
		<li>
			<figure class="space-y-1">
				<a
					href={p.url}
					target="_blank"
					rel="noopener"
					data-pswp-width={p.width}
					data-pswp-height={p.height}
					aria-label={`Open photo ${i + 1} of ${photos.length} large${p.caption ? `: ${p.caption}` : ''}`}
					class="group bg-muted relative block aspect-square cursor-zoom-in overflow-hidden rounded-md border focus-visible:outline-2 focus-visible:outline-offset-2"
				>
					<img src={p.thumb_url} alt={p.caption} loading="lazy" class="size-full object-cover transition-transform duration-300 group-hover:scale-105" />
					<span class="absolute right-1 bottom-1 grid size-5 place-items-center rounded bg-black/60 text-white" aria-hidden="true"><Icon.Enlarge class="size-3" /></span>
				</a>
				{#if p.caption}<figcaption class="text-muted-foreground line-clamp-2 text-xs break-words">{p.caption}</figcaption>{/if}
			</figure>
		</li>
	{/each}
</ul>
