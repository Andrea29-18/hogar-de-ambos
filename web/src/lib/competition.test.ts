import { expect, it } from "vitest"

import type { History, Score, Scoreboard } from "./api"
import { hasPreviousYear, monthName, monthResult, nextMonth } from "./competition"

const score = (id: number, name: string, total: number, result: Score["result"]): Score => ({
  user: { id, name }, earned: total, penalties: 0, total, prize: `premio de ${name}`, result,
})
const month = (m: string, scores: Score[] = []): Scoreboard => ({ month: m, closed: true, scores })

it("meses", () => {
  expect(monthName("2026-12")).toBe("diciembre")
  expect(monthName("2027-01")).toBe("enero") // sin correrse por la zona horaria
  expect(nextMonth("2026-12")).toBe("2027-01")
  expect(nextMonth("2026-03")).toBe("2026-04")
})

it("monthResult cuenta el mes desde mi lado", () => {
  const m = month("2026-11", [score(1, "Ana", 42, "won"), score(2, "Beto", 37, "lost")])
  expect(monthResult(m, 1)).toEqual({ owner: "me", text: "Ganaste 42 a 37", prize: "premio de Ana" })
  expect(monthResult(m, 2)).toEqual({ owner: "rival", text: "Ganó Ana 42 a 37", prize: "premio de Ana" })

  const tie = month("2026-11", [score(1, "Ana", 5, "tied"), score(2, "Beto", 5, "tied")])
  expect(monthResult(tie, 1)).toEqual({ owner: "tie", text: "Empate a 5", prize: null })

  const alone = month("2026-11", [score(1, "Ana", 1, "won")])
  expect(monthResult(alone, 1).text).toBe("Cerraste con 1 punto")
})

it("hasPreviousYear", () => {
  const h = (year: number, ...months: string[]): History => ({
    year, records: [], months: months.map((m) => month(m)),
  })
  expect(hasPreviousYear(h(2026, "2026-11", "2026-10"), 2026)).toBe(false) // el hogar empezó en octubre
  expect(hasPreviousYear(h(2026, "2026-02", "2026-01"), 2026)).toBe(true)
  expect(hasPreviousYear(h(2027), 2027)).toBe(true) // es enero: lo cerrado está en el año pasado
  expect(hasPreviousYear(h(2025), 2027)).toBe(false)
})
