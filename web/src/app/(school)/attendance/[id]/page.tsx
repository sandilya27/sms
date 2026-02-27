import type { Metadata } from "next";
import Link from "next/link";
import { LocalTime } from "@/components/local-time";
import { MarkForm } from "@/components/mark-form";
import { toQuery } from "@/components/people-list";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { className, dateFrom, showDay } from "@/lib/format";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Register" };

export default async function Page({ params, searchParams }: PageProps<"/attendance/[id]">) {
  const { id } = await params;
  const q = await searchParams, date = dateFrom(q.date);
  const path = `/sections/${id}/register` + toQuery({ date, period: String(q.period ?? "") });
  const r = await read<Schemas["Register"]>(path);
  return (
    <>
      <PageHeader title={className(r.section)} actions={<Link href={`/attendance?date=${date}`} className={buttonVariants({ variant: "outline" })}>All registers</Link>}>
        {showDay(date)}{r.period && `, ${r.period}`}. {r.takenAt ? <>Taken by {r.takenBy}, <LocalTime value={r.takenAt} />.</> : "Everyone starts present. Mark who isn't."}
      </PageHeader>
      {r.students.length === 0 ? (
        <Empty title="No students">Students appear here once the office places them in this class.</Empty>
      ) : (
        <MarkForm key={path} path={path} taken={Boolean(r.takenAt)} people={r.students.map((s) => ({ ...s, detail: s.admissionNo }))} />
      )}
    </>
  );
}
