import { useCallback, useEffect, useRef, useState } from 'react';
import { listHistory, type SiteHistory } from './api';

// El historial se vuelve a pedir tras las revisiones; la espera junta las de una misma ronda.
export function useHistory(onError: (failure: unknown) => void) {
    const [histories, setHistories] = useState<Record<number, SiteHistory>>({});
    const pending = useRef<number>(undefined);

    const refresh = useCallback(() => {
        clearTimeout(pending.current);
        pending.current = window.setTimeout(() => {
            listHistory()
                .then((loaded) => setHistories(Object.fromEntries(loaded.map((history) => [history.site_id, history]))))
                .catch(onError);
        }, 500);
    }, [onError]);

    useEffect(() => () => clearTimeout(pending.current), []);

    return { histories, refresh };
}
