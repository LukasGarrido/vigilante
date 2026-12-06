import { useState } from 'react';
import Button from '../../components/Button';
import ConfirmDialog from '../../components/ConfirmDialog';
import MachineCompare from '../machines/MachineCompare';
import type { Site, SiteData, SiteHistory } from './api';
import { since } from './format';
import { averageResponse } from './metrics';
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

type Change = { data: SiteData; resolve: () => void; reject: (failure: unknown) => void };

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
    // Lo que el formulario espera: se resuelve o se rechaza según lo que decida la persona.
    const [change, setChange] = useState<Change | null>(null);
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
                    <Availability metrics={history.metrics} response={averageResponse(history.buckets)} now={now} />
                </>
            )}

            {open && (
                <div className="flex flex-col gap-4 rounded-lg border border-hair bg-surface p-3">
                    {history && (
                        <>
                            <Details metrics={history.metrics} />
                            <ResponseChart buckets={history.buckets} now={now} />
                            <MachineCompare now={now} />
                            <OutageTable outages={history.outages} now={now} />
                        </>
                    )}
                    {mode === 'edit' ? (
                        <SiteForm
                            initial={site}
                            submitLabel="Guardar"
                            onSubmit={(data) => {
                                if (data.name === site.name && data.url === site.url) return Promise.resolve(void setMode('view'));

                                return new Promise<void>((resolve, reject) => setChange({ data, resolve, reject }));
                            }}
                            onCancel={() => setMode('view')}
                        />
                    ) : (
                        <div className="flex flex-wrap justify-end gap-2">
                            <Button variant="secondary" onClick={() => setMode('edit')}>
                                Editar
                            </Button>
                            <Button variant="danger" onClick={() => setMode('delete')}>
                                Borrar
                            </Button>
                        </div>
                    )}
                </div>
            )}

            {change && (
                <ConfirmDialog
                    title={change.data.url === site.url ? '¿Guardar los cambios?' : '¿Cambiar la URL?'}
                    confirmLabel={change.data.url === site.url ? 'Guardar cambios' : 'Cambiar URL'}
                    tone={change.data.url === site.url ? 'primary' : 'danger'}
                    onConfirm={async () => {
                        try {
                            await onUpdate(change.data);
                            change.resolve();
                            setMode('view');
                        } catch (failure) {
                            change.reject(failure);
                        }
                        setChange(null);
                    }}
                    // Cancelar o Escape: el formulario sigue abierto, tal como estaba.
                    onClose={() => {
                        change.resolve();
                        setChange(null);
                    }}
                >
                    {change.data.url === site.url ? (
                        <p>
                            El nombre cambiará de <strong className="text-ink">{site.name}</strong> a <strong className="text-ink">{change.data.name}</strong>. La URL y el historial no cambian.
                        </p>
                    ) : (
                        <>
                            <p>
                                <strong className="text-ink">{change.data.name}</strong> pasará de {site.url} a {change.data.url}.
                            </p>
                            <p className="mt-2">
                                Se borrarán las revisiones de la dirección anterior, se descartarán sus caídas sin cerrar y el sitio quedará «Sin revisar» hasta la próxima revisión.
                            </p>
                        </>
                    )}
                </ConfirmDialog>
            )}

            {mode === 'delete' && (
                <ConfirmDialog title="¿Borrar este sitio?" confirmLabel="Borrar sitio" onConfirm={onDelete} onClose={() => setMode('view')}>
                    <p>
                        Se borrará <strong className="text-ink">{site.name}</strong> ({site.url}) con sus revisiones y caídas. No se puede
                        deshacer.
                    </p>
                </ConfirmDialog>
            )}
        </li>
    );
}
