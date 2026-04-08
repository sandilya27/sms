import type { Metadata } from "next";
import Link from "next/link";
import { InvoiceState } from "@/components/fees";
import { MoneyField, SelectField, SendForm, TextField } from "@/components/send-form";
import { Empty, PageHeader, Panel } from "@/components/ui/page";
import { Notice, Tag } from "@/components/ui/status";
import type { Schemas } from "@/lib/api";
import { className, methodName, paymentMethods, plainRupees, rupees, showDate, today } from "@/lib/format";
import { getSchool, read } from "@/lib/server";
import { cn } from "@/lib/utils";
import { PayOnline, WaitForPayment } from "./pay";

export const metadata: Metadata = { title: "Invoice" };

const waiverStates = { pending: ["warn", "Waiting"], approved: ["good", "Approved"], rejected: ["note", "Turned down"] } as const;

export default async function Page({ params, searchParams }: PageProps<"/invoices/[id]">) {
  const { id } = await params;
  const outcome = (await searchParams).payment;
  const { can } = await getSchool();
  const i = await read<Schemas["Invoice"]>(`/invoices/${id}`);
  const manage = can("fees:manage"), open = i.balance > 0, side = manage || (can("fees:pay") && open);
  const totals: [string, number][] = [
    ["Billed", i.lines.reduce((n, l) => n + l.amount, 0)],
    ...(i.waived ? [["Concession", -i.waived] as [string, number]] : []),
    ...(i.paid ? [["Paid", -i.paid] as [string, number]] : []),
    ...(i.refunded ? [["Refunded", i.refunded] as [string, number]] : []),
  ];
  return (
    <>
      <PageHeader title={i.title} actions={<InvoiceState invoice={i} />}>
        <Link href={`/students/${i.studentId}/fees`} className="underline">{i.student}</Link>
        {`${i.section ? `, ${className(i.section)}` : ""}. Invoice ${i.number}, sent on ${showDate(i.issuedOn)}, due on ${showDate(i.dueOn)}.`}
      </PageHeader>
      {outcome === "paid" && i.payments.some((p) => p.method === "online") && <Notice tone="good" className="mb-5">Thank you. Your payment has arrived, and the receipt is on this page.</Notice>}
      {outcome === "returned" && (open
        ? <WaitForPayment />
        : i.balance === 0 && i.payments.some((p) => p.method === "online") && <Notice tone="good" className="mb-5">Thank you. Your payment has arrived, and the receipt is on this page.</Notice>)}
      {outcome === "failed" && open && <Notice tone="bad" className="mb-5">The payment didn&apos;t go through, and no money was taken. You can try again.</Notice>}
      {outcome === "cancelled" && open && <Notice tone="note" className="mb-5">You cancelled the payment. Nothing was taken.</Notice>}
      {i.voidedAt && <Notice tone="note" className="mb-5">This invoice is void: {i.voidReason}</Notice>}
      {i.balance < 0 && <Notice tone="warn" className="mb-5">{`${rupees(-i.balance)} too much was received. ${manage ? "Record a refund once you give it back." : "The school office will give it back."}`}</Notice>}
      <div className={cn("grid items-start gap-5", side && "xl:grid-cols-[minmax(0,1fr)_23rem]")}>
        <div className="grid gap-5">
          <Panel>
            <table aria-label="What this invoice is for" className="w-full">
              <tbody>
                {i.lines.map((l, n) => <tr key={n} className="border-b"><th scope="row" className="py-3 text-left font-normal">{l.name}</th><td className="py-3 text-right">{rupees(l.amount)}</td></tr>)}
                {totals.length > 1 && totals.map(([name, amount]) => <tr key={name} className="text-ink-soft"><th scope="row" className="pt-2.5 text-left font-normal">{name}</th><td className="pt-2.5 text-right">{rupees(amount)}</td></tr>)}
              </tbody>
            </table>
            <p className="mt-4 flex items-baseline justify-between gap-4 rounded-md bg-school-wash px-4 py-3 font-semibold"><span>Left to pay</span><span className="text-2xl tracking-[-0.02em]">{rupees(i.voidedAt ? 0 : Math.max(0, i.balance))}</span></p>
          </Panel>

          {i.payments.length === 0 ? <Empty title="No payments yet">Each payment appears here with its receipt.</Empty> : (
            <Panel title="Payments" flush>
              <ul className="divide-y">
                {i.payments.map((p) => {
                  const refunds = i.refunds.filter((r) => r.paymentId === p.id), left = p.amount - refunds.reduce((n, r) => n + r.amount, 0);
                  return (
                    <li key={p.id} className="px-5 py-4">
                      <div className="flex flex-wrap items-start justify-between gap-x-6 gap-y-2">
                        <div className="min-w-0">
                          <p className="font-semibold">{rupees(p.amount)}</p>
                          <p className="break-words text-ink-soft">{showDate(p.receivedOn)}, {methodName(p.method)}{p.reference && ` ${p.reference}`}{can("fees:report") && p.recordedBy && `. Recorded by ${p.recordedBy}`}</p>
                        </div>
                        {/* A PDF from the API, so not a page of this site. */}
                        <a href={`/api/v1/payments/${p.id}/receipt.pdf`} target="_blank" className="link">Receipt {p.number}</a>
                      </div>
                      {refunds.map((r) => <p key={r.id} className="mt-2 border-l-2 border-bad/40 pl-3"><span className="font-medium text-bad">{rupees(r.amount)} refunded</span><span className="text-ink-soft"> on {showDate(r.refundedOn)}, {methodName(r.method)}: {r.reason}</span></p>)}
                      {manage && left > 0 && (
                        <details className="mt-3">
                          <summary className="disclose">Refund or returned payment</summary>
                          <SendForm key={left} once path={`/payments/${p.id}/refunds`} money={["amount"]} submit="Record refund" className="mt-4 grid max-w-xl gap-4 sm:grid-cols-2">
                            <MoneyField name="amount" label="Rupees" hint={`Up to ${rupees(left)}`} defaultValue={plainRupees(left)} />
                            <SelectField name="method" label="How it went back" options={[...paymentMethods, { value: "online", label: "Online" }]} defaultValue={p.method} />
                            <TextField name="refundedOn" label="Date" type="date" required min={p.receivedOn} max={today()} defaultValue={today()} />
                            <TextField name="reason" label="Reason" hint="For example, cheque returned" required maxLength={200} />
                          </SendForm>
                        </details>
                      )}
                    </li>
                  );
                })}
              </ul>
            </Panel>
          )}

          {i.waivers.length > 0 && (
            <Panel title="Concessions" flush>
              <ul className="divide-y">
                {i.waivers.map((w) => (
                  <li key={w.id} className="flex flex-wrap items-start justify-between gap-x-6 gap-y-2 px-5 py-4">
                    <div className="min-w-0"><p className="font-semibold">{rupees(w.amount)}</p><p className="max-w-[60ch] break-words text-ink-soft">{w.reason}{can("fees:report") && w.requestedBy && `. Asked by ${w.requestedBy}`}{can("fees:report") && w.decidedBy && `, decided by ${w.decidedBy}`}</p></div>
                    {can("fees:report") && <Tag tone={waiverStates[w.status][0]}>{waiverStates[w.status][1]}</Tag>}
                  </li>
                ))}
              </ul>
            </Panel>
          )}
        </div>

        {side && (
          <div className={cn("grid gap-5", open && "max-xl:row-start-1")}>
            {can("fees:pay") && open && (
              <Panel title="Pay this invoice">
                {i.online ? <PayOnline invoice={i.id}>{`Pay ${rupees(i.balance)} online`}</PayOnline> : <p className="text-ink-soft">Pay at the school office. Your receipt appears here once they record it.</p>}
              </Panel>
            )}
            {manage && open && (
              <Panel title="Record a payment">
                <SendForm key={i.balance} once path={`/invoices/${i.id}/payments`} money={["amount"]} submit="Record payment" className="grid gap-4">
                  <MoneyField name="amount" label="Rupees" hint={`Up to ${rupees(i.balance)}`} defaultValue={plainRupees(i.balance)} />
                  <SelectField name="method" label="Paid by" options={paymentMethods} />
                  <TextField name="reference" label="Reference" hint="Transaction, cheque or slip number. Not needed for cash." maxLength={60} />
                  <TextField name="receivedOn" label="Received on" type="date" required max={today()} defaultValue={today()} />
                </SendForm>
              </Panel>
            )}
            {manage && !i.voidedAt && (
              <Panel title="Other changes">
                <div className="grid gap-3">
                  {open && (
                    <details>
                      <summary className="disclose">Ask for a concession</summary>
                      <SendForm path={`/invoices/${i.id}/waivers`} money={["amount"]} submit="Ask for approval" done="Sent. It counts once a school admin approves it." className="mt-4 grid gap-4">
                        <MoneyField name="amount" label="Rupees off" />
                        <TextField name="reason" label="Reason" hint="The family doesn't see this unless it is approved" required maxLength={200} />
                      </SendForm>
                    </details>
                  )}
                  <details>
                    <summary className="disclose">Void this invoice</summary>
                    <p className="mt-3 text-ink-soft">For an invoice sent by mistake. {i.paid > i.refunded ? "Refund the money received on it first." : "It stays on record, marked void."}</p>
                    {i.paid === i.refunded && <SendForm path={`/invoices/${i.id}/void`} submit="Void invoice" className="mt-4 grid gap-4"><TextField name="reason" label="Reason" hint="The family can see this" required maxLength={200} /></SendForm>}
                  </details>
                </div>
              </Panel>
            )}
          </div>
        )}
      </div>
    </>
  );
}
