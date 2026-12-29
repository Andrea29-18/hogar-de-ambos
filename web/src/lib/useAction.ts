import { useRef, useState } from "react"

import { toastError } from "./toastError"

/** Corre una acción a la vez (ignora toques repetidos) y avisa si falla. */
export function useAction() {
  const [busy, setBusy] = useState(false)
  const running = useRef(false)

  async function run(action: () => Promise<unknown>) {
    if (running.current) return
    running.current = true
    setBusy(true)
    try {
      await action()
    } catch (err) {
      toastError(err)
    }
    running.current = false
    setBusy(false)
  }
  return { run, busy }
}
