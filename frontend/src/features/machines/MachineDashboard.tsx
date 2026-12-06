import { useState } from 'react';
import Button from '../../components/Button';
import { useNow } from '../sites/useNow';
import { ranges, type RangeName } from './api';
import Connection from './Connection';
import MachineDetail from './MachineDetail';
import RangeSummary from './RangeSummary';
import { useMachine } from './useMachine';

type Props = {
    id: number;
    // Para volver a la lista de servidores. El equipo no tiene lista a la que volver.
    onBack?: () => void;
    // Cuando la máquina deja de existir (se desconectó).
    onGone: () => void;
    onUnauthorized: () => void;
    onKey: (key: string) => void;
    // Tras desconectar o crear clave, para que la lista se ponga al día.
    onChange: () => Promise<unknown>;
};

// El dashboard de una máquina: el rango se elige arriba y todo lo de abajo lo sigue.
export default function MachineDashboard({ id, onBack, onGone, onUnauthorized, onKey, onChange }: Props) {
    const [range, setRange] = useState<RangeName>('24h');
    const now = useNow();
    const { state, error, refresh } = useMachine(id, range, { onUnauthorized, onMissing: onGone });

    return (
        <>
            <header className="flex flex-wrap items-end gap-3 border-b-2 border-ink pb-3">
                <h1 className="title-enter min-w-0 flex-1 font-display text-3xl leading-none font-bold break-words md:text-4xl">
                    {state.loaded ? state.overview.machine.name : 'Cargando…'}
                </h1>
                <div role="group" aria-label="Rango de tiempo" className="flex gap-1 text-xs">
                    {ranges.map((item) => (
                        <button
                            key={item.name}
                            type="button"
                            aria-pressed={range === item.name}
                            onClick={() => setRange(item.name)}
                            className="min-h-9 rounded-lg border border-hair px-3 font-semibold text-ink-2 hover:bg-sunk aria-pressed:border-button aria-pressed:bg-button aria-pressed:text-white"
                        >
                            {item.label}
                        </button>
                    ))}
                </div>
                {onBack && (
                    <Button variant="secondary" onClick={onBack}>
                        Todos los servidores
                    </Button>
                )}
            </header>

            {error && <p className="text-neg">{error}</p>}
            {!state.loaded && !error && <p className="loading-delay text-ink-2">Cargando…</p>}

            {state.loaded && (
                <>
                    <MachineDetail overview={state.overview} at={state.at} now={now} extra={state.overview.latest && <RangeSummary overview={state.overview} />} />
                    <div className="rounded-lg border border-hair bg-surface p-4 shadow-card">
                        <h2 className="font-bold">Conexión</h2>
                        <div className="mt-2">
                            <Connection
                                machine={state.overview.machine}
                                onKey={onKey}
                                // Una máquina desconectada ya no existe: al pedirla otra vez da 404 y se vuelve a la lista.
                                onChange={async () => {
                                    await onChange();
                                    await refresh();
                                }}
                            />
                        </div>
                    </div>
                </>
            )}
        </>
    );
}
