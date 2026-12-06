import { useState } from 'react';
import Connection from '../features/machines/Connection';
import ConnectForm from '../features/machines/ConnectForm';
import KeyNotice from '../features/machines/KeyNotice';
import MachineDetail from '../features/machines/MachineDetail';
import { useMachines } from '../features/machines/useMachines';
import { useNow } from '../features/sites/useNow';

export default function ComputerPage({ onLogout }: { onLogout: () => void }) {
    // La clave vive solo en la memoria de esta pantalla, hasta que la persona la guarda.
    const [secret, setSecret] = useState<string | null>(null);
    const now = useNow();
    const { state, error, refresh } = useMachines(onLogout);
    const computer = state.loaded ? state.machines.find((item) => item.machine.kind === 'computer') : undefined;

    return (
        <>
            <header className="border-b-2 border-ink pb-3">
                <h1 className="title-enter font-display text-3xl leading-none font-bold md:text-4xl">{computer?.machine.name ?? 'Tu equipo'}</h1>
                {computer && <p className="mt-1 text-xs text-ink-2">Tu equipo</p>}
            </header>

            {error && <p className="text-neg">{error}</p>}
            {!state.loaded && !error && <p className="text-ink-2">Cargando…</p>}

            {secret && <KeyNotice secret={secret} kind="computer" onDone={() => setSecret(null)} />}
            {state.loaded && !computer && !secret && (
                <ConnectForm
                    kind="computer"
                    onConnected={(key) => {
                        setSecret(key);
                        void refresh();
                    }}
                />
            )}
            {state.loaded && computer && (
                <>
                    <MachineDetail overview={computer} at={state.at} now={now} />
                    <div className="rounded-lg border border-hair bg-surface p-4 shadow-card">
                        <h2 className="font-bold">Conexión</h2>
                        <div className="mt-2">
                            <Connection machine={computer.machine} onKey={setSecret} onChange={refresh} />
                        </div>
                    </div>
                </>
            )}
        </>
    );
}
