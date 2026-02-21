import type { Metadata } from "next";
import Link from "next/link";
import { ActionButton } from "@/components/action-button";
import { SelectField, SendForm, TextField } from "@/components/send-form";
import { Empty, PageHeader } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { className, currentYear } from "@/lib/format";
import { getSchool, read } from "@/lib/server";
import { cn } from "@/lib/utils";

export const metadata: Metadata = { title: "Classes" };

function Names({ title, path, items, label, hint }: { title: string; path: string; items: Schemas["Named"][]; label: string; hint: string }) {
  return (
    <section>
      <h2 className="border-b-2 border-ink pb-2 text-lg font-semibold">{title}</h2>
      <ul className="mb-4">
        {items.map((i) => (
          <li key={i.id} className="flex min-h-10 flex-wrap items-center justify-between gap-2 border-b border-rule py-1">
            {i.name} <ActionButton method="DELETE" path={`${path}/${i.id}`} confirm={`Remove ${i.name}?`} danger>Remove</ActionButton>
          </li>
        ))}
      </ul>
      <SendForm path={path} submit={`Add ${label.toLowerCase()}`}><TextField name="name" label={label} hint={hint} required maxLength={40} /></SendForm>
    </section>
  );
}

export default async function Page({ searchParams }: PageProps<"/classes">) {
  const { can } = await getSchool();
  const manage = can("classes:manage");
  const years = await read<Schemas["AcademicYear"][]>("/academic-years");
  const wanted = (await searchParams).year;
  const year = years.find((y) => y.id === wanted) ?? currentYear(years);
  if (!year) {
    return (
      <>
        <PageHeader title="Classes" />
        <Empty title="Start with an academic year">Sections belong to a year. <Link href="/academic-years" className="text-ink underline">Add the current year</Link> first.</Empty>
      </>
    );
  }
  const [sections, classes, subjects] = await Promise.all([
    read<Schemas["Section"][]>(`/academic-years/${year.id}/sections`),
    read<Schemas["Named"][]>("/classes"),
    read<Schemas["Named"][]>("/subjects"),
  ]);
  return (
    <>
      <PageHeader title={manage ? "Classes" : "My classes"}>{`Sections in ${year.name}. Open one to see its students and teachers.`}</PageHeader>
      <nav aria-label="Year" className="mb-6 flex flex-wrap gap-x-5 gap-y-2">
        {years.map((y) => (
          <Link key={y.id} href={`/classes?year=${y.id}`} aria-current={y.id === year.id ? "page" : undefined} className={cn("py-1", y.id === year.id ? "border-b-2 border-ink font-bold" : "text-ink-soft underline")}>{y.name}</Link>
        ))}
      </nav>
      <div className={cn("grid gap-12", manage && "xl:grid-cols-[minmax(0,1fr)_20rem]")}>
        {sections.length === 0 ? (
          <Empty title={`No sections in ${year.name}`}>
            {!manage ? "You haven't been given a class for this year." : classes.length ? "Add the first section with the form on this page." : "Add your classes first, such as LKG or 5, then give each one its sections."}
          </Empty>
        ) : (
          <Table label={`Sections in ${year.name}`}>
            <TableHeader>
              <tr><TableHead>Section</TableHead><TableHead>Class teacher</TableHead><TableHead numeric>Students</TableHead><TableHead numeric>Seats left</TableHead></tr>
            </TableHeader>
            <TableBody>
              {sections.map((s) => (
                <TableRow key={s.id}>
                  <TableCell><Link href={`/classes/${s.id}`} className="font-semibold underline">{className(`${s.className} ${s.name}`)}</Link></TableCell>
                  <TableCell>{s.classTeacher || <span className="text-ink-soft">Not chosen</span>}</TableCell>
                  <TableCell numeric>{s.students}</TableCell>
                  <TableCell numeric>{s.capacity > s.students ? s.capacity - s.students : <Tag tone="warn">Full</Tag>}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
        {manage && (
          <div className="grid content-start gap-12">
            {classes.length > 0 && (
              <section>
                <h2 className="mb-4 text-lg font-semibold">Add a section</h2>
                <SendForm key={year.id} path="/sections" extra={{ yearId: year.id }} numbers={["capacity"]} submit="Add section" done="Section added.">
                  <SelectField name="classId" label="Class" required options={classes.map((c) => ({ value: c.id, label: className(c.name) }))} />
                  <TextField name="name" label="Section" hint="For example, A" required maxLength={20} />
                  <TextField name="capacity" label="Seats" type="number" min={1} max={500} defaultValue={40} required />
                </SendForm>
              </section>
            )}
            <Names title="Classes" path="/classes" items={classes} label="Class" hint="For example, LKG or 5" />
            <Names title="Subjects" path="/subjects" items={subjects} label="Subject" hint="For example, Mathematics" />
          </div>
        )}
      </div>
    </>
  );
}
