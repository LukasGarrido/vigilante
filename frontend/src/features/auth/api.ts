import { api } from '../../api';

export type User = { id: number; name: string; email: string; created_at?: string };

export type Session = { user: User | null; registration: boolean; reverb_key: string };

export const getSession = () => api<Session>('GET', '/api/session');
export const login = (data: Record<string, string>) => api('POST', '/api/session', data);
export const register = (data: Record<string, string>) => api('POST', '/api/users', data);
export const logout = () => api('DELETE', '/api/session');
