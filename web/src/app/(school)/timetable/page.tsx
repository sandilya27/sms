import type { Metadata } from "next";
import Link from "next/link";
import { LessonPicker } from "@/components/lesson-picker";
import { Button, buttonVariants } from "@/components/ui/button";
import { Select } from "@/components/ui/input";
import { Empty, PageHeader } from "@/components/ui/page";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { className, dayNames, showTime } from "@/lib/format";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "Timetable" };

export default async function Page({ searchParams }: PageProps<"/timetable">) {
  const q = await searchParams;
  const { can, school } = await getSchool();
  const manage = can("timetable:manage"), edit = manage && q.edit === "1";
  const [sections, periods] = await Promise.all([read<Schemas["TimetableSection"][]>("/timetable/sections"), read<Schemas["Period"][]>("/periods")]);
  const id = sections.find((s) => s.id === q.section)?.id ?? sections[0]?.id;
  const outline = buttonVariants({ variant: "outline" });
  return (
    <>
      <PageHeader title="Timetable" actions={
        <div className="flex flex-wrap gap-2 print:hidden">
          {school.roles.includes("teacher") && <Link href="/timetable/mine" className={outline}>My lessons</Link>}
          {manage && <><Link href="/timetable/cover" className={outline}>Cover</Link><Link href="/timetable/periods" className={outline}>Periods</Link></>}
          {manage && id && periods.length > 0 && (edit ? <Link href={`/timetable?section=${id}`} className={buttonVariants()}>Done</Link> : <Link href={`/timetable?section=${id}&edit=1`} className={buttonVariants()}>Edit lessons</Link>)}
        </div>
      }>
        {edit ? "Each choice is saved at once. Subjects come from the class page." : undefined}
      </PageHeader>
      {!id || periods.length === 0 ? (
        <Empty title="No timetable yet">
          {!manage ? "It appears here once the school has made it." : !periods.length ? <>Start by adding your <Link href="/timetable/periods" className="text-ink underline">periods</Link>.</> : <>Add a <Link href="/classes" className="text-ink underline">class</Link> for the current year first.</>}
        </Empty>
      ) : (
        <>
          {sections.length > 1 && (
            <form className="mb-6 flex flex-wrap gap-2 print:hidden">
              <Select key={id} name="section" aria-label="Class" defaultValue={id} className="w-auto">
                {sections.map((s) => <option key={s.id} value={s.id}>{className(s.name)} ({s.year})</option>)}
              </Select>
              {edit && <input type="hidden" name="edit" value="1" />}
              <Button type="submit" variant="outline">Show</Button>
            </form>
          )}
          <Week id={id} periods={periods} edit={edit} />
        </>
      )}
    </>
  );
}

async function Week({ id, periods, edit }: { id: string; periods: Schemas["Period"][]; edit: boolean }) {
  const t = await read<Schemas["SectionTimetable"]>(`/sections/${id}/timetable`);
  const options = edit ? (await read<Schemas["SectionDetail"]>(`/sections/${id}`)).teachers.map((x) => ({ value: x.id, label: `${x.subject || "Class teacher"} (${x.teacher})` })) : [];
  return (
    <>
      <h2 className="mb-3 text-lg font-semibold">{className(t.name)}</h2>
      {edit && options.length === 0 && <p className="mb-4 text-ink-soft">Nobody teaches this class yet. <Link href={`/classes/${id}`} className="text-ink underline">Choose its teachers</Link> first.</p>}
      <Table label={`Timetable for ${className(t.name)}`}>
        <TableHeader><tr><TableHead className="sticky left-0 bg-paper">Period</TableHead>{dayNames.map((d) => <TableHead key={d}>{d}</TableHead>)}</tr></TableHeader>
        <TableBody>
          {periods.map((p) => (
            <TableRow key={p.id} className="group">
              <TableCell className="sticky left-0 bg-paper whitespace-nowrap group-hover:bg-wash"><span className="block font-semibold">{p.name}</span><span className="text-ink-soft">{showTime(p.startsAt)}</span></TableCell>
              {dayNames.map((name, i) => {
                const l = t.lessons.find((x) => x.day === i + 1 && x.periodId === p.id);
                return (
                  <TableCell key={name} className="min-w-28">
                    {edit ? <LessonPicker key={id} section={id} day={i + 1} periodId={p.id} label={`${name}, ${p.name}`} value={l?.assignmentId ?? ""} options={options} />
                      : l && <><span className="block font-semibold">{l.subject || "Class teacher"}</span><span className="text-ink-soft">{l.teacher}</span></>}
                  </TableCell>
                );
              })}
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </>
  );
}
