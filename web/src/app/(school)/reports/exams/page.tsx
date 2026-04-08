import type { Metadata } from "next";
import Link from "next/link";
import { Figures, ReportTabs, Share } from "@/components/reports";
import { Button, buttonVariants } from "@/components/ui/button";
import { Select } from "@/components/ui/input";
import { Empty, PageHeader } from "@/components/ui/page";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { className } from "@/lib/format";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "Exam report" };

export default async function Page({ searchParams }: PageProps<"/reports/exams">) {
  const { can } = await getSchool();
  const asked = await searchParams;
  const exams = await read<Schemas["PublishedExam"][]>("/reports/exams");
  const exam = exams.find((e) => e.id === asked.exam) ?? exams[0];
  if (!exam) return <><PageHeader title="Exam report" /><ReportTabs can={can} current="/reports/exams" /><Empty title="No published results yet">Once you publish an <Link href="/exams" className="link">exam</Link>, its results are added up here.</Empty></>;
  const r = await read<Schemas["ExamReport"]>(`/reports/exams/${exam.id}`);
  const section = r.sections.find((s) => s.id === asked.section) ?? r.sections[0];
  const most = Math.max(1, ...r.grades.map((g) => g.students));
  const passed = (n: number, of: number) => `${n} of ${of}`;
  return (
    <>
      <PageHeader title="Exam report" actions={<a href={`/api/v1/reports/exams/${exam.id}/file.csv`} className={buttonVariants({ variant: "outline" })}>Download for a spreadsheet</a>}>
        {`${exam.name}, ${exam.year}. Added up from the report cards families received.`}
      </PageHeader>
      <ReportTabs can={can} current="/reports/exams" />
      {exams.length > 1 && (
        <form className="mb-6 flex gap-2">
          <Select name="exam" aria-label="Exam" defaultValue={exam.id} className="w-auto">{exams.map((e) => <option key={e.id} value={e.id}>{`${e.name}, ${e.year}`}</option>)}</Select>
          <Button type="submit" variant="outline">Show</Button>
        </form>
      )}
      <Figures items={[["Average", `${r.average}%`], ["Passed every subject", passed(r.passed, r.students), `The pass mark is ${r.passPercent}%`], ["Classes", String(r.sections.length)]]} />
      <div className="grid items-start gap-x-5 gap-y-10 xl:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
        <section>
          <h2 className="mb-3 text-lg font-semibold">By class</h2>
          <Table label="Results by class">
            <TableHeader><tr><TableHead>Class</TableHead><TableHead>Average</TableHead><TableHead numeric>Passed</TableHead></tr></TableHeader>
            <TableBody>
              {r.sections.map((s) => (
                <TableRow key={s.id} className={s.id === section?.id ? "bg-school-wash" : ""}>
                  <TableCell className="whitespace-nowrap"><Link href={`?exam=${exam.id}&section=${s.id}#subjects`} scroll={false} aria-current={s.id === section?.id ? "true" : undefined} className="link">{className(s.section)}</Link></TableCell>
                  <TableCell className="w-full"><Share percent={s.average} /></TableCell><TableCell numeric>{passed(s.passed, s.students)}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </section>
        <section>
          <h2 className="mb-3 text-lg font-semibold">Grades given</h2>
          <Table label="Students with each grade">
            <TableHeader><tr><TableHead>Grade</TableHead><TableHead><span className="sr-only">Compared</span></TableHead><TableHead numeric>Students</TableHead></tr></TableHeader>
            <TableBody>
              {r.grades.map((g) => (
                <TableRow key={g.grade}><TableCell className="font-medium">{g.grade}</TableCell><TableCell className="w-full align-middle"><span aria-hidden className="block h-4 rounded-r-[3px] bg-school" style={{ width: `${(g.students / most) * 100}%` }} /></TableCell><TableCell numeric>{g.students}</TableCell></TableRow>
              ))}
            </TableBody>
          </Table>
        </section>
      </div>
      {section && (
        <section id="subjects" className="mt-10 scroll-mt-24">
          <h2 className="mb-3 text-lg font-semibold">{`${className(section.section)}, by subject`}</h2>
          <Table label={`${className(section.section)} by subject`}>
            <TableHeader><tr><TableHead>Subject</TableHead><TableHead>Average</TableHead><TableHead numeric>Passed</TableHead><TableHead numeric>Absent</TableHead></tr></TableHeader>
            <TableBody>
              {r.subjects.filter((s) => s.sectionId === section.id).map((s) => (
                <TableRow key={s.subject}><TableCell className="font-medium whitespace-nowrap">{s.subject}</TableCell><TableCell className="w-full"><Share percent={s.average} /></TableCell><TableCell numeric>{passed(s.passed, s.sat)}</TableCell><TableCell numeric className={s.absent ? "" : "text-ink-soft"}>{s.absent}</TableCell></TableRow>
              ))}
            </TableBody>
          </Table>
        </section>
      )}
    </>
  );
}
