import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

// El navegador ve un solo origen: Vite reenvía al backend.
const backend = process.env.BACKEND_URL ?? 'http://localhost:8000';
const reverb = process.env.REVERB_URL ?? 'http://localhost:8080';

export default defineConfig({
    plugins: [react(), tailwindcss()],
    server: {
        port: 5173,
        strictPort: true,
        proxy: {
            '/api': backend,
            '/broadcasting': backend,
            // El WebSocket de Reverb: /app/{clave}.
            '^/app/': { target: reverb, ws: true },
        },
        // Los volúmenes montados desde Windows no avisan de los cambios.
        watch: { usePolling: Boolean(process.env.VITE_USE_POLLING) },
    },
});
