import { personName } from '#lib/people.js';
import type { MessagePerson, MessageWorkshop, ConversationKind } from '#lib/server/api.js';

type ConversationHead = { kind: ConversationKind; other: MessagePerson; workshop: MessageWorkshop; as_staff: boolean };

/**
 * Who a conversation is with, as the caller sees it: the other person; for
 * someone who asked a workshop, the workshop; for its owner and admins, the
 * person asking (with the workshop under it).
 */
export function conversationTitle(c: ConversationHead): string {
	if (c.kind === 'workshop' && !c.as_staff) return c.workshop?.name ?? 'Deleted workshop';
	return c.other ? personName(c.other) : 'Deleted account';
}

/** The line under the title. */
export function conversationSubtitle(c: ConversationHead): string {
	if (c.kind !== 'workshop') return c.other?.display_name ? `@${c.other.handle}` : '';
	if (c.as_staff) return `Asking ${c.workshop?.name ?? 'your workshop'}`;
	return 'Its owner and admins answer you here';
}
