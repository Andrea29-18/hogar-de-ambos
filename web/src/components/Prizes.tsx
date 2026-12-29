import { useState, type FormEvent } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { api, type Scoreboard } from "@/lib/api"
import { monthName } from "@/lib/competition"
import { toastError } from "@/lib/toastError"

type Props = { board: Scoreboard; myId: number; onSaved: () => Promise<void> }

/** Lo que gana cada quien ese mes. Solo se puede cambiar el premio propio. */
export function Prizes({ board, myId, onSaved }: Props) {
  const mine = board.scores.find((s) => s.user.id === myId)?.prize ?? ""
  const others = board.scores.filter((s) => s.user.id !== myId)
  const month = monthName(board.month)

  return (
    <section>
      <h2 className="mb-3 font-score text-2xl leading-none font-semibold">Premios de {month}</h2>
      <div className="overflow-hidden rounded-xl">
        <MyPrize key={mine} prize={mine} month={board.month} label={`Tu premio de ${month}`} onSaved={onSaved} />
        {others.map((s) => (
          <div key={s.user.id} className="bg-rival p-4 text-rival-foreground">
            <p className="text-sm">Si gana {s.user.name}</p>
            <p className="font-score text-2xl leading-tight font-semibold break-words">
              {s.prize ?? "Todavía no elige"}
            </p>
          </div>
        ))}
      </div>
    </section>
  )
}

type MyPrizeProps = { prize: string; month: string; label: string; onSaved: () => Promise<void> }

function MyPrize({ prize, month, label, onSaved }: MyPrizeProps) {
  const [editing, setEditing] = useState(false)
  const [busy, setBusy] = useState(false)

  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (busy) return
    const value = String(new FormData(e.currentTarget).get("prize")).trim()
    setBusy(true)
    try {
      await api.setPrize(value, month)
      toast.success(value ? "Premio guardado" : "Premio quitado")
      await onSaved()
      setEditing(false)
    } catch (err) {
      toastError(err) // el formulario sigue abierto: no se pierde lo escrito
    }
    setBusy(false)
  }

  return (
    <div className="bg-me p-4 text-me-foreground">
      <p className="text-sm">Si ganas tú</p>
      {editing ? (
        <form onSubmit={save} className="mt-2 space-y-3">
          <Input
            name="prize" aria-label={label} defaultValue={prize} maxLength={200} autoFocus
            placeholder="Una cena donde yo elija" className="h-11 border-me-foreground/40 bg-card"
          />
          <div className="flex gap-2">
            <Button type="submit" className="h-11" aria-busy={busy}>Guardar premio</Button>
            <Button type="button" variant="ghost" className="h-11" onClick={() => setEditing(false)}>
              Cancelar
            </Button>
          </div>
        </form>
      ) : (
        <div className="flex items-center justify-between gap-4">
          <p className="min-w-0 font-score text-2xl leading-tight font-semibold break-words">
            {prize || "Elige qué quieres ganar"}
          </p>
          <Button className="h-11 shrink-0" onClick={() => setEditing(true)} aria-label={`${prize ? "Cambiar" : "Elegir"}: ${label}`}>
            {prize ? "Cambiar" : "Elegir"}
          </Button>
        </div>
      )}
    </div>
  )
}
