<!-- The Following feed with nothing on it: nothing followed yet, or nothing happened there. -->
<script module lang="ts">
	export { FollowNothing };
	import EmptyState from '#lib/components/empty-state.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
</script>

{#snippet FollowNothing()}
	<EmptyState icon={Icon.Follow} title="Nothing from what you follow yet" text="Press Follow on a repair, a workshop, a device model or a person: what happens there shows up here.">
		<Button href="/workshops/discover" class="h-11 text-base"><Icon.Discover data-icon="inline-start" class="size-5" aria-hidden="true" /> Discover workshops</Button>
		<Button href="/following" variant="outline" class="h-11 text-base"><Icon.Following data-icon="inline-start" class="size-5" aria-hidden="true" /> All you follow</Button>
	</EmptyState>
{/snippet}
