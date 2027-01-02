/**
 * A workshop's items ("assets" in the code; Repairs, Projects, Tools and Parts
 * on the site): labels and icons shared by the pages. The rules live in the Go API.
 */
import * as Icon from '#lib/icons.js';
import { vehicleTypeOf } from '#lib/vehicle/types.js';

export type AssetKind = 'device' | 'project' | 'tool' | 'part';
export type DeviceStatus = 'received' | 'diagnosing' | 'waiting_parts' | 'in_repair' | 'testing' | 'done';
export type ProjectStatus = 'idea' | 'waiting_parts' | 'breadboard' | 'building' | 'testing' | 'working';

export const KINDS: { value: AssetKind; label: string; plural: string; hint: string; icon: typeof Icon.Device }[] = [
	{ value: 'device', label: 'Device', plural: 'Devices', hint: 'Something you are repairing or restoring', icon: Icon.Device },
	{ value: 'project', label: 'Project', plural: 'Projects', hint: 'Something you are building: an Arduino gadget, a kit', icon: Icon.Project },
	{ value: 'tool', label: 'Tool', plural: 'Tools', hint: 'Instruments and tools of the workshop', icon: Icon.Tool },
	{ value: 'part', label: 'Part', plural: 'Parts', hint: 'Components in stock (only members see these)', icon: Icon.Part }
];

/** A vehicle (its vehicle_type given) has its own name and icon: "Car", not "Device". */
export function kindOf(k: string, vehicle?: string) {
	const kind = KINDS.find((x) => x.value === k) ?? KINDS[0];
	if (!vehicle) return kind;
	const v = vehicleTypeOf(vehicle);
	return { ...kind, label: v.label, icon: v.icon };
}
/** An item in a sentence ("this car", "this device", "this tool"). */
export const itemWord = (k: string, vehicle?: string) => (vehicle === 'other' ? 'vehicle' : kindOf(k, vehicle).label.toLowerCase());
/** The Logbook's ?kind= (the sections' names) and the kind of item each keeps. */
export const LOG_KINDS = { repairs: 'device', projects: 'project', tools: 'tool' } as const;
export type LogKind = keyof typeof LOG_KINDS;
/** What a logbook entry is about, as the sections name it: Repair, Project or Tool. */
export const jobLabel = (k: string) => ({ device: 'Repair', project: 'Project', tool: 'Tool' })[k] ?? kindOf(k).label;

/** A device's repair. */
export const STATUSES: { value: DeviceStatus; label: string }[] = [
	{ value: 'received', label: 'Received' },
	{ value: 'diagnosing', label: 'Diagnosing' },
	{ value: 'waiting_parts', label: 'Awaiting parts' },
	{ value: 'in_repair', label: 'In repair' },
	{ value: 'testing', label: 'Testing' },
	{ value: 'done', label: 'Done' }
];

/** A project's build ("Awaiting parts" can come at any time: parts often take a while). */
export const PROJECT_STATUSES: { value: ProjectStatus; label: string }[] = [
	{ value: 'idea', label: 'Idea' },
	{ value: 'waiting_parts', label: 'Awaiting parts' },
	{ value: 'breadboard', label: 'Breadboard' },
	{ value: 'building', label: 'Building' },
	{ value: 'testing', label: 'Testing' },
	{ value: 'working', label: 'Working' }
];

/** The statuses of a kind (devices: repair, projects: build; others none). */
export const statusesFor = (kind: string, vehicle?: string): { value: string; label: string }[] =>
	kind === 'device' ? STATUSES : kind !== 'project' ? [] : vehicle ? PROJECT_STATUSES.filter((s) => s.value !== 'breadboard') : PROJECT_STATUSES;

/** Repairs and projects have one; tools and parts do not. */
export const hasStatus = (kind: string) => kind === 'device' || kind === 'project';

/** "Repair status" or "Build status". */
export const statusTitle = (kind: string) => (kind === 'project' ? 'Build status' : 'Repair status');

/** The last status: done (repaired) or working (built). */
export const isFinished = (status: string | undefined) => status === 'done' || status === 'working';

export const statusLabel = (s: string | undefined) => [...STATUSES, ...PROJECT_STATUSES].find((x) => x.value === s)?.label ?? '';

/** "Grundig · 5040 W/3D · 1957", "BMW · 325i · E30 · 1988" */
export function assetSubtitle(a: { brand: string; model: string; generation?: string; year: number | null }): string {
	return [a.brand, a.model, a.generation, a.year ? String(a.year) : ''].filter(Boolean).join(' · ');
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

/** Where an item's page lives: each kind has its own section. */
export type Section = 'repairs' | 'projects' | 'tools' | 'parts';
export const SECTION_KIND: Record<Section, AssetKind> = { repairs: 'device', projects: 'project', tools: 'tool', parts: 'part' };
export const sectionOf = (kind: string): Section => (kind === 'device' ? 'repairs' : kind === 'project' ? 'projects' : kind === 'part' ? 'parts' : 'tools');
export const SECTION_LABEL: Record<Section, string> = { repairs: 'Repairs', projects: 'Projects', tools: 'Tools', parts: 'Parts' };
/** The address of an item's page. */
export const itemHref = (slug: string, kind: string, id: number | string) => `/w/${slug}/${sectionOf(kind)}/${id}`;
