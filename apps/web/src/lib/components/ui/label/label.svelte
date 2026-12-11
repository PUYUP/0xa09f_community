<script lang="ts">
	import { Label as LabelPrimitive } from "bits-ui";
	import { cn } from "#lib/utils.js";

	// a09f: `required` adds a red asterisk (explained by <RequiredNote /> at the
	// top of the form; the input's own `required` tells screen readers), and
	// `optional` adds a muted "(optional)". Fields that always hold a value
	// (choices, prefilled numbers) get neither.
	let {
		ref = $bindable(null),
		class: className,
		required = false,
		optional = false,
		children,
		...restProps
	}: LabelPrimitive.RootProps & { required?: boolean; optional?: boolean } = $props();
</script>

<LabelPrimitive.Root
	bind:ref
	data-slot="label"
	class={cn(
		"gap-2 text-sm leading-none font-medium group-data-[disabled=true]:opacity-50 peer-disabled:opacity-50 flex items-center select-none group-data-[disabled=true]:pointer-events-none peer-disabled:cursor-not-allowed",
		className
	)}
	{...restProps}
>
	{@render children?.()}{#if required}<span class="text-destructive -ml-1.5 font-semibold" aria-hidden="true">*</span>{/if}{#if optional}{' '}<span class="text-muted-foreground font-normal">(optional)</span>{/if}
</LabelPrimitive.Root>
