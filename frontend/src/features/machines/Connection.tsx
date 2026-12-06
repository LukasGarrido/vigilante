import { useState } from 'react';
import Button from '../../components/Button';
import ConfirmDialog from '../../components/ConfirmDialog';
import { disconnectMachine, rotateKey, type Machine } from './api';

type Props = { machine: Machine; onKey: (key: string) => void; onChange: () => Promise<unknown> };

// La clave de la máquina: crear una nueva, o desconectarla.
export default function Connection({ machine, onKey, onChange }: Props) {
    const [dialog, setDialog] = useState<'rotate' | 'disconnect' | null>(null);
    const noun = machine.kind === 'computer' ? 'este equipo' : 'este servidor';

    return (
        <>
            <div className="flex flex-wrap items-center gap-3 border-t border-hair pt-3">
                <p className="min-w-48 flex-1 text-xs text-ink-2">
                    Clave que empieza por <span className="font-mono">{machine.key_prefix}</span>
                </p>
                <Button variant="secondary" onClick={() => setDialog('rotate')}>
                    Crear clave nueva
                </Button>
                <Button variant="danger" onClick={() => setDialog('disconnect')}>
                    Desconectar
                </Button>
            </div>

            {dialog === 'rotate' && (
                <ConfirmDialog
                    title="¿Crear una clave nueva?"
                    confirmLabel="Crear clave"
                    tone="primary"
                    onConfirm={async () => onKey((await rotateKey(machine)).key)}
                    onClose={() => setDialog(null)}
                >
                    La clave actual deja de funcionar al instante. Tendrás que ponerle la nueva al agente de {noun}.
                </ConfirmDialog>
            )}
            {dialog === 'disconnect' && (
                <ConfirmDialog
                    title={`¿Desconectar ${noun}?`}
                    confirmLabel="Desconectar"
                    onConfirm={async () => {
                        await disconnectMachine(machine);
                        await onChange();
                    }}
                    onClose={() => setDialog(null)}
                >
                    Se borran sus datos y la clave deja de funcionar. No se puede deshacer.
                </ConfirmDialog>
            )}
        </>
    );
}
