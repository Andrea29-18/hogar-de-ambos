import { useState } from "react"
import { toast } from "sonner"

import { LoadError } from "@/components/LoadError"
import { Button } from "@/components/ui/button"
import { api, type Task } from "@/lib/api"
import { scheduleText } from "@/lib/tasks"
import { toastError } from "@/lib/toastError"
import { useLoad } from "@/lib/useLoad"

export function DisabledTasks() {
  const { data: tasks, error, reload } = useLoad(api.disabledTasks)
  const [busy, setBusy] = useState(false)

  async function enable(t: Task) {
    if (busy) return
    setBusy(true)
    try {
      await api.setTaskEnabled(t.id, true)
      toast.success(`${t.name}: ya está en Hoy`)
      await reload()
    } catch (err) {
      toastError(err)
    }
    setBusy(false)
  }

  return (
    <section className="mt-10">
      <h2 className="mb-3 font-score text-2xl leading-none font-semibold">Actividades deshabilitadas</h2>
      {error && <LoadError message={error} onRetry={reload} />}
      {!tasks && !error && <p className="text-muted-foreground">Cargando…</p>}
      {tasks?.length === 0 && (
        <p className="text-muted-foreground">
          No hay ninguna. Para deshabilitar una, ábrela en Hoy y toca “Editar”.
        </p>
      )}
      {tasks && tasks.length > 0 && (
        <ul className="divide-y overflow-hidden rounded-lg border bg-card">
          {tasks.map((t) => (
            <li key={t.id} className="flex items-center justify-between gap-4 py-2 pr-2 pl-4">
              <span className="min-w-0">
                <span className="block font-semibold break-words">{t.name}</span>
                <span className="block text-sm text-muted-foreground">{scheduleText(t.schedule)}</span>
              </span>
              <Button
                variant="outline" className="h-11" aria-busy={busy}
                aria-label={`Reactivar: ${t.name}`} onClick={() => enable(t)}
              >
                Reactivar
              </Button>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
