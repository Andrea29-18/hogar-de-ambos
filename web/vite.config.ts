import { fileURLToPath } from "node:url"
import tailwindcss from "@tailwindcss/vite"
import react from "@vitejs/plugin-react"
import { defineConfig } from "vite"

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) },
  },
  server: {
    host: true, // accesible desde fuera del contenedor
    port: 5173,
    strictPort: true,
    watch: { usePolling: true }, // Docker en Windows no avisa de los cambios de archivos
    proxy: {
      "/api": {
        target: process.env.API_URL ?? "http://localhost:8080",
        // Sin cookie, la API en modo desarrollo actúa como DEV_USER_EMAIL.
        // Un usuario inexistente hace que responda 401: así la interfaz
        // pide login igual que en producción.
        headers: { "X-Dev-User": "sin-sesion" },
      },
    },
  },
})
