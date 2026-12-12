/** The API's query for a Needs help page: ?kind=repairs|projects and ?before=<item id>. */
export function helpQuery(url: URL): URLSearchParams {
	const qs = new URLSearchParams();
	const kind = url.searchParams.get('kind');
	if (kind === 'repairs') qs.set('kind', 'device');
	if (kind === 'projects') qs.set('kind', 'project');
	const before = url.searchParams.get('before') ?? '';
	if (/^\d{1,18}$/.test(before)) qs.set('before', before);
	return qs;
}
