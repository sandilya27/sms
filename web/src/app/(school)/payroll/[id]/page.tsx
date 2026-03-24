import type { Metadata } from "next";
import Link from "next/link";
import { ActionButton } from "@/components/action-button";
import { RunState, showDays } from "@/components/payroll";
import { SendForm, TextField } from "@/components/send-form";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader, Panel } from "@/components/ui/page";
import { Notice } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { rupees, showDate, showMonth, today } from "@/lib/format";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "Payroll month" };

export default async function Page({ params }: PageProps<"/payroll/[id]">) {
  const { id } = await params;
  const { can } = await getSchool();
  const m = await read<Schemas["PayrollMonth"]>(`/payroll-runs/${id}`);
  const month = showMonth(m.month), path = `/payroll-runs/${id}`, manage = can("payroll:manage"), draft = m.status === "draft";
  const sum = (of: "earned" | "deducted" | "net") => m.payslips.reduce((n, p) => n + p[of], 0);
  return (
    <>
      <PageHeader title={`Payroll for ${month}`} actions={
        <div className="flex flex-wrap items-center gap-3">
          <RunState run={m} />
          {m.status === "approved" && <a href={`/api/v1${path}/file`} className={buttonVariants({ variant: "outline" })}>Download for a spreadsheet</a>}
        </div>
      }>
        {m.approvedBy ? `Prepared by ${m.submittedBy}, approved by ${m.approvedBy}.` : m.submittedBy ? `Prepared by ${m.submittedBy}.` : "Check each person, then send it for approval."}
      </PageHeader>
      {draft && m.note && <Notice tone="warn" className="mb-5">Sent back: {m.note}</Notice>}
      {m.noSalary.length > 0 && (
        <Notice tone="warn" className="mb-5">
          Left out because no salary is set for {month}: {m.noSalary.map((p, i) => <span key={p.id}>{i > 0 && ", "}<Link href={`/staff/${p.id}/salary`} className="underline">{p.name}</Link></span>)}
        </Notice>
      )}
      <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_22rem]">
        <div className="min-w-0">
          {m.payslips.length === 0 ? <Empty title="Nobody to pay yet">Set salaries that start in {month} or earlier, and people appear here.</Empty> : (
            <Table label={`Pay for ${month}`}>
              <TableHeader><tr><TableHead>Name</TableHead><TableHead numeric className="max-md:hidden">Unpaid</TableHead><TableHead numeric className="max-md:hidden">Earnings</TableHead><TableHead numeric className="max-md:hidden">Deductions</TableHead><TableHead numeric>Take-home pay</TableHead></tr></TableHeader>
              <TableBody>
                {m.payslips.map((p) => (
                  <TableRow key={p.id}>
                    <TableCell><Link href={`/payslips/${p.id}`} className="link">{p.name}</Link><span className="block text-xs text-ink-soft">{p.jobTitle || p.employeeNo}{p.hasExtras && ", changed this month"}</span></TableCell>
                    <TableCell numeric className="max-md:hidden">{p.unpaidDays > 0 && showDays(p.unpaidDays)}</TableCell>
                    <TableCell numeric className="max-md:hidden">{rupees(p.earned)}</TableCell>
                    <TableCell numeric className="max-md:hidden">{rupees(p.deducted)}</TableCell>
                    <TableCell numeric className={p.net < 0 ? "font-semibold text-bad" : "font-semibold"}>
                      {rupees(p.net)}
                      {p.before > 0 && p.before !== p.net && <span className="block text-xs font-normal text-ink-soft">{rupees(Math.abs(p.net - p.before))} {p.net > p.before ? "more" : "less"} than last month</span>}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </div>
        <div className="grid gap-5 max-xl:row-start-1 md:max-xl:grid-cols-2">
          <section aria-label="Total" className="on-dark rounded-lg bg-school-deep p-5 text-white">
            <p className="text-school-light">To pay {m.payslips.length} {m.payslips.length === 1 ? "person" : "people"}</p>
            <p className="mt-1 text-3xl font-semibold tracking-[-0.03em]">{rupees(sum("net"))}</p>
            <dl className="mt-4 grid gap-1.5 border-t border-white/20 pt-4">
              <div className="flex justify-between gap-4"><dt className="text-school-light">Earnings</dt><dd>{rupees(sum("earned"))}</dd></div>
              <div className="flex justify-between gap-4"><dt className="text-school-light">Deductions</dt><dd>{rupees(sum("deducted"))}</dd></div>
            </dl>
          </section>
          {draft && manage && (
            <Panel title="Prepare" note="Changed attendance, leave or staff dates since? Work it out again. What you typed on a payslip stays.">
              <div className="grid justify-items-start gap-3">
                <ActionButton method="POST" path={`${path}/refresh`} done="Up to date.">Work out again</ActionButton>
                {m.payslips.length > 0 && <ActionButton method="POST" path={`${path}/submit`} confirm="Is every payslip right?">Send for approval</ActionButton>}
                <ActionButton method="DELETE" path={path} confirm={`Remove the draft for ${month}?`} danger goTo="/payroll">Remove draft</ActionButton>
              </div>
            </Panel>
          )}
          {m.status === "submitted" && (
            <Panel title="Approval">
              {can("payroll:approve") && !m.submittedByMe ? (
                <div className="grid gap-3">
                  <p className="text-ink-soft">After you approve, this month can&apos;t change and everyone gets their payslip.</p>
                  <ActionButton method="POST" path={`${path}/approve`} confirm={`Approve ${rupees(sum("net"))}?`}>Approve</ActionButton>
                  <details>
                    <summary className="disclose">Send back</summary>
                    <SendForm path={`${path}/return`} submit="Send back" className="mt-3 grid gap-3"><TextField name="note" label="What needs changing" required maxLength={300} /></SendForm>
                  </details>
                </div>
              ) : (
                <><p className="text-ink-soft">{m.submittedByMe ? "Someone else must approve this: a School Admin who didn't prepare it." : "A School Admin needs to approve this."}</p>
                  {manage && m.submittedByMe && <p className="mt-3"><ActionButton method="POST" path={`${path}/return`} body={{}}>Take back to change</ActionButton></p>}</>
              )}
            </Panel>
          )}
          {m.status === "approved" && manage && (
            <Panel title={m.paidOn ? "Paid" : "Record the payment"} note={m.paidOn ? undefined : "This doesn't move any money. Pay from your bank, then record the day here so it shows on every payslip."}>
              {m.paidOn && <p className="mb-3">Salaries were paid on {showDate(m.paidOn)}.</p>}
              <SendForm method="PUT" path={`${path}/paid`} submit={m.paidOn ? "Change date" : "Save"} className="grid gap-4">
                <TextField name="paidOn" label="Paid on" type="date" required min={`${m.month}-01`} max={today()} defaultValue={m.paidOn || today()} />
              </SendForm>
            </Panel>
          )}
        </div>
      </div>
    </>
  );
}
