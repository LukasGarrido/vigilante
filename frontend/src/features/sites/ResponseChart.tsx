import { useRef, useState, type KeyboardEvent, type PointerEvent } from 'react';
import type { Bucket } from './api';
import { dateTime } from './format';

const WIDTH = 600;
const HEIGHT = 72;
const PAD = 8;
const HALF_HOUR = 30 * 60 * 1000;

const clock = (time: number) => new Date(time).toLocaleTimeString('es', { hour: '2-digit', minute: '2-digit' });

// Un punto por cada media hora con respuestas, unidos solo si son contiguos: así una racha
// corta, o un tramo suelto tras un hueco, se ve igual que una larga. Al pasar el cursor,
// o con las flechas, se ve lo que pasó en ese tramo.
export default function ResponseChart({ buckets, now }: { buckets: Bucket[]; now: number }) {
    const area = useRef<HTMLDivElement>(null);
    const [hover, setHover] = useState<number | null>(null);

    const max = Math.max(0, ...buckets.map((bucket) => bucket.avg_response_ms ?? 0));
    const step = WIDTH / buckets.length;
    const answered = buckets.some((bucket) => bucket.responses > 0);
    const gaps = buckets.some((bucket) => bucket.checks === 0);

    const x = (i: number) => (i + 0.5) * step;
    const y = (ms: number) => HEIGHT - PAD - (ms / (max || 1)) * (HEIGHT - 2 * PAD);

    const runs: string[][] = [[]];
    buckets.forEach(({ avg_response_ms: ms }, i) => {
        if (ms === null) return void runs.push([]);
        runs[runs.length - 1].push(`${x(i)} ${y(ms)}`);
    });

    function point(event: PointerEvent) {
        const box = area.current!.getBoundingClientRect();
        const i = Math.floor(((event.clientX - box.left) / box.width) * buckets.length);
        setHover(Math.min(Math.max(i, 0), buckets.length - 1));
    }

    function key(event: KeyboardEvent) {
        const move = { ArrowLeft: -1, ArrowRight: 1 }[event.key];
        if (!move) return;
        event.preventDefault();
        setHover((current) => Math.min(Math.max((current ?? buckets.length) + move, 0), buckets.length - 1));
    }

    const bucket = hover === null ? undefined : buckets[hover];
    const start = hover === null ? 0 : now - (buckets.length - hover) * HALF_HOUR;

    return (
        <section>
            <div className="flex items-baseline justify-between gap-2">
                <h3 className="text-[15px] font-bold">Tiempo de respuesta</h3>
                {answered && <span className="text-xs text-ink-2">Media por media hora · pico {max} ms</span>}
            </div>
            {!answered ? (
                <p className="text-ink-2">Sin respuestas en las últimas 24 horas.</p>
            ) : (
                <>
                    <div
                        ref={area}
                        className="relative mt-1 touch-pan-y rounded focus-visible:outline-2"
                        tabIndex={0}
                        role="group"
                        aria-label="Tiempo de respuesta por media hora. Usa las flechas para recorrerlo."
                        onPointerMove={point}
                        onPointerDown={point}
                        onPointerLeave={() => setHover(null)}
                        onKeyDown={key}
                        onBlur={() => setHover(null)}
                    >
                        <svg viewBox={`0 0 ${WIDTH} ${HEIGHT}`} preserveAspectRatio="none" className="block h-20 w-full" aria-hidden="true">
                            <line x1="0" x2={WIDTH} y1={HEIGHT - PAD} y2={HEIGHT - PAD} stroke="var(--hair)" strokeWidth="1" vectorEffect="non-scaling-stroke" />
                            {hover !== null && (
                                <line x1={x(hover)} x2={x(hover)} y1="0" y2={HEIGHT - PAD} stroke="var(--field)" strokeWidth="1" strokeDasharray="3 3" vectorEffect="non-scaling-stroke" />
                            )}
                            {runs
                                .filter((points) => points.length > 0)
                                .map((points) => (
                                    <g key={points[0]} fill="none" stroke="var(--button)" strokeLinecap="round" strokeLinejoin="round">
                                        {points.length > 1 && <path d={`M${points.join('L')}`} strokeWidth="2" vectorEffect="non-scaling-stroke" />}
                                        {/* Un tramo de largo cero con extremos redondos es un punto que no se deforma al escalar. */}
                                        <path d={points.map((point) => `M${point}h0`).join('')} strokeWidth="6" vectorEffect="non-scaling-stroke" />
                                    </g>
                                ))}
                            {hover !== null && bucket?.avg_response_ms != null && (
                                <path d={`M${x(hover)} ${y(bucket.avg_response_ms)}h0`} fill="none" stroke="var(--button)" strokeWidth="11" strokeLinecap="round" opacity="0.3" vectorEffect="non-scaling-stroke" />
                            )}
                        </svg>

                        {hover !== null && bucket && (
                            <div
                                role="status"
                                className="pointer-events-none absolute bottom-full z-10 mb-1 w-max max-w-64 rounded-lg border border-hair bg-surface px-3 py-2 text-xs shadow-card"
                                style={{
                                    left: `${(x(hover) / WIDTH) * 100}%`,
                                    transform: `translateX(${hover < 8 ? '-10%' : hover > buckets.length - 9 ? '-90%' : '-50%'})`,
                                }}
                            >
                                <p className="font-semibold">
                                    {dateTime(new Date(start).toISOString())} – {clock(start + HALF_HOUR)}
                                </p>
                                {bucket.checks === 0 ? (
                                    <p className="text-ink-2">Sin revisiones</p>
                                ) : (
                                    <dl className="mt-1 grid grid-cols-[auto_auto] gap-x-4 tabular-nums">
                                        <dt className="text-ink-2">Latencia media</dt>
                                        <dd className="text-right font-semibold">{bucket.avg_response_ms === null ? 'sin respuesta' : `${bucket.avg_response_ms} ms`}</dd>
                                        <dt className="text-ink-2">Revisiones</dt>
                                        <dd className="text-right">{bucket.checks}</dd>
                                        <dt className="text-ink-2">Con fallo</dt>
                                        <dd className="text-right">{bucket.failures}</dd>
                                    </dl>
                                )}
                            </div>
                        )}
                    </div>
                    <div className="flex justify-between text-xs text-ink-2">
                        <span>Hace 24 h</span>
                        <span>Ahora</span>
                    </div>
                    {gaps && <p className="mt-1 text-xs text-ink-2">Los huecos son tramos sin revisiones.</p>}
                </>
            )}
        </section>
    );
}
