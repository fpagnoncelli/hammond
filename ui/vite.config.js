import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

const src = (path) => fileURLToPath(new URL(`./src/${path}`, import.meta.url))

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@src': src(''),
      '@router': src('router'),
      '@views': src('router/views'),
      '@layouts': src('router/layouts'),
      '@components': src('components'),
      '@assets': src('assets'),
      '@utils': src('utils'),
      '@state': src('state'),
    },
  },
  define: {
    // vue-i18n: messages are compiled at runtime (JIT, no eval), legacy API off.
    __VUE_I18N_FULL_INSTALL__: true,
    __VUE_I18N_LEGACY_API__: false,
    __INTLIFY_PROD_DEVTOOLS__: false,
  },
  css: {
    preprocessorOptions: {
      // Bulma's own Sass still triggers deprecation notices; they are not ours to fix.
      scss: { quietDeps: true },
    },
  },
  build: {
    // The Go server serves ./dist (see the Dockerfile).
    outDir: 'dist',
    chunkSizeWarningLimit: 1000,
  },
  server: {
    host: true,
    // Point the dev server at a running Hammond backend.
    proxy: {
      '/api': process.env.API_BASE_URL || 'http://localhost:3000',
    },
  },
  test: {
    environment: 'jsdom',
    include: ['src/**/*.test.js'],
  },
})
