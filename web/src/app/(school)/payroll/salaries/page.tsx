import type { Metadata } from "next";
import Link from "next/link";
import { PayrollTabs } from "@/components/payroll";
import { Empty, PageHeader } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { rupees, showMonth } from "@/lib/format";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Salaries" };

export default async function Page() {
  const all = await read<Schemas["SalaryRow"][]>("/salaries");
  const missing = all.filter((s) => !s.since).length;
  return (
    <>
      <PageHeader title="Salaries">{missing ? `${missing} of ${all.length} people have no salary set, so payroll leaves them out.` : "What everyone earns in a full month."}</PageHeader>
      <PayrollTabs current="/payroll/salaries" />
      {all.length === 0 ? <Empty title="Nobody works here yet"><Link href="/staff/new" className="text-ink underline">Add your teachers and staff</Link> first.</Empty> : (
        <Table label="Salaries">
          <TableHeader><tr><TableHead>Name</TableHead><TableHead className="max-md:hidden">Since</TableHead><TableHead numeric className="max-sm:hidden">Earnings</TableHead><TableHead numeric className="max-sm:hidden">Deductions</TableHead><TableHead numeric>Take-home pay</TableHead></tr></TableHeader>
          <TableBody>
            {all.map((s) => (
              <TableRow key={s.id}>
                <TableCell><Link href={`/staff/${s.id}/salary`} className="link">{s.name}</Link><span className="block text-xs text-ink-soft">{s.jobTitle || s.employeeNo}</span></TableCell>
                <TableCell className="max-md:hidden">{s.since && showMonth(s.since)}</TableCell>
                <TableCell numeric className="max-sm:hidden">{s.since && rupees(s.earned)}</TableCell>
                <TableCell numeric className="max-sm:hidden">{s.since && rupees(s.deducted)}</TableCell>
                <TableCell numeric className="font-semibold">{s.since ? rupees(s.earned - s.deducted) : <Tag tone="warn">Not set</Tag>}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </>
  );
}
