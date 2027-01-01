/**
 * Form actions of a repair's or project's Jobs and Costs tabs
 * (asset-jobs.svelte, asset-costs.svelte). A refusal comes back as
 * jobError + jobFor ('add', 'template', 'job-<id>', 'task-<id>') or as
 * costError + costFor (0: the new one), budgetError.
 */
import { fail, type Cookies } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { BAD_PRICE } from '#lib/server/stock-form.js';
import { jobStatusOf } from '#lib/jobs.js';
import { parseAmount } from '#lib/money.js';

type Event = { request: Request; locals: App.Locals; params: { id?: string }; cookies: Cookies };
const text = (data: FormData, k: string) => String(data.get(k) ?? '').trim();
const idOf = (data: FormData, k: string) => (/^\d{1,18}$/.test(text(data, k)) ? text(data, k) : '0');
const ids = (data: FormData) => data.getAll('id').map(Number).filter((n) => Number.isInteger(n) && n > 0);
const lines = (typed: string) => typed.split('\n').map((l) => l.trim()).filter(Boolean);

async function send(e: Event, path: string, method: 'POST' | 'PUT' | 'PATCH' | 'DELETE', body?: unknown) {
	return tryApi(() => api<Record<string, unknown>>(e.locals, `/v1/assets/${e.params.id}/${path}`, { method, body }));
}

/** An optional budget: {} when the form has none, null when left empty. */
function budgetOf(data: FormData) {
	if (!data.has('budget')) return { body: {}, bad: false };
	const budget = parseAmount(text(data, 'budget'));
	return { body: { budget, currency: text(data, 'currency') }, bad: Number.isNaN(budget) };
}

/** A cost as typed. */
function costOf(data: FormData) {
	const amount = parseAmount(text(data, 'amount'));
	return {
		bad: Number.isNaN(amount),
		body: { kind: text(data, 'kind'), description: text(data, 'description'), vendor: text(data, 'vendor'), paid_on: text(data, 'paid_on'), amount, currency: text(data, 'currency'), job_id: Number(idOf(data, 'job_id')) }
	};
}

export const jobActions = {
	addJob: async (e: Event) => {
		const data = await e.request.formData();
		const budget = budgetOf(data);
		if (budget.bad) return fail(400, { jobError: BAD_PRICE, jobFor: 'add' });
		const r = await send(e, 'jobs', 'POST', { name: text(data, 'name'), note: text(data, 'note'), tasks: lines(text(data, 'tasks')), ...budget.body });
		if (!r.ok) return fail(r.status, { jobError: r.message, jobFor: 'add' });
		flash(e.cookies, 'Job added.');
	},
	addTemplate: async (e: Event) => {
		const data = await e.request.formData();
		const jobs = data.getAll('job').map(Number).filter((n) => Number.isInteger(n) && n >= 0);
		const r = await send(e, 'jobs/template', 'POST', { template: text(data, 'template'), jobs });
		if (!r.ok) return fail(r.status, { jobError: r.message, jobFor: 'template' });
		flash(e.cookies, jobs.length === 1 ? 'Job added.' : `${jobs.length} jobs added.`);
	},
	setJob: async (e: Event) => {
		const data = await e.request.formData();
		const id = idOf(data, 'job_id');
		const status = data.has('status') ? text(data, 'status') : '';
		const budget = budgetOf(data);
		// The status alone is changed in the list; a refusal shows above it.
		const jobFor = status ? '' : `job-${id}`;
		if (budget.bad) return fail(400, { jobError: BAD_PRICE, jobFor });
		const body = { ...(status ? { status } : {}), ...(data.has('name') ? { name: text(data, 'name'), note: text(data, 'note') } : {}), ...budget.body };
		const r = await send(e, `jobs/${id}`, 'PATCH', body);
		if (!r.ok) return fail(r.status, { jobError: r.message, jobFor });
		flash(e.cookies, status ? `Job status: ${jobStatusOf(status).label.toLowerCase()}.` : 'Job saved.');
	},
	orderJobs: async (e: Event) => {
		const r = await send(e, 'jobs/order', 'PUT', { ids: ids(await e.request.formData()) });
		if (!r.ok) return fail(r.status, { jobError: r.message });
	},
	deleteJob: async (e: Event) => {
		const r = await send(e, `jobs/${idOf(await e.request.formData(), 'job_id')}`, 'DELETE');
		if (!r.ok) return fail(r.status, { jobError: r.message });
		flash(e.cookies, 'Job removed. Its entries stay in the logbook.');
	},
	addTasks: async (e: Event) => {
		const data = await e.request.formData();
		const r = await send(e, `jobs/${idOf(data, 'job_id')}/tasks`, 'POST', { text: text(data, 'text') });
		if (!r.ok) return fail(r.status, { jobError: r.message });
	},
	// Ticking says enough by itself: no toast for every box.
	tickTask: async (e: Event) => {
		const data = await e.request.formData();
		const r = await send(e, `jobs/${idOf(data, 'job_id')}/tasks/${idOf(data, 'task_id')}`, 'PATCH', { done: data.get('done') === '1' });
		if (!r.ok) return fail(r.status, { jobError: r.message });
	},
	setTask: async (e: Event) => {
		const data = await e.request.formData();
		const r = await send(e, `jobs/${idOf(data, 'job_id')}/tasks/${idOf(data, 'task_id')}`, 'PATCH', { text: text(data, 'text') });
		if (!r.ok) return fail(r.status, { jobError: r.message, jobFor: `task-${idOf(data, 'task_id')}` });
		flash(e.cookies, 'Task saved.');
	},
	orderTasks: async (e: Event) => {
		const data = await e.request.formData();
		const r = await send(e, `jobs/${idOf(data, 'job_id')}/tasks/order`, 'PUT', { ids: ids(data) });
		if (!r.ok) return fail(r.status, { jobError: r.message });
	},
	deleteTask: async (e: Event) => {
		const data = await e.request.formData();
		const r = await send(e, `jobs/${idOf(data, 'job_id')}/tasks/${idOf(data, 'task_id')}`, 'DELETE');
		if (!r.ok) return fail(r.status, { jobError: r.message });
		flash(e.cookies, 'Task removed.');
	},

	addCost: async (e: Event) => {
		const cost = costOf(await e.request.formData());
		const r = cost.bad ? { ok: false as const, status: 400, message: BAD_PRICE } : await send(e, 'costs', 'POST', cost.body);
		if (!r.ok) return fail(r.status, { costError: r.message, costFor: 0 });
		flash(e.cookies, 'Cost added.');
	},
	setCost: async (e: Event) => {
		const data = await e.request.formData();
		const id = idOf(data, 'cost_id');
		const cost = costOf(data);
		const r = cost.bad ? { ok: false as const, status: 400, message: BAD_PRICE } : await send(e, `costs/${id}`, 'PUT', cost.body);
		if (!r.ok) return fail(r.status, { costError: r.message, costFor: Number(id) });
		flash(e.cookies, 'Cost saved.');
	},
	deleteCost: async (e: Event) => {
		const r = await send(e, `costs/${idOf(await e.request.formData(), 'cost_id')}`, 'DELETE');
		if (!r.ok) return fail(r.status, { costError: r.message });
		flash(e.cookies, 'Cost removed.');
	},
	setBudget: async (e: Event) => {
		const budget = budgetOf(await e.request.formData());
		const r = budget.bad ? { ok: false as const, status: 400, message: BAD_PRICE } : await send(e, 'budget', 'PUT', budget.body);
		if (!r.ok) return fail(r.status, { budgetError: r.message });
		flash(e.cookies, budget.body.budget === null ? 'Budget removed.' : 'Budget saved.');
	}
};
