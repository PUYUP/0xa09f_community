/** An item's whole history: GET ?as=pdf|zip&with=private -> the file. Not made: back to the page, which says why. */
import { error, redirect } from '@sveltejs/kit';
import { download } from '#lib/server/download.js';
import { flash } from '#lib/server/flash.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = ({ locals, params, url, cookies }) => {
	if (!/^\d{1,18}$/.test(params.id)) error(404, 'Not found');
	const qs = new URLSearchParams({ as: url.searchParams.get('as') === 'zip' ? 'zip' : 'pdf' });
	if (url.searchParams.get('with') === 'private') qs.set('private', '1');
	return download(locals, `/v1/assets/${params.id}/export?${qs}`, (message) => {
		flash(cookies, message, 'error');
		redirect(303, `/w/${params.slug}/${params.section}/${params.id}/export`);
	});
};
