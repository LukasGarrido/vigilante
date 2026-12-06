import { api } from '../../api';

export type Kind = 'computer' | 'server';

export type Machine = {
    id: number;
    kind: Kind;
    name: string;
    key_prefix: string;
    hostname: string | null;
    platform: string | null;
    cores: number | null;
    last_seen_at: string | null;
    created_at: string;
};

export type Metric = {
    cpu_percent: number;
    memory_used: number;
    memory_total: number;
    disk_used: number;
    disk_total: number;
    uptime_seconds: number;
    recorded_at: string;
};

// Cinco minutos de reportes. Los valores son null si no hubo ninguno.
export type Bucket = {
    samples: number;
    cpu_avg: number | null;
    cpu_max: number | null;
    memory_percent: number | null;
    disk_percent: number | null;
};

export type Overview = { machine: Machine; online: boolean; latest: Metric | null; buckets: Bucket[] };

export const BUCKET_MS = 5 * 60 * 1000;

// El equipo va primero y luego los servidores.
export const listMachines = () => api<Overview[]>('GET', '/api/machines');

// La clave llega solo en estas respuestas: no se vuelve a poder consultar.
export const connectMachine = (kind: Kind, name: string) => api<{ key: string }>('POST', kind === 'computer' ? '/api/computer' : '/api/servers', { name });

const base = (machine: Machine) => (machine.kind === 'computer' ? '/api/computer' : `/api/servers/${machine.id}`);

export const rotateKey = (machine: Machine) => api<{ key: string }>('POST', `${base(machine)}/key`);
export const disconnectMachine = (machine: Machine) => api('DELETE', base(machine));
