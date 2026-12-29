// Reglas de pantalla del marcador. Funciones puras: ver score.test.ts.
import type { Score, Scoreboard, Task } from "./api"

const pts = (n: number) => `${n} ${n === 1 ? "punto" : "puntos"}`

/**
 * Qué parte del marcador (en %) es mía. Los totales pueden ser negativos por
 * las penalizaciones; a cada lado le queda espacio para su nombre y puntos.
 */
export function myShare(mine: number, theirs: number): number {
  const base = Math.min(mine, theirs, 0)
  const a = mine - base
  const b = theirs - base
  if (a + b === 0) return 50
  return Math.min(65, Math.max(35, (a / (a + b)) * 100))
}

/** Cómo va el mes para mí. Los marcadores llegan de mayor a menor. */
export function headline(scores: Score[], myId: number): string {
  const me = scores.find((s) => s.user.id === myId)
  const others = scores.filter((s) => s.user.id !== myId)
  const best = others[0]
  if (!me || !best) return ""
  const diff = me.total - best.total
  if (diff > 0) return `Vas ganando por ${pts(diff)}`
  if (diff < 0) return `${best.user.name} te lleva ${pts(-diff)}`
  return "Van empatados: el próximo punto decide"
}

/** Días que quedan del mes, contando hoy. month es "AAAA-MM". */
export function daysLeft(board: Pick<Scoreboard, "month">, now = new Date()): number {
  const [year = 0, month = 0] = board.month.split("-").map(Number)
  const next = Date.UTC(year, month, 1) // los meses de JS empiezan en 0: este es el siguiente
  const today = Date.UTC(now.getFullYear(), now.getMonth(), now.getDate())
  return Math.max(0, Math.round((next - today) / 86_400_000))
}

/** Puntos que todavía se pueden ganar con lo pendiente de hoy. */
export function pointsAtStake(tasks: Task[]): number {
  return tasks
    .filter((t) => t.status.state === "overdue" || t.status.state === "due")
    .reduce((sum, t) => sum + t.points * Math.max(1, t.status.needed - t.status.count), 0)
}
