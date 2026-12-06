import type { Bucket } from './api';

const HALF_HOUR = 30 * 60 * 1000;

// Cada tramo es media hora; en rojo si alguna revisión falló.
export default function UptimeBar({ buckets, now }: { buckets: Bucket[]; now: number }) {
    const failed = buckets.filter((bucket) => bucket.failures > 0).length;

    return (
        <div>
            <div role="img" aria-label={`Últimas 24 horas: ${failed} tramos de media hora con fallos`} className="flex h-5 gap-0.5">
                {buckets.map((bucket, i) => {
                    const start = new Date(now - (buckets.length - i) * HALF_HOUR).toLocaleTimeString('es', { hour: '2-digit', minute: '2-digit' });
                    const color = bucket.failures ? 'bg-down' : bucket.checks ? 'bg-up' : 'bg-sunk';
                    const detail = bucket.checks ? `${bucket.checks} revisiones, ${bucket.failures} con fallo` : 'sin revisiones';

                    return <span key={i} title={`${start} · ${detail}`} className={`flex-1 rounded-xs ${color}`} />;
                })}
            </div>
            <div className="mt-1 flex justify-between text-xs text-ink-2">
                <span>Hace 24 h</span>
                <span>Ahora</span>
            </div>
        </div>
    );
}
