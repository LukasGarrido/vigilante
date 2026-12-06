import { useEffect, useRef, useState } from 'react';
import { ApiError } from '../../api';
import { listMachines, type Overview } from '../machines/api';
import { listSites, type Site } from '../sites/api';
import { listSystems, type System } from '../systems/api';

export type Summary = { sites: Site[]; machines: Overview[]; systems: System[] };

// Lo justo para el resumen del perfil, renovado cada medio minuto.
export function useSummary(onUnauthorized: () => void, every = 30_000) {
    const [summary, setSummary] = useState<Summary | null>(null);
    const [error, setError] = useState<string | null>(null);
    const unauthorized = useRef(onUnauthorized);
    unauthorized.current = onUnauthorized;

    useEffect(() => {
        const refresh = () =>
            Promise.all([listSites(), listMachines(), listSystems()])
                .then(([sites, machines, systems]) => {
                    setSummary({ sites, machines, systems });
                    setError(null);
                })
                .catch((failure) => {
                    if (failure instanceof ApiError && failure.status === 401) return unauthorized.current();
                    setError(failure instanceof ApiError ? failure.message : 'Algo falló.');
                });

        void refresh();
        const timer = setInterval(() => {
            if (!document.hidden) void refresh();
        }, every);

        return () => clearInterval(timer);
    }, [every]);

    return { summary, error };
}
