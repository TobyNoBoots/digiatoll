import { defineConfig } from "vite";
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from "node:url";

const __dirname = dirname(`${fileURLToPath(import.meta.url)}/src/`);


export default defineConfig({
  server: {
    host: true,
    port: 5173,
    strictPort: true,
    proxy: {
      "/api": {
        target: "http://172.17.0.1:8080/",
        changeOrigin: true,
      },
    },
  },
  build: {
    rollupOptions: {
      input: {
        main: resolve(__dirname, 'index.html'),
        areaSelect: resolve(__dirname, '/page/areaSelect/index.html'),
        catch: resolve(__dirname, '/page/catch/index.html'),
        signIn: resolve(__dirname, '/page/account/signIn/index.html'),
        signUp: resolve(__dirname, '/page/account/signUp/index.html'),
        signOut: resolve(__dirname, '/page/account/signOut/index.html'),
        shop: resolve(__dirname, '/page/shop/index.html'),
      }
    }
  }
});
