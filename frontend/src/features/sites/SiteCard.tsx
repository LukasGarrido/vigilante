import { useState } from 'react';
import Button from '../../components/Button';
import type { Site, SiteData } from './api';
import SiteForm from './SiteForm';

const looks = {
    up: { label: 'En línea', card: 'border-slate-800 bg-slate-900', badge: 'bg-emerald-600' },
    down: { label: 'Caído', card: 'border-red-600 bg-red-950', badge: 'bg-red-600' },
    unknown: { label: 'Sin revisar', card: 'border-slate-800 bg-slate-900', badge: 'bg-slate-600' },
};

type Props = {
    site: Site;
    onUpdate: (data: SiteData) => Promise<void>;
    onDelete: () => Promise<void>;
};

export default function SiteCard({ site, onUpdate, onDelete }: Props) {
    const [mode, setMode] = useState<'view' | 'edit' | 'delete'>('view');
    const look = looks[site.status];

    if (mode === 'edit') {
        return (
            <li className="rounded-lg border border-slate-800 bg-slate-900 p-4">
                <SiteForm
                    initial={site}
                    submitLabel="Guardar"
                    onSubmit={async (data) => {
                        await onUpdate(data);
                        setMode('view');
                    }}
                    onCancel={() => setMode('view')}
                />
            </li>
        );
    }

    return (
        <li className={`flex flex-wrap items-center gap-3 rounded-lg border p-4 ${look.card}`}>
            <span className={`rounded-full px-2 py-0.5 text-xs font-semibold text-white ${look.badge}`}>{look.label}</span>
            <div className="min-w-48 flex-1">
                <p className="font-medium">{site.name}</p>
                <p className="text-sm break-all text-slate-400">{site.url}</p>
            </div>
            {site.last_checked_at && (
                <p className="text-right text-sm text-slate-400">
                    {site.last_status_code ?? 'Sin respuesta'} · {site.last_response_ms} ms
                    <br />
                    {new Date(site.last_checked_at).toLocaleTimeString()}
                </p>
            )}
            {mode === 'delete' ? (
                <div className="flex gap-2">
                    <Button variant="danger" onClick={() => void onDelete()}>
                        Confirmar borrado
                    </Button>
                    <Button variant="ghost" onClick={() => setMode('view')}>
                        Cancelar
                    </Button>
                </div>
            ) : (
                <div className="flex gap-2">
                    <Button variant="ghost" onClick={() => setMode('edit')}>
                        Editar
                    </Button>
                    <Button variant="ghost" onClick={() => setMode('delete')}>
                        Borrar
                    </Button>
                </div>
            )}
        </li>
    );
}
