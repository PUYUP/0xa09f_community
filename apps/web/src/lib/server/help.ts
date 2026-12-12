/** The API's query for a Needs help page: ?show=solved, ?kind=repairs|projects and ?before=<request id>. */
export function helpQuery(url: URL): URLSearchParams {
	const qs = new URLSearchParams();
	if (url.searchParams.get('show') === 'solved') qs.set('show', 'solved');
	const kind = url.searchParams.get('kind');
	if (kind === 'repairs') qs.set('kind', 'device');
	if (kind === 'projects') qs.set('kind', 'project');
	const before = url.searchParams.get('before') ?? '';
	if (/^\d{1,18}$/.test(before)) qs.set('before', before);
	return qs;
}
