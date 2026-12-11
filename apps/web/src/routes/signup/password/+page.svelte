<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { enhance } from '$app/forms';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import PasswordInput from '#lib/components/password-input.svelte';
	import { pendingSubmit } from '#lib/forms.svelte.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const sending = pendingSubmit();
</script>

<Seo title="Choose a password" description="Choose a password for your a09f account." noindex />

<Card.Root class="mx-auto w-full max-w-md">
	<Card.Header>
		<Card.Title class="text-2xl">Choose a password</Card.Title>
		<Card.Description class="text-base">
			Your email <strong class="text-foreground">{data.email}</strong> is confirmed. Next time you can
			log in with this password, no email needed.
		</Card.Description>
	</Card.Header>

	<Card.Content class="space-y-5">
		{#if form?.errors}
			<Alert variant="destructive">
				<AlertDescription>
					<ul class="space-y-1">
						{#each form.errors as message (message)}<li>{message}</li>{/each}
					</ul>
					{#if form.expired}
						<a href="/login/code" class="mt-2 inline-block font-medium underline">Log in with an email code</a>
					{/if}
				</AlertDescription>
			</Alert>
		{/if}

		<form method="POST" use:enhance={sending.submit} class="space-y-4">
			<!-- Lets password managers save the email together with the password. -->
			<input type="email" name="username" value={data.email} autocomplete="username" hidden readonly />
			<div class="space-y-3">
				<Label for="password" class="text-base">New password</Label>
				<PasswordInput id="password" autocomplete="new-password" showRules />
			</div>
			<Button type="submit" size="lg" class="h-12 w-full text-base" disabled={sending.pending}>
				<Icon.Password data-icon="inline-start" class="size-5" aria-hidden="true" />
				{sending.pending ? 'Saving…' : 'Save password & continue'}
			</Button>
		</form>
	</Card.Content>
</Card.Root>
