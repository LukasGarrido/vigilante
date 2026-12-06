import type { Site, SiteHistory } from './api';
import { averageResponse } from './metrics';

export type Order = 'status' | 'slow' | 'availability';

export const orders: [Order, string][] = [
    ['status', 'Caídos primero'],
    ['slow', 'Más lentos'],
    ['availability', 'Menor disponibilidad'],
];

type Histories = Record<number, SiteHistory>;

// Cuanto mayor la cifra, más arriba. Sin datos, al final.
const ranks: Record<Order, (site: Site, history?: SiteHistory) => number> = {
    status: (site) => Number(site.status === 'down'),
    slow: (_, history) => averageResponse(history?.buckets ?? []) ?? -1,
    availability: (_, history) => {
        const day = history?.metrics.day;

        return day?.checks ? 1 - day.successes / day.checks : -1;
    },
};

// En los empates se mantiene el orden en que se añadieron.
export function sortSites(sites: Site[], histories: Histories, order: Order) {
    const rank = (site: Site) => ranks[order](site, histories[site.id]);

    return [...sites].sort((a, b) => rank(b) - rank(a) || a.id - b.id);
}

export function slowest(sites: Site[], histories: Histories) {
    const [first] = sortSites(sites, histories, 'slow');

    return first && averageResponse(histories[first.id]?.buckets ?? []) !== null ? first : undefined;
}
