<script module lang="ts">
	// "Open the item's photos large": asked for from elsewhere on the page (its
	// cover in the header), kept here so that it holds while the Photos tab
	// (and this gallery) is still coming.
	export const galleryRequest = $state<{ at: number | null }>({ at: null });
</script>

<!--
  An item's photos: the cover large, the others as thumbnails below. A click
  or tap opens the lightbox (PhotoSwipe: swipe, pinch or double-tap to zoom,
  arrow keys, Esc), with the caption underneath. PhotoSwipe itself loads only
  when a photo is opened. Without JavaScript each photo is a plain link to
  the full-size file.
-->
<script lang="ts">
	import { photoSrcset, cropSrcset } from '#lib/photo-sizes.js';
	import { onMount, untrack } from 'svelte';
	import * as Icon from '#lib/icons.js';
	import type { AssetPhoto } from '#lib/server/api.js';

	let {
		photos,
		name,
		title = 'Photos',
		openAt = null,
		onopened
	}: {
		photos: AssetPhoto[];
		name: string;
		/** the heading: 'Of the item' next to 'From the logbook' */
		title?: string;
		/** open the lightbox at once on this photo (the cover clicked in the header) */
		openAt?: number | null;
		/** told once it opened that way */
		onopened?: () => void;
	} = $props();
	let ready = $state(false);
	let opener: ((i: number) => void) | undefined;
	$effect(() => {
		const i = openAt ?? galleryRequest.at;
		if (!ready || i === null || i < 0 || i >= photos.length) return;
		untrack(() => {
			galleryRequest.at = null;
			onopened?.();
			setTimeout(() => opener?.(i), 0); // after this update, outside it
		});
	});

	let gallery: HTMLElement | undefined = $state();
	const altOf = (p: AssetPhoto, i: number) => p.caption || (i === 0 ? name : `${name}, photo ${i + 1}`);

	onMount(() => {
		let lightbox: import('photoswipe/lightbox').default | undefined;
		let cancelled = false;
		Promise.all([import('photoswipe/lightbox'), import('photoswipe/style.css')]).then(([{ default: PhotoSwipeLightbox }]) => {
			if (cancelled || !gallery) return;
			lightbox = new PhotoSwipeLightbox({
				gallery,
				children: 'a[data-pswp-width]',
				pswpModule: () => import('photoswipe'),
				bgOpacity: 0.94,
				showHideAnimationType: 'zoom',
				// one tap toggles the controls; double-tap or pinch zooms
				tapAction: 'toggle-controls',
				imageClickAction: 'zoom',
				doubleTapAction: 'zoom',
				closeTitle: 'Close (Esc)',
				zoomTitle: 'Zoom in or out',
				arrowPrevTitle: 'Previous photo',
				arrowNextTitle: 'Next photo',
				errorMsg: 'This photo could not be loaded.',
				indexIndicatorSep: ' of '
			});
			// The photo's caption ("Rear panel: ...") under it in the lightbox.
			lightbox.on('uiRegister', () => {
				lightbox?.pswp?.ui?.registerElement({
					name: 'caption',
					order: 9,
					isButton: false,
					appendTo: 'root',
					onInit: (el, pswp) => {
						pswp.on('change', () => {
							const text = pswp.currSlide?.data.element?.closest('figure')?.querySelector('figcaption')?.textContent?.trim() ?? '';
							el.textContent = text;
							el.hidden = !text;
						});
					}
				});
			});
			lightbox.init();
			opener = (i) => gallery && lightbox?.loadAndOpen(i, { gallery });
			ready = true;
		});
		return () => {
			cancelled = true;
			lightbox?.destroy();
		};
	});
</script>

<section bind:this={gallery} aria-labelledby="gallery-title" class="space-y-3">
	<div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
		<h2 id="gallery-title" class="flex items-center gap-2 text-lg font-semibold">
			<Icon.Gallery class="text-muted-foreground size-5" aria-hidden="true" />{title}
			<span class="text-muted-foreground font-normal">{photos.length}</span>
		</h2>
		<p class="text-muted-foreground text-sm">Click or tap a photo to see it large and zoom in.</p>
	</div>

	{#each photos.slice(0, 1) as p (p.id)}
		<figure class="space-y-2">
			<a
				href={p.url}
				target="_blank"
				rel="noopener"
				data-pswp-width={p.width}
				data-pswp-height={p.height}
				aria-label={`Open ${altOf(p, 0)} large${photos.length > 1 ? `, photo 1 of ${photos.length}` : ''}`}
				class="group bg-muted relative block cursor-zoom-in overflow-hidden rounded-xl focus-visible:outline-2 focus-visible:outline-offset-2"
			>
				<img
					src={p.thumb_url}
					srcset={photoSrcset(p)}
					sizes="(min-width: 768px) 672px, 100vw"
					alt={altOf(p, 0)}
					width={p.width}
					height={p.height}
					decoding="async"
					class="max-h-[70vh] w-full object-contain transition-transform duration-300 group-hover:scale-[1.02]"
				/>
				<span class="absolute right-3 bottom-3 inline-flex h-9 items-center gap-1.5 rounded-md bg-black/70 px-3 text-sm font-medium text-white">
					<Icon.Enlarge class="size-4" aria-hidden="true" />View large{#if photos.length > 1}<span class="text-white/75">· 1 of {photos.length}</span>{/if}
				</span>
			</a>
			{#if p.caption}<figcaption class="text-muted-foreground text-base break-words whitespace-pre-line">{p.caption}</figcaption>{/if}
		</figure>
	{/each}

	{#if photos.length > 1}
		<div class="grid grid-cols-3 gap-3 sm:grid-cols-4">
			{#each photos.slice(1) as p, j (p.id)}
				{@const i = j + 1}
				<figure class="min-w-0 space-y-1.5">
					<a
						href={p.url}
						target="_blank"
						rel="noopener"
						data-pswp-width={p.width}
						data-pswp-height={p.height}
						aria-label={`Open ${altOf(p, i)} large, photo ${i + 1} of ${photos.length}`}
						class="group bg-card border-foreground/20 hover:border-primary relative block cursor-zoom-in rounded-lg border p-1 shadow-xs transition-colors focus-visible:outline-2 focus-visible:outline-offset-2"
					>
						<span class="bg-muted block overflow-hidden rounded-md"><img src={p.thumb_url} srcset={cropSrcset(p)} sizes="auto, (min-width: 640px) 12rem, 33vw" alt={altOf(p, i)} loading="lazy" class="aspect-[4/3] w-full object-cover transition-transform duration-300 group-hover:scale-105" /></span>
						<span class="absolute right-2.5 bottom-2.5 grid size-7 place-items-center rounded-md bg-black/60 text-white" aria-hidden="true">
							<Icon.Enlarge class="size-3.5" />
						</span>
					</a>
					{#if p.caption}<figcaption class="text-muted-foreground line-clamp-2 text-sm break-words whitespace-pre-line">{p.caption}</figcaption>{/if}
				</figure>
			{/each}
		</div>
	{/if}
</section>
