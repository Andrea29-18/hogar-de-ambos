import { Check, Hand } from "lucide-react"

import {
  AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription,
  AlertDialogFooter, AlertDialogHeader, AlertDialogTitle, AlertDialogTrigger,
} from "@/components/ui/alert-dialog"
import { Button } from "@/components/ui/button"
import type { Task } from "@/lib/api"
import { canClaim, isSteal, responsible, scheduleText, statusText } from "@/lib/tasks"
import { cn } from "@/lib/utils"

type Props = {
  task: Task
  myId: number
  busy: boolean
  onComplete: () => void
  onClaim: () => void
}

export function TaskCard({ task, myId, busy, onComplete, onClaim }: Props) {
  const { state } = task.status
  const steal = isSteal(task, myId)
  const owner = responsible(task)

  return (
    <li className="rounded-lg border bg-card p-4 text-card-foreground">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <h3 className={cn("text-lg leading-snug font-semibold break-words", state === "done" && "text-muted-foreground")}>
            {task.name}
          </h3>
          <p className={cn("text-sm text-muted-foreground", state === "overdue" && "font-medium text-destructive")}>
            {statusText(task)}
          </p>
        </div>
        <p className="shrink-0 font-score text-4xl leading-none font-bold tabular-nums">
          {task.points}
          <span className="ml-1 text-lg font-semibold text-muted-foreground">
            {task.points === 1 ? "pt" : "pts"}
          </span>
        </p>
      </div>

      <p className="mt-2 text-sm text-muted-foreground">
        {scheduleText(task.schedule)}
        {owner && ` · ${owner.id === myId ? "Te toca a ti" : `Le toca a ${owner.name}`}`}
      </p>

      {task.instructions && (
        <details className="mt-1 text-sm">
          <summary className="cursor-pointer py-1 text-primary">Cómo se hace</summary>
          <p className="py-1 break-words whitespace-pre-line">{task.instructions}</p>
        </details>
      )}

      {state !== "done" && (
        <div className="mt-3 flex gap-2">
          <Button
            onClick={onComplete} disabled={busy}
            className={cn("h-11 flex-1", steal && "bg-rival text-rival-foreground hover:bg-rival/85")}
            aria-label={`${steal ? "Robar" : "Hecha"}: ${task.name}`}
          >
            {steal ? <Hand /> : <Check />}
            {steal ? `Robar +${task.points}` : `Hecha +${task.points}`}
          </Button>
          {canClaim(task) && <ClaimButton task={task} busy={busy} onClaim={onClaim} />}
        </div>
      )}
    </li>
  )
}

/** Pide confirmación porque una actividad tomada no se puede soltar. */
function ClaimButton({ task, busy, onClaim }: Pick<Props, "task" | "busy" | "onClaim">) {
  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button
          variant="outline" disabled={busy} className="h-11 flex-1"
          aria-label={`Yo me encargo: ${task.name}`}
        >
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
          <AlertDialogAction onClick={onClaim}>Yo me encargo</AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
