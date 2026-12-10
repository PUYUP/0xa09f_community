<!--
  Two-step email flow shared by /login and /signup:
    1. enter email  -> a code is emailed
    2. enter code   -> logged in
  Works without JavaScript (plain form posts); `use:enhance` makes it smoother.
-->
<script lang="ts">
	import { onMount } from 'svelte';
	import { enhance } from '$app/forms';
	import { GOOGLE_CLIENT_ID } from '$app/env/public';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { Separator } from '#lib/components/ui/separator/index.js';
	import * as Card from '#lib/components/ui/card/index.js';

	type FormState = { step?: 'email' | 'code'; email?: string; error?: string } | null | undefined;

	let { mode, form }: { mode: 'login' | 'signup'; form: FormState } = $props();

	const COPY = {
		login: {
			title: 'Log in to a09f',
			lead: 'Enter your email and we will send you a login code. No password needed.',
			send: 'Send login code',
			sent: 'If an account exists, we sent a login code to',
			verify: 'Log in',
			other: { text: 'New to a09f?', href: '/signup', label: 'Create an account' }
		},
		signup: {
			title: 'Join a09f',
			lead: 'All you need is an email. We will send a code to confirm it is yours.',
			send: 'Send verification code',
			sent: 'We sent a verification code to',
			verify: 'Verify & get started',
			other: { text: 'Already have an account?', href: '/login', label: 'Log in' }
		}
	};
	const copy = $derived(COPY[mode]);

	let pending = $state(false);
	const step = $derived(form?.step ?? 'email');

	const submit = () => {
		pending = true;
		return async ({ update }: { update: () => Promise<void> }) => {
			await update();
			pending = false;
		};
	};

	// --- Google Identity Services (rendered only when a client ID is set) ---
	let googleForm: HTMLFormElement | undefined = $state();
	let googleCredential: HTMLInputElement | undefined = $state();
	let googleButton: HTMLDivElement | undefined = $state();

	onMount(() => {
		if (!GOOGLE_CLIENT_ID || !googleButton) return;
		const render = () => {
			const gsi = (window as any).google?.accounts?.id;
			if (!gsi || !googleButton) return;
			gsi.initialize({
				client_id: GOOGLE_CLIENT_ID,
				ux_mode: 'popup',
				callback: (r: { credential: string }) => {
					if (!googleCredential || !googleForm) return;
					googleCredential.value = r.credential;
					googleForm.requestSubmit();
				}
			});
			gsi.renderButton(googleButton, { size: 'large', text: 'continue_with', locale: 'en', width: 320 });
		};
		if ((window as any).google?.accounts?.id) return render();
		const s = document.createElement('script');
		s.src = 'https://accounts.google.com/gsi/client';
		s.async = true;
		s.onload = render;
		document.head.appendChild(s);
	});
</script>

<Card.Root class="mx-auto w-full max-w-md">
	<Card.Header>
		<Card.Title class="text-2xl">{copy.title}</Card.Title>
		<Card.Description class="text-base">
			{#if step === 'code'}
				{copy.sent} <strong class="text-foreground">{form?.email}</strong>. Check your spam folder too.
			{:else}
				{copy.lead}
			{/if}
		</Card.Description>
	</Card.Header>

	<Card.Content class="space-y-5">
		{#if form?.error}
			<Alert variant="destructive">
				<AlertDescription>{form.error}</AlertDescription>
			</Alert>
		{/if}

		{#if step === 'email'}
			<form method="POST" action="?/send" use:enhance={submit} class="space-y-4">
				<div class="space-y-2">
					<Label for="email" class="text-base">Email</Label>
					<Input
						id="email"
						name="email"
						type="email"
						autocomplete="email"
						inputmode="email"
						required
						value={form?.email ?? ''}
						class="h-12 text-lg"
					/>
				</div>
				<Button type="submit" size="lg" class="h-12 w-full text-base" disabled={pending}>
					{pending ? 'Sending…' : copy.send}
				</Button>
			</form>

			{#if GOOGLE_CLIENT_ID}
				<div class="flex items-center gap-3">
					<Separator class="flex-1" /><span class="text-muted-foreground text-sm">or</span><Separator class="flex-1" />
				</div>
				<form method="POST" action="?/google" bind:this={googleForm} use:enhance={submit}>
					<input type="hidden" name="credential" bind:this={googleCredential} />
				</form>
				<div class="flex justify-center" bind:this={googleButton}></div>
			{/if}
		{:else}
			<form method="POST" action="?/verify" use:enhance={submit} class="space-y-4">
				<input type="hidden" name="email" value={form?.email ?? ''} />
				<div class="space-y-2">
					<Label for="code" class="text-base">Code from your email</Label>
					<Input
						id="code"
						name="code"
						autocomplete="one-time-code"
						autocapitalize="characters"
						spellcheck="false"
						required
						class="h-14 text-center font-mono text-2xl tracking-[0.3em] uppercase"
					/>
				</div>
				<Button type="submit" size="lg" class="h-12 w-full text-base" disabled={pending}>
					{pending ? 'Checking…' : copy.verify}
				</Button>
			</form>
			<form method="POST" action="?/restart" use:enhance={submit}>
				<Button type="submit" variant="link" class="px-0 text-base">Use a different email / resend code</Button>
			</form>
		{/if}
	</Card.Content>

	<Card.Footer class="text-muted-foreground text-base">
		{copy.other.text}&nbsp;<a class="text-foreground font-medium underline" href={copy.other.href}>{copy.other.label}</a>
	</Card.Footer>
</Card.Root>
