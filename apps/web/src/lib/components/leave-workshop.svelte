<!--
  "Your membership": leave the workshop, or (for the owner) how to get out.
  Shown on the Overview and People tabs.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { enhance } from '$app/forms';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import * as Card from '#lib/components/ui/card/index.js';
	import type { Workshop } from '#lib/server/api.js';

	let { workshop: w }: { workshop: Workshop } = $props();

</script>

{#if w.my_role}
	<Card.Root>
		<Card.Header>
			<Card.Title class="text-xl">Your membership</Card.Title>
			<Card.Description class="text-base">
				{#if w.permissions.includes('leave')}
					You can leave this workshop at any time. Anything you made here, such as log books and
					photos, stays on a09f.
				{:else}
					You own this workshop, so you cannot simply leave it. First make someone else the owner
					in <a class="underline" href={`/workshops/${w.slug}/members`}>People</a>, then leave. Or
					delete the workshop in <a class="underline" href={`/workshops/${w.slug}/settings`}>Settings</a>.
				{/if}
			</Card.Description>
		</Card.Header>
		{#if w.permissions.includes('leave')}
			<Card.Content>
				<form method="POST" action="?/leave" use:enhance>
					<input type="hidden" name="workshop_name" value={w.name} />
					<ConfirmSubmit
						title={`Leave ${w.name}?`}
						description="You will need a new invitation to come back. Anything you made here, such as log books and photos, stays on a09f."
						confirmLabel="Leave workshop"
						confirmIcon={Icon.Leave}
						destructive
						class="text-destructive h-11 text-base"
					>
						<Icon.Leave data-icon="inline-start" class="size-5" aria-hidden="true" />
						Leave this workshop
					</ConfirmSubmit>
				</form>
			</Card.Content>
		{/if}
	</Card.Root>
{/if}
