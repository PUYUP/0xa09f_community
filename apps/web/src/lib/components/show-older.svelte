<!--
  "Show older …": a link to the next page (works without JavaScript); with
  it, the page is added in place (onclick) and the link says it is loading.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	let { href, label, loading = false, error = '', onclick }: { href: string; label: string; loading?: boolean; error?: string; onclick: (e: MouseEvent) => void } = $props();
</script>

{#if error}<p class="text-destructive text-sm" role="alert">{error}</p>{/if}
<a
	{href}
	{onclick}
	data-sveltekit-reset="false"
	aria-busy={loading}
	class="hover:bg-muted inline-flex h-11 items-center gap-2 rounded-md border px-4 text-base font-medium {loading ? 'pointer-events-none opacity-60' : ''}"
>
	<Icon.Expand class="size-5" aria-hidden="true" />{loading ? 'Loading…' : label}
</a>
