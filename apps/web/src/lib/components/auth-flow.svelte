<!--
  Email -> code flow, shared by /login/code and /signup:
    1. enter email  -> a code is emailed
    2. enter code   -> logged in (signup continues to /signup/password)
  Works without JavaScript (plain form posts); `use:enhance` makes it smoother.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { enhance } from '$app/forms';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import GoogleButton from '#lib/components/google-button.svelte';
	import { pendingSubmit } from '#lib/forms.svelte.js';

	type FormState = { step?: string; email?: string; error?: string } | null | undefined;

	let { mode, form }: { mode: 'code-login' | 'signup'; form: FormState } = $props();

	const COPY = {
		'code-login': {
			title: 'Log in with an email code',
			lead: 'Enter your email and we will send you a one-time login code.',
			send: 'Send login code',
			sent: 'If an account exists, we sent a login code to',
			verify: 'Log in',
			footer: [{ text: 'Remember your password?', href: '/login', label: 'Log in with password' }]
		},
		signup: {
			title: 'Join a09f',
			lead: 'Start with your email. We will send a code to confirm it is yours, then you choose a password.',
			send: 'Send verification code',
			sent: 'We sent a verification code to',
			verify: 'Verify email',
			footer: [{ text: 'Already have an account?', href: '/login', label: 'Log in' }]
		}
	};
	const copy = $derived(COPY[mode]);
	const step = $derived(form?.step === 'code' ? 'code' : 'email');
	const sending = pendingSubmit();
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
			<form method="POST" action="?/send" use:enhance={sending.submit} class="space-y-4">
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
				<Button type="submit" size="lg" class="h-12 w-full text-base" disabled={sending.pending}>
					<Icon.Email data-icon="inline-start" class="size-5" aria-hidden="true" />
					{sending.pending ? 'Sending…' : copy.send}
				</Button>
			</form>
			{#if mode === 'signup'}
				<GoogleButton />
				<p class="text-muted-foreground text-sm">
					By creating an account you agree to the <a class="underline" href="/terms" target="_blank">Terms</a>.
				</p>
			{/if}
		{:else}
			<form method="POST" action="?/verify" use:enhance={sending.submit} class="space-y-4">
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
				<Button type="submit" size="lg" class="h-12 w-full text-base" disabled={sending.pending}>
					{#if mode === 'signup'}<Icon.Accept data-icon="inline-start" class="size-5" aria-hidden="true" />{:else}<Icon.LogIn data-icon="inline-start" class="size-5" aria-hidden="true" />{/if}
					{sending.pending ? 'Checking…' : copy.verify}
				</Button>
			</form>
			<form method="POST" action="?/restart" use:enhance={sending.submit}>
				<Button type="submit" variant="link" class="px-0 text-base"><Icon.Retry data-icon="inline-start" class="size-5" aria-hidden="true" /> Use a different email / resend code</Button>
			</form>
		{/if}
	</Card.Content>

	<Card.Footer class="text-muted-foreground flex-col items-start gap-1 text-base">
		{#each copy.footer as link (link.href)}
			<p>{link.text}&nbsp;<a class="text-foreground font-medium underline" href={link.href}>{link.label}</a></p>
		{/each}
	</Card.Footer>
</Card.Root>
