import { useEffect, useState, useSyncExternalStore } from 'react';
import { isBusy, subscribe } from './busy';

// A los 150 ms una barra fina, a los 500 ms el contenido se atenúa y a los 3 s un aviso.
// Las acciones rápidas no muestran nada.
export default function Progress() {
    const busy = useSyncExternalStore(subscribe, isBusy);
    const [elapsed, setElapsed] = useState(0);

    useEffect(() => {
        if (!busy) return;
        const timers = [150, 500, 3000].map((delay) => setTimeout(() => setElapsed(delay), delay));

        return () => {
            timers.forEach(clearTimeout);
            setElapsed(0);
        };
    }, [busy]);

    useEffect(() => {
        document.documentElement.toggleAttribute('data-busy', elapsed >= 500);
    }, [elapsed]);

    return (
        <>
            {elapsed >= 150 && <div className="progress-bar" role="progressbar" aria-label="Enviando" />}
            {elapsed >= 3000 && (
                <div role="status" className="fixed inset-x-0 bottom-18 z-50 mx-auto w-fit rounded-full bg-button px-4 py-2 text-white shadow-lg">
                    La conexión está lenta…
                </div>
            )}
        </>
    );
}
