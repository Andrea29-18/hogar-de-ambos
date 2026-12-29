// Reglas de pantalla de la despensa. Funciones puras: ver pantry.test.ts.
import type { Pantry, Product, ProductStatus } from "./api"

export const STATUS_TEXT: Record<ProductStatus, string> = {
  ok: "Hay",
  low: "Queda poco",
  out: "Se acabó",
}

/** Sin mayúsculas ni acentos, para que "azucar" encuentre "Azúcar". */
const fold = (s: string) => s.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase().trim()

export type Group = { id: number | null; name: string; description: string; products: Product[] }

/** Productos por lugar; al final, los que no tienen. */
export function groups(p: Pantry): Group[] {
  const placed: Group[] = p.places
  if (p.unplaced.length === 0) return placed
  return [...placed, { id: null, name: "Sin lugar", description: "", products: p.unplaced }]
}

/** Deja solo los productos que cumplen, y quita los lugares que quedan vacíos. */
export function filterGroups(gs: Group[], keep: (p: Product) => boolean): Group[] {
  return gs
    .map((g) => ({ ...g, products: g.products.filter(keep) }))
    .filter((g) => g.products.length > 0)
}

export const matches = (query: string) => (p: Product) => fold(p.name).includes(fold(query))

export const toBuy = (p: Product) => p.status !== "ok"

export function findProduct(p: Pantry, id: number): Product | undefined {
  return groups(p).flatMap((g) => g.products).find((x) => x.id === id)
}
