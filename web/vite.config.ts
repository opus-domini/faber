import tailwindcss from "@tailwindcss/vite";
import { tanstackRouter } from "@tanstack/router-plugin/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite-plus";

// Written by tools, read by people: never formatted or linted.
const generated = ["src/routeTree.gen.ts", "src/api.gen.ts"];

export default defineConfig({
  plugins: [
    // Every view is in the one script the first page loads: a view opened
    // after the server stopped still draws from the facts it read (FR-28).
    tanstackRouter({ target: "react" }),
    tailwindcss(),
    react(),
  ],
  build: {
    // The binary embeds this directory. Vite empties it alone, and the
    // .gitkeep one level up stays for a checkout that never built it.
    outDir: "../internal/ui/dist/app",
    emptyOutDir: true,
    target: "es2024",
  },
  server: {
    host: "127.0.0.1",
    port: 5173,
    strictPort: true,
    // faber ui answers its own host alone, so the proxy names it.
    proxy: { "/api": { target: "http://127.0.0.1:3100", changeOrigin: true } },
  },
  lint: {
    ignorePatterns: generated,
    options: { typeAware: true, typeCheck: true },
  },
  fmt: {
    ignorePatterns: generated,
  },
  test: {
    environment: "jsdom",
    include: ["src/**/*.test.{ts,tsx}"],
    setupFiles: ["src/test-setup.ts"],
    // The test of contrast reads the palette from the sheet as written. Any
    // other sheet is empty in the tests, as Vitest makes it.
    css: { include: [/\/src\/styles\.css/] },
    coverage: {
      provider: "v8",
      reportsDirectory: "../.work/tmp/web-coverage",
      include: ["src/**/*.{ts,tsx}"],
      // main.tsx mounts the page in a browser, where the browser suite reads it.
      exclude: [...generated, "src/**/*.test.{ts,tsx}", "src/test-*.ts", "src/main.tsx"],
      thresholds: { statements: 80, branches: 80, functions: 80, lines: 80 },
    },
    // The page of the tests stands where faber ui listens by default.
    environmentOptions: { jsdom: { url: "http://127.0.0.1:3100/" } },
  },
});
