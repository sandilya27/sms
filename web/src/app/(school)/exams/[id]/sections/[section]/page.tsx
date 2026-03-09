import type { Metadata } from "next";
import Link from "next/link";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { className } from "@/lib/format";
import { read } from "@/lib/server";
import { cn } from "@/lib/utils";
import { RemarksForm } from "./remarks";

export const metadata: Metadata = { title: "Results" };

export default async function Page({ params }: PageProps<"/exams/[id]/sections/[section]">) {
  const { id, section } = await params;
  const sheet = await read<Schemas["ResultSheet"]>(`/exams/${id}/sections/${section}`);
  const subjects = sheet.students[0]?.subjects ?? [];
  return (
    <>
      <PageHeader title={`${className(sheet.section)}, ${sheet.exam}`} actions={
        <div className="flex flex-wrap gap-2">
          {/* A PDF from the API, so not a page of this site. */}
          {sheet.published && <a href={`/api/v1/exams/${id}/sections/${section}/report-cards`} target="_blank" className={buttonVariants()}>Print report cards</a>}
          <Link href={`/exams/${id}`} className={buttonVariants({ variant: "outline" })}>Back to exam</Link>
        </div>
      }>
        {sheet.year}. {sheet.published ? "Published to families." : "Worked out from the marks entered so far. Families can't see this yet."}
      </PageHeader>
      {sheet.students.length === 0 ? (
        <Empty title="Nothing to show">This class has no papers in this exam, or no students.</Empty>
      ) : (
        <div className="grid gap-8">
          <Table label="Results">
            <TableHeader>
              <tr>
                <TableHead>Student</TableHead>
                {subjects.map((s) => <TableHead key={s.subject} numeric>{s.subject}<span className="block font-normal">/ {s.maxMarks + s.internalMax}</span></TableHead>)}
                <TableHead numeric>Total</TableHead><TableHead numeric>Percent</TableHead><TableHead>Grade</TableHead>
              </tr>
            </TableHeader>
            <TableBody>
              {sheet.students.map((s) => (
                <TableRow key={s.id}>
                  <TableCell className="min-w-36">
                    {s.cardId ? <Link href={`/students/${s.id}/results?card=${s.cardId}`} className="link">{s.name}</Link> : <span className="font-medium">{s.name}</span>}
                    {!s.complete && <span className="block text-xs text-ink-soft">Marks missing</span>}
                  </TableCell>
                  {s.subjects.map((j) => (
                    <TableCell key={j.subject} numeric className={cn(j.entered && !j.passed && "font-semibold text-bad")}>
                      {j.entered ? (j.absent && !j.total ? "Absent" : j.total) : <span className="text-ink-soft">–</span>}
                    </TableCell>
                  ))}
                  <TableCell numeric>{s.outOf ? `${s.total} / ${s.outOf}` : ""}</TableCell>
                  <TableCell numeric className="font-semibold">{s.outOf ? `${s.percent}%` : ""}</TableCell>
                  <TableCell>{s.grade && <Tag tone={s.passed ? "good" : "warn"}>{s.grade}</Tag>}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          {(sheet.yours || sheet.published) && <RemarksForm path={`/exams/${id}/sections/${section}/remarks`} students={sheet.students} closed={sheet.published || !sheet.yours} />}
        </div>
      )}
    </>
  );
}
