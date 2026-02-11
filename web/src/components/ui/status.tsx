import * as React from "react"
import { cn } from "cn"

const tones = {
  good: "bg-good-wash text-good",
  bad: "bg-bad-wash text-bad",
  warn: "bg-warn-wash text-warn",
  note: "bg-note-wash text-note",
}
export type Tone = keyof typeof tones

/** A short state in words, such as Active or Overdue. */
export function Tag({ tone, children }: { tone: Tone; children: React.ReactNode }) {
  return <span className={cn("inline-block rounded-sm px-2 py-0.5 text-xs font-semibold", tones[tone])}>{children}</span>
}

/** A message in the page. Errors are announced at once. */
export function Notice({ tone, children, className }: { tone: Tone; children: React.ReactNode; className?: string }) {
  return (
    <div role={tone === "bad" ? "alert" : "status"} className={cn("rounded-md px-4 py-3 font-medium", tones[tone], className)}>
      {children}
    </div>
  )
}

const marks = {
  present: { letter: "P", label: "Present", style: "text-ink-soft" },
  absent: { letter: "A", label: "Absent", style: "bg-bad text-paper" },
  late: { letter: "L", label: "Late", style: "bg-[#ffc83d] text-ink" },
  excused: { letter: "E", label: "Excused", style: "bg-note-wash text-note inset-ring inset-ring-note" },
}
export type AttendanceMark = keyof typeof marks

/** An attendance mark. Present stays quiet so the exceptions stand out. */
export function Mark({ value }: { value: AttendanceMark }) {
  const m = marks[value]
  return (
    <span title={m.label} className={cn("inline-grid size-7 place-items-center rounded-sm text-sm font-bold", m.style)}>
      <span aria-hidden>{m.letter}</span>
      <span className="sr-only">{m.label}</span>
    </span>
  )
}
