/** What only vehicles have: the kinds of vehicle and how distances read. The rules live in the Go API (vehicle_details.go). */
import * as Icon from '#lib/icons.js';

export type VehicleType = 'car' | 'motorcycle' | 'other';
export type DistanceUnit = 'km' | 'mi';
export type Distance = { value: number; unit: DistanceUnit };

export const VEHICLE_TYPES: { value: VehicleType; label: string; hint: string; icon: typeof Icon.Device }[] = [
	{ value: 'car', label: 'Car', hint: 'Also a van or a pickup', icon: Icon.Car },
	{ value: 'motorcycle', label: 'Motorcycle', hint: 'Also a scooter or a moped', icon: Icon.Motorcycle },
	{ value: 'other', label: 'Other vehicle', hint: 'A tractor, a trailer, a bicycle', icon: Icon.OtherVehicle }
];
export const vehicleTypeOf = (v: string | undefined) => VEHICLE_TYPES.find((t) => t.value === v) ?? VEHICLE_TYPES[2];

export const DISTANCE_UNITS: { value: DistanceUnit; label: string }[] = [
	{ value: 'km', label: 'Kilometers' },
	{ value: 'mi', label: 'Miles' }
];

/** An odometer reading as typed: "82400", "82,400", "82 400". null: nothing typed; NaN: not one. */
export function parseOdometer(typed: unknown): number | null {
	const t = String(typed ?? '').trim();
	if (!t) return null;
	if (/^\d{1,3}([.,\s]\d{3})+$/.test(t)) return Number(t.replace(/\D/g, ''));
	return /^\d{1,7}$/.test(t) ? Number(t) : NaN;
}

/** "82,400 km" */
export const distanceText = (d: Distance) => `${d.value.toLocaleString('en-US')} ${d.unit}`;

/**
 * What to say under an odometer reading that does not fit the latest one in
 * the logbook ('' when it does). Only a hint: instruments are swapped, and go
 * back to zero. `day` is the day of the work (YYYY-MM-DD; '' today).
 */
export function odometerHint(typed: number | null, unit: string, day: string, last: (Distance & { on: string }) | undefined): string {
	if (typed === null || !last || unit !== last.unit) return '';
	const lastDay = last.on.slice(0, 10);
	const when = new Date(last.on).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
	if ((!day || day >= lastDay) && typed < last.value) return `Lower than the ${distanceText(last)} of ${when}. Right if the instrument was replaced or reset.`;
	if (day && day < lastDay && typed > last.value) return `Higher than the ${distanceText(last)} of ${when}, which is later. Right if the instrument was replaced or reset.`;
	return '';
}

/** The numbers that say which vehicle it is. The API sends them to the workshop's people only. */
export type VehicleIdentity = { plate: string; vin: string; engine_no: string; gearbox_no: string; body_no: string; other: string };

/** In the order they are asked and shown. A motorcycle's number is on its frame. */
export const identityFields = (type: string | undefined): { key: keyof VehicleIdentity; label: string; max: number }[] => [
	{ key: 'plate', label: 'Number plate', max: 30 },
	{ key: 'vin', label: type === 'motorcycle' ? 'VIN or frame number' : 'VIN or chassis number', max: 80 },
	{ key: 'engine_no', label: 'Engine number', max: 80 },
	{ key: 'gearbox_no', label: 'Gearbox number', max: 80 },
	{ key: 'body_no', label: 'Body number', max: 80 },
	{ key: 'other', label: 'Other numbers', max: 500 }
];
