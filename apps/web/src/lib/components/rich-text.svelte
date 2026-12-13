<!--
  Text as written in notes and logbook entries: line breaks kept, web
  addresses as links, #hashtags as links to their page, ```code blocks```
  and `inline code` in a monospace
  font (for sketches, pin maps, serial output). Never HTML.
-->
<script lang="ts">
	import { richText } from '#lib/richtext.js';
	let { text }: { text: string } = $props();
	const blocks = $derived(richText(text));
</script>

{#each blocks as b, i (i)}
	{#if b.kind === 'code'}
		<pre class="bg-muted my-2 max-w-full overflow-x-auto rounded-md border p-3 text-sm leading-relaxed"><code class="font-mono">{b.code}</code></pre>
	{:else}
		<span class="whitespace-pre-line">{#each b.pieces as p, j (j)}{#if p.code}<code class="bg-muted rounded px-1 py-0.5 font-mono text-[0.9em]">{p.text}</code>{:else if p.href}<a href={p.href} target="_blank" rel="noopener noreferrer nofollow ugc" class="break-all underline">{p.text}</a>{:else if p.tag}<a href={`/tags/${encodeURIComponent(p.tag)}`} class="text-primary font-medium no-underline hover:underline">{p.text}</a>{:else}{p.text}{/if}{/each}</span>
	{/if}
{/each}
