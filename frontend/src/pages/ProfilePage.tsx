import type { User } from '../features/auth/api';
import type { SectionPath } from '../components/sections';
import { useSummary, type Summary } from '../features/profile/useSummary';

type Props = { user: User; onNavigate: (path: SectionPath) => void; onLogout: () => void };

// Qué sistemas tienen un sitio caído o un proceso detenido en una máquina que sí responde.
function troubled({ sites, machines, systems }: Summary) {
    return systems.filter((system) => {
        const machine = machines.find((item) => item.machine.id === system.machine_id);
        const down = sites.some((site) => system.site_ids.includes(site.id) && site.status === 'down');
        const stopped = machine?.online === true && machine.processes.some((process) => !process.running);

        return down || stopped;
    });
}

export default function ProfilePage({ user, onNavigate, onLogout }: Props) {
    const { summary, error } = useSummary(onLogout);

    return (
        <>
            <header className="flex flex-wrap items-center gap-4 border-b-2 border-ink pb-4">
                <span aria-hidden="true" className="grid size-14 place-items-center rounded-xl bg-button text-xl font-bold text-white">
                    {user.name.slice(0, 2).toUpperCase()}
                </span>
                <div className="min-w-0 flex-1">
                    <h1 className="title-enter truncate font-display text-3xl leading-none font-bold md:text-4xl">Hola, {user.name}</h1>
                    <p className="mt-1 text-ink-2">
                        {user.email}
                        {user.created_at && <> · Cuenta desde el {new Date(user.created_at).toLocaleDateString('es', { day: 'numeric', month: 'long', year: 'numeric' })}</>}
                    </p>
                </div>
            </header>

            {error && <p className="text-neg">{error}</p>}
            {!summary && !error && <p className="loading-delay text-ink-2">Cargando…</p>}
            {summary && <Overview summary={summary} onNavigate={onNavigate} />}
        </>
    );
}

function Overview({ summary, onNavigate }: { summary: Summary; onNavigate: (path: SectionPath) => void }) {
    const { sites, machines, systems } = summary;
    const down = sites.filter((site) => site.status === 'down');
    const online = machines.filter((item) => item.online);
    const offline = machines.filter((item) => !item.online);
    const sick = troubled(summary);
    const attention = down.length + offline.length + sick.length;

    const cards: { path: SectionPath; title: string; value: string; note: string; bad: boolean }[] = [
        { path: '/', title: 'Sitios', value: `${sites.length - down.length} de ${sites.length}`, note: down.length ? `${down.length} ${down.length === 1 ? 'caído' : 'caídos'}` : 'en línea', bad: down.length > 0 },
        { path: '/servers', title: 'Servidores y equipo', value: `${online.length} de ${machines.length}`, note: offline.length ? `${offline.length} sin conexión` : 'en línea', bad: offline.length > 0 },
        { path: '/systems', title: 'Sistemas', value: `${systems.length - sick.length} de ${systems.length}`, note: sick.length ? `${sick.length} con problemas` : 'en orden', bad: sick.length > 0 },
    ];

    return (
        <>
            <ul className="grid gap-3 sm:grid-cols-3">
                {cards.map((card) => (
                    <li key={card.path}>
                        <button
                            type="button"
                            onClick={() => onNavigate(card.path)}
                            className={`flex h-full w-full flex-col gap-1 rounded-lg border p-4 text-left shadow-card ${card.bad ? 'border-down bg-down-plane' : 'border-hair bg-surface'}`}
                        >
                            <span className="text-xs font-semibold text-ink-2">{card.title}</span>
                            <span className="font-display text-3xl leading-none font-bold tabular-nums">{card.value}</span>
                            <span className="text-sm text-ink-2">{card.note}</span>
                        </button>
                    </li>
                ))}
            </ul>

            <section aria-label="Requiere atención" className="rounded-lg border border-hair bg-surface p-4 shadow-card">
                <h2 className="font-display text-lg font-bold">{attention ? 'Requiere atención' : 'Todo en orden'}</h2>
                {attention === 0 ? (
                    <p className="mt-1 text-ink-2">
                        {sites.length + machines.length + systems.length === 0 ? 'Todavía no vigilas nada. Empieza añadiendo un sitio.' : 'No hay sitios caídos, máquinas sin conexión ni sistemas con problemas.'}
                    </p>
                ) : (
                    <ul className="mt-2 flex flex-col gap-1">
                        {down.map((site) => (
                            <Item key={`s${site.id}`} label="Sitio caído" name={site.name} onOpen={() => onNavigate('/')} />
                        ))}
                        {offline.map((item) => (
                            <Item key={`m${item.machine.id}`} label="Sin conexión" name={item.machine.name} onOpen={() => onNavigate(item.machine.kind === 'computer' ? '/computer' : '/servers')} />
                        ))}
                        {sick.map((system) => (
                            <Item key={`y${system.id}`} label="Sistema con problemas" name={system.name} onOpen={() => onNavigate('/systems')} />
                        ))}
                    </ul>
                )}
            </section>
        </>
    );
}

function Item({ label, name, onOpen }: { label: string; name: string; onOpen: () => void }) {
    return (
        <li>
            <button type="button" onClick={onOpen} className="flex w-full flex-wrap items-center gap-2 rounded text-left hover:underline">
                <span className="rounded border border-down bg-down-plane px-2 text-xs leading-5 font-semibold">{label}</span>
                <span className="font-semibold">{name}</span>
            </button>
        </li>
    );
}
