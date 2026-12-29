/**
 * Hace volar una copia de `from` hasta `to` (la ficha de puntos al marcador).
 * Termina al llegar; si la persona pidió menos movimiento, no anima.
 */
export async function fly(from: Element, to: Element): Promise<void> {
  if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return
  const a = from.getBoundingClientRect()
  const b = to.getBoundingClientRect()
  const copy = from.cloneNode(true) as HTMLElement
  Object.assign(copy.style, {
    position: "fixed", left: `${a.left}px`, top: `${a.top}px`, margin: "0",
    width: `${a.width}px`, height: `${a.height}px`, zIndex: "60", pointerEvents: "none",
  })
  copy.setAttribute("aria-hidden", "true")
  document.body.append(copy)
  const x = b.left + b.width / 2 - (a.left + a.width / 2)
  const y = b.top + b.height / 2 - (a.top + a.height / 2)
  try {
    await copy.animate(
      [
        { transform: "none" },
        { transform: "scale(1.35)", offset: 0.25 },
        { transform: `translate(${x}px, ${y}px) scale(0.6)` },
      ],
      { duration: 650, easing: "cubic-bezier(0.5, 0, 0.2, 1)" },
    ).finished
  } catch {
    // animación cancelada: no pasa nada, es solo un adorno
  } finally {
    copy.remove()
  }
}
