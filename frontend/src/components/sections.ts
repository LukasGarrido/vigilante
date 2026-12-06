import { useEffect, useState } from 'react';

// Las secciones del menú. No hace falta un router: son direcciones sin parámetros.
export const sections = [
    { path: '/', label: 'Sitios', icon: 'M2 10h3l3-6 4 12 3-6h3' },
    { path: '/computer', label: 'Tu equipo', icon: 'M3 4h14v9H3zM7 17h6M10 13v4' },
    { path: '/servers', label: 'Tus servidores', icon: 'M3 3h14v6H3zM3 11h14v6H3zM6 6h.01M6 14h.01' },
    { path: '/systems', label: 'Sistemas', icon: 'M10 2l7 4v8l-7 4-7-4V6zM10 10l7-4M10 10L3 6M10 10v8' },
] as const;

// El perfil no está en el menú: se abre al entrar y desde el nombre de la barra lateral.
export const profilePath = '/profile';

export type SectionPath = (typeof sections)[number]['path'] | typeof profilePath;

// Una dirección desconocida lleva a la primera sección.
const current = (): SectionPath => (location.pathname === profilePath ? profilePath : (sections.find((section) => section.path === location.pathname)?.path ?? '/'));

export function useSection() {
    const [section, setSection] = useState(current);

    useEffect(() => {
        const back = () => setSection(current());
        addEventListener('popstate', back);

        return () => removeEventListener('popstate', back);
    }, []);

    const go = (path: SectionPath) => {
        if (path !== location.pathname) history.pushState(null, '', path);
        setSection(path);
    };

    return [section, go] as const;
}
