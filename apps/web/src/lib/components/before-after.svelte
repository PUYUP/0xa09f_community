<!--
  A repair done (or a project working) with a photo: the item's first photo
  and this one side by side, Before and After. A tap opens them large
  (PhotoSwipe, loaded on first use). Without JavaScript, links to the photos.
-->
<script lang="ts">
	import { cropSrcset } from '#lib/photo-sizes.js';
	import { onMount } from 'svelte';

	type Photo = { url: string; thumb_url: string; width: number; height: number };
	let { before, after, label }: { before: Photo; after: Photo; label: string } = $props();
	let list: HTMLElement | undefined = $state();

	onMount(() => {
		let lightbox: import('photoswipe/lightbox').default | undefined;
		let cancelled = false;
		Promise.all([import('photoswipe/lightbox'), import('photoswipe/style.css')]).then(([{ default: PhotoSwipeLightbox }]) => {
			if (cancelled || !list) return;
			lightbox = new PhotoSwipeLightbox({
				gallery: list,
				children: 'a[data-pswp-width]',
				pswpModule: () => import('photoswipe'),
				bgOpacity: 0.94,
				closeTitle: 'Close (Esc)',
				zoomTitle: 'Zoom in or out',
				arrowPrevTitle: 'Before',
				arrowNextTitle: 'After',
				indexIndicatorSep: ' of '
			});
			lightbox.init();
		});
		return () => {
			cancelled = true;
			lightbox?.destroy();
		};
	});
</script>

<ul bind:this={list} class="grid max-w-md grid-cols-2 gap-2" aria-label={`Before and after: ${label}`}>
	{#each [{ p: before, tag: 'Before' }, { p: after, tag: 'After' }] as x (x.tag)}
		<li>
			<a
				href={x.p.url}
				target="_blank"
				rel="noopener"
				data-pswp-width={x.p.width}
				data-pswp-height={x.p.height}
				aria-label={`${x.tag}: open large`}
				class="group bg-muted relative block aspect-[4/3] cursor-zoom-in overflow-hidden rounded-lg border"
			>
				<img src={x.p.thumb_url} srcset={cropSrcset(x.p)} sizes="auto, (min-width: 30rem) 14rem, 50vw" alt={`${label}, ${x.tag.toLowerCase()}`} loading="lazy" class="size-full object-cover transition-transform duration-300 group-hover:scale-105" />
				<span class="absolute top-1.5 left-1.5 rounded-md px-2 py-0.5 text-xs font-semibold text-white {x.tag === 'After' ? 'bg-green-700/90' : 'bg-black/65'}">{x.tag}</span>
			</a>
		</li>
	{/each}
</ul>
