import { defineParams } from '@sveltejs/kit/params';

/** URL parameter matchers (SvelteKit 3: one module for all of them). */
export const params = defineParams({
	/** Where an item's page lives: repairs (devices), projects, the inventory (tools, parts). */
	itemsection: (param) => (param === 'repairs' || param === 'projects' || param === 'inventory' ? param : undefined)
});
