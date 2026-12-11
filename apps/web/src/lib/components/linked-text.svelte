<!-- Text with its web addresses as links (new tab, nofollow); never HTML. -->
<script lang="ts">
	import { linkify } from '#lib/linkify.js';
	let { text }: { text: string } = $props();
	const pieces = $derived(linkify(text));
</script>

{#each pieces as p, i (i)}{#if p.href}<a href={p.href} target="_blank" rel="noopener noreferrer nofollow ugc" class="break-all underline">{p.text}</a>{:else}{p.text}{/if}{/each}
