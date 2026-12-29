import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import type { Schedule } from "@/lib/api"
import { MAX_WINDOWS, toggleDay, type Draft } from "@/lib/taskForm"
import { cn } from "@/lib/utils"

const KINDS: { kind: Schedule["kind"]; label: string }[] = [
  { kind: "interval", label: "Cada cierto número de días" },
  { kind: "times_per_day", label: "Todos los días, una o más veces" },
  { kind: "windows", label: "Ciertos días de la semana" },
  { kind: "on_demand", label: "Cuando haga falta" },
]

const DAYS = [
  [1, "lun", "lunes"], [2, "mar", "martes"], [3, "mié", "miércoles"], [4, "jue", "jueves"],
  [5, "vie", "viernes"], [6, "sáb", "sábado"], [0, "dom", "domingo"],
] as const

type Props = { draft: Draft; error?: string; onChange: (changes: Partial<Draft>) => void }

/** Elige cada cuándo toca. Cada opción muestra solo los datos que necesita. */
export function ScheduleField({ draft, error, onChange }: Props) {
  const invalid = { "aria-invalid": !!error, "aria-describedby": error ? "schedule-error" : undefined }
  return (
    <fieldset>
      <legend className="mb-2 font-semibold">¿Cada cuándo toca?</legend>
      <div className="divide-y overflow-hidden rounded-lg border bg-card">
        {KINDS.map(({ kind, label }) => (
          <div key={kind}>
            <label className="flex min-h-12 cursor-pointer items-center gap-3 px-4 has-[:focus-visible]:bg-secondary">
              <input
                type="radio" name="kind" value={kind} checked={draft.kind === kind}
                onChange={() => onChange({ kind })} className="size-5 accent-primary"
              />
              {label}
            </label>
            {draft.kind === kind && kind === "interval" && (
              <label className="flex items-center gap-3 px-4 pb-4 pl-12">
                Cada
                <Input
                  className="h-11 w-20" inputMode="numeric" value={draft.everyDays} {...invalid}
                  onChange={(e) => onChange({ everyDays: e.target.value })}
                />
                días
              </label>
            )}
            {draft.kind === kind && kind === "times_per_day" && (
              <label className="flex items-center gap-3 px-4 pb-4 pl-12">
                <Input
                  className="h-11 w-20" inputMode="numeric" value={draft.timesPerDay} {...invalid}
                  onChange={(e) => onChange({ timesPerDay: e.target.value })}
                />
                veces al día
              </label>
            )}
            {draft.kind === kind && kind === "windows" && (
              <Windows windows={draft.windows} onChange={(windows) => onChange({ windows })} />
            )}
          </div>
        ))}
      </div>
      {error && <p id="schedule-error" role="alert" className="mt-2 text-sm text-destructive">{error}</p>}
    </fieldset>
  )
}

/** Cada grupo es "una vez en cualquiera de estos días". Un día va en un solo grupo. */
function Windows({ windows, onChange }: { windows: number[][]; onChange: (w: number[][]) => void }) {
  const used = windows.flat()
  return (
    <div className="space-y-4 px-3 pb-4">
      {windows.map((days, i) => (
        <div key={i} role="group" aria-label={`Grupo ${i + 1}`}>
          <div className="mb-2 flex min-h-11 items-center justify-between gap-2">
            <p className="text-sm text-muted-foreground">
              {i === 0 ? "Una vez, en cualquiera de estos días:" : "Y otra vez, en cualquiera de estos:"}
            </p>
            {windows.length > 1 && (
              <Button
                type="button" variant="ghost" className="h-11" aria-label={`Quitar grupo ${i + 1}`}
                onClick={() => onChange(windows.filter((_, j) => j !== i))}
              >
                Quitar
              </Button>
            )}
          </div>
          <div className="flex gap-1">
            {DAYS.map(([day, short, long]) => {
              const on = days.includes(day)
              return (
                <button
                  key={day} type="button" aria-pressed={on} aria-label={long} disabled={!on && used.includes(day)}
                  onClick={() => onChange(toggleDay(windows, i, day))}
                  className={cn(
                    "h-11 min-w-0 flex-1 rounded-md border text-sm outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50 active:brightness-90 disabled:opacity-35",
                    on && "border-primary bg-primary font-semibold text-primary-foreground",
                  )}
                >
                  {short}
                </button>
              )
            })}
          </div>
        </div>
      ))}
      {windows.length < MAX_WINDOWS && used.length < 7 && (
        <Button type="button" variant="outline" className="h-11" onClick={() => onChange([...windows, []])}>
          Agregar otra vez en la semana
        </Button>
      )}
    </div>
  )
}
