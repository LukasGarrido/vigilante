import { useEffect, useState } from 'react';

export default function App() {
    const [status, setStatus] = useState('Conectando con la API…');

    useEffect(() => {
        fetch('/api/version', { headers: { Accept: 'application/json' } })
            .then((response) => {
                if (!response.ok) throw new Error(`HTTP ${response.status}`);
                return response.json() as Promise<{ laravel: string }>;
            })
            .then(({ laravel }) => setStatus(`API conectada · Laravel ${laravel}`))
            .catch((error: Error) => setStatus(`Sin conexión con la API: ${error.message}`));
    }, []);

    return (
        <main className="flex min-h-screen flex-col items-center justify-center gap-2 bg-slate-950 text-slate-100">
            <h1 className="text-3xl font-semibold">vigilante</h1>
            <p className="text-slate-400">{status}</p>
        </main>
    );
}
