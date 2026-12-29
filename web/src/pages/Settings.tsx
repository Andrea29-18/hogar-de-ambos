import { useState } from "react"
import { ArrowLeft } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Label } from "@/components/ui/label"
import { Switch } from "@/components/ui/switch"
import { api, type Household } from "@/lib/api"
import { toastError } from "@/lib/toastError"

type Props = {
  household: Household
  onChange: (h: Household) => void
  onSignedOut: () => void
}

export function Settings({ household, onChange, onSignedOut }: Props) {
  const [busy, setBusy] = useState(false)

  async function run(action: () => Promise<void>) {
    setBusy(true)
    try {
      await action()
    } catch (err) {
      toastError(err)
    }
    setBusy(false)
  }

  return (
    <main className="mx-auto max-w-xl px-4 pt-4 pb-24">
      <header className="mb-6 flex items-center gap-2">
        <Button variant="ghost" className="-ml-2 size-11" asChild>
          <a href="#" aria-label="Volver a Hoy"><ArrowLeft /></a>
        </Button>
        <h1 className="font-score text-3xl leading-none font-bold">Configuración</h1>
      </header>

      <div className="flex items-center justify-between gap-6 rounded-lg border bg-card p-4">
        <div className="space-y-1">
          <Label htmlFor="marcador" className="text-base">Ver el marcador</Label>
          <p id="marcador-ayuda" className="text-sm text-muted-foreground">
            Cambia para todas las personas del hogar. Los puntos se siguen contando.
          </p>
        </div>
        <Switch
          id="marcador" aria-describedby="marcador-ayuda" disabled={busy}
          checked={household.show_scoreboard === true}
          onCheckedChange={(on) => run(async () => onChange(await api.setShowScoreboard(on)))}
        />
      </div>

      <Button
        variant="outline" className="mt-8 h-11 w-full" disabled={busy}
        onClick={() => run(async () => { await api.logout(); onSignedOut() })}
      >
        Cerrar sesión
      </Button>
    </main>
  )
}
