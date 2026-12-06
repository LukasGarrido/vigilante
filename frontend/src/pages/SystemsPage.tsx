import { useState } from 'react';
import Button from '../components/Button';
import SystemCard from '../features/systems/SystemCard';
import SystemForm from '../features/systems/SystemForm';
import { useSystems } from '../features/systems/useSystems';
import { useNow } from '../features/sites/useNow';

export default function SystemsPage({ onLogout }: { onLogout: () => void }) {
    const [adding, setAdding] = useState(false);
    const now = useNow();
    const { data, error, create, update, remove } = useSystems(onLogout);

    return (
        <>
            <header className="flex flex-wrap items-end gap-3 border-b-2 border-ink pb-3">
                <h1 className="title-enter flex-1 font-display text-3xl leading-none font-bold md:text-4xl">Sistemas</h1>
                <Button aria-expanded={adding} onClick={() => setAdding(!adding)}>
                    Añadir sistema
                </Button>
            </header>

            {error && <p className="text-neg">{error}</p>}
            {!data && !error && <p className="loading-delay text-ink-2">Cargando…</p>}

            {data && adding && (
                <div className="rounded-lg border border-hair bg-surface p-4 shadow-card">
                    <SystemForm
                        machines={data.machines}
                        sites={data.sites}
                        systems={data.systems}
                        submitLabel="Guardar sistema"
                        onSubmit={async (input) => {
                            await create(input);
                            setAdding(false);
                        }}
                        onCancel={() => setAdding(false)}
                    />
                </div>
            )}

            {data && data.systems.length === 0 && !adding && (
                <div className="rounded-lg border border-dashed border-field bg-surface p-8 text-center">
                    <p className="font-display text-xl font-bold">Todavía no tienes sistemas</p>
                    <p className="mx-auto mt-2 max-w-md text-ink-2">
                        Un sistema junta lo que corre en una máquina con los sitios que muestran cómo responde, para ver su latencia junto a la CPU y la memoria.
                    </p>
                </div>
            )}

            {data && data.systems.length > 0 && (
                <ul className="flex flex-col gap-3">
                    {data.systems.map((system) => (
                        <SystemCard
                            key={system.id}
                            system={system}
                            sites={data.sites.filter((site) => system.site_ids.includes(site.id))}
                            machines={data.machines}
                            systems={data.systems}
                            allSites={data.sites}
                            histories={data.histories}
                            at={data.at}
                            now={now}
                            onUpdate={(input) => update(system.id, input)}
                            onDelete={() => remove(system.id)}
                        />
                    ))}
                </ul>
            )}
        </>
    );
}
