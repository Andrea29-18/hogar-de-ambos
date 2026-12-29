import { expect, it } from "vitest"

import type { Task } from "./api"
import { toDraft, toggleDay, toInput, validate } from "./taskForm"

const valid = { ...toDraft(), name: " Barrer " }

it("ida y vuelta: editar sin cambiar nada manda lo mismo", () => {
  const task = {
    id: 1, name: "Basura", instructions: "Separar", points: 4,
    schedule: { kind: "windows", windows: [[1, 2], [6, 0]] },
    assigned_to: { id: 2, name: "Beto" }, claimed_by: null,
    status: { state: "due", due_in: 0, count: 0, needed: 1 }, last_done: null,
  } satisfies Task
  expect(toInput(toDraft(task))).toEqual({
    name: "Basura", instructions: "Separar", points: 4,
    schedule: { kind: "windows", windows: [[1, 2], [6, 0]] }, assigned_to: 2,
  })
})

it("toInput solo manda los datos de la frecuencia elegida", () => {
  expect(toInput(valid)).toMatchObject({ name: "Barrer", schedule: { kind: "interval", every_days: 7 } })
  expect(toInput({ ...valid, kind: "on_demand" }).schedule).toEqual({ kind: "on_demand" })
})

it("validate", () => {
  expect(validate(valid)).toEqual({})
  expect(validate({ ...valid, name: "  " }).name).toBeTruthy()
  for (const everyDays of ["", "0", "366", "1.5", "-2"]) {
    expect(validate({ ...valid, everyDays }).schedule).toBeTruthy()
  }
  expect(validate({ ...valid, kind: "times_per_day", timesPerDay: "11" }).schedule).toBeTruthy()
  expect(validate({ ...valid, kind: "windows", windows: [[1], []] }).schedule).toBeTruthy()
  // Un dato inválido de una frecuencia que no se eligió no estorba.
  expect(validate({ ...valid, kind: "on_demand", everyDays: "" })).toEqual({})
})

it("toggleDay ordena de lunes a domingo", () => {
  expect(toggleDay([[6], [1]], 0, 0)).toEqual([[6, 0], [1]])
  expect(toggleDay([[6, 0]], 0, 6)).toEqual([[0]])
})
