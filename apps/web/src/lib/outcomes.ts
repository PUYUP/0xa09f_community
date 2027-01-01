/** How a repair ended. "Done" says the work is over, the outcome whether it worked (rules: outcome.go). */
export type Outcome = 'fixed' | 'partly_fixed' | 'not_repairable' | 'returned_unrepaired';

export const OUTCOMES: { value: Outcome; label: string; hint: string; dot: string }[] = [
	{ value: 'fixed', label: 'Fixed', hint: 'It works as it should', dot: 'bg-green-600' },
	{ value: 'partly_fixed', label: 'Partly fixed', hint: 'Better, with something left', dot: 'bg-amber-500' },
	{ value: 'not_repairable', label: 'Not repairable', hint: 'It could not be done', dot: 'bg-red-600' },
	{ value: 'returned_unrepaired', label: 'Returned unrepaired', hint: 'It could be, but was not', dot: 'bg-zinc-400' }
];

export const outcomeOf = (o: string | undefined) => OUTCOMES.find((x) => x.value === o);
export const NOT_RECORDED = 'Outcome not recorded';
