import { Crown } from "lucide-react"

import type { Score, Scoreboard } from "@/lib/api"
import { daysLeft, headline, myShare } from "@/lib/score"
import { cn } from "@/lib/utils"

/** Marcador del mes. Si se ve o no lo decide el hogar (Configuración). */
export function ScoreBoard({ board, myId }: { board: Scoreboard; myId: number }) {
  const me = board.scores.find((s) => s.user.id === myId)
  if (!me) return null
  const others = board.scores.filter((s) => s.user.id !== myId)
  const rival = others.length === 1 ? others[0] : undefined
  const days = daysLeft(board)

  return (
    <section aria-label="Marcador del mes">
      {rival ? <Duel me={me} rival={rival} /> : <Ranking scores={board.scores} myId={myId} />}
      <div className="mt-3 flex items-baseline justify-between gap-4">
        <p className="font-score text-2xl leading-tight font-semibold">
          {headline(board.scores, myId)}
        </p>
        <p className="shrink-0 text-sm text-muted-foreground">
          {days === 1 ? "Último día" : `Quedan ${days} días`}
        </p>
      </div>
      {me.prize && <p className="mt-1">Si ganas: {me.prize}</p>}
    </section>
  )
}

/** Dos lados que se disputan el espacio: quien tiene más puntos ocupa más. */
function Duel({ me, rival }: { me: Score; rival: Score }) {
  return (
    <div className="flex overflow-hidden rounded-xl">
      <Side score={me} name="Tú" width={myShare(me.total, rival.total)} className="bg-me text-me-foreground" />
      <Side score={rival} name={rival.user.name} right className="flex-1 bg-rival text-rival-foreground" />
    </div>
  )
}

type SideProps = { score: Score; name: string; right?: boolean; width?: number; className: string }

function Side({ score, name, right, width, className }: SideProps) {
  return (
    <div
      className={cn(
        "min-w-0 p-4 transition-[width] duration-700 motion-reduce:transition-none",
        right && "text-right",
        className,
      )}
      style={width === undefined ? undefined : { width: `${width}%` }}
    >
      <p className={cn("flex items-center gap-1.5 text-lg font-semibold", right && "flex-row-reverse")}>
        <span className="truncate">{name}</span>
        {score.result === "won" && <Crown className="size-5 shrink-0" aria-label="Va ganando" />}
      </p>
      {/* key: al cambiar el total se vuelve a montar y repite la animación */}
      <p
        key={score.total}
        className="mt-1 animate-in font-score text-8xl leading-[0.85] font-bold tabular-nums duration-500 zoom-in-75 motion-reduce:animate-none"
      >
        {score.total}
      </p>
      {score.penalties > 0 && <p className="mt-2 text-sm">−{score.penalties} por atrasos</p>}
    </div>
  )
}

/** Para hogares de una persona o de tres o más. */
function Ranking({ scores, myId }: { scores: Score[]; myId: number }) {
  return (
    <ol className="space-y-2">
      {scores.map((s) => (
        <li
          key={s.user.id}
          className={cn(
            "flex items-center justify-between gap-4 rounded-xl px-4 py-3",
            s.user.id === myId ? "bg-me text-me-foreground" : "bg-rival text-rival-foreground",
          )}
        >
          <span className="truncate text-lg font-semibold">{s.user.id === myId ? "Tú" : s.user.name}</span>
          <span className="font-score text-5xl leading-none font-bold tabular-nums">{s.total}</span>
        </li>
      ))}
    </ol>
  )
}
