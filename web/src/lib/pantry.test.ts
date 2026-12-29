import { expect, it } from "vitest"

import type { Pantry, Product } from "./api"
import { filterGroups, findProduct, groups, matches, toBuy } from "./pantry"

const product = (id: number, name: string, status: Product["status"] = "ok"): Product => ({
  id, name, status, place_id: null, spot_id: null, where: "",
})
const place = (id: number, name: string, products: Product[]) => ({
  id, name, description: "", enabled: true, spots: [], products,
})
const pantry: Pantry = {
  places: [place(1, "Alacena", [product(1, "Azúcar", "low"), product(2, "Arroz")]), place(2, "Refri", [])],
  unplaced: [product(3, "Pilas", "out")],
  disabled_places: [],
}

it("groups pone al final los que no tienen lugar", () => {
  expect(groups(pantry).map((g) => g.name)).toEqual(["Alacena", "Refri", "Sin lugar"])
  expect(groups({ ...pantry, unplaced: [] }).map((g) => g.name)).toEqual(["Alacena", "Refri"])
})

it("busca sin acentos ni mayúsculas y quita lugares vacíos", () => {
  const found = filterGroups(groups(pantry), matches(" AZUCAR"))
  expect(found.map((g) => [g.name, g.products.map((p) => p.name)])).toEqual([["Alacena", ["Azúcar"]]])
  expect(filterGroups(groups(pantry), matches("jabón"))).toEqual([])
})

it("por comprar: lo que queda poco o se acabó", () => {
  expect(filterGroups(groups(pantry), toBuy).flatMap((g) => g.products.map((p) => p.name))).toEqual(["Azúcar", "Pilas"])
})

it("findProduct también busca entre los que no tienen lugar", () => {
  expect(findProduct(pantry, 3)?.name).toBe("Pilas")
  expect(findProduct(pantry, 9)).toBeUndefined()
})
