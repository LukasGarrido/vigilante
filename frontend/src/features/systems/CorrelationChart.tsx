import { useRef, useState, type PointerEvent } from 'react';
import { dateTime } from '../sites/format';

const WIDTH = 600;
const HEIGHT = 96;
const PAD = 8;
const DAY = 24 * 60 * 60 * 1000;

const clock = (time: number) => new Date(time).toLocaleTimeString('es', { hour: '2-digit', minute: '2-digit' });

type Props = {
    // La latencia media de los sitios en tramos de media hora, y la CPU de la máquina en tramos de 5 minutos.
    latency: (number | null)[];
    cpu: (number | null)[];
    // La memoria de la máquina, en los mismos tramos que la CPU.
    memory: (number | null)[];
    // Hora a la que terminan ambas series.
    end: number;
};

// Tres series en la misma gráfica y el mismo eje de tiempo: la CPU y la memoria de 0 a 100 %
// y la latencia de 0 a su máximo (la memoria va a rayas para distinguirla de la CPU sin depender del color). Si suben juntas, algo las une.
export default function CorrelationChart({ latency, cpu, memory, end }: Props) {
    const area = useRef<HTMLDivElement>(null);
    const [hover, setHover] = useState<number | null>(null);

    const max = Math.max(1, ...latency.map((value) => value ?? 0));
    const y = (fraction: number) => HEIGHT - PAD - fraction * (HEIGHT - 2 * PAD);
    const x = (fraction: number) => fraction * WIDTH;

    const path = (values: (number | null)[], scale: (value: number) => number) => {
        const runs: string[][] = [[]];
        values.forEach((value, i) => {
            if (value === null) return void runs.push([]);
            runs[runs.length - 1].push(`${x((i + 0.5) / values.length)} ${y(scale(value))}`);
        });

        return runs.filter((points) => points.length > 0).map((points) => (points.length > 1 ? `M${points.join('L')}` : `M${points[0]}h0`));
    };

    function point(event: PointerEvent) {
        const box = area.current!.getBoundingClientRect();
        setHover(Math.min(Math.max((event.clientX - box.left) / box.width, 0), 0.9999));
    }

    const at = (values: (number | null)[]) => (hover === null ? null : values[Math.floor(hover * values.length)]);
    const time = hover === null ? 0 : end - DAY + hover * DAY;
    const latencyNow = at(latency);
    const cpuNow = at(cpu);
    const memoryNow = at(memory);

    return (
        <section className="rounded-lg border border-hair bg-surface p-4 shadow-card">
            <div className="flex flex-wrap items-baseline justify-between gap-2">
                <h3 className="text-[15px] font-bold">Latencia, CPU y memoria</h3>
                <span className="flex flex-wrap gap-3 text-xs text-ink-2">
                    <span className="flex items-center gap-1">
                        <i aria-hidden="true" className="inline-block h-0.5 w-4" style={{ background: 'var(--info)' }} />
                        Latencia de los sitios (hasta {Math.round(max)} ms)
                    </span>
                    <span className="flex items-center gap-1">
                        <i aria-hidden="true" className="inline-block h-0.5 w-4" style={{ background: 'var(--button)' }} />
                        CPU (0 a 100 %)
                    </span>
                    <span className="flex items-center gap-1">
                        <i aria-hidden="true" className="inline-block w-4 border-t-2 border-dashed" style={{ borderColor: 'var(--up)' }} />
                        Memoria (0 a 100 %)
                    </span>
                </span>
            </div>
            <div
                ref={area}
                className="relative mt-1 touch-pan-y rounded"
                role="img"
                aria-label="Latencia de los sitios, y CPU y memoria de la máquina en las últimas 24 horas"
                onPointerMove={point}
                onPointerDown={point}
                onPointerLeave={() => setHover(null)}
            >
                <svg viewBox={`0 0 ${WIDTH} ${HEIGHT}`} preserveAspectRatio="none" className="block h-28 w-full" aria-hidden="true">
                    <line x1="0" x2={WIDTH} y1={HEIGHT - PAD} y2={HEIGHT - PAD} stroke="var(--hair)" strokeWidth="1" vectorEffect="non-scaling-stroke" />
                    {hover !== null && <line x1={x(hover)} x2={x(hover)} y1="0" y2={HEIGHT - PAD} stroke="var(--field)" strokeWidth="1" strokeDasharray="3 3" vectorEffect="non-scaling-stroke" />}
                    {path(cpu, (value) => value / 100).map((d) => (
                        <path key={`c${d}`} d={d} fill="none" stroke="var(--button)" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" vectorEffect="non-scaling-stroke" opacity="0.85" />
                    ))}
                    {path(memory, (value) => value / 100).map((d) => (
                        <path key={`m${d}`} d={d} fill="none" stroke="var(--up)" strokeWidth="2" strokeDasharray="5 4" strokeLinecap="round" strokeLinejoin="round" vectorEffect="non-scaling-stroke" opacity="0.9" />
                    ))}
                    {path(latency, (value) => value / max).map((d) => (
                        <path key={`l${d}`} d={d} fill="none" stroke="var(--info)" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" vectorEffect="non-scaling-stroke" />
                    ))}
                </svg>

                {hover !== null && (
                    <div
                        role="status"
                        className="pointer-events-none absolute bottom-full z-10 mb-1 w-max max-w-64 rounded-lg border border-hair bg-surface px-3 py-2 text-xs shadow-card"
                        style={{ left: `${hover * 100}%`, transform: `translateX(${hover < 0.15 ? '-10%' : hover > 0.85 ? '-90%' : '-50%'})` }}
                    >
                        <p className="font-semibold">
                            {dateTime(new Date(time).toISOString())} · {clock(time)}
                        </p>
                        <dl className="mt-1 grid grid-cols-[auto_auto] gap-x-4 tabular-nums">
                            <dt className="text-ink-2">Latencia media</dt>
                            <dd className="text-right font-semibold">{latencyNow === null || latencyNow === undefined ? 'sin respuesta' : `${latencyNow} ms`}</dd>
                            <dt className="text-ink-2">CPU</dt>
                            <dd className="text-right font-semibold">{cpuNow === null || cpuNow === undefined ? 'sin datos' : `${cpuNow} %`}</dd>
                            <dt className="text-ink-2">Memoria</dt>
                            <dd className="text-right font-semibold">{memoryNow === null || memoryNow === undefined ? 'sin datos' : `${memoryNow} %`}</dd>
                        </dl>
                    </div>
                )}
            </div>
            <div className="flex justify-between text-xs text-ink-2">
                <span>Hace 24 horas</span>
                <span>Ahora</span>
            </div>
        </section>
    );
}
