import { useCallback, useEffect, useRef, useState } from "react"

import { errorMessage } from "./api"

/**
 * Carga datos al entrar y cada vez que se vuelve a la app: la otra persona
 * pudo haber hecho algo, o ya es otro día. `load` debe ser estable (de fuera
 * del componente o con useCallback): si cambia, se vuelve a cargar.
 */
export function useLoad<T>(load: () => Promise<T>) {
  const [data, setData] = useState<T | null>(null)
  const [error, setError] = useState("")
  const last = useRef(0)

  const reload = useCallback(async () => {
    const n = ++last.current
    try {
      const fresh = await load()
      if (n !== last.current) return // ya hay una carga más nueva
      setData(fresh)
      setError("")
    } catch (err) {
      if (n === last.current) setError(errorMessage(err))
    }
  }, [load])

  useEffect(() => {
    void reload()
    const onVisible = () => {
      if (document.visibilityState === "visible") void reload()
    }
    document.addEventListener("visibilitychange", onVisible)
    return () => {
      last.current++ // lo que siga en camino ya no interesa
      document.removeEventListener("visibilitychange", onVisible)
    }
  }, [reload])

  /** Pone datos que ya respondió la API tras un cambio, sin volver a pedirlos. */
  const replace = useCallback((fresh: T) => {
    last.current++ // una carga en camino traería datos viejos
    setData(fresh)
    setError("")
  }, [])

  return { data, error, reload, replace }
}
