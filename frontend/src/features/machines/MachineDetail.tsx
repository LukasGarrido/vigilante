import type { ReactNode } from 'react';
import { since, span } from '../sites/format';
import type { Overview } from './api';
import { bytes, percent, uptime } from './format';
import Meter from './Meter';
import MetricChart from './MetricChart';

// `nested` es para cuando la tarjeta que lo contiene ya muestra el estado y los datos de la máquina.
type Props = { overview: Overview; at: number; now: number; nested?: boolean; extra?: ReactNode };

const tones = { up: 'bg-up', down: 'bg-down', info: 'bg-info' };
const planes = { up: 'bg-up-plane', down: 'bg-down-plane', info: 'bg-info-plane' };

function Figure({ label, value, hint, meter }: { label: string; value: string; hint: string; meter?: number }) {
    const tone = meter === undefined ? 'info' : meter >= 90 ? 'down' : 'up';

    return (
        <div className={`overflow-hidden rounded-lg border border-hair shadow-card ${planes[tone]}`}>
            <dt className={`px-4 py-2 text-xs font-bold tracking-wide text-white uppercase ${tones[tone]}`}>{label}</dt>
            <dd className="px-4 pt-2 text-2xl font-bold tabular-nums">{value}</dd>
            {meter !== undefined && (
                <dd className="px-4 pt-1">
                    <Meter label={label} value={meter} />
                </dd>
            )}
            <dd className="px-4 pt-1 pb-3 text-xs break-words">{hint}</dd>
        </div>
    );
}

// Lo que se ve de una máquina: estado, cifras de ahora y lo que pasó en las últimas 24 horas.
export default function MachineDetail({ overview, at, now, nested, extra }: Props) {
    const { machine, online, latest, buckets } = overview;
    const chart = { end: at, bucketMs: overview.bucket_seconds * 1000, range: overview.range, limit: 90 };
    const memory = latest ? percent(latest.memory_used, latest.memory_total) : 0;
    const disk = latest ? percent(latest.disk_used, latest.disk_total) : 0;
    const facts = [machine.hostname, machine.platform, machine.cores && `${machine.cores} núcleos`].filter(Boolean).join(' · ');

    return (
        <div className="flex flex-col gap-4">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
                {!nested && (
                    <>
                        <span className={`rounded border px-2 text-xs leading-5 font-semibold ${online ? 'border-up bg-up-plane' : 'border-down bg-down-plane'}`}>
                            {online ? 'En línea' : 'Sin conexión'}
                        </span>
                        {facts && <p className="text-ink-2">{facts}</p>}
                    </>
                )}
                <p className={nested ? 'text-xs text-ink-2' : 'ml-auto text-xs text-ink-2'}>
                    {machine.last_seen_at ? `Último dato: ${since(machine.last_seen_at, now)}` : 'Esperando el primer dato del agente'}
                </p>
            </div>

            {!latest ? (
                <p className="rounded-lg border border-dashed border-field bg-surface p-5 text-ink-2">
                    Todavía no llegan datos. Ejecuta el agente con la clave de esta máquina; si la perdiste, crea una nueva.
                </p>
            ) : (
                <>
                    <dl className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
                        <Figure label="CPU" value={`${Math.round(latest.cpu_percent)} %`} meter={Math.round(latest.cpu_percent)} hint={machine.cores ? `${machine.cores} núcleos` : 'Uso actual'} />
                        <Figure label="Memoria" value={`${memory} %`} meter={memory} hint={`${bytes(latest.memory_used)} de ${bytes(latest.memory_total)}`} />
                        <Figure label="Disco" value={`${disk} %`} meter={disk} hint={`${bytes(latest.disk_used)} de ${bytes(latest.disk_total)}`} />
                        <Figure label="Encendido" value={uptime(latest.uptime_seconds)} hint="Desde el último arranque" />
                    </dl>
                    {extra}
                    <MetricChart title="CPU" buckets={buckets} value={(b) => b.cpu_avg} peak={(b) => b.cpu_max} {...chart} tall />
                    <div className="grid gap-4 md:grid-cols-2">
                        <MetricChart title="Memoria" buckets={buckets} value={(b) => b.memory_percent} {...chart} />
                        <MetricChart title="Disco" buckets={buckets} value={(b) => b.disk_percent} {...chart} />
                    </div>
                    <p className="text-xs text-ink-2">Cada punto promedia {span(overview.bucket_seconds * 1000)} de reportes. La línea roja es el límite del 90 %.</p>
                </>
            )}
        </div>
    );
}
