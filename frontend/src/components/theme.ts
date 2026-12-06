// La elección de la persona manda; sin ella decide el sistema. El tema guardado lo aplica public/theme.js antes de pintar.
const root = document.documentElement;
let changing = false;

// El tema nuevo se abre en círculo desde el botón. Sin View Transitions los colores se funden y,
// con "reducir movimiento", el cambio es inmediato.
export async function toggleTheme(button: HTMLElement) {
    if (changing) return;

    const dark = root.dataset.theme ? root.dataset.theme === 'dark' : matchMedia('(prefers-color-scheme: dark)').matches;
    const next = dark ? 'light' : 'dark';
    const apply = () => {
        root.dataset.theme = next;
        localStorage.setItem('theme', next);
    };

    if (matchMedia('(prefers-reduced-motion: reduce)').matches) return apply();

    changing = true;
    if (!document.startViewTransition) {
        root.classList.add('theme-fade');
        apply();
        setTimeout(() => {
            root.classList.remove('theme-fade');
            changing = false;
        }, 450);

        return;
    }

    // El centro del botón y no el puntero: así funciona igual con el teclado.
    const box = button.getBoundingClientRect();
    const x = box.left + box.width / 2;
    const y = box.top + box.height / 2;
    const radius = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y));

    root.style.setProperty('--wipe-x', `${x}px`);
    root.style.setProperty('--wipe-y', `${y}px`);
    root.classList.add('theme-circle');
    try {
        const transition = document.startViewTransition(apply);
        await transition.ready;
        root.animate(
            { clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${radius}px at ${x}px ${y}px)`] },
            { duration: 420, easing: 'cubic-bezier(0.16, 1, 0.3, 1)', fill: 'forwards', pseudoElement: '::view-transition-new(root)' },
        );
        await transition.finished;
    } catch {
        // El navegador puede saltarse la animación (pestaña oculta): el tema ya quedó aplicado.
    } finally {
        root.classList.remove('theme-circle');
        changing = false;
    }
}
