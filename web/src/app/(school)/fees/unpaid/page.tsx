import type { Metadata } from "next";
import Link from "next/link";
import { FeeTabs } from "@/components/fees";
import { Pager, toQuery } from "@/components/people-list";
import { Button } from "@/components/ui/button";
import { Select } from "@/components/ui/input";
import { Empty, PageHeader } from "@/components/ui/page";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { className, rupees, showDate, showPhone } from "@/lib/format";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Overdue fees" };

export default async function Page({ searchParams }: PageProps<"/fees/unpaid">) {
  const { classId, page } = (await searchParams) as Record<string, string | undefined>;
  const [all, classes] = await Promise.all([read<Schemas["Overdue"][]>("/fee-dues" + toQuery({ classId })), read<Schemas["Named"][]>("/classes")]);
  const from = (Math.max(1, Number(page) || 1) - 1) * 50;
  const owed = all.reduce((n, o) => n + o.amount, 0);
  return (
    <>
      <PageHeader title="Overdue fees">
        {all.length ? `${all.length.toLocaleString("en-IN")} ${all.length === 1 ? "student owes" : "students owe"} ${rupees(owed)} past the due date. Families are reminded in the app once a month.` : "Students with fees past their due date, most owed first."}
      </PageHeader>
      <FeeTabs current="/fees/unpaid" />
      <form className="mb-4 flex flex-wrap gap-2">
        <Select name="classId" aria-label="Class" defaultValue={classId ?? ""} className="w-auto">
          <option value="">Every class</option>
          {classes.map((c) => <option key={c.id} value={c.id}>{className(c.name)}</option>)}
        </Select>
        <Button type="submit" variant="outline">Show</Button>
      </form>
      {all.length === 0 ? <Empty title="Nothing is overdue">Everyone here has paid what was due.</Empty> : (
        <Table label="Overdue fees">
          <TableHeader><tr><TableHead>Student</TableHead><TableHead>Guardian</TableHead><TableHead className="max-sm:hidden">Oldest due date</TableHead><TableHead numeric>Overdue</TableHead></tr></TableHeader>
          <TableBody>
            {all.slice(from, from + 50).map((o) => (
              <TableRow key={o.studentId}>
                <TableCell><Link href={`/students/${o.studentId}/fees`} className="link">{o.name}</Link><span className="block text-xs text-ink-soft">{o.hasLeft ? "Left the school" : o.section ? className(o.section) : "Not in a class"}, {o.admissionNo}</span></TableCell>
                <TableCell>{o.guardian || <span className="text-ink-soft">Not recorded</span>}{o.phone && <a href={`tel:${o.phone}`} className="block w-fit whitespace-nowrap underline">{showPhone(o.phone)}</a>}</TableCell>
                <TableCell className="whitespace-nowrap max-sm:hidden">{showDate(o.oldest)}<span className="block text-xs text-ink-soft">{o.invoices} {o.invoices === 1 ? "invoice" : "invoices"}</span></TableCell>
                <TableCell numeric className="font-semibold">{rupees(o.amount)}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
      <Pager path="/fees/unpaid" query={{ classId, page }} total={all.length} />
    </>
  );
}
