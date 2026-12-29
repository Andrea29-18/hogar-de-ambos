import { useState, type FormEvent } from "react"
import { ChevronRight } from "lucide-react"
import { toast } from "sonner"

import { ConfirmButton } from "@/components/ConfirmButton"
import { LoadError } from "@/components/LoadError"
import { PageHeader } from "@/components/PageHeader"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { api, type Pantry, type Place, type Spot } from "@/lib/api"
import { useAction } from "@/lib/useAction"
import { useLoad } from "@/lib/useLoad"

export function Places() {
  const { data, error, reload, replace } = useLoad(api.pantry)
  const { run, busy } = useAction()
  return (
    <main className="mx-auto max-w-xl px-4 pt-4 pb-12">
      <PageHeader title="Lugares" back={{ href: "#despensa", label: "Despensa" }} />
      {error && <LoadError message={error} onRetry={reload} />}
      {!data && !error && <p className="text-muted-foreground">Cargando…</p>}
      {data && (
        <>
          {data.places.length === 0 && <p className="mb-4">No hay lugares. Agrega el primero.</p>}
          <ul className="divide-y overflow-hidden rounded-lg border bg-card">
            {data.places.map((p) => (
              <li key={p.id}>
                <a
                  href={`#lugar/${p.id}`} aria-label={`Editar: ${p.name}`}
                  className="flex min-h-14 items-center gap-3 px-4 py-2 outline-none focus-visible:bg-secondary active:bg-secondary"
                >
                  <span className="min-w-0 flex-1">
                    <span className="block font-semibold break-words">{p.name}</span>
                    {p.spots.length > 0 && (
                      <span className="block text-sm text-muted-foreground">{p.spots.map((s) => s.name).join(", ")}</span>
                    )}
                  </span>
                  <ChevronRight aria-hidden className="size-4 shrink-0 text-muted-foreground" />
                </a>
              </li>
            ))}
          </ul>
          <Button className="mt-4 h-12 w-full" asChild><a href="#lugar/nuevo">Nuevo lugar</a></Button>

          {data.disabled_places.length > 0 && (
            <section className="mt-10">
              <h2 className="mb-3 font-score text-2xl leading-none font-semibold">Lugares deshabilitados</h2>
              <ul className="divide-y overflow-hidden rounded-lg border bg-card">
                {data.disabled_places.map((p) => (
                  <li key={p.id} className="flex items-center justify-between gap-4 py-2 pr-2 pl-4">
                    <span className="min-w-0 font-semibold break-words">{p.name}</span>
                    <Button
                      variant="outline" className="h-11" aria-busy={busy} aria-label={`Reactivar: ${p.name}`}
                      onClick={() => run(async () => replace(await api.setPlaceEnabled(p.id, true)))}
                    >
                      Reactivar
                    </Button>
                  </li>
                ))}
              </ul>
            </section>
          )}
        </>
      )}
    </main>
  )
}

/** Sin id es un lugar nuevo. */
export function PlaceForm({ id }: { id?: number }) {
  const { data, error, reload, replace } = useLoad(api.pantry)
  const place = data?.places.find((p) => p.id === id)
  return (
    <main className="mx-auto max-w-xl px-4 pt-4 pb-12">
      <PageHeader title={id === undefined ? "Nuevo lugar" : "Editar lugar"} back={{ href: "#lugares", label: "Lugares" }} />
      {id === undefined && <PlaceFields />}
      {id !== undefined && (
        <>
          {error && <LoadError message={error} onRetry={reload} />}
          {!data && !error && <p className="text-muted-foreground">Cargando…</p>}
          {data && !place && <p>Este lugar ya no está activo.</p>}
          {place && (
            <>
              <PlaceFields place={place} />
              <Spots place={place} onChange={replace} />
              <DisablePlace place={place} />
            </>
          )}
        </>
      )}
    </main>
  )
}

function PlaceFields({ place }: { place?: Place }) {
  const [missingName, setMissingName] = useState(false)
  const { run, busy } = useAction()

  function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = new FormData(e.currentTarget)
    const input = { name: String(form.get("name")).trim(), description: String(form.get("description")).trim() }
    if (input.name === "") {
      setMissingName(true)
      document.getElementById("name")?.focus()
      return
    }
    void run(async () => {
      if (place) await api.updatePlace(place.id, input)
      else await api.createPlace(input)
      toast.success(place ? "Lugar guardado" : "Lugar agregado")
      location.replace("#lugares")
    })
  }

  return (
    <form onSubmit={save} noValidate className="space-y-6">
      <div className="space-y-2">
        <Label htmlFor="name" className="text-base font-semibold">Nombre</Label>
        <Input
          id="name" name="name" defaultValue={place?.name} maxLength={40} placeholder="Alacena" className="h-11 bg-card"
          aria-invalid={missingName} aria-describedby={missingName ? "name-error" : undefined}
          onChange={() => setMissingName(false)}
        />
        {missingName && <p id="name-error" role="alert" className="text-sm text-destructive">Escribe el nombre del lugar.</p>}
      </div>
      <div className="space-y-2">
        <Label htmlFor="description" className="text-base font-semibold">Descripción (opcional)</Label>
        <Input
          id="description" name="description" defaultValue={place?.description} maxLength={200}
          placeholder="Junto a la estufa" className="h-11 bg-card"
        />
      </div>
      <Button type="submit" className="h-12 w-full" aria-busy={busy}>{place ? "Guardar cambios" : "Agregar lugar"}</Button>
    </form>
  )
}

type SpotsProps = { place: Place; onChange: (p: Pantry) => void }

function Spots({ place, onChange }: SpotsProps) {
  const { run, busy } = useAction()

  function add(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = e.currentTarget
    const name = String(new FormData(form).get("spot")).trim()
    if (name === "") return
    void run(async () => {
      onChange(await api.createSpot(place.id, name))
      form.reset()
    })
  }

  return (
    <section className="mt-10">
      <h2 className="mb-1 font-score text-2xl leading-none font-semibold">Ubicaciones</h2>
      <p className="mb-3 text-sm text-muted-foreground">Las partes de este lugar, como “Puerta” o “Repisa de arriba”.</p>
      {place.spots.length > 0 && (
        <ul className="mb-3 divide-y overflow-hidden rounded-lg border bg-card">
          {place.spots.map((s) => <SpotRow key={`${s.id}-${s.name}`} spot={s} onChange={onChange} />)}
        </ul>
      )}
      <form onSubmit={add} className="flex gap-2">
        <Input name="spot" maxLength={40} aria-label="Nueva ubicación" placeholder="Nueva ubicación" className="h-11 bg-card" />
        <Button type="submit" variant="outline" className="h-11" aria-busy={busy}>Agregar</Button>
      </form>
    </section>
  )
}

function SpotRow({ spot, onChange }: { spot: Spot; onChange: (p: Pantry) => void }) {
  const [name, setName] = useState(spot.name)
  const { run, busy } = useAction()
  const changed = name.trim() !== "" && name.trim() !== spot.name

  function rename(e: FormEvent) {
    e.preventDefault()
    if (changed) void run(async () => onChange(await api.updateSpot(spot.id, name.trim())))
  }

  return (
    <li>
      <form onSubmit={rename} className="flex items-center gap-2 p-2">
        <Input
          value={name} maxLength={40} aria-label={`Nombre de ${spot.name}`} onChange={(e) => setName(e.target.value)}
          className="h-11 border-transparent shadow-none"
        />
        {changed ? (
          <Button type="submit" className="h-11" aria-busy={busy}>Guardar</Button>
        ) : (
          <ConfirmButton
            action="Borrar" title={`¿Borrar “${spot.name}”?`} busy={busy} aria-label={`Borrar: ${spot.name}`}
            onConfirm={() => run(async () => onChange(await api.deleteSpot(spot.id)))}
          >
            Sus productos no se borran: se quedan en el lugar, sin ubicación.
          </ConfirmButton>
        )}
      </form>
    </li>
  )
}

function DisablePlace({ place }: { place: Place }) {
  const { run, busy } = useAction()
  return (
    <ConfirmButton
      action="Deshabilitar lugar" title={`¿Deshabilitar “${place.name}”?`} busy={busy} className="mt-10 h-12 w-full"
      onConfirm={() =>
        run(async () => {
          await api.setPlaceEnabled(place.id, false)
          toast.success("Lugar deshabilitado")
          location.replace("#lugares")
        })
      }
    >
      Sus productos pasan a “Sin lugar” y regresan si lo reactivan.
    </ConfirmButton>
  )
}
