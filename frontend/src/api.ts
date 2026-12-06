// Único punto de salida hacia el backend.

import { track } from './components/busy';

export class ApiError extends Error {
    constructor(
        public status: number,
        message: string,
        public fields: Record<string, string[]> = {},
    ) {
        super(message);
    }
}

// Laravel deja el token CSRF en esta cookie; hay que devolverlo en una cabecera.
export function csrfHeaders(): Record<string, string> {
    const token = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/)?.[1];

    return {
        Accept: 'application/json',
        ...(token ? { 'X-XSRF-TOKEN': decodeURIComponent(token) } : {}),
    };
}

const messages: Record<number, string> = {
    401: 'Tu sesión terminó. Vuelve a entrar.',
    403: 'No tienes permiso para hacer eso.',
    404: 'Ya no existe.',
    419: 'La página expiró. Recárgala.',
    429: 'Demasiados intentos. Espera un momento.',
};

export async function api<T = void>(method: string, path: string, body?: unknown): Promise<T> {
    let response: Response;
    try {
        const request = fetch(path, {
            method,
            headers: { ...csrfHeaders(), ...(body ? { 'Content-Type': 'application/json' } : {}) },
            body: body ? JSON.stringify(body) : undefined,
        });
        // Solo lo que pide la persona: las lecturas que se repiten solas no avisan.
        response = await (method === 'GET' ? request : track(request));
    } catch {
        throw new ApiError(0, 'Sin conexión con el servidor.');
    }

    if (!response.ok) {
        const data = (await response.json().catch(() => ({}))) as { errors?: Record<string, string[]>; message?: string };
        const message =
            response.status === 422 ? (data.message ?? 'Revisa los datos.') : (messages[response.status] ?? 'Algo falló en el servidor.');

        throw new ApiError(response.status, message, data.errors);
    }

    return (response.status === 204 ? undefined : await response.json()) as T;
}
