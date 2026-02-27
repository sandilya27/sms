import type { Metadata } from "next";
import Link from "next/link";
import { DayNav } from "@/components/day-nav";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { addDays, className, dateFrom, showDay, showTime } from "@/lib/format";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "My lessons" };

export default async function Page({ searchParams }: PageProps<"/timetable/mine">) {
  const asked = dateFrom((await searchParams).from);
  const from = addDays(asked, -((new Date(asked).getUTCDay() + 6) % 7)); // the Monday of that week
  const lessons = await read<Schemas["MyLesson"][]>(`/timetable/mine?from=${from}`);
  return (
    <>
      <PageHeader title="My lessons" actions={<Link href="/timetable" className={buttonVariants({ variant: "outline" })}>Class timetables</Link>}>{`Week from ${showDay(from)}.`}</PageHeader>
      <DayNav path="/timetable/mine" date={from} name="from" step={7} />
      {lessons.length === 0 ? (
        <Empty title="No lessons this week">Lessons appear here once the school puts you on the timetable.</Empty>
      ) : (
        <Table label="My lessons">
          <TableHeader><tr><TableHead>Day</TableHead><TableHead>Period</TableHead><TableHead>Class</TableHead><TableHead>Subject</TableHead><TableHead>Cover</TableHead></tr></TableHeader>
          <TableBody>
            {lessons.map((l, i) => (
              <TableRow key={l.date + l.periodId + l.sectionId}>
                <TableCell className="font-semibold whitespace-nowrap">{lessons[i - 1]?.date !== l.date && showDay(l.date)}</TableCell>
                <TableCell className="whitespace-nowrap">{l.period}<span className="block text-ink-soft">{showTime(l.startsAt)}</span></TableCell>
                <TableCell className="font-semibold">{className(l.section)}</TableCell>
                <TableCell>{l.subject || "Class teacher"}</TableCell>
                <TableCell>{l.coveringFor && <Tag tone="note">{`You cover for ${l.coveringFor}`}</Tag>}{l.coveredBy && <Tag tone="warn">{`Covered by ${l.coveredBy}`}</Tag>}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </>
  );
}
