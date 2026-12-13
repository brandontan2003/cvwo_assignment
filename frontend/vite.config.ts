import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// In dev, the page is served from :3000 and the Go API runs on :8000. The proxy
// forwards /api/* to Go, so the browser only ever talks to :3000: no CORS, and
// the httpOnly access_token cookie is same-origin.
const apiTarget = process.env.VITE_API_PROXY_TARGET ?? "http://localhost:8000";

export default defineConfig({
    plugins: [react()],
    server: {
        port: 3000,
        host: true,
        proxy: { "/api": apiTarget },
    },
    preview: {
        port: 3000,
        host: true,
        proxy: { "/api": apiTarget },
    },
});
