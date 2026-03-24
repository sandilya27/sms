import type { Metadata } from "next";
import Link from "next/link";
import { PayrollTabs, RunState } from "@/components/payroll";
import { SelectField, SendForm } from "@/components/send-form";
import { Empty, PageHeader, Panel } from "@/components/ui/page";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { addMonths, rupees, showMonth, today } from "@/lib/format";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "Payroll" };

export default async function Page() {
  const { can } = await getSchool();
  const runs = await read<Schemas["PayrollRun"][]>("/payroll-runs");
  const now = today().slice(0, 7), months = Array.from({ length: 12 }, (_, i) => addMonths(now, -i)).filter((m) => !runs.some((r) => r.month === m));
  return (
    <>
      <PageHeader title="Payroll">One person prepares a month, another approves it. Then everyone gets their payslip.</PageHeader>
      <PayrollTabs current="/payroll" />
      <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_22rem]">
        <div className="min-w-0">
          {runs.length === 0 ? <Empty title="No months yet">Set everyone&apos;s salary first, then start a month. <Link href="/payroll/salaries" className="text-ink underline">Go to salaries</Link></Empty> : (
            <Table label="Payroll months">
              <TableHeader><tr><TableHead>Month</TableHead><TableHead numeric className="max-md:hidden">Earnings</TableHead><TableHead numeric className="max-md:hidden">Deductions</TableHead><TableHead numeric>Take-home pay</TableHead><TableHead>State</TableHead></tr></TableHeader>
              <TableBody>
                {runs.map((r) => (
                  <TableRow key={r.id}>
                    <TableCell><Link href={`/payroll/${r.id}`} className="link">{showMonth(r.month)}</Link><span className="block text-xs text-ink-soft">{r.people} {r.people === 1 ? "person" : "people"}</span></TableCell>
                    <TableCell numeric className="max-md:hidden">{rupees(r.earned)}</TableCell>
                    <TableCell numeric className="max-md:hidden">{rupees(r.deducted)}</TableCell>
                    <TableCell numeric className="font-semibold">{rupees(r.net)}</TableCell>
                    <TableCell><RunState run={r} /></TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </div>
        {can("payroll:manage") && months.length > 0 && (
          <Panel title="Start a month" note="Works out everyone's pay from their salary, attendance and approved leave. You can check and change it before anyone else sees it.">
            <SendForm path="/payroll-runs" submit="Start" goTo="/payroll/:id" className="grid gap-4">
              <SelectField name="month" label="Month" options={months.map((m) => ({ value: m, label: showMonth(m) }))} />
            </SendForm>
          </Panel>
        )}
      </div>
    </>
  );
}
