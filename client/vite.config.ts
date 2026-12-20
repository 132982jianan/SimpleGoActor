import { defineConfig } from 'vite';
import vue from '@vitejs/plugin-vue';

export default defineConfig({
  plugins: [vue()],
  server: {
    host: '127.0.0.1',
    port: 5190,
    strictPort: true,
    proxy: {
      '/game': {
        target: 'http://127.0.0.1:30000',
        changeOrigin: true,
      },
      '/health': {
        target: 'http://127.0.0.1:30000',
        changeOrigin: true,
      },
    },
  },
});
