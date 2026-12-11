/**
 * A workshop's inventory ("assets" in the code, "Inventory" on the site):
 * labels and icons shared by the pages. The rules live in the Go API.
 */
import * as Icon from '#lib/icons.js';

export type AssetKind = 'device' | 'tool' | 'part';
export type DeviceStatus = 'received' | 'diagnosing' | 'in_repair' | 'testing' | 'done';

export const KINDS: { value: AssetKind; label: string; plural: string; hint: string; icon: typeof Icon.Device }[] = [
	{ value: 'device', label: 'Device', plural: 'Devices', hint: 'Something you are repairing or restoring', icon: Icon.Device },
	{ value: 'tool', label: 'Tool', plural: 'Tools', hint: 'Instruments and tools of the workshop', icon: Icon.Tool },
	{ value: 'part', label: 'Part', plural: 'Parts', hint: 'Components in stock (only members see these)', icon: Icon.Part }
];

export const kindOf = (k: string) => KINDS.find((x) => x.value === k) ?? KINDS[0];

export const STATUSES: { value: DeviceStatus; label: string }[] = [
	{ value: 'received', label: 'Received' },
	{ value: 'diagnosing', label: 'Diagnosing' },
	{ value: 'in_repair', label: 'In repair' },
	{ value: 'testing', label: 'Testing' },
	{ value: 'done', label: 'Done' }
];

export const statusLabel = (s: string | undefined) => STATUSES.find((x) => x.value === s)?.label ?? '';

/** "Grundig · 5040 W/3D · 1957" */
export function assetSubtitle(a: { brand: string; model: string; year: number | null }): string {
	return [a.brand, a.model, a.year ? String(a.year) : ''].filter(Boolean).join(' · ');
}
