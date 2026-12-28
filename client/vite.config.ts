import { defineConfig } from "vite";

export default defineConfig({
  server: {
    // Same origin as in production, where the Go server also serves the client.
    proxy: {
      "/ws": { target: "ws://localhost:8787", ws: true },
      "/pictures": "http://localhost:8787",
      "/health": "http://localhost:8787",
      "/transport": "http://localhost:8787",
    },
  },
});
