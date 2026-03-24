import Link from "next/link";
import { Empty } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { rupees, showDate, showMonth } from "@/lib/format";

/** One person's approved payslips. */
export function PayslipList({ slips }: { slips: Schemas["PayslipSummary"][] }) {
  if (slips.length === 0) return <Empty title="No payslips yet">Each month&apos;s payslip appears here once the school approves it.</Empty>;
  return (
    <Table label="Payslips">
      <TableHeader><tr><TableHead>Month</TableHead><TableHead className="max-md:hidden">Paid on</TableHead><TableHead numeric>Take-home pay</TableHead><TableHead><span className="sr-only">Print</span></TableHead></tr></TableHeader>
      <TableBody>
        {slips.map((p) => (
          <TableRow key={p.id}>
            <TableCell className="whitespace-nowrap"><Link href={`/payslips/${p.id}`} className="link">{showMonth(p.month)}</Link></TableCell>
            <TableCell className="whitespace-nowrap max-md:hidden">{p.paidOn ? showDate(p.paidOn) : <Tag tone="note">Not paid yet</Tag>}</TableCell>
            <TableCell numeric className="font-semibold">{rupees(p.net)}</TableCell>
            <TableCell className="text-right"><a href={`/api/v1/payslips/${p.id}/pdf`} target="_blank" aria-label={`PDF for ${showMonth(p.month)}`} className="link">PDF</a></TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}
