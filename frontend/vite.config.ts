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
    // Monaco editor and the TypeScript worker are loaded only on editor demand;
    // keep Vite warnings focused on unexpected eager app chunks.
    chunkSizeWarningLimit: 7000,
    rolldownOptions: {
      output: {
        codeSplitting: {
          groups: [
            { name: 'vendor-react', test: /node_modules[\\/](react|react-dom|scheduler)[\\/]/ },
            { name: 'vendor-markdown', test: /node_modules[\\/](react-markdown|remark-|rehype-|micromark|mdast-|hast-|unist-)[^\\/]*/ },
            { name: 'vendor-icons', test: /node_modules[\\/]lucide-react[\\/]/ },
            { name: 'vendor-terminal', test: /node_modules[\\/]@xterm[\\/]/ },
            { name: 'vendor-monaco-editor', test: /node_modules[\\/]monaco-editor[\\/]esm[\\/]vs[\\/]editor[\\/]/ },
            { name: 'vendor-monaco-base', test: /node_modules[\\/]monaco-editor[\\/]esm[\\/]vs[\\/](base|platform)[\\/]/ },
            { name: 'vendor-monaco-language', test: /node_modules[\\/]monaco-editor[\\/]esm[\\/]vs[\\/]language[\\/]/ },
          ],
        },
      },
    },
  },
})
