import type { Metadata } from "next";
import Link from "next/link";
import { Figures, ReportTabs, Share } from "@/components/reports";
import { Button, buttonVariants } from "@/components/ui/button";
import { Field } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Empty, PageHeader } from "@/components/ui/page";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { addDays, className, currentYear, dateFrom, showDate, today } from "@/lib/format";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "Attendance report" };

export default async function Page({ searchParams }: PageProps<"/reports/attendance">) {
  const { can } = await getSchool();
  const asked = await searchParams;
  const year = currentYear(await read<Schemas["AcademicYear"][]>("/academic-years"));
  let to = dateFrom(asked.to), from = asked.from ? dateFrom(asked.from) : year && year.startsOn <= to ? year.startsOn : addDays(to, -30);
  if (from > to) [from, to] = [to, from];
  if (from < addDays(to, -365)) from = addDays(to, -365); // the most the API adds up at once
  const below = Math.min(100, Math.max(1, Math.round(Number(asked.below)) || 75));
  const period = `from=${from}&to=${to}`;
  const r = await read<Schemas["AttendanceReport"]>(`/reports/attendance?${period}&below=${below}`);
  return (
    <>
      <PageHeader title="Attendance report" actions={r.students > 0 && <a href={`/api/v1/reports/attendance.csv?${period}`} className={buttonVariants({ variant: "outline" })}>Download every student</a>}>
        {`${showDate(from)} to ${showDate(to)}. A late student was there, and half a day missed counts as half.`}
      </PageHeader>
      <ReportTabs can={can} current="/reports/attendance" />
      <form className="mb-6 flex flex-wrap items-end gap-3">
        <Field label="From"><Input name="from" type="date" required defaultValue={from} max={today()} className="w-auto" /></Field>
        <Field label="To"><Input name="to" type="date" required defaultValue={to} max={today()} className="w-auto" /></Field>
        <Field label="Low is below (%)"><Input name="below" type="number" required min={1} max={100} defaultValue={below} className="w-28" /></Field>
        <Button type="submit" variant="outline">Show</Button>
      </form>
      {r.students === 0 ? <Empty title="No attendance in these days">Choose other days, or take attendance first.</Empty> : (
        <>
          <Figures items={[["Whole school", `${r.percent}%`], ["Students", String(r.students)], [`Below ${below}%`, String(r.low.length)]]} />
          <div className="grid items-start gap-x-5 gap-y-10 xl:grid-cols-2">
            <section>
              <h2 className="mb-3 text-lg font-semibold">By class</h2>
              <Table label="Attendance by class">
                <TableHeader><tr><TableHead>Class</TableHead><TableHead numeric className="max-sm:hidden">Students</TableHead><TableHead>Attendance</TableHead><TableHead numeric>Low</TableHead></tr></TableHeader>
                <TableBody>
                  {r.sections.map((s) => (
                    <TableRow key={s.id}><TableCell className="font-medium whitespace-nowrap">{className(s.section)}</TableCell><TableCell numeric className="max-sm:hidden">{s.students}</TableCell><TableCell className="w-full"><Share percent={s.percent} /></TableCell><TableCell numeric>{s.low}</TableCell></TableRow>
                  ))}
                </TableBody>
              </Table>
            </section>
            <section>
              <h2 className="mb-3 text-lg font-semibold">{`Students below ${below}%`}</h2>
              {r.low.length === 0 ? <Empty title="Nobody">{`Every student was here at least ${below}% of the time.`}</Empty> : (
                <Table label={`Students below ${below}%`}>
                  <TableHeader><tr><TableHead>Student</TableHead><TableHead numeric>Attendance</TableHead><TableHead numeric>Days</TableHead></tr></TableHeader>
                  <TableBody>
                    {r.low.slice(0, 50).map((s) => (
                      <TableRow key={s.id + s.section}>
                        <TableCell><Link href={`/students/${s.id}`} className="link">{s.name}</Link><span className="block text-xs text-ink-soft">{className(s.section)}{s.excused > 0 && `, ${s.excused} ${s.excused === 1 ? "day" : "days"} on approved leave`}</span></TableCell>
                        <TableCell numeric className="font-semibold">{s.percent}%</TableCell>
                        <TableCell numeric>{`${s.attended} of ${s.days}`}</TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              )}
              {r.low.length > 50 && <p className="mt-2 text-ink-soft">{`The lowest 50 of ${r.low.length}. The download has everyone.`}</p>}
            </section>
          </div>
        </>
      )}
    </>
  );
}
