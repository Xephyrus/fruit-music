import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5173,
    proxy: {
      // Same-origin proxy so login Set-Cookie sticks on the Vite host.
      '/ncm': {
        target: 'http://127.0.0.1:3080',
        changeOrigin: true,
        rewrite: (p) => p.replace(/^\/ncm/, ''),
        configure: (proxy) => {
          proxy.on('proxyRes', (proxyRes) => {
            const raw = proxyRes.headers['set-cookie']
            if (!raw) return
            const list = Array.isArray(raw) ? raw : [raw]
            proxyRes.headers['set-cookie'] = list.map((c) =>
              c
                .replace(/;\s*Domain=[^;]*/gi, '')
                .replace(/;\s*Secure/gi, '')
                .replace(/;\s*SameSite=[^;]*/gi, '')
                .concat('; SameSite=Lax'),
            )
          })
        },
      },
    },
  },
})
