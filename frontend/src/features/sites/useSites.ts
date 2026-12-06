import { useCallback, useEffect, useState } from 'react';
import { ApiError } from '../../api';
import * as sitesApi from './api';
import type { Site, SiteData } from './api';
import { listenToSites } from './live';
import { useHistory } from './useHistory';

// La lista de sitios, al día con las revisiones que llegan por WebSocket.
export function useSites(reverbKey: string, userId: number, onExpired: () => void) {
    const [sites, setSites] = useState<Site[] | null>(null);
    const [error, setError] = useState<string | null>(null);
    const [connected, setConnected] = useState(false);

    const fail = useCallback(
        (failure: unknown) => {
            if (failure instanceof ApiError && failure.status === 401) onExpired();
            else setError((failure as Error).message);
        },
        [onExpired],
    );

    const { histories, refresh } = useHistory(fail);

    const load = useCallback(() => {
        refresh();
        sitesApi
            .listSites()
            .then((loaded) => {
                setSites(loaded);
                setError(null);
            })
            .catch(fail);
    }, [fail, refresh]);

    const replace = (site: Site) => setSites((current) => current?.map((old) => (old.id === site.id ? site : old)) ?? null);

    useEffect(() => {
        load();

        const onSite = (site: Site) => {
            replace(site);
            refresh();
        };

        return listenToSites(reverbKey, userId, { onSite, onSubscribed: load, onConnection: setConnected });
    }, [reverbKey, userId, load, refresh]);

    return {
        sites,
        histories,
        error,
        connected,
        // Los formularios muestran sus propios errores.
        create: async (data: SiteData) => {
            const site = await sitesApi.createSite(data);
            setSites((current) => [...(current ?? []).filter((old) => old.id !== site.id), site]);
            refresh();
        },
        update: async (id: number, data: SiteData) => {
            replace(await sitesApi.updateSite(id, data));
            refresh();
        },
        remove: async (id: number) => {
            try {
                await sitesApi.deleteSite(id);
                setSites((current) => current?.filter((site) => site.id !== id) ?? null);
            } catch (failure) {
                fail(failure);
            }
        },
    };
}
