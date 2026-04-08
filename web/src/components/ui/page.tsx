import * as React from "react"
import { cn } from "cn"
import { TrayIcon } from "@/components/icons"

export function PageHeader({ title, children, actions }: { title: string; children?: React.ReactNode; actions?: React.ReactNode }) {
  return (
    <header className="mb-6 flex flex-wrap items-end justify-between gap-x-8 gap-y-4">
      <div>
        <h1 className="text-2xl font-semibold tracking-[-0.022em]">{title}</h1>
        {children && <p className="mt-1 max-w-[70ch] text-base text-ink-soft">{children}</p>}
      </div>
      {actions}
    </header>
  )
}

/** A white sheet on the page. `flush` lets a list run edge to edge. Never put one in another. */
export function Panel({ title, note, actions, flush, className, children }: {
  title?: React.ReactNode
  note?: React.ReactNode
  actions?: React.ReactNode
  flush?: boolean
  className?: string
  children: React.ReactNode
}) {
  return (
    <section className={cn("overflow-clip rounded-lg border bg-paper", className)}>
      {title && (
        <div className={cn("flex flex-wrap items-center justify-between gap-x-4 gap-y-1 px-5 pt-4", flush && "border-b pb-3")}>
          <h2 className="text-lg font-semibold tracking-[-0.01em]">{title}</h2>
          {actions}
          {note && <p className="w-full text-ink-soft"><span className="block max-w-[65ch]">{note}</span></p>}
        </div>
      )}
      {flush ? children : <div className={cn("px-5 pb-5", title ? "pt-4" : "pt-5")}>{children}</div>}
    </section>
  )
}

/** Shown in place of a list. Say what belongs here and how to add the first one. */
export function Empty({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div className="flex items-start gap-4 rounded-lg border bg-paper px-5 py-8 sm:px-8">
      <span aria-hidden className="grid size-11 shrink-0 place-items-center rounded-md bg-school-wash text-school"><TrayIcon className="size-6" /></span>
      <div>
        <h2 className="text-lg font-semibold">{title}</h2>
        <p className="mt-1 max-w-[60ch] text-ink-soft">{children}</p>
      </div>
    </div>
  )
}
