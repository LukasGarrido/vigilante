import { useState, type FormEvent } from 'react';
import { ApiError } from '../../api';
import Button from '../../components/Button';
import Field from '../../components/Field';
import { connectMachine, type Kind } from './api';

type Props = { kind: Kind; onConnected: (key: string) => void; onCancel?: () => void };

// Primer paso: dar nombre al equipo. La clave aparece una sola vez, al terminar.
export default function ConnectForm({ kind, onConnected, onCancel }: Props) {
    const [name, setName] = useState('');
    const [errors, setErrors] = useState<string[]>();
    const [busy, setBusy] = useState(false);

    async function submit(event: FormEvent) {
        event.preventDefault();
        setBusy(true);
        try {
            onConnected((await connectMachine(kind, name.trim())).key);
        } catch (failure) {
            setErrors(failure instanceof ApiError ? (failure.fields.name ?? [failure.message]) : ['Algo falló.']);
        } finally {
            setBusy(false);
        }
    }

    return (
        <form onSubmit={submit} className="flex flex-col gap-3 rounded-lg border border-hair bg-surface p-5 shadow-card">
            <div>
                <h2 className="font-display text-xl font-bold">{kind === 'computer' ? 'Conecta tu equipo' : 'Conecta un servidor'}</h2>
                <p className="mt-1 max-w-xl text-ink-2">
                    Un programa pequeño (el agente) mide la CPU, la memoria y el disco de {kind === 'computer' ? 'tu equipo' : 'ese servidor'} y los envía a vigilante. Solo envía: no abre puertos ni ejecuta órdenes.
                </p>
            </div>
            <div className="max-w-sm">
                <Field label={kind === 'computer' ? 'Nombre del equipo' : 'Nombre del servidor'} value={name} maxLength={255} required placeholder={kind === 'computer' ? 'Mi PC' : 'Web 1'} errors={errors} onChange={(event) => setName(event.target.value)} />
            </div>
            <div className="flex gap-2">
                <Button type="submit" disabled={busy || !name.trim()}>
                    Crear clave
                </Button>
                {onCancel && (
                    <Button variant="secondary" onClick={onCancel}>
                        Cancelar
                    </Button>
                )}
            </div>
        </form>
    );
}
