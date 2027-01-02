<!--
  The part of the item form with the numbers that say which vehicle it is:
  plate, VIN, engine number. Only the workshop's people see them, so they are
  asked apart from what everyone sees.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { identityFields, type VehicleIdentity, type VehicleType } from '#lib/vehicle/types.js';

	let { type, value }: { type: VehicleType | ''; /** as typed after a refusal, or as saved */ value: Partial<VehicleIdentity> | undefined } = $props();
	const EXAMPLES: Record<string, string> = { plate: 'B 1234 XY', vin: 'WBAAB31090AB12345', other: "Key numbers, the radio's code" };
</script>

<fieldset id="identity" class="bg-muted/40 scroll-mt-24 space-y-4 rounded-lg border p-4">
	<legend class="sr-only">Plate and numbers</legend>
	<div class="space-y-1">
		<p class="flex items-center gap-2 text-base font-semibold" aria-hidden="true"><Icon.Identity class="size-5" />Plate and numbers</p>
		<p class="text-muted-foreground flex items-start gap-1.5 text-sm"><Icon.Private class="mt-0.5 size-4 shrink-0" aria-hidden="true" />Only people in this workshop can see this. Visitors never do. Cover the plate in photos too.</p>
	</div>
	<div class="grid gap-4 sm:grid-cols-2">
		{#each identityFields(type) as f (f.key)}
			<div class="space-y-2 {f.key === 'other' ? 'sm:col-span-2' : ''}">
				<Label for={`identity-${f.key}`} class="text-base" optional>{f.label}</Label>
				{#if f.key === 'other'}
					<Textarea id="identity-other" name="other_numbers" rows={2} maxlength={f.max} autocomplete="off" value={value?.other ?? ''} placeholder={EXAMPLES.other} class="bg-background text-base" />
				{:else}
					<Input id={`identity-${f.key}`} name={f.key} maxlength={f.max} autocomplete="off" autocapitalize="characters" spellcheck={false} value={value?.[f.key] ?? ''} placeholder={EXAMPLES[f.key]} class="bg-background h-11 font-mono text-base" />
				{/if}
			</div>
		{/each}
	</div>
</fieldset>
