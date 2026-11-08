import { defineConfig, loadEnv } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, ".", "FEEDBACKO_");
  return {
    plugins: [react(), tailwindcss()],
    resolve: {
      alias: { "@": new URL("./src", import.meta.url).pathname },
    },
    server: {
      port: 5173,
      watch: { ignored: ["**/playwright-report/**", "**/test-results/**"] },
      proxy: {
        "/api": {
          target: env.FEEDBACKO_API_TARGET || "http://localhost:8080",
          changeOrigin: true,
        },
      },
    },
  };
});
