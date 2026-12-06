import { useState } from 'react';
import Button from '../components/Button';
import { percent } from '../features/machines/format';
import ConnectForm from '../features/machines/ConnectForm';
import KeyNotice from '../features/machines/KeyNotice';
import MachineCard from '../features/machines/MachineCard';
import MachineDashboard from '../features/machines/MachineDashboard';
import { useMachines } from '../features/machines/useMachines';

function Figure({ label, value, hint, bad }: { label: string; value: string; hint: string; bad?: boolean }) {
    return (
        <div className={`rounded-lg border border-hair p-3 shadow-card ${bad ? 'bg-down-plane' : 'bg-surface'}`}>
            <dt className="text-xs font-semibold text-ink-2">{label}</dt>
            <dd className="text-xl font-bold tabular-nums">{value}</dd>
            <dd className="text-xs break-words text-ink-2">{hint}</dd>
        </div>
    );
}

export default function ServersPage({ onLogout }: { onLogout: () => void }) {
    const [adding, setAdding] = useState(false);
    const [secret, setSecret] = useState<string | null>(null);
    // El servidor abierto en su dashboard. No hay router: es estado de esta pantalla.
    const [open, setOpen] = useState<number | null>(null);
    const { state, error, refresh } = useMachines(onLogout);
    const servers = state.loaded ? state.machines.filter((item) => item.machine.kind === 'server') : [];
    const reporting = servers.filter((item) => item.latest);
    const online = servers.filter((item) => item.online).length;
    const quiet = servers.filter((item) => !item.online && item.latest).length;
    const withLatest = reporting.flatMap((item) => (item.latest ? [{ item, latest: item.latest }] : []));
    const cpu = withLatest.length ? Math.round(withLatest.reduce((total, { latest }) => total + latest.cpu_percent, 0) / withLatest.length) : null;
    const fullest = withLatest.reduce<{ name: string; value: number } | null>((best, { item, latest }) => {
        const value = percent(latest.disk_used, latest.disk_total);

        return !best || value > best.value ? { name: item.machine.name, value } : best;
    }, null);

    if (open !== null) {
        return (
            <>
                {secret && <KeyNotice secret={secret} kind="server" onDone={() => setSecret(null)} />}
                <MachineDashboard id={open} onBack={() => setOpen(null)} onGone={() => setOpen(null)} onUnauthorized={onLogout} onKey={setSecret} onChange={refresh} />
            </>
        );
    }

    return (
        <>
            <header className="flex flex-wrap items-end gap-3 border-b-2 border-ink pb-3">
                <h1 className="title-enter flex-1 font-display text-3xl leading-none font-bold md:text-4xl">Tus servidores</h1>
                <Button aria-expanded={adding} onClick={() => setAdding(!adding)}>
                    Añadir servidor
                </Button>
            </header>

            {error && <p className="text-neg">{error}</p>}
            {!state.loaded && !error && <p className="loading-delay text-ink-2">Cargando…</p>}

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
                    <dl className="grid grid-cols-2 gap-3 xl:grid-cols-4" aria-live="polite">
                        <Figure label="En línea" value={`${online} de ${servers.length}`} hint={quiet ? `${quiet} sin enviar datos` : 'Todos al día'} bad={quiet > 0} />
                        <Figure label="CPU media" value={cpu === null ? '—' : `${cpu} %`} hint="Ahora, entre los que reportan" />
                        <Figure
                            label="Disco más lleno"
                            value={fullest ? `${fullest.value} %` : '—'}
                            hint={fullest?.name ?? 'Sin datos'}
                            bad={(fullest?.value ?? 0) >= 90}
                        />
                        <Figure label="Sin datos aún" value={String(servers.length - reporting.length)} hint="Esperando al agente" />
                    </dl>
                    <ul className="flex flex-col gap-3">
                        {servers.map((overview) => (
                            <MachineCard key={overview.machine.id} overview={overview} onOpen={() => setOpen(overview.machine.id)} />
                        ))}
                    </ul>
                </>
            )}
        </>
    );
}
