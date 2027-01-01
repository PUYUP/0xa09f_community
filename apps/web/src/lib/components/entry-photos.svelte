<!--
  A logbook entry's photos: small thumbnails that open the lightbox
  (PhotoSwipe, loaded on first use: swipe, pinch or double-tap to zoom).
  Without JavaScript each is a link to the full photo. Many photos: the
  first few show, the last of them says "+N" and opens the rest (they are
  all in the lightbox); "Show all" lists them.
-->
<script lang="ts">
	import { cropSrcset, photoSrcset } from '#lib/photo-sizes.js';
	import { onMount } from 'svelte';
	import * as Icon from '#lib/icons.js';

	type Photo = { id: number; url: string; thumb_url: string; width: number; height: number; caption: string; link?: { href: string; label: string } };
	// wide: a bigger grid (all of an item's logbook photos), each with a link to its entry.
	// large: as big as the page lets them be (reading an item's story): two in a row, an odd one first and whole.
	let { photos, label, wide = false, large = false }: { photos: Photo[]; label: string; wide?: boolean; large?: boolean } = $props();
	let list: HTMLElement | undefined = $state();
	// Up to this many thumbnails until "Show all" (wide grids show more).
	const SHOWN = $derived(wide ? 24 : large ? 13 : 8);
	let all = $state(false);
	const cut = $derived(!all && photos.length > SHOWN ? SHOWN : photos.length);

	onMount(() => {
		let lightbox: import('photoswipe/lightbox').default | undefined;
		let cancelled = false;
		Promise.all([import('photoswipe/lightbox'), import('photoswipe/style.css')]).then(([{ default: PhotoSwipeLightbox }]) => {
			if (cancelled || !list) return;
			lightbox = new PhotoSwipeLightbox({
				gallery: list,
				children: 'a[data-pswp-width]', // the photos, not the links to their entries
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

<ul bind:this={list} class="mt-2 grid {large ? 'grid-cols-2 gap-3' : wide ? 'grid-cols-3 gap-3 sm:grid-cols-4' : 'max-w-md grid-cols-4 gap-2'}" aria-label={`Photos: ${label}`}>
	{#each photos as p, i (p.id)}
		{@const whole = large && i === 0 && cut % 2 === 1}
		<li class="{i >= cut ? 'hidden' : ''} {whole ? 'col-span-2' : ''}">
			<figure class="space-y-1">
				<a
					href={p.url}
					target="_blank"
					rel="noopener"
					data-pswp-width={p.width}
					data-pswp-height={p.height}
					aria-label={`Open photo ${i + 1} of ${photos.length} large${p.caption ? `: ${p.caption}` : ''}`}
					class="group bg-muted relative block {whole ? '' : large ? 'aspect-[4/3]' : 'aspect-square'} cursor-zoom-in overflow-hidden rounded-md border focus-visible:outline-2 focus-visible:outline-offset-2"
				>
					{#if whole}
						<img src={p.thumb_url} srcset={photoSrcset(p)} sizes="auto, (min-width: 800px) 768px, 100vw" width={p.width} height={p.height} alt={p.caption} loading="lazy" class="max-h-[75vh] w-full object-contain" />
					{:else}
						<img src={p.thumb_url} srcset={cropSrcset(p)} sizes={large ? 'auto, (min-width: 800px) 380px, 50vw' : wide ? 'auto, (min-width: 640px) 12rem, 33vw' : 'auto, 7rem'} alt={p.caption} loading="lazy" class="size-full object-cover transition-transform duration-300 group-hover:scale-105" />
					{/if}
					{#if i === cut - 1 && cut < photos.length}
						<span class="absolute inset-0 grid place-items-center bg-black/55 text-lg font-semibold text-white" aria-hidden="true">+{photos.length - cut}</span>
					{:else}
						<span class="absolute right-1 bottom-1 grid size-5 place-items-center rounded bg-black/60 text-white" aria-hidden="true"><Icon.Enlarge class="size-3" /></span>
					{/if}
				</a>
				{#if p.caption}<figcaption class="text-muted-foreground {large ? 'text-sm' : 'line-clamp-2 text-xs'} break-words whitespace-pre-line">{p.caption}</figcaption>{/if}
				{#if p.link}<a href={p.link.href} class="text-xs underline">{p.link.label}</a>{/if}
			</figure>
		</li>
	{/each}
</ul>
{#if cut < photos.length}
	<button type="button" class="text-muted-foreground hover:text-foreground mt-1 inline-flex h-9 items-center gap-1.5 text-sm font-medium" onclick={() => (all = true)}>
		<Icon.Expand class="size-4" aria-hidden="true" />Show all {photos.length} photos
	</button>
{/if}
