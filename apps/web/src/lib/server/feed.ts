/** The API's query for a Feed page from the page's own: ?show=, ?before= and ?following=1. */
export function feedQuery(url: URL): URLSearchParams {
	const qs = new URLSearchParams();
	const show = url.searchParams.get('show') ?? '';
	if (show === 'entry' || show === 'comment' || show === 'post') qs.set('show', show);
	if (url.searchParams.get('following') === '1') qs.set('following', '1'); // only with what one follows
	const before = url.searchParams.get('before') ?? '';
	if (/^\d{1,18}$/.test(before)) qs.set('before', before); // the last activity shown
	return qs;
}
