import { useId, useRef, useState } from "react"
import { ChevronDown } from "lucide-react"

import {
  AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription,
  AlertDialogFooter, AlertDialogHeader, AlertDialogTitle, AlertDialogTrigger,
} from "@/components/ui/alert-dialog"
import { Button } from "@/components/ui/button"
import type { Task } from "@/lib/api"
import { canClaim, isBig, isSteal, pointsText, responsible, scheduleText, statusText } from "@/lib/tasks"
import { cn } from "@/lib/utils"

type Props = {
  task: Task
  myId: number
  busy: boolean
  /** Recibe la ficha de puntos, para animarla hasta el marcador. */
  onComplete: (chip: Element | null) => void
  onClaim: () => void
}

/** Una actividad en una fila. Al tocarla se abren los detalles. */
export function TaskRow({ task, myId, busy, onComplete, onClaim }: Props) {
  const [open, setOpen] = useState(false)
  const chip = useRef<HTMLSpanElement>(null)
  const detailsId = useId()
  const { state } = task.status
  const done = state === "done"
  const steal = isSteal(task, myId)
  const owner = responsible(task)
  const big = isBig(task) && !done

  return (
    <li>
      <div className="flex items-center gap-3 py-2 pr-3 pl-2">
        <button
          type="button" onClick={() => setOpen(!open)} aria-expanded={open} aria-controls={detailsId}
          className="flex min-h-11 min-w-0 flex-1 items-center gap-3 rounded-md text-left outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
        >
          <span
            ref={chip}
            className={cn(
              "grid shrink-0 place-content-center rounded-md font-score leading-none font-bold tabular-nums",
              big ? "size-14 text-4xl" : "mx-1 size-12 text-2xl",
              owner === null && "bg-free text-free-foreground",
              owner !== null && (steal ? "bg-rival text-rival-foreground" : "bg-me text-me-foreground"),
              done && "bg-muted text-muted-foreground",
            )}
          >
            <span aria-hidden>{task.points}</span>
            <span className="sr-only">{pointsText(task.points)}</span>
          </span>
          <span className="min-w-0 flex-1">
            <span
              className={cn(
                "block leading-tight font-semibold break-words",
                big && "text-xl",
                done && "font-normal text-muted-foreground",
              )}
            >
              {task.name}
            </span>
            <span className="mt-0.5 block text-sm text-muted-foreground">
              <span className={cn(state === "overdue" && "font-semibold text-destructive")}>
                {statusText(task)}
              </span>
              {owner && !done && `, es ${steal ? `de ${owner.name}` : "tuya"}`}
            </span>
          </span>
          <ChevronDown
            aria-hidden
            className={cn(
              "size-4 shrink-0 text-muted-foreground transition-transform motion-reduce:transition-none",
              open && "rotate-180",
            )}
          />
        </button>
        {!done && (
          <Button
            onClick={() => busy || onComplete(chip.current)} aria-busy={busy}
            className={cn("h-11 w-20", steal && "bg-rival text-rival-foreground hover:bg-rival/85")}
            aria-label={`${steal ? "Robar" : "Hecha"}: ${task.name}`}
          >
            {steal ? "Robar" : "Hecha"}
          </Button>
        )}
      </div>

      <div id={detailsId} hidden={!open} className="space-y-3 pr-3 pb-4 pl-[4.75rem] text-sm">
        <p className="text-muted-foreground">{scheduleText(task.schedule)}</p>
        {task.instructions && <p className="break-words whitespace-pre-line">{task.instructions}</p>}
        {canClaim(task) && <ClaimButton task={task} busy={busy} onClaim={onClaim} />}
      </div>
    </li>
  )
}

/** Pide confirmación porque una actividad tomada no se puede soltar. */
function ClaimButton({ task, busy, onClaim }: Pick<Props, "task" | "busy" | "onClaim">) {
  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button variant="outline" aria-busy={busy} className="h-11" aria-label={`Yo me encargo: ${task.name}`}>
          Yo me encargo
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>¿Te encargas de “{task.name}”?</AlertDialogTitle>
          <AlertDialogDescription>
            No la podrás soltar: es tuya hasta que alguien la haga. Si se atrasa, los puntos se te
            restan solo a ti.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Cancelar</AlertDialogCancel>
          <AlertDialogAction onClick={() => busy || onClaim()}>Yo me encargo</AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
