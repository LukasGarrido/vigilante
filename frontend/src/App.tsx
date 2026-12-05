import { useSession } from './features/auth/useSession';
import DashboardPage from './pages/DashboardPage';
import LoginPage from './pages/LoginPage';

export default function App() {
    const { session, error, changed } = useSession();

    if (error) return <p className="p-4 text-red-400">{error}</p>;
    if (!session) return <p className="p-4 text-slate-400">Cargando…</p>;
    if (!session.user) return <LoginPage registration={session.registration} onLogin={changed} />;

    // La clave evita que un usuario vea, ni por un momento, la lista del anterior.
    return <DashboardPage key={session.user.id} user={session.user} reverbKey={session.reverb_key} onLogout={changed} />;
}
