import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

// The build lands inside the Go module so that `go build` embeds it.
export default defineConfig({
  plugins: [react(), tailwindcss()],
  build: {
    outDir: "../internal/web/dist",
    // Not emptied wholesale: the directory holds a committed .gitkeep, and
    // internal/web embeds it, so a checkout without a build still compiles.
    // The prebuild script removes the generated files instead.
    emptyOutDir: false,
  },
  server: {
    proxy: {
      // Not the short form: it would rewrite the Host header, and the app
      // only takes requests whose origin matches it.
      "/api": { target: "http://localhost:8099" },
      "/ws": { target: "ws://localhost:8099", ws: true },
    },
  },
});
