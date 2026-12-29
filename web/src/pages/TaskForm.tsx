import { useCallback, useState, type FormEvent, type ReactNode } from "react"
import { toast } from "sonner"

import { ConfirmButton } from "@/components/ConfirmButton"
import { LoadError } from "@/components/LoadError"
import { PageHeader } from "@/components/PageHeader"
import { ScheduleField } from "@/components/ScheduleField"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { api, type Person, type Task } from "@/lib/api"
import { toDraft, toInput, validate, type Draft } from "@/lib/taskForm"
import { toastError } from "@/lib/toastError"
import { useLoad } from "@/lib/useLoad"

const BACK = { href: "#", label: "Hoy" }

/** Reemplaza el formulario en el historial: "atrás" no debe regresar a él. */
const goHome = () => location.replace("#")

export function NewTask({ members }: { members: Person[] }) {
  return (
    <Page title="Nueva actividad">
      <Form members={members} />
    </Page>
  )
}

export function EditTask({ id, members }: { id: number; members: Person[] }) {
  // Se carga una sola vez para no pisar lo que se está escribiendo.
  const [task, setTask] = useState<Task | null>(null)
  const { data, error, reload } = useLoad(
    useCallback(async () => {
      const found = (await api.tasks()).find((t) => t.id === id)
      setTask((current) => current ?? found ?? null)
      return { found: !!found }
    }, [id]),
  )
  return (
    <Page title="Editar actividad">
      {task ? <Form task={task} members={members} /> : (
        <>
          {error && <LoadError message={error} onRetry={reload} />}
          {!data && !error && <p className="text-muted-foreground">Cargando…</p>}
          {data && !data.found && (
            <p>Esta actividad ya no está activa. Si la deshabilitaron, pueden reactivarla en Configuración.</p>
          )}
        </>
      )}
    </Page>
  )
}

function Page({ title, children }: { title: string; children: ReactNode }) {
  return (
    <main className="mx-auto max-w-xl px-4 pt-4 pb-12">
      <PageHeader title={title} back={BACK} />
      {children}
    </main>
  )
}

function Form({ task, members }: { task?: Task; members: Person[] }) {
  const [draft, setDraft] = useState(() => toDraft(task))
  const [submitted, setSubmitted] = useState(false)
  const [busy, setBusy] = useState(false)
  // Los errores salen al intentar guardar y se quitan solos al corregir.
  const errors = submitted ? validate(draft) : {}
  const change = (changes: Partial<Draft>) => setDraft((d) => ({ ...d, ...changes }))

  async function run(action: () => Promise<unknown>, done: string) {
    if (busy) return
    setBusy(true)
    try {
      await action()
      toast.success(done)
      goHome()
    } catch (err) {
      toastError(err)
      setBusy(false)
    }
  }

  function save(e: FormEvent) {
    e.preventDefault()
    setSubmitted(true)
    const found = validate(draft)
    if (found.name) return document.getElementById("name")?.focus()
    if (found.schedule) return
    const input = toInput(draft)
    if (task) void run(() => api.updateTask(task.id, input), "Actividad guardada")
    else void run(() => api.createTask(input), "Actividad creada")
  }

  return (
    <form onSubmit={save} noValidate className="space-y-8">
      <div className="space-y-2">
        <Label htmlFor="name" className="text-base font-semibold">¿Qué hay que hacer?</Label>
        <Input
          id="name" value={draft.name} maxLength={80} placeholder="Lavar el baño" className="h-11 bg-card"
          aria-invalid={!!errors.name} aria-describedby={errors.name ? "name-error" : undefined}
          onChange={(e) => change({ name: e.target.value })}
        />
        {errors.name && <p id="name-error" role="alert" className="text-sm text-destructive">{errors.name}</p>}
      </div>

      <fieldset>
        <legend className="mb-1 font-semibold">¿Cuántos puntos vale?</legend>
        <p className="mb-3 text-sm text-muted-foreground">Entre más esfuerzo, más puntos.</p>
        <div className="grid grid-cols-5 gap-2">
          {Array.from({ length: 10 }, (_, i) => i + 1).map((n) => (
            <label
              key={n}
              className="grid h-12 cursor-pointer place-content-center rounded-md border bg-card font-score text-2xl leading-none font-bold has-[:checked]:border-primary has-[:checked]:bg-primary has-[:checked]:text-primary-foreground has-[:focus-visible]:ring-[3px] has-[:focus-visible]:ring-ring/50"
            >
              <input
                type="radio" name="points" value={n} checked={draft.points === n}
                onChange={() => change({ points: n })} className="sr-only"
              />
              {n}
            </label>
          ))}
        </div>
      </fieldset>

      <ScheduleField draft={draft} error={errors.schedule} onChange={change} />

      <fieldset>
        <legend className="mb-2 font-semibold">¿A quién le toca?</legend>
        <div className="divide-y overflow-hidden rounded-lg border bg-card">
          {[{ id: null, name: "A quien la haga primero" }, ...members].map((m) => (
            <label
              key={m.id} className="flex min-h-12 cursor-pointer items-center gap-3 px-4 has-[:focus-visible]:bg-secondary"
            >
              <input
                type="radio" name="assigned" checked={draft.assignedTo === m.id}
                onChange={() => change({ assignedTo: m.id })} className="size-5 accent-primary"
              />
              {m.name}
            </label>
          ))}
        </div>
      </fieldset>

      <div className="space-y-2">
        <Label htmlFor="instructions" className="text-base font-semibold">¿Cómo se hace? (opcional)</Label>
        <textarea
          id="instructions" rows={4} maxLength={2000} value={draft.instructions}
          placeholder="Agua caliente, vinagre y aromatizante"
          onChange={(e) => change({ instructions: e.target.value })}
          className="w-full rounded-md border border-input bg-card px-3 py-2 outline-none placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50"
        />
      </div>

      <div className="space-y-3">
        <Button type="submit" className="h-12 w-full" aria-busy={busy}>
          {task ? "Guardar cambios" : "Crear actividad"}
        </Button>
        {task && (
          <ConfirmButton
            action="Deshabilitar" title={`¿Deshabilitar “${task.name}”?`} busy={busy} className="h-12 w-full"
            onConfirm={() => run(() => api.setTaskEnabled(task.id, false), "Actividad deshabilitada")}
          >
            Deja de aparecer en Hoy y ya no resta puntos. Conserva su historial, y la pueden
            reactivar en Configuración.
          </ConfirmButton>
        )}
      </div>
    </form>
  )
}
