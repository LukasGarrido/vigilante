import { useState } from 'react';
import { ApiError } from '../../api';
import Button from '../../components/Button';
import { listMachines, type Overview } from './api';
import MetricChart from './MetricChart';

type Props = { now: number };

// Bajo la gráfica de un sitio: la CPU de una de tus máquinas en las mismas 24 horas,
// para ver si la lentitud del sitio coincide con una máquina al límite.
export default function MachineCompare({ now }: Props) {
    const [machines, setMachines] = useState<Overview[] | null>(null);
    const [chosen, setChosen] = useState('');
    const [at, setAt] = useState(now);
    const [error, setError] = useState<string | null>(null);

    async function load() {
        try {
            setMachines(await listMachines());
            setAt(Date.now());
            setError(null);
        } catch (failure) {
            setError(failure instanceof ApiError ? failure.message : 'Algo falló.');
        }
    }

    if (machines === null) {
        return (
            <div>
                <Button variant="secondary" onClick={() => void load()}>
                    Comparar con una máquina
                </Button>
                {error && <p className="mt-1 text-neg">{error}</p>}
            </div>
        );
    }

    const reporting = machines.filter((item) => item.buckets.some((bucket) => bucket.samples > 0));
    const selected = reporting.find((item) => String(item.machine.id) === chosen);

    return (
        <section className="flex flex-col gap-2">
            {reporting.length === 0 ? (
                <p className="text-ink-2">Ninguna de tus máquinas envió datos en las últimas 24 horas.</p>
            ) : (
                <label className="flex flex-wrap items-center gap-2 text-xs font-semibold text-ink-2">
                    Comparar con
                    <select
                        value={chosen}
                        onChange={(event) => setChosen(event.target.value)}
                        className="min-h-9 rounded-lg border border-field bg-surface px-2 text-sm font-normal text-ink"
                    >
                        <option value="">Elige una máquina</option>
                        {reporting.map((item) => (
                            <option key={item.machine.id} value={item.machine.id}>
                                {item.machine.name}
                            </option>
                        ))}
                    </select>
                </label>
            )}
            {selected && <MetricChart title={`CPU de ${selected.machine.name}`} buckets={selected.buckets} value={(b) => b.cpu_avg} peak={(b) => b.cpu_max} end={at} bucketMs={selected.bucket_seconds * 1000} range={selected.range} />}
        </section>
    );
}
