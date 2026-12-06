import { useState, type FormEvent } from 'react';
import type { ApiError } from '../../api';
import Button from '../../components/Button';
import Field from '../../components/Field';
import type { SiteData } from './api';

type Props = {
    initial?: SiteData;
    submitLabel: string;
    onSubmit: (data: SiteData) => Promise<void>;
    onCancel?: () => void;
};

export default function SiteForm({ initial, submitLabel, onSubmit, onCancel }: Props) {
    const [error, setError] = useState<ApiError | null>(null);
    const [busy, setBusy] = useState(false);

    async function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        const form = event.currentTarget;
        setBusy(true);
        setError(null);
        try {
            await onSubmit(Object.fromEntries(new FormData(form)) as SiteData);
            if (!initial) form.reset();
        } catch (failure) {
            setError(failure as ApiError);
        } finally {
            setBusy(false);
        }
    }

    const fields = error?.fields ?? {};

    return (
        <form onSubmit={submit} className="flex flex-wrap items-start gap-3">
            <Field label="Nombre" name="name" required maxLength={255} defaultValue={initial?.name} errors={fields.name} />
            <div className="min-w-64 flex-1">
                <Field label="URL" name="url" type="url" required maxLength={255} defaultValue={initial?.url} errors={fields.url} />
            </div>
            <div className="flex gap-2 self-end">
                <Button type="submit" disabled={busy}>
                    {submitLabel}
                </Button>
                {onCancel && (
                    <Button variant="secondary" onClick={onCancel}>
                        Cancelar
                    </Button>
                )}
            </div>
            {error && Object.keys(fields).length === 0 && <p className="w-full text-sm text-neg">{error.message}</p>}
        </form>
    );
}
