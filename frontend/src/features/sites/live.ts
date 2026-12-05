import Echo from 'laravel-echo';
import Pusher from 'pusher-js';
import { csrfHeaders } from '../../api';
import type { Site } from './api';

type Handlers = {
    onSite: (site: Site) => void;
    onSubscribed: () => void;
    onConnection: (connected: boolean) => void;
};

// Escucha el canal privado del usuario. Devuelve la función que lo cierra.
export function listenToSites(key: string, userId: number, { onSite, onSubscribed, onConnection }: Handlers) {
    const secure = location.protocol === 'https:';
    const port = Number(location.port || (secure ? 443 : 80));

    const echo = new Echo({
        broadcaster: 'reverb',
        key,
        Pusher,
        // El mismo origen que la página: el frontend reenvía a Reverb.
        wsHost: location.hostname,
        wsPort: port,
        wssPort: port,
        forceTLS: secure,
        enabledTransports: ['ws', 'wss'],
        namespace: false,
        channelAuthorization: {
            endpoint: '/broadcasting/auth',
            transport: 'ajax',
            headersProvider: csrfHeaders,
        },
    });

    echo.connector.pusher.connection.bind('state_change', ({ current }: { current: string }) => onConnection(current === 'connected'));
    echo.private(`users.${userId}`)
        // Se repite tras cada reconexión: sirve para recuperar lo perdido.
        .subscribed(onSubscribed)
        .listen('SiteChecked', ({ site }: { site: Site }) => onSite(site));

    return () => echo.disconnect();
}
