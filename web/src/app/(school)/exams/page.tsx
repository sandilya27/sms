import type { Metadata } from "next";
import Link from "next/link";
import { SelectField, SendForm, TextField } from "@/components/send-form";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader, Panel } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { YearTabs } from "@/components/year-tabs";
import type { Schemas } from "@/lib/api";
import { currentYear, showDate, today } from "@/lib/format";
import { getSchool, read } from "@/lib/server";
import { cn } from "@/lib/utils";

export const metadata: Metadata = { title: "Exams" };

export default async function Page({ searchParams }: PageProps<"/exams">) {
  const { can } = await getSchool();
  const manage = can("exams:manage");
  const years = await read<Schemas["AcademicYear"][]>("/academic-years");
  const wanted = (await searchParams).year;
  const year = years.find((y) => y.id === wanted) ?? currentYear(years);
  if (!year) return <><PageHeader title="Exams" /><Empty title="Start with an academic year">Exams belong to a year. <Link href="/academic-years" className="link">Add the current year</Link> first.</Empty></>;
  const exams = await read<Schemas["ExamRow"][]>(`/academic-years/${year.id}/exams`);
  const now = today();
  return (
    <>
      <PageHeader title="Exams" actions={manage && <Link href="/exams/grades" className={buttonVariants({ variant: "outline" })}>Grades and pass mark</Link>}>
        Set the papers, enter marks, then publish to send report cards to families.
      </PageHeader>
      <YearTabs years={years} current={year.id} path="/exams" />
      <div className={cn("grid items-start gap-5", manage && "xl:grid-cols-[minmax(0,1fr)_20rem]")}>
        {exams.length === 0 ? (
          <Empty title={`No exams in ${year.name}`}>{manage ? "Add the first one, such as Half-yearly, with the form on this page." : "Exams appear here once the school adds them."}</Empty>
        ) : (
          <Table label={`Exams in ${year.name}`}>
            <TableHeader><tr><TableHead>Exam</TableHead><TableHead>Dates</TableHead><TableHead>Results</TableHead></tr></TableHeader>
            <TableBody>
              {exams.map((e) => (
                <TableRow key={e.id}>
                  <TableCell><Link href={`/exams/${e.id}`} className="link">{e.name}</Link></TableCell>
                  <TableCell>{e.startsOn ? `${showDate(e.startsOn)} to ${showDate(e.endsOn)}` : <span className="text-ink-soft">Not set</span>}</TableCell>
                  <TableCell>
                    {e.publishedAt ? <Tag tone="good">Published</Tag> : !e.papers ? <Tag tone="warn">Needs papers</Tag> : e.startsOn > now ? <Tag tone="note">Upcoming</Tag> : <Tag tone="warn">Marking</Tag>}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
        {manage && (
          <Panel title="Add an exam">
            <SendForm key={year.id} path="/exams" extra={{ yearId: year.id }} optional={["copyFrom"]} submit="Add exam" goTo="/exams/:id">
              <TextField name="name" label="Name" hint="For example, Half-yearly" required maxLength={60} />
              {exams.length > 0 && <SelectField name="copyFrom" label="Copy papers from" hint="Subjects and maximum marks, not dates" empty="Start empty" options={exams.map((e) => ({ value: e.id, label: e.name }))} />}
            </SendForm>
          </Panel>
        )}
      </div>
    </>
  );
}
