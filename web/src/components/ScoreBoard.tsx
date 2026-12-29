import { Crown } from "lucide-react"
import { useEffect, useRef, useState, type Ref } from "react"

import type { Score, Scoreboard } from "@/lib/api"
import { daysLeft, headline, myShare } from "@/lib/score"
import { cn } from "@/lib/utils"

type Props = {
  board: Scoreboard
  myId: number
  /** Aquí se guarda el elemento con mis puntos que está a la vista: a él vuelan las fichas. */
  target: { current: Element | null }
}

/** Marcador del mes. Si se ve o no lo decide el hogar (Configuración). */
export function ScoreBoard({ board, myId, target }: Props) {
  const section = useRef<HTMLElement>(null)
  const mine = useRef<HTMLElement>(null)
  const mini = useRef<HTMLSpanElement>(null)
  const [visible, setVisible] = useState(true)

  useEffect(() => {
    if (!section.current) return
    const seen = new IntersectionObserver(([e]) => setVisible(e?.isIntersecting ?? true))
    seen.observe(section.current)
    return () => seen.disconnect()
  }, [])

  useEffect(() => {
    target.current = visible ? mine.current : mini.current
    return () => {
      target.current = null
    }
  }, [visible, target])

  const me = board.scores.find((s) => s.user.id === myId)
  if (!me) return null
  const others = board.scores.filter((s) => s.user.id !== myId)
  const rival = others.length === 1 ? others[0] : undefined
  const days = daysLeft(board)

  return (
    <section ref={section} aria-label="Marcador del mes">
      {!visible && <Mini me={me} rival={rival} mine={mini} />}
      {rival ? <Duel me={me} rival={rival} mine={mine} /> : <Ranking scores={board.scores} myId={myId} mine={mine} />}
      <div className="mt-3 flex items-baseline justify-between gap-4">
        <p className="font-score text-2xl leading-tight font-semibold">
          {headline(board.scores, myId)}
        </p>
        <p className="shrink-0 text-sm text-muted-foreground">
          {days === 1 ? "Último día" : `Quedan ${days} días`}
        </p>
      </div>
      {me.prize ? (
        <p className="mt-1">Si ganas: {me.prize}</p>
      ) : (
        <a href="#competencia" className="inline-flex min-h-11 items-center text-primary underline underline-offset-4">
          Elige qué quieres ganar
        </a>
      )}
    </section>
  )
}

/** Versión pequeña, fija arriba al bajar por la lista. Repite lo del marcador grande. */
function Mini({ me, rival, mine }: { me: Score; rival?: Score; mine: Ref<HTMLSpanElement> }) {
  return (
    <div className="fixed inset-x-0 top-0 z-40 flex font-score text-2xl leading-none font-bold shadow-md" aria-hidden>
      <p
        className="flex items-baseline justify-between bg-me px-4 py-2.5 text-me-foreground transition-[width] duration-700 motion-reduce:transition-none"
        style={{ width: rival ? `${myShare(me.total, rival.total)}%` : "100%" }}
      >
        <span>Tú</span>
        <span ref={mine} className="text-3xl leading-none tabular-nums">{me.total}</span>
      </p>
      {rival && (
        <p className="flex min-w-0 flex-1 items-baseline justify-between gap-3 bg-rival px-4 py-2.5 text-rival-foreground">
          <span className="text-3xl leading-none tabular-nums">{rival.total}</span>
          <span className="truncate">{rival.user.name}</span>
        </p>
      )}
    </div>
  )
}

/** Dos lados que se disputan el espacio: quien tiene más puntos ocupa más. */
function Duel({ me, rival, mine }: { me: Score; rival: Score; mine: Ref<HTMLElement> }) {
  return (
    <div className="flex overflow-hidden rounded-xl">
      <Side
        score={me} name="Tú" width={myShare(me.total, rival.total)} points={mine}
        className="bg-me text-me-foreground"
      />
      <Side score={rival} name={rival.user.name} right className="flex-1 bg-rival text-rival-foreground" />
    </div>
  )
}

type SideProps = {
  score: Score; name: string; right?: boolean; width?: number; className: string
  points?: Ref<HTMLElement>
}

function Side({ score, name, right, width, className, points }: SideProps) {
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
      <p className="mt-1 font-score text-8xl leading-[0.85] font-bold tabular-nums">
        {/* key: al cambiar el total se vuelve a montar y repite la animación */}
        <span ref={points} className="inline-block">
          <span
            key={score.total}
            className="inline-block animate-in duration-300 zoom-in-125 motion-reduce:animate-none"
          >
            {score.total}
          </span>
        </span>
      </p>
      {score.penalties > 0 && <p className="mt-2 text-sm">−{score.penalties} por atrasos</p>}
    </div>
  )
}

/** Para hogares de una persona o de tres o más. */
function Ranking({ scores, myId, mine }: { scores: Score[]; myId: number; mine: Ref<HTMLElement> }) {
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
          <span
            ref={s.user.id === myId ? mine : undefined}
            className="font-score text-5xl leading-none font-bold tabular-nums"
          >
            {s.total}
          </span>
        </li>
      ))}
    </ol>
  )
}
