import type { Site, SiteHistory } from './api';
import { span } from './format';
import { availability, averageResponse, isPartial, total as sum } from './metrics';
import { slowest } from './order';

type Props = { sites: Site[]; histories: Record<number, SiteHistory>; now: number };

export default function Summary({ sites, histories, now }: Props) {
    const up = sites.filter((site) => site.status === 'up').length;
    const down = sites.filter((site) => site.status === 'down');
    const starts = down.flatMap((site) => histories[site.id]?.outages.filter((outage) => !outage.resolved_at) ?? []);
    const oldest = Math.min(...starts.map((outage) => Date.parse(outage.started_at)));

    const response = averageResponse(sites.flatMap((site) => histories[site.id]?.buckets ?? []));
    const slow = sites.length > 1 ? slowest(sites, histories) : undefined;

    const metrics = sites.flatMap((site) => histories[site.id]?.metrics ?? []);
    const day = sum(metrics.map((item) => item.day));
    const week = sum(metrics.map((item) => item.week));

    return (
        <dl className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
            <Figure tone="up" label="En línea" value={up} hint={`de ${sites.length} ${sites.length === 1 ? 'sitio' : 'sitios'}`} />
            <Figure
                tone={down.length ? 'down' : 'up'}
                label="Caídos"
                value={down.length}
                hint={!down.length ? 'Ninguno ahora' : starts.length ? `Desde hace ${span(now - oldest)}` : 'Ahora'}
            />
            <Figure
                tone="info"
                label="Respuesta"
                value={response === null ? '—' : `${response} ms`}
                hint={`Media de 24 horas${slow ? ` · más lento: ${slow.name}` : ''}`}
            />
            <Figure
                tone="info"
                label="Disponibilidad"
                value={availability(day)}
                hint={`24 h · 7 d: ${availability(week)}${day.checks && (isPartial(day) || isPartial(week)) ? ' · datos parciales' : ''}`}
            />
        </dl>
    );
}

const tones = {
    up: { strip: 'bg-up', plane: 'bg-up-plane' },
    down: { strip: 'bg-down', plane: 'bg-down-plane' },
    info: { strip: 'bg-info', plane: 'bg-info-plane' },
};

function Figure({ tone, label, value, hint }: { tone: keyof typeof tones; label: string; value: string | number; hint: string }) {
    return (
        <div className={`overflow-hidden rounded-lg border border-hair shadow-card ${tones[tone].plane}`}>
            <dt className={`px-4 py-2 text-xs font-bold tracking-wide text-white uppercase ${tones[tone].strip}`}>{label}</dt>
            <dd className="px-4 pt-2 text-2xl font-bold tabular-nums">{value}</dd>
            <dd className="px-4 pb-3 text-xs break-words">{hint}</dd>
        </div>
    );
}
