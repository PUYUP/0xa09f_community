/**
 * The two fields of work, kept apart: electronics and vehicles. Repairs and
 * projects are one of them; tools and parts may be for both. What only
 * vehicles have is in lib/vehicle. The rules live in the Go API (fields.go).
 */
import * as Icon from '#lib/icons.js';

export type WorkField = 'electronics' | 'vehicle';
export type Field = WorkField | 'both';
export const isWorkField = (v: unknown): v is WorkField => v === 'electronics' || v === 'vehicle';

/** What a workshop can work on. */
export const WORK_FIELDS: { value: WorkField; label: string; hint: string; icon: typeof Icon.Device }[] = [
	{ value: 'electronics', label: 'Electronics', hint: 'Radios, amplifiers, consoles, instruments, your own builds', icon: Icon.Electronics },
	{ value: 'vehicle', label: 'Vehicles', hint: 'Restoring and repairing cars, motorcycles and the like', icon: Icon.Car }
];

const LABELS: Record<Field, { label: string; icon: typeof Icon.Device }> = {
	electronics: { label: 'Electronics', icon: Icon.Electronics },
	vehicle: { label: 'Vehicles', icon: Icon.Car },
	both: { label: 'Electronics and vehicles', icon: Icon.BothFields }
};
/** The mark of a tool or part, a workshop or a model: which field it is for. */
export const fieldOf = (f: string | undefined) => LABELS[f as Field] ?? LABELS.electronics;

export const vehiclesOnly = (fields: string[] | undefined) => fields?.length === 1 && fields[0] === 'vehicle';
/** "an electronics workshop", for a sentence about it. */
export const workshopKind = (fields: string[] | undefined) =>
	worksOnBoth(fields) ? 'a workshop for electronics and vehicles' : vehiclesOnly(fields) ? 'a workshop for cars and motorcycles' : 'an electronics workshop';
export const worksOnBoth = (fields: string[] | undefined) => (fields?.length ?? 0) > 1;
