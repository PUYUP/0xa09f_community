<!-- A search result's snippet: the matched words (between ⟦ and ⟧) in bold. -->
<script lang="ts">
	import { plainText } from '#lib/richtext.js';

	let { text, class: cls = '' }: { text: string; class?: string } = $props();

	// plainText trims: keep the spaces around each piece, or words run together.
	const words = (s: string) => (/^\s/.test(s) ? ' ' : '') + plainText(s) + (/\s$/.test(s) && s.trim() ? ' ' : '');
	const parts = $derived(
		text
			.split(/(⟦[^⟧]*⟧)/)
			.filter(Boolean)
			.map((p) => (p.startsWith('⟦') ? { hit: true, t: plainText(p.slice(1, -1)) } : { hit: false, t: words(p) }))
	);
</script>

<p class="text-muted-foreground line-clamp-3 text-base break-words {cls}">
	{#each parts as p, i (i)}{#if p.hit}<mark class="text-foreground bg-yellow-200/60 rounded-sm px-0.5 font-semibold dark:bg-yellow-500/30">{p.t}</mark>{:else}{p.t}{/if}{/each}
</p>
