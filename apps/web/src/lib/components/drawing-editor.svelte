<!--
  The drawing editor, full screen: a sketch, a photo to draw on, or a drawing
  to change. Excalidraw is loaded the first time it opens (it is large), with
  its fonts from this site. Save hands the picture (PNG) and the scene (to
  edit it again) to the page; Cancel asks first when something was drawn.
  Follows the site's theme while drawing; the picture is always on white.
-->
<script lang="ts">
	import { onDestroy, tick } from 'svelte';
	import { toast } from 'svelte-sonner';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Icon from '#lib/icons.js';
	import type { DrawingHandle, DrawingResult, DrawingStart } from '#lib/drawing/excalidraw-mount.js';

	let {
		open = $bindable(false),
		title = 'Drawing',
		start,
		onsave
	}: {
		open?: boolean;
		title?: string;
		/** what it starts from; a promise while it loads (a photo, a saved scene) */
		start: DrawingStart | (() => Promise<DrawingStart>) | null;
		onsave: (r: DrawingResult) => Promise<void>;
	} = $props();

	let host: HTMLDivElement | undefined = $state();
	let handle: DrawingHandle | null = null;
	let loading = $state(false);
	let failed = $state('');
	let saving = $state(false);
	let leaving = $state(false);

	const dark = () => {
		const c = document.documentElement.classList;
		return c.contains('dark') || (c.contains('system') && matchMedia('(prefers-color-scheme: dark)').matches);
	};

	async function show() {
		if (import.meta.env.SSR) return;
		loading = true;
		failed = '';
		try {
			(window as unknown as { EXCALIDRAW_ASSET_PATH: string }).EXCALIDRAW_ASSET_PATH = '/excalidraw/';
			const [{ mountDrawing }, begin] = await Promise.all([
				import('#lib/drawing/excalidraw-mount.js'),
				typeof start === 'function' ? start() : Promise.resolve(start ?? {})
			]);
			await tick();
			if (!open || !host) return;
			handle = mountDrawing(host, begin, { theme: dark() ? 'dark' : 'light' });
		} catch (e) {
			failed = e instanceof Error ? e.message : 'The drawing could not be opened.';
		} finally {
			loading = false;
		}
	}
	function close() {
		handle?.destroy();
		handle = null;
		leaving = false;
		open = false;
	}
	function cancel() {
		if (handle?.changed()) leaving = true;
		else close();
	}
	async function save() {
		if (!handle) return;
		saving = true;
		try {
			const r = await handle.result();
			if (!r) {
				toast.error('Draw something first.');
				return;
			}
			await onsave(r);
			close();
		} catch (e) {
			toast.error(e instanceof Error ? e.message : 'The drawing was not saved. Please try again.');
		} finally {
			saving = false;
		}
	}

	// Opening mounts the editor; the page behind does not scroll meanwhile.
	$effect(() => {
		if (!open) return;
		show();
		const overflow = document.body.style.overflow;
		document.body.style.overflow = 'hidden';
		return () => {
			document.body.style.overflow = overflow;
		};
	});
	onDestroy(() => handle?.destroy());
</script>

{#if open}
	<div class="bg-background fixed inset-0 z-[60] flex flex-col" role="dialog" aria-modal="true" aria-labelledby="drawing-title">
		<div class="flex items-center gap-2 border-b px-3 py-2 pt-[max(0.5rem,env(safe-area-inset-top))]">
			<Button type="button" variant="ghost" class="h-10 px-3 text-base" onclick={cancel} disabled={saving}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
			<h2 id="drawing-title" class="min-w-0 flex-1 truncate text-center text-base font-semibold">{title}</h2>
			<Button type="button" class="h-10 px-4 text-base" onclick={save} disabled={saving || loading || !!failed}><Icon.Selected data-icon="inline-start" class="size-5" aria-hidden="true" /> {saving ? 'Saving…' : 'Save'}</Button>
		</div>
		<div class="relative min-h-0 flex-1">
			<div bind:this={host} class="absolute inset-0"></div>
			{#if loading}<p class="text-muted-foreground absolute inset-0 grid place-items-center text-base">Opening the drawing…</p>{/if}
			{#if failed}<p class="text-destructive absolute inset-0 grid place-items-center p-6 text-center text-base" role="alert">{failed}</p>{/if}
		</div>
	</div>
{/if}

<AlertDialog.Root bind:open={leaving}>
	<AlertDialog.Content class="z-[70]">
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Leave without saving?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">What you drew is not kept.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Keep drawing</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={close}><Icon.Delete class="size-5" aria-hidden="true" />Leave</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
