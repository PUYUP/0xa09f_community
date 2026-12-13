<!--
  "Your membership": your role, a ✓/✗ list of what it lets you do, a
  comparison of all roles, and how to leave (or, for the owner, how to get
  out). Shown on the Overview and People tabs.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { enhance } from '$app/forms';
	import * as Card from '#lib/components/ui/card/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import { CAPABILITIES, ROLES, roleLabel } from '#lib/workshop-roles.js';
	import type { Workshop } from '#lib/server/api.js';

	let { workshop: w }: { workshop: Workshop } = $props();
	const role = $derived(w.my_role);
</script>

{#snippet mark(allowed: boolean)}
	{#if allowed}
		<Icon.Accept class="size-5 shrink-0 text-green-700 dark:text-green-400" aria-hidden="true" />
		<span class="sr-only">Allowed: </span>
	{:else}
		<Icon.Cancel class="text-muted-foreground size-5 shrink-0" aria-hidden="true" />
		<span class="sr-only">Not allowed: </span>
	{/if}
{/snippet}

{#if role}
	<!-- Heading outside the card, like "People (N)" above it. -->
	<section class="space-y-3" aria-labelledby="membership-heading">
		<div class="flex flex-wrap items-center gap-3">
			<h2 id="membership-heading" class="text-xl font-semibold">Your membership</h2>
			<Badge class="text-sm">You are {roleLabel(role).toLowerCase()}</Badge>
		</div>
		<Card.Root>
			<Card.Content class="space-y-5">
				<p class="text-muted-foreground text-base">{ROLES.find((r) => r.value === role)?.description}</p>

				<!-- What your role lets you do here -->
				<ul class="grid gap-x-6 gap-y-2 text-base sm:grid-cols-2" aria-label="What you can do in this workshop">
					{#each CAPABILITIES as cap (cap.label)}
						{@const allowed = cap.roles.includes(role)}
						<li class="flex items-start gap-2.5 {allowed ? '' : 'text-muted-foreground'}">
							<span class="mt-0.5 inline-flex">{@render mark(allowed)}</span>
							{cap.label}
						</li>
					{/each}
				</ul>

				<!-- All roles side by side -->
				<details class="group rounded-lg border text-base">
					<summary
						class="hover:bg-muted flex cursor-pointer list-none items-center gap-3 rounded-lg p-4 font-medium group-open:rounded-b-none [&::-webkit-details-marker]:hidden"
					>
						<Icon.Help class="size-5 shrink-0" aria-hidden="true" />
						<span class="flex-1">What can each role do?</span>
						<span class="hidden font-medium underline underline-offset-4 group-open:hidden sm:inline">Compare roles</span>
						<span class="hidden font-medium underline underline-offset-4 sm:group-open:inline">Hide</span>
						<Icon.Expand class="size-5 shrink-0 transition-transform group-open:rotate-180" aria-hidden="true" />
					</summary>
					<div class="overflow-x-auto border-t">
						<table class="w-full text-left text-base">
							<thead>
								<tr class="border-b">
									<th scope="col" class="p-3 font-medium"><span class="sr-only">Permission</span></th>
									{#each ROLES as r (r.value)}
										<th scope="col" class="p-3 text-center font-medium {r.value === role ? 'bg-primary/10' : ''}">
											{r.label}{#if r.value === role}<span class="text-muted-foreground block text-xs font-normal">you</span>{/if}
										</th>
									{/each}
								</tr>
							</thead>
							<tbody>
								{#each CAPABILITIES as cap (cap.label)}
									<tr class="border-b last:border-b-0">
										<th scope="row" class="p-3 font-normal">{cap.label}</th>
										{#each ROLES as r (r.value)}
											<td class="p-3 {r.value === role ? 'bg-primary/10' : ''}">
												<span class="flex justify-center">{@render mark(cap.roles.includes(r.value))}</span>
											</td>
										{/each}
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				</details>

				<!-- Leaving -->
				<div class="space-y-3 border-t pt-5">
					{#if w.permissions.includes('leave')}
						<p class="text-muted-foreground text-base">
							You can leave this workshop at any time. Anything you made here, such as log books and
							photos, stays, credited to you.
						</p>
						<form method="POST" action="?/leave" use:enhance>
							<input type="hidden" name="workshop_name" value={w.name} />
							<ConfirmSubmit
								title={`Leave ${w.name}?`}
								description="You will need a new invitation to come back. Anything you made here, such as log books and photos, stays, credited to you."
								confirmLabel="Leave workshop"
								confirmIcon={Icon.Leave}
								destructive
								class="text-destructive h-11 text-base"
							>
								<Icon.Leave data-icon="inline-start" class="size-5" aria-hidden="true" />
								Leave this workshop
							</ConfirmSubmit>
						</form>
					{:else}
						<p class="text-muted-foreground text-base">
							You own this workshop, so you cannot simply leave it. First make someone else the owner
							in <a class="underline" href={`/w/${w.slug}/members`}>People</a>, then leave. Or
							delete the workshop in <a class="underline" href={`/w/${w.slug}/settings`}>Settings</a>.
						</p>
					{/if}
				</div>
			</Card.Content>
		</Card.Root>
	</section>
{/if}
