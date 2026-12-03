import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'

// `npm run dev` serves the UI with hot reload and forwards /api and the
// manual (/help) to an sdt-lab server started with `go run .` (default port
// 8181). Open /hmi or /sampling.
export default defineConfig({
  plugins: [svelte()],
  server: {
    proxy: { '/api': 'http://127.0.0.1:8181', '/help': 'http://127.0.0.1:8181' },
  },
})
