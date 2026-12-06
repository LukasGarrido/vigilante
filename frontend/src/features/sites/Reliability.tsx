import type { Metrics, Period } from './api';
import { since, span } from './format';
import { availability, isPartial, watched } from './metrics';

// Lo que se ve siempre en la tarjeta.
export function Availability({ metrics, response, now }: { metrics: Metrics; response: number | null; now: number }) {
    return (
        <p className="flex flex-wrap items-baseline gap-x-4 gap-y-1 text-xs text-ink-2 tabular-nums">
            <Figure label="24 h" period={metrics.day} length="24 h" />
            <Figure label="7 d" period={metrics.week} length="7 d" />
            {response !== null && <span>Media 24 h: {response} ms</span>}
            {metrics.calm_since && <span className="ml-auto">Sin caídas {since(metrics.calm_since, now).toLowerCase()}</span>}
        </p>
    );
}

function Figure({ label, period, length }: { label: string; period: Period; length: string }) {
    return (
        <span>
            {label}: <strong className="text-sm text-ink">{availability(period)}</strong>
            {period.checks > 0 && isPartial(period) && ` (parcial: ${watched(period)} de ${length})`}
        </span>
    );
}

// El resto, al abrir la tarjeta.
export function Details({ metrics }: { metrics: Metrics }) {
    return (
        <section>
            <h3 className="text-[15px] font-bold">Fiabilidad</h3>
            <dl className="mt-1 grid grid-cols-1 gap-2 tabular-nums sm:grid-cols-3">
                <Stat label="Caídas en 7 días" value={String(metrics.outages)} />
                <Stat label="Tiempo caído en 7 días" value={metrics.outages ? span(metrics.downtime_seconds * 1000) : '—'} />
                <Stat label="Respuesta p95 en 24 h" value={metrics.p95_response_ms === null ? '—' : `${metrics.p95_response_ms} ms`} />
            </dl>
            <p className="mt-2 text-xs text-ink-2">
                La disponibilidad sale solo de las revisiones hechas: {watched(metrics.day)} de las últimas 24 h y {watched(metrics.week)} de los
                últimos 7 d. El p95 es el tiempo que no superó el 95 % de las respuestas.
            </p>
        </section>
    );
}

function Stat({ label, value }: { label: string; value: string }) {
    return (
        <div className="rounded border border-hair bg-sunk px-3 py-2">
            <dt className="text-xs text-ink-2">{label}</dt>
            <dd className="text-lg font-bold">{value}</dd>
        </div>
    );
}
