/// <reference types="vitest/config" />
import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig, loadEnv } from 'vite'

// Proposal FE bagian D1: selama pengembangan klien memakai alamat relatif /api/v1
// lewat proxy Vite. API_TARGET menunjuk backend sungguhan (http://localhost:8107);
// bila kosong, proxy menuju mock Prism di http://localhost:4010.
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  return {
    plugins: [react(), tailwindcss()],
    server: {
      port: 5173,
      proxy: {
        '/api': { target: env.API_TARGET || 'http://localhost:4010', changeOrigin: true },
      },
    },
    test: {
      environment: 'jsdom',
      setupFiles: ['./src/test/setup.ts'],
      restoreMocks: true,
    },
  }
})
