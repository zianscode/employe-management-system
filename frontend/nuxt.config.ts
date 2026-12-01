export default defineNuxtConfig({
  modules: ['@nuxt/ui', '@nuxt/eslint'],
  css: ['~/assets/css/main.css'],
  ui: { fonts: false, colorMode: false },
  runtimeConfig: { backendUrl: 'http://127.0.0.1:8080' },
  devServer: { host: '127.0.0.1', port: 3000 },
  typescript: { strict: true },
  icon: {
    provider: 'server',
    serverBundle: { collections: ['lucide'] }
  },
  app: {
    head: {
      title: 'Employee Management System',
      htmlAttrs: { lang: 'id' },
      meta: [{ name: 'description', content: 'Absensi, cuti, penggajian, dan laporan karyawan' }],
      link: [
        { rel: 'icon', href: '/icon.png', type: 'image/png' },
        { rel: 'apple-touch-icon', href: '/apple-icon.png' }
      ]
    }
  },
  routeRules: {
    '/dashboard/**': { headers: { 'cache-control': 'no-store' } },
    '/onboarding': { headers: { 'cache-control': 'no-store' } },
    '/change-password': { headers: { 'cache-control': 'no-store' } },
    '/auth/reset-password': { headers: { 'referrer-policy': 'no-referrer' } }
  },
  devtools: { enabled: false },
  compatibilityDate: '2026-11-27'
})
