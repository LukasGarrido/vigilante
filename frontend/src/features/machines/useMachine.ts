import { useCallback, useEffect, useRef, useState } from 'react';
import { ApiError } from '../../api';
import { showMachine, type Overview, type RangeName } from './api';

type State = { loaded: false } | { loaded: true; overview: Overview; at: number };

// El dashboard de una máquina: se pide al abrir, al cambiar de rango y cada pocos segundos.
// Si la máquina ya no existe se avisa para volver a la lista.
export function useMachine(id: number, range: RangeName, handlers: { onUnauthorized: () => void; onMissing: () => void }, every = 15_000) {
    const [state, setState] = useState<State>({ loaded: false });
    const [error, setError] = useState<string | null>(null);
    const latest = useRef(handlers);
    latest.current = handlers;

    const refresh = useCallback(
        () =>
            showMachine(id, range)
                .then((overview) => {
                    setState({ loaded: true, overview, at: Date.now() });
                    setError(null);
                })
                .catch((failure) => {
                    if (failure instanceof ApiError && failure.status === 401) return latest.current.onUnauthorized();
                    if (failure instanceof ApiError && failure.status === 404) return latest.current.onMissing();
                    setError(failure instanceof ApiError ? failure.message : 'Algo falló.');
                }),
        [id, range],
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
