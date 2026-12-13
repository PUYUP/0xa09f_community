import { api, rethrowAsPageError, type DeviceModel } from '#lib/server/api.js';
import { commentActions } from '#lib/server/comment-actions.js';
import type { Actions, PageServerLoad } from './$types';

// A device model across workshops: anyone may read it (what they may see).
export const load: PageServerLoad = async ({ locals, params }) => {
	try {
		const model = await api<DeviceModel>(locals, `/v1/models/${encodeURIComponent(params.brand)}/${encodeURIComponent(params.model)}`);
		return { model };
	} catch (err) {
		rethrowAsPageError(err);
	}
};

// Likes and comments on the entries shown, without leaving the page.
export const actions: Actions = { ...commentActions };
