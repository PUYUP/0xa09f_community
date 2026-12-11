<!--
  One printed label, 63.5 × 38.1 mm (Avery L7160 / 3 × 7 on A4, and most
  label printers): the QR code that opens the item's page, its name, brand
  and model, its number and the workshop. Black on white, sized in mm.
-->
<script lang="ts">
	let { qr, name, subtitle, number, workshop }: { qr: string; name: string; subtitle: string; number: number; workshop: string } = $props();
</script>

<div class="asset-label">
	<!-- eslint-disable-next-line svelte/no-at-html-tags -- our own SVG, drawn on the server from the item's address -->
	<div class="asset-label-qr">{@html qr}</div>
	<div class="asset-label-text">
		<p class="asset-label-name">{name}</p>
		{#if subtitle}<p class="asset-label-sub">{subtitle}</p>{/if}
		<p class="asset-label-meta"><strong>#{number}</strong> · {workshop}</p>
	</div>
</div>

<style>
	.asset-label {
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
	.asset-label-qr {
		flex: none;
		width: 30mm;
		height: 30mm;
	}
	.asset-label-text {
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 1mm;
	}
	.asset-label-name {
		font-size: 10pt;
		font-weight: 700;
		line-height: 1.15;
		display: -webkit-box;
		-webkit-line-clamp: 3;
		line-clamp: 3;
		-webkit-box-orient: vertical;
		overflow: hidden;
		overflow-wrap: anywhere;
	}
	.asset-label-sub,
	.asset-label-meta {
		font-size: 7pt;
		line-height: 1.2;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
</style>
