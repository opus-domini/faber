import tailwindcss from "@tailwindcss/vite";
import { tanstackRouter } from "@tanstack/router-plugin/vite";
import react from "@vitejs/plugin-react";
import { defineConfig, type Plugin } from "vite-plus";

// Written by tools, read by people: never formatted or linted.
const generated = ["src/routeTree.gen.ts", "src/api.gen.ts"];

// The binary carries the bundle, so the bundle carries the notices of the code
// it holds: build.license writes licenses.txt with the notice of every package,
// and this adds the notices of Lucide and Feather, at the head of icons.tsx
// above the shapes copied from them.
function iconNotices(): Plugin {
  let notice: string | undefined;
  return {
    name: "faber:icon-notices",
    // The head of icons.tsx is read as written, before the build drops comments.
    transform: {
      order: "pre",
      handler(code, id) {
        if (id.endsWith("/src/components/icons.tsx")) {
          notice = /^\/\*\n([\s\S]*?)\n \*\/\n/.exec(code)?.[1]?.replace(/^ \* ?/gm, "");
        }
      },
    },
    generateBundle: {
      order: "post",
      handler(_, bundle) {
        const licenses = bundle["licenses.txt"];
        if (licenses?.type !== "asset" || notice === undefined) {
          this.error(
            "licenses.txt, or the notice at the head of src/components/icons.tsx, is missing",
          );
        }
        licenses.source += `\n## The icons of src/components/icons.tsx\n\n${notice}\n`;
      },
    },
  };
}

// Store the script compressed in the binary. Keep its public name and hash
// based on the JavaScript the browser reads.
function compressScripts(): Plugin {
  return {
    name: "faber:compress-scripts",
    apply: "build",
    generateBundle: {
      order: "post",
      async handler(_, bundle) {
        for (const [name, chunk] of Object.entries(bundle)) {
          if (chunk.type !== "chunk") continue;
          const stream = new Blob([chunk.code]).stream().pipeThrough(new CompressionStream("gzip"));
          const source = await new Response(stream).bytes();
          this.emitFile({ type: "asset", fileName: name + ".gz", source });
          delete bundle[name];
        }
      },
    },
  };
}

export default defineConfig({
  plugins: [
    // Every view is in the one script the first page loads: a view opened
    // after the server stopped still draws from the facts it read (FR-28).
    tanstackRouter({ target: "react" }),
    tailwindcss(),
    react(),
    iconNotices(),
    compressScripts(),
  ],
  build: {
    // The binary embeds this directory. Vite empties it alone, and the
    // .gitkeep one level up stays for a checkout that never built it.
    outDir: "../internal/ui/dist/app",
    emptyOutDir: true,
    target: "es2024",
    // Include Mermaid's diagram types even when Read first opens offline.
    rolldownOptions: { output: { codeSplitting: false } },
    license: { fileName: "licenses.txt" },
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
    overrides: [
      // Domain selectors read generated record types and other selectors.
      {
        files: ["src/domain/**/*.{ts,tsx}"],
        excludeFiles: ["**/*.test.*"],
        rules: {
          "no-restricted-imports": [
            "error",
            {
              patterns: [
                "../*/**",
                "../routeTree.gen",
                "@tanstack/**",
                "react",
                "react/**",
                "react-dom",
                "react-dom/**",
              ],
            },
          ],
        },
      },
      // Shared controls take their data and behavior from their caller.
      {
        files: ["src/components/**/*.{ts,tsx}"],
        excludeFiles: ["**/*.test.*"],
        rules: {
          "no-restricted-imports": ["error", { patterns: ["../**", "@tanstack/**"] }],
        },
      },
      {
        files: ["src/**/*.{ts,tsx}"],
        plugins: ["react"],
        rules: {
          "react/rules-of-hooks": "error",
          "react/exhaustive-deps": "error",
        },
      },
      {
        files: ["src/**/*.tsx"],
        excludeFiles: ["src/spec/record-content.tsx"],
        plugins: ["react"],
        rules: { "react/no-danger": "error" },
      },
    ],
  },
  fmt: {
    ignorePatterns: generated,
  },
  test: {
    environment: "jsdom",
    include: ["src/**/*.test.{ts,tsx}"],
    setupFiles: ["src/testing/test-setup.ts"],
    // The test of contrast reads the palette from the sheet as written. Any
    // other sheet is empty in the tests, as Vitest makes it.
    css: { include: [/\/src\/styles\/tokens\.css/] },
    coverage: {
      provider: "v8",
      reportsDirectory: "../.work/tmp/web-coverage",
      include: ["src/**/*.{ts,tsx}"],
      // main.tsx mounts the page in a browser, where the browser suite reads it.
      exclude: [
        ...generated,
        "src/**/*.test.{ts,tsx}",
        "src/testing/test-*.{ts,tsx}",
        "src/main.tsx",
      ],
      thresholds: { statements: 80, branches: 80, functions: 80, lines: 80 },
    },
    // The page of the tests stands where faber ui listens by default.
    environmentOptions: { jsdom: { url: "http://127.0.0.1:3100/" } },
  },
});
