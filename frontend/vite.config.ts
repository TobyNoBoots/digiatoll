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
        test: resolve(__dirname, '/page/add-fish/index.html'),
        catch: resolve(__dirname, '/page/catch/index.html'),
        signin: resolve(__dirname, '/page/account/signin/index.html'),
        signup: resolve(__dirname, '/page/account/signup/index.html'),
      }
    }
  }
});
