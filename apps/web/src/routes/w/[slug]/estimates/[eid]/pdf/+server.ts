/** An estimate as a PDF, for the workshop's people to send: GET -> the file. */
import { error } from '@sveltejs/kit';
import { workshopApi } from '#lib/server/api.js';
import { pdfResponse } from '#lib/server/pdf.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = ({ locals, params }) => {
	if (!/^\d{1,18}$/.test(params.eid)) error(404, 'Not found');
	return pdfResponse(locals, `${workshopApi(params.slug)}/estimates/${params.eid}/pdf`);
};
