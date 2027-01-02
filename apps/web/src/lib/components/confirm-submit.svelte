<!--
  A submit button that asks first, with the shadcn AlertDialog (never the
  browser's confirm()). Clicking opens the dialog; confirming submits the
  button's form, including the button's own name/value, so it works with
  use:enhance and with bulk forms that use `form="..."`.
  Without JavaScript the button simply submits.
-->
<script lang="ts">
	import type { Component, Snippet } from 'svelte';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button, type ButtonVariant } from '#lib/components/ui/button/index.js';

	let {
		title,
		description,
		confirmLabel,
		confirmIcon,
		cancelLabel = 'Cancel',
		destructive = false,
		variant = 'outline',
		class: className = '',
		name,
		value,
		form,
		disabled = false,
		children
	}: {
		title: string;
		description: string;
		confirmLabel: string;
		confirmIcon?: Component<{ class?: string; 'aria-hidden'?: 'true' }>;
		cancelLabel?: string;
		destructive?: boolean;
		variant?: ButtonVariant;
		class?: string;
		name?: string;
		value?: string;
		/** id of the form, when the button sits outside it */
		form?: string;
		disabled?: boolean;
		children: Snippet;
	} = $props();

	let open = $state(false);
	let trigger: HTMLButtonElement | null = $state(null);

	function ask(e: MouseEvent) {
		e.preventDefault();
		// What is missing in the form is said before asking, not after.
		if (trigger?.form && !trigger.form.reportValidity()) return;
		open = true;
	}

	function confirmed() {
		open = false;
		const button = trigger;
		button?.form?.requestSubmit(button);
	}
</script>

<Button bind:ref={trigger} type="submit" {name} {value} {form} {variant} {disabled} class={className} onclick={ask}>
	{@render children()}
</Button>

<AlertDialog.Root bind:open>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">{title}</AlertDialog.Title>
			<AlertDialog.Description class="text-base">{description}</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">{cancelLabel}</AlertDialog.Cancel>
			<AlertDialog.Action
				variant={destructive ? 'destructive' : 'default'}
				class="h-11 text-base"
				onclick={confirmed}
			>
				{#if confirmIcon}{@const ConfirmIcon = confirmIcon}<ConfirmIcon class="size-5" aria-hidden="true" />{/if}
				{confirmLabel}
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
