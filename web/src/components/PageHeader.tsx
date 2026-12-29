import { ArrowLeft } from "lucide-react"

import { Button } from "@/components/ui/button"

type Props = { title: string; back: { href: string; label: string } }

/** Encabezado de las pantallas que no están en la barra inferior. */
export function PageHeader({ title, back }: Props) {
  return (
    <header className="mb-6 flex items-center gap-2">
      <Button variant="ghost" className="-ml-2 size-11" asChild>
        <a href={back.href} aria-label={`Volver a ${back.label}`}><ArrowLeft /></a>
      </Button>
      <h1 className="font-score text-3xl leading-none font-bold">{title}</h1>
    </header>
  )
}
