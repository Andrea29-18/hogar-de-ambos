import { ListChecks, ShoppingBasket, Trophy } from "lucide-react"

import { cn } from "@/lib/utils"

const TABS = [
  { hash: "", label: "Hoy", icon: ListChecks },
  { hash: "#competencia", label: "Competencia", icon: Trophy },
  { hash: "#despensa", label: "Despensa", icon: ShoppingBasket },
]

export function NavBar({ hash }: { hash: string }) {
  return (
    <nav aria-label="Principal" className="fixed inset-x-0 bottom-0 z-30 border-t bg-card pb-[env(safe-area-inset-bottom)]">
      <ul className="mx-auto flex max-w-xl">
        {TABS.map(({ hash: to, label, icon: Icon }) => {
          const current = hash === to
          return (
            <li key={label} className="flex-1">
              <a
                href={to || "#"} aria-current={current ? "page" : undefined}
                className={cn(
                  "flex h-16 flex-col items-center justify-center gap-1 text-sm outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:ring-inset active:bg-secondary",
                  current ? "font-semibold text-primary" : "text-muted-foreground",
                )}
              >
                <span className={cn("rounded-full px-5 py-1", current && "bg-secondary")}>
                  <Icon className="size-5" aria-hidden />
                </span>
                {label}
              </a>
            </li>
          )
        })}
      </ul>
    </nav>
  )
}
