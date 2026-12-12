/** The API's query for a Feed page from the page's own: ?show= and ?before=. */
export function feedQuery(url: URL): URLSearchParams {
	const qs = new URLSearchParams();
	const show = url.searchParams.get('show') ?? '';
	if (show === 'entry' || show === 'comment') qs.set('show', show);
	const before = url.searchParams.get('before') ?? '';
	if (before && !Number.isNaN(Date.parse(before))) qs.set('before', before);
	return qs;
}
