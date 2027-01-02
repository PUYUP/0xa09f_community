import { loadBrands } from '#lib/server/model-pages.js';
import type { PageServerLoad } from './$types';

// The brands of vehicles, and the models worked on most.
export const load: PageServerLoad = ({ locals }) => loadBrands(locals, 'vehicle');
