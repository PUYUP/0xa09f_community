/**
 * The jobs inside a repair or project, how long work took, and what it cost:
 * labels shared by the pages. The rules live in the Go API (jobs.go, costs.go).
 */
import * as Icon from '#lib/icons.js';
import type { CostKind, CostSum, Job, JobStatus, Money } from '#lib/server/api.js';

export const JOB_STATUSES: { value: JobStatus; label: string; dot: string }[] = [
	{ value: 'todo', label: 'To do', dot: 'bg-zinc-400' },
	{ value: 'in_progress', label: 'In progress', dot: 'bg-primary' },
	{ value: 'waiting', label: 'Waiting', dot: 'bg-amber-500' },
	{ value: 'done', label: 'Done', dot: 'bg-green-600' },
	{ value: 'not_needed', label: 'Not needed', dot: 'bg-zinc-400' }
];
export const jobStatusOf = (s: string) => JOB_STATUSES.find((x) => x.value === s) ?? JOB_STATUSES[0];

/** "3 of 7 jobs" */
export const jobsDone = (done = 0, total = 0) => `${done} of ${total} ${total === 1 ? 'job' : 'jobs'} done`;

/** Jobs an entry, a part or a cost can be for: those still going first. */
export const openFirst = (jobs: Job[] | undefined): Job[] => {
	const over = (j: Job) => j.status === 'done' || j.status === 'not_needed';
	return [...(jobs ?? []).filter((j) => !over(j)), ...(jobs ?? []).filter(over)];
};

/** 150 is "2 h 30 min". */
export function hoursText(minutes: number): string {
	const h = Math.floor(minutes / 60), m = minutes % 60;
	return [h ? `${h.toLocaleString('en-US')} h` : '', m || !h ? `${m} min` : ''].filter(Boolean).join(' ');
}

/** The two boxes of "Time spent" as minutes: 1.5 hours is 90. Not a number: -1 (the API says what is wrong). */
export function minutesOf(hours: unknown, minutes: unknown): number {
	const n = (v: unknown) => Number(String(v ?? '').trim().replace(',', '.') || 0);
	const all = Math.round(n(hours) * 60 + n(minutes));
	return Number.isFinite(all) ? all : -1;
}

/** What things cost, in the order the API adds them up. `own`: entered by hand here. */
export const COST_KINDS: { value: CostKind; label: string; hint: string; icon: typeof Icon.Part; own: boolean }[] = [
	{ value: 'stock', label: 'Parts from the stock', hint: '', icon: Icon.Part, own: false },
	{ value: 'part', label: 'Parts bought for it', hint: 'never in the stock', icon: Icon.Shopping, own: true },
	{ value: 'material', label: 'Materials', hint: 'paint, solder, cloth, oil', icon: Icon.Material, own: true },
	{ value: 'outside_work', label: 'Outside work', hint: 'done by another shop', icon: Icon.Service, own: true },
	{ value: 'shipping', label: 'Shipping', hint: 'and import charges', icon: Icon.Shipping, own: true },
	{ value: 'tool_hire', label: 'Tool hire', hint: 'rented or borrowed', icon: Icon.Tool, own: true },
	{ value: 'other', label: 'Other', hint: 'anything else', icon: Icon.List, own: true },
	{ value: 'item', label: 'The item itself', hint: 'what it was bought for', icon: Icon.Inventory, own: true },
	{ value: 'money_back', label: 'Money back', hint: 'sold parts, refunds: taken off', icon: Icon.Undo, own: true }
];
export const costKindOf = (k: string) => COST_KINDS.find((x) => x.value === k) ?? COST_KINDS[6];

/** A budget beside what was spent in its currency; other: something was paid in another one. */
export function spentOf(budget: Money, spent: CostSum | undefined) {
	const same = (spent?.totals ?? []).find((t) => t.currency === budget.currency)?.amount ?? 0;
	return {
		spent: { amount: same, currency: budget.currency },
		left: { amount: budget.amount - same, currency: budget.currency },
		percent: Math.min(100, Math.max(0, Math.round((same / budget.amount) * 100))),
		over: same > budget.amount,
		other: (spent?.totals ?? []).some((t) => t.currency !== budget.currency && t.amount !== 0)
	};
}
