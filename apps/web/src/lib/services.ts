import type { ServiceCategory } from '#lib/server/api.js';

/** The kinds of service, in the order the form offers them; those marked are trades of a vehicle only. */
export const SERVICE_CATEGORIES: { value: ServiceCategory; label: string; field?: 'vehicle' }[] = [
	{ value: 'bodywork', label: 'Bodywork', field: 'vehicle' },
	{ value: 'paint', label: 'Paint', field: 'vehicle' },
	{ value: 'engine', label: 'Engine', field: 'vehicle' },
	{ value: 'electrical', label: 'Electrical', field: 'vehicle' },
	{ value: 'upholstery', label: 'Upholstery', field: 'vehicle' },
	{ value: 'machining', label: 'Machining', field: 'vehicle' },
	{ value: 'calibration', label: 'Calibration' },
	{ value: 'repair', label: 'Repair' },
	{ value: 'restoration', label: 'Restoration' },
	{ value: 'testing', label: 'Testing' },
	{ value: 'modification', label: 'Modification' },
	{ value: 'other', label: 'Other' }
];

/** The kinds there are in a field of work ('' or both: every one of them, for the lists that show both). */
export const serviceCategoriesFor = (field: string) => (field === 'electronics' ? SERVICE_CATEGORIES.filter((c) => !c.field) : SERVICE_CATEGORIES);

export function serviceCategoryLabel(c: string): string {
	return SERVICE_CATEGORIES.find((x) => x.value === c)?.label ?? 'Other';
}
