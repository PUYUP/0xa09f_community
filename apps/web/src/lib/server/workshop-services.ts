import { api, workshopApi, type WorkshopService } from '#lib/server/api.js';

/** The workshop's services, for the repair form's Service field. */
export async function workshopServices(locals: App.Locals, slug: string): Promise<WorkshopService[]> {
	const r = await api<{ services: WorkshopService[] }>(locals, `${workshopApi(slug)}/services`);
	return r.services;
}
