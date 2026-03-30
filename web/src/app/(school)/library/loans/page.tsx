import type { Metadata } from "next";
import Link from "next/link";
import { ActionButton } from "@/components/action-button";
import { Pager, toQuery } from "@/components/people-list";
import { Button } from "@/components/ui/button";
import { Input, Select } from "@/components/ui/input";
import { Empty, PageHeader } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { className, showDate, today } from "@/lib/format";
import { getSchool, read } from "@/lib/server";
import { LibraryTabs, seesAll } from "../tabs";

export const metadata: Metadata = { title: "Loans" };

export default async function Page({ searchParams }: PageProps<"/library/loans">) {
  const { can, school } = await getSchool();
  const { show = "out", search, page } = (await searchParams) as Record<string, string | undefined>;
  const query = { show: ["out", "overdue", "returned", "all"].includes(show) ? show : "out", search, page };
  const { total, loans } = await read<Schemas["LoanPage"]>("/loans" + toQuery(query));
  const manage = can("library:manage"), all = seesAll(can), names = all || school.roles.includes("parent"), now = today();
  return (
    <>
      <PageHeader title="Library" />
      <LibraryTabs current="/library/loans" can={can} />
      <form role="search" className="mb-4 flex flex-wrap gap-2">
        {all && <Input name="search" type="search" aria-label="Search" defaultValue={search} placeholder="Borrower, title or number" maxLength={100} className="max-w-xs" />}
        <Select name="show" aria-label="Show" defaultValue={query.show} className="w-auto">
          <option value="out">Not returned</option><option value="overdue">Overdue</option><option value="returned">Returned</option><option value="all">Every loan</option>
        </Select>
        <Button type="submit" variant="outline">Show</Button>
      </form>
      {total === 0 ? (
        <Empty title={search ? "No loans match" : query.show === "overdue" ? "Nothing is overdue" : "No books here"}>{search ? "Try another name, title or number." : query.show === "out" ? "Books appear here while they are borrowed." : "Choose another list above."}</Empty>
      ) : (
        <Table label="Loans">
          <TableHeader><tr>{names && <TableHead>Borrower</TableHead>}<TableHead>Book</TableHead><TableHead className="max-sm:hidden">Lent</TableHead><TableHead>Due back</TableHead>{manage && <TableHead><span className="sr-only">Actions</span></TableHead>}</tr></TableHeader>
          <TableBody>
            {loans.map((l) => (
              <TableRow key={l.id}>
                {names && <TableCell><span className="font-medium">{l.borrower}</span><span className="block text-ink-soft">{l.studentId ? className(l.section) : "Staff"}</span></TableCell>}
                <TableCell><Link href={`/library/${l.bookId}`} className="link">{l.title}</Link><span className="block text-ink-soft">{l.number}</span></TableCell>
                <TableCell className="whitespace-nowrap max-sm:hidden">{showDate(l.lentOn)}</TableCell>
                <TableCell className="whitespace-nowrap">
                  {showDate(l.dueOn)}
                  <span className="mt-1 block">
                    {l.lost ? <Tag tone="bad">Lost</Tag> : l.returnedOn ? <span className="text-ink-soft">Back {showDate(l.returnedOn)}</span> : l.dueOn < now && <Tag tone="bad">Overdue</Tag>}
                  </span>
                </TableCell>
                {manage && <TableCell>{!l.returnedOn && (
                  <span className="flex flex-wrap justify-end gap-2">
                    <ActionButton key={l.dueOn} method="POST" path={`/loans/${l.id}/renew`} done="Renewed.">Renew</ActionButton>
                    <ActionButton method="POST" path="/loans/return" body={{ number: l.number }}>Take back</ActionButton>
                  </span>
                )}</TableCell>}
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
      <Pager path="/library/loans" query={query} total={total} />
    </>
  );
}
