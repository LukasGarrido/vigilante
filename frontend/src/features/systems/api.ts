import { api } from '../../api';

export type System = { id: number; name: string; machine_id: number | null; site_ids: number[] };

export type SystemData = { name: string; machine_id: number | null; site_ids: number[] };

export const listSystems = () => api<System[]>('GET', '/api/systems');
export const createSystem = (data: SystemData) => api<System>('POST', '/api/systems', data);
export const updateSystem = (id: number, data: SystemData) => api<System>('PUT', `/api/systems/${id}`, data);
export const deleteSystem = (id: number) => api('DELETE', `/api/systems/${id}`);
