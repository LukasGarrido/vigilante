import type { Overview } from './api';
import Meter from './Meter';
import { percent } from './format';

type Props = { overview: Overview; onOpen: () => void };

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

// Un servidor en la lista: lo esencial a la vista. Al pulsarlo se abre su dashboard.
export default function MachineCard({ overview, onOpen }: Props) {
    const { machine, online, latest } = overview;

    return (
        <li className={`rounded-lg border shadow-card ${online || !latest ? 'border-hair bg-surface' : 'border-down bg-down-plane'}`}>
            <button type="button" onClick={onOpen} aria-label={`Abrir el dashboard de ${machine.name}`} className="flex w-full flex-wrap items-center gap-3 p-4 text-left">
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
                    ›
                </span>
            </button>
        </li>
    );
}
