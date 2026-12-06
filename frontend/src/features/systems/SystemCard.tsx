import { useState } from 'react';
import Button from '../../components/Button';
import ConfirmDialog from '../../components/ConfirmDialog';
import { percent } from '../machines/format';
import type { Overview } from '../machines/api';
import type { Site, SiteHistory } from '../sites/api';
import { since } from '../sites/format';
import type { System, SystemData } from './api';
import ProcessList from '../machines/ProcessList';
import CorrelationChart from './CorrelationChart';
import SystemForm from './SystemForm';

type Props = {
    system: System;
    sites: Site[];
    machines: Overview[];
    systems: System[];
    allSites: Site[];
    histories: Record<number, SiteHistory>;
    at: number;
    now: number;
    onUpdate: (data: SystemData) => Promise<void>;
    onDelete: () => Promise<void>;
};

const siteLook = { up: 'border-up bg-up-plane', down: 'border-down bg-down-plane', unknown: 'border-field bg-sunk' };
const siteLabel = { up: 'En línea', down: 'Caído', unknown: 'Sin revisar' };

// La latencia media de los sitios del sistema en cada media hora.
export function averageLatency(histories: (SiteHistory | undefined)[]) {
    const all = histories.filter((history): history is SiteHistory => history !== undefined);
    const count = all[0]?.buckets.length ?? 0;

    return Array.from({ length: count }, (_, i) => {
        const values = all.flatMap((history) => history.buckets[i]?.avg_response_ms ?? []);

        return values.length ? Math.round(values.reduce((total, value) => total + value, 0) / values.length) : null;
    });
}

export default function SystemCard({ system, sites, machines, systems, allSites, histories, at, now, onUpdate, onDelete }: Props) {
    const [open, setOpen] = useState(false);
    const [mode, setMode] = useState<'view' | 'edit' | 'delete'>('view');
    const [pending, setPending] = useState<SystemData | null>(null);
    const machine = machines.find((item) => item.machine.id === system.machine_id);
    const down = sites.filter((site) => site.status === 'down');
    const stopped = machine?.online ? machine.processes.filter((process) => !process.running) : [];
    const trouble = [
        down.length && `${down.length} ${down.length === 1 ? 'sitio caído' : 'sitios caídos'}`,
        stopped.length && `${stopped.length} ${stopped.length === 1 ? 'proceso detenido' : 'procesos detenidos'}`,
    ].filter(Boolean);
    const state = trouble.length ? { label: trouble.join(' · '), tone: 'border-down bg-surface' } : sites.length ? { label: 'Todo en orden', tone: 'border-up bg-up-plane' } : { label: 'Sin sitios', tone: 'border-field bg-sunk' };
    const cpu = machine?.buckets.map((bucket) => bucket.cpu_avg) ?? [];
    const memory = machine?.buckets.map((bucket) => bucket.memory_percent) ?? [];

    return (
        <li className={`flex flex-col gap-3 rounded-lg border p-4 shadow-card ${trouble.length ? 'border-down bg-down-plane' : 'border-hair bg-surface'}`}>
            <button type="button" aria-expanded={open} onClick={() => setOpen(!open)} className="flex flex-wrap items-center gap-3 text-left">
                <span className={`rounded border px-2 text-xs leading-5 font-semibold ${state.tone}`}>{state.label}</span>
                <span className="min-w-40 flex-1">
                    <span className="block font-bold">{system.name}</span>
                    <span className="block text-xs text-ink-2">
                        {machine ? `${machine.machine.name} · ${machine.online ? 'en línea' : 'sin conexión'}` : 'Sin máquina'} · {sites.length} {sites.length === 1 ? 'sitio' : 'sitios'}
                    </span>
                </span>
                {machine?.latest && (
                    <span className="ml-auto text-right text-xs tabular-nums text-ink-2">
                        CPU <strong className="text-ink">{Math.round(machine.latest.cpu_percent)} %</strong> · Memoria{' '}
                        <strong className="text-ink">{percent(machine.latest.memory_used, machine.latest.memory_total)} %</strong> · Disco{' '}
                        <strong className="text-ink">{percent(machine.latest.disk_used, machine.latest.disk_total)} %</strong>
                    </span>
                )}
                <span aria-hidden="true" className="w-3">
                    {open ? '▾' : '▸'}
                </span>
            </button>

            {open && (
                <div className="flex flex-col gap-4 rounded-lg border border-hair bg-surface p-3">
                    {mode === 'edit' ? (
                        <SystemForm
                            initial={system}
                            machines={machines}
                            sites={allSites}
                            systems={systems}
                            submitLabel="Guardar"
                            onSubmit={async (data) => {
                                setPending(data);
                            }}
                            onCancel={() => setMode('view')}
                        />
                    ) : (
                        <>
                            {sites.length > 0 && (
                                <ul className="flex flex-col gap-1">
                                    {sites.map((site) => (
                                        <li key={site.id} className="flex flex-wrap items-center gap-2">
                                            <span className={`rounded border px-2 text-xs leading-5 font-semibold ${siteLook[site.status]}`}>{siteLabel[site.status]}</span>
                                            <span className="font-semibold">{site.name}</span>
                                            <span className="text-xs break-all text-ink-2">{site.url}</span>
                                            {site.last_checked_at && (
                                                <span className="ml-auto text-xs tabular-nums text-ink-2">
                                                    {site.last_response_ms} ms · {since(site.last_checked_at, now)}
                                                </span>
                                            )}
                                        </li>
                                    ))}
                                </ul>
                            )}
                            {machine && <ProcessList processes={machine.processes} online={machine.online} />}
                            {machine && sites.length > 0 ? (
                                <CorrelationChart latency={averageLatency(sites.map((site) => histories[site.id]))} cpu={cpu} memory={memory} end={at} />
                            ) : (
                                <p className="text-ink-2">Para ver la latencia junto a la CPU y la memoria, elige una máquina y al menos un sitio.</p>
                            )}
                            <div className="flex flex-wrap justify-end gap-2">
                                <Button variant="secondary" onClick={() => setMode('edit')}>
                                    Editar
                                </Button>
                                <Button variant="danger" onClick={() => setMode('delete')}>
                                    Borrar
                                </Button>
                            </div>
                        </>
                    )}
                </div>
            )}

            {pending && (
                <ConfirmDialog
                    title="¿Guardar los cambios?"
                    confirmLabel="Guardar"
                    onConfirm={async () => {
                        await onUpdate(pending);
                        setPending(null);
                        setMode('view');
                    }}
                    onClose={() => setPending(null)}
                >
                    Se actualiza el sistema «{system.name}»: los sitios que quitaste quedan sin sistema y los que añadiste dejan el suyo anterior.
                </ConfirmDialog>
            )}

            {mode === 'delete' && (
                <ConfirmDialog title="¿Borrar este sistema?" confirmLabel="Borrar" onConfirm={onDelete} onClose={() => setMode('view')}>
                    Se borra solo la agrupación «{system.name}». Sus sitios y su máquina siguen donde están.
                </ConfirmDialog>
            )}
        </li>
    );
}
