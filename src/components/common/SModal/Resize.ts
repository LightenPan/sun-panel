export interface ResizeOptions {
  minWidth?: number
  minHeight?: number
  margin?: number
  onResize?: (width: number, height: number, left: number, top: number) => void
}

// 拖拽右下角调整窗口尺寸
export default function startResize(
  handle: HTMLElement,
  target: HTMLElement,
  options: ResizeOptions = {},
) {
  const minWidth = options.minWidth ?? 360
  const minHeight = options.minHeight ?? 280
  const margin = options.margin ?? 16

  let resizing = false
  let startX = 0
  let startY = 0
  let startWidth = 0
  let startHeight = 0
  let startRect: DOMRect | null = null

  function onPointerDown(event: PointerEvent) {
    if (event.button !== 0)
      return
    event.preventDefault()
    event.stopPropagation()

    const rect = target.getBoundingClientRect()
    startX = event.clientX
    startY = event.clientY
    startWidth = rect.width
    startHeight = rect.height
    startRect = rect
    target.style.width = `${startWidth}px`
    target.style.height = `${startHeight}px`
    resizing = true
    document.body.style.userSelect = 'none'
    document.body.style.cursor = 'nwse-resize'
    handle.setPointerCapture(event.pointerId)
  }

  function onPointerMove(event: PointerEvent) {
    if (!resizing)
      return

    const maxWidth = Math.max(240, window.innerWidth - (startRect?.left ?? 0) - margin)
    const maxHeight = Math.max(200, window.innerHeight - (startRect?.top ?? 0) - margin)
    const width = Math.min(maxWidth, Math.max(Math.min(minWidth, maxWidth), startWidth + event.clientX - startX))
    const height = Math.min(maxHeight, Math.max(Math.min(minHeight, maxHeight), startHeight + event.clientY - startY))
    target.style.width = `${width}px`
    target.style.height = `${height}px`

    const rect = target.getBoundingClientRect()
    const left = (Number.parseFloat(target.style.left) || 0) + (startRect?.left ?? rect.left) - rect.left
    const top = (Number.parseFloat(target.style.top) || 0) + (startRect?.top ?? rect.top) - rect.top
    target.style.left = `${left}px`
    target.style.top = `${top}px`
    options.onResize?.(width, height, left, top)
  }

  function stopResize(event?: PointerEvent) {
    if (!resizing)
      return
    resizing = false
    startRect = null
    document.body.style.userSelect = ''
    document.body.style.cursor = ''
    if (event) {
      try {
        handle.releasePointerCapture(event.pointerId)
      }
      catch {
        // ignore
      }
    }
  }

  handle.addEventListener('pointerdown', onPointerDown)
  window.addEventListener('pointermove', onPointerMove)
  window.addEventListener('pointerup', stopResize)
  window.addEventListener('pointercancel', stopResize)

  return () => {
    handle.removeEventListener('pointerdown', onPointerDown)
    window.removeEventListener('pointermove', onPointerMove)
    window.removeEventListener('pointerup', stopResize)
    window.removeEventListener('pointercancel', stopResize)
    document.body.style.userSelect = ''
    document.body.style.cursor = ''
  }
}
