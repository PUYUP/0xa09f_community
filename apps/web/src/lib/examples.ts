/**
 * The example texts shown in empty boxes, for each field of work: someone
 * restoring a car is not shown capacitors, and the other way round.
 *
 * A page or form about an item says which field it is (`showExamplesOf`);
 * everything inside it asks for the texts (`examples()`). Where nothing was
 * said, as in a list of several items, they are those of electronics.
 */
import { getContext, setContext } from 'svelte';

const electronics = {
	// the logbook
	entryTitle: 'Recapped the supply',
	startingOn: 'Tracing the power supply',
	caption: 'R14, burnt',
	drawing: 'A sketch: the circuit, a waveform, where to measure',
	note: '22:31 C12 bulging, ripple 2 V p-p on the B+ rail',
	// the repair summary
	symptom: 'No sound, dial lamp out',
	cause: 'C12 shorted, took R14 with it',
	fix: 'Replaced C12 and R14, set the bias to 35 mA',
	left: 'FM still weak above 100 MHz',
	// parts and tools
	place: 'C12, C13',
	newPart: 'BC550C',
	findPart: 'ECC83, Drawer 2',
	looseIn: 'Knob, brown bakelite',
	takenOut: '50 µF, bulging',
	partNumber: 'UVR2W470MHD',
	spec: '450 V, 105 °C, 10 mm pitch',
	equivalents: 'EEU-EE2W470, 6P1P for 6V6',
	findTool: 'Fluke, scope',
	toolCondition: 'CH2 noisy, trigger fine',
	stockWhy: 'Used in the Grundig',
	cost: 'Cabinet lacquer, 400 ml',
	// jobs, readings, checklists
	job: 'Power supply',
	task: 'Replace the filter capacitors',
	tasks: 'Replace the filter capacitors\nCheck the rectifier',
	sheet: 'Supply voltages',
	sheetLines: '+5 V rail (V)\nRipple (mV)\nIdle current (mA)',
	sheetPlaces: 'V4, V5',
	sheetNote: 'Warmed up for an hour, no load',
	checklist: 'Final test',
	checks: 'Sound:\nBoth channels\nNo hum\n\nInputs:\nPhono',
	// papers and photos
	document: 'Service manual',
	photo: 'Rear panel: 2× BNC in, GPIB, fused power inlet',
	discuss: 'Ask about it, share a tip, point to a schematic…',
	// services and bookkeeping
	service: 'Multimeter calibration',
	invoiceLeftOut: 'The work done and the parts fitted, not the tubes…'
};

export type Examples = typeof electronics;

const vehicle: Examples = {
	entryTitle: 'Engine back in',
	startingOn: 'Stripping the front axle',
	caption: 'Inner sill, rusted through',
	drawing: 'A sketch, or marks on an outline: rust, filler, dents, welds',
	note: '22:31 Cylinder 3 at 8.5 bar, the others at 11',
	symptom: 'Cranks but does not start, and no fuel reaches the engine',
	cause: 'Fuel pump seized after eleven years standing',
	fix: 'New pump and filter, tank cleaned and sealed',
	left: 'Second gear still grinds when cold',
	place: 'Front left',
	newPart: 'Brake hose, rear',
	findPart: 'Wheel bearing, Shelf 2',
	looseIn: 'Sill, left, made from 1.2 mm sheet',
	takenOut: 'Brake shoe, worn to the rivets',
	partNumber: '90915-YZZF2',
	spec: 'M10×1.5×40, class 10.9',
	equivalents: 'The same part under another number',
	findTool: 'torque wrench, hoist',
	toolCondition: 'Ratchet slips in reverse',
	stockWhy: 'Used on the E30',
	cost: 'Epoxy primer, 2 kg',
	job: 'Front brakes',
	task: 'Rebuild the calipers',
	tasks: 'Rebuild the calipers\nReplace the flexible hoses\nBleed the system',
	sheet: 'Compression',
	sheetLines: 'Cylinder 1 (bar)\nCylinder 2 (bar)\nCylinder 3 (bar)\nCylinder 4 (bar)',
	sheetPlaces: 'Front left, front right',
	sheetNote: 'Engine warm, throttle open, all plugs out',
	checklist: 'Before the first drive',
	checks: 'Brakes:\nFirm pedal\nNo leaks at the calipers\n\nSteering:\nFree from lock to lock',
	document: 'Workshop manual',
	photo: 'Engine bay, left side, before stripping',
	discuss: 'Ask about it, share a tip, point to a manual…',
	service: 'Carburetor rebuild',
	invoiceLeftOut: 'The work done and the parts fitted, not the tires…'
};

const KEY = Symbol('examples');

/** Which field the item is of, for every form inside this component. */
export const showExamplesOf = (field: () => string | undefined) => setContext(KEY, field);

/** The texts for the item the component is about: call it while it is set up, read it where shown. */
export function examples(): { readonly is: Examples } {
	const field = getContext<(() => string | undefined) | undefined>(KEY);
	return {
		get is() {
			return field?.() === 'vehicle' ? vehicle : electronics;
		}
	};
}

/** The same, where the component itself knows the field. */
export const examplesOf = (field: string | undefined): Examples => (field === 'vehicle' ? vehicle : electronics);
