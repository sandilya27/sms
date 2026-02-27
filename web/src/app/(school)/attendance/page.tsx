import type { Metadata } from "next";
import Link from "next/link";
import { DayNav } from "@/components/day-nav";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { className, dateFrom, showDay, showTime, today } from "@/lib/format";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "Attendance" };

export default async function Page({ searchParams }: PageProps<"/attendance">) {
  const date = dateFrom((await searchParams).date);
  const { can } = await getSchool();
  const { mode, registers } = await read<Schemas["RegisterDay"]>(`/registers?date=${date}`);
  const periods = mode === "period", future = date > today();
  const left = registers.filter((r) => !r.takenAt).length;
  return (
    <>
      <PageHeader title="Attendance" actions={can("staff_attendance:manage") && <Link href={`/attendance/staff?date=${date}`} className={buttonVariants({ variant: "outline" })}>Staff attendance</Link>}>
        {registers.length ? `${showDay(date)}. ${left ? `${left} of ${registers.length} registers still to take.` : "Every register is taken."}` : showDay(date)}
      </PageHeader>
      <DayNav path="/attendance" date={date} max={today()} />
      {registers.length === 0 ? (
        <Empty title="No registers for this day">{periods ? "Registers follow the timetable. There are no lessons for you on this day." : "There is no academic year on this date, or you don't teach a class in it."}</Empty>
      ) : (
        <Table label="Registers">
          <TableHeader><tr>{periods && <TableHead>Period</TableHead>}<TableHead>Class</TableHead>{periods && <TableHead>Lesson</TableHead>}<TableHead>Register</TableHead><TableHead numeric>Absent</TableHead><TableHead><span className="sr-only">Month</span></TableHead></tr></TableHeader>
          <TableBody>
            {registers.map((r) => {
              const name = className(r.section);
              return (
                <TableRow key={r.sectionId + r.periodId}>
                  {periods && <TableCell className="whitespace-nowrap">{r.period}<span className="block text-ink-soft">{showTime(r.startsAt)}</span></TableCell>}
                  <TableCell>{future ? <span className="font-semibold">{name}</span> : <Link className="font-semibold underline" href={`/attendance/${r.sectionId}?date=${date}${r.periodId ? `&period=${r.periodId}` : ""}`}>{name}</Link>}</TableCell>
                  {periods && <TableCell>{r.subject || "Class teacher"}<span className="block text-ink-soft">{r.teacher}</span></TableCell>}
                  <TableCell>{r.takenAt ? <><Tag tone="good">Taken</Tag> <span className="text-ink-soft">{r.takenBy}</span></> : <Tag tone="warn">To take</Tag>}</TableCell>
                  <TableCell numeric>{r.takenAt ? r.absent : ""}</TableCell>
                  <TableCell className="text-right"><Link className="underline" href={`/attendance/${r.sectionId}/month?month=${date.slice(0, 7)}`}>Month</Link></TableCell>
                </TableRow>
              );
            })}
          </TableBody>
        </Table>
      )}
    </>
  );
}
