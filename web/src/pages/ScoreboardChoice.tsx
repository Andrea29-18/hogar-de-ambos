import { useState } from "react"

import { Button } from "@/components/ui/button"
import { api, errorMessage, type Household } from "@/lib/api"

/** Se pregunta una sola vez por hogar, a la primera persona que entra. */
export function ScoreboardChoice({ onChoose }: { onChoose: (h: Household) => void }) {
  const [sending, setSending] = useState(false)
  const [error, setError] = useState("")

  async function choose(show: boolean) {
    setSending(true)
    setError("")
    try {
      onChoose(await api.setShowScoreboard(show))
    } catch (err) {
      setError(errorMessage(err))
      setSending(false)
    }
  }

  return (
    <main className="mx-auto flex min-h-dvh max-w-sm flex-col justify-center gap-6 p-6">
      <div className="flex overflow-hidden rounded-xl font-score text-8xl leading-none font-bold" aria-hidden>
        <span className="flex-1 bg-me p-4 text-me-foreground">7</span>
        <span className="flex-1 bg-rival p-4 text-right text-rival-foreground">5</span>
      </div>
      <h1 className="font-score text-4xl leading-none font-bold">¿Quieren ver el marcador del mes?</h1>
      <p>
        Muestra los puntos de cada quien y quién va ganando. La decisión vale para todo el hogar y
        la pueden cambiar en Configuración.
      </p>
      {error && <p role="alert" className="text-sm text-destructive">{error}</p>}
      <div className="space-y-3">
        <Button className="h-12 w-full" disabled={sending} onClick={() => choose(true)}>
          Sí, ver el marcador
        </Button>
        <Button className="h-12 w-full" variant="outline" disabled={sending} onClick={() => choose(false)}>
          No, sin marcador
        </Button>
      </div>
    </main>
  )
}
