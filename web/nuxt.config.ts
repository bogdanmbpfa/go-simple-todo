export default defineNuxtConfig({
  modules: ['@nuxt/ui'],
  css: ['~/assets/css/main.css'],
  compatibilityDate: '2026-11-16',
  runtimeConfig: {
    public: {
      apiBase: 'http://localhost:8080/api'
    }
  }
})
