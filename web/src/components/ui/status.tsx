import * as React from "react"
import { cn } from "cn"
import { CheckCircleIcon, InfoIcon, WarningCircleIcon, WarningIcon } from "@/components/icons"

const tones = {
  good: "bg-good-wash text-good",
  bad: "bg-bad-wash text-bad",
  warn: "bg-warn-wash text-warn",
  note: "bg-note-wash text-note",
}
export type Tone = keyof typeof tones

/** A short state in words, such as Active or Overdue. */
export function Tag({ tone, children }: { tone: Tone; children: React.ReactNode }) {
  return <span className={cn("inline-block rounded-sm px-2 py-0.5 text-xs font-medium", tones[tone])}>{children}</span>
}

const icons = { good: CheckCircleIcon, bad: WarningCircleIcon, warn: WarningIcon, note: InfoIcon }

/** A message in the page. Errors are announced at once. */
export function Notice({ tone, children, className }: { tone: Tone; children: React.ReactNode; className?: string }) {
  const Icon = icons[tone]
  return (
    <div role={tone === "bad" ? "alert" : "status"} className={cn("flex gap-2.5 rounded-md px-3.5 py-2.5 font-medium", tones[tone], className)}>
      <Icon aria-hidden weight="fill" className="mt-0.5 size-4.5 shrink-0" />
      <div className="min-w-0">{children}</div>
    </div>
  )
}

const marks = {
  present: { letter: "P", label: "Present", style: "text-ink-soft" },
  absent: { letter: "A", label: "Absent", style: "bg-bad text-paper" },
  late: { letter: "L", label: "Late", style: "bg-late text-ink" },
  excused: { letter: "E", label: "Excused", style: "bg-note-wash text-note inset-ring inset-ring-note" },
}
export type AttendanceMark = keyof typeof marks

/** An attendance mark. Present stays quiet so the exceptions stand out. */
export function Mark({ value }: { value: AttendanceMark }) {
  const m = marks[value]
  return (
    <span title={m.label} className={cn("inline-grid size-7 place-items-center rounded-sm text-xs font-semibold", m.style)}>
      <span aria-hidden>{m.letter}</span>
      <span className="sr-only">{m.label}</span>
    </span>
  )
}
