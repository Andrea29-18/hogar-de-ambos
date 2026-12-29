// Cliente de la API. Los tipos reflejan el JSON que responde internal/httpapi.

export type User = { id: number; name: string; email: string }
export type Person = { id: number; name: string }

export type Schedule = {
  kind: "interval" | "times_per_day" | "windows" | "on_demand"
  every_days?: number
  times_per_day?: number
  windows?: number[][] // 0 = domingo
}

export type TaskInput = {
  name: string
  instructions: string
  points: number
  schedule: Schedule
  assigned_to: number | null
}

export type TaskState = "overdue" | "due" | "done" | "upcoming" | "on_demand"

export type Task = {
  id: number
  name: string
  instructions: string
  points: number
  schedule: Schedule
  assigned_to: Person | null
  claimed_by: Person | null
  status: { state: TaskState; due_in: number; count: number; needed: number }
  last_done: { at: string; by: string } | null
}

/** show_scoreboard: null = el hogar todavía no lo decide. */
export type Household = { name: string; show_scoreboard: boolean | null; members: Person[] }

export type Score = {
  user: Person
  earned: number
  penalties: number
  total: number
  prize: string | null
  result: "won" | "lost" | "tied"
}

export type Scoreboard = { month: string; closed: boolean; scores: Score[] }

export type ProductStatus = "ok" | "low" | "out"
export type Spot = { id: number; name: string }

export type Product = {
  id: number
  name: string
  place_id: number | null
  spot_id: number | null
  where: string // "Refri › Puerta"
  status: ProductStatus
}

export type Place = {
  id: number
  name: string
  description: string
  enabled: boolean
  spots: Spot[]
  products: Product[]
}

export type Pantry = { places: Place[]; unplaced: Product[]; disabled_places: Place[] }

type PlaceInput = { name: string; description: string }
type ProductInput = { name: string; place_id: number | null; spot_id: number | null }

export type History = {
  year: number
  records: { user: Person; won: number; lost: number; tied: number; points: number }[]
  months: Scoreboard[] // cerrados, del más reciente al más antiguo
}

export class ApiError extends Error {
  status: number // 0 = no hubo conexión

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

let unauthorized = () => {}

/** Qué hacer cuando la API dice que ya no hay sesión, desde cualquier pantalla. */
export function onUnauthorized(handler: () => void) {
  unauthorized = handler
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  let res: Response
  try {
    res = await fetch(`/api${path}`, {
      method,
      headers: body === undefined ? undefined : { "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch {
    throw new ApiError(0, "sin conexión con el servidor")
  }
  if (!res.ok) {
    const data = await res.json().catch(() => null)
    // En el login un 401 significa "contraseña incorrecta", no sesión vencida.
    if (res.status === 401 && path !== "/login") unauthorized()
    throw new ApiError(res.status, data?.error ?? "algo salió mal")
  }
  return res.status === 204 ? (undefined as T) : res.json()
}

export const api = {
  me: () => request<User>("GET", "/me"),
  login: (email: string, password: string) =>
    request<User>("POST", "/login", { email, password }),
  changePassword: (current: string, next: string) =>
    request<void>("PUT", "/me/password", { current, new: next }),
  logout: () => request<void>("POST", "/logout"),
  household: () => request<Household>("GET", "/household"),
  setShowScoreboard: (enabled: boolean) =>
    request<Household>("PUT", "/household/scoreboard", { enabled }),
  tasks: () => request<Task[] | null>("GET", "/tasks").then((ts) => ts ?? []),
  /** month es "AAAA-MM"; sin él, el mes actual. */
  scoreboard: (month?: string) =>
    request<Scoreboard>("GET", month ? `/scoreboard?month=${month}` : "/scoreboard"),
  history: (year: number) => request<History>("GET", `/history?year=${year}`),
  setPrize: (description: string, month: string) =>
    request<Scoreboard>("PUT", "/me/prize", { description, month }),
  disabledTasks: () => request<Task[] | null>("GET", "/tasks?disabled=1").then((ts) => ts ?? []),
  createTask: (input: TaskInput) => request<Task>("POST", "/tasks", input),
  updateTask: (id: number, input: TaskInput) => request<Task>("PUT", `/tasks/${id}`, input),
  setTaskEnabled: (id: number, enabled: boolean) =>
    request<Task>("PUT", `/tasks/${id}/enabled`, { enabled }),
  complete: (id: number) =>
    request<{ completion_id: number; task: Task }>("POST", `/tasks/${id}/complete`),
  undo: (completionId: number) =>
    request<{ task: Task }>("DELETE", `/completions/${completionId}`),
  claim: (id: number) => request<Task>("POST", `/tasks/${id}/claim`),

  // Todo cambio en la despensa responde con la despensa completa.
  pantry: () => request<Pantry>("GET", "/pantry"),
  createProduct: (input: ProductInput & { status: ProductStatus }) =>
    request<Pantry>("POST", "/products", input),
  updateProduct: (id: number, input: ProductInput) => request<Pantry>("PUT", `/products/${id}`, input),
  setProductStatus: (id: number, status: ProductStatus) =>
    request<Pantry>("PUT", `/products/${id}/status`, { status }),
  deleteProduct: (id: number) => request<Pantry>("DELETE", `/products/${id}`),
  createPlace: (input: PlaceInput) => request<Pantry>("POST", "/places", input),
  updatePlace: (id: number, input: PlaceInput) => request<Pantry>("PUT", `/places/${id}`, input),
  setPlaceEnabled: (id: number, enabled: boolean) =>
    request<Pantry>("PUT", `/places/${id}/enabled`, { enabled }),
  createSpot: (placeId: number, name: string) =>
    request<Pantry>("POST", `/places/${placeId}/spots`, { name }),
  updateSpot: (id: number, name: string) => request<Pantry>("PUT", `/spots/${id}`, { name }),
  deleteSpot: (id: number) => request<Pantry>("DELETE", `/spots/${id}`),
}

/** Los mensajes de la API vienen en minúsculas; en pantalla empiezan con mayúscula. */
export function errorMessage(err: unknown): string {
  const msg = err instanceof ApiError ? err.message : "algo salió mal"
  return msg.charAt(0).toUpperCase() + msg.slice(1)
}
