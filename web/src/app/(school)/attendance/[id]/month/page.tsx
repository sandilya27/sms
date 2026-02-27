import type { Metadata } from "next";
import Link from "next/link";
import { DayMark, percent } from "@/components/attendance-summary";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader } from "@/components/ui/page";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { className, today } from "@/lib/format";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Month" };

const move = (month: string, by: number) => new Date(Date.UTC(+month.slice(0, 4), +month.slice(5) - 1 + by, 1)).toISOString().slice(0, 7);

export default async function Page({ params, searchParams }: PageProps<"/attendance/[id]/month">) {
  const { id } = await params;
  const asked = String((await searchParams).month ?? "");
  const month = /^20\d\d-(0[1-9]|1[0-2])$/.test(asked) ? asked : today().slice(0, 7);
  const [section, students] = await Promise.all([
    read<Schemas["SectionDetail"]>(`/sections/${id}`),
    read<Schemas["MonthStudent"][]>(`/sections/${id}/attendance?month=${month}`),
  ]);
  const dates = [...new Set(students.flatMap((s) => s.marks.map((d) => d.date)))].sort();
  const title = new Date(month + "-01").toLocaleDateString("en-IN", { month: "long", year: "numeric", timeZone: "UTC" });
  const style = buttonVariants({ variant: "outline" });
  return (
    <>
      <PageHeader title={className(`${section.className} ${section.name}`)}>{`Attendance in ${title}.`}</PageHeader>
      <nav aria-label="Months" className="mb-6 flex flex-wrap gap-2 print:hidden">
        <Link href={`?month=${move(month, -1)}`} className={style}>{"Previous month"}</Link>
        {month < today().slice(0, 7) && <Link href={`?month=${move(month, 1)}`} className={style}>Next month</Link>}
      </nav>
      {students.length === 0 ? (
        <Empty title="No registers this month">Marks appear here once attendance is taken.</Empty>
      ) : (
        <>
          <Table label={`Attendance in ${title}`} className="w-auto">
            <TableHeader>
              <tr>
                <TableHead className="sticky left-0 bg-paper pr-4">Student</TableHead>
                {dates.map((d) => <TableHead key={d} className="px-1 text-center"><Link href={`/attendance?date=${d}`} className="underline">{+d.slice(8)}</Link></TableHead>)}
                <TableHead numeric>Attended</TableHead>
              </tr>
            </TableHeader>
            <TableBody>
              {students.map((s) => (
                <TableRow key={s.id} className="group">
                  <TableCell className="sticky left-0 bg-paper py-1 pr-4 align-middle font-semibold group-hover:bg-wash sm:whitespace-nowrap"><Link href={`/students/${s.id}/attendance`} className="underline">{s.name}</Link></TableCell>
                  {dates.map((d) => {
                    const day = s.marks.find((m) => m.date === d);
                    return <TableCell key={d} className="px-1 py-1 text-center align-middle">{day && <DayMark day={day} />}</TableCell>;
                  })}
                  <TableCell numeric className="py-1 align-middle font-semibold">{percent(s)}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          <p className="mt-4 text-ink-soft">P present, A absent, L late, E absent on approved leave. 2/8 means 2 of 8 periods missed.</p>
        </>
      )}
    </>
  );
}
