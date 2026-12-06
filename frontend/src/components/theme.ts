// La elección de la persona manda; sin ella decide el sistema.
const key = 'theme';

export function applyStoredTheme() {
    const stored = localStorage.getItem(key);
    if (stored) document.documentElement.dataset.theme = stored;
}

export function toggleTheme() {
    const dark = document.documentElement.dataset.theme
        ? document.documentElement.dataset.theme === 'dark'
        : matchMedia('(prefers-color-scheme: dark)').matches;
    const next = dark ? 'light' : 'dark';
    document.documentElement.dataset.theme = next;
    localStorage.setItem(key, next);
}
