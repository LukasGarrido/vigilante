import { useState } from 'react';
import Button from '../../components/Button';
import type { Site, SiteData, SiteHistory } from './api';
import { since } from './format';
import OutageTable from './OutageTable';
import { Availability, Details } from './Reliability';
import ResponseChart from './ResponseChart';
import SiteForm from './SiteForm';
import UptimeBar from './UptimeBar';

const looks = {
    up: { label: 'En línea', card: 'border-hair bg-surface', chip: 'border-up bg-up-plane' },
    down: { label: 'Caído', card: 'border-down bg-down-plane', chip: 'border-down bg-surface' },
    unknown: { label: 'Sin revisar', card: 'border-hair bg-surface', chip: 'border-field bg-sunk' },
};

type Props = {
    site: Site;
    history?: SiteHistory;
    now: number;
    onUpdate: (data: SiteData) => Promise<void>;
    onDelete: () => Promise<void>;
};

export default function SiteCard({ site, history, now, onUpdate, onDelete }: Props) {
    const [open, setOpen] = useState(false);
    const [mode, setMode] = useState<'view' | 'edit' | 'delete'>('view');
    const look = looks[site.status];
    const outage = site.status === 'down' ? history?.outages.find((item) => !item.resolved_at) : undefined;

    return (
        <li className={`flex flex-col gap-3 rounded-lg border p-4 shadow-card ${look.card}`}>
            <button type="button" aria-expanded={open} onClick={() => setOpen(!open)} className="flex flex-wrap items-center gap-3 text-left">
                <span className={`rounded border px-2 text-xs leading-5 font-semibold ${look.chip}`}>{look.label}</span>
                <span className="min-w-40 flex-1">
                    <span className="block font-bold">{site.name}</span>
                    <span className="block text-xs break-all text-ink-2">{site.url}</span>
                </span>
                {site.last_checked_at && (
                    <span className="ml-auto text-right tabular-nums">
                        <span className="block font-semibold">
                            {outage
                                ? since(outage.started_at, now)
                                : `${site.last_status_code ?? 'Sin respuesta'} · ${site.last_response_ms} ms`}
                        </span>
                        <span className="block text-xs text-ink-2">
                            {outage ? (outage.alerted ? 'Aviso enviado' : 'Aviso aún no enviado') : since(site.last_checked_at, now)}
                        </span>
                    </span>
                )}
                <span aria-hidden="true" className="w-3">
                    {open ? '▾' : '▸'}
                </span>
            </button>

            {history && (
                <>
                    <UptimeBar buckets={history.buckets} now={now} />
                    <Availability metrics={history.metrics} now={now} />
                </>
            )}

            {open && (
                <div className="flex flex-col gap-4 rounded-lg border border-hair bg-surface p-3">
                    {history && (
                        <>
                            <Details metrics={history.metrics} />
                            <ResponseChart buckets={history.buckets} />
                            <OutageTable outages={history.outages} now={now} />
                        </>
                    )}
                    {mode === 'edit' ? (
                        <SiteForm
                            initial={site}
                            submitLabel="Guardar"
                            onSubmit={async (data) => {
                                await onUpdate(data);
                                setMode('view');
                            }}
                            onCancel={() => setMode('view')}
                        />
                    ) : (
                        <div className="flex flex-wrap justify-end gap-2">
                            {mode === 'delete' ? (
                                <>
                                    <Button variant="danger" onClick={() => void onDelete()}>
                                        Confirmar borrado
                                    </Button>
                                    <Button variant="secondary" onClick={() => setMode('view')}>
                                        Cancelar
                                    </Button>
                                </>
                            ) : (
                                <>
                                    <Button variant="secondary" onClick={() => setMode('edit')}>
                                        Editar
                                    </Button>
                                    <Button variant="danger" onClick={() => setMode('delete')}>
                                        Borrar
                                    </Button>
                                </>
                            )}
                        </div>
                    )}
                </div>
            )}
        </li>
    );
}
