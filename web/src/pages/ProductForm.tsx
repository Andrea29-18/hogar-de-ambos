import { useState, type FormEvent } from "react"
import { toast } from "sonner"

import { ConfirmButton } from "@/components/ConfirmButton"
import { LoadError } from "@/components/LoadError"
import { PageHeader } from "@/components/PageHeader"
import { SelectField } from "@/components/SelectField"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { api, type Pantry, type Product, type ProductStatus } from "@/lib/api"
import { findProduct, STATUS_TEXT } from "@/lib/pantry"
import { useAction } from "@/lib/useAction"
import { useLoad } from "@/lib/useLoad"

/** Sin id es un producto nuevo. */
export function ProductForm({ id }: { id?: number }) {
  const { data, error, reload } = useLoad(api.pantry)
  const product = data && id !== undefined ? findProduct(data, id) : undefined
  return (
    <main className="mx-auto max-w-xl px-4 pt-4 pb-12">
      <PageHeader
        title={id === undefined ? "Nuevo producto" : "Editar producto"}
        back={{ href: "#despensa", label: "Despensa" }}
      />
      {error && <LoadError message={error} onRetry={reload} />}
      {!data && !error && <p className="text-muted-foreground">Cargando…</p>}
      {data && id !== undefined && !product && <p>Este producto ya no existe.</p>}
      {data && (id === undefined || product) && <Form pantry={data} product={product} />}
    </main>
  )
}

function Form({ pantry, product }: { pantry: Pantry; product?: Product }) {
  const active = pantry.places.find((p) => p.id === product?.place_id)
  const [name, setName] = useState(product?.name ?? "")
  const [placeId, setPlaceId] = useState(active?.id ?? null)
  const [spotId, setSpotId] = useState(active ? (product?.spot_id ?? null) : null)
  const [status, setStatus] = useState<ProductStatus>("ok")
  const [missingName, setMissingName] = useState(false)
  const { run, busy } = useAction()
  const spots = pantry.places.find((p) => p.id === placeId)?.spots ?? []
  const toId = (value: string) => (value === "" ? null : Number(value))

  function finish(message: string) {
    toast.success(message)
    location.replace("#despensa")
  }

  function save(e: FormEvent) {
    e.preventDefault()
    if (name.trim() === "") {
      setMissingName(true)
      document.getElementById("name")?.focus()
      return
    }
    const input = { name: name.trim(), place_id: placeId, spot_id: spotId }
    void run(async () => {
      if (product) await api.updateProduct(product.id, input)
      else await api.createProduct({ ...input, status })
      finish(product ? "Producto guardado" : "Producto agregado")
    })
  }

  return (
    <form onSubmit={save} noValidate className="space-y-6">
      <div className="space-y-2">
        <Label htmlFor="name" className="text-base font-semibold">Nombre</Label>
        <Input
          id="name" value={name} maxLength={60} placeholder="Arroz" className="h-11 bg-card"
          aria-invalid={missingName} aria-describedby={missingName ? "name-error" : undefined}
          onChange={(e) => { setName(e.target.value); setMissingName(false) }}
        />
        {missingName && <p id="name-error" role="alert" className="text-sm text-destructive">Escribe el nombre del producto.</p>}
      </div>

      <div className="space-y-2">
        <Label htmlFor="place" className="text-base font-semibold">¿Dónde se guarda?</Label>
        {product?.place_id && !active && (
          <p className="text-sm text-muted-foreground">Estaba en {product.where}. Elige otro lugar.</p>
        )}
        <SelectField
          id="place" value={placeId ?? ""}
          onChange={(e) => { setPlaceId(toId(e.target.value)); setSpotId(null) }}
        >
          <option value="">Sin lugar</option>
          {pantry.places.map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
        </SelectField>
      </div>

      {spots.length > 0 && (
        <div className="space-y-2">
          <Label htmlFor="spot" className="text-base font-semibold">¿En qué parte?</Label>
          <SelectField id="spot" value={spotId ?? ""} onChange={(e) => setSpotId(toId(e.target.value))}>
            <option value="">Cualquiera</option>
            {spots.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}
          </SelectField>
        </div>
      )}

      {!product && (
        <div className="space-y-2">
          <Label htmlFor="status" className="text-base font-semibold">¿Cuánto hay?</Label>
          <SelectField id="status" value={status} onChange={(e) => setStatus(e.target.value as ProductStatus)}>
            {Object.entries(STATUS_TEXT).map(([value, text]) => <option key={value} value={value}>{text}</option>)}
          </SelectField>
        </div>
      )}

      <div className="space-y-3">
        <Button type="submit" className="h-12 w-full" aria-busy={busy}>
          {product ? "Guardar cambios" : "Agregar producto"}
        </Button>
        {product && (
          <ConfirmButton
            action="Borrar producto" title={`¿Borrar “${product.name}”?`} busy={busy} className="h-12 w-full"
            onConfirm={() => run(async () => { await api.deleteProduct(product.id); finish("Producto borrado") })}
          >
            Esto no se puede deshacer. Si solo se acabó, márcalo como “Se acabó” y saldrá en Por comprar.
          </ConfirmButton>
        )}
      </div>
    </form>
  )
}
