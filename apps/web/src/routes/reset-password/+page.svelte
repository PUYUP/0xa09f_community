<!--
  Forgot password: email -> code from email -> new password (logs in).
-->
<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { enhance } from '$app/forms';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import PasswordInput from '#lib/components/password-input.svelte';
	import { pendingSubmit } from '#lib/forms.svelte.js';
	import type { PageProps } from './$types';

	let { form }: PageProps = $props();
	const step = $derived(form?.step ?? 'email');
	const sending = pendingSubmit();
</script>

<Seo title="Reset your password" description="Reset the password of your a09f account with a code sent to your email." noindex />

<Card.Root class="mx-auto w-full max-w-md">
	<Card.Header>
		<Card.Title class="text-2xl">Reset your password</Card.Title>
		<Card.Description class="text-base">
			{#if step === 'code'}
				If an account exists, we sent a code to <strong class="text-foreground">{form?.email}</strong>.
				Check your spam folder too.
			{:else if step === 'password'}
				Code accepted. Choose a new password for <strong class="text-foreground">{form?.email}</strong>.
			{:else}
				Enter your email and we will send you a code to set a new password.
			{/if}
		</Card.Description>
	</Card.Header>

	<Card.Content class="space-y-5">
		{#if form?.error || form?.errors}
			<Alert variant="destructive">
				<AlertDescription>
					<ul class="space-y-1">
						{#each form?.errors ?? [form?.error] as message (message)}<li>{message}</li>{/each}
					</ul>
				</AlertDescription>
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
					{sending.pending ? 'Sending…' : 'Send reset code'}
				</Button>
			</form>
		{:else if step === 'code'}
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
					{sending.pending ? 'Checking…' : 'Continue'}
					<Icon.Continue data-icon="inline-end" class="size-5" aria-hidden="true" />
				</Button>
			</form>
		{:else}
			<form method="POST" action="?/reset" use:enhance={sending.submit} class="space-y-4">
				<input type="hidden" name="email" value={form?.email ?? ''} />
				<input type="hidden" name="code" value={form?.code ?? ''} />
				<input type="email" name="username" value={form?.email ?? ''} autocomplete="username" hidden readonly />
				<div class="space-y-3">
					<Label for="password" class="text-base">New password</Label>
					<PasswordInput id="password" autocomplete="new-password" showRules />
				</div>
				<Button type="submit" size="lg" class="h-12 w-full text-base" disabled={sending.pending}>
					<Icon.Password data-icon="inline-start" class="size-5" aria-hidden="true" />
					{sending.pending ? 'Saving…' : 'Save new password & log in'}
				</Button>
			</form>
		{/if}

		{#if step !== 'email'}
			<form method="POST" action="?/restart" use:enhance={sending.submit}>
				<Button type="submit" variant="link" class="px-0 text-base"><Icon.Retry data-icon="inline-start" class="size-5" aria-hidden="true" /> Start over</Button>
			</form>
		{/if}
	</Card.Content>

	<Card.Footer class="text-muted-foreground text-base">
		Remembered it?&nbsp;<a class="text-foreground font-medium underline" href="/login">Log in</a>
	</Card.Footer>
</Card.Root>
