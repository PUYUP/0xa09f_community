import { loadBrand } from '#lib/server/model-pages.js';
import type { PageServerLoad } from './$types';

// A brand's models of vehicle.
export const load: PageServerLoad = ({ locals, params }) => loadBrand(locals, 'vehicle', params);
