import { useState } from 'react';
import ConnectForm from '../features/machines/ConnectForm';
import KeyNotice from '../features/machines/KeyNotice';
import MachineDashboard from '../features/machines/MachineDashboard';
import { useMachines } from '../features/machines/useMachines';

export default function ComputerPage({ onLogout }: { onLogout: () => void }) {
    // La clave vive solo en la memoria de esta pantalla, hasta que la persona la guarda.
    const [secret, setSecret] = useState<string | null>(null);
    const { state, error, refresh } = useMachines(onLogout, 60_000);
    const computer = state.loaded ? state.machines.find((item) => item.machine.kind === 'computer') : undefined;

    if (computer) {
        return (
            <>
                {secret && <KeyNotice secret={secret} kind="computer" onDone={() => setSecret(null)} />}
                <MachineDashboard id={computer.machine.id} onGone={() => void refresh()} onUnauthorized={onLogout} onKey={setSecret} onChange={refresh} />
            </>
        );
    }

    return (
        <>
            <header className="border-b-2 border-ink pb-3">
                <h1 className="title-enter font-display text-3xl leading-none font-bold md:text-4xl">Tu equipo</h1>
            </header>

            {error && <p className="text-neg">{error}</p>}
            {!state.loaded && !error && <p className="loading-delay text-ink-2">Cargando…</p>}

            {secret && <KeyNotice secret={secret} kind="computer" onDone={() => setSecret(null)} />}
            {state.loaded && !secret && (
                <ConnectForm
                    kind="computer"
                    onConnected={(key) => {
                        setSecret(key);
                        void refresh();
                    }}
                />
            )}
        </>
    );
}
