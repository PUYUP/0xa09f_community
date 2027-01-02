<script lang="ts">
	import { personName } from '#lib/people.js';
	import * as Icon from '#lib/icons.js';
	import './layout.css';
	import './instrument.css';
	import { onMount, untrack } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { enhance } from '$app/forms';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import logo from '#lib/assets/logo.svg';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Toaster } from '#lib/components/ui/sonner/index.js';
	import BackToTop from '#lib/components/back-to-top.svelte';
	import BottomNav from '#lib/components/bottom-nav.svelte';
	import BusyIndicator from '#lib/components/busy-indicator.svelte';
	import NewEntryDialog from '#lib/components/new-entry-dialog.svelte';
	import { keepQueryOnSubmit } from '#lib/client/keep-query.js';
	import { autogrowTextareas } from '#lib/client/autogrow.js';
	import { tagSuggestions } from '#lib/client/tag-suggest.js';
	import { holdFormsOffline } from '#lib/client/offline-forms.js';
	import OutboxBar from '#lib/components/outbox-bar.svelte';
	import { forgetAccount, outbox, rememberAccount } from '#lib/outbox/outbox.svelte.js';
	import { modelsHref } from '#lib/models.js';
	import { isTheme, type Theme } from '#lib/theme.js';
	import PersonAvatar from '#lib/components/person-avatar.svelte';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();
	let nudgeHidden = $state(false);

	// Light / Dark / System. The server already rendered <html class> from the
	// cookie; with JavaScript the switch is instant and the form only stores it.
	let theme = $state<Theme>('system');
	$effect.pre(() => {
		theme = data.theme;
	});
	const THEME_OPTIONS = [
		{ value: 'light', label: 'Light', icon: Icon.ThemeLight },
		{ value: 'dark', label: 'Dark', icon: Icon.ThemeDark },
		{ value: 'system', label: 'System', icon: Icon.ThemeSystem }
	] as const;
	const currentTheme = $derived(THEME_OPTIONS.find((o) => o.value === theme) ?? THEME_OPTIONS[2]);
	let themeMenu = $state<HTMLDetailsElement>();
	// Close the drop-up on a click outside it or on Escape (back to its button).
	$effect(() => {
		const onClick = (e: MouseEvent) => {
			if (themeMenu?.open && !themeMenu.contains(e.target as Node)) themeMenu.open = false;
		};
		const onKey = (e: KeyboardEvent) => {
			if (e.key === 'Escape' && themeMenu?.open) {
				themeMenu.open = false;
				themeMenu.querySelector('summary')?.focus();
			}
		};
		document.addEventListener('click', onClick);
		document.addEventListener('keydown', onKey);
		return () => {
			document.removeEventListener('click', onClick);
			document.removeEventListener('keydown', onKey);
		};
	});
	// "/" goes to Search (not while typing somewhere), like many sites.
	$effect(() => {
		const onKey = (e: KeyboardEvent) => {
			if (e.key !== '/' || e.metaKey || e.ctrlKey || e.altKey) return;
			const t = e.target as HTMLElement | null;
			if (t && (t.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(t.tagName))) return;
			if (document.querySelector('[role="dialog"]')) return;
			e.preventDefault();
			const box = document.querySelector<HTMLInputElement>('form[role="search"] input[name="q"]');
			if (box) box.select();
			else goto('/search');
		};
		document.addEventListener('keydown', onKey);
		return () => document.removeEventListener('keydown', onKey);
	});
	const chooseTheme = ({ formData }: { formData: FormData }) => {
		const next = formData.get('theme');
		if (themeMenu) themeMenu.open = false;
		if (isTheme(next)) {
			theme = next;
			document.documentElement.classList.remove('light', 'dark', 'system');
			document.documentElement.classList.add(next);
		}
		return async () => {}; // stay on the page: nothing else changes
	};

	// Success messages from form actions. With JavaScript they appear as a
	// toast; before hydration (or without JS) the same text is a banner.
	let mounted = $state(false);
	let lastShown = '';
	onMount(() => {
		mounted = true;
		const stops = [keepQueryOnSubmit(), autogrowTextareas(), tagSuggestions(), holdFormsOffline()]; // same tab after a form; textareas grow; #tag suggestions; no form lost without a connection
		return () => stops.forEach((stop) => stop());
	});
	let logoutForm: HTMLFormElement | undefined = $state();

	// What waits on this device (photos, quick logs: lib/outbox) is sent from any
	// page. The page for when there is no connection starts it itself.
	const offlinePage = $derived(page.route.id === '/offline');
	const userId = $derived(data.me?.user_id ?? 0);
	$effect(() => {
		if (!mounted || offlinePage) return;
		const id = userId;
		return untrack(() => outbox.start(id));
	});
	// Signed in: this device keeps the page for when there is no connection
	// (service-worker), and who writes there and in which workshops.
	$effect(() => {
		if (!mounted || offlinePage || !userId) return;
		const handle = untrack(() => data.me?.handle ?? '');
		const t = setTimeout(() => rememberAccount(userId, handle), 4000);
		if (!import.meta.env.DEV) navigator.serviceWorker?.register('/service-worker.js', { type: 'module' }).catch(() => {});
		return () => clearTimeout(t);
	});
	// Logging out: nobody else on this device writes in their name.
	onMount(() => {
		const onSubmit = (e: SubmitEvent) => e.target instanceof HTMLFormElement && new URL(e.target.action).pathname === '/logout' && forgetAccount();
		document.addEventListener('submit', onSubmit);
		return () => document.removeEventListener('submit', onSubmit);
	});

	// The header hides while scrolling down (more room to read) and comes back
	// as soon as one scrolls up, near the top, or tabs into it.
	let headerHidden = $state(false);
	let header: HTMLElement | undefined = $state();
	onMount(() => {
		let last = window.scrollY;
		let queued = false;
		const onScroll = () => {
			if (queued) return;
			queued = true;
			requestAnimationFrame(() => {
				queued = false;
				const y = window.scrollY;
				const keep = header?.contains(document.activeElement) || !!document.querySelector('[data-slot="dropdown-menu-content"]');
				if (y <= (header?.offsetHeight ?? 70) || keep) headerHidden = false;
				else if (y > last + 6) headerHidden = true;
				else if (y < last - 6) headerHidden = false;
				else return; // small jitters: keep the last position
				last = y;
			});
		};
		window.addEventListener('scroll', onScroll, { passive: true });
		return () => window.removeEventListener('scroll', onScroll);
	});
	$effect(() => {
		document.documentElement.classList.toggle('header-hidden', headerHidden);
	});
	$effect(() => {
		const f = data.flash;
		if (!mounted || !f || f.id === lastShown) return;
		lastShown = f.id;
		toast[f.type](f.message);
	});
</script>

<!-- Big, centred, below the header and slow: people should not miss that something worked. -->
<!-- Every submit and page load shows that something is happening. -->
<BusyIndicator />
<Toaster
	{theme}
	position="top-center"
	richColors
	closeButton
	duration={6000}
	offset={{ top: '88px' }}
	mobileOffset={{ top: '80px', left: '16px', right: '16px' }}
	toastOptions={{ classes: { toast: 'cn-toast !text-base !py-4 print:!hidden', title: '!text-base !font-medium' } }}
/>

<!-- Sticky footer: the page is a full-height column and <main> takes the
     spare space, so the footer sits at the bottom even on short pages. -->
<!-- Signed in, phones get the bottom bar: the page leaves room for it
     (--bottom-nav-h, layout.css). -->
<div class="flex min-h-svh flex-col pb-(--bottom-nav-h) print:block print:min-h-0 print:pb-0 {data.me ? 'has-bottom-nav' : ''}">
	<!-- Sticks to the top; slides away while scrolling down and comes back
	     when scrolling up, like most social sites. -->
	<header
		bind:this={header}
		onfocusin={() => (headerHidden = false)}
		class="bg-background/95 supports-[backdrop-filter]:bg-background/80 sticky top-0 z-40 h-(--header-h) border-b backdrop-blur transition-transform duration-300 motion-reduce:transition-none print:hidden {headerHidden
			? '-translate-y-full'
			: ''}"
	>
		<div class="mx-auto flex max-w-5xl items-center justify-between gap-4 px-4 py-3">
			<a href="/" class="flex shrink-0 items-center" aria-label="a09f home">
				<img src={logo} alt="" width="44" height="44" class="size-11 shrink-0" />
			</a>
			<!-- (no connection: nowhere to go from here) -->
			<nav class="flex items-center gap-1 sm:gap-2 {offlinePage ? 'hidden' : ''}">
				<!-- Signed in on a phone, Search is in the bottom bar. -->
				<a href="/search" class="hover:bg-muted size-11 items-center justify-center rounded-lg {data.me ? 'hidden md:inline-flex' : 'inline-flex'}" aria-label="Search" title="Search (/)">
					<Icon.Search class="size-6" aria-hidden="true" />
				</a>
				{#if data.me}
					{@const unread = data.unreadNotifications ?? 0}
					{@const unreadMessages = data.unreadMessages ?? 0}
					<a
						href="/messages"
						class="hover:bg-muted relative inline-flex size-11 items-center justify-center rounded-lg"
						aria-label={unreadMessages ? `Messages, ${unreadMessages} unread` : 'Messages'}
					>
						<Icon.Messages class="size-6" aria-hidden="true" />
						{#if unreadMessages}
							<span
								class="bg-badge absolute -top-0.5 -right-0.5 min-w-6 rounded-full px-1.5 text-center text-sm leading-6 font-bold text-white"
								aria-hidden="true">{unreadMessages > 99 ? '99+' : unreadMessages}</span
							>
						{/if}
					</a>
					<a
						href="/notifications"
						class="hover:bg-muted relative inline-flex size-11 items-center justify-center rounded-lg"
						aria-label={unread ? `Notifications, ${unread} unread` : 'Notifications'}
					>
						<Icon.Bell class="size-6" aria-hidden="true" />
						{#if unread}
							<span
								class="bg-badge absolute -top-0.5 -right-0.5 min-w-6 rounded-full px-1.5 text-center text-sm leading-6 font-bold text-white"
								aria-hidden="true">{unread > 99 ? '99+' : unread}</span
							>
						{/if}
					</a>
					<!-- Write a logbook entry from anywhere (or N). -->
					<NewEntryDialog />
					<!-- Account menu: who you are, settings, log out. Saves room on phones. -->
					<!-- On phones the bottom bar's Profile leads to these (Settings on one's profile). -->
					<form method="POST" action="/logout" bind:this={logoutForm} class="hidden md:block">
						{#if mounted}
							<DropdownMenu.Root>
								<DropdownMenu.Trigger>
									{#snippet child({ props })}
										<Button {...props} variant="ghost" size="lg" aria-label="Account menu">
											<PersonAvatar person={{ ...data.me, avatar_url: data.me.avatar_small_url }} class="size-7 text-xs" eager />
											<span class="hidden max-w-48 truncate md:inline">{personName(data.me)}</span>
											<Icon.Expand data-icon="inline-end" class="size-4" aria-hidden="true" />
										</Button>
									{/snippet}
								</DropdownMenu.Trigger>
								<DropdownMenu.Content align="end" class="min-w-60">
									<DropdownMenu.Label class="text-muted-foreground truncate text-sm font-normal">
										Signed in as<span class="text-foreground block truncate text-base font-medium">@{data.me.handle}</span>
										<span class="block truncate text-sm">{data.me.email}</span>
									</DropdownMenu.Label>
									<DropdownMenu.Separator />
									<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => goto('/workshops')}>
										<Icon.Workshop class="size-5" aria-hidden="true" /> My workshops
									</DropdownMenu.Item>
									<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => goto('/following')}>
										<Icon.Following class="size-5" aria-hidden="true" /> Following
									</DropdownMenu.Item>
									<DropdownMenu.Separator />
									<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => goto('/settings/profile')}>
										<Icon.Profile class="size-5" aria-hidden="true" /> Your profile
									</DropdownMenu.Item>
									<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => goto('/settings/notifications')}>
										<Icon.EmailSettings class="size-5" aria-hidden="true" /> Email settings
									</DropdownMenu.Item>
									<DropdownMenu.Separator />
									<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => logoutForm?.requestSubmit()}>
										<Icon.LogOut class="size-5" aria-hidden="true" /> Log out
									</DropdownMenu.Item>
								</DropdownMenu.Content>
							</DropdownMenu.Root>
						{:else}
							<Button type="submit" variant="outline" size="lg"><Icon.LogOut data-icon="inline-start" class="size-5" aria-hidden="true" /> Log out</Button>
						{/if}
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
			class="mx-auto mt-4 max-w-5xl rounded-lg border px-4 py-3 text-base font-medium print:hidden {data.flash.type === 'error'
				? 'border-destructive/40 bg-destructive/10 text-destructive'
				: 'border-green-600/30 bg-green-50 text-green-800 dark:bg-green-950 dark:text-green-200'}"
		>
			{data.flash.message}
		</div>
	{/if}

	{#if mounted && !offlinePage}<OutboxBar loggedIn={!!data.me} />{/if}

	<!-- Members without a name are shown as their @handle: invite them to choose one. -->
	{#if data.me && data.profileNudge && !nudgeHidden && !page.url.pathname.startsWith('/settings/profile')}
		<aside class="mx-auto mt-4 w-full max-w-5xl px-4 print:hidden" aria-labelledby="nudge-title">
			<div class="bg-muted/60 flex flex-col gap-3 rounded-lg border p-4 sm:flex-row sm:items-center sm:justify-between">
				<div class="space-y-1">
					<p id="nudge-title" class="text-base font-semibold sm:text-lg">Choose your name and handle</p>
					<p class="text-muted-foreground text-base">
						Others see you as <span class="text-foreground font-medium">@{data.me.handle}</span>. Pick a name people will recognise.
					</p>
				</div>
				<div class="flex shrink-0 flex-col gap-2 sm:flex-row">
					<Button href="/settings/profile" class="h-11 text-base">
						<Icon.EditProfile data-icon="inline-start" class="size-5" aria-hidden="true" /> Set up profile
					</Button>
					<form
						method="POST"
						action="/profile-nudge?/later"
						use:enhance={() => {
							nudgeHidden = true; // hide at once; the cookie keeps it hidden later
							return async () => {};
						}}
					>
						<input type="hidden" name="back" value={page.url.pathname + page.url.search} />
						<Button type="submit" variant="ghost" class="h-11 w-full text-base">
							<Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Not now
						</Button>
					</form>
				</div>
			</div>
		</aside>
	{/if}

	<main class="focus:outline-none mx-auto w-full max-w-5xl flex-1 px-4 py-8 print:max-w-none print:p-0">
		{@render children()}
	</main>
	<BackToTop />
	{#if data.me}<BottomNav me={data.me} />{/if}

	<footer class="text-muted-foreground mx-auto mt-12 w-full max-w-5xl border-t px-4 py-6 text-base print:hidden {offlinePage ? 'hidden' : ''}">
		<div class="flex flex-wrap items-center justify-between gap-4">
			<nav class="flex flex-wrap gap-x-6 gap-y-2" aria-label="Site">
				<span>© a09f</span>
				<a href={modelsHref(data.showField || undefined)} class="hover:text-foreground inline-flex items-center gap-1.5 underline">Models</a>
				<a href="/about" class="hover:text-foreground inline-flex items-center gap-1.5 underline">About</a>
				<a href="/contact" class="hover:text-foreground inline-flex items-center gap-1.5 underline">Contact</a>
				<a href="/privacy" class="hover:text-foreground inline-flex items-center gap-1.5 underline">Privacy</a>
				<a href="/terms" class="hover:text-foreground inline-flex items-center gap-1.5 underline"><Icon.Terms class="size-4" aria-hidden="true" />Terms</a>
			</nav>
			<!-- Signed in, the theme is chosen on one's own profile (ThemePicker).
			     For visitors: a small drop-up, since it is rarely changed. <details> opens
			     and closes without JavaScript; with it, the menu also closes after a
			     choice, on a click outside or on Escape. -->
			{#if !data.me}
				<form method="POST" action="/theme" use:enhance={chooseTheme}>
					<input type="hidden" name="back" value={page.url.pathname + page.url.search} />
					<details bind:this={themeMenu} class="group relative">
						<summary
							class="hover:bg-muted hover:text-foreground inline-flex h-10 cursor-pointer list-none items-center gap-1.5 rounded-md border px-3 text-sm font-medium select-none [&::-webkit-details-marker]:hidden"
						>
							<currentTheme.icon class="size-4" aria-hidden="true" />
							<span class="sr-only">Theme:</span>
							{currentTheme.label}
							<Icon.ExpandUp class="size-4 transition-transform group-open:rotate-180" aria-hidden="true" />
						</summary>
						<div class="bg-popover text-popover-foreground absolute right-0 bottom-full z-50 mb-2 min-w-44 rounded-lg border p-1 shadow-md" role="group" aria-label="Theme">
							{#each THEME_OPTIONS as opt (opt.value)}
								<button
									type="submit"
									name="theme"
									value={opt.value}
									aria-pressed={theme === opt.value}
									class="hover:bg-accent hover:text-accent-foreground flex w-full items-center gap-2 rounded-md px-2.5 py-2 text-left text-sm {theme === opt.value
										? 'text-foreground font-medium'
										: 'text-muted-foreground'}"
								>
									<opt.icon class="size-4" aria-hidden="true" />
									<span class="flex-1">{opt.label}</span>
									{#if theme === opt.value}<Icon.Accept class="size-4" aria-hidden="true" />{/if}
								</button>
							{/each}
						</div>
					</details>
				</form>
			{/if}
		</div>
	</footer>
</div>
