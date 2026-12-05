import { defineConfig, type Plugin } from 'vite'
import react from '@vitejs/plugin-react'
import fs from 'node:fs'
import path from 'node:path'

function hotFile(): Plugin {
  return {
    name: 'inertia-hot-file',
    apply: 'serve',
    configureServer(server) {
      const dir = path.resolve('static')
      const file = path.join(dir, 'hot')
      const port = server.config.server.port ?? 5173
      const write = () => {
        fs.mkdirSync(dir, { recursive: true })
        fs.writeFileSync(file, `http://localhost:${port}`)
      }
      write()
      server.httpServer?.once('close', () => fs.rmSync(file, { force: true }))
    },
  }
}

export default defineConfig(({ command, isSsrBuild }) => ({
  base: !isSsrBuild && command === 'build' ? '/build/' : '/',
  plugins: [react(), hotFile()],
  resolve: {
    alias: {
      '@': path.resolve('resources/js'),
    },
  },
  build: isSsrBuild
    ? {
        outDir: 'static/ssr',
        emptyOutDir: true,
      }
    : {
        outDir: 'static/build',
        emptyOutDir: true,
        manifest: 'manifest.json',
        rollupOptions: {
          input: 'resources/js/app.tsx',
        },
      },
  ...(isSsrBuild ? { ssr: { noExternal: true } } : {}),
  server: {
    host: '0.0.0.0',
    port: 5173,
    strictPort: true,
  },
}))
