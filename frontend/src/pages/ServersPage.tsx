import { useState } from 'react';
import Button from '../components/Button';
import ConnectForm from '../features/machines/ConnectForm';
import KeyNotice from '../features/machines/KeyNotice';
import MachineCard from '../features/machines/MachineCard';
import { useMachines } from '../features/machines/useMachines';
import { useNow } from '../features/sites/useNow';

export default function ServersPage({ onLogout }: { onLogout: () => void }) {
    const [adding, setAdding] = useState(false);
    const [secret, setSecret] = useState<string | null>(null);
    const now = useNow();
    const { state, error, refresh } = useMachines(onLogout);
    const servers = state.loaded ? state.machines.filter((item) => item.machine.kind === 'server') : [];
    const online = servers.filter((item) => item.online).length;
    const quiet = servers.filter((item) => !item.online && item.latest).length;

    return (
        <>
            <header className="flex flex-wrap items-end gap-3 border-b-2 border-ink pb-3">
                <h1 className="title-enter flex-1 font-display text-3xl leading-none font-bold md:text-4xl">Tus servidores</h1>
                <Button aria-expanded={adding} onClick={() => setAdding(!adding)}>
                    Añadir servidor
                </Button>
            </header>

            {error && <p className="text-neg">{error}</p>}
            {!state.loaded && !error && <p className="text-ink-2">Cargando…</p>}

            {secret && <KeyNotice secret={secret} kind="server" onDone={() => setSecret(null)} />}
            {adding && (
                <ConnectForm
                    kind="server"
                    onCancel={() => setAdding(false)}
                    onConnected={(key) => {
                        setAdding(false);
                        setSecret(key);
                        void refresh();
                    }}
                />
            )}

            {state.loaded && servers.length === 0 && !adding && !secret && (
                <div className="rounded-lg border border-dashed border-field bg-surface p-8 text-center">
                    <p className="font-display text-xl font-bold">Todavía no vigilas ningún servidor</p>
                    <p className="mx-auto mt-2 max-w-md text-ink-2">
                        Añade uno, copia su clave y ejecuta el agente dentro del servidor. Para que pueda enviar datos, el servidor debe alcanzar vigilante por HTTPS.
                    </p>
                </div>
            )}

            {state.loaded && servers.length > 0 && (
                <>
                    <p className="flex flex-wrap gap-x-4 text-ink-2" aria-live="polite">
                        <span>
                            <strong className="text-ink">{online}</strong> de {servers.length} en línea
                        </span>
                        {quiet > 0 && (
                            <span className="text-neg">
                                <strong>{quiet}</strong> sin enviar datos
                            </span>
                        )}
                    </p>
                    <ul className="flex flex-col gap-3">
                        {servers.map((overview) => (
                            <MachineCard key={overview.machine.id} overview={overview} at={state.at} now={now} onKey={setSecret} onChange={refresh} />
                        ))}
                    </ul>
                </>
            )}
        </>
    );
}
