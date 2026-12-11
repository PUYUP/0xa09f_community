<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { enhance } from '$app/forms';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import GoogleButton from '#lib/components/google-button.svelte';
	import PasswordInput from '#lib/components/password-input.svelte';
	import { pendingSubmit } from '#lib/forms.svelte.js';
	import type { PageProps } from './$types';

	let { form }: PageProps = $props();
	const sending = pendingSubmit();
</script>

<Seo title="Log in" description="Log in to a09f to keep your repair log books and workshops." noindex />

<Card.Root class="mx-auto w-full max-w-md">
	<Card.Header>
		<Card.Title class="text-2xl">Log in to a09f</Card.Title>
	</Card.Header>

	<Card.Content class="space-y-5">
		{#if form?.error}
			<Alert variant="destructive">
				<AlertDescription>{form.error}</AlertDescription>
			</Alert>
		{/if}

		<form method="POST" action="?/login" use:enhance={sending.submit} class="space-y-4">
			<div class="space-y-2">
				<Label for="email" class="text-base">Email</Label>
				<Input
					id="email"
					name="email"
					type="email"
					autocomplete="username"
					inputmode="email"
					required
					value={form?.email ?? ''}
					class="h-12 text-lg"
				/>
			</div>
			<div class="space-y-2">
				<div class="flex items-baseline justify-between">
					<Label for="password" class="text-base">Password</Label>
					<a href="/reset-password" class="text-base underline">Forgot password?</a>
				</div>
				<PasswordInput id="password" autocomplete="current-password" />
			</div>
			<Button type="submit" size="lg" class="h-12 w-full text-base" disabled={sending.pending}>
				<Icon.LogIn data-icon="inline-start" class="size-5" aria-hidden="true" />
				{sending.pending ? 'Logging in…' : 'Log in'}
			</Button>
		</form>

		<Button href="/login/code" variant="outline" size="lg" class="h-12 w-full text-base">
			<Icon.Email data-icon="inline-start" class="size-5" aria-hidden="true" />
			Email me a login code instead
		</Button>

		<GoogleButton />
	</Card.Content>

	<Card.Footer class="text-muted-foreground text-base">
		New to a09f?&nbsp;<a class="text-foreground font-medium underline" href="/signup">Create an account</a>
	</Card.Footer>
</Card.Root>
