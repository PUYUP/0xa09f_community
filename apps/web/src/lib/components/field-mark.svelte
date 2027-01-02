<!--
  Which field something is for: Electronics, Vehicles or both. On every tool
  and part, and wherever things of both fields are listed together.
-->
<script lang="ts">
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { fieldOf } from '#lib/fields.js';

	let { field }: { field: string | undefined } = $props();
	const f = $derived(fieldOf(field));
</script>

<Badge variant="outline" title={`For ${f.label.toLowerCase()}`}><f.icon class="size-3.5" aria-hidden="true" />{f.label}</Badge>
