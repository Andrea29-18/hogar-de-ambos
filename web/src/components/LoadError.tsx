import { Button } from "@/components/ui/button"

export function LoadError({ message, onRetry }: { message: string; onRetry: () => void }) {
  return (
    <div role="alert" className="mb-6 flex items-center justify-between gap-4 rounded-lg border bg-card p-4">
      <span>{message}</span>
      <Button variant="outline" className="h-11" onClick={onRetry}>Reintentar</Button>
    </div>
  )
}
