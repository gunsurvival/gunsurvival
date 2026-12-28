import { defineConfig } from "vite";

export default defineConfig({
  server: {
    // Same origin as in production, where the Go server also serves the client.
    proxy: { "/ws": { target: "ws://localhost:8080", ws: true } },
  },
});
