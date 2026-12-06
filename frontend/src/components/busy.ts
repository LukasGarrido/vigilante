// Cuántas acciones de la persona esperan al servidor.
let pending = 0;
const listeners = new Set<() => void>();

function change(by: number) {
    pending += by;
    listeners.forEach((notify) => notify());
}

export async function track<T>(work: Promise<T>) {
    change(1);
    try {
        return await work;
    } finally {
        change(-1);
    }
}

export const isBusy = () => pending > 0;

export function subscribe(listener: () => void) {
    listeners.add(listener);

    return () => void listeners.delete(listener);
}
