import { Empty } from "@/components/ui/page";
import { Mark, Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { showDay } from "@/lib/format";

type Day = Schemas["Day"];

export const percent = (s: { days: number; attended: number }) => (s.days ? `${Math.round((s.attended / s.days) * 100)}%` : "");

/** One day as a letter, or as lessons missed when only part of the day was. */
export function DayMark({ day }: { day: Day }) {
  if (day.halfDay) return <Tag tone="note">Half day</Tag>;
  if (day.missed > 0 && day.missed < day.lessons) {
    return <span title={`Missed ${day.missed} of ${day.lessons} periods`} className="inline-grid h-7 place-items-center rounded-sm bg-bad-wash px-1 text-xs font-bold whitespace-nowrap text-bad">{day.missed}/{day.lessons}</span>;
  }
  return <Mark value={day.missed ? (day.excused ? "excused" : "absent") : day.late ? "late" : "present"} />;
}

export function AttendanceSummary({ summary }: { summary: Schemas["Summary"] }) {
  const days = summary.marks.filter((d) => d.missed || d.late || d.halfDay);
  if (!summary.days) return <Empty title="No attendance yet">It appears here after the first register of the year.</Empty>;
  return (
    <>
      <div className="mb-6 max-w-3xl rounded-lg border bg-paper p-5">
        <p className="text-lg"><strong className="mr-1 text-3xl font-semibold tracking-[-0.03em]">{percent(summary)}</strong> this year: {Math.round(summary.attended * 100) / 100} of {summary.days} {summary.days === 1 ? "day" : "days"}.</p>
        <div aria-hidden className="mt-3 h-2 overflow-hidden rounded-full bg-school-wash"><div className="h-full bg-school" style={{ width: `${(summary.attended / summary.days) * 100}%` }} /></div>
      </div>
      <h2 className="mb-3 text-lg font-semibold">Absent or late</h2>
      {days.length === 0 ? <p className="max-w-3xl rounded-lg border bg-paper px-5 py-5 text-ink-soft">Never absent or late.</p> : (
        <div className="max-w-3xl">
          <Table label="Absent or late">
            <TableHeader><tr><TableHead>Date</TableHead><TableHead>Mark</TableHead><TableHead>Details</TableHead></tr></TableHeader>
            <TableBody>
              {days.map((d) => (
                <TableRow key={d.date}>
                  <TableCell className="align-middle font-medium whitespace-nowrap">{showDay(d.date)}</TableCell>
                  <TableCell className="py-1 align-middle"><DayMark day={d} /></TableCell>
                  <TableCell className="align-middle">{[d.lessons > 1 && d.missed && `Missed ${d.missed} of ${d.lessons} periods`, d.missed && d.excused && "On approved leave", !d.missed && d.late && "Late"].filter(Boolean).join(". ")}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      )}
    </>
  );
}
