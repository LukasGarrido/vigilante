// Una barra de 0 a 100 %. Roja desde el límite, que es donde empieza a importar.
export default function Meter({ label, value, limit = 90 }: { label: string; value: number; limit?: number }) {
    return (
        <div
            role="meter"
            aria-label={label}
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={value}
            className="h-1.5 overflow-hidden rounded-full bg-sunk"
        >
            <div className={`h-full rounded-full ${value >= limit ? 'bg-down' : 'bg-up'}`} style={{ width: `${Math.min(value, 100)}%` }} />
        </div>
    );
}
