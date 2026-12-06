import { useState, type FormEvent } from 'react';
import type { ApiError } from '../../api';
import Button from '../../components/Button';
import Field from '../../components/Field';
import type { Overview } from '../machines/api';
import type { Site } from '../sites/api';
import type { System, SystemData } from './api';

type Props = {
    initial?: System;
    machines: Overview[];
    sites: Site[];
    systems: System[];
    submitLabel: string;
    onSubmit: (data: SystemData) => Promise<void>;
    onCancel: () => void;
};

// Nombre, la máquina donde corre y los sitios que muestran cómo responde.
export default function SystemForm({ initial, machines, sites, systems, submitLabel, onSubmit, onCancel }: Props) {
    const [error, setError] = useState<ApiError | null>(null);
    const [busy, setBusy] = useState(false);
    const [chosen, setChosen] = useState(() => new Set(initial?.site_ids));

    async function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        const form = new FormData(event.currentTarget);
        const machine = String(form.get('machine_id') ?? '');
        setBusy(true);
        setError(null);
        try {
            await onSubmit({ name: String(form.get('name') ?? ''), machine_id: machine ? Number(machine) : null, site_ids: [...chosen] });
        } catch (failure) {
            setError(failure as ApiError);
        } finally {
            setBusy(false);
        }
    }

    const fields = error?.fields ?? {};
    const owner = (site: Site) => systems.find((system) => system.id !== initial?.id && system.site_ids.includes(site.id));

    return (
        <form onSubmit={submit} className="flex flex-col gap-4">
            <div className="flex flex-wrap items-start gap-3">
                <Field label="Nombre" name="name" required maxLength={255} defaultValue={initial?.name} errors={fields.name} />
                <label className="flex flex-col gap-1 text-xs font-semibold text-ink-2">
                    Corre en
                    <select
                        name="machine_id"
                        defaultValue={initial?.machine_id ?? ''}
                        className="min-h-9 rounded-lg border border-field bg-surface px-2 text-sm font-normal text-ink"
                    >
                        <option value="">Ninguna máquina</option>
                        {machines.map((item) => (
                            <option key={item.machine.id} value={item.machine.id}>
                                {item.machine.name} {item.machine.kind === 'computer' ? '(tu equipo)' : ''}
                            </option>
                        ))}
                    </select>
                    {fields.machine_id?.map((message) => (
                        <span key={message} className="text-neg">
                            {message}
                        </span>
                    ))}
                </label>
            </div>

            <fieldset className="flex flex-col gap-1">
                <legend className="text-xs font-semibold text-ink-2">Sitios del sistema</legend>
                {sites.length === 0 && <p className="text-ink-2">Todavía no tienes sitios. Añade alguno en «Sitios».</p>}
                {sites.map((site) => {
                    const other = owner(site);

                    return (
                        <label key={site.id} className="flex items-center gap-2">
                            <input
                                type="checkbox"
                                checked={chosen.has(site.id)}
                                onChange={(event) =>
                                    setChosen((current) => {
                                        const next = new Set(current);
                                        if (event.target.checked) next.add(site.id);
                                        else next.delete(site.id);

                                        return next;
                                    })
                                }
                            />
                            <span>{site.name}</span>
                            {other && <span className="text-xs text-ink-2">· ahora en «{other.name}», pasará a este</span>}
                        </label>
                    );
                })}
                {fields.site_ids?.map((message) => (
                    <span key={message} className="text-xs text-neg">
                        {message}
                    </span>
                ))}
            </fieldset>

            <div className="flex gap-2">
                <Button type="submit" disabled={busy}>
                    {submitLabel}
                </Button>
                <Button variant="secondary" onClick={onCancel}>
                    Cancelar
                </Button>
            </div>
        </form>
    );
}
