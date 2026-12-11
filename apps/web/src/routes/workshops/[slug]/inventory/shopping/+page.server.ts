import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';

// The shopping list moved to Projects (what the projects need).
export const load: PageServerLoad = ({ params }) => redirect(301, `/workshops/${params.slug}/projects/shopping`);
