<!--
  Under files being uploaded: said while there is no connection. They go on
  by themselves when it is back, as long as the page stays open.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	let { files }: { files: { waiting?: boolean; error?: string }[] } = $props();
	const waiting = $derived(files.filter((f) => f.waiting && !f.error).length);
</script>

<div role="status">
	{#if waiting}
		<p class="text-muted-foreground flex items-start gap-1.5 text-sm">
			<Icon.Offline class="mt-0.5 size-4 shrink-0" aria-hidden="true" /> Waiting for a connection. Keep this page open: {waiting === 1 ? 'the file goes' : 'the files go'} on by {waiting === 1 ? 'itself' : 'themselves'}.
		</p>
	{/if}
</div>
