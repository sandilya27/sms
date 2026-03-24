import type { Metadata } from "next";
import Link from "next/link";
import { PayslipForm } from "@/components/pay-lines";
import { PayTable, RunState, showDays, TakeHome } from "@/components/payroll";
import { buttonVariants } from "@/components/ui/button";
import { PageHeader, Panel } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { showMonth } from "@/lib/format";
import { getSchool, read } from "@/lib/server";
import { cn } from "@/lib/utils";

export const metadata: Metadata = { title: "Payslip" };

export default async function Page({ params }: PageProps<"/payslips/[id]">) {
  const { id } = await params;
  const { can } = await getSchool();
  const p = await read<Schemas["Payslip"]>(`/payslips/${id}`);
  const month = showMonth(p.month), edit = can("payroll:manage") && p.status === "draft";
  return (
    <>
      <PageHeader title={p.mine ? `Your payslip for ${month}` : `${p.name}, ${month}`} actions={
        <div className="flex flex-wrap items-center gap-3">
          <RunState run={p} />
          {p.status === "approved" && <a href={`/api/v1/payslips/${id}/pdf`} target="_blank" className={buttonVariants({ variant: "outline" })}>Payslip as PDF</a>}
        </div>
      }>
        {[p.jobTitle, `staff no ${p.employeeNo}`].filter(Boolean).join(", ")}.{can("payroll:report") && <>{" "}<Link href={`/payroll/${p.runId}`} className="underline">Everyone in {month}</Link></>}
      </PageHeader>
      <div className={cn("grid items-start gap-5", edit ? "xl:grid-cols-[minmax(0,1fr)_26rem]" : "max-w-3xl")}>
        <Panel>
          <p className="mb-5 text-ink-soft">{p.unpaidDays > 0 ? `Paid for ${showDays(p.days - p.unpaidDays)} of ${p.days}. ${showDays(p.unpaidDays)} unpaid${p.daysByHand ? ", typed by the office" : ""}, taken off each earning.` : `Paid for all ${p.days} days.`}</p>
          <PayTable lines={p.lines} />
          <TakeHome amount={p.net} />
        </Panel>
        {edit && (
          <Panel title="Change this month">
            {p.mine ? <p className="text-ink-soft">You can&apos;t change your own pay. Ask someone else who runs payroll.</p> : <PayslipForm key={JSON.stringify(p.lines.filter((l) => l.extra)) + p.daysByHand} slip={p} />}
          </Panel>
        )}
      </div>
    </>
  );
}
