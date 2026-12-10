import { leaveWorkshop } from '#lib/server/workshop-actions.js';
import type { Actions } from './$types';

export const actions: Actions = { leave: leaveWorkshop };
