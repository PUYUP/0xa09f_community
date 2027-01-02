<!--
  Labels of 63.5 × 38.1 mm, on A4 sheets of 3 × 7 (Avery L7160 and the like)
  or one to a page, for label printers. On screen a preview that wraps
  (nothing scrolls sideways); on paper the exact layout. The paper's size is
  put in the document's head and taken out again: a page rule in a stylesheet
  would stay for every page opened after this one (and a named one prints an
  empty page before and after).
-->
<script lang="ts" module>
	export const PER_SHEET = 21;
</script>

<script lang="ts" generics="T">
	import type { Snippet } from 'svelte';

	let { labels, single = false, skip = 0, label }: { labels: T[]; /** one to a page */ single?: boolean; /** places at the start of the first sheet that are used already */ skip?: number; label: Snippet<[T]> } = $props();
	// Put together from pieces: a style element written out here would end this file's own.
	const paper = $derived(`<${'style'}>@page { size: ${single ? '63.5mm 38.1mm' : 'A4'}; margin: 0; }</${'style'}>`);
	const gap = $derived(single ? 0 : Math.min(Math.max(0, Math.trunc(skip) || 0), PER_SHEET - 1));
	const cells = $derived<(T | null)[]>([...Array.from({ length: gap }, () => null), ...labels]);
	const sheets = $derived(single ? [] : Array.from({ length: Math.ceil(cells.length / PER_SHEET) }, (_, i) => cells.slice(i * PER_SHEET, (i + 1) * PER_SHEET)));
</script>

<svelte:head>
	<!-- eslint-disable-next-line svelte/no-at-html-tags -- our own rule, one of two sizes -->
	{@html paper}
</svelte:head>

{#if single}
	<div class="roll">
		{#each labels as l, i (i)}<div class="cell">{@render label(l)}</div>{/each}
	</div>
{:else}
	{#each sheets as sheet, i (i)}
		<div class="sheet">
			{#each sheet as l, j (j)}<div class={['cell', l === null && 'used']}>{#if l !== null}{@render label(l)}{/if}</div>{/each}
		</div>
	{/each}
{/if}

<style>
	/* Screen: a wrapping preview. */
	.sheet,
	.roll {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		margin-top: 1rem;
	}
	.cell {
		outline: 1px dashed var(--border);
	}
	.used {
		width: 63.5mm;
		height: 38.1mm;
		background: repeating-linear-gradient(45deg, transparent 0 6px, var(--border) 6px 7px);
	}
	/* Paper: A4, 3 × 7 labels, Avery L7160 margins and pitch. */
	@media print {
		.sheet {
			display: grid;
			grid-template-columns: repeat(3, 63.5mm);
			grid-auto-rows: 38.1mm;
			gap: 0 2.54mm;
			margin: 0;
			padding: 15.15mm 7.25mm 0;
			width: 210mm;
			height: 297mm;
			box-sizing: border-box;
			break-after: page;
		}
		.sheet:last-child {
			break-after: auto;
		}
		.roll {
			display: block;
			margin: 0;
		}
		.roll .cell {
			width: 63.5mm;
			height: 38.1mm;
			break-after: page;
		}
		.roll .cell:last-child {
			break-after: auto;
		}
		.cell {
			outline: none;
		}
		.used {
			background: none;
		}
	}
</style>
