import { span } from '../sites/format';
import type { Overview } from './api';

// Lo que pasó en el rango, calculado con los tramos que ya están en pantalla.
export function summarize(overview: Overview) {
    const reported = overview.buckets.filter((bucket) => bucket.samples > 0);
    const samples = reported.reduce((total, bucket) => total + bucket.samples, 0);
    const first = overview.buckets.findIndex((bucket) => bucket.samples > 0);

    return {
        cpuAvg: samples ? Math.round(reported.reduce((total, bucket) => total + (bucket.cpu_avg ?? 0) * bucket.samples, 0) / samples) : null,
        cpuPeak: reported.length ? Math.round(Math.max(...reported.map((bucket) => bucket.cpu_max ?? 0))) : null,
        memoryPeak: reported.length ? Math.round(Math.max(...reported.map((bucket) => bucket.memory_percent ?? 0))) : null,
        // Los tramos vacíos desde el primer dato: antes de eso la máquina aún no existía.
        silentMs: first < 0 ? 0 : overview.buckets.slice(first).filter((bucket) => bucket.samples === 0).length * overview.bucket_seconds * 1000,
    };
}

function Tile({ label, value, hint, tone = 'info' }: { label: string; value: string; hint: string; tone?: 'info' | 'down' }) {
    return (
        <div className={`rounded-lg border border-hair p-3 shadow-card ${tone === 'down' ? 'bg-down-plane' : 'bg-surface'}`}>
            <dt className="text-xs font-semibold text-ink-2">{label}</dt>
            <dd className="text-xl font-bold tabular-nums">{value}</dd>
            <dd className="text-xs text-ink-2">{hint}</dd>
        </div>
    );
}

export default function RangeSummary({ overview }: { overview: Overview }) {
    const { cpuAvg, cpuPeak, memoryPeak, silentMs } = summarize(overview);
    const percent = (value: number | null) => (value === null ? '—' : `${value} %`);

    return (
        <section aria-label="Resumen del rango">
            <dl className="grid grid-cols-2 gap-3 xl:grid-cols-4">
                <Tile label="CPU media" value={percent(cpuAvg)} hint="En el rango" />
                <Tile label="CPU pico" value={percent(cpuPeak)} hint="El tramo más alto" />
                <Tile label="Memoria pico" value={percent(memoryPeak)} hint="Media del tramo más alto" />
                <Tile label="Sin datos" value={silentMs ? span(silentMs) : 'Ninguno'} hint="Desde el primer dato" tone={silentMs ? 'down' : 'info'} />
            </dl>
            <div role="img" aria-label="Tramos con datos y sin datos" className="mt-3 flex h-2 gap-px overflow-hidden rounded-full">
                {overview.buckets.map((bucket, i) => (
                    <span key={i} className={`flex-1 ${bucket.samples > 0 ? 'bg-up' : 'bg-sunk'}`} />
                ))}
            </div>
            <p className="mt-1 text-xs text-ink-2">Verde: la máquina envió datos. Gris: sin datos.</p>
        </section>
    );
}
