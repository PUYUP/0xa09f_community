<!-- Electronics or vehicles: their brands and models are two lists. -->
<script lang="ts">
	import { WORK_FIELDS } from '#lib/fields.js';
	import { modelsHref } from '#lib/models.js';

	let { field }: { field: string } = $props();
</script>

<nav class="tabs-row" aria-label="Which models">
	{#each WORK_FIELDS as f (f.value)}
		<a
			href={modelsHref(f.value)}
			aria-current={field === f.value ? 'page' : undefined}
			class="inline-flex flex-1 items-center justify-center gap-2 border-b-2 px-4 py-3 text-base font-medium sm:flex-none {field === f.value
				? 'border-primary text-foreground'
				: 'text-muted-foreground hover:text-foreground border-transparent'}"
		>
			<f.icon class="size-5" aria-hidden="true" />{f.label}
		</a>
	{/each}
</nav>
