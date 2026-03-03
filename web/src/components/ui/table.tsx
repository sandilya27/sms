import * as React from "react"
import { cn } from "cn"

// A white sheet with a quiet heading row and hairlines between rows. Don't put it in a Panel. Pass `numeric` to both the heading and its cells.

function Table({ className, label, ...props }: React.ComponentProps<"table"> & { label: string }) {
  return (
    <div role="region" aria-label={label} tabIndex={0} className="relative w-full max-w-full has-[>.w-auto]:w-fit overflow-x-auto rounded-lg border bg-paper">
      <table aria-label={label} className={cn("w-full border-collapse text-sm", className)} {...props} />
    </div>
  )
}

function TableHeader(props: React.ComponentProps<"thead">) {
  return <thead {...props} />
}

function TableBody(props: React.ComponentProps<"tbody">) {
  return <tbody {...props} />
}

function TableRow({ className, ...props }: React.ComponentProps<"tr">) {
  return <tr className={cn("border-b border-rule transition-colors duration-100 last:border-0 in-[tbody]:hover:bg-wash", className)} {...props} />
}

type Cell = { numeric?: boolean }

function TableHead({ className, numeric, ...props }: React.ComponentProps<"th"> & Cell) {
  return (
    <th
      scope="col"
      className={cn("h-10 border-b bg-wash px-3 text-left align-middle text-xs font-medium whitespace-nowrap text-ink-soft first:pl-5 last:pr-5", numeric && "text-right", className)}
      {...props}
    />
  )
}

function TableCell({ className, numeric, ...props }: React.ComponentProps<"td"> & Cell) {
  return <td className={cn("px-3 py-3 align-top first:pl-5 last:pr-5", numeric && "text-right whitespace-nowrap", className)} {...props} />
}

export { Table, TableHeader, TableBody, TableHead, TableRow, TableCell }
