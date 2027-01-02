<!--
  One printed label for a bag, 63.5 × 38.1 mm: its number, readable from
  across the shelf, the QR code that opens it, what is in it and where that
  goes. Printed before there is anything in the bag: lines to write on.
-->
<script lang="ts">
	let { qr, number, name = '', where = '', vehicle }: { qr: string; number: number; name?: string; where?: string; vehicle: string } = $props();
</script>

<div class="bag-label">
	<div class="bag-label-side">
		<!-- eslint-disable-next-line svelte/no-at-html-tags -- our own SVG, drawn on the server from the bag's address -->
		<div class="bag-label-qr">{@html qr}</div>
	</div>
	<div class="bag-label-text">
		<p class="bag-label-number" class:bag-label-long={number > 999}>{number}</p>
		{#if name}
			<p class="bag-label-name">{name}</p>
			{#if where}<p class="bag-label-sub">{where}</p>{/if}
		{:else}
			<p class="bag-label-line"></p>
			<p class="bag-label-line"></p>
		{/if}
		<p class="bag-label-sub">{vehicle}</p>
	</div>
</div>

<style>
	.bag-label {
		box-sizing: border-box;
		width: 63.5mm;
		height: 38.1mm;
		padding: 2.5mm;
		display: flex;
		gap: 2.5mm;
		align-items: center;
		background: #fff;
		color: #000;
		overflow: hidden;
		font-family: system-ui, sans-serif;
		break-inside: avoid;
	}
	.bag-label-side {
		flex: none;
	}
	.bag-label-qr {
		width: 26mm;
		height: 26mm;
	}
	.bag-label-text {
		min-width: 0;
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 0.8mm;
	}
	.bag-label-number {
		font-size: 30pt;
		font-weight: 800;
		line-height: 1;
		font-variant-numeric: tabular-nums;
	}
	.bag-label-long {
		font-size: 22pt;
	}
	.bag-label-name {
		font-size: 9pt;
		font-weight: 700;
		line-height: 1.15;
		display: -webkit-box;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		-webkit-box-orient: vertical;
		overflow: hidden;
		overflow-wrap: anywhere;
	}
	.bag-label-sub {
		font-size: 7pt;
		line-height: 1.2;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.bag-label-line {
		height: 5.5mm;
		border-bottom: 0.25mm solid #000;
	}
</style>
