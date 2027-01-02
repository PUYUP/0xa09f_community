import { loadBrands } from '#lib/server/model-pages.js';
import type { PageServerLoad } from './$types';

// The brands and the models repaired most (what the reader may see).
export const load: PageServerLoad = ({ locals }) => loadBrands(locals, 'electronics');
