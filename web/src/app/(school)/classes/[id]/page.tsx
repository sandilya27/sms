import type { Metadata } from "next";
import Link from "next/link";
import { ActionButton } from "@/components/action-button";
import { Pager, toQuery } from "@/components/people-list";
import { SelectField, SendForm, TextField } from "@/components/send-form";
import { StudentLogins } from "@/components/student-logins";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader } from "@/components/ui/page";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { className } from "@/lib/format";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "Class" };

export default async function Page({ params, searchParams }: PageProps<"/classes/[id]">) {
  const { id } = await params;
  const page = String((await searchParams).page ?? "");
  const { can } = await getSchool();
  const manage = can("classes:manage");
  const [section, roster] = await Promise.all([
    read<Schemas["SectionDetail"]>(`/sections/${id}`),
    read<Schemas["StudentPage"]>("/students" + toQuery({ section: id, page })),
  ]);
  const name = className(`${section.className} ${section.name}`);
  return (
    <>
      <PageHeader title={name} actions={
        <div className="flex flex-wrap gap-2">
          {can("attendance:manage") && <Link href={`/attendance/${id}/month`} className={buttonVariants({ variant: "outline" })}>Attendance</Link>}
          {can("timetable:read") && <Link href={`/timetable?section=${id}`} className={buttonVariants({ variant: "outline" })}>Timetable</Link>}
        </div>
      }>{`${section.yearName}. ${section.students} of ${section.capacity} seats taken.`}</PageHeader>
      <div className="grid gap-12 xl:grid-cols-[minmax(0,1fr)_22rem]">
        <section>
          <h2 className="mb-3 text-lg font-semibold">Students</h2>
          {roster.total === 0 ? (
            <Empty title="No students yet">{can("students:manage") ? <>Open a <Link href="/students" className="text-ink underline">student</Link> to place them here, or import a list.</> : "Students appear here once the office places them."}</Empty>
          ) : (
            <Table label={`Students in ${name}`}>
              <TableHeader><tr><TableHead>Name</TableHead><TableHead>Admission no</TableHead></tr></TableHeader>
              <TableBody>
                {roster.students.map((s) => (
                  <TableRow key={s.id}>
                    <TableCell><Link href={`/students/${s.id}`} className="font-semibold underline">{s.name}</Link></TableCell>
                    <TableCell>{s.admissionNo}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
          <Pager path={`/classes/${id}`} query={{ page }} total={roster.total} />
        </section>
        <div className="grid content-start gap-10">
          <section>
            <h2 className="border-b-2 border-ink pb-2 text-lg font-semibold">Teachers</h2>
            {section.teachers.length === 0 && <p className="border-b border-rule py-3 text-ink-soft">Nobody has been chosen yet.</p>}
            <ul>
              {section.teachers.map((t) => (
                <li key={t.id} className="flex flex-wrap items-center justify-between gap-2 border-b border-rule py-2">
                  <span><span className="block font-semibold">{t.teacher}</span><span className="text-ink-soft">{t.subject || "Class teacher"}</span></span>
                  {manage && <ActionButton method="DELETE" path={`/sections/${id}/teachers/${t.id}`} confirm={`Remove ${t.teacher}?`} danger>Remove</ActionButton>}
                </li>
              ))}
            </ul>
            {manage && <ChooseTeacher id={id} />}
          </section>
          {can("students:manage") && roster.total > 0 && (
            <section>
              <h2 className="border-b-2 border-ink pb-2 text-lg font-semibold">Student sign-ins</h2>
              <p className="my-3 text-ink-soft">For students without an email address. Makes one for everyone here who has none.</p>
              <StudentLogins path={`/sections/${id}/student-logins`}>Create sign-ins</StudentLogins>
            </section>
          )}
          {manage && (
            <section>
              <h2 className="mb-4 text-lg font-semibold">Name and seats</h2>
              <SendForm method="PUT" path={`/sections/${id}`} numbers={["capacity"]} submit="Save" done="Saved.">
                <TextField name="name" label="Section" required maxLength={20} defaultValue={section.name} />
                <TextField name="capacity" label="Seats" type="number" min={1} max={500} required defaultValue={section.capacity} />
              </SendForm>
            </section>
          )}
        </div>
      </div>
    </>
  );
}

async function ChooseTeacher({ id }: { id: string }) {
  const subjects = await read<Schemas["Named"][]>("/subjects");
  const teachers: Schemas["EmployeeRow"][] = [];
  for (let page = 1, total = 1; teachers.length < total; page++) {
    const next = await read<Schemas["EmployeePage"]>(`/employees?kind=teacher&page=${page}`);
    if (next.employees.length === 0) break;
    total = next.total;
    teachers.push(...next.employees);
  }
  if (teachers.length === 0) return <p className="mt-4 text-ink-soft">Add teachers under Staff to choose them here.</p>;
  return (
    <SendForm method="PUT" path={`/sections/${id}/teachers`} optional={["subjectId"]} submit="Save teacher" className="mt-6 grid max-w-sm gap-4">
      <SelectField name="subjectId" label="Teaches" empty="Class teacher" options={subjects.map((s) => ({ value: s.id, label: s.name }))} />
      <SelectField name="employeeId" label="Teacher" required options={teachers.map((t) => ({ value: t.id, label: `${t.name} (${t.employeeNo})` }))} />
    </SendForm>
  );
}
