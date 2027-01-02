<!--
  Photos in the outbox (lib/outbox): on their way, waiting for a connection,
  or refused by the server. Each can get its caption meanwhile, and be taken
  off (asks first). A refused one waits for its owner: once more, into a
  quick log, or saved as a file.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { outbox } from '#lib/outbox/outbox.svelte.js';
	import type { WaitingPhoto } from '#lib/outbox/store.js';
	import { examples } from '#lib/examples.js';

	let { photos, where = false, label = 'Photos on their way' }: { photos: WaitingPhoto[]; /** say which item each is for */ where?: boolean; label?: string } = $props();

	const eg = examples();

	const WHY = { idle: 'Waiting', sending: 'Waiting for the others', connection: 'Waiting for a connection', server: 'Waiting: a09f does not answer', login: 'Waiting until you log in' };
	let removing = $state<WaitingPhoto | null>(null);
	function remove() {
		if (removing) void outbox.remove(removing.id);
		removing = null;
	}
</script>

{#if photos.length}
	<ul class="divide-y rounded-lg border" aria-label={label}>
		{#each photos as p (p.id)}
			{@const percent = outbox.progress[p.id]}
			<li class="flex items-start gap-3 p-2">
				<div class="bg-muted relative size-16 shrink-0 overflow-hidden rounded-md border sm:size-20">
					{#if p.thumb}<img src={p.thumb} alt="" class="size-full object-cover {p.problem ? 'opacity-50' : ''}" />{:else}<Icon.Gallery class="text-muted-foreground absolute inset-0 m-auto size-6" aria-hidden="true" />{/if}
				</div>
				<div class="min-w-0 flex-1 space-y-1">
					{#if where}<p class="text-base font-medium break-words">{p.place.kind === 'item' ? p.place.name : `Quick log in ${p.place.name}`}</p>{/if}
					{#if p.problem}
						<p class="text-destructive text-sm">{p.problem}</p>
					{:else if percent !== undefined && outbox.state === 'sending'}
						<p class="text-muted-foreground text-sm tabular-nums">{percent < 100 ? `Uploading ${percent} %` : 'Almost there…'}</p>
						<div class="bg-muted h-1.5 overflow-hidden rounded-full" aria-hidden="true"><div class="bg-primary h-full transition-[width]" style:width={`${percent}%`}></div></div>
					{:else}
						<p class="text-muted-foreground flex items-center gap-1.5 text-sm"><Icon.Clock class="size-4 shrink-0" aria-hidden="true" />{WHY[outbox.state]}</p>
					{/if}
					{#if !where && (p.problem || percent === undefined || outbox.state !== 'sending')}
						<label for={`waiting-caption-${p.id}`} class="sr-only">Caption for this photo</label>
						<Textarea
							id={`waiting-caption-${p.id}`}
							value={p.caption}
							onfocus={() => outbox.hold(p.id)}
							oninput={(e: Event & { currentTarget: HTMLTextAreaElement }) => outbox.caption(p.id, e.currentTarget.value)}
							onblur={() => outbox.release(p.id)}
							maxlength={500}
							placeholder={`Caption (optional): ${eg.is.caption}`}
							rows={1}
							class="min-h-10 resize-none py-2 text-base"
						/>
					{/if}
					{#if p.inPage}<p class="text-sm">Keep this page open until it is sent: this browser has no room to keep it.</p>{/if}
					<div class="flex flex-wrap items-center gap-1">
						{#if p.problem}
							<Button type="button" variant="ghost" class="h-8 gap-1 px-2 text-sm" onclick={() => outbox.retry(p.id)}><Icon.Refresh class="size-4" aria-hidden="true" /> Try again</Button>
							{#if p.place.kind !== 'log'}<Button type="button" variant="ghost" class="h-8 gap-1 px-2 text-sm" onclick={() => outbox.rescue(p)}><Icon.QuickLog class="size-4" aria-hidden="true" /> Put in a quick log</Button>{/if}
							<Button type="button" variant="ghost" class="h-8 gap-1 px-2 text-sm" onclick={() => outbox.download(p)}><Icon.Download class="size-4" aria-hidden="true" /> Save the file</Button>
						{/if}
						<Button type="button" variant="ghost" class="text-destructive ml-auto h-8 gap-1 px-2 text-sm" onclick={() => (removing = p)}><Icon.Delete class="size-4" aria-hidden="true" /> Remove</Button>
					</div>
				</div>
			</li>
		{/each}
	</ul>
{/if}

<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Remove this photo?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">It is not on a09f yet: it is removed from this device's waiting list. If you took it just now, it may be nowhere else.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={remove}><Icon.Delete class="size-5" aria-hidden="true" />Remove</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
