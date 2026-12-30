import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  base: "/dashboard/",
  plugins: [react()],
  build: {
    // Pasta que internal/dashboard embute no binário.
    outDir: "../internal/dashboard/dist",
    emptyOutDir: true,
    assetsInlineLimit: 0,
    // Navegadores com light-dark() nativo, que os tokens já usam. Convertida, a função seria resolvida
    // só na raiz, e a barra lateral não conseguiria usar as cores do tema escuro.
    cssTarget: ["chrome123", "edge123", "firefox120", "safari17.5"],
  },
  server: {
    // Os tokens, o logo e o favicon vêm de site/assets.
    fs: { allow: [".."] },
    proxy: { "/v1": "http://localhost:3000" },
  },
  test: {
    environment: "jsdom",
    setupFiles: ["src/test/setup.ts"],
    exclude: ["e2e/**", "node_modules/**"],
  },
});
