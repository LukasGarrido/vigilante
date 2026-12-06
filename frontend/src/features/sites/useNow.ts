import { useEffect, useState } from 'react';

// La hora, renovada cada pocos segundos para los textos "Hace…".
export function useNow(every = 10_000) {
    const [now, setNow] = useState(Date.now);

    useEffect(() => {
        const timer = setInterval(() => setNow(Date.now()), every);

        return () => clearInterval(timer);
    }, [every]);

    // Una revisión recién llegada puede ser posterior al último tic.
    return Math.max(now, Date.now());
}
