// Textos y reglas de pantalla de una actividad. Son funciones puras (sin
// React ni red) para poder probarlas: ver tasks.test.ts.
import type { Person, Schedule, Task } from "./api"

const DAY_NAMES = ["dom", "lun", "mar", "mié", "jue", "vie", "sáb"]

const plural = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`

/** Tres o más días seguidos se resumen: [1,2,3,4,5] → "lun a vie". */
function daysText(days: number[]): string {
  const names = days.map((d) => DAY_NAMES[d])
  const consecutive = days.every((d, i) => i === 0 || d === (days[i - 1]! + 1) % 7)
  return days.length > 2 && consecutive ? `${names[0]} a ${names.at(-1)}` : names.join(", ")
}

export function scheduleText(s: Schedule): string {
  switch (s.kind) {
    case "interval":
      return s.every_days === 1 ? "Todos los días" : `Cada ${s.every_days} días`
    case "times_per_day":
      return `${plural(s.times_per_day ?? 1, "vez", "veces")} al día`
    case "windows":
      return (s.windows ?? [])
        .map((w) => `1 vez en ${daysText(w)}`)
        .join(" y ")
    case "on_demand":
      return "Cuando haga falta"
  }
}

export function statusText({ status, last_done }: Task, now = new Date()): string {
  switch (status.state) {
    case "overdue":
      return `${plural(-status.due_in, "día", "días")} de atraso`
    case "due":
      return status.needed > 1 ? `${status.count} de ${status.needed} hoy` : "Toca hoy"
    case "done":
      return last_done ? `Hecha por ${last_done.by} ${dayText(last_done.at, now)}` : "Hecha"
    case "upcoming":
      return status.due_in === 1 ? "Toca mañana" : `Toca en ${status.due_in} días`
    case "on_demand":
      return last_done ? `Última vez: ${dayText(last_done.at, now)}` : "Nunca se ha hecho"
  }
}

/** "hoy", "ayer" o "hace N días", por fecha de calendario y no por horas. */
export function dayText(iso: string, now = new Date()): string {
  const at = new Date(iso)
  const midnight = (d: Date) => Date.UTC(d.getFullYear(), d.getMonth(), d.getDate())
  const days = Math.round((midnight(now) - midnight(at)) / 86_400_000)
  if (days <= 0) return "hoy"
  return days === 1 ? "ayer" : `hace ${days} días`
}

export const pointsText = (n: number) => plural(n, "punto", "puntos")

/** Las que valen más se ven más grandes en la lista. */
export const isBig = (t: Task) => t.points >= 3

/** Las de más puntos primero. No cambia el orden entre las que valen igual. */
export const byPoints = (a: Task, b: Task) => b.points - a.points

/** Quién se hace cargo: la persona asignada o la que la tomó. */
export const responsible = (t: Task): Person | null => t.assigned_to ?? t.claimed_by

/** Hacerla sería "robarla": le toca a otra persona. */
export function isSteal(t: Task, myId: number): boolean {
  const r = responsible(t)
  return r !== null && r.id !== myId
}

/** Solo se toman las que nadie tiene y que no están hechas. */
export const canClaim = (t: Task) => responsible(t) === null && t.status.state !== "done"
