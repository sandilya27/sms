import type { Metadata } from "next";
import { Tie } from "@/components/ui/colours";
import { Empty, PageHeader } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Schools" };

export default async function Page() {
  const schools = await read<Schemas["PlatformSchool"][]>("/platform/schools");
  return (
    <>
      <PageHeader title="Schools">Every school on the platform.</PageHeader>
      {schools.length === 0 ? (
        <Empty title="No schools yet">Schools appear here once they are approved.</Empty>
      ) : (
        <Table label="Schools">
          <TableHeader>
            <tr><TableHead>School</TableHead><TableHead>Code</TableHead><TableHead numeric>People</TableHead><TableHead>Status</TableHead></tr>
          </TableHeader>
          <TableBody>
            {schools.map((s) => (
              <TableRow key={s.id}>
                <TableCell>
                  <span className="flex h-6 items-center gap-3 font-semibold"><Tie colours={s.colours} />{s.name}</span>
                </TableCell>
                <TableCell>{s.code}</TableCell>
                <TableCell numeric>{s.people}</TableCell>
                <TableCell><Tag tone={s.status === "active" ? "good" : "bad"}>{s.status === "active" ? "Active" : "Suspended"}</Tag></TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </>
  );
}
