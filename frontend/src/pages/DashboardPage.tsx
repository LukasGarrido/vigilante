import { useState } from 'react';
import Button from '../components/Button';
import Shell from '../components/Shell';
import { logout, type User } from '../features/auth/api';
import { orders, sortSites, type Order } from '../features/sites/order';
import SiteCard from '../features/sites/SiteCard';
import SiteForm from '../features/sites/SiteForm';
import Summary from '../features/sites/Summary';
import { useNow } from '../features/sites/useNow';
import { useSites } from '../features/sites/useSites';

type Props = { user: User; reverbKey: string; onLogout: () => void };

export default function DashboardPage({ user, reverbKey, onLogout }: Props) {
    const { sites, histories, error, connected, create, update, remove } = useSites(reverbKey, user.id, onLogout);
    const [adding, setAdding] = useState(false);
    const [order, setOrder] = useState<Order>('status');
    const now = useNow();
    const sorted = sites && sortSites(sites, histories, order);

    return (
        <Shell name={user.name} onLogout={() => void logout().finally(onLogout)}>
            <header className="flex flex-wrap items-end gap-3 border-b-2 border-ink pb-3">
                <h1 className="title-enter flex-1 font-display text-3xl leading-none font-bold md:text-4xl">Tus sitios</h1>
                <span className={`rounded border px-2 text-xs leading-5 font-semibold ${connected ? 'border-up bg-up-plane' : 'border-field bg-sunk'}`}>
                    {connected ? 'En vivo' : 'Reconectando…'}
                </span>
                <Button aria-expanded={adding} onClick={() => setAdding(!adding)}>
                    Añadir sitio
                </Button>
            </header>

            {adding && (
                <div className="rounded-lg border border-hair bg-surface p-4 shadow-card">
                    <SiteForm
                        submitLabel="Guardar sitio"
                        onSubmit={async (data) => {
                            await create(data);
                            setAdding(false);
                        }}
                        onCancel={() => setAdding(false)}
                    />
                </div>
            )}

            {error && <p className="text-neg">{error}</p>}
            {sorted === null && !error && <p className="text-ink-2">Cargando…</p>}
            {sorted?.length === 0 && <p className="text-ink-2">Todavía no vigilas ningún sitio.</p>}

            {sorted && sorted.length > 0 && (
                <>
                    <Summary sites={sorted} histories={histories} now={now} />
                    {sorted.length > 1 && (
                        <div role="group" aria-label="Ordenar sitios" className="flex flex-wrap items-center justify-end gap-1 text-xs">
                            <span className="mr-1 text-ink-2">Ordenar:</span>
                            {orders.map(([value, label]) => (
                                <button
                                    key={value}
                                    type="button"
                                    aria-pressed={order === value}
                                    onClick={() => setOrder(value)}
                                    className="rounded border border-transparent px-2 py-1 text-ink-2 hover:bg-sunk aria-pressed:border-hair aria-pressed:bg-surface aria-pressed:font-semibold aria-pressed:text-ink"
                                >
                                    {label}
                                </button>
                            ))}
                        </div>
                    )}
                    <ul className="flex flex-col gap-3">
                        {sorted.map((site) => (
                            <SiteCard
                                key={site.id}
                                site={site}
                                history={histories[site.id]}
                                now={now}
                                onUpdate={(data) => update(site.id, data)}
                                onDelete={() => remove(site.id)}
                            />
                        ))}
                    </ul>
                </>
            )}
        </Shell>
    );
}
