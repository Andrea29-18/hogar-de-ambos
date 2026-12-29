import { expect, it } from "vitest"

import type { Score, Task } from "./api"
import { daysLeft, headline, myShare, pointsAtStake } from "./score"

const score = (id: number, name: string, total: number): Score => ({
  user: { id, name }, earned: total, penalties: 0, total, prize: null, result: "tied",
})

it.each([
  [0, 0, 50],
  [6, 4, 60],
  [10, 0, 65], // la otra persona conserva su espacio
  [-5, -5, 50],
  [-5, 0, 35],
])("myShare(%i, %i) = %i", (a, b, share) => {
  expect(myShare(a, b)).toBe(share)
})

it("headline dice cómo va el mes para mí", () => {
  const scores = [score(1, "Ana", 7), score(2, "Beto", 6)]
  expect(headline(scores, 1)).toBe("Vas ganando por 1 punto")
  expect(headline(scores, 2)).toBe("Ana te lleva 1 punto")
  expect(headline([score(1, "Ana", 3), score(2, "Beto", 3)], 1)).toContain("empatados")
  expect(headline([score(1, "Ana", 3)], 1)).toBe("")
})

it("daysLeft cuenta hoy", () => {
  expect(daysLeft({ month: "2026-12" }, new Date(2026, 11, 29, 23))).toBe(3)
  expect(daysLeft({ month: "2026-12" }, new Date(2026, 11, 31))).toBe(1)
  expect(daysLeft({ month: "2026-12" }, new Date(2027, 0, 1))).toBe(0)
})

it("pointsAtStake suma lo pendiente, con las veces que faltan", () => {
  const t = (state: string, points: number, count: number, needed: number) =>
    ({ points, status: { state, due_in: 0, count, needed } }) as Task
  expect(pointsAtStake([t("due", 2, 0, 2), t("overdue", 3, 0, 1), t("done", 9, 1, 1)])).toBe(7)
})
