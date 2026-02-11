import { cn } from "cn"

export const schoolColours = ["bottle", "maroon", "navy", "royal", "plum", "teal", "rust", "slate"] as const

/** A school's tie: its two colours, for telling schools apart at a glance. */
export function Tie({ colours, className }: { colours: string; className?: string }) {
  return (
    <span aria-hidden data-colours={colours} className={cn("flex w-6 shrink-0 self-stretch bg-school pl-1", className)}>
      <span className="w-[24%] bg-stripe" />
      <span className="ml-[10%] w-[8%] bg-stripe" />
    </span>
  )
}

/** Every set of colours side by side. For pages shown before a school is known. */
export function Assembly({ className }: { className?: string }) {
  return (
    <div aria-hidden className={cn("flex", className)}>
      {schoolColours.map((c) => (
        <Tie key={c} colours={c} className="w-auto flex-1 pl-[3%]" />
      ))}
    </div>
  )
}
