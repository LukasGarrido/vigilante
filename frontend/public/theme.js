// Se carga sin `defer` ni `type="module"`: debe correr antes de pintar.
const theme = localStorage.getItem('theme');
if (theme) document.documentElement.dataset.theme = theme;
