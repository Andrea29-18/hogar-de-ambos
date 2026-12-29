import { useCallback, useEffect, useState } from "react"

import { NavBar } from "@/components/NavBar"
import { Button } from "@/components/ui/button"
import { api, ApiError, errorMessage, onUnauthorized, type Household, type User } from "@/lib/api"
import { Competition } from "@/pages/Competition"
import { Login } from "@/pages/Login"
import { Pantry } from "@/pages/Pantry"
import { Password } from "@/pages/Password"
import { PlaceForm, Places } from "@/pages/Places"
import { ProductForm } from "@/pages/ProductForm"
import { ScoreboardChoice } from "@/pages/ScoreboardChoice"
import { Settings } from "@/pages/Settings"
import { EditTask, NewTask } from "@/pages/TaskForm"
import { Today } from "@/pages/Today"

type Session =
  | { state: "loading" }
  | { state: "error"; message: string }
  | { state: "out" }
  | { state: "in"; user: User; household: Household }

/** La pantalla vive en el hash para que el botón "atrás" del celular funcione. */
function useHash() {
  const [hash, setHash] = useState(location.hash)
  useEffect(() => {
    const onChange = () => setHash(location.hash)
    window.addEventListener("hashchange", onChange)
    return () => window.removeEventListener("hashchange", onChange)
  }, [])
  return hash
}

export function App() {
  const hash = useHash()
  const [session, setSession] = useState<Session>({ state: "loading" })

  const check = useCallback(async () => {
    setSession({ state: "loading" })
    try {
      const [user, household] = await Promise.all([api.me(), api.household()])
      setSession({ state: "in", user, household })
    } catch (err) {
      // Del 401 (no hay sesión) se encarga onUnauthorized; lo demás no debe mandar al login.
      if (err instanceof ApiError && err.status === 401) return
      setSession({ state: "error", message: errorMessage(err) })
    }
  }, [])

  const signedOut = useCallback(() => {
    location.hash = ""
    setSession({ state: "out" })
  }, [])

  useEffect(() => {
    onUnauthorized(signedOut)
    void check()
  }, [check, signedOut])

  const setHousehold = useCallback(
    (household: Household) => setSession((s) => (s.state === "in" ? { ...s, household } : s)),
    [],
  )

  switch (session.state) {
    case "loading":
      return <p className="p-8 text-center text-muted-foreground">Cargando…</p>
    case "error":
      return (
        <main className="grid min-h-dvh place-content-center justify-items-center gap-4 p-6">
          <p role="alert">{session.message}</p>
          <Button onClick={check}>Reintentar</Button>
        </main>
      )
    case "out":
      return <Login onLogin={check} />
    case "in":
      if (session.household.show_scoreboard === null) return <ScoreboardChoice onChoose={setHousehold} />
      return (
        <Screen
          hash={hash} user={session.user} household={session.household}
          onHousehold={setHousehold} onSignedOut={signedOut}
        />
      )
  }
}

type ScreenProps = {
  hash: string
  user: User
  household: Household
  onHousehold: (h: Household) => void
  onSignedOut: () => void
}

/** Rutas: "#pagina" o "#pagina/id", donde id es un número o "nuevo". */
function Screen({ hash, user, household, onHousehold, onSignedOut }: ScreenProps) {
  const [page, param] = hash.slice(1).split("/")
  const id = /^\d+$/.test(param ?? "") ? Number(param) : undefined

  switch (page) {
    case "configuracion":
      return <Settings household={household} onChange={onHousehold} onSignedOut={onSignedOut} />
    case "contrasena":
      return <Password email={user.email} />
    case "actividad":
      return id ? <EditTask key={id} id={id} members={household.members} /> : <NewTask members={household.members} />
    case "producto":
      return <ProductForm key={param} id={id} />
    case "lugares":
      return <Places />
    case "lugar":
      return <PlaceForm key={param} id={id} />
    case "competencia":
      return (
        <>
          <Competition user={user} showScore={household.show_scoreboard === true} />
          <NavBar hash="#competencia" />
        </>
      )
    case "despensa":
    case "compras":
      return (
        <>
          <Pantry shopping={page === "compras"} />
          <NavBar hash="#despensa" />
        </>
      )
    default:
      return (
        <>
          <Today user={user} household={household} onHousehold={onHousehold} />
          <NavBar hash="" />
        </>
      )
  }
}
