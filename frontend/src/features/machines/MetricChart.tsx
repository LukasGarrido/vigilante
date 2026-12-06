import { useRef, useState, type KeyboardEvent, type PointerEvent } from 'react';
import { dateTime } from '../sites/format';
import { ranges, type Bucket, type RangeName } from './api';

const WIDTH = 600;
const HEIGHT = 72;
const PAD = 8;

const clock = (time: number) => new Date(time).toLocaleTimeString('es', { hour: '2-digit', minute: '2-digit' });

type Props = {
    title: string;
    buckets: Bucket[];
    // El valor de cada tramo, de 0 a 100, y una línea extra opcional (el pico).
    value: (bucket: Bucket) => number | null;
    peak?: (bucket: Bucket) => number | null;
    // Hora a la que termina el último tramo, y lo que dura cada uno.
    end: number;
    bucketMs: number;
    range: RangeName;
    // Una línea de umbral, en %.
    limit?: number;
    // Más alto, para la gráfica principal.
    tall?: boolean;
};

// Una escala fija de 0 a 100 %: un disco al 60 % no debe verse igual que uno al 95 %.
// Los puntos se unen solo si son contiguos. Al pasar el cursor, o con las flechas, se ve ese tramo.
export default function MetricChart({ title, buckets, value, peak, end, bucketMs, range, limit, tall }: Props) {
    const found = ranges.find((item) => item.name === range);
    const long = found?.long ?? range;
    const recent = found?.recent ?? range;
    const area = useRef<HTMLDivElement>(null);
    const [hover, setHover] = useState<number | null>(null);

    const step = WIDTH / buckets.length;
    const x = (i: number) => (i + 0.5) * step;
    const y = (percent: number) => HEIGHT - PAD - (percent / 100) * (HEIGHT - 2 * PAD);
    const reported = buckets.some((bucket) => bucket.samples > 0);

    const runs: string[][] = [[]];
    buckets.forEach((bucket, i) => {
        const v = value(bucket);
        if (v === null) return void runs.push([]);
        runs[runs.length - 1].push(`${x(i)} ${y(v)}`);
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
    const start = hover === null ? 0 : end - (buckets.length - hover) * bucketMs;
    const hoverValue = bucket ? value(bucket) : null;
    const hoverPeak = bucket && peak ? peak(bucket) : null;

    return (
        <section className="rounded-lg border border-hair bg-surface p-4 shadow-card">
            <div className="flex items-baseline justify-between gap-2">
                <h3 className="text-[15px] font-bold">{title}</h3>
                <span className="text-xs text-ink-2">{recent}</span>
            </div>
            {!reported ? (
                <p className="mt-2 text-ink-2">Sin datos en las últimas 24 horas.</p>
            ) : (
                <>
                    <div
                        ref={area}
                        className="relative mt-1 touch-pan-y rounded focus-visible:outline-2"
                        tabIndex={0}
                        role="group"
                        aria-label={`${title}. ${recent}. Usa las flechas para recorrerlo.`}
                        onPointerMove={point}
                        onPointerDown={point}
                        onPointerLeave={() => setHover(null)}
                        onKeyDown={key}
                        onBlur={() => setHover(null)}
                    >
                        <svg viewBox={`0 0 ${WIDTH} ${HEIGHT}`} preserveAspectRatio="none" className={`block w-full ${tall ? 'h-32' : 'h-20'}`} aria-hidden="true">
                            <line x1="0" x2={WIDTH} y1={HEIGHT - PAD} y2={HEIGHT - PAD} stroke="var(--hair)" strokeWidth="1" vectorEffect="non-scaling-stroke" />
                            <line x1="0" x2={WIDTH} y1={y(100)} y2={y(100)} stroke="var(--hair)" strokeWidth="1" strokeDasharray="2 4" vectorEffect="non-scaling-stroke" />
                            {limit !== undefined && (
                                <line x1="0" x2={WIDTH} y1={y(limit)} y2={y(limit)} stroke="var(--down)" strokeWidth="1" strokeDasharray="4 4" opacity="0.7" vectorEffect="non-scaling-stroke" />
                            )}
                            {hover !== null && (
                                <line x1={x(hover)} x2={x(hover)} y1="0" y2={HEIGHT - PAD} stroke="var(--field)" strokeWidth="1" strokeDasharray="3 3" vectorEffect="non-scaling-stroke" />
                            )}
                            {runs
                                .filter((points) => points.length > 0)
                                .map((points) => (
                                    <path
                                        key={points[0]}
                                        d={points.length > 1 ? `M${points.join('L')}` : `M${points[0]}h0`}
                                        fill="none"
                                        stroke="var(--button)"
                                        strokeWidth={points.length > 1 ? 2 : 6}
                                        strokeLinecap="round"
                                        strokeLinejoin="round"
                                        vectorEffect="non-scaling-stroke"
                                    />
                                ))}
                            {hover !== null && hoverValue !== null && (
                                <path d={`M${x(hover)} ${y(hoverValue)}h0`} fill="none" stroke="var(--button)" strokeWidth="9" strokeLinecap="round" vectorEffect="non-scaling-stroke" />
                            )}
                        </svg>

                        {hover !== null && bucket && (
                            <div
                                role="status"
                                className="pointer-events-none absolute bottom-full z-10 mb-1 w-max max-w-64 rounded-lg border border-hair bg-surface px-3 py-2 text-xs shadow-card"
                                style={{
                                    left: `${(x(hover) / WIDTH) * 100}%`,
                                    transform: `translateX(${hover < 24 ? '-10%' : hover > buckets.length - 25 ? '-90%' : '-50%'})`,
                                }}
                            >
                                <p className="font-semibold">
                                    {dateTime(new Date(start).toISOString())} – {clock(start + bucketMs)}
                                </p>
                                {hoverValue === null ? (
                                    <p className="text-ink-2">Sin datos</p>
                                ) : (
                                    <dl className="mt-1 grid grid-cols-[auto_auto] gap-x-4 tabular-nums">
                                        <dt className="text-ink-2">Media</dt>
                                        <dd className="text-right font-semibold">{hoverValue} %</dd>
                                        {hoverPeak !== null && (
                                            <>
                                                <dt className="text-ink-2">Pico</dt>
                                                <dd className="text-right">{hoverPeak} %</dd>
                                            </>
                                        )}
                                        <dt className="text-ink-2">Reportes</dt>
                                        <dd className="text-right">{bucket.samples}</dd>
                                    </dl>
                                )}
                            </div>
                        )}
                    </div>
                    <div className="flex justify-between text-xs text-ink-2">
                        <span>Hace {long}</span>
                        <span>Ahora</span>
                    </div>
                </>
            )}
        </section>
    );
}
