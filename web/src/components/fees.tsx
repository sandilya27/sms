import Link from "next/link";
import { Tag } from "@/components/ui/status";
import { rupees, showDate, today } from "@/lib/format";
import { cn } from "@/lib/utils";

const tabs = [["/fees", "Fees"], ["/fees/invoices", "Invoices"], ["/fees/unpaid", "Overdue"], ["/fees/collections", "Collections"], ["/fees/concessions", "Concessions"]];

/** The parts of the fee office. */
export function FeeTabs({ current }: { current: string }) {
  return (
    <nav aria-label="Fees" className="-mx-1 mb-5 overflow-x-auto border-b px-1">
      <ul className="flex gap-3.5 max-sm:text-xs sm:gap-6">
        {tabs.map(([href, name]) => (
          <li key={href}><Link href={href} aria-current={href === current ? "page" : undefined} className={cn("-mb-px flex min-h-11 items-center border-b-2 font-medium whitespace-nowrap", href === current ? "border-school text-school" : "border-transparent text-ink-soft hover:text-ink")}>{name}</Link></li>
        ))}
      </ul>
    </nav>
  );
}

type Money = { voidedAt: string | null; balance: number; billed: number; waived: number; paid: number; refunded: number; dueOn: string };

/** Where an invoice stands, in a word or two. */
export function InvoiceState({ invoice: i }: { invoice: Money }) {
  if (i.balance < 0) return <Tag tone="warn">{`Overpaid ${rupees(-i.balance)}`}</Tag>;
  if (i.voidedAt) return <Tag tone="note">Void</Tag>;
  if (i.balance === 0) return <Tag tone="good">Paid</Tag>;
  if (i.dueOn < today()) return <Tag tone="bad">Overdue</Tag>;
  return i.paid > i.refunded ? <Tag tone="warn">Part paid</Tag> : <Tag tone="note">{`Due ${showDate(i.dueOn)}`}</Tag>;
}

/** How much of the money has come in. The amounts beside it say the same in words. */
export function Progress({ part, whole, className }: { part: number; whole: number; className?: string }) {
  return <span aria-hidden className={cn("block h-1.5 overflow-hidden rounded-full bg-school/15", className)}><span className="block h-full rounded-full bg-current" style={{ width: `${whole > 0 ? Math.min(100, (part / whole) * 100) : 0}%` }} /></span>;
}
