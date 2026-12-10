const compact = new Intl.NumberFormat('en', { notation: 'compact', maximumFractionDigits: 1 });

/** Short counts for tabs and badges: 20, 999, 1.2k, 12k, 1.5m. */
export function compactCount(n: number): string {
	return compact.format(n).toLowerCase();
}
