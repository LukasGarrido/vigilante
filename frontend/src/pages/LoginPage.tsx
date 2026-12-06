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
        <main className="screen-enter mx-auto flex min-h-screen max-w-sm flex-col justify-center gap-4 p-4">
            <ThemeButton className="fixed top-4 right-4 bg-sunk text-ink hover:bg-hair" />
            <h1 className="title-enter font-display text-4xl font-bold">vigilante</h1>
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
                {error && Object.keys(fields).length === 0 && <p className="text-sm text-neg">{error.message}</p>}
                <Button type="submit" disabled={busy}>
                    {signingUp ? 'Crear cuenta' : 'Entrar'}
                </Button>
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
        </main>
    );
}
