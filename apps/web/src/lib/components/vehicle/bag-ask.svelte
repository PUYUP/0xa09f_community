<!--
  The two things to say about one bag or several before they change: why it
  stays off (at the end nobody remembers), or where it is kept now.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';

	let {
		ask = $bindable(null),
		ids,
		places = [],
		error = '',
		at = '',
		ondone
	}: {
		/** which question is open */
		ask: 'left_off' | 'move' | null;
		ids: number[];
		places?: string[];
		error?: string;
		/** put before the action's name in its address ("tab=bags&") */
		at?: string;
		ondone?: () => void;
	} = $props();
	const what = $derived(ids.length === 1 ? 'this bag' : `${ids.length} bags`);

	type Sent = { result: { type: string }; update: (o?: { reset?: boolean }) => Promise<void> };
	const send = () => async ({ result, update }: Sent) => {
		await update({ reset: false });
		if (result.type !== 'success') return;
		ask = null;
		ondone?.();
	};
</script>

<Dialog.Root open={ask !== null} onOpenChange={(o) => !o && (ask = null)}>
	<Dialog.Content showCloseButton={false} class="p-4 sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title class="text-xl">{ask === 'move' ? `Where is ${what} kept now?` : 'Why does it stay off?'}</Dialog.Title>
			<Dialog.Description class="text-base">{ask === 'move' ? 'Its place is changed on the list. The label stays the same.' : `So that what is left over at the end has an explanation. For ${what}.`}</Dialog.Description>
		</Dialog.Header>
		<form method="POST" action={ask === 'move' ? `?${at}/moveBags` : `?${at}/setBags`} use:enhance={send} class="space-y-4">
			<input type="hidden" name="bag_id" value={ids.join(',')} />
			{#if error}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}
			{#if ask === 'move'}
				<div class="space-y-1.5">
					<Label for="ask-place" class="text-base" required>Kept in</Label>
					<Input id="ask-place" name="stored_at" required maxlength={120} list="ask-places" autocomplete="off" placeholder="Shelf B2, blue box" class="h-11 text-base" />
					<datalist id="ask-places">{#each places as p (p)}<option value={p}></option>{/each}</datalist>
				</div>
			{:else}
				<input type="hidden" name="state" value="left_off" />
				<div class="space-y-1.5">
					<Label for="ask-why" class="text-base" required>Why</Label>
					<Input id="ask-why" name="why" required maxlength={300} autocomplete="off" placeholder="Replaced by a new one" class="h-11 text-base" />
				</div>
			{/if}
			<Dialog.Footer>
				<Button type="button" variant="ghost" class="h-11 text-base" onclick={() => (ask = null)}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
				<Button type="submit" class="h-11 text-base"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
