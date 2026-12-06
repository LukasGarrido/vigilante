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

export type RangeName = '1h' | '6h' | '24h' | '7d';

export const ranges: { name: RangeName; label: string; long: string; recent: string }[] = [
    { name: '1h', label: '1 h', long: '1 hora', recent: 'Última hora' },
    { name: '6h', label: '6 h', long: '6 horas', recent: 'Últimas 6 horas' },
    { name: '24h', label: '24 h', long: '24 horas', recent: 'Últimas 24 horas' },
    { name: '7d', label: '7 d', long: '7 días', recent: 'Últimos 7 días' },
];

// Un proceso que el dueño eligió vigilar en el agente (-watch). Solo su nombre, nunca la línea de órdenes.
export type MachineProcess = {
    name: string;
    running: boolean;
    count: number;
    cpu_percent: number;
    memory_used: number;
};

export type Overview = {
    machine: Machine;
    online: boolean;
    latest: Metric | null;
    processes: MachineProcess[];
    range: RangeName;
    // Lo que dura cada tramo de `buckets`.
    bucket_seconds: number;
    buckets: Bucket[];
};

export const showMachine = (id: number, range: RangeName) => api<Overview>('GET', `/api/machines/${id}?range=${range}`);

// El equipo va primero y luego los servidores.
export const listMachines = () => api<Overview[]>('GET', '/api/machines');

// La clave llega solo en estas respuestas: no se vuelve a poder consultar.
export const connectMachine = (kind: Kind, name: string) => api<{ key: string }>('POST', kind === 'computer' ? '/api/computer' : '/api/servers', { name });

const base = (machine: Machine) => (machine.kind === 'computer' ? '/api/computer' : `/api/servers/${machine.id}`);

export const rotateKey = (machine: Machine) => api<{ key: string }>('POST', `${base(machine)}/key`);
export const disconnectMachine = (machine: Machine) => api('DELETE', base(machine));
