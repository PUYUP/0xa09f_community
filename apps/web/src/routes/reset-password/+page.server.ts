import { passwordReset } from '#lib/server/auth-actions.js';
import type { Actions } from './$types';

// Open to logged-in members too: someone may simply want a new password.
export const actions: Actions = passwordReset;
