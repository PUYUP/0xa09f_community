<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { enhance } from '$app/forms';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
</script>

<Seo title="Email settings" description="Choose which notifications a09f also sends by email." noindex />

<div class="max-w-2xl space-y-6">
	<a href="/notifications" class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />Notifications</a>
	<h1 class="text-2xl font-bold sm:text-3xl">Email settings</h1>
	<p class="text-muted-foreground text-lg">
		Everything always appears under the bell. Tick what you also want by email.
	</p>

	{#if form?.error}
		<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>
	{/if}

	<Card.Root>
		<Card.Content>
			<form method="POST" use:enhance={() => async ({ update }) => update({ reset: false })} class="space-y-2">
				{#each data.settings.filter((s) => s.email_available) as s (s.kind)}
					<label class="flex cursor-pointer items-start gap-4 rounded-lg p-3 {s.email_locked ? 'cursor-default' : 'hover:bg-muted'}">
						<input
							type="checkbox"
							name={`email:${s.kind}`}
							checked={s.email_enabled}
							disabled={s.email_locked}
							class="mt-1 size-5 shrink-0"
						/>
						<span>
							<span class="block text-lg font-medium">
								{s.label}{#if s.email_locked}<span class="text-muted-foreground text-sm font-normal"> (always sent)</span>{/if}
							</span>
							<span class="text-muted-foreground block text-base">{s.description}</span>
						</span>
					</label>
				{/each}
				<div class="pt-4">
					<Button type="submit" size="lg" class="h-12 text-base"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save email settings</Button>
				</div>
			</form>
		</Card.Content>
	</Card.Root>
</div>
