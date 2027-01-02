import { redirect, type Cookies } from '@sveltejs/kit';
import { api, tryApi, type FollowsPage } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { safeNext } from '#lib/server/next.js';
import type { Actions, PageServerLoad } from './$types';

const KINDS = ['item', 'workshop', 'model', 'person'] as const;

// Everything one follows, a page at a time: ?of= one kind, ?before=<id> the ones followed before it.
export const load: PageServerLoad = async ({ locals, url }) => {
	if (!locals.accessToken) redirect(303, `/login?next=${encodeURIComponent(url.pathname + url.search)}`);
	const of = KINDS.find((k) => k === url.searchParams.get('of')) ?? '';
	const before = url.searchParams.get('before') ?? '';
	const qs = new URLSearchParams();
	if (of) qs.set('of', of);
	if (/^\d{1,18}$/.test(before)) qs.set('before', before);
	return { ...(await api<FollowsPage>(locals, `/v1/follows?${qs}`)), of, paged: qs.has('before') };
};

const text = (data: FormData, key: string) => String(data.get(key) ?? '').trim();
const number = (data: FormData, key: string) => (/^\d{1,18}$/.test(text(data, key)) ? text(data, key) : '0');

/** The API address to follow what the form names (FollowTarget), or '' when it names nothing. */
function target(data: FormData): string {
	const key = encodeURIComponent(text(data, 'key'));
	switch (text(data, 'of')) {
		case 'item':
			return `/v1/assets/${number(data, 'key')}/follow`;
		case 'workshop':
			return key && `/v1/workshops/${key}/follow`;
		case 'person':
			return key && `/v1/profiles/${key}/follow`;
		case 'model': {
			const [brand, model] = [encodeURIComponent(text(data, 'brand')), encodeURIComponent(text(data, 'model'))];
			return brand && model && `/v1/models/${brand}/${model}/follow?${new URLSearchParams({ field: text(data, 'field'), generation: text(data, 'generation') })}`;
		}
	}
	return '';
}

// Sent from wherever something can be followed, and back there afterwards:
// what came of it is the message shown there.
async function change(locals: App.Locals, cookies: Cookies, data: FormData, done: string, call: () => Promise<unknown>): Promise<never> {
	const back = safeNext(text(data, 'back') || '/following');
	if (!locals.accessToken) redirect(303, `/login?next=${encodeURIComponent(back)}`);
	const r = await tryApi(call);
	if (r.ok) flash(cookies, done);
	else flash(cookies, r.message, 'error');
	redirect(303, back);
}

export const actions: Actions = {
	follow: async ({ request, locals, cookies }) => {
		const data = await request.formData();
		const path = target(data);
		if (!path) redirect(303, '/following');
		return change(locals, cookies, data, 'You follow it now. What is new shows up under the bell.', () => api(locals, path, { method: 'POST' }));
	},
	notify: async ({ request, locals, cookies }) => {
		const data = await request.formData();
		const on = text(data, 'on') === '1';
		return change(locals, cookies, data, on ? 'Notifications on.' : 'Notifications off. It still shows in your Following feed.', () =>
			api(locals, `/v1/follows/${number(data, 'id')}`, { method: 'PATCH', body: { notify: on } })
		);
	},
	unfollow: async ({ request, locals, cookies }) => {
		const data = await request.formData();
		return change(locals, cookies, data, 'You no longer follow it.', () => api(locals, `/v1/follows/${number(data, 'id')}`, { method: 'DELETE' }));
	}
};
