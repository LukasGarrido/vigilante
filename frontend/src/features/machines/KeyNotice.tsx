import { useState } from 'react';
import Button from '../../components/Button';
import type { Kind } from './api';

type Props = { secret: string; kind: Kind; onDone: () => void };

// La clave se muestra una vez: en el servidor solo queda su hash.
export default function KeyNotice({ secret, kind, onDone }: Props) {
    const [copied, setCopied] = useState(false);
    const windows = kind === 'computer';
    const command = windows
        ? `$env:VIGILANTE_KEY = '${secret}'\n.\\vigilante-agent.exe -url ${window.location.origin}`
        : `export VIGILANTE_KEY='${secret}'\n./vigilante-agent-linux -url ${window.location.origin}`;

    return (
        <section className="flex flex-col gap-3 rounded-lg border border-info bg-info-plane p-5 shadow-card" aria-labelledby="key-title">
            <h2 id="key-title" className="font-display text-xl font-bold">
                Guarda esta clave
            </h2>
            <p>No se vuelve a mostrar. Si la pierdes, crea una nueva y la anterior deja de funcionar.</p>
            <div className="flex flex-wrap items-center gap-2">
                <input readOnly value={secret} aria-label="Clave del agente" onFocus={(event) => event.target.select()} className="min-h-9 min-w-0 flex-1 rounded-lg border border-field bg-surface px-2 font-mono text-sm" />
                <Button
                    variant="secondary"
                    onClick={() =>
                        void navigator.clipboard.writeText(secret).then(() => {
                            setCopied(true);
                            setTimeout(() => setCopied(false), 2000);
                        })
                    }
                >
                    {copied ? 'Copiada' : 'Copiar'}
                </Button>
            </div>
            <div>
                <p className="text-xs font-semibold text-ink-2">{windows ? 'Para ejecutar el agente en PowerShell, en la carpeta donde lo descargaste:' : 'En el servidor, en la carpeta donde copiaste el agente de Linux:'}</p>
                <pre className="mt-1 overflow-x-auto rounded-lg border border-hair bg-surface p-3 text-xs">{command}</pre>
                <p className="mt-1 text-xs text-ink-2">Fuera de tu propio equipo la dirección debe ser https, y el servidor tiene que poder alcanzar vigilante.</p>
            </div>
            <div>
                <Button onClick={onDone}>Ya la guardé</Button>
            </div>
        </section>
    );
}
