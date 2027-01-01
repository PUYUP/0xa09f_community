<!-- The viewer's time zone with a form, so a day picked in it is that day there. -->
<script lang="ts">
	import { onMount } from 'svelte';
	let tz = $state('');
	onMount(() => (tz = Intl.DateTimeFormat().resolvedOptions().timeZone ?? ''));
</script>

<input type="hidden" name="tz" value={tz} />
