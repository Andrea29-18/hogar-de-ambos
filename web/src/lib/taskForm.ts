// Borrador del formulario de una actividad. Funciones puras: ver taskForm.test.ts.
import type { Schedule, Task, TaskInput } from "./api"

export type Draft = {
  name: string
  instructions: string
  points: number
  kind: Schedule["kind"]
  everyDays: string // texto: mientras se escribe puede estar vacío
  timesPerDay: string
  windows: number[][]
  assignedTo: number | null
}

export type DraftErrors = { name?: string; schedule?: string }

export const MAX_WINDOWS = 7

export function toDraft(t?: Task): Draft {
  return {
    name: t?.name ?? "",
    instructions: t?.instructions ?? "",
    points: t?.points ?? 1,
    kind: t?.schedule.kind ?? "interval",
    everyDays: String(t?.schedule.every_days ?? 7),
    timesPerDay: String(t?.schedule.times_per_day ?? 2),
    windows: t?.schedule.windows ?? [[]],
    assignedTo: t?.assigned_to?.id ?? null,
  }
}

const inRange = (text: string, max: number) => /^\d+$/.test(text.trim()) && +text >= 1 && +text <= max

/** Las mismas reglas que la API, para avisar junto al campo. */
export function validate(d: Draft): DraftErrors {
  const errors: DraftErrors = {}
  if (d.name.trim() === "") errors.name = "Escribe el nombre de la actividad."
  if (d.kind === "interval" && !inRange(d.everyDays, 365)) {
    errors.schedule = "Escribe cada cuántos días, de 1 a 365."
  }
  if (d.kind === "times_per_day" && !inRange(d.timesPerDay, 10)) {
    errors.schedule = "Escribe cuántas veces al día, de 1 a 10."
  }
  if (d.kind === "windows" && d.windows.some((w) => w.length === 0)) {
    errors.schedule = "Elige al menos un día en cada grupo."
  }
  return errors
}

/** Solo manda los datos del tipo de frecuencia elegido. */
export function toInput(d: Draft): TaskInput {
  const schedule: Schedule = { kind: d.kind }
  if (d.kind === "interval") schedule.every_days = Number(d.everyDays)
  if (d.kind === "times_per_day") schedule.times_per_day = Number(d.timesPerDay)
  if (d.kind === "windows") schedule.windows = d.windows
  return {
    name: d.name.trim(),
    instructions: d.instructions.trim(),
    points: d.points,
    schedule,
    assigned_to: d.assignedTo,
  }
}

const mondayFirst = (d: number) => (d + 6) % 7

/** Pone o quita un día en un grupo, en orden de lunes a domingo. */
export function toggleDay(windows: number[][], group: number, day: number): number[][] {
  return windows.map((w, i) => {
    if (i !== group) return w
    const days = w.includes(day) ? w.filter((d) => d !== day) : [...w, day]
    return days.sort((a, b) => mondayFirst(a) - mondayFirst(b))
  })
}
