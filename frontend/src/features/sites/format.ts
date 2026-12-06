// "6 min", "2 h 5 min", "3 d". Para lo que ya pasó y para duraciones.
export function span(milliseconds: number) {
    const seconds = Math.max(0, Math.round(milliseconds / 1000));
    if (seconds < 60) return `${seconds} s`;
    const minutes = Math.floor(seconds / 60);
    if (minutes < 60) return `${minutes} min`;
    const hours = Math.floor(minutes / 60);
    if (hours < 48) return minutes % 60 ? `${hours} h ${minutes % 60} min` : `${hours} h`;

    return `${Math.floor(hours / 24)} d`;
}

export const since = (date: string, now: number) => `Hace ${span(now - Date.parse(date))}`;

export const dateTime = (date: string) =>
    new Date(date).toLocaleString('es', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });

const reasons: Record<string, string> = {
    'dns error': 'Error de DNS',
    timeout: 'Sin respuesta a tiempo',
    'connection failed': 'Conexión fallida',
    'blocked address': 'Dirección bloqueada',
    'invalid url': 'Dirección no válida',
};

export const reason = (code: string) => reasons[code] ?? code.replace(/^status /, 'Código ');
