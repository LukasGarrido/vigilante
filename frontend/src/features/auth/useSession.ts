import { useCallback, useEffect, useState } from 'react';
import { getSession, type Session } from './api';

// Las pestañas comparten la cookie, pero un WebSocket ya abierto sigue recibiendo
// eventos tras salir: hay que avisar a las demás para que lo cierren.
const tabs = new BroadcastChannel('session');

export function useSession() {
    const [session, setSession] = useState<Session | null>(null);
    const [error, setError] = useState<string | null>(null);

    // El backend decide quién ha entrado: se le pregunta de nuevo tras cada cambio.
    const refresh = useCallback(() => {
        getSession()
            .then((loaded) => {
                setSession(loaded);
                setError(null);
            })
            .catch((failure: Error) => setError(failure.message));
    }, []);

    useEffect(() => {
        refresh();
        tabs.addEventListener('message', refresh);

        return () => tabs.removeEventListener('message', refresh);
    }, [refresh]);

    // Para cuando esta pestaña entra, sale o descubre que la sesión terminó.
    const changed = useCallback(() => {
        refresh();
        tabs.postMessage('changed');
    }, [refresh]);

    return { session, error, changed };
}
