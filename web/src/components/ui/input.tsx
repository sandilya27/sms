import * as React from "react"
import { cn } from "cn"

const control =
  "h-9 w-full min-w-0 rounded-md border border-rule-strong/70 bg-paper px-3 text-base text-ink transition-[border-color,box-shadow] duration-150 placeholder:text-ink-soft hover:border-rule-strong focus-visible:border-school focus-visible:ring-3 focus-visible:ring-school/20 focus-visible:outline-none disabled:cursor-not-allowed disabled:bg-wash disabled:text-ink-soft aria-invalid:border-bad pointer-coarse:h-11 md:text-sm"

function Input({ className, ...props }: React.ComponentProps<"input">) {
  return <input data-slot="input" className={cn(control, className)} {...props} />
}

function Select({ className, ...props }: React.ComponentProps<"select">) {
  return <select data-slot="select" className={cn(control, className)} {...props} />
}

function Textarea({ className, ...props }: React.ComponentProps<"textarea">) {
  return <textarea data-slot="textarea" className={cn(control, "h-auto min-h-32 py-2 pointer-coarse:h-auto", className)} {...props} />
}

export { Input, Select, Textarea }
