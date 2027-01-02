/** Calibrations of a tool's units: how they are said, and when the next one is. */
import { dayAfter } from '#lib/receipts.js';

export const FOUND = [
	{ value: 'within', label: 'Within its limits' },
	{ value: 'outside', label: 'Outside its limits' }
] as const;

export const CALIBRATION_LENGTHS = [
	{ label: '6 months', months: 6 },
	{ label: '1 year', months: 12 },
	{ label: '2 years', months: 24 }
];

/** "Found within its limits, adjusted", or "" when nobody said. */
export function foundText(c: { found?: string; adjusted?: boolean }): string {
	const found = c.found === 'within' ? 'Found within its limits' : c.found === 'outside' ? 'Found outside its limits' : '';
	return c.adjusted ? (found ? `${found}, adjusted` : 'Adjusted') : found;
}

/** The next one, as long after `day` as the last time; "" when none was planned. */
export function nextDue(day: string, last?: { calibrated_on: string; due_on?: string }): string {
	if (!day || !last?.due_on) return '';
	for (let months = 1; months <= 60; months++) if (dayAfter(last.calibrated_on, { months }) === last.due_on) return dayAfter(day, { months });
	const days = Math.round((Date.parse(last.due_on) - Date.parse(last.calibrated_on)) / 86_400_000);
	return dayAfter(day, { days });
}
