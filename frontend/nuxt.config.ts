import tailwindcss from '@tailwindcss/vite'

export default defineNuxtConfig({
  modules: [
      '@pinia/nuxt',
      'reka-ui/nuxt',
  ],

  css: [
      './app/assets/css/main.css',
  ],

  vite: {
    plugins: [
        tailwindcss(),
    ],
  },

  runtimeConfig: {
    public: {
      apiBase: process.env.NUXT_PUBLIC_API_BASE ?? 'http://localhost:8080',
    },
  },

  typescript: {
    strict: true,
  },

  devtools: {
    enable: true,
  },
})


