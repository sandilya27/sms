import type { Metadata } from "next";
import { ActionButton } from "@/components/action-button";
import { DayNav } from "@/components/day-nav";
import { SelectField, SendForm } from "@/components/send-form";
import { Empty, PageHeader } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import type { Schemas } from "@/lib/api";
import { className, dateFrom, showDay, showTime } from "@/lib/format";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Cover" };

export default async function Page({ searchParams }: PageProps<"/timetable/cover">) {
  const date = dateFrom((await searchParams).date);
  const { lessons, free } = await read<Schemas["CoverDay"]>(`/cover?date=${date}`);
  const open = lessons.filter((l) => !l.cover).length;
  return (
    <>
      <PageHeader title="Cover">{`${showDay(date)}. ${lessons.length ? (open ? `${open} of ${lessons.length} lessons need a teacher.` : "Every lesson is covered.") : ""}`}</PageHeader>
      <DayNav path="/timetable/cover" date={date} />
      {lessons.length === 0 ? (
        <Empty title="No lessons need cover">Lessons appear here when their teacher has approved leave or is marked absent.</Empty>
      ) : (
        <ul className="max-w-3xl border-t-2 border-ink">
          {lessons.map((l) => {
            const options = free.filter((t) => t.periodId === l.periodId).map((t) => ({ value: t.id, label: t.name }));
            const path = `/cover/${l.slotId}?date=${date}`;
            return (
              <li key={l.slotId} className="grid gap-4 border-b border-rule py-4 sm:grid-cols-2">
                <div>
                  <p className="font-semibold">{l.period}, {showTime(l.startsAt)}: {className(l.section)}, {l.subject || "class teacher"}</p>
                  <p className="text-ink-soft">{l.teacher}{l.reason ? `: ${l.reason.toLowerCase()}` : " is back"}</p>
                </div>
                {l.cover ? (
                  <div className="flex flex-wrap items-center gap-3">
                    <Tag tone={l.coverAway ? "bad" : "good"}>{l.coverAway ? `${l.cover} is away too` : `Covered by ${l.cover}`}</Tag>
                    <ActionButton method="DELETE" path={path}>Remove cover</ActionButton>
                  </div>
                ) : options.length === 0 ? <p className="font-semibold text-bad">No teacher is free in this period.</p> : (
                  <SendForm method="PUT" path={path} submit="Save cover" className="grid gap-3">
                    <SelectField name="employeeId" label="Free teachers" required empty="Choose" options={options} />
                  </SendForm>
                )}
              </li>
            );
          })}
        </ul>
      )}
    </>
  );
}
