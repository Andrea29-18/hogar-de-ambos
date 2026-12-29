import { StrictMode } from "react"
import { createRoot } from "react-dom/client"
import { Toaster } from "sonner"

import { App } from "./App"
import "./index.css"

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
    <Toaster theme="light" position="bottom-center" offset={80} mobileOffset={80} />
  </StrictMode>,
)
