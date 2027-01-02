<!--
  Follow an item, a workshop, a device model or a person, and how many do.
  Followed: "Following" with a menu (told what is new or not, stop following).
  What is new comes under the bell, by email at most once a day, and on the
  Following feed (services/api internal/news). Signed out: to Log in and back.
  Without JavaScript "Following" leads to the list, where the same can be done.
-->
<script lang="ts">
	import { onMount } from 'svelte';
	import { applyAction, enhance, type SubmitFunction } from '$app/forms';
	import { goto, invalidateAll } from '$app/navigation';
	import { page } from '$app/state';
	import * as Icon from '#lib/icons.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { compactCount } from '#lib/format.js';
	import type { FollowState, FollowTarget } from '#lib/server/api.js';

	let {
		follow,
		what,
		name,
		label = 'Follow',
		own = false,
		small = false,
		class: cls = ''
	}: {
		follow: FollowState;
		/** what is followed, as the form sends it */
		what: FollowTarget;
		name: string;
		/** on the button, where it could be unclear what is followed */
		label?: string;
		/** the viewer's own: how many follow it, without the button */
		own?: boolean;
		/** beside badges */
		small?: boolean;
		class?: string;
	} = $props();

	let mounted = $state(false);
	onMount(() => (mounted = true));
	let notifyForm: HTMLFormElement | undefined = $state();
	let unfollowForm: HTMLFormElement | undefined = $state();
	let asking = $state(false);

	const back = $derived(page.url.pathname + page.url.search);
	const size = $derived(small ? 'h-9 px-3 text-sm' : 'h-11 text-base');
	const icon = $derived(small ? 'size-4' : 'size-5');

	// The page stays as it is: only its data is read again (and the toast shown).
	const stay: SubmitFunction = () => async ({ result }) => {
		if (result.type === 'redirect') {
			if (result.location.startsWith('/login')) await goto(result.location);
			else await invalidateAll();
		} else await applyAction(result);
	};
</script>

{#snippet hidden()}<input type="hidden" name="back" value={back} />{/snippet}

{#if !own || follow.followers}
<div class="flex flex-wrap items-center gap-x-3 gap-y-1 {cls}">
	{#if own}
		<!-- only the count -->
	{:else if !page.data.me}
		<Button href={`/login?next=${encodeURIComponent(back)}`} variant="outline" class={size}><Icon.Follow data-icon="inline-start" class={icon} aria-hidden="true" /> {label}</Button>
	{:else if !follow.id}
		<form method="POST" action="/following?/follow" use:enhance={stay}>
			{@render hidden()}
			{#each Object.entries(what) as [key, value] (key)}<input type="hidden" name={key} {value} />{/each}
			<Button type="submit" variant="outline" class={size} aria-label={`${label}: ${name}`}><Icon.Follow data-icon="inline-start" class={icon} aria-hidden="true" /> {label}</Button>
		</form>
	{:else if mounted}
		<DropdownMenu.Root>
			<DropdownMenu.Trigger>
				{#snippet child({ props })}
					<Button {...props} variant="secondary" class={size} aria-label={`Following ${name}, notifications ${follow.notify ? 'on' : 'off'}`}>
						{#if follow.notify}<Icon.Following data-icon="inline-start" class={icon} aria-hidden="true" />{:else}<Icon.BellOff data-icon="inline-start" class={icon} aria-hidden="true" />{/if} Following
						<Icon.Expand data-icon="inline-end" class="size-4" aria-hidden="true" />
					</Button>
				{/snippet}
			</DropdownMenu.Trigger>
			<DropdownMenu.Content align="start" class="min-w-60">
				<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => notifyForm?.requestSubmit()}>
					{#if follow.notify}<Icon.BellOff class="size-5" aria-hidden="true" /> Turn off notifications{:else}<Icon.Bell class="size-5" aria-hidden="true" /> Turn on notifications{/if}
				</DropdownMenu.Item>
				<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => (asking = true)}>
					<Icon.Unfollow class="size-5" aria-hidden="true" /> Stop following
				</DropdownMenu.Item>
				<DropdownMenu.Separator />
				<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => goto('/following')}>
					<Icon.List class="size-5" aria-hidden="true" /> All you follow
				</DropdownMenu.Item>
			</DropdownMenu.Content>
		</DropdownMenu.Root>
		<form method="POST" action="/following?/notify" use:enhance={stay} bind:this={notifyForm} class="hidden">
			{@render hidden()}
			<input type="hidden" name="id" value={follow.id} />
			<input type="hidden" name="on" value={follow.notify ? '0' : '1'} />
		</form>
		<form method="POST" action="/following?/unfollow" use:enhance={stay} bind:this={unfollowForm} class="hidden">
			{@render hidden()}
			<input type="hidden" name="id" value={follow.id} />
		</form>
		<AlertDialog.Root bind:open={asking}>
			<AlertDialog.Content>
				<AlertDialog.Header>
					<AlertDialog.Title class="text-xl">Stop following {name}?</AlertDialog.Title>
					<AlertDialog.Description class="text-base">You will not be told what is new there. You can follow it again at any time.</AlertDialog.Description>
				</AlertDialog.Header>
				<AlertDialog.Footer>
					<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
					<AlertDialog.Action class="h-11 text-base" onclick={() => ((asking = false), unfollowForm?.requestSubmit())}>
						<Icon.Unfollow class="size-5" aria-hidden="true" /> Stop following
					</AlertDialog.Action>
				</AlertDialog.Footer>
			</AlertDialog.Content>
		</AlertDialog.Root>
	{:else}
		<Button href="/following" variant="secondary" class={size}><Icon.Following data-icon="inline-start" class={icon} aria-hidden="true" /> Following</Button>
	{/if}
	{#if follow.followers}
		<span class="text-muted-foreground {small ? 'text-sm' : 'text-base'}"><span class="text-foreground font-medium tabular-nums">{compactCount(follow.followers)}</span> {follow.followers === 1 ? 'follower' : 'followers'}</span>
	{/if}
</div>
{/if}
