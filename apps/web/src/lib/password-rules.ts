/**
 * Password rules shown as a live checklist. The auth service enforces the
 * same rules (accounts/validators.py + Django validators) and is the source of
 * truth; this list only helps members see what is missing while typing.
 */
export const passwordRules = [
	{ label: 'At least 8 characters', test: (p: string) => [...p].length >= 8 },
	{ label: 'At least one letter', test: (p: string) => /\p{L}/u.test(p) },
	{ label: 'At least one number', test: (p: string) => /\p{N}/u.test(p) }
] as const;

export const PASSWORD_HINT = 'At least 8 characters, with letters and numbers. Symbols are optional.';
