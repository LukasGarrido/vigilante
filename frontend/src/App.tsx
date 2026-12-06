import Progress from './components/Progress';
import { useSession } from './features/auth/useSession';
import DashboardPage from './pages/DashboardPage';
import LoginPage from './pages/LoginPage';

export default function App() {
    return (
        <>
            <Screen />
            <Progress />
        </>
    );
}

function Screen() {
    const { session, error, changed } = useSession();

    if (error) return <p className="p-4 text-neg">{error}</p>;
    if (!session) return <p className="p-4 text-ink-2">Cargando…</p>;
    if (!session.user) return <LoginPage registration={session.registration} onLogin={changed} />;

    // La clave evita que un usuario vea, ni por un momento, la lista del anterior.
    return <DashboardPage key={session.user.id} user={session.user} reverbKey={session.reverb_key} onLogout={changed} />;
}
