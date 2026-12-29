// Service worker: guarda la interfaz para que abra rápido y sin conexión.
// Nunca guarda /api: los puntos y pendientes siempre vienen del servidor.
const CACHE = "interfaz"

self.addEventListener("install", (event) => {
  event.waitUntil(
    fetch("/", { cache: "no-store" })
      .then((res) => (res.ok ? saveShell(res) : undefined))
      .then(() => self.skipWaiting()),
  )
})

self.addEventListener("activate", (event) => event.waitUntil(self.clients.claim()))

self.addEventListener("fetch", (event) => {
  const { request } = event
  const url = new URL(request.url)
  if (request.method !== "GET" || url.origin !== location.origin || url.pathname.startsWith("/api")) return

  if (request.mode === "navigate") {
    // La página: primero la red, para tener siempre la última versión.
    const page = fetch(request)
    event.waitUntil(page.then((res) => (res.ok ? saveShell(res.clone()) : undefined)).catch(() => {}))
    event.respondWith(page.catch(async () => (await caches.match("/")) ?? Response.error()))
  } else if (url.pathname.startsWith("/assets/")) {
    // Vite pone un hash en el nombre: si el contenido cambia, cambia la dirección.
    event.respondWith(cacheFirst(request))
  }
})

/** Guarda la página y lo que necesita. Si es una versión nueva, tira lo de la anterior. */
async function saveShell(res) {
  const html = await res.clone().text()
  const saved = await caches.match("/")
  if (saved && (await saved.text()) === html) return
  await caches.delete(CACHE)
  const cache = await caches.open(CACHE)
  await cache.addAll([...html.matchAll(/(?:src|href)="(\/assets\/[^"]+)"/g)].map((m) => m[1]))
  await cache.put("/", res) // al final: solo queda guardada si se bajó completa
}

async function cacheFirst(request) {
  // ignoreVary: la página pide los archivos con otras cabeceras que al guardarlos, y con
  // "Vary: Origin" no los encontraría. El contenido es el mismo: lo dice el hash.
  const saved = await caches.match(request, { ignoreVary: true })
  if (saved) return saved
  const res = await fetch(request)
  if (res.ok) await (await caches.open(CACHE)).put(request, res.clone())
  return res
}
