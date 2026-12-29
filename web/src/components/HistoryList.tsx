import { useCallback, useState } from "react"
import { ChevronLeft, ChevronRight } from "lucide-react"

import { LoadError } from "@/components/LoadError"
import { Button } from "@/components/ui/button"
import { api } from "@/lib/api"
import { hasPreviousYear, monthName, monthResult } from "@/lib/competition"
import { useLoad } from "@/lib/useLoad"
import { cn } from "@/lib/utils"

type Props = { currentYear: number; myId: number }

/** Meses cerrados de un año. Cada mes es una ficha del color de quien lo ganó. */
export function HistoryList({ currentYear, myId }: Props) {
  const [year, setYear] = useState(currentYear)
  const { data, error, reload } = useLoad(useCallback(() => api.history(year), [year]))
  const history = data?.year === year ? data : null // mientras llega el otro año, no mostrar este
  const records = history?.records.toSorted((a, b) => Number(b.user.id === myId) - Number(a.user.id === myId))
  const ties = records?.find((r) => r.user.id === myId)?.tied ?? 0

  return (
    <section>
      <div className="mb-3 flex items-center justify-between">
        <h2 className="font-score text-2xl leading-none font-semibold">Meses ganados en {year}</h2>
        <div className="-mr-2 flex">
          {(year < currentYear || (history && hasPreviousYear(history, currentYear))) && (
            <Button
              variant="ghost" className="size-11" aria-label={`Ver ${year - 1}`}
              disabled={!history || !hasPreviousYear(history, currentYear)} onClick={() => setYear(year - 1)}
            >
              <ChevronLeft />
            </Button>
          )}
          {year < currentYear && (
            <Button variant="ghost" className="size-11" aria-label={`Ver ${year + 1}`} onClick={() => setYear(year + 1)}>
              <ChevronRight />
            </Button>
          )}
        </div>
      </div>

      {error && <LoadError message={error} onRetry={reload} />}
      {!history && !error && <p className="text-muted-foreground">Cargando…</p>}
      {history?.months.length === 0 && (
        <p className="text-muted-foreground">
          {year === currentYear
            ? "Todavía no termina ningún mes. Aquí verán quién ganó cada uno."
            : "No hay meses en este año."}
        </p>
      )}

      {history && history.months.length > 0 && (
        <>
          <p className="mb-3 text-lg">
            {records?.map((r) => `${r.user.id === myId ? "Tú" : r.user.name} ${r.won}`).join(", ")}
            {ties > 0 && `, ${ties} ${ties === 1 ? "empate" : "empates"}`}
          </p>
          <ul className="divide-y overflow-hidden rounded-lg border bg-card">
            {history.months.map((m) => {
              const { owner, text, prize } = monthResult(m, myId)
              return (
                <li key={m.month} className="flex items-center gap-3 p-2 pr-4">
                  <span
                    className={cn(
                      "grid size-14 shrink-0 place-content-center rounded-md font-score text-2xl leading-none font-bold",
                      owner === "me" && "bg-me text-me-foreground",
                      owner === "rival" && "bg-rival text-rival-foreground",
                      owner === "tie" && "bg-free text-free-foreground",
                    )}
                  >
                    <span aria-hidden>{monthName(m.month).slice(0, 3)}</span>
                    <span className="sr-only">{monthName(m.month)}</span>
                  </span>
                  <span className="min-w-0">
                    <span className="block font-semibold">{text}</span>
                    {prize && <span className="block text-sm break-words text-muted-foreground">{prize}</span>}
                  </span>
                </li>
              )
            })}
          </ul>
        </>
      )}
    </section>
  )
}
