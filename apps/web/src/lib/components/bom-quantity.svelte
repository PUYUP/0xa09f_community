<!--
  How many of a part a project needs, as [-] value [+]. It saves by itself:
  a short pause after the last tap or edit, so tapping + five times is one
  save. The number can also be typed. Without JavaScript the - and + buttons
  submit the form (step -1 / +1) and Enter in the box saves what is typed.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';

	let { lineId, needed, name }: { lineId: number; needed: number; name: string } = $props();

	const MAX = 100000;
	let value = $derived(needed);
	let form: HTMLFormElement;
	let timer: ReturnType<typeof setTimeout> | undefined;

	function schedule() {
		clearTimeout(timer);
		timer = setTimeout(() => {
			if (value !== needed) form.requestSubmit();
		}, 600);
	}
	function step(e: MouseEvent, by: number) {
		e.preventDefault();
		value = Math.min(MAX, Math.max(1, (value || 1) + by));
		schedule();
	}
	function typed(e: Event) {
		const n = Math.trunc(Number((e.currentTarget as HTMLInputElement).value));
		if (!Number.isFinite(n) || n < 1) return;
		value = Math.min(MAX, n);
		schedule();
	}
</script>

<form
	bind:this={form}
	method="POST"
	action="?tab=parts&/setBom"
	use:enhance={() => async ({ update }) => update({ reset: false, invalidateAll: true })}
>
	<input type="hidden" name="line_id" value={lineId} />
	<!-- Enter in the box submits this one (no step), not the - button. -->
	<button type="submit" class="sr-only" tabindex="-1" aria-hidden="true"></button>
	<div class="border-input flex h-10 w-fit items-center rounded-full border px-1">
		<button type="submit" name="step" value="-1" class="hover:bg-muted grid size-7 shrink-0 place-items-center rounded-full sm:size-8 disabled:opacity-40" aria-label={`One fewer ${name}`} disabled={value <= 1} onclick={(e) => step(e, -1)}>
			<Icon.StockOut class="size-4" aria-hidden="true" />
		</button>
		<input
			name="quantity"
			type="number"
			inputmode="numeric"
			min="1"
			max={MAX}
			{value}
			oninput={typed}
			onblur={(e) => ((e.currentTarget as HTMLInputElement).value = String(value))}
			aria-label={`How many ${name} are needed`}
			class="w-9 sm:w-12 [appearance:textfield] bg-transparent text-center text-base font-semibold tabular-nums outline-none focus-visible:ring-2 focus-visible:ring-ring rounded [&::-webkit-inner-spin-button]:appearance-none [&::-webkit-outer-spin-button]:appearance-none"
		/>
		<button type="submit" name="step" value="1" class="hover:bg-muted grid size-7 shrink-0 place-items-center rounded-full sm:size-8 disabled:opacity-40" aria-label={`One more ${name}`} disabled={value >= MAX} onclick={(e) => step(e, 1)}>
			<Icon.Create class="size-4" aria-hidden="true" />
		</button>
	</div>
</form>
