import type { Metadata } from "next";
import Link from "next/link";
import { FeeTabs, InvoiceState } from "@/components/fees";
import { Pager, toQuery } from "@/components/people-list";
import { Button } from "@/components/ui/button";
import { Input, Select } from "@/components/ui/input";
import { Empty, PageHeader } from "@/components/ui/page";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { className, rupees } from "@/lib/format";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Invoices" };

export default async function Page({ searchParams }: PageProps<"/fees/invoices">) {
  const { search, state, feeId, page } = (await searchParams) as Record<string, string | undefined>;
  const query = { search, state, feeId, page };
  const [{ total, invoices }, fee] = await Promise.all([
    read<Schemas["InvoicePage"]>("/invoices" + toQuery(query)),
    feeId ? read<Schemas["Fee"]>(`/fees/${feeId}`) : null,
  ]);
  return (
    <>
      <PageHeader title="Invoices">
        {fee && <><Link href={`/fees/${fee.id}`} className="underline">{fee.name}</Link>, {fee.year}. <Link href="/fees/invoices" className="underline">Show every fee</Link>. </>}
        {`${total.toLocaleString("en-IN")} ${total === 1 ? "invoice" : "invoices"}.`}
      </PageHeader>
      <FeeTabs current="/fees/invoices" />
      <form role="search" className="mb-4 flex flex-wrap gap-2">
        {feeId && <input type="hidden" name="feeId" value={feeId} />}
        <Input name="search" type="search" aria-label="Search" defaultValue={search} placeholder="Student, class or invoice number" maxLength={100} className="max-w-xs" />
        <Select name="state" aria-label="Show" defaultValue={state ?? ""} className="w-auto">
          <option value="">All invoices</option><option value="unpaid">Unpaid</option><option value="paid">Paid</option><option value="overpaid">Overpaid</option><option value="void">Void</option>
        </Select>
        <Button type="submit" variant="outline">Search</Button>
      </form>
      {total === 0 ? <Empty title="No invoices to show">{search || state ? "Try a different search." : "Invoices appear here once you send a fee to its classes."}</Empty> : (
        <Table label="Invoices">
          <TableHeader><tr><TableHead>Student</TableHead><TableHead className="max-sm:hidden">For</TableHead><TableHead numeric className="max-sm:hidden">Amount</TableHead><TableHead numeric>Left to pay</TableHead><TableHead>State</TableHead></tr></TableHeader>
          <TableBody>
            {invoices.map((i) => (
              <TableRow key={i.id}>
                <TableCell><Link href={`/invoices/${i.id}`} className="link">{i.student}</Link><span className="block sm:hidden">{i.title}</span><span className="block text-xs text-ink-soft">{i.section && `${className(i.section)}, `}{i.admissionNo}</span></TableCell>
                <TableCell className="max-sm:hidden">{i.title}<span className="block text-xs whitespace-nowrap text-ink-soft">{i.number}</span></TableCell>
                <TableCell numeric className="max-sm:hidden">{rupees(i.billed - i.waived)}</TableCell>
                <TableCell numeric className="font-semibold">{rupees(Math.max(0, i.balance))}</TableCell>
                <TableCell className="whitespace-nowrap"><InvoiceState invoice={i} /></TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
      <Pager path="/fees/invoices" query={query} total={total} />
    </>
  );
}
