<!--
  Text this device kept that the server does not have, while the server has
  another version (written on another device): use it instead, or remove it
  (asks first).
-->
<script lang="ts">
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import RichText from '#lib/components/rich-text.svelte';
	import * as Icon from '#lib/icons.js';
	import { timeAgo } from '#lib/format.js';

	let { text, at, onuse, onremove }: { text: string; at: number; onuse: () => void; onremove: () => void } = $props();
	let using = $state(false);
	let removing = $state(false);
</script>

<div class="bg-background space-y-2 rounded-lg border p-3" role="status">
	<p class="flex items-start gap-1.5 text-sm font-medium"><Icon.Offline class="mt-0.5 size-4 shrink-0" aria-hidden="true" /> This device has another version of this text, never saved. Written {timeAgo(new Date(at).toISOString())}.</p>
	<div class="text-muted-foreground max-h-40 overflow-y-auto text-sm"><RichText {text} /></div>
	<div class="flex flex-wrap gap-2">
		<Button type="button" variant="outline" class="h-9 px-3 text-sm" onclick={() => (using = true)}><Icon.Refresh data-icon="inline-start" class="size-4" aria-hidden="true" /> Use this version</Button>
		<Button type="button" variant="ghost" class="text-destructive h-9 px-3 text-sm" onclick={() => (removing = true)}><Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> Remove it</Button>
	</div>
</div>

<AlertDialog.Root bind:open={using}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Use the version on this device?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">It takes the place of the text you see now.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action class="h-11 text-base" onclick={onuse}><Icon.Refresh class="size-5" aria-hidden="true" />Use it</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>

<AlertDialog.Root bind:open={removing}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Remove the version on this device?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">It is on this device only. This cannot be undone.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={onremove}><Icon.Delete class="size-5" aria-hidden="true" />Remove</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
