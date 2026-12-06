import type { ReactNode } from 'react';
import { toggleTheme } from './theme';

type Props = { name: string; onLogout: () => void; children: ReactNode };

const accountButton = 'min-h-9 rounded-lg bg-band-ink/10 px-3 font-semibold hover:bg-band-ink/20';

// La barra va a la derecha; en pantallas angostas pasa arriba.
export default function Shell({ name, onLogout, children }: Props) {
    return (
        <div className="min-h-screen md:grid md:grid-cols-[minmax(0,1fr)_15rem]">
            <aside className="flex flex-wrap items-center gap-4 bg-band p-4 text-band-ink md:sticky md:top-0 md:order-last md:h-dvh md:flex-col md:items-stretch md:overflow-y-auto">
                <p className="px-2 font-display text-xl font-bold text-white">vigilante</p>
                <nav aria-label="Secciones" className="flex flex-col gap-1">
                    <span className="hidden px-3 text-xs font-semibold text-band-muted md:block">Monitoreo</span>
                    <a href="/" aria-current="page" className="rounded-lg border-l-3 border-field bg-band-ink/15 px-3 py-2 font-bold text-white">
                        Sitios
                    </a>
                </nav>
                <div className="ml-auto flex flex-wrap items-center gap-2 rounded-lg bg-black/25 p-2 md:mt-auto md:ml-0 md:flex-col md:items-stretch md:p-3">
                    <div className="flex items-center gap-3 pr-1">
                        <span aria-hidden="true" className="grid size-9 place-items-center rounded-lg bg-field font-bold text-[#211c3c]">
                            {name.slice(0, 2).toUpperCase()}
                        </span>
                        <span className="truncate font-semibold text-white">{name}</span>
                    </div>
                    <button type="button" className={accountButton} onClick={toggleTheme}>
                        Cambiar tema
                    </button>
                    <button type="button" className={accountButton} onClick={onLogout}>
                        Cerrar sesión
                    </button>
                </div>
            </aside>
            <main className="mx-auto flex w-full max-w-4xl flex-col gap-4 p-4 md:p-8">{children}</main>
        </div>
    );
}
