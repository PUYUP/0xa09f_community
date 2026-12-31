/** A receipt as a PDF, for the workshop's people: GET -> the file, named after the day and the shop. */
import { error } from '@sveltejs/kit';
import { workshopApi } from '#lib/server/api.js';
import { pdfResponse } from '#lib/server/pdf.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = ({ locals, params }) => {
	if (!/^\d{1,18}$/.test(params.rid)) error(404, 'Not found');
	return pdfResponse(locals, `${workshopApi(params.slug)}/receipts/${params.rid}/pdf`);
};
