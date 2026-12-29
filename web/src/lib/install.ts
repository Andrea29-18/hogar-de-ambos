import { useSyncExternalStore } from "react"

// Chrome avisa que la app se puede instalar una sola vez y muy pronto, antes
// de que se abra Configuración: por eso se guarda aquí, fuera de React.
type InstallEvent = Event & { prompt: () => Promise<{ outcome: "accepted" | "dismissed" }> }

let pending: InstallEvent | null = null
const listeners = new Set<() => void>()

function set(event: InstallEvent | null) {
  pending = event
  listeners.forEach((notify) => notify())
}

export function listenForInstall() {
  window.addEventListener("beforeinstallprompt", (e) => {
    e.preventDefault() // la instalación se ofrece en Configuración, no en una barra
    set(e as InstallEvent)
  })
  window.addEventListener("appinstalled", () => set(null))
}

function subscribe(notify: () => void) {
  listeners.add(notify)
  return () => void listeners.delete(notify)
}

/** Función para instalar, o null si ya está instalada o el navegador no lo permite. */
export function useInstall(): (() => void) | null {
  const event = useSyncExternalStore(subscribe, () => pending)
  if (!event) return null
  return () => {
    set(null) // cada aviso del navegador sirve una sola vez
    void event.prompt()
  }
}
