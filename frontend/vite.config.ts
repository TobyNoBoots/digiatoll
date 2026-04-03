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
        area_select: resolve(__dirname, '/page/area-select/index.html'),
        catch: resolve(__dirname, '/page/catch/index.html'),
        signin: resolve(__dirname, '/page/account/signin/index.html'),
        signup: resolve(__dirname, '/page/account/signup/index.html'),
        signout: resolve(__dirname, '/page/account/signout/index.html'),
        shop: resolve(__dirname, '/page/shop/index.html'),
      }
    }
  }
});
