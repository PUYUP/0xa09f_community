<!--
  "Continue with Google": our own button, in the site's look, with Google's
  logo (as Google's branding rules ask). Renders nothing unless
  GOOGLE_CLIENT_ID is set. Two ways under it:
  - with GOOGLE_CLIENT_SECRET on the server (page.data.googleCodeFlow): the
    code flow. The popup gives a code; the page's `?/google` action trades it
    for an ID token and hands that to the auth service.
  - without: Google's own button (Google Identity Services), invisible, lies
    exactly over ours and takes the click; its ID token goes to `?/google`.
-->
<script lang="ts">
	import { onMount } from 'svelte';
	import { enhance } from '$app/forms';
	import { page } from '$app/state';
	import { GOOGLE_CLIENT_ID } from '$app/env/public';
	import { Separator } from '#lib/components/ui/separator/index.js';

	const codeFlow = $derived(Boolean(page.data.googleCodeFlow));
	let form: HTMLFormElement | undefined = $state();
	let field: HTMLInputElement | undefined = $state();
	let overlay: HTMLDivElement | undefined = $state();
	let wrap: HTMLDivElement | undefined = $state();
	let ready = $state(false);
	let busy = $state(false);
	let stretch = $state('');
	// eslint-disable-next-line @typescript-eslint/no-explicit-any
	let codeClient: any = null;

	function send(name: 'credential' | 'code', value: string) {
		if (!field || !form) return;
		field.name = name;
		field.value = value;
		busy = true;
		form.requestSubmit();
	}

	onMount(() => {
		if (!GOOGLE_CLIENT_ID) return;
		const start = () => {
			// eslint-disable-next-line @typescript-eslint/no-explicit-any
			const g = (window as any).google?.accounts;
			if (!g) return;
			if (codeFlow) {
				codeClient = g.oauth2.initCodeClient({
					client_id: GOOGLE_CLIENT_ID,
					scope: 'openid email profile',
					ux_mode: 'popup',
					callback: (r: { code?: string; error?: string }) => (r.code ? send('code', r.code) : (busy = false)),
					error_callback: () => (busy = false)
				});
			} else if (overlay && wrap) {
				g.id.initialize({ client_id: GOOGLE_CLIENT_ID, ux_mode: 'popup', callback: (r: { credential: string }) => send('credential', r.credential) });
				// Google's button is at most 400 px wide and 40 tall: stretched to cover all of ours (as tall as the Log in button).
				const w = Math.round(wrap.clientWidth);
				const gw = Math.min(400, w);
				g.id.renderButton(overlay, { size: 'large', text: 'continue_with', locale: 'en', width: gw });
				stretch = `scale(${(w / gw).toFixed(3)}, ${(wrap.clientHeight / 40).toFixed(3)})`;
			}
			ready = true;
		};
		// eslint-disable-next-line @typescript-eslint/no-explicit-any
		if ((window as any).google?.accounts) return start();
		const s = document.createElement('script');
		s.src = 'https://accounts.google.com/gsi/client';
		s.async = true;
		s.onload = start;
		document.head.appendChild(s);
	});

	function click() {
		if (!codeClient) return;
		busy = true;
		codeClient.requestCode();
	}
</script>

{#snippet face()}
	<svg viewBox="0 0 48 48" class="size-5 shrink-0" aria-hidden="true">
		<path fill="#FFC107" d="M43.6 20.5H42V20H24v8h11.3C33.7 32.7 29.2 36 24 36c-6.6 0-12-5.4-12-12s5.4-12 12-12c3.1 0 5.8 1.2 7.9 3.1l5.7-5.7C34 6.1 29.3 4 24 4 12.9 4 4 12.9 4 24s8.9 20 20 20 20-8.9 20-20c0-1.3-.1-2.4-.4-3.5z" />
		<path fill="#FF3D00" d="m6.3 14.7 6.6 4.8C14.7 15.1 19 12 24 12c3.1 0 5.8 1.2 7.9 3.1l5.7-5.7C34 6.1 29.3 4 24 4 16.3 4 9.7 8.3 6.3 14.7z" />
		<path fill="#4CAF50" d="M24 44c5.2 0 9.9-2 13.4-5.2l-6.2-5.2C29.2 35.1 26.7 36 24 36c-5.2 0-9.6-3.3-11.3-8l-6.5 5C9.5 39.6 16.2 44 24 44z" />
		<path fill="#1976D2" d="M43.6 20.5H42V20H24v8h11.3c-.8 2.2-2.2 4.2-4.1 5.6l6.2 5.2C37 39.2 44 34 44 24c0-1.3-.1-2.4-.4-3.5z" />
	</svg>
	<span>{busy ? 'Signing in with Google…' : 'Continue with Google'}</span>
{/snippet}

{#if GOOGLE_CLIENT_ID}
	<div class="flex items-center gap-3">
		<Separator class="flex-1" /><span class="text-muted-foreground text-sm">or</span><Separator class="flex-1" />
	</div>
	<form method="POST" action="?/google" bind:this={form} use:enhance={() => async ({ update }) => { await update(); busy = false; }}>
		<input type="hidden" name="credential" bind:this={field} />
	</form>
	{@const look = 'border-input bg-background hover:bg-muted inline-flex h-12 w-full items-center justify-center gap-3 rounded-md border px-4 text-base font-medium transition-colors disabled:opacity-60'}
	{#if codeFlow}
		<button type="button" class={look} onclick={click} disabled={!ready || busy}>{@render face()}</button>
	{:else}
		<!-- Ours is what you see; Google's (invisible, on top) takes the click and the keyboard focus. -->
		<div bind:this={wrap} class="has-[iframe:focus]:ring-ring/50 relative w-full overflow-hidden rounded-md has-[iframe:focus]:ring-3">
			<div class={look} aria-hidden="true">{@render face()}</div>
			<div bind:this={overlay} style:transform={stretch} class="absolute inset-0 flex items-center justify-center overflow-hidden opacity-[0.01] {ready ? '' : 'pointer-events-none'} [&_iframe]:!m-0"></div>
		</div>
	{/if}
{/if}
