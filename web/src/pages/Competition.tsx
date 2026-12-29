import { HistoryList } from "@/components/HistoryList"
import { LoadError } from "@/components/LoadError"
import { Prizes } from "@/components/Prizes"
import { api, type User } from "@/lib/api"
import { nextMonth } from "@/lib/competition"
import { useLoad } from "@/lib/useLoad"

async function loadBoards() {
  const current = await api.scoreboard()
  return { current, next: await api.scoreboard(nextMonth(current.month)) }
}

export function Competition({ user, showScore }: { user: User; showScore: boolean }) {
  const { data, error, reload } = useLoad(loadBoards)

  return (
    <main className="mx-auto max-w-xl space-y-10 px-4 pt-6 pb-28">
      <h1 className="mb-6 font-score text-3xl leading-none font-bold">Competencia</h1>
      {error && <LoadError message={error} onRetry={reload} />}
      {!data && !error && <p className="text-muted-foreground">Cargando…</p>}
      {data && (
        <>
          <Prizes board={data.current} myId={user.id} onSaved={reload} />
          <Prizes board={data.next} myId={user.id} onSaved={reload} />
          {showScore ? (
            <HistoryList currentYear={Number(data.current.month.slice(0, 4))} myId={user.id} />
          ) : (
            <p className="text-muted-foreground">
              El marcador está oculto, por eso no se ven los meses ganados. Pueden mostrarlo en{" "}
              <a href="#configuracion" className="text-primary underline underline-offset-4">Configuración</a>.
            </p>
          )}
        </>
      )}
    </main>
  )
}
