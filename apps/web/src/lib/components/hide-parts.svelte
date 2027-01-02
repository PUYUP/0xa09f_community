<!--
  Hide parts of a photo for good: a number plate, a VIN, a face. A button that
  opens the photo; drag over a part to cover it, move a box, pull its corner,
  Undo takes the last one back. Saving asks first: the parts are painted over
  in the file itself on the server and the old file is deleted
  (services/api/internal/httpapi/redact.go), so it cannot be undone.

  By keyboard: "Add a box" puts one in the middle; the arrow keys move the box
  in focus, with Shift they change its size. Needs JavaScript.
-->
<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { invalidateAll } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import * as Icon from '#lib/icons.js';
	import { fetchOr } from '#lib/client/upload.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { Button, type ButtonVariant } from '#lib/components/ui/button/index.js';
	import type { RedactedPhoto } from '#lib/server/api.js';

	let {
		photo,
		onhidden,
		variant = 'ghost',
		class: className = 'h-8 gap-1 px-2 text-sm'
	}: {
		photo: { id: number; url: string; /** a drawing: it becomes a plain photo */ scene?: boolean };
		/** the photo as it is now; without it the page's data is read again */
		onhidden?: (now: RedactedPhoto) => void;
		variant?: ButtonVariant;
		class?: string;
	} = $props();

	// As fractions of the photo's width and height, like the API takes them.
	type Box = { key: number; x: number; y: number; w: number; h: number };
	const MAX = 20;
	const LEAST = 0.01; // a tap is not a box
	const STEP = 0.01;

	let mounted = $state(false);
	onMount(() => (mounted = true));
	let open = $state(false);
	let asking = $state(false);
	let saving = $state(false);
	let error = $state('');
	let loaded = $state(false);
	let boxes = $state<Box[]>([]);
	let nextKey = 0;
	let canvas: HTMLDivElement | undefined = $state();
	const parts = $derived(boxes.length === 1 ? 'this part' : `these ${boxes.length} parts`);

	function start() {
		boxes = [];
		error = '';
		loaded = false;
		open = true;
	}

	const within = (n: number, least: number, most: number) => Math.min(Math.max(n, least), most);
	/** Where on the photo the pointer is. */
	function at(e: PointerEvent) {
		const r = canvas!.getBoundingClientRect();
		return { x: within((e.clientX - r.left) / r.width, 0, 1), y: within((e.clientY - r.top) / r.height, 0, 1) };
	}

	let drag: { what: 'new' | 'move' | 'size'; key: number; x: number; y: number; was: Box } | null = null;
	function press(e: PointerEvent, what: 'new' | 'move' | 'size', box?: Box) {
		if (drag || saving || !loaded || (e.pointerType === 'mouse' && e.button !== 0)) return;
		if (what === 'new' && boxes.length >= MAX) return;
		e.stopPropagation();
		const p = at(e);
		if (!box) {
			boxes.push({ key: nextKey++, x: p.x, y: p.y, w: 0, h: 0 });
			box = boxes[boxes.length - 1];
		}
		drag = { what, key: box.key, ...p, was: { ...box } };
		canvas!.setPointerCapture(e.pointerId);
	}
	function pull(e: PointerEvent) {
		const b = drag && boxes.find((x) => x.key === drag!.key);
		if (!drag || !b) return;
		const p = at(e);
		if (drag.what === 'move') {
			b.x = within(drag.was.x + p.x - drag.x, 0, 1 - b.w);
			b.y = within(drag.was.y + p.y - drag.y, 0, 1 - b.h);
		} else if (drag.what === 'size') {
			b.w = within(drag.was.w + p.x - drag.x, LEAST, 1 - b.x);
			b.h = within(drag.was.h + p.y - drag.y, LEAST, 1 - b.y);
		} else {
			b.x = Math.min(p.x, drag.x);
			b.y = Math.min(p.y, drag.y);
			b.w = Math.abs(p.x - drag.x);
			b.h = Math.abs(p.y - drag.y);
		}
	}
	function release() {
		if (drag?.what === 'new') boxes = boxes.filter((b) => b.key !== drag!.key || (b.w >= LEAST && b.h >= LEAST));
		drag = null;
	}

	async function add() {
		boxes.push({ key: nextKey++, x: 0.35, y: 0.45, w: 0.3, h: 0.1 });
		const key = boxes[boxes.length - 1].key;
		await tick();
		canvas?.querySelector<HTMLElement>(`[data-box="${key}"]`)?.focus();
	}
	function nudge(e: KeyboardEvent, b: Box) {
		const d = { ArrowLeft: [-STEP, 0], ArrowRight: [STEP, 0], ArrowUp: [0, -STEP], ArrowDown: [0, STEP] }[e.key];
		if (!d || saving) return;
		e.preventDefault();
		if (e.shiftKey) {
			b.w = within(b.w + d[0], LEAST, 1 - b.x);
			b.h = within(b.h + d[1], LEAST, 1 - b.y);
		} else {
			b.x = within(b.x + d[0], 0, 1 - b.w);
			b.y = within(b.y + d[1], 0, 1 - b.h);
		}
	}

	async function save() {
		asking = false;
		saving = true;
		error = '';
		const res = await fetchOr(`/photos/${photo.id}/redact`, {
			method: 'POST',
			headers: { 'content-type': 'application/json', 'x-a09f-upload': '1' },
			body: JSON.stringify({ areas: boxes.map(({ x, y, w, h }) => ({ x, y, w, h })) })
		});
		const now = (await res.json().catch(() => ({}))) as RedactedPhoto & { message?: string };
		if (!res.ok) {
			saving = false;
			error = now.message ?? 'The photo was not changed. Please try again.';
			return;
		}
		const many = boxes.length;
		if (onhidden) onhidden(now);
		else await invalidateAll();
		saving = false;
		open = false;
		toast.success(many === 1 ? 'The part is hidden.' : `${many} parts are hidden.`);
	}
</script>

{#if mounted}
	<Button type="button" {variant} class={className} onclick={start}><Icon.HidePart class="size-4" aria-hidden="true" /> Hide parts</Button>
{/if}

<Dialog.Root {open} onOpenChange={(o) => !saving && (open = o)}>
	<Dialog.Content showCloseButton={false} class="max-h-[95svh] overflow-y-auto p-4 sm:max-w-3xl">
		<Dialog.Header>
			<Dialog.Title class="text-xl">Hide parts of the photo</Dialog.Title>
			<Dialog.Description class="text-base">Drag over what nobody should see: a number plate, a VIN, a face. Drag a box to move it, its corner to change its size.</Dialog.Description>
		</Dialog.Header>
		{#if error}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}
		<div class="bg-muted grid min-h-40 place-items-center overflow-hidden rounded-md border" aria-busy={!loaded || saving}>
			<!-- As large as the photo itself, so that a box's place on it is its place on the photo. -->
			<div
				bind:this={canvas}
				role="group"
				aria-label="The photo, with the parts to hide"
				class="relative touch-none select-none {loaded ? 'cursor-crosshair' : ''}"
				onpointerdown={(e) => press(e, 'new')}
				onpointermove={pull}
				onpointerup={release}
				onpointercancel={release}
			>
				<img src={photo.url} alt="" draggable="false" class="block max-h-[55svh] w-auto max-w-full" onload={() => (loaded = true)} onerror={() => (error = 'The photo could not be loaded.')} />
				{#each boxes as b, i (b.key)}
					<div
						data-box={b.key}
						role="button"
						tabindex="0"
						aria-label={`Part ${i + 1} of ${boxes.length} to hide. Arrow keys move it, with Shift they change its size.`}
						class="focus-visible:ring-ring absolute cursor-move bg-[#22262b] outline-2 outline-white focus-visible:ring-4"
						style:left={`${b.x * 100}%`}
						style:top={`${b.y * 100}%`}
						style:width={`${b.w * 100}%`}
						style:height={`${b.h * 100}%`}
						onpointerdown={(e) => press(e, 'move', b)}
						onkeydown={(e) => nudge(e, b)}
					>
						<!-- The corner: small to see, large enough for a finger. -->
						<span class="absolute -right-5 -bottom-5 grid size-10 cursor-nwse-resize place-items-center" aria-hidden="true" onpointerdown={(e) => press(e, 'size', b)}>
							<span class="border-foreground/60 size-4 border bg-white"></span>
						</span>
					</div>
				{/each}
			</div>
		</div>
		<div class="flex flex-wrap items-center gap-2">
			<Button type="button" variant="outline" class="h-10 text-base" disabled={!loaded || saving || boxes.length >= MAX} onclick={add}><Icon.Create data-icon="inline-start" class="size-4" aria-hidden="true" /> Add a box</Button>
			<Button type="button" variant="outline" class="h-10 text-base" disabled={!boxes.length || saving} onclick={() => boxes.pop()}><Icon.Undo data-icon="inline-start" class="size-4" aria-hidden="true" /> Undo</Button>
			<!-- A line of its own on a phone: if it came and went with its length, the photo would shift under the finger. -->
			<p class="text-muted-foreground w-full text-sm sm:w-auto" role="status">{boxes.length ? `${boxes.length} ${boxes.length === 1 ? 'part' : 'parts'} marked` : 'Nothing marked yet'}</p>
		</div>
		<Dialog.Footer>
			<Button type="button" variant="ghost" class="h-11 text-base" disabled={saving} onclick={() => (open = false)}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
			<Button type="button" class="h-11 text-base" disabled={!boxes.length || saving} onclick={() => (asking = true)}><Icon.HidePart data-icon="inline-start" class="size-5" aria-hidden="true" /> {saving ? 'Hiding…' : 'Hide'}</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<AlertDialog.Root bind:open={asking}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Hide {parts} for good?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">
				The photo is changed for everyone and the old one is deleted. This cannot be undone.{photo.scene ? ' It becomes a plain photo: the drawing on it can no longer be edited.' : ''} Someone who saved the photo before still has it.
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action class="h-11 text-base" onclick={save}><Icon.HidePart class="size-5" aria-hidden="true" /> Hide</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
