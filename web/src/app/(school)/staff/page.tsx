import type { Metadata } from "next";
import Link from "next/link";
import { Avatar } from "@/components/crest";
import { ListFilter, Pager, toQuery } from "@/components/people-list";
import { buttonVariants } from "@/components/ui/button";
import { Select } from "@/components/ui/input";
import { Empty, PageHeader } from "@/components/ui/page";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { navFor } from "@/lib/nav";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "Staff" };

export default async function Page({ searchParams }: PageProps<"/staff">) {
  const { can, school } = await getSchool();
  const { search, left, page, kind } = (await searchParams) as Record<string, string | undefined>;
  const query = { search, left, page, kind };
  const { total, employees } = await read<Schemas["EmployeePage"]>("/employees" + toQuery(query));
  const title = navFor(can, school.roles).find((l) => l.href === "/staff")!.label;
  const manage = can("employees:manage");
  return (
    <>
      <PageHeader
        title={title}
        actions={manage && (
          <div className="flex gap-3">
            <Link href="/staff/import" className={buttonVariants({ variant: "outline" })}>Import from CSV</Link>
            <Link href="/staff/new" className={buttonVariants()}>Add person</Link>
          </div>
        )}
      >
        {title === "Staff" && `${total.toLocaleString("en-IN")} ${total === 1 ? "person" : "people"}${left ? " who left" : ""}${search ? ` matching “${search}”` : ""}.`}
      </PageHeader>
      {title === "Staff" && (
        <ListFilter query={query} placeholder="Name or employee number">
          <Select name="kind" aria-label="Kind" defaultValue={kind ?? ""} className="w-auto">
            <option value="">Teachers and staff</option><option value="teacher">Teachers</option><option value="staff">Other staff</option>
          </Select>
        </ListFilter>
      )}
      {total === 0 ? (
        <Empty title="Nobody to show">{search || left || kind ? "Try a different search." : manage ? "Add teachers and staff one at a time, or import a CSV file." : "Your record appears here once the office adds it."}</Empty>
      ) : (
        <Table label="Staff">
          <TableHeader><tr><TableHead>Name</TableHead><TableHead>Employee no</TableHead><TableHead>Kind</TableHead><TableHead>Job title</TableHead></tr></TableHeader>
          <TableBody>
            {employees.map((e) => (
              <TableRow key={e.id}>
                <TableCell><span className="flex items-center gap-3"><Avatar name={e.name} /><Link href={`/staff/${e.id}`} className="link">{e.name}</Link></span></TableCell>
                <TableCell className="align-middle">{e.employeeNo}</TableCell>
                <TableCell className="align-middle">{e.kind === "teacher" ? "Teacher" : "Staff"}</TableCell>
                <TableCell className="align-middle">{e.jobTitle}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
      <Pager path="/staff" query={query} total={total} />
    </>
  );
}
