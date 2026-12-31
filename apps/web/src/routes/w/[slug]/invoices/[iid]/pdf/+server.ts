/** An invoice as a PDF, for the workshop's people to hand on: GET -> the file. */
import { error } from '@sveltejs/kit';
import { workshopApi } from '#lib/server/api.js';
import { pdfResponse } from '#lib/server/pdf.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = ({ locals, params }) => {
	if (!/^\d{1,18}$/.test(params.iid)) error(404, 'Not found');
	return pdfResponse(locals, `${workshopApi(params.slug)}/invoices/${params.iid}/pdf`);
};
