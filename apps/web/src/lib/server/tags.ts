/** The API query for a tag's page: ?kind= (item, entry, comment) and ?before= (paging). */
export function tagQuery(url: URL) {
	const qs = new URLSearchParams();
	const kind = url.searchParams.get('kind');
	if (kind === 'item' || kind === 'entry' || kind === 'comment' || kind === 'post') qs.set('kind', kind);
	const before = url.searchParams.get('before');
	if (before) qs.set('before', before);
	return qs.toString();
}
