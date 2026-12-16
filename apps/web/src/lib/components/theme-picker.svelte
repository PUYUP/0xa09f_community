<!--
  Light / Dark / System, on one's own profile. The server renders
  <html class> from the cookie; with JavaScript the switch is instant and
  the form stores it (then the page's data is read again, so the toasts
  follow). Works without JavaScript too.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import { page } from '$app/state';
	import * as Icon from '#lib/icons.js';
	import { isTheme, type Theme } from '#lib/theme.js';

	const OPTIONS = [
		{ value: 'light', label: 'Light', icon: Icon.ThemeLight },
		{ value: 'dark', label: 'Dark', icon: Icon.ThemeDark },
		{ value: 'system', label: 'System', icon: Icon.ThemeSystem }
	] as const;

	let picked = $state<Theme | null>(null);
	const theme = $derived(picked ?? ((page.data.theme as Theme | undefined) ?? 'system'));

	const choose = ({ formData }: { formData: FormData }) => {
		const next = formData.get('theme');
		if (isTheme(next)) {
			picked = next;
			document.documentElement.classList.remove('light', 'dark', 'system');
			document.documentElement.classList.add(next);
		}
		return async ({ update }: { update: () => Promise<void> }) => {
			await update();
			picked = null;
		};
	};
</script>

<form method="POST" action="/theme" use:enhance={choose} class="space-y-2">
	<input type="hidden" name="back" value={page.url.pathname + page.url.search} />
	<p id="theme-label" class="text-base font-medium">Theme</p>
	<div class="bg-muted inline-flex w-full rounded-lg p-1 sm:w-auto" role="group" aria-labelledby="theme-label">
		{#each OPTIONS as opt (opt.value)}
			{@const on = theme === opt.value}
			<button
				type="submit"
				name="theme"
				value={opt.value}
				aria-pressed={on}
				class="inline-flex h-10 flex-1 items-center justify-center gap-1.5 rounded-md px-4 text-sm font-medium sm:flex-none {on
					? 'bg-background text-foreground shadow-sm'
					: 'text-muted-foreground hover:text-foreground'}"
			>
				<opt.icon class="size-4" aria-hidden="true" />{opt.label}
			</button>
		{/each}
	</div>
</form>
