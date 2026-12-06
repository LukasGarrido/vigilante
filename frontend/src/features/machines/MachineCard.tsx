import { useState } from 'react';
import Connection from './Connection';
import MachineDetail from './MachineDetail';
import Meter from './Meter';
import { percent } from './format';
import type { Overview } from './api';

type Props = { overview: Overview; at: number; now: number; onKey: (key: string) => void; onChange: () => Promise<unknown> };

function Mini({ label, value }: { label: string; value: number }) {
    return (
        <div className="w-24">
            <div className="flex justify-between text-xs">
                <span className="text-ink-2">{label}</span>
                <span className="font-semibold tabular-nums">{value} %</span>
            </div>
            <Meter label={label} value={value} />
        </div>
    );
}

// Un servidor en la lista: lo esencial a la vista y el detalle al abrirlo.
export default function MachineCard({ overview, at, now, onKey, onChange }: Props) {
    const [open, setOpen] = useState(false);
    const { machine, online, latest } = overview;

    return (
        <li className={`flex flex-col gap-3 rounded-lg border p-4 shadow-card ${online || !latest ? 'border-hair bg-surface' : 'border-down bg-down-plane'}`}>
            <button type="button" aria-expanded={open} onClick={() => setOpen(!open)} className="flex flex-wrap items-center gap-3 text-left">
                <span className={`rounded border px-2 text-xs leading-5 font-semibold ${online ? 'border-up bg-up-plane' : latest ? 'border-down bg-surface' : 'border-field bg-sunk'}`}>
                    {online ? 'En línea' : latest ? 'Sin conexión' : 'Sin datos'}
                </span>
                <span className="min-w-40 flex-1">
                    <span className="block font-bold">{machine.name}</span>
                    <span className="block text-xs text-ink-2">{[machine.hostname, machine.platform].filter(Boolean).join(' · ') || 'Esperando al agente'}</span>
                </span>
                {latest && (
                    <span className="ml-auto flex gap-3">
                        <Mini label="CPU" value={Math.round(latest.cpu_percent)} />
                        <Mini label="Memoria" value={percent(latest.memory_used, latest.memory_total)} />
                        <Mini label="Disco" value={percent(latest.disk_used, latest.disk_total)} />
                    </span>
                )}
                <span aria-hidden="true" className="w-3">
                    {open ? '▾' : '▸'}
                </span>
            </button>

            {open && (
                <div className="flex flex-col gap-3 rounded-lg border border-hair bg-surface p-3">
                    <MachineDetail overview={overview} at={at} now={now} nested />
                    <Connection machine={machine} onKey={onKey} onChange={onChange} />
                </div>
            )}
        </li>
    );
}
