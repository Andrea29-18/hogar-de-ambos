import { toast } from "sonner"

import { ApiError, errorMessage } from "./api"

/** Avisa de un error. Si es de sesión vencida no hace falta: ya se muestra el login. */
export function toastError(err: unknown) {
  if (err instanceof ApiError && err.status === 401) return
  toast.error(errorMessage(err))
}
