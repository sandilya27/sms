import type { Metadata } from "next";
import Link from "next/link";
import { ActionButton } from "@/components/action-button";
import { SendForm, TextField } from "@/components/send-form";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader, Panel } from "@/components/ui/page";
import { Notice, Tag } from "@/components/ui/status";
import type { Schemas } from "@/lib/api";
import { className, showDate, showDay, showTime } from "@/lib/format";
import { getSchool, read } from "@/lib/server";
import { cn } from "@/lib/utils";

export const metadata: Metadata = { title: "Exam" };

export default async function Page({ params }: PageProps<"/exams/[id]">) {
  const { id } = await params;
  const { can } = await getSchool();
  const manage = can("exams:manage");
  const [exam, classes] = await Promise.all([read<Schemas["Exam"]>(`/exams/${id}`), can("exams:manage") ? read<Schemas["Named"][]>("/classes") : []]);
  const sections = Object.values(Object.groupBy(exam.sheets, (s) => s.sectionId)).map((s) => s!);
  const left = exam.sheets.filter((s) => s.done < s.students).length;
  return (
    <>
      <PageHeader title={exam.name} actions={manage && (
        <div className="flex flex-wrap gap-2">
          {!exam.publishedAt && <Link href={`/exams/${id}/papers`} className={buttonVariants({ variant: "outline" })}>Papers and dates</Link>}
          <Link href={`/exams?year=${exam.yearId}`} className={buttonVariants({ variant: "outline" })}>All exams</Link>
        </div>
      )}>
        {exam.year}. {exam.publishedAt ? `Results published on ${showDate(exam.publishedAt)}.` : "Results are not published. Families see nothing yet."}
      </PageHeader>

      {exam.sheets.length === 0 ? (
        <Empty title="No papers yet">{manage ? <>Choose what each class sits, its dates and its marks. <Link href={`/exams/${id}/papers`} className="link">Set the papers</Link></> : "Your classes have no papers in this exam."}</Empty>
      ) : (
        <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_22rem]">
          <Panel title="Marks" flush actions={<span className="text-ink-soft">{left ? `${left} of ${exam.sheets.length} mark sheets to finish` : "Every mark is in"}</span>}>
            <ul className="divide-y">
              {sections.map((sheets) => (
                <li key={sheets[0].sectionId} className="grid gap-3 px-5 py-4 md:grid-cols-[8rem_minmax(0,1fr)]">
                  <Link href={`/exams/${id}/sections/${sheets[0].sectionId}`} className="link w-fit">{className(sheets[0].section)}</Link>
                  <ul className="flex flex-wrap gap-2">
                    {sheets.map((s) => {
                      const done = s.done >= s.students;
                      const text = <><span className="font-medium">{s.subject}</span> <span className={cn(done ? "text-good" : "text-ink-soft")}>{done ? "Done" : `${s.done} of ${s.students}`}</span></>;
                      const style = cn("flex min-h-9 items-center gap-2 rounded-md border px-3 pointer-coarse:min-h-11", done && "border-transparent bg-good-wash");
                      return <li key={s.paperId}>{s.yours ? <Link href={`/exams/${id}/marks/${s.paperId}/${s.sectionId}`} className={cn(style, "transition-colors duration-100 hover:border-school hover:text-school")}>{text}</Link> : <span className={style}>{text}</span>}</li>;
                    })}
                  </ul>
                </li>
              ))}
            </ul>
          </Panel>

          <div className="grid gap-5">
            {manage && (
              <Panel title="Results">
                {exam.publishedAt ? (
                  <div className="grid justify-items-start gap-4">
                    <Tag tone="good">Published</Tag>
                    <p className="text-ink-soft">Report cards are with families, and marks are closed. Reopen the exam to correct something. The cards are withdrawn until you publish again.</p>
                    <ActionButton method="DELETE" path={`/exams/${id}/publish`} confirm="Withdraw every report card?" danger>Reopen</ActionButton>
                  </div>
                ) : (
                  <div className="grid justify-items-start gap-4">
                    {left > 0 ? <Notice tone="note">{`Finish ${left} mark ${left === 1 ? "sheet" : "sheets"} first. Mark a student absent if they missed a paper.`}</Notice>
                      : <p className="text-ink-soft">This makes a report card for every student, closes the marks and tells families.</p>}
                    {left === 0 && <ActionButton method="POST" path={`/exams/${id}/publish`} confirm={`Publish ${exam.name} to families?`}>Publish results</ActionButton>}
                  </div>
                )}
              </Panel>
            )}
            <Schedule exam={exam} classes={classes} />
            {manage && (
              <Panel title="Exam details">
                <SendForm method="PUT" path={`/exams/${id}`} submit="Save name" done="Saved."><TextField name="name" label="Name" required maxLength={60} defaultValue={exam.name} /></SendForm>
              </Panel>
            )}
          </div>
        </div>
      )}
    </>
  );
}

function Schedule({ exam, classes }: { exam: Schemas["Exam"]; classes: Schemas["Named"][] }) {
  // Teachers can't list the school's classes, so their papers show for the sections they teach.
  const names = new Map(classes.map((c) => [c.id, className(c.name)]));
  const paperOf = new Map(exam.sheets.map((s) => [s.paperId, className(s.section)]));
  const order = [...paperOf.keys()]; // sheets come in the school's class order
  const byClass = Object.entries(Object.groupBy(exam.papers.filter((p) => names.has(p.classId) || paperOf.has(p.id)), (p) => p.classId))
    .sort(([, a], [, b]) => order.findIndex((id) => a!.some((p) => p.id === id)) - order.findIndex((id) => b!.some((p) => p.id === id)));
  return (
    <Panel title="Exam dates" flush>
      {byClass.map(([id, papers]) => (
        <details key={id} open={byClass.length === 1} className="border-b px-5 py-3 last:border-0">
          <summary className="disclose">{names.get(id) ?? paperOf.get(papers![0].id)}</summary>
          <ul className="mt-2 grid gap-2">
            {papers!.map((p) => (
              <li key={p.id} className="flex justify-between gap-4">
                <span className="font-medium">{p.subject}<span className="block font-normal text-ink-soft">{p.maxMarks} marks{p.internalMax > 0 && `, ${p.internalMax} internal`}</span></span>
                <span className="text-right text-ink-soft">{p.date ? <>{showDay(p.date)}<span className="block">{showTime(p.startsAt)} to {showTime(p.endsAt)}</span></> : "No sitting"}</span>
              </li>
            ))}
          </ul>
        </details>
      ))}
    </Panel>
  );
}
