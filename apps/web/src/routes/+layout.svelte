<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import './layout.css';
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import logo from '#lib/assets/logo.svg';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Toaster } from '#lib/components/ui/sonner/index.js';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();

	// Success messages from form actions. With JavaScript they appear as a
	// toast; before hydration (or without JS) the same text is a banner.
	let mounted = $state(false);
	let lastShown = '';
	onMount(() => (mounted = true));
	$effect(() => {
		const f = data.flash;
		if (!mounted || !f || f.id === lastShown) return;
		lastShown = f.id;
		toast[f.type](f.message);
	});
</script>

<!-- Big, centred, below the header and slow: people should not miss that something worked. -->
<Toaster
	position="top-center"
	richColors
	closeButton
	duration={6000}
	offset="88px"
	mobileOffset={{ top: '80px' }}
	toastOptions={{ classes: { toast: 'cn-toast !text-base !py-4', title: '!text-base !font-medium' } }}
/>

<!-- Sticky footer: the page is a full-height column and <main> takes the
     spare space, so the footer sits at the bottom even on short pages. -->
<div class="flex min-h-svh flex-col">
	<header class="border-b">
		<div class="mx-auto flex max-w-5xl items-center justify-between gap-4 px-4 py-3">
			<a href="/" class="flex items-center" aria-label="a09f home">
				<img src={logo} alt="" width="44" height="44" class="size-11" />
			</a>
			<nav class="flex items-center gap-2">
				{#if data.me}
					{@const unread = data.unreadNotifications ?? 0}
					<Button href="/workshops" variant="ghost" size="lg"><Icon.Workshop data-icon="inline-start" class="size-5" aria-hidden="true" /> Workshops</Button>
					<a
						href="/notifications"
						class="hover:bg-muted relative inline-flex size-11 items-center justify-center rounded-lg"
						aria-label={unread ? `Notifications, ${unread} unread` : 'Notifications'}
					>
						<Icon.Bell class="size-6" aria-hidden="true" />
						{#if unread}
							<span
								class="bg-destructive absolute -top-0.5 -right-0.5 min-w-6 rounded-full px-1.5 text-center text-sm leading-6 font-bold text-white"
								aria-hidden="true">{unread > 99 ? '99+' : unread}</span
							>
						{/if}
					</a>
					<span class="text-muted-foreground hidden md:inline">{data.me.display_name || data.me.email}</span>
					<form method="POST" action="/logout">
						<Button type="submit" variant="outline" size="lg"><Icon.LogOut data-icon="inline-start" class="size-5" aria-hidden="true" /> Log out</Button>
					</form>
				{:else}
					<Button href="/login" variant="ghost" size="lg"><Icon.LogIn data-icon="inline-start" class="size-5" aria-hidden="true" /> Log in</Button>
					<Button href="/signup" size="lg"><Icon.SignUp data-icon="inline-start" class="size-5" aria-hidden="true" /> Sign up</Button>
				{/if}
			</nav>
		</div>
	</header>

	{#if data.flash && !mounted}
		<div
			role="status"
			data-flash
			class="mx-auto mt-4 max-w-5xl rounded-lg border px-4 py-3 text-base font-medium {data.flash.type === 'error'
				? 'border-destructive/40 bg-destructive/10 text-destructive'
				: 'border-green-600/30 bg-green-50 text-green-800 dark:bg-green-950 dark:text-green-200'}"
		>
			{data.flash.message}
		</div>
	{/if}

	<main class="mx-auto w-full max-w-5xl flex-1 px-4 py-8">
		{@render children()}
	</main>

	<footer class="text-muted-foreground mx-auto mt-12 w-full max-w-5xl border-t px-4 py-6 text-base">
		<nav class="flex flex-wrap gap-x-6 gap-y-2" aria-label="Site">
			<span>© a09f</span>
			<a href="/terms" class="hover:text-foreground inline-flex items-center gap-1.5 underline"><Icon.Terms class="size-4" aria-hidden="true" />Terms</a>
		</nav>
	</footer>
</div>
