<!--
  A workshop's handle, its address a09f.com/w/<handle>: the box (with the
  address in front), a live check as it is typed (free, taken, not allowed),
  and when creating, a handle made from the name until the person types one
  themselves. Sends `slug`. Without JavaScript the server checks it on save.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { Label } from '#lib/components/ui/label/index.js';

	let {
		value = $bindable(''),
		name = '',
		workshop = '',
		disabled = false,
		note = ''
	}: {
		value?: string;
		/** creating: the workshop's name, to suggest a handle from */
		name?: string;
		/** editing: the workshop's current handle (its own is not "taken") */
		workshop?: string;
		disabled?: boolean;
		/** a line under the box (e.g. when it may change again) */
		note?: string;
	} = $props();

	let touched = $state(false); // typed by the person: stop suggesting
	let status = $state<'idle' | 'checking' | 'ok' | 'bad'>('idle');
	let message = $state('');
	let timer: ReturnType<typeof setTimeout> | undefined;
	let latest = 0;

	// Lowercase letters, digits and single hyphens, as it is typed.
	const tidy = (s: string) => s.toLowerCase().replace(/[^a-z0-9-]+/g, '-').replace(/-{2,}/g, '-').replace(/^-/, '').slice(0, 30);

	async function check() {
		const h = value.replace(/-$/, '');
		if (!h || (workshop && h === workshop)) {
			status = 'idle';
			return;
		}
		const mine = ++latest;
		status = 'checking';
		try {
			const res = await fetch(`/workshops/handles?h=${encodeURIComponent(h)}${workshop ? `&workshop=${encodeURIComponent(workshop)}` : ''}`);
			const data = (await res.json()) as { available?: boolean; message?: string };
			if (mine !== latest) return;
			status = data.available ? 'ok' : 'bad';
			message = data.message ?? '';
		} catch {
			if (mine === latest) status = 'idle';
		}
	}
	function later(ms = 350) {
		clearTimeout(timer);
		timer = setTimeout(check, ms);
	}
	function typed(e: Event) {
		touched = true;
		const el = e.currentTarget as HTMLInputElement;
		value = tidy(el.value);
		el.value = value;
		later();
	}

	// Creating: follow the name until the handle is typed by hand.
	let lastName = '';
	$effect(() => {
		if (workshop || touched || name.trim() === lastName) return;
		lastName = name.trim();
		const n = lastName;
		clearTimeout(timer);
		timer = setTimeout(async () => {
			if (!n) {
				value = '';
				status = 'idle';
				return;
			}
			try {
				const res = await fetch(`/workshops/handles?name=${encodeURIComponent(n)}`);
				const data = (await res.json()) as { handle?: string };
				if (!touched && data.handle) {
					value = data.handle;
					status = 'ok';
					message = '';
				}
			} catch {
				/* the server makes one on save */
			}
		}, 400);
	});
</script>

<div class="space-y-1.5">
	<Label for="slug" class="text-base" optional={!workshop}>Handle</Label>
	<div class="border-input focus-within:ring-ring/50 flex h-12 items-center overflow-hidden rounded-md border focus-within:ring-3 {disabled ? 'bg-muted opacity-70' : 'bg-background'}">
		<span class="text-muted-foreground bg-muted/60 flex h-full shrink-0 items-center border-r px-3 text-base select-none">a09f.com/w/</span>
		<input
			id="slug"
			name="slug"
			{value}
			oninput={typed}
			onblur={() => {
				value = value.replace(/-$/, '');
				later(0);
			}}
			{disabled}
			maxlength="30"
			autocomplete="off"
			autocapitalize="none"
			spellcheck="false"
			aria-describedby="slug-help"
			class="h-full min-w-0 flex-1 bg-transparent px-3 text-lg outline-none"
		/>
		{#if status === 'checking'}
			<Icon.Retry class="text-muted-foreground mr-3 size-5 shrink-0 animate-spin" aria-hidden="true" />
		{:else if status === 'ok'}
			<Icon.Selected class="mr-3 size-5 shrink-0 text-green-700 dark:text-green-400" aria-hidden="true" />
		{/if}
	</div>
	<p id="slug-help" class="text-sm {status === 'bad' ? 'text-destructive' : 'text-muted-foreground'}" aria-live="polite">
		{#if status === 'bad'}{message}{:else if status === 'ok' && value}a09f.com/w/{value} is free.{:else}3 to 30 characters: lowercase letters, numbers and hyphens.{/if}
	</p>
	{#if note}<p class="text-muted-foreground text-sm">{note}</p>{/if}
</div>
