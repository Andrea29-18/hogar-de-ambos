import { StrictMode } from "react"
import { createRoot } from "react-dom/client"
import { Toaster } from "sonner"

import { App } from "./App"
import "./index.css"
import { listenForInstall } from "./lib/install"

listenForInstall()
// Solo en la versión compilada: en desarrollo estorbaría a la recarga automática.
if (import.meta.env.PROD && "serviceWorker" in navigator) {
  void navigator.serviceWorker.register("/sw.js")
}

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
    <Toaster theme="light" position="bottom-center" offset={80} mobileOffset={80} />
  </StrictMode>,
)
