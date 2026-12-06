import { useEffect, useState, type MouseEvent, type ReactNode } from 'react';
import { profilePath, sections, type SectionPath } from './sections';
import './shell.css';
import ThemeButton from './ThemeButton';

type Props = {
    name: string;
    section: SectionPath;
    onNavigate: (path: SectionPath) => void;
    onLogout: () => void;
    children: ReactNode;
};

const bandButton = 'rounded-lg bg-band-ink/10 font-semibold hover:bg-band-ink/20';

// La barra va a la derecha y se puede ocultar; en pantallas angostas pasa arriba, con un botón "Menú".
export default function Shell({ name, section, onNavigate, onLogout, children }: Props) {
    const [hidden, setHidden] = useState(() => localStorage.getItem('sidebar') === 'hidden');
    const [menu, setMenu] = useState(false);

    useEffect(() => localStorage.setItem('sidebar', hidden ? 'hidden' : 'shown'), [hidden]);

    useEffect(() => {
        const close = (event: KeyboardEvent) => {
            if (event.key === 'Escape') setMenu(false);
        };
        document.addEventListener('keydown', close);

        return () => document.removeEventListener('keydown', close);
    }, []);

    function follow(event: MouseEvent, path: SectionPath) {
        // Con Ctrl o el botón central, el enlace se abre como cualquier otro.
        if (event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
        event.preventDefault();
        setMenu(false);
        onNavigate(path);
    }

    return (
        <div className="shell" data-hidden={hidden || undefined}>
            <a href="#content" className="skip-link">
                Saltar al contenido
            </a>
            <aside className="sidebar bg-band text-band-ink" data-open={menu || undefined}>
                <div className="flex items-center gap-3">
                    <p className="flex-1 px-2 font-display text-xl font-bold text-white">vigilante</p>
                    <button type="button" className={`sidebar-hide size-8 ${bandButton}`} aria-label="Ocultar barra lateral" onClick={() => setHidden(true)}>
                        ›
                    </button>
                    <button type="button" className={`sidebar-menu min-h-11 px-4 ${bandButton}`} aria-expanded={menu} onClick={() => setMenu(!menu)}>
                        Menú
                    </button>
                </div>
                <div className="sidebar-panel">
                    <nav aria-label="Secciones" className="flex flex-col gap-1">
                        <span className="px-3 text-xs font-semibold text-band-muted">Monitoreo</span>
                        {sections.map(({ path, label, icon }) => (
                            <a
                                key={path}
                                href={path}
                                aria-current={section === path ? 'page' : undefined}
                                className="nav-link"
                                onClick={(event) => follow(event, path)}
                            >
                                <svg aria-hidden="true" viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
                                    <path d={icon} />
                                </svg>
                                {label}
                            </a>
                        ))}
                    </nav>
                    <div className="mt-auto flex flex-col gap-2 rounded-lg bg-iris-950/28 p-3">
                        <a
                            href={profilePath}
                            aria-current={section === profilePath ? 'page' : undefined}
                            aria-label={`Tu perfil, ${name}`}
                            className="flex items-center gap-3 rounded-lg p-1 hover:bg-band-ink/10 aria-[current=page]:bg-band-ink/15"
                            onClick={(event) => follow(event, profilePath)}
                        >
                            <span aria-hidden="true" className="grid size-9 place-items-center rounded-lg bg-field font-bold text-iris-950">
                                {name.slice(0, 2).toUpperCase()}
                            </span>
                            <span className="truncate font-semibold text-white">{name}</span>
                        </a>
                        <div className="flex gap-2">
                            <ThemeButton className={bandButton} />
                            <button type="button" className={`min-h-9 flex-1 px-3 ${bandButton}`} onClick={onLogout}>
                                Cerrar sesión
                            </button>
                        </div>
                    </div>
                </div>
            </aside>
            <main id="content" tabIndex={-1} className="screen-enter mx-auto flex w-full max-w-4xl flex-col gap-4 p-4 md:p-8">
                {children}
            </main>
            <button
                type="button"
                className="sidebar-show rounded-lg bg-button text-lg text-white shadow-card hover:bg-button-hover"
                aria-label="Mostrar barra lateral"
                onClick={() => setHidden(false)}
            >
                ‹
            </button>
        </div>
    );
}
