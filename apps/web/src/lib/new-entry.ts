/**
 * One New entry dialog (in the layout), opened from the header's (+) on
 * wide screens, the bottom bar's on phones, or the N key.
 */
export const NEW_ENTRY_EVENT = 'a09f:new-entry';

export function openNewEntry() {
	window.dispatchEvent(new CustomEvent(NEW_ENTRY_EVENT));
}
