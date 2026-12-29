import { useState } from "react"
import { Plus } from "lucide-react"
import { toast } from "sonner"

import { LoadError } from "@/components/LoadError"
import { SelectField } from "@/components/SelectField"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { api, type Pantry as PantryData, type Product, type ProductStatus } from "@/lib/api"
import { filterGroups, groups, matches, STATUS_TEXT, toBuy, type Group } from "@/lib/pantry"
import { useAction } from "@/lib/useAction"
import { useLoad } from "@/lib/useLoad"
import { cn } from "@/lib/utils"

/** La despensa completa, o con `shopping` solo lo que hay que comprar. */
export function Pantry({ shopping }: { shopping: boolean }) {
  const { data, error, reload, replace } = useLoad(api.pantry)
  const { run, busy } = useAction()

  const setStatus = (p: Product, status: ProductStatus) =>
    run(async () => replace(await api.setProductStatus(p.id, status)))

  const bought = (p: Product) =>
    run(async () => {
      replace(await api.setProductStatus(p.id, "ok"))
      toast.success(`${p.name}: comprado`, {
        action: { label: "Deshacer", onClick: () => void setStatus(p, p.status) },
      })
    })

  const pending = data ? filterGroups(groups(data), toBuy) : []
  const count = pending.reduce((n, g) => n + g.products.length, 0)

  return (
    <main className="mx-auto max-w-xl px-4 pt-4 pb-28">
      <header className="mb-4 flex items-center justify-between gap-4">
        <h1 className="font-score text-3xl leading-none font-bold">Despensa</h1>
        <Button variant="outline" className="h-11" asChild>
          <a href="#producto/nuevo" aria-label="Nuevo producto"><Plus />Nuevo</a>
        </Button>
      </header>

      <nav aria-label="Vistas de la despensa" className="mb-6 flex gap-1 rounded-lg bg-muted p-1">
        <Tab href="#despensa" current={!shopping}>Todo</Tab>
        <Tab href="#compras" current={shopping}>Por comprar{data && count > 0 && ` (${count})`}</Tab>
      </nav>

      {error && <LoadError message={error} onRetry={reload} />}
      {!data && !error && <p className="text-muted-foreground">Cargando…</p>}
      {data && !shopping && <Everything pantry={data} busy={busy} onStatus={setStatus} />}
      {data && shopping && (
        count === 0 ? (
          <p>No falta nada. Cuando algo quede poco o se acabe, márcalo en “Todo” y aparecerá aquí.</p>
        ) : (
          <Groups
            groups={pending}
            row={(p) => (
              <>
                <ProductName product={p} detail={STATUS_TEXT[p.status]} urgent={p.status === "out"} />
                <Button className="h-11" aria-busy={busy} aria-label={`Comprado: ${p.name}`} onClick={() => bought(p)}>
                  Comprado
                </Button>
              </>
            )}
          />
        )
      )}
    </main>
  )
}

function Tab({ href, current, children }: { href: string; current: boolean; children: React.ReactNode }) {
  return (
    <a
      href={href} aria-current={current ? "page" : undefined}
      className={cn(
        "grid h-11 flex-1 place-content-center rounded-md outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50",
        current ? "bg-card font-semibold shadow-xs" : "text-muted-foreground active:bg-card/60",
      )}
    >
      <span>{children}</span>
    </a>
  )
}

type EverythingProps = {
  pantry: PantryData
  busy: boolean
  onStatus: (p: Product, status: ProductStatus) => void
}

function Everything({ pantry, busy, onStatus }: EverythingProps) {
  const [query, setQuery] = useState("")
  const all = groups(pantry)
  const total = all.reduce((n, g) => n + g.products.length, 0)
  const shown = query.trim() ? filterGroups(all, matches(query)) : all

  return (
    <>
      {total > 0 && (
        <Input
          type="search" value={query} onChange={(e) => setQuery(e.target.value)}
          aria-label="Buscar producto" placeholder="¿Dónde está el arroz?" className="mb-6 h-11 bg-card"
        />
      )}
      {total === 0 && <p className="mb-6">Todavía no hay productos. Agrega el primero con “Nuevo”.</p>}
      {shown.length === 0 && total > 0 && <p>No hay ningún producto que se llame así.</p>}
      <Groups
        groups={shown}
        row={(p) => (
          <>
            <ProductName product={p} />
            <SelectField
              value={p.status} aria-label={`Estado de ${p.name}`} aria-busy={busy}
              onChange={(e) => onStatus(p, e.target.value as ProductStatus)}
              className={cn("w-36", p.status === "low" && "font-semibold", p.status === "out" && "font-semibold text-destructive")}
            >
              {Object.entries(STATUS_TEXT).map(([value, text]) => (
                <option key={value} value={value}>{text}</option>
              ))}
            </SelectField>
          </>
        )}
      />
      {!query.trim() && (
        <Button variant="outline" className="mt-8 h-11 w-full" asChild>
          <a href="#lugares">Administrar lugares</a>
        </Button>
      )}
    </>
  )
}

function Groups({ groups: gs, row }: { groups: Group[]; row: (p: Product) => React.ReactNode }) {
  return (
    <div className="space-y-8">
      {gs.map((g) => (
        <section key={g.id ?? "sin-lugar"}>
          <h2 className="mb-3 font-score text-2xl leading-none font-semibold">
            {g.name}{" "}
            {g.products.length > 0 && <span className="text-muted-foreground">{g.products.length}</span>}
          </h2>
          {g.products.length === 0 ? (
            <p className="text-sm text-muted-foreground">Sin productos.</p>
          ) : (
            <ul className="divide-y overflow-hidden rounded-lg border bg-card">
              {g.products.map((p) => (
                <li key={p.id} className="flex items-center justify-between gap-3 py-2 pr-2 pl-4">{row(p)}</li>
              ))}
            </ul>
          )}
        </section>
      ))}
    </div>
  )
}

/** El nombre lleva a editar. Debajo, dónde está (y en compras, cuánto queda). */
function ProductName({ product, detail, urgent }: { product: Product; detail?: string; urgent?: boolean }) {
  // El lugar ya está en el título del grupo; aquí solo falta la ubicación.
  const spot = product.where.split(" › ")[1] ?? (product.place_id && product.where.includes("(") ? product.where : "")
  return (
    <a
      href={`#producto/${product.id}`} aria-label={`Editar: ${product.name}`}
      className="flex min-h-11 min-w-0 flex-1 flex-col justify-center rounded-md outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50 active:opacity-70"
    >
      <span className="leading-tight font-semibold break-words">{product.name}</span>
      {(detail || spot) && (
        <span className="text-sm text-muted-foreground">
          {detail && <span className={cn(urgent && "font-semibold text-destructive")}>{detail}</span>}
          {detail && spot && ", "}
          {spot}
        </span>
      )}
    </a>
  )
}
