import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      "/api": "http://localhost:8473",
    },
  },
  build: {
    assetsInlineLimit: 0, // CSP nie dopuszcza adresów data:, a tak Vite wstawia małe pliki
  },
  test: {
    environment: "jsdom",
    setupFiles: ["src/test/setup.ts"],
    restoreMocks: true,
    css: { include: /\.css\?raw$/ }, // treść stylów czyta tylko styles.test.ts; komponenty dostają same nazwy klas
  },
});
