<!--
  "Continue with Google" via Google Identity Services. Renders nothing unless
  GOOGLE_CLIENT_ID is set. The id_token is posted to the page's `?/google`
  form action, which hands it to the auth service.
-->
<script lang="ts">
	import { onMount } from 'svelte';
	import { enhance } from '$app/forms';
	import { GOOGLE_CLIENT_ID } from '$app/env/public';
	import { Separator } from '#lib/components/ui/separator/index.js';

	let form: HTMLFormElement | undefined = $state();
	let credential: HTMLInputElement | undefined = $state();
	let button: HTMLDivElement | undefined = $state();

	onMount(() => {
		if (!GOOGLE_CLIENT_ID || !button) return;
		const render = () => {
			const gsi = (window as any).google?.accounts?.id;
			if (!gsi || !button) return;
			gsi.initialize({
				client_id: GOOGLE_CLIENT_ID,
				ux_mode: 'popup',
				callback: (r: { credential: string }) => {
					if (!credential || !form) return;
					credential.value = r.credential;
					form.requestSubmit();
				}
			});
			gsi.renderButton(button, { size: 'large', text: 'continue_with', locale: 'en', width: 320 });
		};
		if ((window as any).google?.accounts?.id) return render();
		const s = document.createElement('script');
		s.src = 'https://accounts.google.com/gsi/client';
		s.async = true;
		s.onload = render;
		document.head.appendChild(s);
	});
</script>

{#if GOOGLE_CLIENT_ID}
	<div class="flex items-center gap-3">
		<Separator class="flex-1" /><span class="text-muted-foreground text-sm">or</span><Separator class="flex-1" />
	</div>
	<form method="POST" action="?/google" bind:this={form} use:enhance>
		<input type="hidden" name="credential" bind:this={credential} />
	</form>
	<div class="flex justify-center" bind:this={button}></div>
{/if}
