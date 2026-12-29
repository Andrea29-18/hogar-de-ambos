import { describe, expect, it } from "vitest"

import type { Task } from "./api"
import { byPoints, canClaim, dayText, isSteal, scheduleText, statusText } from "./tasks"

const ana = { id: 1, name: "Ana" }
const now = new Date(2026, 11, 29, 8, 0)

function task(over: Partial<Task> = {}): Task {
  return {
    id: 1,
    name: "Barrer",
    instructions: "",
    points: 2,
    schedule: { kind: "interval", every_days: 3 },
    assigned_to: null,
    claimed_by: null,
    status: { state: "due", due_in: 0, count: 0, needed: 1 },
    last_done: null,
    ...over,
  }
}

describe("scheduleText", () => {
  it.each([
    [{ kind: "interval", every_days: 1 }, "Todos los días"],
    [{ kind: "interval", every_days: 3 }, "Cada 3 días"],
    [{ kind: "times_per_day", times_per_day: 1 }, "1 vez al día"],
    [{ kind: "times_per_day", times_per_day: 2 }, "2 veces al día"],
    [{ kind: "windows", windows: [[6, 0]] }, "1 vez en sáb, dom"],
    [{ kind: "windows", windows: [[1, 2, 3, 4, 5], [6, 0]] }, "1 vez en lun a vie y 1 vez en sáb, dom"],
    [{ kind: "windows", windows: [[1, 3, 5]] }, "1 vez en lun, mié, vie"],
    [{ kind: "on_demand" }, "Cuando haga falta"],
  ] as const)("%o → %s", (s, text) => {
    expect(scheduleText(s as unknown as Task["schedule"])).toBe(text)
  })
})

describe("statusText", () => {
  it.each([
    [{ state: "overdue", due_in: -1, count: 0, needed: 1 }, "1 día de atraso"],
    [{ state: "overdue", due_in: -4, count: 0, needed: 1 }, "4 días de atraso"],
    [{ state: "due", due_in: 0, count: 0, needed: 1 }, "Toca hoy"],
    [{ state: "due", due_in: 0, count: 1, needed: 2 }, "1 de 2 hoy"],
    [{ state: "upcoming", due_in: 1, count: 0, needed: 1 }, "Toca mañana"],
    [{ state: "upcoming", due_in: 5, count: 0, needed: 1 }, "Toca en 5 días"],
  ] as const)("%o → %s", (status, text) => {
    expect(statusText(task({ status }), now)).toBe(text)
  })

  it("dice quién la hizo", () => {
    const t = task({
      status: { state: "done", due_in: 3, count: 1, needed: 1 },
      last_done: { at: new Date(2026, 11, 29, 7).toISOString(), by: "Ana" },
    })
    expect(statusText(t, now)).toBe("Hecha por Ana hoy")
  })
})

it("dayText cuenta días de calendario, no periodos de 24 horas", () => {
  expect(dayText(new Date(2026, 11, 28, 23, 59).toISOString(), now)).toBe("ayer")
  expect(dayText(new Date(2026, 11, 26, 12).toISOString(), now)).toBe("hace 3 días")
})

it("robar es hacer lo que le toca a otra persona", () => {
  expect(isSteal(task({ assigned_to: ana }), 2)).toBe(true)
  expect(isSteal(task({ claimed_by: ana }), 2)).toBe(true)
  expect(isSteal(task({ assigned_to: ana }), 1)).toBe(false)
  expect(isSteal(task(), 2)).toBe(false)
})

it("byPoints pone primero las que valen más", () => {
  const ts = [task({ id: 1, points: 1 }), task({ id: 2, points: 4 }), task({ id: 3, points: 1 })]
  expect(ts.sort(byPoints).map((t) => t.id)).toEqual([2, 1, 3])
})

it("solo se toman las libres y sin hacer", () => {
  expect(canClaim(task())).toBe(true)
  expect(canClaim(task({ assigned_to: ana }))).toBe(false)
  expect(canClaim(task({ claimed_by: ana }))).toBe(false)
  expect(canClaim(task({ status: { state: "done", due_in: 3, count: 1, needed: 1 } }))).toBe(false)
})
