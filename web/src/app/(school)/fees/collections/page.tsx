import type { Metadata } from "next";
import Link from "next/link";
import { FeeTabs } from "@/components/fees";
import { Pager } from "@/components/people-list";
import { Button, buttonVariants } from "@/components/ui/button";
import { Select } from "@/components/ui/input";
import { Empty, PageHeader } from "@/components/ui/page";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { addDays, addMonths, className, methodName, monthFrom, rupees, showDate, showMonth, today } from "@/lib/format";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Collections" };

export default async function Page({ searchParams }: PageProps<"/fees/collections">) {
  const asked = (await searchParams) as Record<string, string | undefined>;
  const month = monthFrom(asked.month), title = showMonth(month);
  const period = `from=${month}-01&to=${addDays(addMonths(month, 1) + "-01", -1)}`;
  const all = await read<Schemas["Entry"][]>(`/fee-collections?${period}`);
  const rows = all.filter((e) => !asked.method || e.method === asked.method);
  const from = (Math.max(1, Number(asked.page) || 1) - 1) * 50;
  const total = (list: typeof all, kind?: string) => list.reduce((n, e) => n + (!kind || e.kind === kind ? e.amount : 0), 0);
  const methods = [...new Set(all.map((e) => e.method))].sort();
  const totals = (name: string, list: typeof all) => (
    <><TableCell className="font-medium">{name}</TableCell><TableCell numeric>{rupees(total(list, "payment"))}</TableCell><TableCell numeric>{rupees(total(list, "refund"))}</TableCell><TableCell numeric className="font-semibold">{rupees(total(list))}</TableCell></>
  );
  const link = buttonVariants({ variant: "outline" });
  return (
    <>
      <PageHeader title={`Collections in ${title}`} actions={all.length > 0 && <a href={`/api/v1/fee-collections.csv?${period}`} className={link}>Download for a spreadsheet</a>}>
        Check each method&apos;s total against the cash book or bank statement.
      </PageHeader>
      <FeeTabs current="/fees/collections" />
      <nav aria-label="Months" className="mb-4 flex flex-wrap gap-2">
        <Link href={`?month=${addMonths(month, -1)}`} className={link}>Previous month</Link>
        {month < today().slice(0, 7) && <Link href={`?month=${addMonths(month, 1)}`} className={link}>Next month</Link>}
      </nav>
      {all.length === 0 ? <Empty title={`Nothing was received in ${title}`}>Payments and refunds appear here on the day the money moved.</Empty> : (
        <>
          <Table label={`Totals for ${title}`}>
            <TableHeader><tr><TableHead>Method</TableHead><TableHead numeric>Received</TableHead><TableHead numeric>Refunded</TableHead><TableHead numeric>Net</TableHead></tr></TableHeader>
            <TableBody>
              {methods.map((m) => <TableRow key={m}>{totals(methodName(m), all.filter((e) => e.method === m))}</TableRow>)}
              <TableRow className="bg-school-wash">{totals("All methods", all)}</TableRow>
            </TableBody>
          </Table>
          <div className="mt-8 mb-4 flex flex-wrap items-center justify-between gap-3">
            <h2 className="text-lg font-semibold">Every entry</h2>
            <form className="flex gap-2">
              <input type="hidden" name="month" value={month} />
              <Select name="method" aria-label="Method" defaultValue={asked.method ?? ""} className="w-auto"><option value="">Every method</option>{methods.map((m) => <option key={m} value={m}>{methodName(m)}</option>)}</Select>
              <Button type="submit" variant="outline">Show</Button>
            </form>
          </div>
          <Table label={`Entries in ${title}`}>
            <TableHeader><tr><TableHead className="max-sm:hidden">Date</TableHead><TableHead>Student</TableHead><TableHead>Method</TableHead><TableHead className="max-sm:hidden">Receipt</TableHead><TableHead numeric>Amount</TableHead></tr></TableHeader>
            <TableBody>
              {rows.slice(from, from + 50).map((e, i) => (
                <TableRow key={from + i}>
                  <TableCell className="whitespace-nowrap max-sm:hidden">{showDate(e.date)}</TableCell>
                  <TableCell><Link href={`/invoices/${e.invoiceId}`} className="link">{e.student}</Link><span className="block text-xs text-ink-soft"><span className="block sm:hidden">{showDate(e.date)}</span>{e.title}{e.section && `, ${className(e.section)}`}</span></TableCell>
                  <TableCell>{methodName(e.method)}{e.detail && <span className="block text-xs break-words text-ink-soft">{e.detail}</span>}</TableCell>
                  <TableCell className="whitespace-nowrap max-sm:hidden">{e.number}{e.kind === "refund" && <span className="block text-xs font-medium text-bad">Refund</span>}</TableCell>
                  <TableCell numeric className={e.amount < 0 ? "font-semibold text-bad" : "font-semibold"}>{rupees(e.amount)}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          <Pager path="/fees/collections" query={{ month, method: asked.method, page: asked.page }} total={rows.length} />
        </>
      )}
    </>
  );
}
