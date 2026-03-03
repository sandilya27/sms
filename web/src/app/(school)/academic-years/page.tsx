import type { Metadata } from "next";
import { Empty, PageHeader } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { getSchool, read } from "@/lib/server";
import { AddYear } from "./add-year";

export const metadata: Metadata = { title: "Academic years" };

const show = (d: string) => new Date(d).toLocaleDateString("en-GB", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" });

export default async function Page() {
  const { can } = await getSchool();
  const years = await read<Schemas["AcademicYear"][]>("/academic-years");
  const today = new Date().toISOString().slice(0, 10);
  return (
    <>
      <PageHeader title="Academic years">Classes, attendance, exams and fees are filed under a year.</PageHeader>
      <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_20rem]">
        {years.length === 0 ? (
          <Empty title="No years yet">Add the year your school is in now. You can add next year when you are ready to plan it.</Empty>
        ) : (
          <Table label="Academic years">
            <TableHeader>
              <tr><TableHead>Year</TableHead><TableHead>Starts</TableHead><TableHead>Ends</TableHead><TableHead>Status</TableHead></tr>
            </TableHeader>
            <TableBody>
              {years.map((y) => (
                <TableRow key={y.id}>
                  <TableCell className="font-medium">{y.name}</TableCell>
                  <TableCell className="whitespace-nowrap">{show(y.startsOn)}</TableCell>
                  <TableCell className="whitespace-nowrap">{show(y.endsOn)}</TableCell>
                  <TableCell>
                    {today > y.endsOn ? "Finished" : today < y.startsOn ? <Tag tone="note">Upcoming</Tag> : <Tag tone="good">Running</Tag>}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
        {can("academic_years:create") && <AddYear />}
      </div>
    </>
  );
}
