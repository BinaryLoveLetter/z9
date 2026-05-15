import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://localhost:9876',
      '/ping': 'http://localhost:9876',
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
  },
})
