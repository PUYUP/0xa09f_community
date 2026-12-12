import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';

// The shopping list is the workshop's own page now (repairs and projects).
export const load: PageServerLoad = ({ params }) => redirect(301, `/workshops/${params.slug}/shopping`);
