import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [svelte()],
  server: {
    cors: true,
    proxy: {
      "/config": {
        target: "http://proxy.localhost:6200/",
        changeOrigin: true,
      }
    }
  },
  build: {
    outDir: "webui"
  }
})
