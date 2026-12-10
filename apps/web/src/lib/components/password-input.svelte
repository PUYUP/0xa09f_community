<!--
  Password field with a visible Show/Hide button (a text label, not just an
  icon) and, for new passwords, a live checklist of the rules.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { passwordRules } from '#lib/password-rules.js';

	let {
		id,
		name = 'password',
		autocomplete,
		showRules = false
	}: {
		id: string;
		name?: string;
		autocomplete: 'current-password' | 'new-password';
		showRules?: boolean;
	} = $props();

	let value = $state('');
	let visible = $state(false);
</script>

<div class="relative">
	<Input
		{id}
		{name}
		{autocomplete}
		type={visible ? 'text' : 'password'}
		required
		bind:value
		autocapitalize="off"
		spellcheck="false"
		class="h-12 pr-28 text-lg"
		aria-describedby={showRules ? `${id}-rules` : undefined}
	/>
	<button
		type="button"
		class="text-muted-foreground hover:text-foreground absolute inset-y-0 right-0 inline-flex items-center gap-1.5 px-4 text-base font-medium"
		aria-controls={id}
		aria-pressed={visible}
		onclick={() => (visible = !visible)}
	>
		{#if visible}<Icon.Hide class="size-5" aria-hidden="true" />Hide{:else}<Icon.Show class="size-5" aria-hidden="true" />Show{/if}
	</button>
</div>

{#if showRules}
	<ul id={`${id}-rules`} class="space-y-1 text-base" aria-live="polite">
		{#each passwordRules as rule (rule.label)}
			{@const ok = rule.test(value)}
			<li class={ok ? 'text-green-700 dark:text-green-400' : 'text-muted-foreground'}>
				<span aria-hidden="true" class="inline-block w-5 font-bold">{ok ? '✓' : '○'}</span>
				{rule.label}<span class="sr-only">{ok ? ' (done)' : ' (missing)'}</span>
			</li>
		{/each}
	</ul>
{/if}
