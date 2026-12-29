import { useState } from "react"

import { DisabledTasks } from "@/components/DisabledTasks"
import { PageHeader } from "@/components/PageHeader"
import { Button } from "@/components/ui/button"
import { Label } from "@/components/ui/label"
import { Switch } from "@/components/ui/switch"
import { api, type Household } from "@/lib/api"
import { useInstall } from "@/lib/install"
import { toastError } from "@/lib/toastError"

type Props = {
  household: Household
  onChange: (h: Household) => void
  onSignedOut: () => void
}

export function Settings({ household, onChange, onSignedOut }: Props) {
  const [busy, setBusy] = useState(false)
  const install = useInstall()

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
      <PageHeader title="Configuración" back={{ href: "#", label: "Hoy" }} />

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

      <DisabledTasks />

      <section className="mt-10 space-y-3">
        <h2 className="font-score text-2xl leading-none font-semibold">Tu cuenta</h2>
        {install && (
          <Button className="h-12 w-full" onClick={install}>Instalar en este dispositivo</Button>
        )}
        <Button variant="outline" className="h-12 w-full" asChild>
          <a href="#contrasena">Cambiar contraseña</a>
        </Button>
        <Button
          variant="outline" className="h-12 w-full" disabled={busy}
          onClick={() => run(async () => { await api.logout(); onSignedOut() })}
        >
          Cerrar sesión
        </Button>
      </section>
    </main>
  )
}
