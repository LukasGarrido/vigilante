import { useCallback, useEffect, useRef, useState } from 'react';
import { ApiError } from '../../api';
import { listMachines, type Overview } from './api';

type State = { loaded: false } | { loaded: true; machines: Overview[]; at: number };

// Pide las máquinas al abrir y cada pocos segundos, mientras la pestaña esté a la vista.
// El error se borra en cuanto una petición vuelve a salir bien.
export function useMachines(onUnauthorized: () => void, every = 15_000) {
    const [state, setState] = useState<State>({ loaded: false });
    const [error, setError] = useState<string | null>(null);
    const unauthorized = useRef(onUnauthorized);
    unauthorized.current = onUnauthorized;

    const refresh = useCallback(
        () =>
            listMachines()
                .then((machines) => {
                    setState({ loaded: true, machines, at: Date.now() });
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

    return { state, error, refresh };
}
