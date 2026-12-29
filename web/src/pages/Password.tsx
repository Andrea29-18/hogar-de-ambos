import { useState, type FormEvent } from "react"
import { toast } from "sonner"

import { PageHeader } from "@/components/PageHeader"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { api, ApiError, errorMessage } from "@/lib/api"

const MIN_LENGTH = 8

type FieldError = { field: "current" | "new"; message: string }

export function Password({ email }: { email: string }) {
  const [visible, setVisible] = useState(false)
  const [error, setError] = useState<FieldError | null>(null)
  const [busy, setBusy] = useState(false)

  function reject(e: FieldError) {
    setError(e)
    document.getElementById(e.field)?.focus()
  }

  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (busy) return
    const form = new FormData(e.currentTarget)
    const current = String(form.get("current"))
    const next = String(form.get("new"))
    if (!current) return reject({ field: "current", message: "Escribe tu contraseña actual." })
    if ([...next].length < MIN_LENGTH) {
      return reject({ field: "new", message: `Usa al menos ${MIN_LENGTH} caracteres.` })
    }
    setBusy(true)
    setError(null)
    try {
      await api.changePassword(current, next)
      toast.success("Contraseña cambiada. Se cerró la sesión en tus demás dispositivos.")
      location.replace("#configuracion")
    } catch (err) {
      // 400 = la nueva no sirve; lo demás (403, 429, sin conexión) va con la actual.
      const field = err instanceof ApiError && err.status === 400 ? "new" : "current"
      reject({ field, message: errorMessage(err) })
      setBusy(false)
    }
  }

  const field = (name: FieldError["field"], label: string, autoComplete: string) => {
    const message = error?.field === name ? error.message : ""
    return (
      <div className="space-y-2">
        <Label htmlFor={name} className="text-base font-semibold">{label}</Label>
        <Input
          id={name} name={name} type={visible ? "text" : "password"} autoComplete={autoComplete}
          className="h-11 bg-card" aria-invalid={!!message} aria-describedby={message ? `${name}-error` : undefined}
        />
        {message && <p id={`${name}-error`} role="alert" className="text-sm text-destructive">{message}</p>}
      </div>
    )
  }

  return (
    <main className="mx-auto max-w-xl px-4 pt-4 pb-12">
      <PageHeader title="Cambiar contraseña" back={{ href: "#configuracion", label: "Configuración" }} />
      <form onSubmit={save} noValidate className="space-y-6">
        {/* Para que el administrador de contraseñas sepa de qué cuenta es. */}
        <input type="text" name="username" autoComplete="username" value={email} readOnly hidden />
        {field("current", "Contraseña actual", "current-password")}
        {field("new", `Contraseña nueva (mínimo ${MIN_LENGTH} caracteres)`, "new-password")}
        <label className="flex min-h-11 cursor-pointer items-center gap-3">
          <input
            type="checkbox" checked={visible} onChange={(e) => setVisible(e.target.checked)}
            className="size-5 accent-primary"
          />
          Mostrar contraseñas
        </label>
        <Button type="submit" className="h-12 w-full" aria-busy={busy}>Cambiar contraseña</Button>
      </form>
    </main>
  )
}
