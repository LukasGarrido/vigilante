import Button from '../components/Button';
import { logout, type User } from '../features/auth/api';
import SiteCard from '../features/sites/SiteCard';
import SiteForm from '../features/sites/SiteForm';
import { useSites } from '../features/sites/useSites';

type Props = { user: User; reverbKey: string; onLogout: () => void };

export default function DashboardPage({ user, reverbKey, onLogout }: Props) {
    const { sites, error, connected, create, update, remove } = useSites(reverbKey, user.id, onLogout);

    return (
        <main className="mx-auto flex max-w-3xl flex-col gap-6 p-4">
            <header className="flex flex-wrap items-center gap-3">
                <h1 className="flex-1 text-3xl font-semibold">vigilante</h1>
                <span className={`text-sm ${connected ? 'text-emerald-400' : 'text-amber-400'}`}>
                    {connected ? '● En vivo' : '○ Reconectando…'}
                </span>
                <span className="text-sm text-slate-400">{user.name}</span>
                <Button variant="ghost" onClick={() => void logout().finally(onLogout)}>
                    Salir
                </Button>
            </header>

            <SiteForm submitLabel="Añadir sitio" onSubmit={create} />

            {error && <p className="text-red-400">{error}</p>}
            {sites === null && !error && <p className="text-slate-400">Cargando…</p>}
            {sites?.length === 0 && <p className="text-slate-400">Todavía no vigilas ningún sitio.</p>}

            <ul className="flex flex-col gap-3">
                {sites?.map((site) => (
                    <SiteCard key={site.id} site={site} onUpdate={(data) => update(site.id, data)} onDelete={() => remove(site.id)} />
                ))}
            </ul>
        </main>
    );
}
