<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { enhance } from '$app/forms';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import RequiredNote from '#lib/components/required-note.svelte';
	import SquareImageUploader from '#lib/components/square-image-uploader.svelte';
	import PersonAvatar from '#lib/components/person-avatar.svelte';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();

	// After a refusal show what was typed; otherwise what is saved.
	const handleLockedUntil = $derived(data.profile.handle_change_available_at ? new Date(data.profile.handle_change_available_at) : null);
	const values = $derived(form?.values ?? { display_name: data.profile.display_name, handle: data.profile.handle ?? '', bio: data.profile.bio });
	let bio = $state('');
	$effect.pre(() => {
		bio = values.bio;
	});
	const errorFor = (field: string) => (form?.field === field ? form.error : '');
	const BIO_MAX = 300;
</script>

<Seo title="Your profile" description="Your photo, name, handle and bio on a09f." noindex />

<div class="max-w-2xl space-y-6">
	<div class="space-y-2">
		<h1 class="text-2xl font-bold sm:text-3xl">Your profile</h1>
		<p class="text-muted-foreground text-base sm:text-lg">
			How other people see you, for example under the name of a workshop you own. Your email is never shown here.
		</p>
	</div>

	{#if form?.error && !form?.field}
		<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>
	{/if}

	<section class="space-y-4 rounded-lg border p-4 sm:p-6" aria-labelledby="photo-title">
		<h2 id="photo-title" class="text-lg font-semibold">Photo <span class="text-muted-foreground text-base font-normal">(optional)</span></h2>
		<SquareImageUploader
			endpoint="/settings/profile/photo"
			hasImage={!!data.profile.avatar_url}
			noun="photo"
			current="Your profile photo. People see it next to your posts, comments and messages."
			empty="No photo yet: your initial is shown instead."
			removeAction="?/removePhoto"
			removeDescription="Your initial is shown instead. You can upload a photo again at any time."
		>
			{#snippet preview(src)}
				<PersonAvatar person={data.profile} {src} letters={2} class="size-20 text-3xl" eager />
			{/snippet}
		</SquareImageUploader>
	</section>

	<form method="POST" action="?/save" use:enhance={() => async ({ update }) => update({ reset: false })} class="space-y-6 rounded-lg border p-4 sm:p-6">
		<RequiredNote />
		<div class="space-y-2">
			<Label for="display_name" class="text-base" optional>Name</Label>
			<Input
				id="display_name"
				name="display_name"
				value={values.display_name}
				maxlength={50}
				autocomplete="name"
				placeholder="Marco Reps"
				aria-invalid={errorFor('display_name') ? true : undefined}
				aria-describedby="display_name-help"
				class="h-11 text-base"
			/>
			<p id="display_name-help" class={['text-base', errorFor('display_name') ? 'text-destructive' : 'text-muted-foreground']}>
				{errorFor('display_name') || 'Your name or the name you go by. Up to 50 characters.'}
			</p>
		</div>

		<div class="space-y-2">
			<Label for="handle" class="text-base" required>Handle</Label>
			<div class="flex items-center">
				<span class="border-input bg-muted text-muted-foreground flex h-11 items-center rounded-l-md border border-r-0 px-3 text-base" aria-hidden="true">@</span>
				<Input
					id="handle"
					name="handle"
					value={values.handle}
					required
					maxlength={31}
					autocomplete="username"
					autocapitalize="none"
					spellcheck="false"
					placeholder="marcoreps"
					aria-invalid={errorFor('handle') ? true : undefined}
					aria-describedby="handle-help"
					readonly={!!handleLockedUntil}
					class="h-11 rounded-l-none text-base {handleLockedUntil ? 'bg-muted' : ''}"
				/>
			</div>
			<p id="handle-help" class={['text-base', errorFor('handle') ? 'text-destructive' : 'text-muted-foreground']}>
				{errorFor('handle') || '3 to 30 lowercase letters, numbers or underscores. It is the address of your profile page.'}
			</p>
			<!-- A chosen handle changes at most once in 30 days; old links lead to the new one. -->
			<p class="text-muted-foreground text-sm">
				{handleLockedUntil
					? `Changed recently: it can change again on ${handleLockedUntil.toLocaleDateString('en-US', { day: 'numeric', month: 'long', year: 'numeric' })}.`
					: 'It can change once in 30 days. Links to your old handle keep leading to your profile.'}
			</p>
		</div>

		<div class="space-y-2">
			<Label for="bio" class="text-base" optional>About you</Label>
			<Textarea
				id="bio"
				name="bio"
				bind:value={bio}
				rows={4}
				maxlength={BIO_MAX}
				placeholder="What you repair, restore or build."
				aria-invalid={errorFor('bio') ? true : undefined}
				aria-describedby="bio-help"
				class="text-base"
			/>
			<p id="bio-help" class={['flex justify-between gap-4 text-base', errorFor('bio') ? 'text-destructive' : 'text-muted-foreground']}>
				<span>{errorFor('bio') || 'A line or two about your bench.'}</span>
				<span class="tabular-nums">{bio.length}/{BIO_MAX}</span>
			</p>
		</div>

		<div class="flex flex-col gap-3 sm:flex-row sm:items-center">
			<Button type="submit" class="h-11 w-full text-base sm:w-auto">
				<Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save profile
			</Button>
			{#if data.profile.handle}
				<Button href={`/u/${data.profile.handle}`} variant="ghost" class="h-11 w-full text-base sm:w-auto">
					<Icon.Profile data-icon="inline-start" class="size-5" aria-hidden="true" /> View your profile
				</Button>
			{/if}
		</div>
	</form>
</div>
