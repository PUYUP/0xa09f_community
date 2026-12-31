import { defineParams } from '@sveltejs/kit/params';

/** URL parameter matchers (SvelteKit 3: one module for all of them). */
export const params = defineParams({
	/** Where an item's page lives: repairs (devices), projects, tools, parts. inventory: the old home of tools and parts, still in old links and printed labels (it moves on). */
	itemsection: (param) => (['repairs', 'projects', 'tools', 'parts', 'inventory'].includes(param) ? param : undefined)
});
