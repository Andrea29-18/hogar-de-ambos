import { useEffect, useRef, useState } from "react"
import { Plus, Settings } from "lucide-react"
import { toast } from "sonner"

import { LoadError } from "@/components/LoadError"
import { ScoreBoard } from "@/components/ScoreBoard"
import { TaskRow } from "@/components/TaskRow"
import { Button } from "@/components/ui/button"
import { api, type Household, type Task, type TaskState, type User } from "@/lib/api"
import { fly } from "@/lib/fly"
import { pointsAtStake } from "@/lib/score"
import { byPoints, pointsText } from "@/lib/tasks"
import { toastError } from "@/lib/toastError"
import { useLoad } from "@/lib/useLoad"

const SECTIONS: { state: TaskState; title: string }[] = [
  { state: "overdue", title: "Atrasadas" },
  { state: "due", title: "Tocan hoy" },
  { state: "done", title: "Hechas" },
  { state: "upcoming", title: "Próximas" },
  { state: "on_demand", title: "Cuando haga falta" },
]

async function loadToday() {
  const [tasks, board, household] = await Promise.all([api.tasks(), api.scoreboard(), api.household()])
  return { tasks, board, household }
}

type Props = {
  user: User
  household: Household
  onHousehold: (h: Household) => void
}

export function Today({ user, household, onHousehold }: Props) {
  const { data, error, reload } = useLoad(loadToday)
  const [busy, setBusy] = useState(false)
  const scoreTarget = useRef<Element | null>(null)
  const tasks = data?.tasks
  const board = data?.board

  // La otra persona pudo ocultar o mostrar el marcador.
  useEffect(() => {
    if (data) onHousehold(data.household)
  }, [data, onHousehold])

  // Tras cada acción se recarga la lista, también si falló: un 409 significa
  // que la otra persona se adelantó y lo que se ve ya es viejo.
  async function run(action: () => Promise<void>) {
    setBusy(true)
    try {
      await action()
    } catch (err) {
      toastError(err)
    }
    await reload()
    setBusy(false)
  }

  const undo = (completionId: number) =>
    run(async () => {
      await api.undo(completionId)
    })

  const complete = (task: Task, chip: Element | null) =>
    run(async () => {
      const { completion_id } = await api.complete(task.id)
      toast.success(`${task.name}: +${pointsText(task.points)}`, {
        duration: 10_000,
        action: { label: "Deshacer", onClick: () => void undo(completion_id) },
      })
      // La ficha llega al marcador y después run() recarga: ahí sube el total.
      if (chip && scoreTarget.current) await fly(chip, scoreTarget.current)
    })

  const claim = (task: Task) =>
    run(async () => {
      await api.claim(task.id)
      toast.success(`Te encargas de: ${task.name}`)
    })

  const pending = tasks?.filter((t) => t.status.state === "overdue" || t.status.state === "due")

  const showScore = household.show_scoreboard === true

  return (
    <main className="pb-28">
      <header className="mx-auto max-w-xl px-4 pt-4">
        <div className="mb-3 flex items-center justify-between gap-4">
          <h1 className="font-score text-3xl leading-none font-bold">Hola, {user.name}</h1>
          <div className="flex items-center gap-1">
            <Button variant="outline" className="h-11" asChild>
              <a href="#actividad/nueva" aria-label="Nueva actividad"><Plus />Nueva</a>
            </Button>
            <Button variant="ghost" className="-mr-2 size-11" asChild>
              <a href="#configuracion" aria-label="Configuración"><Settings className="size-5" /></a>
            </Button>
          </div>
        </div>
        {board && showScore && <ScoreBoard board={board} myId={user.id} target={scoreTarget} />}
      </header>

      <div className="mx-auto max-w-xl px-4 pt-6">
        {pending && tasks && tasks.length > 0 && (
          <p className="mb-6 text-lg">
            {pending.length === 0 && "Todo hecho por hoy"}
            {pending.length > 0 && showScore && (
              <>
                <strong>{pointsText(pointsAtStake(pending))} en juego</strong> hoy en {pending.length}{" "}
                {pending.length === 1 ? "actividad" : "actividades"}
              </>
            )}
            {pending.length > 0 && !showScore &&
              `${pending.length} ${pending.length === 1 ? "pendiente" : "pendientes"} hoy`}
          </p>
        )}

        {error && <LoadError message={error} onRetry={reload} />}
        {!tasks && !error && <p className="text-muted-foreground">Cargando…</p>}
        {tasks?.length === 0 && <p>Todavía no hay actividades. Crea la primera con “Nueva”.</p>}

        <div className="space-y-8">
          {SECTIONS.map(({ state, title }) => {
            const group = tasks?.filter((t) => t.status.state === state) ?? []
            if (group.length === 0) return null
            if (state === "due") group.sort(byPoints)
            const list = (
              <ul className="divide-y overflow-hidden rounded-lg border bg-card">
                {group.map((t) => (
                  <TaskRow
                    key={t.id} task={t} myId={user.id} busy={busy}
                    onComplete={(chip) => complete(t, chip)} onClaim={() => claim(t)}
                  />
                ))}
              </ul>
            )
            const heading = (
              <h2 className="inline font-score text-2xl leading-none font-semibold">
                {title} <span className="text-muted-foreground">{group.length}</span>
              </h2>
            )
            // Lo que todavía no toca va cerrado para no alargar la lista.
            return state === "upcoming" ? (
              <details key={state}>
                <summary className="mb-3 cursor-pointer py-2">{heading}</summary>
                {list}
              </details>
            ) : (
              <section key={state}>
                <div className="mb-3">{heading}</div>
                {list}
              </section>
            )
          })}
        </div>
      </div>
    </main>
  )
}
