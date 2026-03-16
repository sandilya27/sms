import type { Metadata } from "next";
import Link from "next/link";
import { InvoiceState } from "@/components/fees";
import { Empty, PageHeader, Panel } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { rupees, showDate, today } from "@/lib/format";
import { getSchool, read } from "@/lib/server";
import { cn } from "@/lib/utils";
import { ChargeForm } from "./charge";

export const metadata: Metadata = { title: "Fees" };

export default async function Page({ params }: PageProps<"/students/[id]/fees">) {
  const { id } = await params;
  const { can } = await getSchool();
  const manage = can("fees:manage");
  const { name, invoices } = await read<Schemas["StudentFees"]>(`/students/${id}/invoices`);
  const open = invoices.filter((i) => !i.voidedAt && i.balance > 0);
  const total = open.reduce((n, i) => n + i.balance, 0), late = open.filter((i) => i.dueOn < today()).reduce((n, i) => n + i.balance, 0);
  return (
    <>
      <PageHeader title="Fees"><Link href={`/students/${id}`} className="underline">{name}</Link></PageHeader>
      <div className={cn("grid items-start gap-5", manage && "xl:grid-cols-[minmax(0,1fr)_22rem]")}>
        {invoices.length === 0 ? <Empty title="No invoices yet">They appear here as soon as the school sends them.</Empty> : (
          <div className="grid gap-5">
            <section aria-label="Left to pay" className="on-dark flex flex-wrap items-end justify-between gap-4 rounded-lg bg-school-deep p-5 text-white sm:p-6">
              <div><p className="text-school-light">Left to pay</p><p className="mt-1 text-3xl font-semibold tracking-[-0.03em]">{rupees(total)}</p></div>
              <p className="text-school-light">{late ? `${rupees(late)} is past its due date` : total ? `Next due on ${showDate(open[open.length - 1].dueOn)}` : "Everything is paid"}</p>
            </section>
            <ul className="divide-y rounded-lg border bg-paper">
              {invoices.map((i) => (
                <li key={i.id}>
                  <Link href={`/invoices/${i.id}`} className="flex flex-wrap items-center justify-between gap-x-6 gap-y-1 px-5 py-3.5 transition-colors duration-100 hover:bg-wash">
                    <span><span className="block font-medium">{i.title}</span><span className="text-ink-soft">{i.number}, due {showDate(i.dueOn)}</span></span>
                    <span className="flex items-center gap-4 max-sm:w-full max-sm:justify-between"><InvoiceState invoice={i} /><span className="min-w-20 text-right font-semibold">{rupees(i.balance > 0 ? i.balance : i.billed - i.waived)}</span></span>
                  </Link>
                </li>
              ))}
            </ul>
          </div>
        )}
        {manage && <Panel title="Charge this student" note="For something outside the usual fees."><ChargeForm student={id} /></Panel>}
      </div>
    </>
  );
}
