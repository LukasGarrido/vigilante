import { bytes } from './format';
import type { MachineProcess } from './api';

// Lo que se ve de cada proceso vigilado en su último reporte. Si la máquina no responde, no se afirma nada.
export default function ProcessList({ processes, online }: { processes: MachineProcess[]; online: boolean }) {
    if (processes.length === 0) return null;

    return (
        <section aria-label="Procesos vigilados" className="flex flex-col gap-2">
            <h3 className="font-display text-sm font-bold">Procesos</h3>
            <ul className="flex flex-col gap-1">
                {processes.map((process) => {
                    const state = !online ? 'unknown' : process.running ? 'up' : 'down';
                    const look = { up: 'border-up bg-up-plane', down: 'border-down bg-down-plane', unknown: 'border-field bg-sunk' }[state];
                    const label = { up: 'En marcha', down: 'Detenido', unknown: 'Sin datos' }[state];

                    return (
                        <li key={process.name} className="flex flex-wrap items-center gap-2">
                            <span className={`rounded border px-2 text-xs leading-5 font-semibold ${look}`}>{label}</span>
                            <span className="font-semibold">{process.name}</span>
                            {process.count > 1 && <span className="text-xs text-ink-2">{process.count} procesos</span>}
                            {online && process.running && (
                                <span className="ml-auto text-xs tabular-nums text-ink-2">
                                    CPU {Math.round(process.cpu_percent * 10) / 10} % · {bytes(process.memory_used)}
                                </span>
                            )}
                        </li>
                    );
                })}
            </ul>
        </section>
    );
}
