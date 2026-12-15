import type { ServiceCategory } from '#lib/server/api.js';

/** The kinds of service, in the order the form offers them. */
export const SERVICE_CATEGORIES: { value: ServiceCategory; label: string }[] = [
	{ value: 'calibration', label: 'Calibration' },
	{ value: 'repair', label: 'Repair' },
	{ value: 'restoration', label: 'Restoration' },
	{ value: 'testing', label: 'Testing' },
	{ value: 'modification', label: 'Modification' },
	{ value: 'other', label: 'Other' }
];

export function serviceCategoryLabel(c: string): string {
	return SERVICE_CATEGORIES.find((x) => x.value === c)?.label ?? 'Other';
}
