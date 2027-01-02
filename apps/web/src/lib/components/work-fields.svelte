<!-- What a workshop works on: electronics, vehicles or both (checkboxes; at least one). -->
<script lang="ts">
	import { WORK_FIELDS } from '#lib/fields.js';

	let { chosen = ['electronics'], error = '' }: { chosen?: string[]; error?: string } = $props();
</script>

<fieldset id="fields" class="scroll-mt-24 space-y-2" aria-describedby="fields-hint">
	<legend class="mb-2 text-base font-medium">What do you work on? <span class="text-destructive" aria-hidden="true">*</span></legend>
	{#each WORK_FIELDS as f (f.value)}
		<label class="has-checked:border-primary flex cursor-pointer items-start gap-3 rounded-lg border p-3">
			<input type="checkbox" name="fields" value={f.value} checked={chosen.includes(f.value)} class="mt-1.5 size-4" />
			<span>
				<span class="flex items-center gap-1.5 text-base font-medium"><f.icon class="size-4" aria-hidden="true" />{f.label}</span>
				<span class="text-muted-foreground block text-sm">{f.hint}</span>
			</span>
		</label>
	{/each}
	{#if error}<p class="text-destructive text-sm" role="alert">{error}</p>{/if}
	<p id="fields-hint" class="text-muted-foreground text-sm">Everything in the workshop is marked with one of them, so the two never mix. With one chosen you are not asked each time.</p>
</fieldset>
