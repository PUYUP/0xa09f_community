const compact = new Intl.NumberFormat('en', { notation: 'compact', maximumFractionDigits: 1 });

/** Short counts for tabs and badges: 20, 999, 1.2k, 12k, 1.5m. */
export function compactCount(n: number): string {
	return compact.format(n).toLowerCase();
}

const relative = new Intl.RelativeTimeFormat('en', { numeric: 'auto' });

/** "just now", "5 minutes ago", "yesterday", "3 weeks ago" */
export function timeAgo(iso: string, now = Date.now()): string {
	const seconds = Math.round((new Date(iso).getTime() - now) / 1000);
	const abs = Math.abs(seconds);
	if (abs < 45) return 'just now';
	for (const [unit, size] of [['minute', 60], ['hour', 3600], ['day', 86400], ['week', 604800], ['month', 2629800], ['year', 31557600]] as const) {
		const next = unit === 'year' ? Infinity : { minute: 3600, hour: 86400, day: 604800, week: 2629800, month: 31557600 }[unit];
		if (abs < next) return relative.format(Math.round(seconds / size), unit);
	}
	return relative.format(Math.round(seconds / 31557600), 'year');
}
