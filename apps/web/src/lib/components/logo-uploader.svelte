<!-- Settings > Logo: a workshop's logo, or its initials without one. -->
<script lang="ts">
	import SquareImageUploader from '#lib/components/square-image-uploader.svelte';
	import WorkshopLogo from '#lib/components/workshop-logo.svelte';
	import type { Workshop } from '#lib/server/api.js';

	let { workshop: w }: { workshop: Workshop } = $props();
</script>

<SquareImageUploader
	endpoint={`/w/${w.slug}/logo`}
	hasImage={!!w.logo_url}
	noun="logo"
	current="Your workshop's logo."
	empty="No logo yet: the initials are shown instead."
	removeAction="?/removeLogo"
	removeDescription={`${w.name} will show its initials instead. You can upload a logo again at any time.`}
>
	{#snippet preview(src)}
		<WorkshopLogo workshop={w} size="lg" {src} />
	{/snippet}
</SquareImageUploader>
