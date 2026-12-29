// Reglas de pantalla de la competencia. Funciones puras: ver competition.test.ts.
import type { History, Scoreboard } from "./api"
import { pointsText } from "./tasks"

const toDate = (month: string) => new Date(`${month}-01T00:00:00Z`)

/** "2026-12" → "diciembre" */
export const monthName = (month: string) =>
  toDate(month).toLocaleDateString("es-MX", { month: "long", timeZone: "UTC" })

/** "2026-12" → "2027-01" */
export function nextMonth(month: string): string {
  const d = toDate(month)
  d.setUTCMonth(d.getUTCMonth() + 1)
  return d.toISOString().slice(0, 7)
}

export type MonthResult = { owner: "me" | "rival" | "tie"; text: string; prize: string | null }

/** Cómo terminó un mes, contado desde mi lado. */
export function monthResult({ scores }: Scoreboard, myId: number): MonthResult {
  const me = scores.find((s) => s.user.id === myId)
  const others = scores.filter((s) => s.user.id !== myId)
  const winner = scores.find((s) => s.result === "won")
  if (winner && winner === me) {
    const text = others[0]
      ? `Ganaste ${me.total} a ${others[0].total}`
      : `Cerraste con ${pointsText(me.total)}`
    return { owner: "me", text, prize: me.prize }
  }
  if (winner) {
    const text = `Ganó ${winner.user.name} ${winner.total}${me ? ` a ${me.total}` : ""}`
    return { owner: "rival", text, prize: winner.prize }
  }
  return { owner: "tie", text: `Empate a ${scores[0]?.total ?? 0}`, prize: null }
}

/** ¿Tiene caso ofrecer el año anterior? Solo si este llega hasta enero o apenas empieza. */
export function hasPreviousYear(h: History, currentYear: number): boolean {
  if (h.months.length === 0) return h.year === currentYear
  return h.months.at(-1)?.month === `${h.year}-01`
}
