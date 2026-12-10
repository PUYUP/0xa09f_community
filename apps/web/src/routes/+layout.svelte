<script lang="ts">
	import './layout.css';
	import logo from '#lib/assets/logo.svg';
	import { Button } from '#lib/components/ui/button/index.js';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();
</script>

<header class="border-b">
	<div class="mx-auto flex max-w-5xl items-center justify-between gap-4 px-4 py-3">
		<a href="/" class="flex items-center" aria-label="a09f home">
			<img src={logo} alt="" width="44" height="44" class="size-11" />
		</a>
		<nav class="flex items-center gap-2">
			{#if data.me}
				<Button href="/workshops" variant="ghost" size="lg">Workshops</Button>
				<span class="text-muted-foreground hidden md:inline">{data.me.display_name || data.me.email}</span>
				<form method="POST" action="/logout">
					<Button type="submit" variant="outline" size="lg">Log out</Button>
				</form>
			{:else}
				<Button href="/login" variant="ghost" size="lg">Log in</Button>
				<Button href="/signup" size="lg">Sign up</Button>
			{/if}
		</nav>
	</div>
</header>

<main class="mx-auto max-w-5xl px-4 py-8">
	{@render children()}
</main>
