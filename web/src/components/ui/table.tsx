import * as React from "react"
import { cn } from "cn"

// Ruled like a register: one strong line under the headings, hairlines between
// rows, no box around it. Pass `numeric` to both the heading and its cells.

function Table({ className, label, ...props }: React.ComponentProps<"table"> & { label: string }) {
  return (
    <div role="region" aria-label={label} tabIndex={0} className="relative w-full overflow-x-auto">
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
  return <tr className={cn("border-b border-rule in-[tbody]:hover:bg-wash", className)} {...props} />
}

type Cell = { numeric?: boolean }

function TableHead({ className, numeric, ...props }: React.ComponentProps<"th"> & Cell) {
  return (
    <th
      scope="col"
      className={cn("h-9 border-b-2 border-ink px-3 text-left align-bottom text-xs font-semibold whitespace-nowrap first:pl-0 last:pr-0", numeric && "text-right", className)}
      {...props}
    />
  )
}

function TableCell({ className, numeric, ...props }: React.ComponentProps<"td"> & Cell) {
  return <td className={cn("px-3 py-2.5 align-top first:pl-0 last:pr-0", numeric && "text-right whitespace-nowrap", className)} {...props} />
}

export { Table, TableHeader, TableBody, TableHead, TableRow, TableCell }
