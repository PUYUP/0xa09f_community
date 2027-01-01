<!--
  The tools picked for a logbook entry (see <ToolsPicker>): one per line with
  Remove (asks first). Sends tool_id fields.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import type { PickedTool } from '#lib/components/tools-picker.svelte';

	let { picked = $bindable([]), label = 'Tools used', removal = 'It is taken off this entry; nothing has been saved yet.' }: { picked: PickedTool[]; label?: string; /** what removing one does */ removal?: string } = $props();

	// Removing a picked tool asks first, like every removal.
	let removing = $state<PickedTool | null>(null);
	function remove() {
		if (removing) picked = picked.filter((t) => t.id !== removing!.id);
		removing = null;
	}
</script>

{#if picked.length}
	<ul class="divide-y rounded-lg border" aria-label={label}>
		{#each picked as t (t.id)}
			<li class="flex items-center justify-between gap-3 px-3 py-2">
				<input type="hidden" name="tool_id" value={t.id} />
				<span class="flex min-w-0 items-center gap-2 text-base font-medium"><Icon.Tool class="text-muted-foreground size-4 shrink-0" aria-hidden="true" /><span class="break-words">{t.name}</span></span>
				<Button type="button" variant="ghost" class="text-destructive -mr-2 h-8 shrink-0 px-2 text-sm" onclick={() => (removing = t)}>
					<Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> Remove
				</Button>
			</li>
		{/each}
	</ul>
{/if}

<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Remove {removing?.name}?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">{removal}</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={remove}><Icon.Delete class="size-5" aria-hidden="true" />Remove</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
