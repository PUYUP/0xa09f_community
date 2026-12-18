<!--
  A YouTube video as its picture with a Play button; YouTube's player loads
  only when someone presses Play (from youtube-nocookie.com, so no tracking
  cookies before that). Without JavaScript the picture links to YouTube.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import type { YouTubeVideo } from '#lib/youtube.js';

	let { video }: { video: YouTubeVideo } = $props();
	let playing = $state(false);
	const src = $derived(
		`https://www.youtube-nocookie.com/embed/${video.id}?autoplay=1&rel=0${video.start ? `&start=${video.start}` : ''}`
	);
</script>

<div class="bg-muted relative mt-2 aspect-video w-full max-w-xl overflow-hidden rounded-md border">
	{#if playing}
		<iframe
			class="absolute inset-0 size-full"
			{src}
			title="YouTube video"
			allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"
			referrerpolicy="strict-origin-when-cross-origin"
			allowfullscreen
		></iframe>
	{:else}
		<a
			href={video.url}
			target="_blank"
			rel="noopener noreferrer nofollow ugc"
			class="group absolute inset-0 block"
			onclick={(ev) => {
				if (ev.metaKey || ev.ctrlKey || ev.shiftKey || ev.button !== 0) return;
				ev.preventDefault();
				playing = true;
			}}
		>
			<img
				src={`https://i.ytimg.com/vi/${video.id}/hqdefault.jpg`}
				alt="YouTube video"
				loading="lazy"
				decoding="async"
				class="size-full object-cover"
			/>
			<span class="absolute inset-0 flex items-center justify-center bg-black/10 group-hover:bg-black/25">
				<span class="inline-flex items-center gap-2 rounded-full bg-red-600 px-4 py-2 text-sm font-semibold text-white shadow-lg group-hover:bg-red-700">
					<Icon.Play class="size-4 fill-current" aria-hidden="true" />Play video
				</span>
			</span>
		</a>
	{/if}
</div>
