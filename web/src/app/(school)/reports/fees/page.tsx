import type { Metadata } from "next";
import Link from "next/link";
import { Figures, ReportTabs, Share } from "@/components/reports";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader } from "@/components/ui/page";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { YearTabs } from "@/components/year-tabs";
import type { Schemas } from "@/lib/api";
import { className, currentYear, rupees, showMonth } from "@/lib/format";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "Fee report" };

/** What has come in, of what families were asked for after concessions. */
const collected = (f: Schemas["SectionFees"]) => (f.billed > f.waived ? Math.round((f.paid / (f.billed - f.waived)) * 1000) / 10 : 100);

export default async function Page({ searchParams }: PageProps<"/reports/fees">) {
  const { can } = await getSchool();
  const years = await read<Schemas["AcademicYear"][]>("/academic-years");
  const wanted = (await searchParams).year;
  const year = years.find((y) => y.id === wanted) ?? currentYear(years);
  if (!year) return <><PageHeader title="Fee report" /><ReportTabs can={can} current="/reports/fees" /><Empty title="No academic year yet">Fees are added up by year.</Empty></>;
  const r = await read<Schemas["FeeReport"]>(`/reports/fees?yearId=${year.id}`);
  const t = r.total, most = Math.max(1, ...r.months.map((m) => m.received));
  return (
    <>
      <PageHeader title="Fee report" actions={t.students > 0 && <a href={`/api/v1/reports/fees.csv?yearId=${year.id}`} className={buttonVariants({ variant: "outline" })}>Download every student</a>}>
        {`Everything families were asked to pay for ${year.name}, and what came in.`}
      </PageHeader>
      <ReportTabs can={can} current="/reports/fees" />
      <YearTabs years={years} current={year.id} path="/reports/fees" />
      {t.students === 0 ? <Empty title={`Nothing was billed for ${year.name}`}>Send invoices from <Link href="/fees" className="link">Fees</Link>, and they are added up here.</Empty> : (
        <>
          <Figures items={[["Billed", rupees(t.billed), t.waived ? `${rupees(t.waived)} taken off as concessions` : undefined], ["Collected", rupees(t.paid), `${collected(t)}% of what was due after concessions`], ["Still to pay", rupees(t.balance)], ["Overdue", rupees(t.overdue), `${t.owing} ${t.owing === 1 ? "student" : "students"}`]]} />
          <h2 className="mb-3 text-lg font-semibold">By class</h2>
          <Table label={`Fees by class in ${year.name}`}>
            <TableHeader><tr><TableHead>Class</TableHead><TableHead numeric className="max-sm:hidden">Billed</TableHead><TableHead numeric className="max-lg:hidden">Concession</TableHead><TableHead numeric className="max-sm:hidden">Collected</TableHead><TableHead>Share collected</TableHead><TableHead numeric>Overdue</TableHead></tr></TableHeader>
            <TableBody>
              {r.sections.map((s) => (
                <TableRow key={s.section}>
                  <TableCell className="font-medium whitespace-nowrap">{s.section ? className(s.section) : "No class"}</TableCell>
                  <TableCell numeric className="max-sm:hidden">{rupees(s.billed)}</TableCell><TableCell numeric className="max-lg:hidden">{rupees(s.waived)}</TableCell><TableCell numeric className="max-sm:hidden">{rupees(s.paid)}</TableCell>
                  <TableCell className="w-2/5"><Share percent={collected(s)} /></TableCell>
                  <TableCell numeric className={s.overdue > 0 ? "font-semibold" : "text-ink-soft"}>{rupees(s.overdue)}{s.owing > 0 && <span className="block text-xs font-normal text-ink-soft">{`${s.owing} ${s.owing === 1 ? "student" : "students"}`}</span>}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          <h2 className="mt-10 text-lg font-semibold">Month by month</h2>
          <p className="mb-3 max-w-[65ch] text-ink-soft">All money by the day it moved, whichever year it was billed for.</p>
          <Table label="Money received each month">
            <TableHeader><tr><TableHead>Month</TableHead><TableHead className="max-sm:hidden"><span className="sr-only">Compared</span></TableHead><TableHead numeric>Received</TableHead><TableHead numeric>Refunded</TableHead></tr></TableHeader>
            <TableBody>
              {r.months.map((m) => (
                <TableRow key={m.month}>
                  <TableCell className="whitespace-nowrap">{showMonth(m.month)}</TableCell>
                  <TableCell className="w-full align-middle max-sm:hidden"><span aria-hidden className="block h-4 rounded-r-[3px] bg-school" style={{ width: `${(m.received / most) * 100}%` }} /></TableCell>
                  <TableCell numeric className="font-medium">{rupees(m.received)}</TableCell><TableCell numeric className={m.refunded ? "" : "text-ink-soft"}>{rupees(m.refunded)}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </>
      )}
    </>
  );
}
