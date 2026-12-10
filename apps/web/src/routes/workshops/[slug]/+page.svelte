<script lang="ts">
	import * as Card from '#lib/components/ui/card/index.js';
	import LeaveWorkshop from '#lib/components/leave-workshop.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
</script>

<svelte:head><title>{w.name} · a09f</title></svelte:head>

<div class="space-y-6">
	{#if w.description}
		<p class="max-w-3xl text-lg whitespace-pre-line">{w.description}</p>
	{:else}
		<p class="text-muted-foreground text-lg italic">
			No description provided{#if w.permissions.includes('edit_settings')}.
				<a class="not-italic underline" href={`/workshops/${w.slug}/settings`}>Add one in Settings</a>{/if}
		</p>
	{/if}

	<Card.Root class="border-dashed">
		<Card.Header>
			<Card.Title class="text-xl">Equipment, parts and log books</Card.Title>
			<Card.Description class="text-base">
				{#if w.permissions.includes('edit_content')}
					Coming next: add the devices you are repairing, your tools and your parts stock here.
				{:else}
					This workshop's equipment and log books will appear here.
				{/if}
			</Card.Description>
		</Card.Header>
	</Card.Root>

	<LeaveWorkshop workshop={w} />
</div>
