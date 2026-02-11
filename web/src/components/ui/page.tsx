import * as React from "react"

export function PageHeader({ title, children, actions }: { title: string; children?: React.ReactNode; actions?: React.ReactNode }) {
  return (
    <header className="mb-8 flex flex-wrap items-end justify-between gap-x-8 gap-y-4">
      <div>
        <h1 className="text-2xl font-bold tracking-[-0.02em]">{title}</h1>
        {children && <p className="mt-1 max-w-[65ch] text-base text-ink-soft">{children}</p>}
      </div>
      {actions}
    </header>
  )
}

/** Shown in place of a list. Say what belongs here and how to add the first one. */
export function Empty({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div className="border-y border-rule py-10">
      <h2 className="text-lg font-semibold">{title}</h2>
      <p className="mt-1 max-w-[60ch] text-ink-soft">{children}</p>
    </div>
  )
}
