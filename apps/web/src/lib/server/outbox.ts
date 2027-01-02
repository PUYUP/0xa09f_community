/** What the outbox (lib/outbox) says about a thing it sends: its own id for it, and whose it is. */
export const sendOf = (body: Record<string, unknown>) => ({ send_id: String(body.send_id ?? ''), by: Number(body.by ?? 0) || 0 });
