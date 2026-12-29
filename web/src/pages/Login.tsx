import { useState, type FormEvent } from "react"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { api, errorMessage } from "@/lib/api"

export function Login({ onLogin }: { onLogin: () => void }) {
  const [error, setError] = useState("")
  const [sending, setSending] = useState(false)

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = new FormData(e.currentTarget)
    setSending(true)
    setError("")
    try {
      await api.login(String(form.get("email")), String(form.get("password")))
      onLogin()
    } catch (err) {
      setError(errorMessage(err))
      setSending(false)
    }
  }

  return (
    <main>
      <header className="bg-me text-me-foreground">
        <div className="mx-auto max-w-sm space-y-5 px-6 pt-16 pb-10">
          <img src="/icon.svg" alt="" className="size-14" />
          <h1 className="font-score text-6xl leading-[0.9] font-bold">Hogar de ambos</h1>
          <p className="text-lg">Quien junte más puntos en el mes gana su premio.</p>
        </div>
      </header>
      <form onSubmit={submit} className="mx-auto max-w-sm space-y-5 px-6 pt-8 pb-12">
        <div className="space-y-2">
          <Label htmlFor="email">Correo</Label>
          <Input
            id="email" name="email" type="email" autoComplete="username"
            required autoFocus className="h-11"
          />
        </div>
        <div className="space-y-2">
          <Label htmlFor="password">Contraseña</Label>
          <Input
            id="password" name="password" type="password" autoComplete="current-password"
            required className="h-11"
          />
        </div>
        {error && <p role="alert" className="text-sm text-destructive">{error}</p>}
        <Button type="submit" disabled={sending} className="h-11 w-full">
          {sending ? "Entrando…" : "Entrar"}
        </Button>
      </form>
    </main>
  )
}
