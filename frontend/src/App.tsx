import Progress from './components/Progress';
import { profilePath, useSection } from './components/sections';
import Shell from './components/Shell';
import { logout, type User } from './features/auth/api';
import { useSession } from './features/auth/useSession';
import DashboardPage from './pages/DashboardPage';
import ComputerPage from './pages/ComputerPage';
import LoginPage from './pages/LoginPage';
import ProfilePage from './pages/ProfilePage';
import ServersPage from './pages/ServersPage';
import SystemsPage from './pages/SystemsPage';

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
    // Quien entra empieza en su perfil. Al recargar con la sesión abierta se queda donde estaba.
    const enter = () => {
        history.replaceState(null, '', profilePath);
        changed();
    };
    if (!session.user) return <LoginPage registration={session.registration} onLogin={enter} />;

    // La clave evita que un usuario vea, ni por un momento, la lista del anterior.
    return <Panel key={session.user.id} user={session.user} reverbKey={session.reverb_key} onLogout={changed} />;
}

type PanelProps = { user: User; reverbKey: string; onLogout: () => void };

// Lo que ve quien ha entrado: la barra lateral y la sección elegida.
function Panel({ user, reverbKey, onLogout }: PanelProps) {
    const [section, go] = useSection();

    return (
        <Shell name={user.name} section={section} onNavigate={go} onLogout={() => void logout().finally(onLogout)}>
            {/* Con la clave, cada módulo entra con su animación al cambiar de sección. */}
            <div key={section} className="section-enter flex flex-col gap-4">
                {section === '/profile' && <ProfilePage user={user} onNavigate={go} onLogout={onLogout} />}
                {section === '/' && <DashboardPage user={user} reverbKey={reverbKey} onLogout={onLogout} />}
                {section === '/computer' && <ComputerPage onLogout={onLogout} />}
                {section === '/servers' && <ServersPage onLogout={onLogout} />}
                {section === '/systems' && <SystemsPage onLogout={onLogout} />}
            </div>
        </Shell>
    );
}
