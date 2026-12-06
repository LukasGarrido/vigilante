import { useEffect, useId, useRef, useState, type ReactNode } from 'react';
import Button from './Button';

type Props = {
    title: string;
    confirmLabel: string;
    // `danger` para lo que no se puede deshacer; `primary` para lo corriente.
    tone?: 'danger' | 'primary';
    onConfirm: () => Promise<void>;
    onClose: () => void;
    children: ReactNode;
};

// Aviso antes de algo que no se puede deshacer. El <dialog> nativo retiene el foco,
// se cierra con Escape y deja inerte el resto de la página.
export default function ConfirmDialog({ title, confirmLabel, tone = 'danger', onConfirm, onClose, children }: Props) {
    const dialog = useRef<HTMLDialogElement>(null);
    const heading = useId();
    const body = useId();
    const [working, setWorking] = useState(false);

    useEffect(() => dialog.current?.showModal(), []);

    const close = () => dialog.current?.close();

    return (
        <dialog
            ref={dialog}
            role="alertdialog"
            aria-labelledby={heading}
            aria-describedby={body}
            onClose={onClose}
            className="m-auto w-[min(26rem,calc(100%-2rem))] rounded-lg border border-hair bg-surface p-5 text-ink shadow-card transition duration-150 backdrop:bg-black/60 starting:scale-95 starting:opacity-0"
        >
            <h2 id={heading} className="font-display text-xl font-bold">
                {title}
            </h2>
            <div id={body} className="mt-2 break-words text-ink-2">
                {children}
            </div>
            {/* Cancelar va primero: es lo que recibe el foco al abrir. */}
            <div className="mt-5 flex flex-wrap justify-end gap-2">
                <Button variant="secondary" onClick={close}>
                    Cancelar
                </Button>
                <Button
                    variant={tone}
                    disabled={working}
                    onClick={async () => {
                        setWorking(true);
                        try {
                            await onConfirm();
                        } finally {
                            close();
                        }
                    }}
                >
                    {confirmLabel}
                </Button>
            </div>
        </dialog>
    );
}
