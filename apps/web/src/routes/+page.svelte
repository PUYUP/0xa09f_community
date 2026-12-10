<script lang="ts">
	import { personName } from '#lib/people.js';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<svelte:head>
	<title>a09f · Electronics repair &amp; restoration log books</title>
	<meta name="description" content="Repair log books, teardown photos and a community for electronics hobbyists." />
</svelte:head>

{#if data.me}
	<section class="space-y-3">
		<h1 class="text-2xl font-bold sm:text-3xl">Hi, {personName(data.me)}</h1>
		<p class="text-muted-foreground">
			You are logged in. Your feed and log books will appear here.
		</p>
		<Button href="/workshops" size="lg"><Icon.Workshop data-icon="inline-start" class="size-5" aria-hidden="true" /> Go to your workshops</Button>
		<p class="text-muted-foreground text-sm">Member ID: {data.me.user_id}</p>
	</section>
{:else}
	<section class="space-y-5 py-10">
		<h1 class="text-3xl font-bold sm:text-4xl leading-tight">
			Log every repair.<br />Share every teardown.
		</h1>
		<p class="text-muted-foreground max-w-2xl text-lg">
			a09f is where electronics hobbyists document repairs and restorations, share photos
			of what is inside, and help each other.
		</p>
		<div class="flex flex-wrap gap-3">
			<Button href="/signup" size="lg"><Icon.SignUp data-icon="inline-start" class="size-5" aria-hidden="true" /> Join for free</Button>
			<Button href="/login" size="lg" variant="outline"><Icon.LogIn data-icon="inline-start" class="size-5" aria-hidden="true" /> I already have an account</Button>
		</div>
	</section>
{/if}
