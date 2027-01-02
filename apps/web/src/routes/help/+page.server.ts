import { api, type HelpPage } from '#lib/server/api.js';
import { withField } from '#lib/server/field.js';
import { helpQuery } from '#lib/server/help.js';
import type { PageServerLoad } from './$types';

// Needs help: repairs and projects asking for help, across the workshops the
// visitor may see, newest first.
export const load: PageServerLoad = async ({ locals, url }) => {
	const help = await api<HelpPage>(locals, `/v1/help?${withField(locals, helpQuery(url))}`);
	return { help };
};
