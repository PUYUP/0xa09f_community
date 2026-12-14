<!--
  Text as written in notes and logbook entries: supports Quill rich HTML
  (sanitized) as well as plain text / Markdown (headings, lists, quotes,
  ```code blocks```, `inline code`, **bold**, *italic*, links, #hashtags).
-->
<script lang="ts">
	import { isRichHtml, richText, sanitizeRichHtml, type Inline } from '#lib/richtext.js';
	let { text }: { text: string } = $props();
	const html = $derived(isRichHtml(text) ? sanitizeRichHtml(text) : '');
	const blocks = $derived(html ? [] : richText(text));
</script>

{#snippet inlines(pieces: Inline[])}
	{#each pieces as p, j (j)}{#if p.code}<code class="bg-muted rounded px-1 py-0.5 font-mono text-[0.9em]">{p.text}</code>{:else if p.href}<a href={p.href} target="_blank" rel="noopener noreferrer nofollow ugc" class="break-all underline">{p.text}</a>{:else if p.tag}<a href={`/tags/${encodeURIComponent(p.tag)}`} class="text-primary font-medium no-underline hover:underline">{p.text}</a>{:else if p.bold}<strong class="font-semibold">{p.text}</strong>{:else if p.italic}<em class="italic">{p.text}</em>{:else}{p.text}{/if}{/each}
{/snippet}

{#if html}
	<div class="quill-content space-y-2 [&_b]:font-semibold [&_blockquote]:border-l-2 [&_blockquote]:border-border [&_blockquote]:pl-3 [&_blockquote]:text-muted-foreground [&_code]:rounded [&_code]:bg-muted [&_code]:px-1 [&_code]:py-0.5 [&_code]:font-mono [&_code]:text-[0.9em] [&_em]:italic [&_h1]:text-xl [&_h1]:font-semibold [&_h2]:text-lg [&_h2]:font-semibold [&_h3]:text-base [&_h3]:font-semibold [&_i]:italic [&_li]:my-0.5 [&_ol]:list-decimal [&_ol]:pl-6 [&_p]:leading-relaxed [&_pre]:my-2 [&_pre]:overflow-x-auto [&_pre]:rounded-md [&_pre]:border [&_pre]:bg-muted [&_pre]:p-3 [&_pre]:font-mono [&_pre]:text-sm [&_strong]:font-semibold [&_u]:underline [&_u]:underline-offset-2 [&_ul]:list-disc [&_ul]:pl-6">
		<!-- eslint-disable-next-line svelte/no-at-html-tags -->
		{@html html}
	</div>
{:else}
	<div class="space-y-1.5">
		{#each blocks as b, i (i)}
			{#if b.kind === 'code'}
				<pre class="bg-muted my-2 max-w-full overflow-x-auto rounded-md border p-3 text-sm leading-relaxed"><code class="font-mono">{b.code}</code></pre>
			{:else if b.kind === 'heading'}
				{#if b.level === 1}
					<h1 class="text-xl font-semibold">{@render inlines(b.pieces)}</h1>
				{:else if b.level === 2}
					<h2 class="text-lg font-semibold">{@render inlines(b.pieces)}</h2>
				{:else}
					<h3 class="text-base font-semibold">{@render inlines(b.pieces)}</h3>
				{/if}
			{:else if b.kind === 'quote'}
				<blockquote class="border-border text-muted-foreground border-l-2 pl-3 whitespace-pre-line">{@render inlines(b.pieces)}</blockquote>
			{:else if b.kind === 'list'}
				{#if b.ordered}
					<ol class="list-decimal space-y-0.5 pl-6">
						{#each b.items as item, k (k)}<li>{@render inlines(item)}</li>{/each}
					</ol>
				{:else}
					<ul class="list-disc space-y-0.5 pl-6">
						{#each b.items as item, k (k)}<li>{@render inlines(item)}</li>{/each}
					</ul>
				{/if}
			{:else}
				<p class="whitespace-pre-line leading-relaxed">{@render inlines(b.pieces)}</p>
			{/if}
		{/each}
	</div>
{/if}
