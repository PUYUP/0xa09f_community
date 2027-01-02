import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';

// What is handed over to someone is listed with their workshops.
export const load: PageServerLoad = () => redirect(307, '/workshops');
