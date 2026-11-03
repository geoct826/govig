import {
  useRef,
  useState,
  type CSSProperties,
  type PointerEvent,
} from "react"

import type { AdminPage, FeaturePage } from "@/domain-mounts"

import { PageNav } from "./page-nav"

const pageListWidthKey = "govig-page-list-width"
const defaultPageListWidth = 224
const maxPageListWidth = 480

function clampPageListWidth(value: number) {
  return Math.min(maxPageListWidth, Math.max(0, Math.round(value)))
}

function storedPageListWidth() {
  const raw = localStorage.getItem(pageListWidthKey)
  if (raw === null) return defaultPageListWidth
  const value = Number(raw)
  if (!Number.isFinite(value)) return defaultPageListWidth
  return clampPageListWidth(value)
}

export function ShellSidebar({
  pages,
  adminPages,
  path,
}: {
  pages: FeaturePage[]
  adminPages: AdminPage[]
  path: string
}) {
  const [pageListWidth, setPageListWidth] = useState(storedPageListWidth)
  const pageListWidthRef = useRef(pageListWidth)
  const dragging = useRef(false)

  function rememberWidth(value: number) {
    const next = clampPageListWidth(value)
    pageListWidthRef.current = next
    setPageListWidth(next)
    localStorage.setItem(pageListWidthKey, String(next))
  }

  function onResizePointerDown(event: PointerEvent<HTMLDivElement>) {
    dragging.current = true
    event.currentTarget.setPointerCapture(event.pointerId)
  }

  function onResizePointerMove(event: PointerEvent<HTMLDivElement>) {
    if (!dragging.current) return
    const parent = event.currentTarget.parentElement
    if (!parent) return
    const next = event.clientX - parent.getBoundingClientRect().left
    const width = clampPageListWidth(next)
    pageListWidthRef.current = width
    setPageListWidth(width)
  }

  function onResizePointerUp() {
    if (!dragging.current) return
    dragging.current = false
    localStorage.setItem(pageListWidthKey, String(pageListWidthRef.current))
  }

  return (
    <>
      <aside
        className="hidden min-h-0 w-(--page-list-width) shrink-0 overflow-y-auto border-r border-plan/30 bg-sidebar text-sidebar-foreground md:block"
        style={
          {
            "--page-list-width": `${pageListWidth}px`,
          } as CSSProperties
        }
      >
        <PageNav
          pages={pages}
          adminPages={adminPages}
          path={path}
          variant="rail"
        />
      </aside>
      <div
        role="separator"
        aria-orientation="vertical"
        aria-label="Page list width"
        aria-valuemin={0}
        aria-valuemax={maxPageListWidth}
        aria-valuenow={pageListWidth}
        tabIndex={0}
        className="relative z-10 hidden w-px shrink-0 cursor-col-resize touch-none bg-border focus-visible:bg-ring md:block"
        onPointerDown={onResizePointerDown}
        onPointerMove={onResizePointerMove}
        onPointerUp={onResizePointerUp}
        onPointerCancel={onResizePointerUp}
        onKeyDown={(event) => {
          const step = event.shiftKey ? 32 : 16
          if (event.key === "ArrowLeft") rememberWidth(pageListWidth - step)
          else if (event.key === "ArrowRight")
            rememberWidth(pageListWidth + step)
          else if (event.key === "Home") rememberWidth(0)
          else if (event.key === "End") rememberWidth(maxPageListWidth)
          else return
          event.preventDefault()
        }}
      >
        <span
          aria-hidden
          className="absolute inset-y-0 left-1/2 w-3 -translate-x-1/2"
        />
        <span
          aria-hidden
          className="absolute top-1/2 left-1/2 z-10 flex h-10 w-3 -translate-x-1/2 -translate-y-1/2 flex-col items-center justify-center gap-1 rounded-full border bg-background"
        >
          <span className="h-0.5 w-1.5 rounded-full bg-muted-foreground" />
          <span className="h-0.5 w-1.5 rounded-full bg-muted-foreground" />
          <span className="h-0.5 w-1.5 rounded-full bg-muted-foreground" />
        </span>
      </div>
    </>
  )
}
