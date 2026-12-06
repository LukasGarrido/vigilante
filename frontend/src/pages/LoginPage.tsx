import { useState, type FormEvent } from 'react';
import { ApiError } from '../api';
import Button from '../components/Button';
import Field from '../components/Field';
import ThemeButton from '../components/ThemeButton';
import { login, register } from '../features/auth/api';

type Props = { registration: boolean; onLogin: () => void };

export default function LoginPage({ registration, onLogin }: Props) {
    const [signingUp, setSigningUp] = useState(false);
    const [error, setError] = useState<ApiError | null>(null);
    const [busy, setBusy] = useState(false);

    async function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        const data = Object.fromEntries(new FormData(event.currentTarget)) as Record<string, string>;
        setBusy(true);
        setError(null);
        try {
            await (signingUp ? register(data) : login(data));
            onLogin();
        } catch (failure) {
            setError(failure as ApiError);
        } finally {
            setBusy(false);
        }
    }

    const fields = error?.fields ?? {};

    return (
        <main className="screen-enter flex min-h-screen items-center justify-center px-4 py-20">
            <ThemeButton className="fixed top-4 right-4 bg-sunk text-ink hover:bg-hair" />

            <div className="grid w-full max-w-4xl overflow-hidden rounded-[20px] bg-surface shadow-raised md:grid-cols-[5fr_6fr]">
                <div className="flex flex-col justify-between gap-8 bg-band p-8 text-band-ink md:p-10">
                    <Brand />
                    <div className="hidden md:block">
                        <p className="font-display text-3xl leading-tight font-bold">Monitoreo de sitios</p>
                        <p className="mt-3 text-sm leading-relaxed text-band-muted">
                            Revisiones cada minuto, caídas y avisos por correo, en un solo lugar.
                        </p>
                    </div>
                    <p className="hidden text-xs text-band-muted md:block">Cada cuenta ve solo sus propios sitios.</p>
                </div>

                <div className="flex flex-col justify-center gap-5 p-8 md:p-10">
                    <div>
                        <h1 className="title-enter font-display text-3xl font-bold">{signingUp ? 'Crear cuenta' : 'Entrar'}</h1>
                        <p className="mt-2 text-sm text-ink-2">
                            {signingUp ? 'Regístrate para vigilar tus sitios.' : 'Usa tu cuenta de vigilante.'}
                        </p>
                    </div>
                    {error && Object.keys(fields).length === 0 && (
                        <p role="alert" className="rounded-lg border border-down bg-down-plane px-3.5 py-2.5">
                            {error.message}
                        </p>
                    )}
                    <form onSubmit={submit} className="flex flex-col gap-3">
                        {signingUp && <Field label="Nombre" name="name" autoComplete="name" required errors={fields.name} />}
                        <Field label="Correo" name="email" type="email" autoComplete="email" required errors={fields.email} />
                        <Field
                            label="Contraseña"
                            name="password"
                            type="password"
                            autoComplete={signingUp ? 'new-password' : 'current-password'}
                            required
                            errors={fields.password}
                        />
                        {signingUp && (
                            <Field label="Repite la contraseña" name="password_confirmation" type="password" autoComplete="new-password" required />
                        )}
                        <button
                            type="submit"
                            disabled={busy}
                            className="mt-2 w-full rounded-lg border border-button bg-button px-4 py-3 font-bold text-white hover:bg-button-hover disabled:opacity-50"
                        >
                            {signingUp ? 'Crear cuenta' : 'Entrar'}
                        </button>
                    </form>
                    {registration && (
                        <Button
                            variant="secondary"
                            onClick={() => {
                                setSigningUp(!signingUp);
                                setError(null);
                            }}
                        >
                            {signingUp ? 'Ya tengo cuenta' : 'Crear una cuenta'}
                        </Button>
                    )}
                </div>
            </div>
        </main>
    );
}

// La marca: un pulso sobre un cuadro violeta, junto al nombre.
function Brand() {
    return (
        <p className="flex items-center gap-2.5 px-1 text-white">
            <span className="grid size-[34px] place-items-center rounded-lg bg-button md:size-[42px]">
                <svg aria-hidden="true" viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" className="size-6">
                    <path d="M2 10h3l3-6 4 12 3-6h3" />
                </svg>
            </span>
            <span className="font-display text-[17px] leading-none font-bold md:text-[21px]">vigilante</span>
        </p>
    );
}
