/**
 * A vehicle in pieces: what came off it, in numbered bags; what is out at a
 * specialist; and how original each part is. The rules live in the Go API
 * (vehicle_bags.go, vehicle_sent_out.go, vehicle_originality.go).
 */
import * as Icon from '#lib/icons.js';
import type { LogPhoto, Money } from '#lib/server/api.js';

export type BagState = 'off' | 'refitted' | 'left_off';
export type Mark = 'original' | 'restored' | 'nb' | 'fr' | 'cs' | 'modified';

/** One thing that came off, and what it went into. */
export type Bag = {
	id: number;
	/** the number on it */
	number: number;
	name: string;
	/** where on the vehicle it was */
	origin?: string;
	side?: string;
	fastener_count?: number;
	fasteners?: string;
	stored_at?: string;
	/** what is to be done with it; absent: not decided */
	verdict?: string;
	/** an original that is not used, and not thrown away */
	kept?: boolean;
	note?: string;
	job?: { id: number; name: string };
	removed_on: string;
	state: BagState;
	state_on?: string;
	state_by?: string;
	state_why?: string;
	mark?: Mark;
	mark_year?: number;
	/** it is at a specialist */
	out?: { id: number; shop: string; promised_on?: string; overdue?: boolean };
	photos: LogPhoto[];
};

export type SentPart = { id: number; bag_id?: number; /** the number on it */ bag?: number; name: string; quantity: number; state: 'out' | 'back' | 'gone'; state_on?: string; state_why?: string };
export type SentOut = {
	id: number;
	shop: string;
	contact?: string;
	work: string;
	note?: string;
	sent_on: string;
	promised_on?: string;
	job?: { id: number; name: string };
	cost?: Money;
	/** something is still there */
	open: boolean;
	overdue?: boolean;
	parts: SentPart[];
};
export type BagList = { bags: Bag[]; sent_out: SentOut[]; next_number: number };
/** What the item's page says about them in a word. */
export type BagCounts = { total: number; off: number; sent: number; sent_open: number; sent_overdue: number };

/** How original one part is: anyone who sees the vehicle reads it. */
export type OriginalPart = { id: number; component: string; mark: Mark; year?: number; note?: string; /** the workshop's people only */ bag_id?: number; bag?: number };

export const MAX_BAG_PHOTOS = 8;

export const SIDES: { value: string; label: string }[] = [
	{ value: 'left', label: 'Left' },
	{ value: 'right', label: 'Right' },
	{ value: 'front', label: 'Front' },
	{ value: 'rear', label: 'Rear' },
	{ value: 'front_left', label: 'Front left' },
	{ value: 'front_right', label: 'Front right' },
	{ value: 'rear_left', label: 'Rear left' },
	{ value: 'rear_right', label: 'Rear right' }
];
export const sideLabel = (v: string | undefined) => SIDES.find((s) => s.value === v)?.label ?? '';
/** Where on the vehicle it was, in one line: "Door, upper hinge, front left". */
export const whereOn = (b: Pick<Bag, 'origin' | 'side'>) => [b.origin, b.origin ? sideLabel(b.side).toLowerCase() : sideLabel(b.side)].filter(Boolean).join(', ');

export const VERDICTS: { value: string; label: string; hint: string }[] = [
	{ value: 'reuse', label: 'Reuse', hint: 'Good as it is' },
	{ value: 'refurbish', label: 'Refurbish', hint: 'Blast, plate, rebuild' },
	{ value: 'replace', label: 'Replace', hint: 'A new one is needed' },
	{ value: 'missing', label: 'Missing', hint: 'It was not there' }
];
export const verdictLabel = (v: string | undefined) => VERDICTS.find((x) => x.value === v)?.label ?? '';

export const BAG_STATES: { value: BagState; label: string; dot: string; icon: typeof Icon.Device }[] = [
	{ value: 'off', label: 'Off', dot: 'bg-amber-500', icon: Icon.Bag },
	{ value: 'refitted', label: 'Refitted', dot: 'bg-green-600', icon: Icon.Selected },
	{ value: 'left_off', label: 'Stays off', dot: 'bg-slate-500', icon: Icon.StockOut }
];
export const bagStateOf = (v: string) => BAG_STATES.find((s) => s.value === v) ?? BAG_STATES[0];

/** In the words of FIVA's Charter of Turin: what is new must be told from what is old. */
export const MARKS: { value: Mark; label: string; short: string; hint: string }[] = [
	{ value: 'original', label: 'Original', short: 'Original', hint: 'As it left the factory, or came with the vehicle' },
	{ value: 'restored', label: 'Original, restored', short: 'Restored', hint: 'The same part, repaired or refinished' },
	{ value: 'nb', label: 'New, after the original', short: 'NB', hint: 'A new part made like the original one (NB, Nachbau)' },
	{ value: 'fr', label: 'New, made without the original', short: 'FR', hint: 'Made from photos, drawings or a guess (FR, freie Rekonstruktion)' },
	{ value: 'cs', label: 'Added to hold the structure', short: 'CS', hint: 'Never there before, and needed to carry what is (CS, conservation)' },
	{ value: 'modified', label: 'Modified', short: 'Modified', hint: 'Changed on purpose: another part, or another way of doing it' }
];
export const markOf = (v: string | undefined) => MARKS.find((m) => m.value === v);

/** "5 bolts · M8×25, 10.9" */
export const boltsText = (b: Pick<Bag, 'fastener_count' | 'fasteners'>) => [b.fastener_count ? `${b.fastener_count} ${b.fastener_count === 1 ? 'bolt' : 'bolts'}` : '', b.fasteners ?? ''].filter(Boolean).join(' · ');

/** Days from one date to another ("2026-12-31"). */
export const daysBetween = (from: string, to: string) => Math.round((Date.parse(`${to}T00:00:00Z`) - Date.parse(`${from}T00:00:00Z`)) / 86_400_000);
export const inDays = (n: number) => `${n} ${n === 1 ? 'day' : 'days'}`;

/** What is still out of a shipment, of how many. */
export const stillOut = (s: SentOut) => s.parts.filter((p) => p.state === 'out');
export const sentPartName = (p: Pick<SentPart, 'name' | 'quantity'>) => (p.quantity > 1 ? `${p.quantity} × ${p.name}` : p.name);
