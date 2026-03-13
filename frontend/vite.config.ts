import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      "/graphql": "http://localhost:8080",
      "/query": "http://localhost:8080",
      "/endpoints": "http://localhost:8080",
      "/webhooks": "http://localhost:8080",
      "/events": "http://localhost:8080",
    },
  },
});
