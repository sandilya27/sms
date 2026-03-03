import type { Metadata } from "next";
import Link from "next/link";
import { Avatar } from "@/components/crest";
import { ListFilter, Pager, toQuery } from "@/components/people-list";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader } from "@/components/ui/page";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { className } from "@/lib/format";
import { navFor } from "@/lib/nav";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "Students" };

export default async function Page({ searchParams }: PageProps<"/students">) {
  const { can, school } = await getSchool();
  const { search, left, page } = (await searchParams) as Record<string, string | undefined>;
  const query = { search, left, page };
  const { total, students } = await read<Schemas["StudentPage"]>("/students" + toQuery(query));
  const manage = can("students:manage");
  return (
    <>
      <PageHeader
        title={navFor(can, school.roles).find((l) => l.href === "/students")!.label}
        actions={manage && (
          <div className="flex gap-3">
            <Link href="/students/import" className={buttonVariants({ variant: "outline" })}>Import from CSV</Link>
            <Link href="/students/new" className={buttonVariants()}>Add student</Link>
          </div>
        )}
      >
        {`${total.toLocaleString("en-IN")} ${total === 1 ? "student" : "students"}${left ? " who left" : ""}${search ? ` matching “${search}”` : ""}.`}
      </PageHeader>
      {can("classes:read") && <ListFilter query={query} placeholder="Name or admission number" />}
      {total === 0 ? (
        <Empty title="No students to show">
          {search || left ? "Try a different search." : manage ? "Add students one at a time, or import the whole list from a CSV file." : "Students appear here once the office links them to you."}
        </Empty>
      ) : (
        <Table label="Students">
          <TableHeader><tr><TableHead>Name</TableHead><TableHead>Admission no</TableHead><TableHead>Class this year</TableHead></tr></TableHeader>
          <TableBody>
            {students.map((s) => (
              <TableRow key={s.id}>
                <TableCell><span className="flex items-center gap-3"><Avatar name={s.name} /><Link href={`/students/${s.id}`} className="link">{s.name}</Link></span></TableCell>
                <TableCell className="align-middle">{s.admissionNo}</TableCell>
                <TableCell className="align-middle">{s.section ? className(s.section) : <span className="text-ink-soft">Not placed</span>}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
      <Pager path="/students" query={query} total={total} />
    </>
  );
}
