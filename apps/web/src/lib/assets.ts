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

/** The condition of one physical unit of a tool. */
export type UnitCondition = 'working' | 'needs_calibration' | 'partly_working' | 'broken' | 'in_repair' | 'retired';

export const CONDITIONS: { value: UnitCondition; label: string; dot: string }[] = [
	{ value: 'working', label: 'Working', dot: 'bg-green-600' },
	{ value: 'needs_calibration', label: 'Needs calibration', dot: 'bg-amber-500' },
	{ value: 'partly_working', label: 'Partly working', dot: 'bg-amber-500' },
	{ value: 'broken', label: 'Broken', dot: 'bg-red-600' },
	{ value: 'in_repair', label: 'In repair', dot: 'bg-blue-600' },
	{ value: 'retired', label: 'Retired', dot: 'bg-zinc-400' }
];

export const conditionOf = (c: string) => CONDITIONS.find((x) => x.value === c) ?? CONDITIONS[0];
