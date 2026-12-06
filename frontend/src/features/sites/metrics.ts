import type { Bucket, Period } from './api';
import { span } from './format';

// El revisor pasa cada minuto: una revisión equivale a un minuto vigilado.
const CHECK_EVERY = 60_000;

// Por debajo de esto, el periodo cuenta como vigilado solo en parte.
const FULL_COVERAGE = 0.95;

export const isPartial = ({ checks, expected }: Period) => checks < expected * FULL_COVERAGE;

// Se recorta en vez de redondear: con algún fallo no debe leerse 100 %.
export function availability({ checks, successes }: Period) {
    if (!checks) return '—';

    return `${(Math.floor((successes * 1000) / checks) / 10).toLocaleString('es')} %`;
}

export const watched = ({ checks, expected }: Period) => span(Math.min(checks, expected) * CHECK_EVERY);

// Media de las respuestas de esos tramos, o null si nada respondió.
export function averageResponse(buckets: Bucket[]) {
    let responses = 0;
    let sum = 0;
    for (const bucket of buckets) {
        responses += bucket.responses;
        sum += (bucket.avg_response_ms ?? 0) * bucket.responses;
    }

    return responses ? Math.round(sum / responses) : null;
}

export const total = (periods: Period[]): Period =>
    periods.reduce(
        (sum, period) => ({
            checks: sum.checks + period.checks,
            successes: sum.successes + period.successes,
            expected: sum.expected + period.expected,
        }),
        { checks: 0, successes: 0, expected: 0 },
    );
