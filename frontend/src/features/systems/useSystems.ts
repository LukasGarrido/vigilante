import { useCallback, useEffect, useRef, useState } from 'react';
import { ApiError } from '../../api';
import { listMachines, type Overview } from '../machines/api';
import { listHistory, listSites, type Site, type SiteHistory } from '../sites/api';
import { createSystem, deleteSystem, listSystems, updateSystem, type System, type SystemData } from './api';

type Loaded = { systems: System[]; sites: Site[]; histories: Record<number, SiteHistory>; machines: Overview[]; at: number };

// Todo lo que hace falta para ver los sistemas, pedido junto y renovado cada medio minuto.
export function useSystems(onUnauthorized: () => void, every = 30_000) {
    const [data, setData] = useState<Loaded | null>(null);
    const [error, setError] = useState<string | null>(null);
    const unauthorized = useRef(onUnauthorized);
    unauthorized.current = onUnauthorized;

    const refresh = useCallback(
        () =>
            Promise.all([listSystems(), listSites(), listHistory(), listMachines()])
                .then(([systems, sites, histories, machines]) => {
                    setData({ systems, sites, histories: Object.fromEntries(histories.map((history) => [history.site_id, history])), machines, at: Date.now() });
                    setError(null);
                })
                .catch((failure) => {
                    if (failure instanceof ApiError && failure.status === 401) return unauthorized.current();
                    setError(failure instanceof ApiError ? failure.message : 'Algo falló.');
                }),
        [],
    );

    useEffect(() => {
        void refresh();
        const timer = setInterval(() => {
            if (!document.hidden) void refresh();
        }, every);

        return () => clearInterval(timer);
    }, [refresh, every]);

    // Tras cada cambio se vuelve a pedir todo: mover un sitio de sistema cambia también a los otros.
    const create = async (input: SystemData) => {
        await createSystem(input);
        await refresh();
    };
    const update = async (id: number, input: SystemData) => {
        await updateSystem(id, input);
        await refresh();
    };
    const remove = async (id: number) => {
        await deleteSystem(id);
        await refresh();
    };

    return { data, error, create, update, remove };
}
