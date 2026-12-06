import { api } from '../../api';

export type Site = {
    id: number;
    name: string;
    url: string;
    status: 'unknown' | 'up' | 'down';
    last_checked_at: string | null;
    last_status_code: number | null;
    last_response_ms: number | null;
};

export type SiteData = { name: string; url: string };

export const listSites = () => api<Site[]>('GET', '/api/sites');
export const createSite = (data: SiteData) => api<Site>('POST', '/api/sites', data);
export const updateSite = (id: number, data: SiteData) => api<Site>('PUT', `/api/sites/${id}`, data);
export const deleteSite = (id: number) => api('DELETE', `/api/sites/${id}`);

export type Bucket = { checks: number; failures: number; responses: number; avg_response_ms: number | null };

export type Outage = { id: number; started_at: string; resolved_at: string | null; reason: string; alerted: boolean };

// Las últimas 24 horas de un sitio, en tramos de media hora, del más antiguo al actual.
export type SiteHistory = { site_id: number; buckets: Bucket[]; outages: Outage[] };

export const listHistory = () => api<SiteHistory[]>('GET', '/api/history');
