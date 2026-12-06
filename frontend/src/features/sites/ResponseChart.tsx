import type { Bucket } from './api';

const WIDTH = 600;
const HEIGHT = 60;

export default function ResponseChart({ buckets }: { buckets: Bucket[] }) {
    const max = Math.max(0, ...buckets.map((bucket) => bucket.avg_response_ms ?? 0));
    const step = WIDTH / buckets.length;

    // Una línea por cada racha con respuestas: los huecos no se unen.
    const lines: string[][] = [[]];
    buckets.forEach(({ avg_response_ms: ms }, i) => {
        if (ms === null) return void lines.push([]);
        const y = HEIGHT - 4 - (ms / (max || 1)) * (HEIGHT - 8);
        lines[lines.length - 1].push(`${i * step},${y}`, `${(i + 1) * step},${y}`);
    });

    return (
        <section>
            <div className="flex items-baseline justify-between gap-2">
                <h3 className="text-[15px] font-bold">Tiempo de respuesta</h3>
                {max > 0 && <span className="text-xs text-ink-2">máx. {max} ms</span>}
            </div>
            {max === 0 && !buckets.some((bucket) => bucket.responses) ? (
                <p className="text-ink-2">Sin respuestas en las últimas 24 horas.</p>
            ) : (
                <svg viewBox={`0 0 ${WIDTH} ${HEIGHT}`} preserveAspectRatio="none" className="mt-1 h-16 w-full" role="img" aria-label={`Tiempo de respuesta en 24 horas, máximo ${max} milisegundos`}>
                    {lines
                        .filter((points) => points.length > 0)
                        .map((points) => (
                            <polyline key={points[0]} points={points.join(' ')} fill="none" stroke="var(--button)" strokeWidth="2" vectorEffect="non-scaling-stroke" />
                        ))}
                </svg>
            )}
        </section>
    );
}
