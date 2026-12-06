import { toggleTheme } from './theme';

const icon = {
    'aria-hidden': true,
    viewBox: '0 0 24 24',
    fill: 'none',
    stroke: 'currentColor',
    strokeWidth: 1.8,
    strokeLinecap: 'round',
    strokeLinejoin: 'round',
} as const;

// Muestra el tema al que lleva: sol estando en oscuro, luna estando en claro (lo decide index.css).
export default function ThemeButton({ className }: { className: string }) {
    return (
        <button
            type="button"
            className={`grid size-9 shrink-0 place-items-center rounded-lg max-md:size-11 ${className}`}
            aria-label="Cambiar entre tema claro y oscuro"
            title="Cambiar tema"
            onClick={(event) => void toggleTheme(event.currentTarget)}
        >
            <svg {...icon} className="icon-sun size-5">
                <circle cx="12" cy="12" r="4" />
                <path d="M12 2v2M12 20v2M2 12h2M20 12h2M5 5l1.5 1.5M17.5 17.5L19 19M19 5l-1.5 1.5M6.5 17.5L5 19" />
            </svg>
            <svg {...icon} className="icon-moon size-5">
                <path d="M20 14.5A8.5 8.5 0 019.5 4 8.5 8.5 0 1020 14.5z" />
            </svg>
        </button>
    );
}
